package lectionary_test

import (
	"encoding/json"
	"fmt"

	lectionary "github.com/coreyhaines31/go-lectionary"
)

func ExampleLookup() {
	r, err := lectionary.Lookup("2026-12-25")
	if err != nil {
		panic(err)
	}
	fmt.Println(*r.HolyDay)
	fmt.Println(r.Morning.Second.Reference, r.Morning.Second.Proper)
	// Output:
	// Nativity of Christ
	// Luke 2:1-14 true
}

func ExampleLookup_json() {
	r, _ := lectionary.Lookup("2026-01-03")
	b, _ := json.Marshal(r.Morning.First)
	fmt.Println(string(b))
	// Output:
	// {"reference":"Genesis 2:4-end","proper":false,"passages":[{"book":"Genesis","start_chapter":2,"start_verse":4,"end_chapter":2,"end_verse":null}]}
}

func ExampleParseReference() {
	ps, _ := lectionary.ParseReference("Ezra 1; Ezra 3")
	fmt.Println(len(ps), ps[1].StartChapter, lectionary.FormatReference(ps))
	// Output:
	// 2 3 Ezra 1; Ezra 3
}
