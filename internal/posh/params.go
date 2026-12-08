package posh

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// The Act and the Rules, named once.
const (
	ActName   = "Sexual Harassment of Women at Workplace (Prevention, Prohibition and Redressal) Act, 2013"
	RulesName = "Sexual Harassment of Women at Workplace (Prevention, Prohibition and Redressal) Rules, 2013"
)

// Params holds every period, threshold and count this tool counts with. All of
// them are editable, and all of them are shown in the interface with the words
// "check current rules" beside them, because the Act and the Rules have been
// amended before and will be again, and because a tool is no place to learn
// what the law says today. The defaults are the figures in the Act as this tool
// understands it; the provision each one comes from is named in Citations below
// so that the owner can go and read it.
//
// Nothing here is advice. The IC decides; this counts days for it.
type Params struct {
	// MinWorkersForIC is the number of workers at or above which the employer
	// must constitute an Internal Committee. Below it, section 6 sends a
	// complaint to the Local Committee constituted by the District Officer.
	MinWorkersForIC int `json:"minWorkersForIC"`
	// MinEmployeeMembers is the least number of Members nominated from amongst
	// employees, besides the Presiding Officer — section 4(2)(b).
	MinEmployeeMembers int `json:"minEmployeeMembers"`
	// MinExternalMembers is the least number of Members from a non-governmental
	// organisation or association committed to the cause of women, or a person
	// familiar with issues relating to sexual harassment — section 4(2)(c).
	MinExternalMembers int `json:"minExternalMembers"`
	// WomenShareNumerator over WomenShareDenominator is the share of the total
	// Members nominated who must be women — section 4(4) puts it at one-half.
	WomenShareNumerator   int `json:"womenShareNumerator"`
	WomenShareDenominator int `json:"womenShareDenominator"`
	// MaxTermYears is the longest term a Member may hold from the date of
	// nomination — section 4(3).
	MaxTermYears int `json:"maxTermYears"`
	// InquiryQuorum is the least number of Members, including the Presiding
	// Officer, who must be present for the inquiry to proceed. The Rules fix a
	// quorum; confirm the current figure before relying on this one.
	InquiryQuorum int `json:"inquiryQuorum"`

	// ComplaintLimitMonths is the period from the incident, or from the last
	// incident in a series, within which a complaint may be made —
	// section 9(1).
	ComplaintLimitMonths int `json:"complaintLimitMonths"`
	// ComplaintExtensionMonths is the further period the Committee may allow
	// for reasons recorded in writing — the proviso to section 9(1).
	ComplaintExtensionMonths int `json:"complaintExtensionMonths"`
	// CopyToRespondentWorkingDays is the period within which a copy of the
	// complaint goes to the respondent, in working days, under the Rules.
	CopyToRespondentWorkingDays int `json:"copyToRespondentWorkingDays"`
	// ReplyWorkingDays is the period the respondent has to reply with
	// documents and a list of witnesses, in working days, under the Rules.
	ReplyWorkingDays int `json:"replyWorkingDays"`
	// InquiryDays is the period within which the inquiry must be completed —
	// section 11(4), ninety days.
	InquiryDays int `json:"inquiryDays"`
	// ReportDays is the period within which the Committee's report goes to the
	// employer after the inquiry is completed — section 13(1), ten days.
	ReportDays int `json:"reportDays"`
	// EmployerActionDays is the period within which the employer must act on
	// the Committee's recommendation — section 13(4), sixty days.
	EmployerActionDays int `json:"employerActionDays"`
	// AppealDays is the period within which either party may appeal —
	// section 18(2), ninety days.
	AppealDays int `json:"appealDays"`
	// InterimLeaveMonths is the longest leave that may be granted to the
	// aggrieved woman while the inquiry is pending — section 12(1), three
	// months.
	InterimLeaveMonths int `json:"interimLeaveMonths"`

	// WeeklyOff lists the weekdays the workplace is closed, 0 for Sunday to 6
	// for Saturday. The Rules count two of the periods above in "working days"
	// without defining the term, so the workplace's own week is used.
	WeeklyOff []int `json:"weeklyOff"`
	// Holidays are the closed days that are not weekly-off days.
	Holidays []Date `json:"holidays"`
	// AnnualDueMonth and AnnualDueDay are the date in the following year by
	// which the annual report goes to the District Officer. Neither the Act nor
	// the Rules, as this tool reads them, fixes one; the default of 31 January
	// is a common administrative practice and nothing more. Ask your District
	// Officer.
	AnnualDueMonth int `json:"annualDueMonth"`
	AnnualDueDay   int `json:"annualDueDay"`
	// TermWarnDays is how long before a Member's term ends the tool starts
	// asking for a fresh nomination.
	TermWarnDays int `json:"termWarnDays"`
	// ClockWarnDays is how close to a statutory deadline a running clock turns
	// amber.
	ClockWarnDays int `json:"clockWarnDays"`
}

