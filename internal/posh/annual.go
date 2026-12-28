package posh

import (
	"fmt"
	"sort"
	"strings"
)

// Annual is the annual report the Internal Committee has to submit to the
// employer and to the District Officer, under section 21 of the Act. Section 22
// then requires the employer to include the number of cases filed and their
// disposal in its own annual report, or where no annual report is required, to
// intimate the number to the District Officer.
//
// The five figures below are the ones the Rules made under the Act prescribe
// for that report as this tool reads them. The format the District Officer
// wants is the District Officer's, and it varies: treat this as the figures
// gathered and checked, not as the form. Check the current Rules and your
// District Officer's own format before filing.
type Annual struct {
	Year      int       `json:"year"`
	From      Date      `json:"from"`
	To        Date      `json:"to"`
	DueOn     Date      `json:"dueOn"`
	Workplace Workplace `json:"workplace"`

	// Received is the number of complaints of sexual harassment received in
	// the year.
	Received int `json:"received"`
	// Disposed is the number of complaints disposed of during the year.
	Disposed int `json:"disposed"`
	// PendingBeyondInquiryPeriod is the number of cases pending for more than
	// the statutory inquiry period — ninety days under section 11(4) — at the
	// end of the year.
	PendingBeyondInquiryPeriod int `json:"pendingBeyondInquiryPeriod"`
	// PendingTotal is every case still open at the end of the year, which the
	// figure above is a subset of. The Rules ask for the one; the Committee
	// invariably gets asked for the other.
	PendingTotal int `json:"pendingTotal"`
	// Workshops is the number of workshops or awareness programmes carried out
	// in the year, which section 19(c) requires the employer to organise.
	Workshops int `json:"workshops"`
	// WorkshopParticipants is not a figure the Rules ask for. It is here
	// because an employer who has to show the programmes were real is usually
	// asked how many people attended.
	WorkshopParticipants int `json:"workshopParticipants"`
	// ActionsTaken is the nature of the action taken by the employer, in the
	// employer's own words, one line per case where action was taken. The
	// Rules ask for the nature of the action, not for the cases, so no case
	// reference appears here.
	ActionsTaken []string `json:"actionsTaken"`

	// Breakdown is how the year's cases ended, for the Committee's own eye.
	Breakdown []OutcomeCount `json:"breakdown"`
	// CarriedIn is the number of cases that were already open when the year
	// began. Received plus CarriedIn, less Disposed, is PendingTotal, and that
	// identity is worth checking before the report goes out.
	CarriedIn int `json:"carriedIn"`
	// Notes are the things about this report that a person has to resolve
	// before it is filed.
	Notes []string `json:"notes"`
}

// OutcomeCount is one row of the breakdown.
type OutcomeCount struct {
	Outcome Outcome `json:"outcome"`
	Label   string  `json:"label"`
	Count   int     `json:"count"`
}

