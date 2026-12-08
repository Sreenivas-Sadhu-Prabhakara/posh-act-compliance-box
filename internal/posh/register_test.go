package posh

import (
	"encoding/json"
	"strings"
	"testing"
)

func seeded(t *testing.T) *Register {
	t.Helper()
	r := New()
	r.Workplace = Workplace{
		Name: "Kaveri Textiles Private Limited", Workers: 46,
		District: "Mysuru", DistrictOfficer: "Deputy Commissioner, Mysuru District",
		Signatory: "S. Prakash", SignatoryPost: "Managing Director",
		ICOrderRef: "KTPL/HR/IC/2026/01", ICOrderOn: MustParseDate("2026-01-01"),
	}
	for _, m := range properCommittee() {
		if err := r.PutMember(m); err != nil {
			t.Fatalf("PutMember(%s): %v", m.Name, err)
		}
	}
	return r
}

func TestPutMemberReplacesByName(t *testing.T) {
	r := seeded(t)
	if len(r.Members) != 4 {
		t.Fatalf("%d Members", len(r.Members))
	}
	updated := properCommittee()[0]
	updated.Designation = "Chief Operating Officer"
	if err := r.PutMember(updated); err != nil {
		t.Fatal(err)
	}
	if len(r.Members) != 4 {
		t.Fatalf("replacing a Member made %d of them", len(r.Members))
	}
	for _, m := range r.Members {
		if m.Name == "Asha Rao" && m.Designation != "Chief Operating Officer" {
			t.Error("the replacement did not take")
		}
	}
	if err := r.DeleteMember("Nobody At All"); err == nil {
		t.Error("deleting a Member who is not there succeeded")
	}
	if err := r.DeleteMember("asha rao"); err != nil {
		t.Errorf("deleting by a differently cased name failed: %v", err)
	}
	if len(r.Members) != 3 {
		t.Errorf("%d Members after a delete", len(r.Members))
	}
}

func TestPutCaseReplacesByRefAndRejectsBadRows(t *testing.T) {
	r := seeded(t)
	if err := r.PutCase(freshCase()); err != nil {
		t.Fatal(err)
	}
	if err := r.PutCase(freshCase()); err != nil {
		t.Fatal(err)
	}
	if len(r.Cases) != 1 {
		t.Fatalf("the same reference twice made %d cases", len(r.Cases))
	}
	bad := freshCase()
	bad.ReceivedOn = Date{}
	if err := r.PutCase(bad); err == nil {
		t.Error("a case with no date of receipt was accepted")
	}
	if len(r.Cases) != 1 {
		t.Error("a rejected case still changed the register")
	}
	if _, ok := r.FindCase("ic/2026/01"); !ok {
		t.Error("a case could not be found by a differently cased reference")
	}
	if err := r.DeleteCase("IC/2026/99"); err == nil {
		t.Error("deleting a case that is not there succeeded")
	}
}

func TestBoardPutsTheOverdueCaseFirst(t *testing.T) {
	r := seeded(t)
	// One case comfortably inside its clocks, one well past the inquiry period.
	fresh := freshCase()
	fresh.Ref = "IC/2026/02"
	fresh.IncidentOn = MustParseDate("2026-06-01")
	fresh.ReceivedOn = MustParseDate("2026-06-02")
	fresh.CopyToRespondentOn = MustParseDate("2026-06-03")
	fresh.RespondentReplyOn = MustParseDate("2026-06-08")

	stale := freshCase() // received 2 March
	stale.CopyToRespondentOn = MustParseDate("2026-03-03")
	stale.RespondentReplyOn = MustParseDate("2026-03-10")

	for _, c := range []Case{fresh, stale} {
		if err := r.PutCase(c); err != nil {
			t.Fatal(err)
		}
	}

	rows := r.Board(MustParseDate("2026-06-15"))
	if len(rows) != 2 {
		t.Fatalf("%d rows", len(rows))
	}
	if rows[0].Case.Ref != "IC/2026/01" {
		t.Errorf("the board leads with %s, want the overdue IC/2026/01", rows[0].Case.Ref)
	}
	if rows[0].Overdue == 0 {
		t.Error("the stale case reports no overdue clock")
	}
	if !rows[0].BeyondInquiryPeriod {
		t.Error("a case open 105 days is not flagged as past the inquiry period")
	}
	if rows[1].BeyondInquiryPeriod {
		t.Error("a case open 13 days was flagged as past the inquiry period")
	}
	if rows[1].DaysOpen != 13 {
		t.Errorf("DaysOpen = %d, want 13", rows[1].DaysOpen)
	}

	counts := Summarise(rows)
	if counts.Cases != 2 || counts.Open != 2 || counts.Overdue != 1 || counts.BeyondInquiry != 1 || counts.Closed != 0 {
		t.Errorf("counts = %+v", counts)
	}
}