// DefaultParams is the Act's own figures, a six-day week with Sunday off, the
// annual report by 31 January, and warnings at sixty and fifteen days. A
// six-day week is the cautious default: it puts the working-day deadlines
// earlier, never later, than a five-day week would.
func DefaultParams() Params {
	return Params{
		MinWorkersForIC:             10,
		MinEmployeeMembers:          2,
		MinExternalMembers:          1,
		WomenShareNumerator:         1,
		WomenShareDenominator:       2,
		MaxTermYears:                3,
		InquiryQuorum:               3,
		ComplaintLimitMonths:        3,
		ComplaintExtensionMonths:    3,
		CopyToRespondentWorkingDays: 7,
		ReplyWorkingDays:            10,
		InquiryDays:                 90,
		ReportDays:                  10,
		EmployerActionDays:          60,
		AppealDays:                  90,
		InterimLeaveMonths:          3,
		WeeklyOff:                   []int{0},
		Holidays:                    []Date{},
		AnnualDueMonth:              1,
		AnnualDueDay:                31,
		TermWarnDays:                60,
		ClockWarnDays:               15,
	}
}

// Citation records where a parameter's default comes from and how sure this
// tool is of it. Confident means the provision is named in the Act and this
// tool states it as it reads it. Practice means no provision fixes the figure
// and the default is an administrative convention.
type Citation struct {
	Field      string `json:"field"`
	Label      string `json:"label"`
	Provision  string `json:"provision"`
	Confidence string `json:"confidence"`
	Unit       string `json:"unit"`
}

// Confidence values.
const (
	Confident = "confident"
	Practice  = "practice"
)

