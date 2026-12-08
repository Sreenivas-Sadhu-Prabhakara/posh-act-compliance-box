package posh

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Role is the seat a Member of the Internal Committee occupies. Section 4(2)
// names three: a Presiding Officer, Members from amongst employees, and a
// Member from a non-governmental organisation or association committed to the
// cause of women, or a person familiar with issues relating to sexual
// harassment.
type Role string

const (
	PresidingOfficer Role = "presiding"
	EmployeeMember   Role = "employee"
	ExternalMember   Role = "external"
)

// ParseRole reads a role from a form.
func ParseRole(raw string) (Role, error) {
	switch Role(strings.TrimSpace(strings.ToLower(raw))) {
	case PresidingOfficer:
		return PresidingOfficer, nil
	case EmployeeMember:
		return EmployeeMember, nil
	case ExternalMember:
		return ExternalMember, nil
	}
	return "", fmt.Errorf("%q is not a seat on the Committee (presiding, employee or external)", raw)
}

// Label is the role as an office order writes it.
func (r Role) Label() string {
	switch r {
	case PresidingOfficer:
		return "Presiding Officer"
	case EmployeeMember:
		return "Member (employee)"
	case ExternalMember:
		return "Member (external)"
	}
	return string(r)
}

// Member is one person on the Internal Committee.
//
// A Member's name is in this file because section 4(1) requires the employer
// to constitute the Committee by a written order and section 19 requires the
// names and contact details to be displayed at the workplace: who sits on the
// Committee is published information, not confidential information. Nothing
// about a complaint is kept here.
type Member struct {
	Name string `json:"name"`
	Role Role   `json:"role"`
	// Designation is the Member's post at the workplace, which is how the
	// seniority the Presiding Officer's seat requires is evidenced. For an
	// external Member it is the post held in their own organisation.
	Designation string `json:"designation"`
	// Woman records whether the Member is a woman, which sections 4(2)(a) and
	// 4(4) both turn on. It is the only such field in this tool and it exists
	// because the composition cannot be checked without it.
	Woman bool `json:"woman"`
	// Organisation is the non-governmental organisation or association an
	// external Member comes from, or the basis on which they are familiar with
	// issues relating to sexual harassment.
	Organisation string `json:"organisation"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	NominatedOn  Date   `json:"nominatedOn"`
	// TermEndsOn may be left empty, in which case the tool takes it to be the
	// longest term the parameters allow from the date of nomination.
	TermEndsOn Date   `json:"termEndsOn"`
	Notes      string `json:"notes"`
}

// Validate checks one Member on its own, before the Committee is checked as a
// whole.
func (m Member) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("a Member needs a name: the order constituting the Committee has to name them")
	}
	if _, err := ParseRole(string(m.Role)); err != nil {
		return err
	}
	if m.NominatedOn.Zero() {
		return fmt.Errorf("%s needs a date of nomination: the term runs from it", m.Name)
	}
	if !m.TermEndsOn.Zero() && !m.NominatedOn.Before(m.TermEndsOn) {
		return fmt.Errorf("%s has a term ending on or before the date of nomination", m.Name)
	}
	if m.Role == ExternalMember && strings.TrimSpace(m.Organisation) == "" {
		return fmt.Errorf("%s sits in the external seat, so record the organisation or the basis on which they are familiar with these issues", m.Name)
	}
	return nil
}

// TermEnds is the day the Member's term runs to: the date recorded, or the
// longest term the parameters allow from the date of nomination.
func (m Member) TermEnds(p Params) Date {
	if !m.TermEndsOn.Zero() {
		return m.TermEndsOn
	}
	return AddMonths(m.NominatedOn, 12*p.MaxTermYears)
}

// Seated reports whether the Member is on the Committee on the given day: the
// term has begun and has not run out. A term is good through the whole of its
// last day.
func (m Member) Seated(p Params, asOf Date) bool {
	if m.NominatedOn.Zero() || asOf.Zero() {
		return false
	}
	return !asOf.Before(m.NominatedOn) && !asOf.After(m.TermEnds(p))
}

// Severity grades a finding. A gap is a failure to meet what the Act requires;
// a warning is something that will become a gap if nobody acts.
type Severity string

const (
	Gap     Severity = "gap"
	Warning Severity = "warning"
	Met     Severity = "met"
)

// Finding is one line of the composition check.
type Finding struct {
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
	// Provision is the provision the finding rests on, or an empty string where
	// the finding is this tool's own housekeeping rather than the Act's.
	Provision string `json:"provision"`
}

// CommitteeCheck is the whole answer to "is our Internal Committee properly
// constituted today?".
type CommitteeCheck struct {
	AsOf    Date `json:"asOf"`
	Workers int  `json:"workers"`
	// Required is whether an Internal Committee is mandatory at this headcount.
	Required bool `json:"required"`
	// LocalCommittee is whether a complaint would go to the Local Committee
	// instead, either for want of an Internal Committee at this headcount or
	// because the complaint is against the employer.
	LocalCommittee bool      `json:"localCommittee"`
	Seated         []Member  `json:"seated"`
	Findings       []Finding `json:"findings"`
	// Compliant is true when the check produced no gap. It is a statement
	// about what this tool could check from what it was told, and nothing more.
	Compliant bool `json:"compliant"`
}

// CheckCommittee tests the Members seated on a given day against the
// composition the Act requires, under the owner's own parameters.
//
// It checks what can be checked from a list of names and dates: that the seats
// are filled, that the women's share is met, that no term has run out or is
// about to. It cannot check that the Presiding Officer is "employed at a senior
// level at the workplace" in the sense section 4(2)(a) means, or that a Member
// is in fact committed to the cause of women; it says so rather than implying
// it has.
func CheckCommittee(members []Member, workers int, p Params, asOf Date) CommitteeCheck {
	out := CommitteeCheck{AsOf: asOf, Workers: workers, Seated: []Member{}, Findings: []Finding{}}
	out.Required = workers >= p.MinWorkersForIC

	for _, m := range members {
		if m.Seated(p, asOf) {
			out.Seated = append(out.Seated, m)
		}
	}
	sort.SliceStable(out.Seated, func(i, j int) bool {
		if out.Seated[i].Role != out.Seated[j].Role {
			return roleOrder(out.Seated[i].Role) < roleOrder(out.Seated[j].Role)
		}
		return out.Seated[i].Name < out.Seated[j].Name
	})

	add := func(s Severity, title, detail, provision string) {
		out.Findings = append(out.Findings, Finding{s, title, detail, provision})
	}

	if !out.Required {
		add(Met, fmt.Sprintf("Fewer than %d workers", p.MinWorkersForIC),
			fmt.Sprintf("At %d workers an Internal Committee is not mandatory, and a complaint goes instead to the Local Committee constituted by the District Officer of the district. Many employers below the threshold constitute one anyway; nothing stops them, and the rest of this check still applies if you do.", workers),
			ActName+", sections 4 and 6")
		out.LocalCommittee = true
		if len(out.Seated) == 0 && len(members) == 0 {
			// Below the threshold with nobody nominated there is no Committee
			// to find fault with. Reporting the composition gaps of a
			// Committee the employer is not required to have would be noise,
			// and noise in a compliance tool teaches people to ignore it.
			out.Compliant = true
			return out
		}
	}

	presiding := []Member{}
	employees := []Member{}
	external := []Member{}
	women := 0
	for _, m := range out.Seated {
		switch m.Role {
		case PresidingOfficer:
			presiding = append(presiding, m)
		case EmployeeMember:
			employees = append(employees, m)
		case ExternalMember:
			external = append(external, m)
		}
		if m.Woman {
			women++
		}
	}

	switch {
	case len(presiding) == 0:
		add(Gap, "No Presiding Officer",
			"Section 4(2)(a) requires a Presiding Officer who is a woman employed at a senior level at the workplace. Nominate one. Where no woman at that level is available, the Act allows the nomination of a woman officer from another office or administrative unit of the same workplace, or from another workplace of the same employer or department.",
			ActName+", section 4(2)(a)")
	case len(presiding) > 1:
		add(Gap, "More than one Presiding Officer",
			fmt.Sprintf("%d Members are recorded in the Presiding Officer's seat. Section 4(2)(a) provides for one.", len(presiding)),
			ActName+", section 4(2)(a)")
	case !presiding[0].Woman:
		add(Gap, "The Presiding Officer is not a woman",
			fmt.Sprintf("%s is recorded as the Presiding Officer. Section 4(2)(a) requires a woman employed at a senior level at the workplace.", presiding[0].Name),
			ActName+", section 4(2)(a)")
	default:
		add(Met, "Presiding Officer in place",
			fmt.Sprintf("%s, %s. Whether that post is \"a senior level at the workplace\" within section 4(2)(a) is a judgement about your own organisation, and this tool does not make it.", presiding[0].Name, orPlaceholder(presiding[0].Designation, "designation not recorded")),
			ActName+", section 4(2)(a)")
	}

	if len(employees) < p.MinEmployeeMembers {
		add(Gap, "Too few Members from amongst employees",
			fmt.Sprintf("%d seated against the %d the parameters require. Section 4(2)(b) asks for Members from amongst employees preferably committed to the cause of women, or who have had experience in social work or have legal knowledge.", len(employees), p.MinEmployeeMembers),
			ActName+", section 4(2)(b)")
	} else {
		add(Met, "Members from amongst employees in place",
			fmt.Sprintf("%d seated. Section 4(2)(b) prefers Members committed to the cause of women, or with experience in social work or legal knowledge; that is a judgement for the employer, not for this tool.", len(employees)),
			ActName+", section 4(2)(b)")
	}

	if len(external) < p.MinExternalMembers {
		add(Gap, "No external Member",
			"Section 4(2)(c) requires one Member from amongst non-governmental organisations or associations committed to the cause of women, or a person familiar with issues relating to sexual harassment. This is the seat most often left empty, and leaving it empty leaves the Committee improperly constituted however well the rest of it works.",
			ActName+", section 4(2)(c)")
	} else {
		add(Met, "External Member in place",
			fmt.Sprintf("%s — %s.", external[0].Name, orPlaceholder(external[0].Organisation, "organisation not recorded")),
			ActName+", section 4(2)(c)")
	}

	if total := len(out.Seated); total > 0 {
		need := p.MinWomenMembers(total)
		if women < need {
			add(Gap, "Too few women Members",
				fmt.Sprintf("%d of %d seated Members are women; section 4(4) requires at least %d of %d of the total Members nominated to be women, which is %d here.", women, total, p.WomenShareNumerator, p.WomenShareDenominator, need),
				ActName+", section 4(4)")
		} else {
			add(Met, "Women's share met",
				fmt.Sprintf("%d of %d seated Members are women, against the %d required.", women, total, need),
				ActName+", section 4(4)")
		}
		if total < p.InquiryQuorum {
			add(Gap, "Committee smaller than the inquiry quorum",
				fmt.Sprintf("%d Members are seated and the quorum for an inquiry is %d including the Presiding Officer. An inquiry cannot proceed.", total, p.InquiryQuorum),
				RulesName)
		} else if total == p.InquiryQuorum {
			add(Warning, "No margin on the quorum",
				fmt.Sprintf("%d Members are seated and the quorum is the same %d. One absence, one resignation or one Member connected to a case stops the inquiry. Nominate a spare.", total, p.InquiryQuorum),
				RulesName)
		}
	}

	// Terms. Section 4(3) caps the term; a Member whose term has run out is
	// not on the Committee, which is why they were never counted above.
	for _, m := range members {
		ends := m.TermEnds(p)
		switch {
		case m.NominatedOn.After(asOf):
			add(Warning, "Nomination not yet effective",
				fmt.Sprintf("%s is nominated from %s, which is after the date being checked.", m.Name, m.NominatedOn.Long()),
				"")
		case ends.Before(asOf):
			add(Gap, "Term has run out",
				fmt.Sprintf("%s's term ran to %s and has not been renewed, so they are not counted as seated. Section 4(3) caps a term at %d years from nomination.", m.Name, ends.Long(), p.MaxTermYears),
				ActName+", section 4(3)")
		case DaysBetween(asOf, ends) <= p.TermWarnDays:
			add(Warning, "Term ends soon",
				fmt.Sprintf("%s's term ends on %s, %d days away. A fresh order of nomination is needed before then, or the Committee falls below strength on that day.", m.Name, ends.Long(), DaysBetween(asOf, ends)),
				ActName+", section 4(3)")
		}
		if !m.TermEndsOn.Zero() && DaysBetween(m.NominatedOn, m.TermEndsOn) > 366*p.MaxTermYears {
			add(Gap, "Term longer than the Act allows",
				fmt.Sprintf("%s is recorded from %s to %s, which is more than the %d years section 4(3) allows from the date of nomination.", m.Name, m.NominatedOn.Long(), m.TermEndsOn.Long(), p.MaxTermYears),
				ActName+", section 4(3)")
		}
	}

	if out.Required && len(out.Seated) == 0 {
		add(Gap, "No Internal Committee",
			fmt.Sprintf("At %d workers section 4(1) requires the employer to constitute an Internal Committee by a written order. No Member is seated on %s. Not constituting one is itself a contravention of the Act, separate from anything that happens in a case.", workers, asOf.Long()),
			ActName+", section 4(1)")
	}

	out.Compliant = true
	for _, f := range out.Findings {
		if f.Severity == Gap {
			out.Compliant = false
		}
	}
	return out
}

func roleOrder(r Role) int {
	switch r {
	case PresidingOfficer:
		return 0
	case EmployeeMember:
		return 1
	case ExternalMember:
		return 2
	}
	return 3
}

func orPlaceholder(value, placeholder string) string {
	if strings.TrimSpace(value) == "" {
		return placeholder
	}
	return strings.TrimSpace(value)
}
