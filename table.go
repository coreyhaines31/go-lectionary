package lectionary

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

// table is data/bcp-1871-lessons.tsv: one line per calendar day from 01-01 to 12-31 (366
// lines). See data/NOTICE.md for the source and the line format.
//
//go:embed data/bcp-1871-lessons.tsv
var table string

// Lesson is one appointed lesson, as a reference only.
type Lesson struct {
	// Reference is the readable reference, such as "Genesis 1:20-2:3" or "Ezra 1; Ezra 3".
	Reference string `json:"reference"`
	// Proper is true when this is a proper lesson for the day's holy day rather than the daily
	// course.
	Proper bool `json:"proper"`
	// Passages is the reference split into passages.
	Passages []Passage `json:"passages"`
}

// Office is the first and second lessons at one service.
type Office struct {
	First  Lesson `json:"first"`
	Second Lesson `json:"second"`
}

// Readings is the lessons the calendar appoints for one date.
type Readings struct {
	// Date is the date as YYYY-MM-DD.
	Date string `json:"date"`
	// HolyDay is the fixed holy day on this date, such as "Epiphany", or nil on an ordinary day.
	HolyDay *string `json:"holy_day"`
	Morning Office  `json:"morning"`
	Evening Office  `json:"evening"`
}

// monthStart is the index of each month's first day in the 366-line table, which always has
// February 29.
var monthStart = [12]int{0, 31, 60, 91, 121, 152, 182, 213, 244, 274, 305, 335}

// tableLines is the table split into lines, January 1 first.
var tableLines = sync.OnceValue(func() []string {
	return strings.Split(strings.TrimSuffix(table, "\n"), "\n")
})

// lesson builds a lesson from one table cell; a leading '*' marks a proper lesson. The
// reference is rebuilt from the parsed passages, so the two always agree. A test checks that
// every cell parses, so the raw-text fallback is never taken.
func lesson(cell string) Lesson {
	raw, proper := strings.CutPrefix(cell, "*")
	passages, err := ParseReference(raw)
	if err != nil || len(passages) == 0 {
		return Lesson{Reference: raw, Proper: proper, Passages: []Passage{}}
	}
	return Lesson{Reference: FormatReference(passages), Proper: proper, Passages: passages}
}

// readingsFrom builds the readings for d from its table line.
func readingsFrom(d Date, line string) Readings {
	f := strings.Split(line, "\t")
	r := Readings{
		Date:    d.String(),
		Morning: Office{First: lesson(f[2]), Second: lesson(f[3])},
		Evening: Office{First: lesson(f[4]), Second: lesson(f[5])},
	}
	if holy := f[1]; holy != "" {
		r.HolyDay = &holy
	}
	return r
}

// line returns the table line for month and day.
func line(month, day int) string {
	return tableLines()[monthStart[month-1]+day-1]
}

// ForDate returns the lessons for d, which should come from ParseDate or otherwise be a real
// date; it panics when d.Month is outside 1 to 12. February 29 has its own lessons in the
// table, so a leap day gets them; ParseDate refuses February 29 in other years.
func ForDate(d Date) Readings {
	return readingsFrom(d, line(d.Month, d.Day))
}

// Lookup returns the lessons for a YYYY-MM-DD date, such as "2026-12-25". A failure is a
// *DateError.
func Lookup(text string) (Readings, error) {
	d, err := ParseDate(text)
	if err != nil {
		return Readings{}, err
	}
	return ForDate(d), nil
}

// ForMonth returns the lessons for every day of month in year, first day first (28 or 29
// days in February). A year outside 1 to 9999 or a month outside 1 to 12 is a *DateError.
func ForMonth(year, month int) ([]Readings, error) {
	if year < 1 || year > 9999 || month < 1 || month > 12 {
		return nil, &DateError{
			Input:  fmt.Sprintf("%d-%d", year, month),
			Reason: "the year must be 1 to 9999 and the month 1 to 12",
		}
	}
	n := DaysInMonth(year, month)
	out := make([]Readings, n)
	for day := 1; day <= n; day++ {
		d := Date{Year: year, Month: month, Day: day}
		out[day-1] = readingsFrom(d, line(month, day))
	}
	return out, nil
}

// LookupMonth returns the lessons for every day of a YYYY-MM month, such as "2026-12". A
// failure is a *DateError.
func LookupMonth(text string) ([]Readings, error) {
	year, month, err := ParseMonth(text)
	if err != nil {
		return nil, err
	}
	return ForMonth(year, month)
}