// Citations is the provenance of every default in DefaultParams, in the order
// the interface shows them. Each row carries the words the interface puts
// beside the field. Nothing is cited that this tool is not confident of: where
// the Act or the Rules fix a figure but not a sub-clause this tool would
// vouch for, the provision is named without one.
func Citations() []Citation {
	return []Citation{
		{"minWorkersForIC", "Workers at or above which an IC is mandatory", ActName + ", sections 4 and 6", Confident, "workers"},
		{"minEmployeeMembers", "Members from amongst employees, besides the Presiding Officer", ActName + ", section 4(2)(b)", Confident, "members"},
		{"minExternalMembers", "External Member from an NGO or familiar with these issues", ActName + ", section 4(2)(c)", Confident, "members"},
		{"womenShare", "Share of nominated Members who must be women", ActName + ", section 4(4)", Confident, "share"},
		{"maxTermYears", "Longest term of a Member from nomination", ActName + ", section 4(3)", Confident, "years"},
		{"inquiryQuorum", "Members present for the inquiry, including the Presiding Officer", RulesName, Confident, "members"},
		{"complaintLimitMonths", "Period from the incident to make a complaint", ActName + ", section 9(1)", Confident, "months"},
		{"complaintExtensionMonths", "Further period the Committee may allow, in writing", ActName + ", proviso to section 9(1)", Confident, "months"},
		{"copyToRespondentWorkingDays", "Copy of the complaint to the respondent", RulesName, Confident, "working days"},
		{"replyWorkingDays", "Respondent's reply with documents and witnesses", RulesName, Confident, "working days"},
		{"inquiryDays", "Inquiry to be completed", ActName + ", section 11(4)", Confident, "days"},
		{"reportDays", "Report to the employer after the inquiry is completed", ActName + ", section 13(1)", Confident, "days"},
		{"employerActionDays", "Employer to act on the recommendation", ActName + ", section 13(4)", Confident, "days"},
		{"appealDays", "Appeal by either party", ActName + ", section 18(2)", Confident, "days"},
		{"interimLeaveMonths", "Leave to the aggrieved woman while the inquiry is pending", ActName + ", section 12(1)", Confident, "months"},
		{"annualDue", "Annual report to the District Officer due by", "no provision fixes a date — administrative practice", Practice, "date"},
		{"termWarnDays", "Warn this long before a Member's term ends", "this tool's own setting", Practice, "days"},
		{"clockWarnDays", "Turn a running clock amber this close to its deadline", "this tool's own setting", Practice, "days"},
	}
}

// Validate refuses settings that would make a deadline meaningless. It is
// deliberately loose about the statutory figures themselves — the owner may
// have to follow an amended period, and the tool must not stand in the way —
// but it will not accept a nought or a negative where a period is counted.
func (p Params) Validate() error {
	positives := []struct {
		name  string
		value int
		max   int
	}{
		{"workers at which an IC is mandatory", p.MinWorkersForIC, 10000},
		{"Members from amongst employees", p.MinEmployeeMembers, 50},
		{"longest term of a Member, in years", p.MaxTermYears, 20},
		{"inquiry quorum", p.InquiryQuorum, 50},
		{"period to make a complaint, in months", p.ComplaintLimitMonths, 120},
		{"copy of the complaint to the respondent, in working days", p.CopyToRespondentWorkingDays, 365},
		{"respondent's reply, in working days", p.ReplyWorkingDays, 365},
		{"inquiry period, in days", p.InquiryDays, 3650},
		{"report to the employer, in days", p.ReportDays, 365},
		{"employer's action, in days", p.EmployerActionDays, 3650},
		{"appeal period, in days", p.AppealDays, 3650},
		{"interim leave, in months", p.InterimLeaveMonths, 120},
		{"share of women Members, numerator", p.WomenShareNumerator, 100},
		{"share of women Members, denominator", p.WomenShareDenominator, 100},
	}
	for _, f := range positives {
		if f.value < 1 || f.value > f.max {
			return fmt.Errorf("%s must be between 1 and %d, not %d", f.name, f.max, f.value)
		}
	}
	if p.WomenShareNumerator > p.WomenShareDenominator {
		return errors.New("the share of Members who must be women cannot be more than all of them")
	}
	if p.MinExternalMembers < 0 || p.MinExternalMembers > 50 {
		return fmt.Errorf("external Members must be between 0 and 50, not %d", p.MinExternalMembers)
	}
	if p.ComplaintExtensionMonths < 0 || p.ComplaintExtensionMonths > 120 {
		return fmt.Errorf("the extension the Committee may allow must be between 0 and 120 months, not %d", p.ComplaintExtensionMonths)
	}

	seen := map[int]bool{}
	for _, day := range p.WeeklyOff {
		if day < 0 || day > 6 {
			return fmt.Errorf("weekly-off day %d is not a weekday (0 is Sunday, 6 is Saturday)", day)
		}
		seen[day] = true
	}
	if len(seen) == 7 {
		return errors.New("a week with no working day cannot be used to count working days")
	}
	if p.AnnualDueMonth < 1 || p.AnnualDueMonth > 12 || p.AnnualDueDay < 1 || p.AnnualDueDay > 31 ||
		NewDate(2001, timeMonth(p.AnnualDueMonth), p.AnnualDueDay).Day != p.AnnualDueDay {
		return fmt.Errorf("%d/%d is not a day and month the annual report can be due on", p.AnnualDueDay, p.AnnualDueMonth)
	}
	if p.TermWarnDays < 0 || p.TermWarnDays > 365 || p.ClockWarnDays < 0 || p.ClockWarnDays > 60 {
		return errors.New("warning periods must be between 0 and 365 days for terms and 0 and 60 days for clocks")
	}
	for _, holiday := range p.Holidays {
		if holiday.Zero() {
			return errors.New("a holiday needs a date")
		}
	}
	return nil
}

