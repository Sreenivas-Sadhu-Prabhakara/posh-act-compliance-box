package posh

import (
	"strings"
	"testing"
)

// properCommittee is the smallest Committee that satisfies section 4(2) and
// 4(4) on the default parameters: a woman Presiding Officer, two employee
// Members and an external Member, with at least half of the four being women.
func properCommittee() []Member {
	return []Member{
		{Name: "Asha Rao", Role: PresidingOfficer, Designation: "General Manager", Woman: true, NominatedOn: MustParseDate("2026-01-01")},
		{Name: "Beena Kurup", Role: EmployeeMember, Designation: "Accounts", Woman: true, NominatedOn: MustParseDate("2026-01-01")},
		{Name: "Chandran Nair", Role: EmployeeMember, Designation: "Plant", NominatedOn: MustParseDate("2026-01-01")},
		{Name: "Deepa Menon", Role: ExternalMember, Organisation: "Sakhi Resource Centre", Woman: true, NominatedOn: MustParseDate("2026-01-01")},
	}
}

func findings(check CommitteeCheck, severity Severity) []Finding {
	var out []Finding
	for _, f := range check.Findings {
		if f.Severity == severity {
			out = append(out, f)
		}
	}
	return out
}

func mentions(check CommitteeCheck, severity Severity, substring string) bool {
	for _, f := range findings(check, severity) {
		if strings.Contains(strings.ToLower(f.Title+" "+f.Detail), strings.ToLower(substring)) {
			return true
		}
	}
	return false
}

func TestProperCommitteePasses(t *testing.T) {
	check := CheckCommittee(properCommittee(), 40, DefaultParams(), MustParseDate("2026-06-01"))
	if !check.Compliant {
		t.Fatalf("a properly constituted Committee reported gaps: %+v", findings(check, Gap))
	}
	if len(check.Seated) != 4 {
		t.Errorf("%d Members seated, want 4", len(check.Seated))
	}
	if !check.Required {
		t.Error("an IC should be mandatory at 40 workers")
	}
	// Four Members against a quorum of three leaves a margin of one, so there
	// should be no warning about the quorum.
	if mentions(check, Warning, "quorum") {
		t.Error("warned about the quorum with a margin of one")
	}
}

func TestMissingExternalMemberIsAGap(t *testing.T) {
	// The seat most often left empty, and the one that makes a Committee
	// improperly constituted however well the rest of it works.
	members := properCommittee()[:3]
	check := CheckCommittee(members, 40, DefaultParams(), MustParseDate("2026-06-01"))
	if check.Compliant {
		t.Fatal("a Committee with no external Member passed")
	}
	if !mentions(check, Gap, "external") {
		t.Errorf("no gap mentions the external Member: %+v", findings(check, Gap))
	}
	// Three Members is exactly the quorum, so it should also warn about the
	// margin.
	if !mentions(check, Warning, "quorum") {
		t.Error("a Committee the size of the quorum did not warn about it")
	}
}

func TestPresidingOfficerMustBeAWoman(t *testing.T) {
	members := properCommittee()
	members[0] = Member{Name: "Eshwar Pillai", Role: PresidingOfficer, Designation: "General Manager", NominatedOn: MustParseDate("2026-01-01")}
	check := CheckCommittee(members, 40, DefaultParams(), MustParseDate("2026-06-01"))
	if check.Compliant {
		t.Fatal("a Committee with a man as Presiding Officer passed")
	}
	if !mentions(check, Gap, "not a woman") {
		t.Errorf("gaps were %+v", findings(check, Gap))
	}
}

func TestNoPresidingOfficerAndTwoPresidingOfficers(t *testing.T) {
	none := CheckCommittee(properCommittee()[1:], 40, DefaultParams(), MustParseDate("2026-06-01"))
	if !mentions(none, Gap, "no presiding officer") {
		t.Errorf("an empty chair was not reported: %+v", findings(none, Gap))
	}

	two := append(properCommittee(), Member{Name: "Fatima Sheikh", Role: PresidingOfficer, Woman: true, NominatedOn: MustParseDate("2026-01-01")})
	check := CheckCommittee(two, 40, DefaultParams(), MustParseDate("2026-06-01"))
	if !mentions(check, Gap, "more than one presiding officer") {
		t.Errorf("two chairs were not reported: %+v", findings(check, Gap))
	}
}

func TestWomensShareRoundsUp(t *testing.T) {
	// One-half of five Members is three, not two: a share is a floor, and
	// rounding it down would let a Committee of five sit with two women.
	p := DefaultParams()
	if got := p.MinWomenMembers(5); got != 3 {
		t.Errorf("MinWomenMembers(5) = %d, want 3", got)
	}
	if got := p.MinWomenMembers(4); got != 2 {
		t.Errorf("MinWomenMembers(4) = %d, want 2", got)
	}
	if got := p.MinWomenMembers(0); got != 0 {
		t.Errorf("MinWomenMembers(0) = %d, want 0", got)
	}

	members := append(properCommittee(),
		Member{Name: "Ganesh Iyer", Role: EmployeeMember, NominatedOn: MustParseDate("2026-01-01")})
	// Five Members, three of them women: still met.
	if check := CheckCommittee(members, 40, p, MustParseDate("2026-06-01")); !check.Compliant {
		t.Errorf("five Members with three women reported gaps: %+v", findings(check, Gap))
	}
	// Six Members, three of them women: exactly half, still met.
	members = append(members, Member{Name: "Hari Das", Role: EmployeeMember, NominatedOn: MustParseDate("2026-01-01")})
	if check := CheckCommittee(members, 40, p, MustParseDate("2026-06-01")); !check.Compliant {
		t.Errorf("six Members with three women reported gaps: %+v", findings(check, Gap))
	}
	// Seven Members, three of them women: below half.
	members = append(members, Member{Name: "Ismail Khan", Role: EmployeeMember, NominatedOn: MustParseDate("2026-01-01")})
	check := CheckCommittee(members, 40, p, MustParseDate("2026-06-01"))
	if check.Compliant {
		t.Fatal("seven Members with three women passed the women's share")
	}
	if !mentions(check, Gap, "too few women") {
		t.Errorf("gaps were %+v", findings(check, Gap))
	}
}

