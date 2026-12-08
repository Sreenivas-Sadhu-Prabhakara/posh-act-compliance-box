package posh

import (
	"errors"
	"fmt"
	"strings"
)

// Route is where a complaint is being dealt with.
type Route string

const (
	// RouteInquiry is an inquiry by the Internal Committee under section 11.
	RouteInquiry Route = "inquiry"
	// RouteConciliation is the settlement section 10 allows the Committee to
	// try, before initiating an inquiry, at the request of the aggrieved woman.
	// Section 10 also provides that no monetary settlement shall be made as a
	// basis of conciliation.
	RouteConciliation Route = "conciliation"
	// RouteLocalCommittee is a complaint sent to the Local Committee: where
	// there is no Internal Committee, or where the complaint is against the
	// employer.
	RouteLocalCommittee Route = "local"
)

// Outcome is how a case ended, in the words the annual report needs.
type Outcome string

const (
	OutcomePending     Outcome = "pending"
	OutcomeSettled     Outcome = "settled"
	OutcomeUpheld      Outcome = "upheld"
	OutcomeNotProved   Outcome = "not-proved"
	OutcomeWithdrawn   Outcome = "withdrawn"
	OutcomeTransferred Outcome = "transferred"
)

// Label is the outcome in words.
func (o Outcome) Label() string {
	switch o {
	case OutcomePending:
		return "Pending"
	case OutcomeSettled:
		return "Settled by conciliation"
	case OutcomeUpheld:
		return "Allegation proved; recommendation made"
	case OutcomeNotProved:
		return "Allegation not proved"
	case OutcomeWithdrawn:
		return "Withdrawn by the complainant"
	case OutcomeTransferred:
		return "Transferred to the Local Committee"
	}
	return string(o)
}

// ParseOutcome reads an outcome from a form.
func ParseOutcome(raw string) (Outcome, error) {
	switch o := Outcome(strings.TrimSpace(strings.ToLower(raw))); o {
	case OutcomePending, OutcomeSettled, OutcomeUpheld, OutcomeNotProved, OutcomeWithdrawn, OutcomeTransferred:
		return o, nil
	case "":
		return OutcomePending, nil
	}
	return "", fmt.Errorf("%q is not an outcome this register records", raw)
}

// Closed reports whether a case is off the Committee's desk.
func (o Outcome) Closed() bool { return o != OutcomePending }

// Case is one complaint in the register, recorded by reference and by date.
//
// There are no names in this struct, and that is deliberate. Section 16
// prohibits the publication or making known of the contents of a complaint, the
// identity and addresses of the aggrieved woman, the respondent and the
// witnesses, and the proceedings and recommendations. Keeping the identities
// out of the file this tool writes means the file can sit in a backup, be
// opened to check a date, or be shown to an auditor without breaching that
// section. The IC keeps the complaint, the statements and the names in its own
// sealed custody; this register keeps the clock.
//
// The confidentiality duty is the employer's and the Committee's, not this
// tool's. The tool only makes it easier to keep.
type Case struct {
	// Ref is the Committee's own reference for the case: a serial number, not
	// a name. It identifies the row and the sealed file it belongs to.
	Ref string `json:"ref"`
	// ReceivedOn is the day the complaint reached the Committee. Every clock in
	// this tool but the limitation period runs from a date, and this is the
	// first of them.
	ReceivedOn Date `json:"receivedOn"`
	// IncidentOn is the date of the incident, or where there is a series, the
	// date of the last incident: the day section 9(1) counts the three months
	// from.
	IncidentOn Date `json:"incidentOn"`
	// Series records that the complaint concerns a series of incidents, in
	// which case section 9(1) counts from the last of them.
	Series bool `json:"series"`
	// ExtensionGrantedOn and ExtensionReason record an extension of the time
	// limit by the Committee under the proviso to section 9(1), which requires
	// the reasons to be recorded in writing.
	ExtensionGrantedOn Date   `json:"extensionGrantedOn"`
	ExtensionReason    string `json:"extensionReason"`

	Route Route `json:"route"`
	// AgainstEmployer records that the complaint is against the employer, in
	// which case it goes to the Local Committee.
	AgainstEmployer bool `json:"againstEmployer"`
	// Category is a short, non-identifying note of what the complaint is
	// about, for the annual report. It must not name anybody.
	Category string `json:"category"`

	// The statutory steps, each a date or nothing-yet.
	CopyToRespondentOn Date `json:"copyToRespondentOn"`
	RespondentReplyOn  Date `json:"respondentReplyOn"`
	// InterimReliefOn and InterimRelief record an order under section 12 while
	// the inquiry is pending.
	InterimReliefOn Date   `json:"interimReliefOn"`
	InterimRelief   string `json:"interimRelief"`
	// Hearings is the number of hearings held, which the Rules' quorum and the
	// ex parte provisions both turn on.
	Hearings             int  `json:"hearings"`
	InquiryCompletedOn   Date `json:"inquiryCompletedOn"`
	ReportToEmployerOn   Date `json:"reportToEmployerOn"`
	SettlementRecordedOn Date `json:"settlementRecordedOn"`
	EmployerActedOn      Date `json:"employerActedOn"`

	Outcome Outcome `json:"outcome"`
	// ActionTaken is the nature of the action the employer took, which the
	// annual report has to state. Keep it general: "transfer and written
	// warning", not a name.
	ActionTaken string `json:"actionTaken"`
	// ClosedOn is the day the case left the Committee's desk.
	ClosedOn Date `json:"closedOn"`
	// AppealedOn records an appeal under section 18, which runs its own clock.
	AppealedOn Date   `json:"appealedOn"`
	Notes      string `json:"notes"`
}

