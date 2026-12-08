package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/posh-act-compliance-box/internal/posh"
)

// maxBodyBytes caps every request body. The interface never sends anything
// large.
const maxBodyBytes = 1 << 20 // 1 MiB

// Server wires the local web interface and the JSON API over one Store.
// Everything is same-origin: the interface is served from the binary and talks
// to /api on the same loopback address. There is no other origin involved and
// no outbound request of any kind.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	// Nothing this server returns should ever be written to a disk cache or a
	// proxy, least of all the case register.
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/committee", s.handleCommittee)
	s.mux.HandleFunc("GET /api/board", s.handleBoard)
	s.mux.HandleFunc("GET /api/case", s.handleCase)
	s.mux.HandleFunc("GET /api/annual", s.handleAnnual)
	s.mux.HandleFunc("GET /api/document", s.handleDocument)

	s.mux.HandleFunc("PUT /api/workplace", s.handlePutWorkplace)
	s.mux.HandleFunc("PUT /api/params", s.handlePutParams)
	s.mux.HandleFunc("PUT /api/member", s.handlePutMember)
	s.mux.HandleFunc("DELETE /api/member", s.handleDeleteMember)
	s.mux.HandleFunc("PUT /api/case", s.handlePutCase)
	s.mux.HandleFunc("DELETE /api/case", s.handleDeleteCase)
	s.mux.HandleFunc("PUT /api/awareness", s.handlePutAwareness)
	s.mux.HandleFunc("DELETE /api/awareness", s.handleDeleteAwareness)
}

// ---------- reads ----------

type stateResponse struct {
	Today     posh.Date        `json:"today"`
	DataFile  string           `json:"dataFile"`
	Workplace posh.Workplace   `json:"workplace"`
	Params    posh.Params      `json:"params"`
	Defaults  posh.Params      `json:"defaults"`
	Citations []posh.Citation  `json:"citations"`
	Members   []posh.Member    `json:"members"`
	Cases     []posh.Case      `json:"cases"`
	Awareness []posh.Awareness `json:"awareness"`
	Act       string           `json:"act"`
	Rules     string           `json:"rules"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	out := stateResponse{
		Today:     posh.Today(),
		DataFile:  s.store.Path(),
		Defaults:  posh.DefaultParams(),
		Citations: posh.Citations(),
		Members:   []posh.Member{},
		Cases:     []posh.Case{},
		Awareness: []posh.Awareness{},
		Act:       posh.ActName,
		Rules:     posh.RulesName,
	}
	s.store.Read(func(register *posh.Register) {
		out.Workplace = register.Workplace
		out.Params = register.Params
		out.Members = append(out.Members, register.Members...)
		out.Cases = append(out.Cases, register.Cases...)
		out.Awareness = append(out.Awareness, register.Awareness...)
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCommittee(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out posh.CommitteeCheck
	s.store.Read(func(register *posh.Register) { out = register.Committee(asOf) })
	writeJSON(w, http.StatusOK, out)
}

type boardResponse struct {
	AsOf   posh.Date      `json:"asOf"`
	Rows   []posh.CaseRow `json:"rows"`
	Counts posh.Counts    `json:"counts"`
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out := boardResponse{AsOf: asOf, Rows: []posh.CaseRow{}}
	s.store.Read(func(register *posh.Register) { out.Rows = append(out.Rows, register.Board(asOf)...) })
	out.Counts = posh.Summarise(out.Rows)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCase(w http.ResponseWriter, r *http.Request) {
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	var found bool
	var out posh.CaseRow
	s.store.Read(func(register *posh.Register) {
		var c posh.Case
		if c, found = register.FindCase(ref); !found {
			return
		}
		for _, row := range register.Board(asOf) {
			if row.Case.Ref == c.Ref {
				out = row
			}
		}
	})
	if !found {
		writeError(w, http.StatusNotFound, fmt.Errorf("no case with reference %q is on the register", ref))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAnnual(w http.ResponseWriter, r *http.Request) {
	year, err := yearParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out posh.Annual
	s.store.Read(func(register *posh.Register) { out = register.AnnualFor(year) })
	writeJSON(w, http.StatusOK, out)
}

// handleDocument returns one of the drafts as plain text. The browser shows it
// and the owner saves it; the tool writes no file of its own but the register.
func (s *Server) handleDocument(w http.ResponseWriter, r *http.Request) {
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	asOf, err := asOfParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	year, err := yearParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var text string
	s.store.Read(func(register *posh.Register) {
		switch kind {
		case "ic-order":
			text = register.ICOrder(asOf)
		case "policy":
			text = register.Policy(asOf)
		case "notice":
			text = register.DisplayNotice(asOf)
		case "annual":
			text = register.AnnualReportText(year)
		}
	})
	if text == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("%q is not a document this tool writes (ic-order, policy, notice or annual)", kind))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.URL.Query().Get("download") == "1" {
		name := kind
		if kind == "annual" {
			name = fmt.Sprintf("annual-report-%d", year)
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name+".txt"))
	}
	_, _ = io.WriteString(w, text)
}

// ---------- writes ----------

func (s *Server) handlePutWorkplace(w http.ResponseWriter, r *http.Request) {
	var in posh.Workplace
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *posh.Register) error {
		if err := in.Validate(); err != nil {
			return err
		}
		register.Workplace = in
		register.Normalise()
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutParams(w http.ResponseWriter, r *http.Request) {
	var in posh.Params
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *posh.Register) error {
		if err := in.Validate(); err != nil {
			return err
		}
		register.Params = in
		register.Normalise()
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutMember(w http.ResponseWriter, r *http.Request) {
	var in posh.Member
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *posh.Register) error { return register.PutMember(in) }); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleDeleteMember(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if err := s.store.Write(func(register *posh.Register) error { return register.DeleteMember(name) }); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutCase(w http.ResponseWriter, r *http.Request) {
	var in posh.Case
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *posh.Register) error { return register.PutCase(in) }); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleDeleteCase(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if err := s.store.Write(func(register *posh.Register) error { return register.DeleteCase(ref) }); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handlePutAwareness(w http.ResponseWriter, r *http.Request) {
	var in posh.Awareness
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(register *posh.Register) error { return register.PutAwareness(in) }); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.handleState(w, r)
}

func (s *Server) handleDeleteAwareness(w http.ResponseWriter, r *http.Request) {
	on, err := posh.ParseDate(r.URL.Query().Get("on"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	if err := s.store.Write(func(register *posh.Register) error { return register.DeleteAwareness(on, kind) }); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	s.handleState(w, r)
}

// ---------- plumbing ----------

// asOfParam reads the day being asked about. The interface normally leaves it
// off and gets today, but it can be set to look ahead — "where will this case
// stand at the end of the month?" — or back.
func asOfParam(r *http.Request) (posh.Date, error) {
	raw := r.URL.Query().Get("asOf")
	if strings.TrimSpace(raw) == "" {
		return posh.Today(), nil
	}
	parsed, err := posh.ParseDate(raw)
	if err != nil {
		return posh.Date{}, err
	}
	if parsed.Zero() {
		return posh.Today(), nil
	}
	return parsed, nil
}

// yearParam reads the year an annual report is for, defaulting to the year
// just gone, which is the one that is actually due.
func yearParam(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("year"))
	if raw == "" {
		return posh.Today().Year - 1, nil
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year < 1900 || year > 2200 {
		return 0, fmt.Errorf("%q is not a year between 1900 and 2200", raw)
	}
	return year, nil
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
