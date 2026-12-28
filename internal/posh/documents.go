package posh

import (
	"fmt"
	"strings"
)

// This file writes the three documents an employer has to be able to produce:
// the written order constituting the Internal Committee, the policy against
// sexual harassment, and the notice displayed at the workplace. It also writes
// the annual report as text that can be pasted into the District Officer's own
// format.
//
// They are drafts. Every one of them is a document the employer signs and is
// answerable for, so each carries a line saying what it is and what it is not,
// and leaves a square-bracketed blank where the employer has to decide
// something rather than guessing on their behalf. Nothing here is legal advice
// and none of it has been settled by a lawyer.

const draftNotice = "This is a draft produced by a tool from what you typed into it. It is not legal advice, it has not been settled by a lawyer, and the employer who signs it is answerable for it. Read it, fill in every [square bracket], and have it checked."

// blank renders a value or a square-bracketed instruction to supply one.
func blank(value, what string) string {
	if strings.TrimSpace(value) == "" {
		return "[" + what + "]"
	}
	return strings.TrimSpace(value)
}

type doc struct{ b strings.Builder }

func (d *doc) line(text string) {
	d.b.WriteString(text)
	d.b.WriteByte('\n')
}

func (d *doc) linef(format string, args ...any) {
	fmt.Fprintf(&d.b, format, args...)
	d.b.WriteByte('\n')
}

func (d *doc) blank()              { d.b.WriteByte('\n') }
func (d *doc) rule()               { d.line(strings.Repeat("-", 74)) }
func (d *doc) heading(text string) { d.blank(); d.line(strings.ToUpper(text)); d.rule() }
func (d *doc) wrapped(text string) { d.line(wrap(text, 74)) }
func (d *doc) String() string      { return d.b.String() }

// wrap breaks text at word boundaries so a plain-text document reads in a
// terminal, an email and a printed page alike.
func wrap(text string, width int) string {
	var out strings.Builder
	for i, paragraph := range strings.Split(text, "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		column := 0
		for j, word := range strings.Fields(paragraph) {
			switch {
			case j == 0:
				out.WriteString(word)
				column = len(word)
			case column+1+len(word) > width:
				out.WriteByte('\n')
				out.WriteString(word)
				column = len(word)
			default:
				out.WriteByte(' ')
				out.WriteString(word)
				column += 1 + len(word)
			}
		}
	}
	return out.String()
}

// header is the four lines every document starts with.
func (r *Register) header(d *doc, title string, on Date) {
	name := blank(r.Workplace.Name, "name of the employer")
	if unit := strings.TrimSpace(r.Workplace.Unit); unit != "" {
		name += " — " + unit
	}
	d.line(name)
	if address := strings.TrimSpace(r.Workplace.Address); address != "" {
		d.wrapped(address)
	}
	d.blank()
	d.line(strings.ToUpper(title))
	d.rule()
	if !on.Zero() {
		d.linef("Date: %s", on.Long())
	}
}

func (r *Register) signature(d *doc) {
	d.blank()
	d.blank()
	d.line(blank(r.Workplace.Signatory, "name of the signatory"))
	d.line(blank(r.Workplace.SignatoryPost, "post held"))
	d.linef("For and on behalf of %s", blank(r.Workplace.Name, "the employer"))
}

func (r *Register) footer(d *doc) {
	d.blank()
	d.rule()
	d.wrapped(draftNotice)
}