// Validate refuses a case that cannot be counted, and refuses an order of
// events that cannot have happened.
func (c Case) Validate() error {
	if strings.TrimSpace(c.Ref) == "" {
		return errors.New("a case needs a reference: a serial number the Committee can match to its own sealed file")
	}
	if c.ReceivedOn.Zero() {
		return fmt.Errorf("case %s needs the date the complaint was received: every period in the Act runs from a date", c.Ref)
	}
	if _, err := ParseOutcome(string(c.Outcome)); err != nil {
		return err
	}
	switch c.Route {
	case RouteInquiry, RouteConciliation, RouteLocalCommittee, "":
	default:
		return fmt.Errorf("case %s has no route this register knows (inquiry, conciliation or local)", c.Ref)
	}
	if c.Hearings < 0 || c.Hearings > 500 {
		return fmt.Errorf("case %s records %d hearings, which is not a number of hearings", c.Ref, c.Hearings)
	}
	// Names are the one thing this register must not hold. It cannot know a
	// name when it sees one, so it keeps the fields that feed the annual report
	// short enough that a name would not fit comfortably, and says why.
	if len(c.Category) > 120 {
		return fmt.Errorf("case %s: keep the category to a short, non-identifying phrase — the detail belongs in the Committee's own sealed file, not here", c.Ref)
	}
	if !c.ExtensionGrantedOn.Zero() && strings.TrimSpace(c.ExtensionReason) == "" {
		return fmt.Errorf("case %s: the proviso to section 9(1) requires the reasons for an extension to be recorded in writing, so record them", c.Ref)
	}

	order := []struct {
		earlier, later Date
		message        string
	}{
		{c.IncidentOn, c.ReceivedOn, "the complaint cannot have been received before the incident"},
		{c.ReceivedOn, c.CopyToRespondentOn, "the respondent cannot have had a copy before the complaint arrived"},
		{c.CopyToRespondentOn, c.RespondentReplyOn, "the respondent cannot have replied before receiving the copy"},
		{c.ReceivedOn, c.InquiryCompletedOn, "the inquiry cannot have been completed before the complaint arrived"},
		{c.InquiryCompletedOn, c.ReportToEmployerOn, "the report cannot have gone to the employer before the inquiry was completed"},
		{c.ReportToEmployerOn, c.EmployerActedOn, "the employer cannot have acted before receiving the report"},
		{c.ReceivedOn, c.ClosedOn, "a case cannot have closed before it was received"},
	}
	for _, step := range order {
		if !step.earlier.Zero() && !step.later.Zero() && step.later.Before(step.earlier) {
			return fmt.Errorf("case %s: %s", c.Ref, step.message)
		}
	}
	if c.Outcome.Closed() && c.ClosedOn.Zero() {
		return fmt.Errorf("case %s is recorded as %q, so it needs the date it closed — the annual report counts cases disposed of in the year", c.Ref, c.Outcome.Label())
	}
	if !c.Outcome.Closed() && !c.ClosedOn.Zero() {
		return fmt.Errorf("case %s has a closing date but is still recorded as pending", c.Ref)
	}
	if c.Outcome == OutcomeSettled && c.SettlementRecordedOn.Zero() {
		return fmt.Errorf("case %s is recorded as settled by conciliation, so record the date the settlement was recorded", c.Ref)
	}
	return nil
}