func TestNextActionIsNeverTheComplainantsOwnDeadline(t *testing.T) {
	// The limitation period is the complainant's, not the Committee's. If it
	// were allowed to be "next", every new case would tell the Committee its
	// next job was to wait for a complaint it already had.
	r := seeded(t)
	c := freshCase()
	if err := r.PutCase(c); err != nil {
		t.Fatal(err)
	}
	row := r.Board(MustParseDate("2026-03-02"))[0]
	if row.Next == nil {
		t.Fatal("no next action on a fresh case")
	}
	if row.Next.Name != "Copy of the complaint to the respondent" {
		t.Errorf("next action is %q", row.Next.Name)
	}
}

func TestClosedCaseStopsCounting(t *testing.T) {
	r := seeded(t)
	c := freshCase()
	c.InquiryCompletedOn = MustParseDate("2026-05-20")
	c.ReportToEmployerOn = MustParseDate("2026-05-25")
	c.EmployerActedOn = MustParseDate("2026-06-10")
	c.Outcome = OutcomeUpheld
	c.ActionTaken = "written warning and transfer"
	c.ClosedOn = MustParseDate("2026-06-10")
	if err := r.PutCase(c); err != nil {
		t.Fatal(err)
	}
	row := r.Board(MustParseDate("2027-01-01"))[0]
	if row.BeyondInquiryPeriod {
		t.Error("a closed case was counted as pending past the inquiry period")
	}
	if row.DaysOpen != 100 {
		t.Errorf("DaysOpen = %d, want 100 — measured to the closing date, not to today", row.DaysOpen)
	}
}

func TestAwarenessRecord(t *testing.T) {
	r := seeded(t)
	a := Awareness{On: MustParseDate("2026-02-10"), Kind: "All-staff workshop", Participants: 42}
	if err := r.PutAwareness(a); err != nil {
		t.Fatal(err)
	}
	a.Participants = 44
	if err := r.PutAwareness(a); err != nil {
		t.Fatal(err)
	}
	if len(r.Awareness) != 1 {
		t.Fatalf("%d entries after replacing one", len(r.Awareness))
	}
	if r.Awareness[0].Participants != 44 {
		t.Error("the replacement did not take")
	}
	if err := r.PutAwareness(Awareness{Kind: "IC orientation"}); err == nil {
		t.Error("an entry with no date was accepted")
	}
	if err := r.PutAwareness(Awareness{On: MustParseDate("2026-02-10")}); err == nil {
		t.Error("an entry with no description was accepted")
	}
	if err := r.DeleteAwareness(MustParseDate("2026-02-10"), "all-staff workshop"); err != nil {
		t.Errorf("delete failed: %v", err)
	}
	if len(r.Awareness) != 0 {
		t.Error("the entry survived its deletion")
	}
}

