package posh

import (
	"encoding/json"
	"strings"
	"testing"
)

func sheBoxFinding(c CommitteeCheck) (Finding, bool) {
	for _, f := range c.Findings {
		if strings.Contains(f.Title, "SHe-Box") {
			return f, true
		}
	}
	return Finding{}, false
}

func TestSheBoxIsAWarningNeverAGap(t *testing.T) {
	r := seeded(t)
	asOf := MustParseDate("2026-06-01")
	check := r.Committee(asOf)
	f, ok := sheBoxFinding(check)
	if !ok || f.Severity != Warning || !strings.Contains(f.Detail, SheBoxPortal) || f.Provision != SheBoxBasis {
		t.Fatalf("blank registration: %+v %v", f, ok)
	}
	// Not a duty in the Act, so it does not turn a sound Committee unsound.
	if !check.Compliant {
		t.Fatalf("SHe-Box blocked the check: %+v", check.Findings)
	}

	// Registered on the day checked counts; a date after it does not yet.
	r.Workplace.SheBoxOn, r.Workplace.SheBoxRef = asOf, "SHB/KA/0042"
	if f, _ := sheBoxFinding(r.Committee(asOf)); f.Severity != Met || !strings.Contains(f.Detail, "SHB/KA/0042") {
		t.Fatalf("registered that day: %+v", f)
	}
	if f, _ := sheBoxFinding(r.Committee(MustParseDate("2026-05-31"))); f.Severity != Warning {
		t.Fatalf("the day before registering: %+v", f)
	}
}

func TestSheBoxSilentBelowTheThresholdWithNoCommittee(t *testing.T) {
	r := New()
	r.Workplace.Workers = 6
	if f, ok := sheBoxFinding(r.Committee(MustParseDate("2026-06-01"))); ok {
		t.Fatalf("no Committee required or seated, yet: %+v", f)
	}
}

func TestSheBoxInTheDocumentsAndTheAnnualReport(t *testing.T) {
	r := seeded(t)
	on := MustParseDate("2026-06-01")
	for name, text := range map[string]string{"order": r.ICOrder(on), "policy": r.Policy(on)} {
		if !has(text, "[Register your Internal Committee on the SHe-Box portal, shebox.wcd.gov.in.") || !has(text, "check the notice for your place") {
			t.Errorf("%s does not carry the step", name)
		}
	}
	if !hasNote(r.AnnualFor(2026), "No SHe-Box registration is recorded") {
		t.Error("annual notes do not flag the missing registration")
	}
	r.Workplace.SheBoxOn, r.Workplace.SheBoxRef = MustParseDate("2026-02-10"), "SHB/KA/0042"
	if !has(r.ICOrder(on), "registered on the SHe-Box portal (shebox.wcd.gov.in), on 10 February 2026, reference SHB/KA/0042") {
		t.Errorf("order does not state the registration:\n%s", r.ICOrder(on))
	}
	if hasNote(r.AnnualFor(2026), "SHe-Box") {
		t.Error("annual notes flag a recorded registration")
	}
}

func TestAFileSavedBeforeSheBoxStillOpens(t *testing.T) {
	var r Register
	if err := json.Unmarshal([]byte(`{"workplace":{"name":"Kaveri","workers":46,"icOrderRef":"X/1"},"members":[],"cases":[],"awareness":[]}`), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Workplace.SheBoxOn.Zero() || r.Workplace.SheBoxRef != "" || r.Workplace.ICOrderRef != "X/1" {
		t.Fatalf("old file read as %+v", r.Workplace)
	}
}

func TestSheBoxInADocumentDatedBeforeTheRegistration(t *testing.T) {
	r := seeded(t)
	r.Workplace.SheBoxOn, r.Workplace.SheBoxRef = MustParseDate("2026-07-10"), "SHB/KA/0042"
	// An order or policy dated before the registration must not state it.
	early := MustParseDate("2026-06-01")
	for name, text := range map[string]string{"order": r.ICOrder(early), "policy": r.Policy(early)} {
		if has(text, "is registered on the SHe-Box portal") || !has(text, "[Register your Internal Committee on the SHe-Box portal") {
			t.Errorf("%s dated 1 June 2026 states a registration of 10 July 2026", name)
		}
	}
	if late := r.ICOrder(MustParseDate("2026-07-10")); !has(late, "registered on the SHe-Box portal (shebox.wcd.gov.in), on 10 July 2026") {
		t.Errorf("order dated on the registration day:\n%s", late)
	}
}
