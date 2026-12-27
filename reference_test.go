package lectionary

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParsePassageShapes(t *testing.T) {
	v := func(n int) *int { return &n }
	cases := []struct {
		text string
		want Passage
	}{
		{"Isaiah 60", Passage{"Isaiah", 60, 1, 60, nil}},
		{"Job 25-26", Passage{"Job", 25, 1, 26, nil}},
		{"Genesis 17:9-end", Passage{"Genesis", 17, 9, 17, nil}},
		{"Genesis 1:1-19", Passage{"Genesis", 1, 1, 1, v(19)}},
		{"Genesis 1:20-2:3", Passage{"Genesis", 1, 20, 2, v(3)}},
		{"Hosea 11:1-12:6", Passage{"Hosea", 11, 1, 12, v(6)}},
		{"Wisdom 6:22-7:end", Passage{"Wisdom", 6, 22, 7, nil}},
		{"2 Corinthians 7:1", Passage{"2 Corinthians", 7, 1, 7, v(1)}},
		{"Jude", Passage{"Jude", 1, 1, 1, nil}},
		{"2 John", Passage{"2 John", 1, 1, 1, nil}},
		{" Isaiah 60 ", Passage{"Isaiah", 60, 1, 60, nil}},
	}
	for _, c := range cases {
		got, err := ParsePassage(c.text)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParsePassage(%q) = %+v, %v; want %+v", c.text, got, err, c.want)
		}
	}
}

func TestFormatsWhatItParses(t *testing.T) {
	for _, text := range []string{
		"Isaiah 60", "Job 25-26", "Genesis 17:9-end", "Genesis 1:1-19", "Genesis 1:20-2:3",
		"Wisdom 6:22-7:end", "Malachi 3:13-4:end", "2 Corinthians 7:1", "Jude", "1 Samuel 24:1-25:1",
	} {
		p, err := ParsePassage(text)
		if err != nil || p.String() != text {
			t.Errorf("ParsePassage(%q).String() = %q, %v", text, p.String(), err)
		}
	}
	// A whole first chapter of a one-chapter book is the book alone, and "Isaiah 7:1-1" is one verse.
	one := 1
	if s := (Passage{"Jude", 1, 1, 1, nil}).String(); s != "Jude" {
		t.Errorf("Jude formats as %q", s)
	}
	if s := (Passage{"Isaiah", 7, 1, 7, &one}).String(); s != "Isaiah 7:1" {
		t.Errorf("one verse formats as %q", s)
	}
}

func TestParseReferenceSplitsPassages(t *testing.T) {
	ps, err := ParseReference("Ezra 1; Ezra 3")
	if err != nil || len(ps) != 2 || ps[0].StartChapter != 1 || ps[1].StartChapter != 3 {
		t.Fatalf("ParseReference = %+v, %v", ps, err)
	}
	if s := FormatReference(ps); s != "Ezra 1; Ezra 3" {
		t.Errorf("FormatReference = %q", s)
	}
	if _, err := ParseReference("Ezra 1; "); err == nil {
		t.Error("ParseReference accepted an empty passage")
	}
}

func TestParsePassageRefuses(t *testing.T) {
	cases := []struct{ text, reason string }{
		{"Genesis", "expected a book followed by a chapter"},
		{"", "expected a book followed by a chapter"},
		{"17:9", "expected a book followed by a chapter"},
		{"Genesis 0", "chapters and verses start at 1"},
		{"Genesis 1:x", `"x" is not a number`},
		{"Genesis 1-", "expected a number"},
		{"Genesis 1-end", `"end" is not a number`},
		{"Genesis 3:5-2", "the passage ends before it starts"},
		{"Genesis 4-2", "the passage ends before it starts"},
		{"Genesis 4:1-3:end", "the passage ends before it starts"},
		{"Genesis 1-2-3", "more than one '-'"},
		{"Genesis 1:2:3", `"1:2:3" has more than one ':'`},
		{"Genesis 1:2-3:4:5", `"3:4:5" has more than one ':'`},
		{"Genesis 99999999999999999999", "is too large"},
	}
	for _, c := range cases {
		_, err := ParsePassage(c.text)
		var e *ReferenceError
		if !errors.As(err, &e) || e.Input != c.text || !strings.Contains(e.Reason, c.reason) {
			t.Errorf("ParsePassage(%q) = %v, want a reason mentioning %q", c.text, err, c.reason)
		}
	}
	_, err := ParsePassage("Genesis 0")
	if want := `invalid reference "Genesis 0": chapters and verses start at 1`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}