// timeMonth turns a month number from a form into a time.Month. A number
// outside 1–12 is left as it is, because NewDate normalises and Validate
// rejects it.
func timeMonth(month int) time.Month { return time.Month(month) }

// normalise sorts and de-duplicates the lists so the data file is stable, and
// fills a figure left at nought by an older data file with the default.
func (p *Params) normalise() {
	defaults := DefaultParams()
	for _, pair := range []struct{ field, def *int }{
		{&p.MinWorkersForIC, &defaults.MinWorkersForIC},
		{&p.MinEmployeeMembers, &defaults.MinEmployeeMembers},
		{&p.WomenShareNumerator, &defaults.WomenShareNumerator},
		{&p.WomenShareDenominator, &defaults.WomenShareDenominator},
		{&p.MaxTermYears, &defaults.MaxTermYears},
		{&p.InquiryQuorum, &defaults.InquiryQuorum},
		{&p.ComplaintLimitMonths, &defaults.ComplaintLimitMonths},
		{&p.CopyToRespondentWorkingDays, &defaults.CopyToRespondentWorkingDays},
		{&p.ReplyWorkingDays, &defaults.ReplyWorkingDays},
		{&p.InquiryDays, &defaults.InquiryDays},
		{&p.ReportDays, &defaults.ReportDays},
		{&p.EmployerActionDays, &defaults.EmployerActionDays},
		{&p.AppealDays, &defaults.AppealDays},
		{&p.InterimLeaveMonths, &defaults.InterimLeaveMonths},
		{&p.AnnualDueMonth, &defaults.AnnualDueMonth},
		{&p.AnnualDueDay, &defaults.AnnualDueDay},
	} {
		if *pair.field == 0 {
			*pair.field = *pair.def
		}
	}

	offs := map[int]bool{}
	for _, day := range p.WeeklyOff {
		offs[day] = true
	}
	p.WeeklyOff = p.WeeklyOff[:0]
	for day := range offs {
		p.WeeklyOff = append(p.WeeklyOff, day)
	}
	sort.Ints(p.WeeklyOff)

	days := map[Date]bool{}
	for _, holiday := range p.Holidays {
		days[holiday] = true
	}
	holidays := make([]Date, 0, len(days))
	for day := range days {
		holidays = append(holidays, day)
	}
	sort.Slice(holidays, func(i, j int) bool { return holidays[i].Before(holidays[j]) })
	p.Holidays = holidays
}

// AnnualDueOn is the date the report for a calendar year is due under the
// owner's own setting.
func (p Params) AnnualDueOn(reportYear int) Date {
	return NewDate(reportYear+1, timeMonth(p.AnnualDueMonth), p.AnnualDueDay)
}

// MinWomenMembers is how many of the given number of Members must be women
// under the owner's own share, rounded up: a share of one-half of five Members
// is three, not two and a half.
func (p Params) MinWomenMembers(total int) int {
	if total <= 0 || p.WomenShareDenominator <= 0 {
		return 0
	}
	return (total*p.WomenShareNumerator + p.WomenShareDenominator - 1) / p.WomenShareDenominator
}