// ICOrder is the written order constituting the Internal Committee that
// section 4(1) requires. It names the Members seated on the date given.
func (r *Register) ICOrder(on Date) string {
	d := &doc{}
	ref := blank(r.Workplace.ICOrderRef, "order number")
	r.header(d, "Order constituting the Internal Committee", on)
	d.linef("Order No.: %s", ref)
	d.blank()
	d.wrapped(fmt.Sprintf("In exercise of the powers conferred by section 4(1) of the %s, the following Internal Committee is constituted for this workplace, to receive complaints of sexual harassment of women at the workplace and to deal with them in accordance with the Act and the %s.", ActName, RulesName))

	check := r.Committee(on)
	d.heading("Members")
	if len(check.Seated) == 0 {
		d.line("[no Member is recorded as seated on this date — nominate the Committee first]")
	}
	for i, m := range check.Seated {
		d.linef("%d. %s", i+1, m.Name)
		d.linef("   Seat: %s", m.Role.Label())
		if designation := strings.TrimSpace(m.Designation); designation != "" {
			d.linef("   Designation: %s", designation)
		}
		if m.Role == ExternalMember {
			d.linef("   Nominated from: %s", blank(m.Organisation, "organisation or basis of familiarity with these issues"))
		}
		d.linef("   Nominated on: %s; term to: %s", m.NominatedOn.Long(), m.TermEnds(r.Params).Long())
		if contact := contactLine(m); contact != "" {
			d.linef("   Contact: %s", contact)
		}
		d.blank()
	}

	d.heading("Terms of the appointment")
	d.wrapped(fmt.Sprintf("1. The Presiding Officer and every Member hold office for a term not exceeding %d years from the date of nomination, under section 4(3) of the Act.", r.Params.MaxTermYears))
	d.blank()
	d.wrapped("2. The Committee shall exercise the powers and perform the duties conferred on an Internal Committee by the Act, including the inquiry into a complaint under section 11, the recommendation of interim measures under section 12 while an inquiry is pending, and the submission of its report under section 13.")
	d.blank()
	d.wrapped("3. Every Member is bound by section 16 of the Act, which prohibits the publication or making known of the contents of a complaint, the identity and addresses of the aggrieved woman, the respondent and the witnesses, any information relating to the conciliation and inquiry proceedings, and the recommendations of the Committee and the action taken.")
	d.blank()
	d.wrapped(fmt.Sprintf("4. The Committee shall submit an annual report to the employer and to the District Officer in each calendar year, under section 21 of the Act. [Confirm the format and the date the District Officer of %s requires — this tool does not know it.]", blank(r.Workplace.District, "the district")))
	d.blank()
	d.wrapped("5. The employer shall provide the Committee with the facilities it needs to deal with a complaint and to conduct an inquiry, as section 19 requires.")
	d.blank()
	d.wrapped("6. " + r.sheBoxLine(on))

	if check.Workers < r.Params.MinWorkersForIC {
		d.heading("Note on the headcount")
		d.wrapped(fmt.Sprintf("This workplace is recorded as employing %d workers, fewer than the %d at which an Internal Committee is mandatory. Constituting one voluntarily is permitted and this order does so. Note that a complaint against the employer itself goes to the Local Committee in any case.", check.Workers, r.Params.MinWorkersForIC))
	}

	r.signature(d)
	r.footer(d)
	return d.String()
}

// sheBoxLine is the SHe-Box sentence for a document dated on: the
// registration as recorded by that date, or the step still to take.
func (r *Register) sheBoxLine(on Date) string {
	if w := r.Workplace; !w.SheBoxOn.Zero() && !w.SheBoxOn.After(on) {
		return fmt.Sprintf("The Committee is registered on the SHe-Box portal (%s), on %s, reference %s.", SheBoxPortal, w.SheBoxOn.Long(), blank(w.SheBoxRef, "reference"))
	}
	return "[" + SheBoxStep + "]"
}

func contactLine(m Member) string {
	parts := []string{}
	if email := strings.TrimSpace(m.Email); email != "" {
		parts = append(parts, email)
	}
	if phone := strings.TrimSpace(m.Phone); phone != "" {
		parts = append(parts, phone)
	}
	return strings.Join(parts, " · ")
}

