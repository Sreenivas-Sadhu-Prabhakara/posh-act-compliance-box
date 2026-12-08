// Package posh holds every rule this tool applies under the Sexual Harassment
// of Women at Workplace (Prevention, Prohibition and Redressal) Act, 2013 and
// the Rules of 2013 made under it: the composition of an Internal Committee,
// the statutory clocks on a complaint, the annual-report figures and the
// documents an employer has to issue. It is pure logic — no files, no network,
// no clock other than the date it is handed.
package posh

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date is a calendar day with no time and no zone. Every date in this tool is
// a day written on a complaint, an order or a report, and a clock or a zone
// has no business near it.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// ISO is the only format read or written: YYYY-MM-DD, which is what an
// <input type="date"> sends.
const ISO = "2006-01-02"

// NewDate normalises as it builds, so NewDate(2026, 13, 1) is January 2027.
func NewDate(year int, month time.Month, day int) Date {
	return fromTime(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

func fromTime(t time.Time) Date {
	return Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}

func (d Date) time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// Zero reports whether the date was never set, which here means "that step
// has not happened yet".
func (d Date) Zero() bool { return d == Date{} }

// String renders YYYY-MM-DD, or an empty string for a date never set.
func (d Date) String() string {
	if d.Zero() {
		return ""
	}
	return d.time().Format(ISO)
}

// Long renders the date the way an office order writes it: 4 March 2026.
func (d Date) Long() string {
	if d.Zero() {
		return ""
	}
	return d.time().Format("2 January 2006")
}

func (d Date) Before(o Date) bool { return d.time().Before(o.time()) }
func (d Date) After(o Date) bool  { return d.time().After(o.time()) }

// ParseDate reads YYYY-MM-DD and rejects a day that does not exist in its
// month. An empty string parses to the zero date: "not yet" is a legitimate
// answer from a form.
func ParseDate(raw string) (Date, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Date{}, nil
	}
	t, err := time.ParseInLocation(ISO, raw, time.UTC)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a date in YYYY-MM-DD form", raw)
	}
	return fromTime(t), nil
}

// MustParseDate is for tests and literals in this repository.
func MustParseDate(raw string) Date {
	d, err := ParseDate(raw)
	if err != nil {
		panic(err)
	}
	return d
}

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

func (d *Date) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("could not read a date from %s", string(raw))
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// Today is the day on this machine, in this machine's own zone.
func Today() Date {
	now := time.Now()
	return NewDate(now.Year(), now.Month(), now.Day())
}

// DaysBetween counts whole days from a to b, negative when b is earlier.
func DaysBetween(a, b Date) int {
	if a.Zero() || b.Zero() {
		return 0
	}
	return int(b.time().Sub(a.time()).Hours() / 24)
}

// AddDays moves a date by whole calendar days.
func AddDays(d Date, days int) Date {
	if d.Zero() {
		return d
	}
	return fromTime(d.time().AddDate(0, 0, days))
}

// AddMonths moves a date by whole months and clamps to the end of the target
// month instead of overflowing into the next one. Go's own AddDate turns 30
// November plus three months into 2 March; a three-month limitation period
// that starts on 30 November ends on the last day of February.
func AddMonths(d Date, months int) Date {
	if d.Zero() {
		return d
	}
	first := time.Date(d.Year, d.Month+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	day := d.Day
	if last := first.AddDate(0, 1, -1).Day(); day > last {
		day = last
	}
	return Date{Year: first.Year(), Month: first.Month(), Day: day}
}

// IsWorkingDay reports whether the workplace is open on d under the owner's
// own weekly-off days and holiday list.
func (p Params) IsWorkingDay(d Date) bool {
	weekday := int(d.time().Weekday())
	for _, off := range p.WeeklyOff {
		if off == weekday {
			return false
		}
	}
	for _, holiday := range p.Holidays {
		if holiday == d {
			return false
		}
	}
	return true
}

// AddWorkingDays returns the n-th working day after start. The start day
// itself is not counted: a complaint received on Monday has its first working
// day on Tuesday.
func AddWorkingDays(start Date, n int, p Params) Date {
	if start.Zero() || n <= 0 {
		return start
	}
	d := start
	// Validate refuses a week with no working day, but a hand-edited data file
	// could still carry one; the bound keeps that from spinning for ever.
	for guard := 0; n > 0 && guard < 4000; guard++ {
		d = AddDays(d, 1)
		if p.IsWorkingDay(d) {
			n--
		}
	}
	return d
}
