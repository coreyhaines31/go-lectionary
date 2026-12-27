package lectionary

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

// dataSHA256 is the SHA-256 of data/bcp-1871-lessons.tsv in blood-lectionary at commit
// 5381a0ecf5bd53c5ead98734d7c4c861bc1a1bfd; the file here must stay byte-identical.
const dataSHA256 = "ff1187e6bd027b122e2ca4419c835314cdad9f1e409a7a6732a7c19301c213d2"

func TestEmbeddedTableMatchesDataFile(t *testing.T) {
	file, err := os.ReadFile("data/bcp-1871-lessons.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if string(file) != table {
		t.Fatal("the embedded table differs from data/bcp-1871-lessons.tsv")
	}
	sum := sha256.Sum256(file)
	if got := hex.EncodeToString(sum[:]); got != dataSHA256 {
		t.Fatalf("data/bcp-1871-lessons.tsv has SHA-256 %s, want %s (the blood-lectionary file)", got, dataSHA256)
	}
}

func TestTableHasOneWellFormedLinePerDay(t *testing.T) {
	lines := tableLines()
	if len(lines) != 366 {
		t.Fatalf("the table has %d lines, want 366", len(lines))
	}
	i, holyDays := 0, 0
	for m := 1; m <= 12; m++ {
		for d := 1; d <= DaysInMonth(2028, m); d++ {
			f := strings.Split(lines[i], "\t")
			if len(f) != 6 {
				t.Fatalf("line %d has %d fields", i+1, len(f))
			}
			if want := fmt.Sprintf("%02d-%02d", m, d); f[0] != want {
				t.Fatalf("line %d is %q, want %q", i+1, f[0], want)
			}
			if f[1] != "" {
				holyDays++
			}
			for _, cell := range f[2:] {
				// Only a holy day has proper lessons, and every cell round-trips.
				ref, proper := strings.CutPrefix(cell, "*")
				if proper && f[1] == "" {
					t.Errorf("%s: proper lesson %q on an ordinary day", f[0], cell)
				}
				ps, err := ParseReference(ref)
				if err != nil {
					t.Errorf("%s: %v", f[0], err)
				} else if FormatReference(ps) != ref {
					t.Errorf("%s: %q formats as %q", f[0], ref, FormatReference(ps))
				}
			}
			i++
		}
	}
	if holyDays != 24 {
		t.Errorf("the table has %d holy days, want 24", holyDays)
	}
}

// checkReadings asserts all four lessons of r; proper says which are proper (morning first,
// morning second, evening first, evening second).
func checkReadings(t *testing.T, r Readings, mp1, mp2, ep1, ep2 string, proper [4]bool) {
	t.Helper()
	lessons := []Lesson{r.Morning.First, r.Morning.Second, r.Evening.First, r.Evening.Second}
	for i, want := range []string{mp1, mp2, ep1, ep2} {
		l := lessons[i]
		if l.Reference != want || l.Proper != proper[i] || len(l.Passages) == 0 {
			t.Errorf("%s lesson %d = %q (proper %v, %d passages), want %q (proper %v)",
				r.Date, i+1, l.Reference, l.Proper, len(l.Passages), want, proper[i])
		}
	}
}

func lookup(t *testing.T, text string) Readings {
	t.Helper()
	r, err := Lookup(text)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", text, err)
	}
	return r
}

func holyDay(r Readings) string {
	if r.HolyDay == nil {
		return ""
	}
	return *r.HolyDay
}

func TestJanuary1HasCircumcisionPropers(t *testing.T) {
	r := lookup(t, "2026-01-01")
	if r.Date != "2026-01-01" || holyDay(r) != "Circumcision" {
		t.Errorf("got %s %q", r.Date, holyDay(r))
	}
	checkReadings(t, r, "Genesis 17:9-end", "Romans 2:17-end", "Deuteronomy 10:12-end", "Colossians 2:8-17", [4]bool{true, true, true, true})
}

func TestJanuary2GivesLastVerseRead(t *testing.T) {
	// The table's exclusive "Genesis 1 to v. 20" is Genesis 1:1-19.
	r := lookup(t, "2026-01-02")
	if r.HolyDay != nil {
		t.Errorf("holy day %q on January 2", *r.HolyDay)
	}
	checkReadings(t, r, "Genesis 1:1-19", "Matthew 1:18-end", "Genesis 1:20-2:3", "Acts 1", [4]bool{})
	if v := r.Morning.First.Passages[0].EndVerse; v == nil || *v != 19 {
		t.Errorf("end verse %v, want 19", v)
	}
}

func TestEpiphanyPropers(t *testing.T) {
	r := lookup(t, "2026-01-06")
	if holyDay(r) != "Epiphany" {
		t.Errorf("holy day %q", holyDay(r))
	}
	checkReadings(t, r, "Isaiah 60", "Luke 3:15-22", "Isaiah 49:13-23", "John 2:1-11", [4]bool{true, true, true, true})
}

