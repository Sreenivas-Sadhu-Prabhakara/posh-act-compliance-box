package posh

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Workplace is who the employer is, as the documents this tool writes have to
// name them. Section 2(o) defines "workplace" widely and section 4(1) requires
// an Internal Committee at every administrative unit or office, so an employer
// with branches runs one copy of this tool, with one data file, per unit.
type Workplace struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Address string `json:"address"`
	// Workers is the number of workers employed at this workplace, which is
	// what the threshold for a mandatory Internal Committee turns on.
	Workers int `json:"workers"`
	// District is the district the workplace is in; the annual report goes to
	// its District Officer, and a complaint goes to its Local Committee where
	// there is no Internal Committee or the complaint is against the employer.
	District        string `json:"district"`
	DistrictOfficer string `json:"districtOfficer"`
	// Signatory is the person who signs the order constituting the Committee
	// and the policy on the employer's behalf.
	Signatory       string `json:"signatory"`
	SignatoryPost   string `json:"signatoryPost"`
	PolicyAdoptedOn Date   `json:"policyAdoptedOn"`
	// ICOrderRef and ICOrderOn are the written order section 4(1) requires.
	ICOrderRef string `json:"icOrderRef"`
	ICOrderOn  Date   `json:"icOrderOn"`
	// SheBoxOn and SheBoxRef record the Internal Committee's registration on
	// the SHe-Box portal (see SheBoxStep). Blank in files saved before
	// 29 December 2026, which is read as "not recorded", never as "registered".
	SheBoxOn  Date   `json:"sheBoxOn"`
	SheBoxRef string `json:"sheBoxRef"`
}

// SheBoxStep is the one place this tool states the SHe-Box registration step.
// It is not a duty in the Act: several States and districts have ordered
// private employers to register their Internal Committee on the portal, so it
// is a warning, never a gap. Notices known on 22 December 2026, from one law
// firm's list (https://www.legal500.com/intelligence/india/employment-and-hr/mwcd-notification-on-she-box-portal):
// Jaipur District Collector (10 or more people, within 15 days of the notice);
// Delhi Department of Women and Child Development (public notice of
// 12 June 2025, all private entities); Karnataka Labour Department (all
// establishments, citing the section 26 penalty); Noida District Probationary
// Officer (over 10 employees); Odisha (more than 10 employees). Background: the
// Supreme Court's orders of 3 December 2024 and 12 August 2025 on district
// surveys, with committee details uploaded to SHe-Box.
const (
	SheBoxPortal = "shebox.wcd.gov.in"
	SheBoxStep   = "Register your Internal Committee on the SHe-Box portal, " + SheBoxPortal + ". Several States and districts have ordered private employers to do this (among them Jaipur, Delhi, Karnataka, Noida and Odisha; Karnataka's notice cites the section 26 penalty); check the notice for your place."
	SheBoxBasis  = "orders of several States and districts, not the Act itself"
)

// Validate checks the little this tool needs to write a usable document.
func (w Workplace) Validate() error {
	if w.Workers < 0 || w.Workers > 10_000_000 {
		return fmt.Errorf("%d is not a number of workers", w.Workers)
	}
	return nil
}

// Awareness is one of the workshops or awareness programmes section 19(c)
// requires the employer to organise, recorded because the annual report has to
// state how many were carried out.
type Awareness struct {
	On           Date   `json:"on"`
	Kind         string `json:"kind"`
	Participants int    `json:"participants"`
	Notes        string `json:"notes"`
}

// Validate checks one entry.
func (a Awareness) Validate() error {
	if a.On.Zero() {
		return errors.New("a workshop or awareness programme needs the date it was held")
	}
	if strings.TrimSpace(a.Kind) == "" {
		return errors.New("say what it was: an orientation for new joiners, an IC training, a workshop for all staff")
	}
	if a.Participants < 0 || a.Participants > 1_000_000 {
		return fmt.Errorf("%d is not a number of participants", a.Participants)
	}
	return nil
}

// Register is everything this tool holds: the workplace, the parameters, the
// Internal Committee, the case register and the record of awareness
// programmes. It is the whole of the data file.
type Register struct {
	Workplace Workplace   `json:"workplace"`
	Params    Params      `json:"params"`
	Members   []Member    `json:"members"`
	Cases     []Case      `json:"cases"`
	Awareness []Awareness `json:"awareness"`
}

// New is an empty register with the Act's own figures as parameters.
func New() *Register {
	return &Register{Params: DefaultParams(), Members: []Member{}, Cases: []Case{}, Awareness: []Awareness{}}
}

