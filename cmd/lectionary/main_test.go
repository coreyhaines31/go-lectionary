package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	lectionary "github.com/coreyhaines31/go-lectionary"
)

// runArgs runs the program and returns its exit status, stdout and stderr.
func runArgs(argv ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(argv, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestParsesDocumentedCommandLines(t *testing.T) {
	a, act, err := parseArgs([]string{"--json", "2026-01-06"})
	if err != nil || act != actRun || !a.json || a.date == nil || *a.date != "2026-01-06" || a.month != nil {
		t.Errorf("--json 2026-01-06: %+v %v %v", a, act, err)
	}
	b, _, err := parseArgs([]string{"--month", "2026-12"})
	if err != nil || b.json || b.month == nil || *b.month != "2026-12" {
		t.Errorf("--month 2026-12: %+v %v", b, err)
	}
	c, _, err := parseArgs([]string{"--month=2026-12", "--json"})
	if err != nil || !c.json || c.month == nil || *c.month != "2026-12" {
		t.Errorf("--month=2026-12 --json: %+v %v", c, err)
	}
	if _, _, err := parseArgs([]string{"--bogus"}); err == nil {
		t.Error("--bogus was accepted")
	}
}

func TestPrintsDateAsText(t *testing.T) {
	code, out, errOut := runArgs("2026-12-25")
	want := "2026-12-25  Nativity of Christ\n" +
		"Morning Prayer\n" +
		"  First Lesson:   *Isaiah 9:1-7\n" +
		"  Second Lesson:  *Luke 2:1-14\n" +
		"Evening Prayer\n" +
		"  First Lesson:   *Isaiah 7:10-16\n" +
		"  Second Lesson:  *Titus 3:4-8\n" +
		"* proper lesson for the holy day\n"
	if code != 0 || out != want || errOut != "" {
		t.Errorf("exit %d, stdout:\n%s\nstderr: %s", code, out, errOut)
	}
	// An ordinary day has no holy day and no note on *.
	_, out, _ = runArgs("2026-01-02")
	if !strings.HasPrefix(out, "2026-01-02\nMorning Prayer\n  First Lesson:   Genesis 1:1-19\n") || strings.Contains(out, "*") {
		t.Errorf("January 2:\n%s", out)
	}
	// St. Matthias marks only its proper first lessons.
	_, out, _ = runArgs("2026-02-24")
	if !strings.Contains(out, "  First Lesson:   *1 Samuel 2:27-35\n  Second Lesson:  Mark 1:21-end\n") {
		t.Errorf("St. Matthias:\n%s", out)
	}
}

func TestPrintsDateAsJSON(t *testing.T) {
	code, out, _ := runArgs("--json", "2026-01-06")
	if code != 0 || !strings.HasSuffix(out, "}\n") || strings.Count(out, "\n") != 1 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	var r lectionary.Readings
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Date != "2026-01-06" || r.HolyDay == nil || *r.HolyDay != "Epiphany" {
		t.Errorf("date %q holy day %v", r.Date, r.HolyDay)
	}
	if f := r.Morning.First; f.Reference != "Isaiah 60" || !f.Proper {
		t.Errorf("morning first %+v", f)
	}
	p := r.Evening.Second.Passages[0]
	if p.Book != "John" || p.EndVerse == nil || *p.EndVerse != 11 {
		t.Errorf("evening second passage %+v", p)
	}
	// Field names and order are part of the output.
	if !strings.HasPrefix(out, `{"date":"2026-01-06","holy_day":"Epiphany","morning":{"first":{"reference":"Isaiah 60","proper":true,"passages":[{"book":"Isaiah","start_chapter":60,"start_verse":1,"end_chapter":60,"end_verse":null}]},"second":{"reference":"Luke 3:15-22",`) {
		t.Errorf("JSON shape: %s", out)
	}
}

func TestPrintsNullsAsNull(t *testing.T) {
	_, out, _ := runArgs("--json", "2026-01-03")
	var raw struct {
		HolyDay *string `json:"holy_day"`
		Morning struct {
			First struct {
				Passages []map[string]any `json:"passages"`
			} `json:"first"`
		} `json:"morning"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"holy_day":null`) || raw.HolyDay != nil {
		t.Errorf("holy_day is not null: %s", out)
	}
	if v, ok := raw.Morning.First.Passages[0]["end_verse"]; !ok || v != nil {
		t.Errorf("end_verse = %v, %v; want null", v, ok)
	}
}

func TestPrintsMonth(t *testing.T) {
	_, out, _ := runArgs("--month", "2028-02")
	if !strings.HasPrefix(out, "2028-02-01\n  Morning: Genesis 46:26-47:12 | Matthew 18:1-20\n") {
		t.Errorf("February 2028 starts:\n%.200s", out)
	}
	if !strings.Contains(out, "2028-02-29\n  Morning: Leviticus 19:1-18 | Matthew 7\n") {
		t.Error("February 2028 has no February 29")
	}
	if !strings.Contains(out, "2028-02-02  Purification of the Virgin Mary\n  Morning: *Exodus 13:1-16 | Matthew 18:21-19:2\n") ||
		!strings.HasSuffix(out, "* proper lesson for the holy day\n") {
		t.Error("February 2028 does not mark its holy days")
	}
	code, out, _ := runArgs("--json", "--month", " 2026-12 ")
	var m struct {
		Month string                `json:"month"`
		Days  []lectionary.Readings `json:"days"`
	}
	if err := json.Unmarshal([]byte(out), &m); err != nil || code != 0 {
		t.Fatalf("exit %d: %v", code, err)
	}
	if m.Month != "2026-12" || len(m.Days) != 31 || m.Days[30].Date != "2026-12-31" {
		t.Errorf("month %q with %d days", m.Month, len(m.Days))
	}
	if !strings.HasPrefix(out, `{"month":"2026-12","days":[{"date":"2026-12-01",`) {
		t.Errorf("JSON shape: %.80s", out)
	}
}

func TestRenderRefusals(t *testing.T) {
	outcome := func(argv ...string) string {
		a, _, err := parseArgs(argv)
		if err != nil {
			return "usage"
		}
		_, err = render(a)
		var bad *lectionary.DateError
		var args *badArgs
		switch {
		case err == nil:
			return "ok"
		case errors.As(err, &bad):
			return "date"
		case errors.As(err, &args):
			return "args"
		}
		return err.Error()
	}
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"2026-12-25"}, "ok"},
		{[]string{"2026-02-29"}, "date"},
		{[]string{"not-a-date"}, "date"},
		{[]string{"--month", "2026-1"}, "date"},
		{nil, "args"},
		{[]string{"--json"}, "args"},
		{[]string{"--month", "2026-12", "2026-12-25"}, "args"},
		{[]string{"--bogus"}, "usage"},
	}
	for _, c := range cases {
		if got := outcome(c.argv...); got != c.want {
			t.Errorf("%q: %s, want %s", c.argv, got, c.want)
		}
	}
}

