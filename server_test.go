package main

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/posh-act-compliance-box/internal/posh"
)

// flatten collapses the documents' 74-character line wrapping so a test can
// look for a phrase without caring where the break fell.
func flatten(text string) string { return strings.Join(strings.Fields(text), " ") }

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "register.json"))
	if err != nil {
		t.Fatal(err)
	}
	ui, err := fs.Sub(webFiles, "web")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewServer(store, ui))
	t.Cleanup(server.Close)
	return server
}

func get(t *testing.T, server *httptest.Server, path string) (int, []byte) {
	t.Helper()
	response, err := server.Client().Get(server.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, body
}

func send(t *testing.T, server *httptest.Server, method, path string, payload any) (int, []byte) {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = strings.NewReader(string(raw))
	}
	request, err := http.NewRequest(method, server.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	out, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, out
}

func TestInterfaceIsServedFromTheBinary(t *testing.T) {
	server := testServer(t)
	status, body := get(t, server, "/")
	if status != http.StatusOK {
		t.Fatalf("GET / = %d", status)
	}
	for _, want := range []string{"<title>PoSH Act Compliance Box", "assets/app.js", "Content-Security-Policy"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("the page does not contain %q", want)
		}
	}
	for _, asset := range []string{"/assets/app.js", "/assets/app.css", "/assets/style.css", "/assets/favicon.svg"} {
		if status, _ := get(t, server, asset); status != http.StatusOK {
			t.Errorf("GET %s = %d", asset, status)
		}
	}
}

func TestEveryResponseSaysDoNotStore(t *testing.T) {
	// The register is confidential; nothing it returns should land in a disk
	// cache or an intermediary.
	server := testServer(t)
	response, err := server.Client().Get(server.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if got := response.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := response.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q", got)
	}
}

func TestStateCarriesTheDefaultsAndTheCitations(t *testing.T) {
	server := testServer(t)
	status, body := get(t, server, "/api/state")
	if status != http.StatusOK {
		t.Fatalf("GET /api/state = %d: %s", status, body)
	}
	var state struct {
		Params    posh.Params     `json:"params"`
		Defaults  posh.Params     `json:"defaults"`
		Citations []posh.Citation `json:"citations"`
		DataFile  string          `json:"dataFile"`
		Act       string          `json:"act"`
	}
	if err := json.Unmarshal(body, &state); err != nil {
		t.Fatal(err)
	}
	if state.Params.InquiryDays != 90 || state.Defaults.InquiryDays != 90 {
		t.Errorf("the inquiry period came through as %d", state.Params.InquiryDays)
	}
	if len(state.Citations) < 15 {
		t.Errorf("%d citations", len(state.Citations))
	}
	if !strings.Contains(state.Act, "Sexual Harassment of Women at Workplace") {
		t.Errorf("the Act came through as %q", state.Act)
	}
	if state.DataFile == "" {
		t.Error("the interface was not told where its data file is")
	}
}

func TestAMemberAndACaseRoundTripThroughTheAPI(t *testing.T) {
	server := testServer(t)
	for _, m := range []posh.Member{
		{Name: "Asha Rao", Role: posh.PresidingOfficer, Designation: "General Manager", Woman: true, NominatedOn: posh.MustParseDate("2026-01-01")},
		{Name: "Beena Kurup", Role: posh.EmployeeMember, Woman: true, NominatedOn: posh.MustParseDate("2026-01-01")},
		{Name: "Chandran Nair", Role: posh.EmployeeMember, NominatedOn: posh.MustParseDate("2026-01-01")},
		{Name: "Deepa Menon", Role: posh.ExternalMember, Organisation: "Sakhi Resource Centre", Woman: true, NominatedOn: posh.MustParseDate("2026-01-01")},
	} {
		if status, body := send(t, server, http.MethodPut, "/api/member", m); status != http.StatusOK {
			t.Fatalf("PUT /api/member %s = %d: %s", m.Name, status, body)
		}
	}
	if status, body := send(t, server, http.MethodPut, "/api/workplace", posh.Workplace{
		Name: "Kaveri Textiles Private Limited", Workers: 46, District: "Mysuru",
		DistrictOfficer: "Deputy Commissioner, Mysuru District", ICOrderRef: "KTPL/HR/IC/2026/01",
	}); status != http.StatusOK {
		t.Fatalf("PUT /api/workplace = %d: %s", status, body)
	}

	status, body := get(t, server, "/api/committee?asOf=2026-06-01")
	if status != http.StatusOK {
		t.Fatalf("GET /api/committee = %d: %s", status, body)
	}
	var check posh.CommitteeCheck
	if err := json.Unmarshal(body, &check); err != nil {
		t.Fatal(err)
	}
	if !check.Compliant {
		t.Errorf("a properly constituted Committee came back as non-compliant: %s", body)
	}
	if len(check.Seated) != 4 {
		t.Errorf("%d Members seated", len(check.Seated))
	}

	if status, body := send(t, server, http.MethodPut, "/api/case", posh.Case{
		Ref: "IC/2026/01", IncidentOn: posh.MustParseDate("2026-03-01"), ReceivedOn: posh.MustParseDate("2026-03-02"),
		Category: "unwelcome verbal conduct of a sexual nature",
	}); status != http.StatusOK {
		t.Fatalf("PUT /api/case = %d: %s", status, body)
	}

	status, body = get(t, server, "/api/board?asOf=2026-03-02")
	if status != http.StatusOK {
		t.Fatalf("GET /api/board = %d: %s", status, body)
	}
	var board struct {
		Rows   []posh.CaseRow `json:"rows"`
		Counts posh.Counts    `json:"counts"`
	}
	if err := json.Unmarshal(body, &board); err != nil {
		t.Fatal(err)
	}
	if len(board.Rows) != 1 || board.Counts.Open != 1 {
		t.Fatalf("board = %s", body)
	}
	if board.Rows[0].Next == nil {
		t.Fatal("no next action came through")
	}
	if board.Rows[0].Next.Name != "Copy of the complaint to the respondent" {
		t.Errorf("next action = %q", board.Rows[0].Next.Name)
	}

	status, body = get(t, server, "/api/case?ref=IC/2026/01&asOf=2026-03-02")
	if status != http.StatusOK {
		t.Fatalf("GET /api/case = %d: %s", status, body)
	}
	if status, _ := get(t, server, "/api/case?ref=IC/2026/99"); status != http.StatusNotFound {
		t.Errorf("a case that is not there returned %d, want 404", status)
	}
}

