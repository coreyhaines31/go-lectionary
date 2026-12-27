# go-lectionary

A Go library and CLI that return the Bible lessons appointed for Morning and Evening Prayer on a
given date by the **1871 revision of the 1662 Book of Common Prayer Table of Lessons**. It is the
Go version of [blood-lectionary](https://github.com/coreyhaines31/blood-lectionary); there is
also a Rust version, [rust-lectionary](https://github.com/coreyhaines31/rust-lectionary).

It works with references and dates only, such as `Isaiah 9:1-7`, and contains no Bible text.

```text
$ lectionary 2026-12-25
2026-12-25  Nativity of Christ
Morning Prayer
  First Lesson:   *Isaiah 9:1-7
  Second Lesson:  *Luke 2:1-14
Evening Prayer
  First Lesson:   *Isaiah 7:10-16
  Second Lesson:  *Titus 3:4-8
* proper lesson for the holy day
```

The lessons come from the Table of Lessons in the Calendar of the 1662 Book of Common Prayer as
revised in 1871, the table printed in English prayer books from 1872. This is not the Revised
Common Lectionary, and it contains nothing from any copyrighted modern lectionary. The library
does not fetch, search or display Bible text, call any Bible API, or bundle any translation. It
makes no network calls and keeps no accounts, analytics or telemetry.

## Build

You need Go 1.24 or newer. There are no dependencies outside the Go standard library. From this
directory:

```sh
go vet ./...
go test ./...
go build -o lectionary ./cmd/lectionary
sh tools/smoke.sh ./lectionary   # optional CLI smoke test
```

Or install the CLI with `go install github.com/coreyhaines31/go-lectionary/cmd/lectionary@latest`.

## Run the CLI

```text
lectionary [--json] YYYY-MM-DD
lectionary [--json] --month YYYY-MM
lectionary --help | --version
```

A lesson marked `*` is a proper lesson for the day's holy day. `--month` prints every day of a
month:

```text
$ lectionary --month 2026-12
2026-12-01
  Morning: Isaiah 21:1-12 | 1 Peter 3:8-4:6
  Evening: Isaiah 22:1-14 | John 11:47-12:19
2026-12-02
  Morning: Isaiah 22:15-end | 1 Peter 4:7-end
  Evening: Isaiah 23 | John 12:20-end
...
```

`--json` prints the same data as JSON:

```text
$ lectionary --json 2026-01-06
{"date":"2026-01-06","holy_day":"Epiphany","morning":{"first":{"reference":"Isaiah 60","proper":true,"passages":[{"book":"Isaiah","start_chapter":60,"start_verse":1,"end_chapter":60,"end_verse":null}]},"second":{"reference":"Luke 3:15-22",...}},"evening":{...}}
```

Each lesson has a readable `reference`, a `proper` flag, and `passages` with numeric chapters and
verses. `end_verse` is `null` when the lesson runs to the end of the chapter, and `holy_day` is
`null` on ordinary days. With `--month`, the output is `{"month":"2026-12","days":[...]}`.

The CLI exits 0 on success and 2 on bad input, such as `2026-13-01`, `2026-02-29`, a malformed
date, a missing date, both a date and `--month`, or an unknown option. The message goes to
standard error. It exits 1 when it cannot write its output.

## Use the library

```sh
go get github.com/coreyhaines31/go-lectionary
```

```go
package main

import (
	"fmt"

	lectionary "github.com/coreyhaines31/go-lectionary"
)

func main() {
	r, err := lectionary.Lookup("2026-12-25")
	if err != nil {
		panic(err) // a *lectionary.DateError
	}
	fmt.Println(r.Morning.Second.Reference) // Luke 2:1-14
}
```

The public API, all in package `lectionary`:

| Item | What it does |
| --- | --- |
| `Lookup(text string) (Readings, error)` | Lessons for a `YYYY-MM-DD` date |
| `ForDate(d Date) Readings` | Lessons for a parsed date |
| `LookupMonth(text string) ([]Readings, error)` | Every day of a `YYYY-MM` month |
| `ForMonth(year, month int) ([]Readings, error)` | Every day of a month |
| `ParseDate(text string) (Date, error)`, `Date.String()` | `YYYY-MM-DD` dates |
| `ParseMonth(text string) (year, month int, err error)` | `YYYY-MM` months |
| `IsLeapYear(year)`, `DaysInMonth(year, month)`, `MonthName(month)` | Calendar helpers |
| `Readings{Date, HolyDay *string, Morning, Evening Office}` | One day's lessons |
| `Office{First, Second Lesson}` | One service |
| `Lesson{Reference string, Proper bool, Passages []Passage}` | One lesson |
| `Passage{Book, StartChapter, StartVerse, EndChapter, EndVerse *int}` | A run of verses |
| `ParseReference(text)`, `ParsePassage(text)`, `FormatReference(ps)`, `Passage.String()` | Reference text |
| `DateError`, `ReferenceError` | Errors with the `Input` and a `Reason` |

`Readings`, `Office`, `Lesson` and `Passage` have JSON tags, so `json.Marshal(r)` gives the CLI's
JSON. A nil `HolyDay` or `EndVerse` is JSON `null`.

## February 29

The 1871 table gives February 29 its own lessons: Leviticus 19:1-18, Matthew 7, Leviticus
19:30-20:8 and Romans 12, read only in a leap year. `lectionary 2028-02-29` returns them, and
`lectionary 2026-02-29` exits 2, because 2026 has no February 29. Leap years follow the
Gregorian rule (2000 is one, 1900 is not). March 1 and every later date get the same lessons in
leap and common years, and St. Matthias stays on February 24.

## How references are written

The printed table writes "Genesis 1 to v. 20" for a lesson that stops before verse 20, because
the next lesson starts at verse 20. This library gives the last verse read, `Genesis 1:1-19`.
A lesson that runs to the end of a chapter is written `Genesis 17:9-end`, because the table
gives no closing verse and the library carries no verse counts. Numbering follows the King James
Version, which the table was made for, including in the Apocrypha (Wisdom, Ecclesiasticus,
Baruch). To convert references to another numbering system, see go-versification below.

## Limits of v1

- **Fixed dates only.** The library returns what the calendar appoints for a date. On Sundays
  and on moveable holy days (Ash Wednesday, Holy Week, Easter Week, Ascension Day, Whitsun Week)
  the prayer book appoints proper lessons that depend on the date of Easter and take the place
  of the calendar's; v1 does not compute those, and it does not apply the rules for a holy day
  that falls on a Sunday.
- **One table.** It does not include the original 1662 Kalendar of lessons (whole chapters, used
  until 1871), the 1922 revised tables, or the psalms.
- **References only.** No verse counts, so open-ended lessons say `-end`.
- **Any year from 0001 to 9999** gets the same table, though the Church of England used it from
  1872.

## Data source and license

The table is in the public domain: it was enacted as the Schedule to the Prayer Book (Tables of
Lessons) Act 1871 and printed in prayer books from 1872, and it is a list of chapter and verse
numbers. It was built for blood-lectionary from the Act as published on
[legislation.gov.uk](https://www.legislation.gov.uk/ukpga/Vict/34-35/37/enacted), checked cell by
cell against [Lynda Howell's transcription](https://www.eskimo.com/~lhowell/bcp1662/info/calendar.html),
and every disagreement was settled from scans of printed prayer books. The common online
transcription (spagosx/1662-BCP-Lectionary) has typos the printed table does not, such as
Genesis 17:19 for Genesis 17:9 on January 1; it was used only as a cross-check.
[data/NOTICE.md](data/NOTICE.md) gives the sources, the license, the file format and every
correction.

The data lives in [data/bcp-1871-lessons.tsv](data/bcp-1871-lessons.tsv), byte-identical to
blood-lectionary's copy. The package embeds it with `//go:embed`, so the binary and the library
need no file at runtime; a test checks that the embedded copy matches the file and that the file
keeps blood-lectionary's SHA-256.

## Related

[Scholion Bible](https://scholionbible.com) is a free study Bible.

## Other Go church libraries

- [go-versification](https://github.com/coreyhaines31/go-versification): a versification mapper that converts Bible references between numbering systems
- [go-cross-references](https://github.com/coreyhaines31/go-cross-references): looks up public-domain Treasury of Scripture Knowledge cross references for a verse
- [go-strongs](https://github.com/coreyhaines31/go-strongs): looks up public-domain Strong's Hebrew and Greek dictionary entries by number
- [go-liturgical-calendar](https://github.com/coreyhaines31/go-liturgical-calendar): computes Western church-year dates and seasons for a given year

## License

The code is MIT licensed; see [LICENSE](LICENSE). The data in `data/` is public domain and is
not covered by the MIT license; see [data/NOTICE.md](data/NOTICE.md).
