package posh

import (
	"regexp"
	"strings"
	"testing"
)

// money finds an amount written as rupees, in any of the forms a drafter
// reaches for.
var money = regexp.MustCompile(`(?i)\brs\.?\s*[0-9]`)

// flat collapses the line wrapping and the case so a test can look for a
// phrase without caring where the 74-character wrap happened to break it.
func flat(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// has reports whether the document contains the phrase, ignoring wrapping and
// case.
func has(text, phrase string) bool { return strings.Contains(flat(text), flat(phrase)) }

func TestWrapKeepsWordsWholeAndRespectsTheWidth(t *testing.T) {
	text := "The inquiry shall be completed within a period of ninety days from the date of the complaint, and the report follows within ten days of that."
	wrapped := wrap(text, 40)
	for _, line := range strings.Split(wrapped, "\n") {
		if len(line) > 40 {
			t.Errorf("a line is %d characters: %q", len(line), line)
		}
	}
	// No word may be lost or cut in half.
	if strings.Join(strings.Fields(wrapped), " ") != strings.Join(strings.Fields(text), " ") {
		t.Error("wrapping changed the words")
	}
	// A paragraph break survives.
	if got := wrap("one\ntwo", 40); got != "one\ntwo" {
		t.Errorf("wrap lost a paragraph break: %q", got)
	}
}

func TestICOrderNamesEverySeatedMember(t *testing.T) {
	r := seeded(t)
	order := r.ICOrder(MustParseDate("2026-06-01"))
	for _, m := range properCommittee() {
		if !has(order, m.Name) {
			t.Errorf("the order does not name %s", m.Name)
		}
	}
	for _, want := range []string{
		"Presiding Officer",
		"Member (external)",
		"Sakhi Resource Centre",
		"section 4(1)",
		"section 4(3)",
		"section 16",
		"KTPL/HR/IC/2026/01",
		"Kaveri Textiles Private Limited",
		draftNotice,
	} {
		if !has(order, want) {
			t.Errorf("the order does not contain %q", want)
		}
	}
}

func TestDocumentsLeaveSquareBracketedBlanksRatherThanGuessing(t *testing.T) {
	// An employer who has typed nothing in must get a document with visible
	// holes, not a document that quietly invents their details.
	r := New()
	r.Workplace.Workers = 30
	order := r.ICOrder(MustParseDate("2026-06-01"))
	for _, want := range []string{
		"[name of the employer]",
		"[order number]",
		"[no Member is recorded as seated on this date",
	} {
		if !has(order, want) {
			t.Errorf("the order does not contain %q", want)
		}
	}
	notice := r.DisplayNotice(MustParseDate("2026-06-01"))
	if !has(notice, "[No Member is recorded.") {
		t.Error("the display notice did not refuse to be displayed without a Committee")
	}
}

func TestPolicyStatesTheActsOwnPeriodsFromTheParameters(t *testing.T) {
	r := seeded(t)
	policy := r.Policy(MustParseDate("2026-06-01"))
	for _, want := range []string{
		"no woman shall be subjected to sexual harassment at any workplace",
		"section 2(n)",
		"section 3(2)",
		"within 3 months of the incident",
		"within 90 days",
		"within 10 days of the completion of the inquiry",
		"within 60 days of receiving it",
		"section 16",
		"section 19",
		"section 14",
		"section 10",
		"No monetary settlement shall be made as a basis of conciliation",
		"Asha Rao",
	} {
		if !has(policy, want) {
			t.Errorf("the policy does not contain %q", want)
		}
	}

	// Change a period and the policy must change with it: the document is
	// generated from the parameters, not from a fixed string.
	r.Params.InquiryDays = 120
	amended := r.Policy(MustParseDate("2026-06-01"))
	if !has(amended, "within 120 days") {
		t.Error("the policy did not follow an amended inquiry period")
	}
	if has(amended, "completed within 90 days") {
		t.Error("the policy still carries the old inquiry period")
	}
}

func TestNoDocumentStatesAPenaltyAmount(t *testing.T) {
	// Section 26 provides a penalty and this tool deliberately does not state
	// the figure: a wrong rupee amount in a document an employer signs is
	// worse than no amount at all. This test is the guard on that decision.
	r := seeded(t)
	documents := []string{
		r.ICOrder(MustParseDate("2026-06-01")),
		r.Policy(MustParseDate("2026-06-01")),
		r.DisplayNotice(MustParseDate("2026-06-01")),
		r.AnnualReportText(2026),
	}
	for i, text := range documents {
		for _, forbidden := range []string{"fifty thousand", "50,000", "₹", "rupees", "lakh"} {
			if strings.Contains(flat(text), forbidden) {
				t.Errorf("document %d states a money figure (%q); the Act's penalties are not this tool's to quote", i, forbidden)
			}
		}
		if money.MatchString(text) {
			t.Errorf("document %d states an amount in rupees: %q", i, money.FindString(text))
		}
	}
}

func TestEveryDocumentSaysItIsADraftAndNotAdvice(t *testing.T) {
	r := seeded(t)
	for name, text := range map[string]string{
		"ic-order": r.ICOrder(MustParseDate("2026-06-01")),
		"policy":   r.Policy(MustParseDate("2026-06-01")),
		"notice":   r.DisplayNotice(MustParseDate("2026-06-01")),
		"annual":   r.AnnualReportText(2026),
	} {
		if !has(text, "not legal advice") {
			t.Errorf("%s does not say it is not legal advice", name)
		}
	}
}

func TestAnnualReportTextCarriesTheFigures(t *testing.T) {
	r := yearOfCases(t)
	text := r.AnnualReportText(2026)
	for _, want := range []string{
		"Annual report of the Internal Committee for the year 2026",
		"section 21",
		"Deputy Commissioner, Mysuru District",
		"written warning and transfer",
		"no action; allegation not proved",
		"All-staff workshop",
		"Presiding Officer, Internal Committee",
		"Asha Rao",
	} {
		if !has(text, want) {
			t.Errorf("the annual report does not contain %q", want)
		}
	}
	// The counted figures have to appear as figures, on their own lines.
	for _, want := range []string{"received in the year", "disposed of during the year", "pending for more than 90 days"} {
		if !has(text, want) {
			t.Errorf("the annual report does not state %q", want)
		}
	}
	// A workshop from the year before must not be listed under this year.
	if has(text, "2025-09-01") {
		t.Error("the report lists a workshop from 2025")
	}
}

func TestICOrderNotesAVoluntaryCommitteeBelowTheThreshold(t *testing.T) {
	r := seeded(t)
	r.Workplace.Workers = 6
	order := r.ICOrder(MustParseDate("2026-06-01"))
	if !has(order, "fewer than the 10 at which an Internal Committee is mandatory") {
		t.Error("the order did not note that the Committee is voluntary at this headcount")
	}
	if !has(order, "goes to the Local Committee") {
		t.Error("the order did not note where a complaint against the employer goes")
	}
}