// Policy is a draft policy against sexual harassment at the workplace. The Act
// does not prescribe a form of words; section 19 requires the employer to
// provide a safe working environment and to display the penal consequences and
// the order constituting the Committee, and a written policy is how an employer
// evidences that it has done so.
func (r *Register) Policy(on Date) string {
	d := &doc{}
	p := r.Params
	r.header(d, "Policy on the prevention of sexual harassment at the workplace", on)
	if !r.Workplace.PolicyAdoptedOn.Zero() {
		d.linef("Adopted on: %s", r.Workplace.PolicyAdoptedOn.Long())
	}

	d.heading("1. Purpose and scope")
	d.wrapped(fmt.Sprintf("This policy gives effect to the %s and the %s at this workplace. It applies to every workplace of the employer and to everybody at it, whatever their terms of employment: regular, temporary, ad hoc, daily wage, probationer, trainee, apprentice, contract worker and worker engaged through an agent, whether or not the employer knows of the engagement. It applies to a visitor to the workplace and, where work takes an employee elsewhere, to the place the work takes them and the transport provided by the employer, because the Act defines the workplace that widely.", ActName, RulesName))
	d.blank()
	d.wrapped("Section 3(1) of the Act is the rule this policy enforces: no woman shall be subjected to sexual harassment at any workplace.")

	d.heading("2. What sexual harassment means")
	d.wrapped("Section 2(n) of the Act defines sexual harassment as including any one or more of the following unwelcome acts or behaviour, whether directly or by implication:")
	d.blank()
	for _, item := range []string{
		"physical contact and advances;",
		"a demand or request for sexual favours;",
		"making sexually coloured remarks;",
		"showing pornography;",
		"any other unwelcome physical, verbal or non-verbal conduct of a sexual nature.",
	} {
		d.wrapped("  - " + item)
	}
	d.blank()
	d.wrapped("Section 3(2) adds the circumstances which, if they occur in relation to or are connected with any act or behaviour of sexual harassment, may amount to sexual harassment: an implied or explicit promise of preferential treatment in employment; an implied or explicit threat of detrimental treatment in employment; an implied or explicit threat about present or future employment status; interference with work, or the creation of an intimidating, offensive or hostile work environment; and humiliating treatment likely to affect health or safety.")
	d.blank()
	d.wrapped("The word that carries the weight is \"unwelcome\". Conduct is judged by whether it was welcome to the woman it was directed at, not by whether the person doing it meant any harm.")

	d.heading("3. The Internal Committee")
	check := r.Committee(on)
	d.wrapped(fmt.Sprintf("The employer has constituted an Internal Committee under section 4 of the Act by order %s. Its composition is fixed by section 4(2): a Presiding Officer who is a woman employed at a senior level at the workplace, not less than %d Members from amongst employees, and %d Member from amongst non-governmental organisations or associations committed to the cause of women, or a person familiar with issues relating to sexual harassment. Not less than %d of %d of the total Members nominated shall be women, under section 4(4).", blank(r.Workplace.ICOrderRef, "order number"), p.MinEmployeeMembers, p.MinExternalMembers, p.WomenShareNumerator, p.WomenShareDenominator))
	d.blank()
	if len(check.Seated) == 0 {
		d.line("[No Member is recorded as seated. Constitute the Committee and reissue this policy with the names and contact details.]")
	} else {
		d.line("The Committee as presently constituted:")
		d.blank()
		for _, m := range check.Seated {
			contact := contactLine(m)
			if contact == "" {
				contact = "[contact details — these have to be displayed at the workplace]"
			}
			d.wrapped(fmt.Sprintf("  - %s, %s — %s", m.Name, m.Role.Label(), contact))
		}
	}
	d.blank()
	d.wrapped(fmt.Sprintf("A Member holds office for a term not exceeding %d years from nomination (section 4(3)).", p.MaxTermYears))
	d.blank()
	d.wrapped("Where the complaint is against the employer itself, it does not go to the Internal Committee. It goes to the Local Committee constituted by the District Officer under section 6 of the Act.")

	d.heading("4. Making a complaint")
	d.wrapped(fmt.Sprintf("A complaint in writing may be made to the Internal Committee within %d months of the incident, or within %d months of the last incident where there is a series — section 9(1). Where the aggrieved woman is unable to make a complaint herself, the Act and the Rules allow a complaint to be made on her behalf.", p.ComplaintLimitMonths, p.ComplaintLimitMonths))
	d.blank()
	d.wrapped(fmt.Sprintf("The Committee may extend that period by a further period not exceeding %d months if it is satisfied that circumstances prevented the complaint being made in time, and it must record the reasons for the extension in writing — the proviso to section 9(1). A woman who is out of time should still come to the Committee: the decision whether to extend is the Committee's, and it cannot make it if nobody asks.", p.ComplaintExtensionMonths))

	d.heading("5. Conciliation")
	d.wrapped("Before it initiates an inquiry, and only at the request of the aggrieved woman, the Committee may take steps to settle the matter between her and the respondent through conciliation — section 10. No monetary settlement shall be made as a basis of conciliation. Where a settlement is arrived at, the Committee records it and forwards it to the employer, and no further inquiry is conducted into that complaint.")

	d.heading("6. Inquiry")
	d.wrapped(fmt.Sprintf("The Committee inquires into the complaint in accordance with the Rules. A copy of the complaint goes to the respondent within %d working days, and the respondent replies with documents and a list of witnesses within %d working days of receiving it. A minimum of %d Members, including the Presiding Officer, must be present for the inquiry to proceed.", p.CopyToRespondentWorkingDays, p.ReplyWorkingDays, p.InquiryQuorum))
	d.blank()
	d.wrapped(fmt.Sprintf("The inquiry shall be completed within %d days — section 11(4). The Committee's report goes to the employer within %d days of the completion of the inquiry — section 13(1) — and to both parties.", p.InquiryDays, p.ReportDays))
	d.blank()
	d.wrapped("The proceedings are not a trial and the Committee is not a court. It follows the principles of natural justice: both parties are heard, both see what is said against them, and neither party is permitted to bring a lawyer to represent them before the Committee.")

	d.heading("7. Interim measures while an inquiry is pending")
	d.wrapped(fmt.Sprintf("On the written request of the aggrieved woman, the Committee may recommend to the employer, while the inquiry is pending, that she be transferred, or the respondent be transferred, or that she be granted leave of up to %d months in addition to the leave she is otherwise entitled to, or such other relief as the Rules prescribe — section 12. Leave recommended under this section is not deducted from her own leave.", p.InterimLeaveMonths))

	d.heading("8. Action on the report")
	d.wrapped(fmt.Sprintf("Where the allegation is proved, the Committee recommends action against the respondent as misconduct, in accordance with the service rules or, where there are none, as the Rules prescribe, and may recommend the deduction of a sum from the respondent's salary or wages to be paid to the aggrieved woman. The employer shall act upon the recommendation within %d days of receiving it — section 13(4).", p.EmployerActionDays))
	d.blank()
	d.wrapped("Where the allegation is not proved, the Committee may recommend that no action be taken. That the allegation was not proved is not a finding that the complaint was false.")

	d.heading("9. A false or malicious complaint")
	d.wrapped("Section 14 of the Act provides for action where the Committee concludes that the allegation is malicious, or that the aggrieved woman or the person who made the complaint has made it knowing it to be false, or has produced a forged or misleading document. A mere inability to substantiate a complaint or to provide adequate proof does not attract it, and the Act says so. Malice has to be established in an inquiry of its own before any action is recommended.")

	d.heading("10. Confidentiality")
	d.wrapped("Section 16 of the Act prohibits the publication or communication to the public, press or media in any manner of the contents of a complaint, the identity and addresses of the aggrieved woman, the respondent and the witnesses, any information relating to the conciliation and inquiry proceedings, and the recommendations of the Committee and the action taken by the employer. Information about the justice secured to a victim may be disseminated without disclosing the names, addresses, identities or any particulars that could lead to the identification of the aggrieved woman and the witnesses.")
	d.blank()
	d.wrapped("Breach of confidentiality by a person entrusted with the duty is dealt with under the Act and under this employer's own service rules. In practical terms: the Committee's file stays in the custody of the Presiding Officer; it is not copied, forwarded or discussed outside the Committee; and the register the employer keeps for compliance purposes records case references and dates, not names.")

	d.heading("11. Protection from retaliation")
	d.wrapped("No person shall be subjected to any detriment for making a complaint, for giving evidence, or for assisting the Committee. Retaliation is misconduct under this policy and is dealt with as such, separately from the complaint it follows.")

	d.heading("12. Other remedies are not displaced")
	d.wrapped("Nothing in this policy or in the Act takes away a woman's right to go to the police. Several forms of sexual harassment are also offences under criminal law, and the Act requires the Committee, at her written request, to take steps to make a complaint to the police where the respondent's conduct constitutes an offence. She may do both, and the choice is hers.")

	d.heading("13. The employer's own duties")
	d.wrapped("Section 19 of the Act places duties on the employer, which this employer accepts: to provide a safe working environment; to display at a conspicuous place at the workplace the penal consequences of sexual harassment and the order constituting the Internal Committee; to organise workshops and awareness programmes at regular intervals to sensitise employees, and orientation programmes for the Members of the Committee; to provide the Committee with the facilities it needs; to assist in securing the attendance of the respondent and witnesses; to make available to the Committee the information it requires; to provide assistance to a woman who chooses to file a complaint under the Indian penal law; to treat sexual harassment as misconduct under the service rules and to initiate action for it; and to monitor the timely submission of the Committee's reports.")
	d.blank()
	d.wrapped("Failure to constitute an Internal Committee or otherwise to contravene the Act attracts a penalty under section 26, and on a repeated contravention a higher penalty and consequences for the employer's licence or registration. [Read the current text of section 26 for the figures — this tool deliberately does not state them.]")

	d.blank()
	d.wrapped(r.sheBoxLine(on))

	d.heading("14. Annual reporting")
	d.wrapped(fmt.Sprintf("The Committee submits an annual report to the employer and to the District Officer each calendar year under section 21, and the employer includes the number of cases filed and their disposal in its own annual report, or where no annual report is required, intimates the number to the District Officer, under section 22. The report for a year is prepared and filed by the %d %s following it. [Confirm the date and the format your District Officer requires — no provision this tool is sure of fixes one.]", p.AnnualDueDay, timeMonth(p.AnnualDueMonth)))

	d.heading("15. Review")
	d.wrapped("This policy is reviewed when the Act or the Rules are amended, when the Committee is reconstituted, and in any case at least once a year. [State who owns the review.]")

	r.signature(d)
	r.footer(d)
	return d.String()
}

