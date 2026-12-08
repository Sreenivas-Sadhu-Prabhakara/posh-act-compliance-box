package posh

import "testing"

// freshCase is a complaint received the day after the incident, with nothing
// done about it yet.
func freshCase() Case {
	c := Case{
		Ref:        "IC/2026/01",
		IncidentOn: MustParseDate("2026-03-01"),
		ReceivedOn: MustParseDate("2026-03-02"),
		Category:   "verbal conduct of a sexual nature",
	}
	c.normalise()
	return c
}

func clockNamed(clocks []Clock, name string) (Clock, bool) {
	for _, cl := range clocks {
		if cl.Name == name {
			return cl, true
		}
	}
	return Clock{}, false
}

func TestInquiryClockIsNinetyDaysFromReceipt(t *testing.T) {
	// Section 11(4): the inquiry shall be completed within ninety days. This is
	// the clock the whole tool exists for, so it is pinned to a date.
	p := DefaultParams()
	clocks := Clocks(freshCase(), p, MustParseDate("2026-03-02"))
	inquiry, ok := clockNamed(clocks, "Inquiry to be completed")
	if !ok {
		t.Fatal("no inquiry clock")
	}
	if inquiry.Due.String() != "2026-05-31" {
		t.Errorf("ninety days from 2 March 2026 = %s, want 2026-05-31", inquiry.Due)
	}
	if inquiry.DaysLeft != 90 || inquiry.State != ClockRunning {
		t.Errorf("on the day of receipt the clock reads %d days, %s", inquiry.DaysLeft, inquiry.State)
	}

	// On the deadline itself: nought days left, and not yet overdue.
	onDue, _ := clockNamed(Clocks(freshCase(), p, MustParseDate("2026-05-31")), "Inquiry to be completed")
	if onDue.DaysLeft != 0 || onDue.State != ClockDueSoon {
		t.Errorf("on the deadline the clock reads %d days, %s — want 0 and due-soon", onDue.DaysLeft, onDue.State)
	}

	// The day after: overdue.
	after, _ := clockNamed(Clocks(freshCase(), p, MustParseDate("2026-06-01")), "Inquiry to be completed")
	if after.DaysLeft != -1 || after.State != ClockOverdue {
		t.Errorf("the day after the deadline reads %d days, %s", after.DaysLeft, after.State)
	}
}

func TestClockGoesDoneAndRecordsLateness(t *testing.T) {
	p := DefaultParams()
	c := freshCase()
	c.InquiryCompletedOn = MustParseDate("2026-06-10") // ten days late
	inquiry, _ := clockNamed(Clocks(c, p, MustParseDate("2026-07-01")), "Inquiry to be completed")
	if inquiry.State != ClockDone {
		t.Fatalf("a completed inquiry reads %s", inquiry.State)
	}
	if inquiry.LateBy != 10 {
		t.Errorf("late by %d days, want 10", inquiry.LateBy)
	}

	c.InquiryCompletedOn = MustParseDate("2026-05-20") // in time
	inTime, _ := clockNamed(Clocks(c, p, MustParseDate("2026-07-01")), "Inquiry to be completed")
	if inTime.State != ClockDone || inTime.LateBy != 0 {
		t.Errorf("an inquiry completed in time reads %s, late by %d", inTime.State, inTime.LateBy)
	}
}

func TestClockWaitsForItsStartingEvent(t *testing.T) {
	// The ten days for the report run from the completion of the inquiry. Until
	// the inquiry is completed the clock has not begun, and showing it as
	// running or overdue would be a lie.
	clocks := Clocks(freshCase(), DefaultParams(), MustParseDate("2026-03-02"))
	report, ok := clockNamed(clocks, "Report to the employer")
	if !ok {
		t.Fatal("no report clock")
	}
	if report.State != ClockWaiting {
		t.Errorf("the report clock reads %s before the inquiry is completed", report.State)
	}
	if report.DaysLeft != 0 {
		t.Errorf("a waiting clock reports %d days left", report.DaysLeft)
	}
}