func TestExpiredTermUnseatsAMember(t *testing.T) {
	p := DefaultParams()
	members := properCommittee()
	// Section 4(3) caps a term at three years from nomination. On the default
	// parameters a Member nominated on 1 January 2026 with no end date
	// recorded sits until 1 January 2029 and not a day longer.
	check := CheckCommittee(members, 40, p, MustParseDate("2029-01-01"))
	if !check.Compliant {
		t.Errorf("the last day of the term reported gaps: %+v", findings(check, Gap))
	}
	if len(check.Seated) != 4 {
		t.Errorf("%d Members seated on the last day of the term, want 4", len(check.Seated))
	}

	after := CheckCommittee(members, 40, p, MustParseDate("2029-01-02"))
	if after.Compliant {
		t.Fatal("the whole Committee's terms had run out and the check passed")
	}
	if len(after.Seated) != 0 {
		t.Errorf("%d Members seated after their terms ran out, want 0", len(after.Seated))
	}
	if !mentions(after, Gap, "term has run out") {
		t.Errorf("gaps were %+v", findings(after, Gap))
	}
	if !mentions(after, Gap, "no internal committee") {
		t.Error("an unseated Committee was not reported as no Committee at all")
	}
}

func TestTermEndingSoonIsAWarningNotAGap(t *testing.T) {
	p := DefaultParams() // warns 60 days out
	members := properCommittee()
	check := CheckCommittee(members, 40, p, MustParseDate("2028-12-01"))
	if !check.Compliant {
		t.Errorf("a term ending in a month was treated as a gap: %+v", findings(check, Gap))
	}
	if !mentions(check, Warning, "term ends soon") {
		t.Errorf("no warning about a term ending in a month: %+v", findings(check, Warning))
	}
}

func TestTermLongerThanTheActAllows(t *testing.T) {
	members := properCommittee()
	members[0].TermEndsOn = MustParseDate("2032-01-01") // six years
	check := CheckCommittee(members, 40, DefaultParams(), MustParseDate("2026-06-01"))
	if check.Compliant {
		t.Fatal("a six-year term passed")
	}
	if !mentions(check, Gap, "longer than the act allows") {
		t.Errorf("gaps were %+v", findings(check, Gap))
	}
}

func TestBelowTheThresholdNoICIsRequired(t *testing.T) {
	check := CheckCommittee(nil, 6, DefaultParams(), MustParseDate("2026-06-01"))
	if !check.LocalCommittee {
		t.Error("at six workers a complaint should go to the Local Committee")
	}
	if !check.Compliant {
		t.Errorf("no Committee at six workers was reported as a gap: %+v", findings(check, Gap))
	}
	// At the threshold itself it becomes mandatory.
	at := CheckCommittee(nil, 10, DefaultParams(), MustParseDate("2026-06-01"))
	if !at.Required || at.Compliant {
		t.Error("at ten workers an IC is mandatory and its absence is a gap")
	}
}

func TestNominationNotYetEffective(t *testing.T) {
	members := properCommittee()
	members = append(members, Member{Name: "Jaya Bhat", Role: EmployeeMember, Woman: true, NominatedOn: MustParseDate("2026-09-01")})
	check := CheckCommittee(members, 40, DefaultParams(), MustParseDate("2026-06-01"))
	if len(check.Seated) != 4 {
		t.Errorf("%d Members seated, want 4 — a future nomination is not seated yet", len(check.Seated))
	}
	if !mentions(check, Warning, "not yet effective") {
		t.Errorf("warnings were %+v", findings(check, Warning))
	}
}

func TestMemberValidate(t *testing.T) {
	good := properCommittee()[0]
	if err := good.Validate(); err != nil {
		t.Errorf("a good Member was rejected: %v", err)
	}
	for _, c := range []struct {
		name string
		edit func(*Member)
	}{
		{"no name", func(m *Member) { m.Name = "  " }},
		{"no role", func(m *Member) { m.Role = "chairperson" }},
		{"no nomination date", func(m *Member) { m.NominatedOn = Date{} }},
		{"term before nomination", func(m *Member) { m.TermEndsOn = MustParseDate("2025-01-01") }},
	} {
		m := good
		c.edit(&m)
		if err := m.Validate(); err == nil {
			t.Errorf("%s was accepted", c.name)
		}
	}
	// An external Member without an organisation: the Act requires the seat to
	// be filled from somewhere identifiable, so the tool asks where from.
	external := Member{Name: "Kavita Shah", Role: ExternalMember, Woman: true, NominatedOn: MustParseDate("2026-01-01")}
	if err := external.Validate(); err == nil {
		t.Error("an external Member with no organisation was accepted")
	}
}