// DisplayNotice is the notice section 19(b) requires to be displayed at a
// conspicuous place at the workplace. It is deliberately short, because a
// notice nobody reads protects nobody.
func (r *Register) DisplayNotice(on Date) string {
	d := &doc{}
	check := r.Committee(on)
	r.header(d, "Notice — sexual harassment at the workplace is prohibited", on)
	d.blank()
	d.wrapped("Displayed under section 19(b) of the " + ActName + ".")

	d.heading("The law")
	d.wrapped("No woman shall be subjected to sexual harassment at any workplace — section 3(1) of the Act. Sexual harassment is misconduct at this workplace and action is taken for it under the service rules.")
	d.blank()
	d.wrapped("Several forms of sexual harassment are also offences under criminal law, and an aggrieved woman may go to the police whether or not she complains to the Committee. The Committee will assist her to do so if she asks in writing.")
	d.blank()
	d.wrapped("An employer who fails to constitute an Internal Committee, or who otherwise contravenes the Act, is liable to a penalty under section 26 of the Act, and on a repeated contravention to a higher penalty and to consequences for its licence or registration.")

	d.heading("Where to complain")
	d.wrapped(fmt.Sprintf("In writing to the Internal Committee, within %d months of the incident or of the last incident in a series. The Committee may allow a further %d months for reasons recorded in writing. Ask even if you are out of time.", r.Params.ComplaintLimitMonths, r.Params.ComplaintExtensionMonths))
	d.blank()
	if len(check.Seated) == 0 {
		d.line("[No Member is recorded. This notice cannot be displayed until the Committee is constituted.]")
	}
	for _, m := range check.Seated {
		contact := contactLine(m)
		if contact == "" {
			contact = "[contact details]"
		}
		d.wrapped(fmt.Sprintf("  %s — %s", m.Name, m.Role.Label()))
		d.wrapped(fmt.Sprintf("    %s", contact))
	}
	d.blank()
	d.wrapped(fmt.Sprintf("A complaint against the employer goes instead to the Local Committee of %s, constituted by the District Officer under section 6 of the Act. [Add the Local Committee's address — your District Officer has it.]", blank(r.Workplace.District, "the district")))

	d.heading("Confidentiality")
	d.wrapped("Section 16 of the Act prohibits the publication or making known of the contents of a complaint, the identity of the woman, the respondent or the witnesses, the proceedings, the recommendations and the action taken. Complaining will not be made public.")
	d.blank()
	d.wrapped("No one will be penalised for making a complaint, giving evidence or assisting the Committee.")

	r.footer(d)
	return d.String()
}