func TestRespondentClocksUseWorkingDays(t *testing.T) {
	p := DefaultParams() // Sunday off
	c := freshCase()
	// 2 March 2026 is a Monday; seven working days with Sunday off is the
	// Tuesday of the week after.
	copyClock, _ := clockNamed(Clocks(c, p, MustParseDate("2026-03-02")), "Copy of the complaint to the respondent")
	if copyClock.Due.String() != "2026-03-10" {
		t.Errorf("copy to the respondent due %s, want 2026-03-10", copyClock.Due)
	}

	c.CopyToRespondentOn = MustParseDate("2026-03-05")
	reply, _ := clockNamed(Clocks(c, p, MustParseDate("2026-03-06")), "Respondent's reply, with documents and witnesses")
	if reply.Due.String() != "2026-03-17" {
		t.Errorf("reply due %s, want 2026-03-17", reply.Due)
	}
}

func TestEmployerActionClockRunsFromTheReport(t *testing.T) {
	p := DefaultParams()
	c := freshCase()
	c.InquiryCompletedOn = MustParseDate("2026-05-20")
	c.ReportToEmployerOn = MustParseDate("2026-05-25")
	action, _ := clockNamed(Clocks(c, p, MustParseDate("2026-06-01")), "Employer to act on the recommendation")
	if action.Due.String() != "2026-07-24" {
		t.Errorf("sixty days from 25 May 2026 = %s, want 2026-07-24", action.Due)
	}
	if action.State != ClockRunning {
		t.Errorf("state %s", action.State)
	}
}

func TestLimitationPeriodAndExtension(t *testing.T) {
	p := DefaultParams()
	c := freshCase()
	// Three months from 1 March 2026 is 1 June 2026.
	if got := c.LimitationEndsOn(p); got.String() != "2026-06-01" {
		t.Errorf("limitation ends %s, want 2026-06-01", got)
	}
	if ok, known := c.WithinLimitation(p); !ok || !known {
		t.Error("a complaint made the next day was outside the limitation period")
	}

	late := c
	late.ReceivedOn = MustParseDate("2026-07-01")
	if ok, known := late.WithinLimitation(p); ok || !known {
		t.Error("a complaint four months on was treated as in time")
	}

	// The proviso to section 9(1) lets the Committee extend by a further three
	// months, for reasons recorded in writing.
	extended := late
	extended.ExtensionGrantedOn = MustParseDate("2026-07-02")
	extended.ExtensionReason = "the complainant was on medical leave"
	if got := extended.LimitationEndsOn(p); got.String() != "2026-09-01" {
		t.Errorf("with an extension the limitation ends %s, want 2026-09-01", got)
	}
	if ok, _ := extended.WithinLimitation(p); !ok {
		t.Error("an extended complaint was still treated as out of time")
	}

	// No date of incident: unknowable, and the tool must say so rather than
	// guess either way.
	unknown := c
	unknown.IncidentOn = Date{}
	if ok, known := unknown.WithinLimitation(p); known || ok {
		t.Error("the limitation period was decided without a date of incident")
	}
	if !unknown.LimitationEndsOn(p).Zero() {
		t.Error("a limitation end date was invented without a date of incident")
	}
}

func TestLimitationCountsFromTheLastIncidentInASeries(t *testing.T) {
	p := DefaultParams()
	c := freshCase()
	c.Series = true
	c.IncidentOn = MustParseDate("2026-04-15") // the last of them
	clocks := Clocks(c, p, MustParseDate("2026-04-20"))
	limit, _ := clockNamed(clocks, "Complaint may be made")
	if limit.FromLabel != "the date of the last incident in the series" {
		t.Errorf("the clock runs from %q", limit.FromLabel)
	}
	if limit.Due.String() != "2026-07-15" {
		t.Errorf("due %s, want 2026-07-15", limit.Due)
	}
}

func TestLocalCommitteeCaseHasNoInternalCommitteeClocks(t *testing.T) {
	c := freshCase()
	c.AgainstEmployer = true
	c.Route = ""
	c.normalise()
	if c.Route != RouteLocalCommittee {
		t.Fatalf("a complaint against the employer was routed to %q", c.Route)
	}
	clocks := Clocks(c, DefaultParams(), MustParseDate("2026-03-02"))
	if _, ok := clockNamed(clocks, "Inquiry to be completed"); ok {
		t.Error("an inquiry clock was run on a case that is with the Local Committee")
	}
	if _, ok := clockNamed(clocks, "Complaint may be made"); !ok {
		t.Error("the limitation period applies to a Local Committee complaint too")
	}
}