func TestBadInputIsRefusedWithAReadableMessage(t *testing.T) {
	server := testServer(t)
	status, body := send(t, server, http.MethodPut, "/api/case", posh.Case{Ref: "IC/2026/01"})
	if status != http.StatusBadRequest {
		t.Fatalf("a case with no date of receipt returned %d", status)
	}
	var out struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Error, "date the complaint was received") {
		t.Errorf("the error reads %q", out.Error)
	}

	// A period of nought days would make every case overdue on arrival.
	bad := posh.DefaultParams()
	bad.InquiryDays = 0
	if status, _ := send(t, server, http.MethodPut, "/api/params", bad); status != http.StatusBadRequest {
		t.Errorf("a nought-day inquiry period returned %d", status)
	}
	// A field the interface does not send is a sign of a stale client, and
	// silently ignoring it would hide a real mistake.
	if status, _ := send(t, server, http.MethodPut, "/api/member", map[string]any{
		"name": "Asha Rao", "role": "presiding", "nominatedOn": "2026-01-01", "seniority": "high",
	}); status != http.StatusBadRequest {
		t.Errorf("an unknown field returned %d", status)
	}
	if status, _ := get(t, server, "/api/board?asOf=2026-02-30"); status != http.StatusBadRequest {
		t.Errorf("30 February returned %d", status)
	}
	if status, _ := get(t, server, "/api/annual?year=1200"); status != http.StatusBadRequest {
		t.Errorf("the year 1200 returned %d", status)
	}
}

func TestDocumentsAreServedAsPlainText(t *testing.T) {
	server := testServer(t)
	if status, body := send(t, server, http.MethodPut, "/api/workplace", posh.Workplace{
		Name: "Kaveri Textiles Private Limited", Workers: 46, District: "Mysuru",
	}); status != http.StatusOK {
		t.Fatalf("PUT /api/workplace = %d: %s", status, body)
	}
	for _, kind := range []string{"ic-order", "policy", "notice", "annual"} {
		response, err := server.Client().Get(server.URL + "/api/document?kind=" + kind + "&asOf=2026-06-01&year=2026")
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", kind, response.StatusCode, body)
		}
		if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
			t.Errorf("%s came back as %q", kind, got)
		}
		if !strings.Contains(flatten(string(body)), "not legal advice") {
			t.Errorf("%s does not say it is not legal advice", kind)
		}
		if !strings.Contains(string(body), "Kaveri Textiles Private Limited") {
			t.Errorf("%s does not name the employer", kind)
		}
	}
	if status, _ := get(t, server, "/api/document?kind=affidavit"); status != http.StatusBadRequest {
		t.Error("a document this tool does not write was served")
	}

	response, err := server.Client().Get(server.URL + "/api/document?kind=annual&year=2026&download=1")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if got := response.Header.Get("Content-Disposition"); !strings.Contains(got, "annual-report-2026.txt") {
		t.Errorf("Content-Disposition = %q", got)
	}
}

func TestAnnualDefaultsToTheYearThatIsActuallyDue(t *testing.T) {
	server := testServer(t)
	status, body := get(t, server, "/api/annual")
	if status != http.StatusOK {
		t.Fatalf("GET /api/annual = %d: %s", status, body)
	}
	var a posh.Annual
	if err := json.Unmarshal(body, &a); err != nil {
		t.Fatal(err)
	}
	if a.Year != posh.Today().Year-1 {
		t.Errorf("the default report is for %d, want %d", a.Year, posh.Today().Year-1)
	}
}

func TestEditsReachTheDataFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "register.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	ui, err := fs.Sub(webFiles, "web")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewServer(store, ui))
	defer server.Close()

	if status, body := send(t, server, http.MethodPut, "/api/awareness", posh.Awareness{
		On: posh.MustParseDate("2026-02-10"), Kind: "All-staff workshop", Participants: 42,
	}); status != http.StatusOK {
		t.Fatalf("PUT /api/awareness = %d: %s", status, body)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "All-staff workshop") {
		t.Error("the edit did not reach the data file")
	}

	if status, _ := send(t, server, http.MethodDelete, "/api/awareness?on=2026-02-10&kind=All-staff+workshop", nil); status != http.StatusOK {
		t.Error("the entry could not be deleted")
	}
	if status, _ := send(t, server, http.MethodDelete, "/api/awareness?on=2026-02-10&kind=Nothing", nil); status != http.StatusNotFound {
		t.Error("deleting an entry that is not there did not return 404")
	}
}