// Normalise puts the register in a stable, saveable shape.
func (r *Register) Normalise() {
	r.Params.normalise()
	if r.Members == nil {
		r.Members = []Member{}
	}
	if r.Cases == nil {
		r.Cases = []Case{}
	}
	if r.Awareness == nil {
		r.Awareness = []Awareness{}
	}
	for i := range r.Members {
		r.Members[i].Name = strings.TrimSpace(r.Members[i].Name)
	}
	for i := range r.Cases {
		r.Cases[i].normalise()
	}
	sort.SliceStable(r.Members, func(i, j int) bool {
		if r.Members[i].Role != r.Members[j].Role {
			return roleOrder(r.Members[i].Role) < roleOrder(r.Members[j].Role)
		}
		return r.Members[i].Name < r.Members[j].Name
	})
	sort.SliceStable(r.Cases, func(i, j int) bool {
		if r.Cases[i].ReceivedOn != r.Cases[j].ReceivedOn {
			return r.Cases[j].ReceivedOn.Before(r.Cases[i].ReceivedOn)
		}
		return r.Cases[i].Ref < r.Cases[j].Ref
	})
	sort.SliceStable(r.Awareness, func(i, j int) bool { return r.Awareness[j].On.Before(r.Awareness[i].On) })
}

// PutMember adds a Member or replaces the one with the same name. A name is
// the key because the order constituting the Committee names people, and two
// Members of one small Committee do not share a name; where they would, add the
// initial that the office order would carry anyway.
func (r *Register) PutMember(m Member) error {
	m.Name = strings.TrimSpace(m.Name)
	if err := m.Validate(); err != nil {
		return err
	}
	for i := range r.Members {
		if strings.EqualFold(r.Members[i].Name, m.Name) {
			r.Members[i] = m
			r.Normalise()
			return nil
		}
	}
	r.Members = append(r.Members, m)
	r.Normalise()
	return nil
}