func TestChristmasPropers(t *testing.T) {
	r := lookup(t, "2026-12-25")
	if holyDay(r) != "Nativity of Christ" {
		t.Errorf("holy day %q", holyDay(r))
	}
	checkReadings(t, r, "Isaiah 9:1-7", "Luke 2:1-14", "Isaiah 7:10-16", "Titus 3:4-8", [4]bool{true, true, true, true})
}

func TestFebruary29InLeapYear(t *testing.T) {
	r := lookup(t, "2028-02-29")
	if r.HolyDay != nil {
		t.Errorf("holy day %q", *r.HolyDay)
	}
	checkReadings(t, r, "Leviticus 19:1-18", "Matthew 7", "Leviticus 19:30-20:8", "Romans 12", [4]bool{})
	if _, err := Lookup("2026-02-29"); err == nil {
		t.Error("Lookup(2026-02-29) succeeded")
	}
}

func TestHolyDayWithOnlyProperFirstLessons(t *testing.T) {
	r := lookup(t, "2026-02-24")
	if holyDay(r) != "St. Matthias" {
		t.Errorf("holy day %q", holyDay(r))
	}
	checkReadings(t, r, "1 Samuel 2:27-35", "Mark 1:21-end", "Isaiah 22:15-end", "Romans 8:1-17", [4]bool{true, false, true, false})
}

func TestLessonJoinsNonContiguousPassages(t *testing.T) {
	r := lookup(t, "2026-06-17")
	if r.Evening.First.Reference != "Ezra 1; Ezra 3" || len(r.Evening.First.Passages) != 2 {
		t.Errorf("evening first lesson %+v", r.Evening.First)
	}
}

func TestMarch1SameInLeapAndCommonYears(t *testing.T) {
	common, leap := lookup(t, "2026-03-01"), lookup(t, "2028-03-01")
	if common.Morning.First.Reference != "Leviticus 25:1-17" || leap.Morning.First.Reference != "Leviticus 25:1-17" {
		t.Errorf("March 1: %q and %q", common.Morning.First.Reference, leap.Morning.First.Reference)
	}
	if common.Evening.Second.Reference != "Romans 11:1-24" {
		t.Errorf("March 1 evening second: %q", common.Evening.Second.Reference)
	}
}

func TestDecember31IsLastLine(t *testing.T) {
	r := lookup(t, "2026-12-31")
	checkReadings(t, r, "Isaiah 65:8-end", "Revelation 21:15-22:5", "Isaiah 66", "Revelation 22:6-end", [4]bool{})
}

func TestMonthListsEachDayInOrder(t *testing.T) {
	feb, err := ForMonth(2026, 2)
	if err != nil || len(feb) != 28 {
		t.Fatalf("ForMonth(2026, 2) = %d days, %v", len(feb), err)
	}
	if feb[0].Date != "2026-02-01" || feb[27].Date != "2026-02-28" || feb[27].Morning.First.Reference != "Leviticus 14:1-22" {
		t.Errorf("February 2026: %s .. %s %q", feb[0].Date, feb[27].Date, feb[27].Morning.First.Reference)
	}
	leap, err := LookupMonth("2028-02")
	if err != nil || len(leap) != 29 || leap[28].Morning.Second.Reference != "Matthew 7" {
		t.Errorf("February 2028 = %d days, %v", len(leap), err)
	}
	dec, err := LookupMonth("2026-12")
	if err != nil || len(dec) != 31 || holyDay(dec[24]) != "Nativity of Christ" {
		t.Errorf("December 2026 = %d days, %v", len(dec), err)
	}
	if _, err := LookupMonth("2026-13"); err == nil {
		t.Error("LookupMonth(2026-13) succeeded")
	}
	for _, ym := range [][2]int{{2026, 0}, {2026, 13}, {0, 1}, {10000, 1}} {
		if _, err := ForMonth(ym[0], ym[1]); err == nil {
			t.Errorf("ForMonth(%d, %d) succeeded", ym[0], ym[1])
		}
	}
	_, err = ForMonth(2026, 0)
	if want := `invalid date "2026-0": the year must be 1 to 9999 and the month 1 to 12`; err == nil || err.Error() != want {
		t.Errorf("ForMonth(2026, 0) error = %v, want %s", err, want)
	}
}

func TestEveryDateOfAYearMatchesItsMonth(t *testing.T) {
	// ForDate and ForMonth read the same line, including in the year 0001 and 9999.
	for _, year := range []int{1, 2026, 2028, 9999} {
		for m := 1; m <= 12; m++ {
			days, err := ForMonth(year, m)
			if err != nil {
				t.Fatal(err)
			}
			for i, r := range days {
				one := ForDate(Date{year, m, i + 1})
				if one.Date != r.Date || one.Morning.First.Reference != r.Morning.First.Reference ||
					one.Evening.Second.Reference != r.Evening.Second.Reference {
					t.Fatalf("%s: ForDate and ForMonth disagree", r.Date)
				}
			}
		}
	}
}

func TestCallersCannotChangeTheTable(t *testing.T) {
	r := lookup(t, "2026-01-02")
	r.Morning.First.Passages[0].Book = "Changed"
	if again := lookup(t, "2026-01-02"); again.Morning.First.Passages[0].Book != "Genesis" {
		t.Error("changing a result changed the table")
	}
}