// normalise fills in what the form left blank in a way the rest of the tool
// can rely on.
func (c *Case) normalise() {
	c.Ref = strings.TrimSpace(c.Ref)
	c.Category = strings.TrimSpace(c.Category)
	c.ActionTaken = strings.TrimSpace(c.ActionTaken)
	c.ExtensionReason = strings.TrimSpace(c.ExtensionReason)
	c.InterimRelief = strings.TrimSpace(c.InterimRelief)
	c.Notes = strings.TrimSpace(c.Notes)
	if c.Outcome == "" {
		c.Outcome = OutcomePending
	}
	if c.Route == "" {
		if c.AgainstEmployer {
			c.Route = RouteLocalCommittee
		} else {
			c.Route = RouteInquiry
		}
	}
}

// LimitationEndsOn is the last day a complaint could be made under
// section 9(1), counted from the incident or from the last incident in a
// series, plus any extension the Committee granted.
func (c Case) LimitationEndsOn(p Params) Date {
	if c.IncidentOn.Zero() {
		return Date{}
	}
	months := p.ComplaintLimitMonths
	if !c.ExtensionGrantedOn.Zero() {
		months += p.ComplaintExtensionMonths
	}
	return AddMonths(c.IncidentOn, months)
}

// WithinLimitation reports whether the complaint reached the Committee inside
// the period section 9(1) allows. A complaint outside it is not void: the
// proviso lets the Committee extend the time for reasons recorded in writing,
// and whether to do so is the Committee's decision, not this tool's.
func (c Case) WithinLimitation(p Params) (ok bool, known bool) {
	ends := c.LimitationEndsOn(p)
	if ends.Zero() || c.ReceivedOn.Zero() {
		return false, false
	}
	return !c.ReceivedOn.After(ends), true
}

// ClockState is how a deadline stands on the day being looked at.
type ClockState string

const (
	ClockDone    ClockState = "done"
	ClockRunning ClockState = "running"
	ClockDueSoon ClockState = "due-soon"
	ClockOverdue ClockState = "overdue"
	ClockWaiting ClockState = "waiting"
	ClockNotDue  ClockState = "not-due"
)

// Clock is one statutory period on one case.
type Clock struct {
	Name string `json:"name"`
	// Provision is the provision the period comes from.
	Provision string `json:"provision"`
	// From is the date the period runs from, and FromLabel says what that date
	// is, because which day a period starts on is the part people get wrong.
	From      Date   `json:"from"`
	FromLabel string `json:"fromLabel"`
	// Due is the last day of the period.
	Due Date `json:"due"`
	// DoneOn is the day the step was actually taken, if it has been.
	DoneOn Date `json:"doneOn"`
	// DaysLeft is whole days from the day being looked at to the deadline:
	// nought on the deadline itself, negative past it. It is not meaningful
	// once DoneOn is set.
	DaysLeft int        `json:"daysLeft"`
	State    ClockState `json:"state"`
	// LateBy is how many days late the step was taken, where it was taken late.
	LateBy int `json:"lateBy"`
	// Note is what the Committee should understand about this clock.
	Note string `json:"note"`
}