func TestRegisterSurvivesJSONRoundTrip(t *testing.T) {
	r := seeded(t)
	if err := r.PutCase(freshCase()); err != nil {
		t.Fatal(err)
	}
	if err := r.PutAwareness(Awareness{On: MustParseDate("2026-02-10"), Kind: "All-staff workshop", Participants: 42}); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	// The register is the one file a confidentiality breach would come out of.
	// A name of a complainant or a respondent has no field to live in, and
	// this test is here to fail if somebody adds one.
	for _, forbidden := range []string{"complainant", "respondent\":", "aggrieved", "witness"} {
		if strings.Contains(strings.ToLower(string(raw)), forbidden) {
			t.Errorf("the data file has a field holding %q — identities do not belong in this file", forbidden)
		}
	}

	var back Register
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	back.Normalise()
	if len(back.Members) != 4 || len(back.Cases) != 1 || len(back.Awareness) != 1 {
		t.Fatalf("round trip gave %d Members, %d cases, %d awareness entries", len(back.Members), len(back.Cases), len(back.Awareness))
	}
	if paramsJSON(t, back.Params) != paramsJSON(t, r.Params) {
		t.Error("the parameters changed over a round trip")
	}
	if back.Cases[0].ReceivedOn != MustParseDate("2026-03-02") {
		t.Error("a case date changed over a round trip")
	}
}

// paramsJSON renders Params for comparison; the slices inside it make == unusable.
func paramsJSON(t *testing.T, p Params) string {
	t.Helper()
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestNormaliseFillsParamsFromAnOlderDataFile(t *testing.T) {
	// A data file written before a parameter existed has a nought in it. A
	// nought-day inquiry period would make every case overdue the moment it
	// was received, so normalise fills the default instead.
	var r Register
	if err := json.Unmarshal([]byte(`{"params":{"weeklyOff":[0]}}`), &r); err != nil {
		t.Fatal(err)
	}
	r.Normalise()
	if r.Params.InquiryDays != 90 {
		t.Errorf("InquiryDays = %d, want the default 90", r.Params.InquiryDays)
	}
	if r.Params.MinWorkersForIC != 10 {
		t.Errorf("MinWorkersForIC = %d, want the default 10", r.Params.MinWorkersForIC)
	}
	if err := r.Params.Validate(); err != nil {
		t.Errorf("the filled parameters do not validate: %v", err)
	}
}

func TestParamsValidate(t *testing.T) {
	if err := DefaultParams().Validate(); err != nil {
		t.Fatalf("the defaults do not validate: %v", err)
	}
	for _, c := range []struct {
		name string
		edit func(*Params)
	}{
		{"a nought-day inquiry period", func(p *Params) { p.InquiryDays = 0 }},
		{"a negative limitation period", func(p *Params) { p.ComplaintLimitMonths = -3 }},
		{"a week with no working day", func(p *Params) { p.WeeklyOff = []int{0, 1, 2, 3, 4, 5, 6} }},
		{"a weekday that is not one", func(p *Params) { p.WeeklyOff = []int{7} }},
		{"a 31 February annual due date", func(p *Params) { p.AnnualDueMonth, p.AnnualDueDay = 2, 31 }},
		{"a women's share over one", func(p *Params) { p.WomenShareNumerator = 3 }},
		{"a holiday with no date", func(p *Params) { p.Holidays = []Date{{}} }},
		{"a term-warning period of a decade", func(p *Params) { p.TermWarnDays = 4000 }},
	} {
		p := DefaultParams()
		c.edit(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s was accepted", c.name)
		}
	}

	// An amended period must be accepted: the tool must not stand between the
	// owner and the law as it stands.
	amended := DefaultParams()
	amended.InquiryDays = 120
	amended.ComplaintLimitMonths = 6
	if err := amended.Validate(); err != nil {
		t.Errorf("an amended set of periods was refused: %v", err)
	}
}

func TestCitationsCoverEveryDefault(t *testing.T) {
	// Every figure the tool counts with has to be traceable to something, and
	// anything that is not in the Act has to be marked as practice rather than
	// dressed up as law.
	citations := Citations()
	if len(citations) < 15 {
		t.Fatalf("only %d citations", len(citations))
	}
	for _, c := range citations {
		if strings.TrimSpace(c.Provision) == "" {
			t.Errorf("%s has no provision recorded", c.Field)
		}
		if c.Confidence != Confident && c.Confidence != Practice {
			t.Errorf("%s has confidence %q", c.Field, c.Confidence)
		}
		if c.Confidence == Practice && strings.Contains(c.Provision, "section") {
			t.Errorf("%s is marked as practice but cites a section: %q", c.Field, c.Provision)
		}
	}
}