func TestAppealClockAppearsOnlyOnceThereIsSomethingToAppeal(t *testing.T) {
	p := DefaultParams()
	if _, ok := clockNamed(Clocks(freshCase(), p, MustParseDate("2026-03-02")), "Appeal by either party"); ok {
		t.Error("an appeal clock ran on a pending case")
	}
	c := freshCase()
	c.InquiryCompletedOn = MustParseDate("2026-05-20")
	c.ReportToEmployerOn = MustParseDate("2026-05-25")
	c.Outcome = OutcomeUpheld
	c.ClosedOn = MustParseDate("2026-06-30")
	appeal, ok := clockNamed(Clocks(c, p, MustParseDate("2026-07-01")), "Appeal by either party")
	if !ok {
		t.Fatal("no appeal clock on a decided case")
	}
	if appeal.Due.String() != "2026-08-23" {
		t.Errorf("ninety days from 25 May 2026 = %s, want 2026-08-23", appeal.Due)
	}
}

func TestCaseValidateRefusesImpossibleOrders(t *testing.T) {
	base := freshCase()
	base.Outcome = OutcomePending
	if err := base.Validate(); err != nil {
		t.Fatalf("a good case was rejected: %v", err)
	}

	for _, c := range []struct {
		name string
		edit func(*Case)
	}{
		{"no reference", func(c *Case) { c.Ref = " " }},
		{"no date of receipt", func(c *Case) { c.ReceivedOn = Date{} }},
		{"received before the incident", func(c *Case) { c.ReceivedOn = MustParseDate("2026-02-01") }},
		{"replied before receiving the copy", func(c *Case) {
			c.CopyToRespondentOn = MustParseDate("2026-03-10")
			c.RespondentReplyOn = MustParseDate("2026-03-05")
		}},
		{"report before the inquiry ended", func(c *Case) {
			c.InquiryCompletedOn = MustParseDate("2026-05-20")
			c.ReportToEmployerOn = MustParseDate("2026-05-10")
		}},
		{"employer acted before the report", func(c *Case) {
			c.ReportToEmployerOn = MustParseDate("2026-05-25")
			c.EmployerActedOn = MustParseDate("2026-05-01")
		}},
		{"closed with no closing date", func(c *Case) { c.Outcome = OutcomeUpheld }},
		{"closing date on a pending case", func(c *Case) { c.ClosedOn = MustParseDate("2026-06-01") }},
		{"extension with no reasons recorded", func(c *Case) { c.ExtensionGrantedOn = MustParseDate("2026-03-02") }},
		{"settled with no date of settlement", func(c *Case) {
			c.Outcome = OutcomeSettled
			c.ClosedOn = MustParseDate("2026-04-01")
		}},
		{"a category long enough to hold a story", func(c *Case) {
			c.Category = string(make([]byte, 200))
		}},
		{"a negative number of hearings", func(c *Case) { c.Hearings = -1 }},
		{"an unknown route", func(c *Case) { c.Route = "tribunal" }},
		{"an unknown outcome", func(c *Case) { c.Outcome = "dismissed" }},
	} {
		edited := base
		c.edit(&edited)
		if err := edited.Validate(); err == nil {
			t.Errorf("%s was accepted", c.name)
		}
	}
}

func TestCaseValidateAcceptsAProperlyClosedCase(t *testing.T) {
	c := freshCase()
	c.InquiryCompletedOn = MustParseDate("2026-05-20")
	c.ReportToEmployerOn = MustParseDate("2026-05-25")
	c.EmployerActedOn = MustParseDate("2026-06-10")
	c.Outcome = OutcomeUpheld
	c.ActionTaken = "written warning and transfer"
	c.ClosedOn = MustParseDate("2026-06-10")
	if err := c.Validate(); err != nil {
		t.Fatalf("a properly closed case was rejected: %v", err)
	}
}

func TestOutcomeParsingAndClosure(t *testing.T) {
	if got, err := ParseOutcome(""); err != nil || got != OutcomePending {
		t.Errorf("an empty outcome parsed to %q (%v)", got, err)
	}
	if got, err := ParseOutcome("  Upheld "); err != nil || got != OutcomeUpheld {
		t.Errorf("parsed to %q (%v)", got, err)
	}
	if _, err := ParseOutcome("guilty"); err == nil {
		t.Error("an outcome this register does not record was accepted")
	}
	if OutcomePending.Closed() {
		t.Error("a pending case counted as closed")
	}
	for _, o := range []Outcome{OutcomeSettled, OutcomeUpheld, OutcomeNotProved, OutcomeWithdrawn, OutcomeTransferred} {
		if !o.Closed() {
			t.Errorf("%q did not count as closed", o)
		}
	}
}