func TestExitStatusAndMessages(t *testing.T) {
	cases := []struct {
		argv   []string
		code   int
		stderr string
	}{
		{[]string{"2026-02-29"}, 2, "lectionary: invalid date \"2026-02-29\": 2026 is not a leap year, so February has 28 days\n"},
		{[]string{"2026-13-01"}, 2, "lectionary: invalid date \"2026-13-01\": the month must be from 01 to 12\n"},
		{[]string{"not-a-date"}, 2, "lectionary: invalid date \"not-a-date\": expected YYYY-MM-DD, such as 2026-12-25\n"},
		{[]string{"--month", "2026-1"}, 2, "lectionary: invalid date \"2026-1\": expected YYYY-MM, such as 2026-12\n"},
		{nil, 2, "lectionary: missing a date (YYYY-MM-DD) or --month YYYY-MM; try --help\n"},
		{[]string{"--month", "2026-12", "2026-12-25"}, 2, "lectionary: give either a date or --month, not both\n"},
		{[]string{"--bogus"}, 2, "error: unexpected argument '--bogus' found\n\n  tip: to pass '--bogus' as a value, use '-- --bogus'\n\nUsage: lectionary [OPTIONS] [YYYY-MM-DD]\n\nFor more information, try '--help'.\n"},
		{[]string{"--mnth"}, 2, "error: unexpected argument '--mnth' found\n\n  tip: a similar argument exists: '--month'\n\nUsage: lectionary [OPTIONS] [YYYY-MM-DD]\n\nFor more information, try '--help'.\n"},
		{[]string{"2026-12-25", "2026-12-26"}, 2, "error: unexpected argument '2026-12-26' found\n\nUsage: lectionary [OPTIONS] [YYYY-MM-DD]\n\nFor more information, try '--help'.\n"},
		{[]string{"--month"}, 2, "error: a value is required for '--month <YYYY-MM>' but none was supplied\n\nUsage: lectionary [OPTIONS] [YYYY-MM-DD]\n\nFor more information, try '--help'.\n"},
		{[]string{"2026-12-25"}, 0, ""},
		{[]string{"2028-02-29"}, 0, ""},
	}
	for _, c := range cases {
		code, _, errOut := runArgs(c.argv...)
		if code != c.code || errOut != c.stderr {
			t.Errorf("%q: exit %d, stderr %q; want exit %d, stderr %q", c.argv, code, errOut, c.code, c.stderr)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, argv := range [][]string{{"--help"}, {"-h"}, {"--help", "--bogus"}, {"-hV"}} {
		code, out, _ := runArgs(argv...)
		if code != 0 || !strings.Contains(out, "\nUsage: lectionary [OPTIONS] [YYYY-MM-DD]\n") ||
			!strings.Contains(out, "not the\nRevised Common Lectionary") {
			t.Errorf("%q: exit %d\n%s", argv, code, out)
		}
	}
	for _, argv := range [][]string{{"--version"}, {"-V"}, {"-Vh"}} {
		if code, out, _ := runArgs(argv...); code != 0 || out != "0.1.0\n" {
			t.Errorf("%q: exit %d, %q", argv, code, out)
		}
	}
	// Arguments are read left to right, so an earlier error wins over a later --help.
	if code, out, _ := runArgs("--bogus", "--help"); code != 2 || out != "" {
		t.Errorf("--bogus --help: exit %d, %q", code, out)
	}
	if code, _, _ := runArgs("-hx"); code != 2 {
		t.Errorf("-hx: exit %d, want 2", code)
	}
}

func TestParserEdgeCases(t *testing.T) {
	cases := []struct {
		argv []string
		code int
		err  string // a part of stderr
	}{
		{[]string{"--json", "--json", "2026-01-01"}, 0, ""},
		{[]string{"2026-01-01", "--json"}, 0, ""},
		{[]string{"--", "2026-01-01"}, 0, ""},
		{[]string{"--", "--json"}, 2, `invalid date "--json"`},
		{[]string{"--month", "--json"}, 2, `invalid date "--json": expected YYYY-MM`},
		{[]string{"--month=2026-01", "--month=2026-02"}, 2, "'--month <YYYY-MM>' cannot be used multiple times"},
		{[]string{"--json=true", "2026-01-01"}, 2, "unexpected value 'true' for '--json' found; no more were expected"},
		{[]string{"-json"}, 2, "unexpected argument '-j' found\n\n  tip: to pass '-j' as a value, use '-- -j'"},
		{[]string{"---json"}, 2, "tip: a similar argument exists: '--json'"},
		{[]string{"--no-json"}, 2, "tip: a similar argument exists: '--json'"},
		{[]string{"--js"}, 2, "tip: to pass '--js' as a value"},
		{[]string{"--helpp"}, 2, "tip: to pass '--helpp' as a value"},
		{[]string{"--=x"}, 2, "unexpected argument '--=x' found"},
		{[]string{"-h=1"}, 2, "unexpected argument '-=' found"},
		{[]string{"-5"}, 2, "unexpected argument '-5' found"},
		{[]string{"-"}, 2, `invalid date "-"`},
	}
	for _, c := range cases {
		code, _, errOut := runArgs(c.argv...)
		if code != c.code || !strings.Contains(errOut, c.err) {
			t.Errorf("%q: exit %d, stderr %q; want exit %d with %q", c.argv, code, errOut, c.code, c.err)
		}
	}
}

func TestOSADistance(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"json", "json", 0}, {"json", "jsno", 1}, {"month", "mnth", 1}, {"month", "monht", 1},
		{"json", "no-json", 3}, {"ca", "abc", 3}, {"", "abc", 3}, {"month", "", 5},
	}
	for _, c := range cases {
		if got := osaDistance(c.a, c.b); got != c.want {
			t.Errorf("osaDistance(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWriteFailureExits1(t *testing.T) {
	if code := run([]string{"2026-12-25"}, failingWriter{}, &bytes.Buffer{}); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}