// DeleteMember removes a Member. Deleting is for a row typed in error; a
// Member who has left the Committee is better recorded with the date their
// term ended, because the order that constituted the Committee is a document
// with a history and the register should match it.
func (r *Register) DeleteMember(name string) error {
	name = strings.TrimSpace(name)
	for i := range r.Members {
		if strings.EqualFold(r.Members[i].Name, name) {
			r.Members = append(r.Members[:i], r.Members[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no Member named %q is on the Committee", name)
}

// PutCase adds a case or replaces the one with the same reference.
func (r *Register) PutCase(c Case) error {
	c.normalise()
	if err := c.Validate(); err != nil {
		return err
	}
	for i := range r.Cases {
		if strings.EqualFold(r.Cases[i].Ref, c.Ref) {
			r.Cases[i] = c
			r.Normalise()
			return nil
		}
	}
	r.Cases = append(r.Cases, c)
	r.Normalise()
	return nil
}

// FindCase returns the case with the given reference.
func (r *Register) FindCase(ref string) (Case, bool) {
	for _, c := range r.Cases {
		if strings.EqualFold(c.Ref, strings.TrimSpace(ref)) {
			return c, true
		}
	}
	return Case{}, false
}

// DeleteCase removes a case from the register.
//
// It is here because a reference typed wrongly has to be fixable, and because
// an employer asked to delete a record should be able to. A real case should
// not be deleted: the Committee's own file is the record, and the annual report
// counts rows that are here.
func (r *Register) DeleteCase(ref string) error {
	ref = strings.TrimSpace(ref)
	for i := range r.Cases {
		if strings.EqualFold(r.Cases[i].Ref, ref) {
			r.Cases = append(r.Cases[:i], r.Cases[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no case with reference %q is on the register", ref)
}

// PutAwareness records a workshop or awareness programme, replacing one
// already recorded on the same date with the same description.
func (r *Register) PutAwareness(a Awareness) error {
	a.Kind = strings.TrimSpace(a.Kind)
	if err := a.Validate(); err != nil {
		return err
	}
	for i := range r.Awareness {
		if r.Awareness[i].On == a.On && strings.EqualFold(r.Awareness[i].Kind, a.Kind) {
			r.Awareness[i] = a
			r.Normalise()
			return nil
		}
	}
	r.Awareness = append(r.Awareness, a)
	r.Normalise()
	return nil
}

// DeleteAwareness removes an entry by date and description.
func (r *Register) DeleteAwareness(on Date, kind string) error {
	kind = strings.TrimSpace(kind)
	for i := range r.Awareness {
		if r.Awareness[i].On == on && strings.EqualFold(r.Awareness[i].Kind, kind) {
			r.Awareness = append(r.Awareness[:i], r.Awareness[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("nothing recorded as %q on %s", kind, on)
}

// Committee checks the composition of the Internal Committee on a given day.
//
// The SHe-Box line is added here, not in CheckCommittee, because it is about
// the workplace record rather than the composition, and it is a warning only.
func (r *Register) Committee(asOf Date) CommitteeCheck {
	check := CheckCommittee(r.Members, r.Workplace.Workers, r.Params, asOf)
	if !check.Required && len(check.Seated) == 0 {
		return check
	}
	w := r.Workplace
	if w.SheBoxOn.Zero() || w.SheBoxOn.After(asOf) {
		check.Findings = append(check.Findings, Finding{Warning, "SHe-Box registration not recorded by this date",
			SheBoxStep + " Once registered, record the date and reference under Settings & the rules, The workplace.", SheBoxBasis})
	} else {
		check.Findings = append(check.Findings, Finding{Met, "Registered on SHe-Box",
			fmt.Sprintf("Recorded as registered on %s, reference %s. Keep the details on the portal in step with the Committee.", w.SheBoxOn.Long(), blank(w.SheBoxRef, "not recorded")), SheBoxBasis})
	}
	return check
}

// CaseRow is one line of the case register as the Committee reads it: the case,
// where its clocks stand, and the single next thing that has to happen.
type CaseRow struct {
	Case   Case    `json:"case"`
	Clocks []Clock `json:"clocks"`
	// Next is the clock that is nearest to its deadline and still running: the
	// one thing to do about this case today. It is nil where nothing is running.
	Next *Clock `json:"next"`
	// Overdue counts the clocks past their deadline and not done.
	Overdue int `json:"overdue"`
	// WithinLimitation reports whether the complaint reached the Committee
	// inside the period section 9(1) allows; Known is false where no date of
	// incident was recorded.
	WithinLimitation bool `json:"withinLimitation"`
	LimitationKnown  bool `json:"limitationKnown"`
	LimitationEndsOn Date `json:"limitationEndsOn"`
	// DaysOpen is how long the case has been with the Committee, and
	// BeyondInquiryPeriod is whether that is past the statutory inquiry period
	// — the figure the annual report reports.
	DaysOpen            int  `json:"daysOpen"`
	BeyondInquiryPeriod bool `json:"beyondInquiryPeriod"`
}

// Board is the case register on a given day, the most pressing first: cases
// with an overdue clock, then by how little time is left.
func (r *Register) Board(asOf Date) []CaseRow {
	rows := make([]CaseRow, 0, len(r.Cases))
	for _, c := range r.Cases {
		rows = append(rows, r.row(c, asOf))
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if (a.Overdue > 0) != (b.Overdue > 0) {
			return a.Overdue > 0
		}
		if a.Case.Outcome.Closed() != b.Case.Outcome.Closed() {
			return !a.Case.Outcome.Closed()
		}
		an, bn := 1<<30, 1<<30
		if a.Next != nil {
			an = a.Next.DaysLeft
		}
		if b.Next != nil {
			bn = b.Next.DaysLeft
		}
		if an != bn {
			return an < bn
		}
		return a.Case.Ref < b.Case.Ref
	})
	return rows
}

func (r *Register) row(c Case, asOf Date) CaseRow {
	row := CaseRow{Case: c, Clocks: Clocks(c, r.Params, asOf)}
	row.WithinLimitation, row.LimitationKnown = c.WithinLimitation(r.Params)
	row.LimitationEndsOn = c.LimitationEndsOn(r.Params)

	end := asOf
	if c.Outcome.Closed() && !c.ClosedOn.Zero() {
		end = c.ClosedOn
	}
	row.DaysOpen = DaysBetween(c.ReceivedOn, end)
	row.BeyondInquiryPeriod = !c.Outcome.Closed() && row.DaysOpen > r.Params.InquiryDays

	best := -1
	for i, cl := range row.Clocks {
		// The limitation period is the complainant's, not the Committee's, so
		// it is never the Committee's next action.
		if cl.Name == "Complaint may be made" {
			continue
		}
		if cl.State == ClockOverdue {
			row.Overdue++
		}
		if cl.State != ClockOverdue && cl.State != ClockDueSoon && cl.State != ClockRunning {
			continue
		}
		if best == -1 || cl.DaysLeft < row.Clocks[best].DaysLeft {
			best = i
		}
	}
	if best >= 0 {
		next := row.Clocks[best]
		row.Next = &next
	}
	return row
}

// Counts summarises a board for the strip above it.
type Counts struct {
	Cases         int `json:"cases"`
	Open          int `json:"open"`
	Overdue       int `json:"overdue"`
	BeyondInquiry int `json:"beyondInquiry"`
	Closed        int `json:"closed"`
}

// Summarise counts a board.
func Summarise(rows []CaseRow) Counts {
	var out Counts
	for _, row := range rows {
		out.Cases++
		if row.Case.Outcome.Closed() {
			out.Closed++
		} else {
			out.Open++
		}
		if row.Overdue > 0 {
			out.Overdue++
		}
		if row.BeyondInquiryPeriod {
			out.BeyondInquiry++
		}
	}
	return out
}
