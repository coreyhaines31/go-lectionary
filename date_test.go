package lectionary

import (
	"errors"
	"strings"
	"testing"
)

// expectBadDate asserts that text is refused with a *DateError that keeps the input as given
// and whose reason mentions part.
func expectBadDate(t *testing.T, text, part string) {
	t.Helper()
	_, err := ParseDate(text)
	var e *DateError
	if !errors.As(err, &e) {
		t.Fatalf("ParseDate(%q) = %v, want a *DateError", text, err)
	}
	if e.Input != text {
		t.Errorf("ParseDate(%q): Input = %q", text, e.Input)
	}
	if !strings.Contains(e.Reason, part) {
		t.Errorf("ParseDate(%q): reason %q does not mention %q", text, e.Reason, part)
	}
}

func TestParseDate(t *testing.T) {
	d, err := ParseDate("2026-12-25")
	if err != nil || d != (Date{2026, 12, 25}) || d.String() != "2026-12-25" {
		t.Fatalf("ParseDate(2026-12-25) = %v, %v", d, err)
	}
}

func TestParseDateTrimsAndPads(t *testing.T) {
	d, err := ParseDate(" 0033-04-03 ")
	if err != nil || d != (Date{33, 4, 3}) || d.String() != "0033-04-03" {
		t.Fatalf("ParseDate(\" 0033-04-03 \") = %v, %v", d, err)
	}
	// Only ASCII space, tab, newline, form feed and carriage return are trimmed.
	for _, ok := range []string{"\t2026-01-01", "2026-01-01\n", "\f2026-01-01\r"} {
		if _, err := ParseDate(ok); err != nil {
			t.Errorf("ParseDate(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{"\v2026-01-01", "\u00a02026-01-01"} {
		expectBadDate(t, bad, "expected YYYY-MM-DD")
	}
}

func TestFebruary29FollowsGregorianRule(t *testing.T) {
	for _, s := range []string{"2028-02-29", "2000-02-29"} {
		if d, err := ParseDate(s); err != nil || d.Day != 29 {
			t.Errorf("ParseDate(%q) = %v, %v", s, d, err)
		}
	}
	expectBadDate(t, "2026-02-29", "2026 is not a leap year, so February has 28 days")
	expectBadDate(t, "1900-02-29", "not a leap year")
	expectBadDate(t, "2028-02-30", "day 30 is outside February, which has 29 days")
}

func TestParseDateRefusesDaysPastMonthEnd(t *testing.T) {
	expectBadDate(t, "2026-04-31", "day 31 is outside April, which has 30 days")
	expectBadDate(t, "2026-01-32", "January, which has 31 days")
	expectBadDate(t, "2026-01-00", "day 0 is outside January")
}

func TestParseDateRefusesMalformedText(t *testing.T) {
	cases := []struct{ text, part string }{
		{"", "expected YYYY-MM-DD"},
		{"2026-1-5", "expected YYYY-MM-DD"},
		{"2026/12/25", "expected YYYY-MM-DD"},
		{"2026-12-25T00", "expected YYYY-MM-DD"},
		{"+2026-01-01", "expected YYYY-MM-DD"},
		{"20x6-12-25", "year must be four digits"},
		{"2026-1a-25", "month must be two digits"},
		{"2026-12-2x", "day must be two digits"},
		// Every field must be digits before any range is checked.
		{"2026-13-xx", "day must be two digits"},
		{"2026-13-01", "month must be from 01 to 12"},
		{"2026-00-10", "month must be from 01 to 12"},
		{"0000-01-01", "year must be from 0001 to 9999"},
	}
	for _, c := range cases {
		expectBadDate(t, c.text, c.part)
	}
}

func TestDateErrorMessage(t *testing.T) {
	_, err := ParseDate("2026-02-29")
	want := `invalid date "2026-02-29": 2026 is not a leap year, so February has 28 days`
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %s", err, want)
	}
}

func TestParseMonth(t *testing.T) {
	if y, m, err := ParseMonth(" 2026-12 "); err != nil || y != 2026 || m != 12 {
		t.Fatalf("ParseMonth = %d, %d, %v", y, m, err)
	}
	cases := []struct{ text, part string }{
		{"2026-13", "month must be from 01 to 12"},
		{"2026-12-01", "expected YYYY-MM"},
		{"26-12", "expected YYYY-MM"},
		{"2026-1", "expected YYYY-MM"},
		{"20x6-01", "year must be four digits"},
		{"2026-1x", "month must be two digits"},
		{"0000-01", "year must be from 0001"},
	}
	for _, c := range cases {
		_, _, err := ParseMonth(c.text)
		var e *DateError
		if !errors.As(err, &e) || e.Input != c.text || !strings.Contains(e.Reason, c.part) {
			t.Errorf("ParseMonth(%q) = %v, want a reason mentioning %q", c.text, err, c.part)
		}
	}
}

func TestDaysInMonth(t *testing.T) {
	cases := []struct{ year, month, want int }{
		{2026, 2, 28}, {2028, 2, 29}, {2100, 2, 28}, {2000, 2, 29},
		{2026, 9, 30}, {2026, 12, 31}, {2026, 0, 0}, {2026, 13, 0},
	}
	for _, c := range cases {
		if got := DaysInMonth(c.year, c.month); got != c.want {
			t.Errorf("DaysInMonth(%d, %d) = %d, want %d", c.year, c.month, got, c.want)
		}
	}
	if MonthName(4) != "April" || MonthName(0) != "" || MonthName(13) != "" {
		t.Errorf("MonthName gives %q %q %q", MonthName(4), MonthName(0), MonthName(13))
	}
}
