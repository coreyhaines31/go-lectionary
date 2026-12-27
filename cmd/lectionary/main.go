// Command lectionary prints the Morning and Evening Prayer lessons that the 1871 revision of
// the 1662 Book of Common Prayer Table of Lessons appoints for a date, as references only.
//
// Usage:
//
//	lectionary [--json] YYYY-MM-DD
//	lectionary [--json] --month YYYY-MM
//	lectionary --help | --version
//
// It exits 0 on success, 2 on bad input and 1 when it cannot write its output.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	lectionary "github.com/coreyhaines31/go-lectionary"
)

const version = "0.1.0"

const usageLine = "lectionary [OPTIONS] [YYYY-MM-DD]"

const help = `Print the Morning and Evening Prayer lessons appointed for a date (references only).

Usage: ` + usageLine + `

Arguments:
  [YYYY-MM-DD]  The date to look up

Options:
      --json             Print JSON instead of text
      --month <YYYY-MM>  List every day of a month instead of one date
  -h, --help             Print help
  -V, --version          Print version

Examples:
  lectionary 2026-12-25
  lectionary --json 2026-01-06
  lectionary --month 2026-12

The table is the 1871 revision of the 1662 Book of Common Prayer Table of Lessons, not the
Revised Common Lectionary. It covers fixed dates and the proper lessons of fixed holy days;
Sundays and moveable feasts have their own lessons, which this tool does not compute. Lessons
marked * are proper lessons for the day's holy day.
Exit status: 0 on success, 2 on bad input.
`

// badArgs is a command line that names neither or both of a date and --month.
type badArgs struct{ reason string }

func (e *badArgs) Error() string { return e.reason }

// monthReadings is the JSON for --month.
type monthReadings struct {
	Month string                `json:"month"`
	Days  []lectionary.Readings `json:"days"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the whole program: it parses argv, writes the lessons to stdout or the problem to
// stderr, and returns the exit status.
func run(argv []string, stdout, stderr io.Writer) int {
	for i, a := range argv {
		argv[i] = strings.ToValidUTF8(a, "\uFFFD")
	}
	a, act, err := parseArgs(argv)
	var usage *usageError
	switch {
	case errors.As(err, &usage):
		fmt.Fprint(stderr, usage.Error())
		return 2
	case act == actHelp:
		return write(stdout, help)
	case act == actVersion:
		return write(stdout, version+"\n")
	}
	out, err := render(a)
	var bad *lectionary.DateError
	var args *badArgs
	switch {
	case errors.As(err, &bad), errors.As(err, &args):
		fmt.Fprintf(stderr, "lectionary: %v\n", err)
		return 2
	case err != nil:
		fmt.Fprintf(stderr, "lectionary: %v\n", err)
		return 1
	}
	return write(stdout, out)
}

func write(w io.Writer, s string) int {
	if _, err := io.WriteString(w, s); err != nil {
		return 1
	}
	return 0
}

// render returns what the program prints for a, or why a is refused: a
// *lectionary.DateError or a *badArgs. JSON output ends with a newline, like text.
func render(a args) (string, error) {
	if a.month != nil {
		if a.date != nil {
			return "", &badArgs{"give either a date or --month, not both"}
		}
		days, err := lectionary.LookupMonth(*a.month)
		if err != nil {
			return "", err
		}
		if a.json {
			// Every day's date starts with the month as YYYY-MM.
			return encodeJSON(monthReadings{Month: days[0].Date[:7], Days: days})
		}
		return formatMonth(days), nil
	}
	if a.date == nil {
		return "", &badArgs{"missing a date (YYYY-MM-DD) or --month YYYY-MM; try --help"}
	}
	r, err := lectionary.Lookup(*a.date)
	if err != nil {
		return "", err
	}
	if a.json {
		return encodeJSON(r)
	}
	return formatDay(r), nil
}

// encodeJSON encodes v on one line, followed by a newline.
func encodeJSON(v any) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return b.String(), nil
}

// mark is a lesson for text output: its reference, with * in front when it is proper.
func mark(l lectionary.Lesson) string {
	if l.Proper {
		return "*" + l.Reference
	}
	return l.Reference
}

const properNote = "* proper lesson for the holy day\n"

// formatDay is the text for one date, as lectionary 2026-12-25 prints it.
func formatDay(r lectionary.Readings) string {
	var b strings.Builder
	b.WriteString(r.Date)
	if r.HolyDay != nil {
		b.WriteString("  " + *r.HolyDay)
	}
	fmt.Fprintf(&b, "\nMorning Prayer\n  First Lesson:   %s\n  Second Lesson:  %s\n", mark(r.Morning.First), mark(r.Morning.Second))
	fmt.Fprintf(&b, "Evening Prayer\n  First Lesson:   %s\n  Second Lesson:  %s\n", mark(r.Evening.First), mark(r.Evening.Second))
	if r.Morning.First.Proper || r.Morning.Second.Proper || r.Evening.First.Proper || r.Evening.Second.Proper {
		b.WriteString(properNote)
	}
	return b.String()
}

// formatMonth is the text for a month, one block per day, as lectionary --month 2026-12 prints
// it. The note on * follows when any day is a holy day.
func formatMonth(days []lectionary.Readings) string {
	var b strings.Builder
	anyHolyDay := false
	for _, r := range days {
		b.WriteString(r.Date)
		if r.HolyDay != nil {
			b.WriteString("  " + *r.HolyDay)
			anyHolyDay = true
		}
		fmt.Fprintf(&b, "\n  Morning: %s | %s\n", mark(r.Morning.First), mark(r.Morning.Second))
		fmt.Fprintf(&b, "  Evening: %s | %s\n", mark(r.Evening.First), mark(r.Evening.Second))
	}
	if anyHolyDay {
		b.WriteString(properNote)
	}
	return b.String()
}