// Clocks returns every statutory period running on a case, in the order the
// Act puts them, as they stand on the day given.
//
// A step with no start date yet is "waiting": the clock has not begun because
// the event it runs from has not happened. The inquiry clock is the one that
// matters most and it is the one the Act is clearest about — section 11(4),
// ninety days — but the Act does not spell out in terms which day the ninety
// run from. This tool counts them from the date the complaint was received,
// which is the reading the annual report's "pending for more than ninety days"
// figure also assumes, and it says so here rather than hiding the choice.
func Clocks(c Case, p Params, asOf Date) []Clock {
	out := []Clock{}
	add := func(cl Clock) {
		cl = settle(cl, p, asOf)
		out = append(out, cl)
	}

	if !c.IncidentOn.Zero() {
		from := "the date of the incident"
		if c.Series {
			from = "the date of the last incident in the series"
		}
		note := fmt.Sprintf("A complaint may be made within %d months. The Committee may extend that by a further %d months for reasons recorded in writing; whether to extend is its decision.", p.ComplaintLimitMonths, p.ComplaintExtensionMonths)
		if !c.ExtensionGrantedOn.Zero() {
			note = fmt.Sprintf("An extension of %d months was granted on %s, so the period shown includes it.", p.ComplaintExtensionMonths, c.ExtensionGrantedOn.Long())
		}
		add(Clock{
			Name:      "Complaint may be made",
			Provision: ActName + ", section 9(1)",
			From:      c.IncidentOn, FromLabel: from,
			Due:    c.LimitationEndsOn(p),
			DoneOn: c.ReceivedOn,
			Note:   note,
		})
	}

	if c.Route != RouteLocalCommittee {
		add(Clock{
			Name:      "Copy of the complaint to the respondent",
			Provision: RulesName,
			From:      c.ReceivedOn, FromLabel: "the date the complaint was received",
			Due:    AddWorkingDays(c.ReceivedOn, p.CopyToRespondentWorkingDays, p),
			DoneOn: c.CopyToRespondentOn,
			Note:   fmt.Sprintf("%d working days, counted on your own week: %s. Where the aggrieved woman asks for conciliation under section 10 first, the inquiry — and this step with it — waits on that.", p.CopyToRespondentWorkingDays, weekDescription(p)),
		})
		add(Clock{
			Name:      "Respondent's reply, with documents and witnesses",
			Provision: RulesName,
			From:      c.CopyToRespondentOn, FromLabel: "the date the respondent received the copy",
			Due:    AddWorkingDays(c.CopyToRespondentOn, p.ReplyWorkingDays, p),
			DoneOn: c.RespondentReplyOn,
			Note:   fmt.Sprintf("%d working days. A reply that does not come does not stop the inquiry; the Rules provide for proceeding where a party stays away.", p.ReplyWorkingDays),
		})
		add(Clock{
			Name:      "Inquiry to be completed",
			Provision: ActName + ", section 11(4)",
			From:      c.ReceivedOn, FromLabel: "the date the complaint was received",
			Due:    AddDays(c.ReceivedOn, p.InquiryDays),
			DoneOn: c.InquiryCompletedOn,
			Note:   fmt.Sprintf("The one period the Act fixes in days: %d. This tool counts them from the date the complaint was received; the Act does not say so in terms, and if your Committee counts from another day, say the day it was placed before the Committee, change the date you record as received or adjust the period. A case still open past this is the figure the annual report reports.", p.InquiryDays),
		})
		add(Clock{
			Name:      "Report to the employer",
			Provision: ActName + ", section 13(1)",
			From:      c.InquiryCompletedOn, FromLabel: "the date the inquiry was completed",
			Due:    AddDays(c.InquiryCompletedOn, p.ReportDays),
			DoneOn: c.ReportToEmployerOn,
			Note:   fmt.Sprintf("%d days from the completion of the inquiry. The report goes to the employer and to the parties.", p.ReportDays),
		})
		add(Clock{
			Name:      "Employer to act on the recommendation",
			Provision: ActName + ", section 13(4)",
			From:      c.ReportToEmployerOn, FromLabel: "the date the employer received the report",
			Due:    AddDays(c.ReportToEmployerOn, p.EmployerActionDays),
			DoneOn: c.EmployerActedOn,
			Note:   fmt.Sprintf("%d days from receipt of the recommendation. This clock is the employer's, not the Committee's, and it is the one most often missed after a Committee has done its work on time.", p.EmployerActionDays),
		})
	}

	if !c.AppealedOn.Zero() || c.Outcome == OutcomeUpheld || c.Outcome == OutcomeNotProved {
		from := c.ReportToEmployerOn
		label := "the date of the recommendations"
		if from.Zero() {
			from = c.ClosedOn
			label = "the date the case closed, for want of a recorded date of the recommendations"
		}
		add(Clock{
			Name:      "Appeal by either party",
			Provision: ActName + ", section 18(2)",
			From:      from, FromLabel: label,
			Due:    AddDays(from, p.AppealDays),
			DoneOn: c.AppealedOn,
			Note:   fmt.Sprintf("%d days. This is not a duty of yours — it is the window in which the file may still be called for, so do not close the record before it runs out.", p.AppealDays),
		})
	}

	return out
}

// settle works out where a clock stands.
func settle(cl Clock, p Params, asOf Date) Clock {
	switch {
	case cl.From.Zero() || cl.Due.Zero():
		cl.State = ClockWaiting
		return cl
	case !cl.DoneOn.Zero():
		cl.State = ClockDone
		if cl.DoneOn.After(cl.Due) {
			cl.LateBy = DaysBetween(cl.Due, cl.DoneOn)
		}
		return cl
	}
	cl.DaysLeft = DaysBetween(asOf, cl.Due)
	switch {
	case cl.DaysLeft < 0:
		cl.State = ClockOverdue
	case cl.DaysLeft <= p.ClockWarnDays:
		cl.State = ClockDueSoon
	default:
		cl.State = ClockRunning
	}
	return cl
}

var weekdayNames = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func weekDescription(p Params) string {
	if len(p.WeeklyOff) == 0 {
		return "no weekly off recorded, so every day counts"
	}
	names := make([]string, 0, len(p.WeeklyOff))
	for _, day := range p.WeeklyOff {
		if day >= 0 && day < 7 {
			names = append(names, weekdayNames[day])
		}
	}
	suffix := ""
	if n := len(p.Holidays); n > 0 {
		suffix = fmt.Sprintf(" and %d holiday(s)", n)
	}
	return "closed " + strings.Join(names, ", ") + suffix
}
