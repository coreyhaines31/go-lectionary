package lectionary

import (
	"fmt"
	"strings"
)

// Date is a calendar date in the Gregorian calendar.
type Date struct {
	Year  int
	Month int
	Day   int
}

// DateError reports text that is not a valid YYYY-MM-DD date (or YYYY-MM month).
type DateError struct {
	Input  string // the text as given, before trimming
	Reason string // why it was refused
}

func (e *DateError) Error() string {
	return fmt.Sprintf("invalid date \"%s\": %s", e.Input, e.Reason)
}

// IsLeapYear reports whether year has a February 29 (Gregorian rule).
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

// DaysInMonth returns the number of days in month (1 to 12) of year, or 0 for a month outside
// 1 to 12.
func DaysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	}
	return 0
}

var monthNames = [...]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

// MonthName returns the English name of month (1 to 12), or "" for any other number.
func MonthName(month int) string {
	if month < 1 || month > 12 {
		return ""
	}
	return monthNames[month-1]
}

// trim removes the ASCII whitespace Blood's trim removes: space, tab, newline, form feed and
// carriage return (not vertical tab or non-ASCII spaces).
func trim(s string) string {
	return strings.Trim(s, " \t\n\f\r")
}

// digits reads s[at:at+n] as ASCII decimal digits, or fails with reason.
func digits(s string, at, n int, input, reason string) (int, error) {
	v := 0
	for _, c := range []byte(s[at : at+n]) {
		if c < '0' || c > '9' {
			return 0, &DateError{Input: input, Reason: reason}
		}
		v = v*10 + int(c-'0')
	}
	return v, nil
}

// yearMonth reads the YYYY-MM prefix of s, already checked for length and the dash, and checks
// both ranges.
func yearMonth(s, input string) (year, month int, err error) {
	if year, err = digits(s, 0, 4, input, "the year must be four digits"); err != nil {
		return 0, 0, err
	}
	if month, err = digits(s, 5, 2, input, "the month must be two digits"); err != nil {
		return 0, 0, err
	}
	return year, month, nil
}

func checkYearMonth(input string, year, month int) error {
	if year == 0 {
		return &DateError{Input: input, Reason: "the year must be from 0001 to 9999"}
	}
	if month < 1 || month > 12 {
		return &DateError{Input: input, Reason: "the month must be from 01 to 12"}
	}
	return nil
}

// ParseDate parses YYYY-MM-DD, such as "2026-12-25", ignoring surrounding spaces. February 29
// is accepted only in a leap year. A failure is a *DateError.
func ParseDate(text string) (Date, error) {
	s := trim(text)
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return Date{}, &DateError{Input: text, Reason: "expected YYYY-MM-DD, such as 2026-12-25"}
	}
	year, month, err := yearMonth(s, text)
	if err != nil {
		return Date{}, err
	}
	day, err := digits(s, 8, 2, text, "the day must be two digits")
	if err != nil {
		return Date{}, err
	}
	if err := checkYearMonth(text, year, month); err != nil {
		return Date{}, err
	}
	if last := DaysInMonth(year, month); day < 1 || day > last {
		if month == 2 && day == 29 {
			return Date{}, &DateError{Input: text, Reason: fmt.Sprintf("%d is not a leap year, so February has 28 days", year)}
		}
		return Date{}, &DateError{Input: text, Reason: fmt.Sprintf("day %d is outside %s, which has %d days", day, MonthName(month), last)}
	}
	return Date{Year: year, Month: month, Day: day}, nil
}

// ParseMonth parses YYYY-MM, such as "2026-12", into its year and month, ignoring surrounding
// spaces. A failure is a *DateError.
func ParseMonth(text string) (year, month int, err error) {
	s := trim(text)
	if len(s) != 7 || s[4] != '-' {
		return 0, 0, &DateError{Input: text, Reason: "expected YYYY-MM, such as 2026-12"}
	}
	if year, month, err = yearMonth(s, text); err != nil {
		return 0, 0, err
	}
	if err := checkYearMonth(text, year, month); err != nil {
		return 0, 0, err
	}
	return year, month, nil
}

// String formats d as YYYY-MM-DD, zero-padded.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}
