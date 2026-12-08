package posh

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"2026-03-04", "2026-03-04", false},
		{" 2026-03-04 ", "2026-03-04", false},
		{"", "", false},
		{"2026-02-30", "", true}, // February has no thirtieth
		{"2026-13-01", "", true}, // no thirteenth month
		{"04-03-2026", "", true}, // not ISO
		{"4 March 2026", "", true},
	}
	for _, c := range cases {
		got, err := ParseDate(c.raw)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseDate(%q) accepted a date that does not exist", c.raw)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseDate(%q): %v", c.raw, err)
			continue
		}
		if got.String() != c.want {
			t.Errorf("ParseDate(%q) = %q, want %q", c.raw, got.String(), c.want)
		}
	}
}

func TestDateJSONRoundTrip(t *testing.T) {
	type holder struct {
		On Date `json:"on"`
	}
	raw, err := json.Marshal(holder{MustParseDate("2026-03-04")})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"on":"2026-03-04"}` {
		t.Fatalf("marshalled to %s", raw)
	}
	var back holder
	if err := json.Unmarshal([]byte(`{"on":"2026-03-04"}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.On != MustParseDate("2026-03-04") {
		t.Fatalf("round trip gave %v", back.On)
	}
	// A date never set must survive the round trip as never set, because "that
	// step has not happened yet" is a legitimate answer from a form.
	var empty holder
	if err := json.Unmarshal([]byte(`{"on":""}`), &empty); err != nil {
		t.Fatal(err)
	}
	if !empty.On.Zero() {
		t.Fatalf("an empty date became %v", empty.On)
	}
	if err := json.Unmarshal([]byte(`{"on":"2026-02-30"}`), &empty); err == nil {
		t.Fatal("unmarshalling accepted 30 February")
	}
}

func TestAddMonthsClampsToEndOfMonth(t *testing.T) {
	// The reason AddMonths exists: time.AddDate would turn 30 November plus
	// three months into 2 March, which would give a complainant two days she
	// does not have, or take two days she does.
	cases := []struct{ from, want string }{
		{"2025-11-30", "2026-02-28"},
		{"2027-11-30", "2028-02-29"}, // 2028 is a leap year
		{"2026-01-31", "2026-04-30"},
		{"2026-03-04", "2026-06-04"},
		{"2026-10-31", "2027-01-31"},
	}
	for _, c := range cases {
		got := AddMonths(MustParseDate(c.from), 3)
		if got.String() != c.want {
			t.Errorf("AddMonths(%s, 3) = %s, want %s", c.from, got, c.want)
		}
	}
	if !AddMonths(Date{}, 3).Zero() {
		t.Error("AddMonths moved a date that was never set")
	}
}

func TestDaysBetweenAndAddDays(t *testing.T) {
	if got := DaysBetween(MustParseDate("2026-01-01"), MustParseDate("2026-04-01")); got != 90 {
		t.Errorf("1 January to 1 April is %d days, want 90", got)
	}
	if got := DaysBetween(MustParseDate("2026-04-01"), MustParseDate("2026-01-01")); got != -90 {
		t.Errorf("backwards is %d days, want -90", got)
	}
	if got := DaysBetween(Date{}, MustParseDate("2026-01-01")); got != 0 {
		t.Errorf("a date never set gives %d days, want 0", got)
	}
	// Crossing a daylight-saving change must not lose or gain a day; every
	// date in this tool is held in UTC for exactly that reason.
	if got := AddDays(MustParseDate("2026-03-28"), 1); got.String() != "2026-03-29" {
		t.Errorf("AddDays over a clock change gave %s", got)
	}
}

func TestWorkingDays(t *testing.T) {
	p := DefaultParams() // Sunday off
	// 2026-03-02 is a Monday. Seven working days with only Sunday off lands on
	// the following Tuesday, because the Sunday in between does not count.
	monday := MustParseDate("2026-03-02")
	if monday.time().Weekday() != time.Monday {
		t.Fatalf("the fixture date is a %s, not a Monday", monday.time().Weekday())
	}
	if got := AddWorkingDays(monday, 7, p); got.String() != "2026-03-10" {
		t.Errorf("seven working days from Monday 2 March = %s, want 2026-03-10", got)
	}

	// A five-day week pushes the same deadline later, which is why the tool
	// defaults to six days: it never invents time the Committee does not have.
	fiveDay := p
	fiveDay.WeeklyOff = []int{0, 6}
	if got := AddWorkingDays(monday, 7, fiveDay); got.String() != "2026-03-11" {
		t.Errorf("seven working days on a five-day week = %s, want 2026-03-11", got)
	}

	// A holiday in the middle is skipped too.
	withHoliday := p
	withHoliday.Holidays = []Date{MustParseDate("2026-03-04")}
	if got := AddWorkingDays(monday, 7, withHoliday); got.String() != "2026-03-11" {
		t.Errorf("with a holiday = %s, want 2026-03-11", got)
	}

	if got := AddWorkingDays(monday, 0, p); got != monday {
		t.Error("nought working days moved the date")
	}
	if got := AddWorkingDays(Date{}, 7, p); !got.Zero() {
		t.Error("AddWorkingDays moved a date that was never set")
	}
}

func TestIsWorkingDay(t *testing.T) {
	p := DefaultParams()
	p.Holidays = []Date{MustParseDate("2026-03-04")}
	if p.IsWorkingDay(MustParseDate("2026-03-01")) { // a Sunday
		t.Error("Sunday counted as a working day with Sunday off")
	}
	if p.IsWorkingDay(MustParseDate("2026-03-04")) {
		t.Error("a recorded holiday counted as a working day")
	}
	if !p.IsWorkingDay(MustParseDate("2026-03-03")) {
		t.Error("an ordinary Tuesday did not count as a working day")
	}
}

func TestLongFormat(t *testing.T) {
	if got := MustParseDate("2026-03-04").Long(); got != "4 March 2026" {
		t.Errorf("Long() = %q", got)
	}
	if got := (Date{}).Long(); got != "" {
		t.Errorf("Long() of a date never set = %q, want empty", got)
	}
}
