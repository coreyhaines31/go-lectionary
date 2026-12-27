package lectionary

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Passage is a continuous run of verses in one book, such as Genesis 1:20-2:3.
//
// Verses are inclusive. EndVerse is nil (JSON null) when the passage runs to the end of
// EndChapter, which is how the table writes it ("Genesis 17:9-end"); the package has no verse
// counts.
type Passage struct {
	Book         string `json:"book"`
	StartChapter int    `json:"start_chapter"`
	StartVerse   int    `json:"start_verse"`
	EndChapter   int    `json:"end_chapter"`
	EndVerse     *int   `json:"end_verse"`
}

// ReferenceError reports a reference that ParsePassage or ParseReference cannot read.
type ReferenceError struct {
	Input  string // the text as given
	Reason string // why it was refused
}

func (e *ReferenceError) Error() string {
	return fmt.Sprintf("invalid reference \"%s\": %s", e.Input, e.Reason)
}

// singleChapter reports whether book has one chapter; the table names such books without a
// chapter, as "Jude".
func singleChapter(book string) bool {
	switch book {
	case "Obadiah", "Philemon", "2 John", "3 John", "Jude":
		return true
	}
	return false
}

// WholeChapters reports whether p is whole chapters, from verse 1 to the end of a chapter.
func (p Passage) WholeChapters() bool {
	return p.StartVerse == 1 && p.EndVerse == nil
}

// String formats p as readable text: "Isaiah 60", "Job 25-26", "Genesis 17:9-end",
// "Genesis 1:1-19", "Genesis 1:20-2:3", "Malachi 3:13-4:end", "2 Corinthians 7:1" or "Jude".
func (p Passage) String() string {
	oneChapter := p.StartChapter == p.EndChapter
	if p.WholeChapters() {
		switch {
		case oneChapter && singleChapter(p.Book) && p.StartChapter == 1:
			return p.Book
		case oneChapter:
			return fmt.Sprintf("%s %d", p.Book, p.StartChapter)
		default:
			return fmt.Sprintf("%s %d-%d", p.Book, p.StartChapter, p.EndChapter)
		}
	}
	start := fmt.Sprintf("%s %d:%d", p.Book, p.StartChapter, p.StartVerse)
	switch {
	case p.EndVerse == nil && oneChapter:
		return start + "-end"
	case p.EndVerse == nil:
		return fmt.Sprintf("%s-%d:end", start, p.EndChapter)
	case oneChapter && *p.EndVerse == p.StartVerse:
		return start
	case oneChapter:
		return fmt.Sprintf("%s-%d", start, *p.EndVerse)
	default:
		return fmt.Sprintf("%s-%d:%d", start, p.EndChapter, *p.EndVerse)
	}
}

// FormatReference joins passages with "; ", the text ParseReference reads.
func FormatReference(passages []Passage) string {
	parts := make([]string, len(passages))
	for i, p := range passages {
		parts[i] = p.String()
	}
	return strings.Join(parts, "; ")
}

// number reads an unsigned decimal number that fills s.
func number(s, input string) (int, error) {
	if s == "" {
		return 0, &ReferenceError{Input: input, Reason: "expected a number"}
	}
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, &ReferenceError{Input: input, Reason: fmt.Sprintf("\"%s\" is not a number", s)}
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || n > math.MaxInt {
		return 0, &ReferenceError{Input: input, Reason: fmt.Sprintf("\"%s\" is too large", s)}
	}
	if n == 0 {
		return 0, &ReferenceError{Input: input, Reason: "chapters and verses start at 1"}
	}
	return int(n), nil
}

// chapterVerse reads "3" or "3:20"; a verse of 0 means none was given.
func chapterVerse(s, input string) (chapter, verse int, err error) {
	parts := strings.Split(s, ":")
	if len(parts) > 2 {
		return 0, 0, &ReferenceError{Input: input, Reason: fmt.Sprintf("\"%s\" has more than one ':'", s)}
	}
	if chapter, err = number(parts[0], input); err != nil {
		return 0, 0, err
	}
	if len(parts) == 2 {
		if verse, err = number(parts[1], input); err != nil {
			return 0, 0, err
		}
	}
	return chapter, verse, nil
}

func intp(n int) *int { return &n }

// ParsePassage parses one passage, such as "Genesis 1:20-2:3" or "Jude". A failure is a
// *ReferenceError.
func ParsePassage(text string) (Passage, error) {
	s := trim(text)
	cut := strings.LastIndexByte(s, ' ')
	tail := ""
	if cut < 0 {
		cut = len(s)
	} else {
		tail = s[cut+1:]
	}
	if tail == "" || tail[0] < '0' || tail[0] > '9' {
		// A whole one-chapter book: "Jude", "2 John".
		if !singleChapter(s) {
			return Passage{}, &ReferenceError{Input: text, Reason: "expected a book followed by a chapter"}
		}
		return Passage{Book: s, StartChapter: 1, StartVerse: 1, EndChapter: 1}, nil
	}
	book := trim(s[:cut])
	if book == "" {
		return Passage{}, &ReferenceError{Input: text, Reason: "missing the book name"}
	}
	rng := strings.Split(tail, "-")
	if len(rng) > 2 {
		return Passage{}, &ReferenceError{Input: text, Reason: "more than one '-'"}
	}
	c1, v1, err := chapterVerse(rng[0], text)
	if err != nil {
		return Passage{}, err
	}
	if len(rng) == 1 {
		// "3" is the whole chapter, "7:1" a single verse.
		if v1 == 0 {
			return Passage{Book: book, StartChapter: c1, StartVerse: 1, EndChapter: c1}, nil
		}
		return Passage{Book: book, StartChapter: c1, StartVerse: v1, EndChapter: c1, EndVerse: intp(v1)}, nil
	}
	right := rng[1]
	p := Passage{Book: book, StartChapter: c1, StartVerse: v1, EndChapter: c1}
	switch {
	case v1 == 0:
		// "25-26": whole chapters.
		p.StartVerse = 1
		if p.EndChapter, err = number(right, text); err != nil {
			return Passage{}, err
		}
	case right == "end":
	case strings.Contains(right, ":"):
		parts := strings.Split(right, ":")
		if len(parts) != 2 {
			return Passage{}, &ReferenceError{Input: text, Reason: fmt.Sprintf("\"%s\" has more than one ':'", right)}
		}
		if p.EndChapter, err = number(parts[0], text); err != nil {
			return Passage{}, err
		}
		if parts[1] != "end" {
			v2, err := number(parts[1], text)
			if err != nil {
				return Passage{}, err
			}
			p.EndVerse = &v2
		}
	default:
		v2, err := number(right, text)
		if err != nil {
			return Passage{}, err
		}
		p.EndVerse = &v2
	}
	backwards := p.EndVerse != nil && p.EndChapter == p.StartChapter && *p.EndVerse < p.StartVerse
	if p.EndChapter < p.StartChapter || backwards {
		return Passage{}, &ReferenceError{Input: text, Reason: "the passage ends before it starts"}
	}
	return p, nil
}

// ParseReference parses passages joined with "; ", such as "Ezra 1; Ezra 3". A failure is a
// *ReferenceError.
func ParseReference(text string) ([]Passage, error) {
	parts := strings.Split(text, ";")
	out := make([]Passage, 0, len(parts))
	for _, part := range parts {
		p, err := ParsePassage(part)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