// AnnualFor compiles the report for a calendar year.
//
// A calendar year is used because the Act speaks of a calendar year in
// section 21 as this tool reads it, and because the District Officer's
// collation is annual. An employer whose own annual report runs to 31 March
// files the same figures over its own year; the counting below is the same
// either way.
func (r *Register) AnnualFor(year int) Annual {
	from := NewDate(year, timeMonth(1), 1)
	to := NewDate(year, timeMonth(12), 31)
	out := Annual{
		Year: year, From: from, To: to,
		DueOn:        r.Params.AnnualDueOn(year),
		Workplace:    r.Workplace,
		ActionsTaken: []string{},
		Notes:        []string{},
	}

	byOutcome := map[Outcome]int{}
	actions := map[string]int{}
	for _, c := range r.Cases {
		receivedInYear := !c.ReceivedOn.Zero() && !c.ReceivedOn.Before(from) && !c.ReceivedOn.After(to)
		if receivedInYear {
			out.Received++
		}
		if !c.ReceivedOn.Zero() && c.ReceivedOn.Before(from) && (!c.Outcome.Closed() || c.ClosedOn.Zero() || !c.ClosedOn.Before(from)) {
			out.CarriedIn++
		}

		closedInYear := c.Outcome.Closed() && !c.ClosedOn.Zero() && !c.ClosedOn.Before(from) && !c.ClosedOn.After(to)
		if closedInYear {
			out.Disposed++
			byOutcome[c.Outcome]++
			if action := strings.TrimSpace(c.ActionTaken); action != "" {
				actions[action]++
			}
		}

		// Open at the end of the year: received by 31 December and either not
		// closed at all, or closed after the year ended.
		openAtYearEnd := !c.ReceivedOn.Zero() && !c.ReceivedOn.After(to) &&
			(!c.Outcome.Closed() || c.ClosedOn.Zero() || c.ClosedOn.After(to))
		if openAtYearEnd {
			out.PendingTotal++
			if DaysBetween(c.ReceivedOn, to) > r.Params.InquiryDays {
				out.PendingBeyondInquiryPeriod++
			}
		}
		if receivedInYear && c.Outcome == OutcomePending && c.ReceivedOn.Zero() {
			out.Notes = append(out.Notes, fmt.Sprintf("Case %s has no date of receipt, so it cannot be counted in any year.", c.Ref))
		}
	}

	for _, a := range r.Awareness {
		if !a.On.Zero() && !a.On.Before(from) && !a.On.After(to) {
			out.Workshops++
			out.WorkshopParticipants += a.Participants
		}
	}

	for outcome, n := range byOutcome {
		out.Breakdown = append(out.Breakdown, OutcomeCount{outcome, outcome.Label(), n})
	}
	sort.Slice(out.Breakdown, func(i, j int) bool {
		if out.Breakdown[i].Count != out.Breakdown[j].Count {
			return out.Breakdown[i].Count > out.Breakdown[j].Count
		}
		return out.Breakdown[i].Outcome < out.Breakdown[j].Outcome
	})
	if out.Breakdown == nil {
		out.Breakdown = []OutcomeCount{}
	}

	for action, n := range actions {
		if n > 1 {
			out.ActionsTaken = append(out.ActionsTaken, fmt.Sprintf("%s (%d cases)", action, n))
			continue
		}
		out.ActionsTaken = append(out.ActionsTaken, action)
	}
	sort.Strings(out.ActionsTaken)

	// The checks a person would otherwise find out about from the District
	// Officer.
	if out.Workshops == 0 {
		out.Notes = append(out.Notes, "No workshop or awareness programme is recorded for the year. Section 19(c) requires the employer to organise them, and the annual report has to state how many were carried out; a nought is an answer the District Officer will read.")
	}
	if out.PendingBeyondInquiryPeriod > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("%d case(s) were pending for more than %d days at the end of the year. The report states the figure; be ready to say why.", out.PendingBeyondInquiryPeriod, r.Params.InquiryDays))
	}
	if expected := out.CarriedIn + out.Received - out.Disposed; expected != out.PendingTotal {
		out.Notes = append(out.Notes, fmt.Sprintf("The figures do not reconcile: %d carried in plus %d received less %d disposed of is %d, but %d are open at the year end. Usually a closing date is missing or falls outside the year.", out.CarriedIn, out.Received, out.Disposed, expected, out.PendingTotal))
	}
	if out.Disposed > 0 && len(out.ActionsTaken) == 0 {
		out.Notes = append(out.Notes, "Cases were disposed of but no nature of action is recorded against any of them. The report has to state the action the employer took, so record it on each case.")
	}
	check := r.Committee(to)
	if !check.Compliant {
		out.Notes = append(out.Notes, "The Internal Committee was not properly constituted at the end of the year on this tool's check. The composition gaps are a separate contravention and will not be cured by the annual report.")
	}
	if w := r.Workplace; (check.Required || len(check.Seated) > 0) && (w.SheBoxOn.Zero() || w.SheBoxOn.After(to)) {
		out.Notes = append(out.Notes, "No SHe-Box registration is recorded by the year end. "+SheBoxStep)
	}
	if strings.TrimSpace(r.Workplace.DistrictOfficer) == "" {
		out.Notes = append(out.Notes, "No District Officer is recorded, so the report has nobody to be addressed to. The District Officer is notified by the State Government for each district.")
	}
	return out
}
