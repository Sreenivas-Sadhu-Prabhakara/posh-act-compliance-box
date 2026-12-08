package posh

import (
	"strings"
	"testing"
)

// yearOfCases builds a register with a year's worth of cases of every shape
// the annual report has to count: one received and closed inside the year, one
// received inside it and still open past the inquiry period, one carried in
// from the year before and closed inside it, and one received after the year
// ended.
func yearOfCases(t *testing.T) *Register {
	t.Helper()
	r := seeded(t)
	cases := []Case{
		{
			Ref: "IC/2026/01", IncidentOn: MustParseDate("2026-02-01"), ReceivedOn: MustParseDate("2026-02-10"),
			InquiryCompletedOn: MustParseDate("2026-04-20"), ReportToEmployerOn: MustParseDate("2026-04-28"),
			EmployerActedOn: MustParseDate("2026-05-20"), Outcome: OutcomeUpheld,
			ActionTaken: "written warning and transfer", ClosedOn: MustParseDate("2026-05-20"),
		},
		{
			Ref: "IC/2026/02", IncidentOn: MustParseDate("2026-06-01"), ReceivedOn: MustParseDate("2026-06-05"),
			Outcome: OutcomePending,
		},
		{
			Ref: "IC/2025/07", IncidentOn: MustParseDate("2025-11-01"), ReceivedOn: MustParseDate("2025-11-20"),
			Outcome: OutcomeNotProved, ActionTaken: "no action; allegation not proved",
			InquiryCompletedOn: MustParseDate("2026-01-20"), ReportToEmployerOn: MustParseDate("2026-01-28"),
			ClosedOn: MustParseDate("2026-02-05"),
		},
		{
			Ref: "IC/2027/01", IncidentOn: MustParseDate("2027-01-05"), ReceivedOn: MustParseDate("2027-01-10"),
			Outcome: OutcomePending,
		},
	}
	for _, c := range cases {
		if err := r.PutCase(c); err != nil {
			t.Fatalf("PutCase(%s): %v", c.Ref, err)
		}
	}
	for _, a := range []Awareness{
		{On: MustParseDate("2026-02-10"), Kind: "All-staff workshop", Participants: 42},
		{On: MustParseDate("2026-08-14"), Kind: "IC orientation programme", Participants: 4},
		{On: MustParseDate("2025-09-01"), Kind: "All-staff workshop", Participants: 38},
	} {
		if err := r.PutAwareness(a); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func TestAnnualReportFigures(t *testing.T) {
	a := yearOfCases(t).AnnualFor(2026)

	if a.Received != 2 {
		t.Errorf("received = %d, want 2 (the two complaints that arrived in 2026)", a.Received)
	}
	if a.Disposed != 2 {
		t.Errorf("disposed of = %d, want 2 (one received in the year, one carried in)", a.Disposed)
	}
	if a.CarriedIn != 1 {
		t.Errorf("carried in = %d, want 1", a.CarriedIn)
	}
	if a.PendingTotal != 1 {
		t.Errorf("pending at the year end = %d, want 1", a.PendingTotal)
	}
	// IC/2026/02 arrived on 5 June and was still open on 31 December: 209 days,
	// well past ninety. That is the figure section 21's report turns on.
	if a.PendingBeyondInquiryPeriod != 1 {
		t.Errorf("pending past the inquiry period = %d, want 1", a.PendingBeyondInquiryPeriod)
	}
	if a.Workshops != 2 {
		t.Errorf("workshops = %d, want 2 — the 2025 one belongs to 2025", a.Workshops)
	}
	if a.WorkshopParticipants != 46 {
		t.Errorf("participants = %d, want 46", a.WorkshopParticipants)
	}
	if len(a.ActionsTaken) != 2 {
		t.Errorf("actions taken = %v, want two lines", a.ActionsTaken)
	}
	if a.DueOn.String() != "2027-01-31" {
		t.Errorf("due on %s, want 2027-01-31 on the default setting", a.DueOn)
	}
	if a.From.String() != "2026-01-01" || a.To.String() != "2026-12-31" {
		t.Errorf("the year ran %s to %s", a.From, a.To)
	}
}

func TestAnnualReportReconciles(t *testing.T) {
	// Carried in, plus received, less disposed of, is what is left open. A
	// report that does not satisfy that identity has a date missing, and the
	// tool says so rather than letting the District Officer find it.
	a := yearOfCases(t).AnnualFor(2026)
	if got := a.CarriedIn + a.Received - a.Disposed; got != a.PendingTotal {
		t.Errorf("%d + %d - %d = %d, but %d are open", a.CarriedIn, a.Received, a.Disposed, got, a.PendingTotal)
	}
	for _, note := range a.Notes {
		if strings.Contains(note, "do not reconcile") {
			t.Errorf("a reconciling report complained of not reconciling: %s", note)
		}
	}
}

func TestAnnualReportCountsNothingInAQuietYear(t *testing.T) {
	a := seeded(t).AnnualFor(2026)
	if a.Received != 0 || a.Disposed != 0 || a.PendingTotal != 0 {
		t.Errorf("a quiet year counted %+v", a)
	}
	// A nought is a real answer and the report has to carry it. What it must
	// not do is pass over the fact that no awareness programme happened.
	if !hasNote(a, "No workshop or awareness programme") {
		t.Errorf("a year with no workshop did not say so: %v", a.Notes)
	}
}

func TestAnnualReportFlagsAMissingNatureOfAction(t *testing.T) {
	r := seeded(t)
	if err := r.PutCase(Case{
		Ref: "IC/2026/01", IncidentOn: MustParseDate("2026-02-01"), ReceivedOn: MustParseDate("2026-02-10"),
		Outcome: OutcomeUpheld, ClosedOn: MustParseDate("2026-05-20"),
	}); err != nil {
		t.Fatal(err)
	}
	a := r.AnnualFor(2026)
	if a.Disposed != 1 {
		t.Fatalf("disposed of = %d", a.Disposed)
	}
	if !hasNote(a, "no nature of action is recorded") {
		t.Errorf("notes = %v", a.Notes)
	}
}

func TestAnnualReportFlagsAnImproperCommitteeAndAMissingDistrictOfficer(t *testing.T) {
	r := New()
	r.Workplace = Workplace{Name: "Nobody Ltd", Workers: 30}
	a := r.AnnualFor(2026)
	if !hasNote(a, "not properly constituted") {
		t.Errorf("a register with no Committee at all did not say so: %v", a.Notes)
	}
	if !hasNote(a, "No District Officer is recorded") {
		t.Errorf("notes = %v", a.Notes)
	}
}

func TestAnnualReportBreakdown(t *testing.T) {
	a := yearOfCases(t).AnnualFor(2026)
	total := 0
	for _, row := range a.Breakdown {
		if row.Label == "" {
			t.Errorf("an outcome has no label: %+v", row)
		}
		total += row.Count
	}
	if total != a.Disposed {
		t.Errorf("the breakdown sums to %d but %d cases were disposed of", total, a.Disposed)
	}
}

func hasNote(a Annual, substring string) bool {
	for _, note := range a.Notes {
		if strings.Contains(note, substring) {
			return true
		}
	}
	return false
}