// AnnualReportText is the annual report under section 21, as text to be
// transcribed into the District Officer's own format.
func (r *Register) AnnualReportText(year int) string {
	a := r.AnnualFor(year)
	d := &doc{}
	r.header(d, fmt.Sprintf("Annual report of the Internal Committee for the year %d", year), Date{})
	d.linef("Period: %s to %s", a.From.Long(), a.To.Long())
	d.linef("Prepared for: the employer, and the District Officer of %s", blank(r.Workplace.District, "the district"))
	d.linef("Addressed to: %s", blank(r.Workplace.DistrictOfficer, "name or office of the District Officer"))
	d.linef("To be filed by: %s", a.DueOn.Long())
	d.blank()
	d.wrapped(fmt.Sprintf("Submitted under section 21 of the %s. The figures below are drawn from the Committee's case register. No name of any aggrieved woman, respondent or witness appears in this report, as section 16 requires.", ActName))

	d.heading("The figures")
	d.linef("  (a) Number of complaints of sexual harassment received in the year        %d", a.Received)
	d.linef("  (b) Number of complaints disposed of during the year                      %d", a.Disposed)
	d.linef("  (c) Number of cases pending for more than %d days at the year end        %d", r.Params.InquiryDays, a.PendingBeyondInquiryPeriod)
	d.linef("  (d) Number of workshops or awareness programmes carried out               %d", a.Workshops)
	d.line("  (e) Nature of the action taken by the employer                             see below")
	d.blank()
	d.wrapped(fmt.Sprintf("For the Committee's own reference, not part of (a) to (e): %d case(s) were carried into the year, and %d were open at the year end. %d people attended the workshops and awareness programmes.", a.CarriedIn, a.PendingTotal, a.WorkshopParticipants))

	d.heading("(e) Nature of the action taken by the employer")
	if len(a.ActionsTaken) == 0 {
		if a.Disposed == 0 {
			d.wrapped("No complaint was disposed of in the year, so no action arises.")
		} else {
			d.line("[Nothing is recorded against the cases disposed of in the year. State the action taken.]")
		}
	}
	for _, action := range a.ActionsTaken {
		d.wrapped("  - " + action)
	}

	if len(a.Breakdown) > 0 {
		d.heading("How the year's cases ended (for the Committee's own reference)")
		for _, row := range a.Breakdown {
			d.linef("  %-42s %d", row.Label, row.Count)
		}
	}

	if len(r.Awareness) > 0 {
		d.heading("Workshops and awareness programmes in the year")
		for _, item := range r.Awareness {
			if item.On.Before(a.From) || item.On.After(a.To) {
				continue
			}
			d.linef("  %s  %s (%d participants)", item.On.String(), item.Kind, item.Participants)
		}
	}

	if len(a.Notes) > 0 {
		d.heading("Before this is filed")
		for _, note := range a.Notes {
			d.wrapped("  - " + note)
			d.blank()
		}
	}

	d.heading("Certification")
	d.wrapped("The Internal Committee certifies that the figures above are drawn from its register and are correct to the best of its knowledge.")
	d.blank()
	d.blank()
	check := r.Committee(a.To)
	presiding := "[Presiding Officer]"
	for _, m := range check.Seated {
		if m.Role == PresidingOfficer {
			presiding = m.Name
			break
		}
	}
	d.line(presiding)
	d.line("Presiding Officer, Internal Committee")
	d.line(blank(r.Workplace.Name, "name of the employer"))

	d.blank()
	d.rule()
	d.wrapped("The format of the annual report is prescribed by the Rules made under the Act, and the District Officer may ask for it in a particular form. This is the figures gathered and checked, not the form. Confirm the current Rules and your District Officer's own format before filing.")
	r.footer(d)
	return d.String()
}
