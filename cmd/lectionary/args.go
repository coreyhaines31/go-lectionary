package main

import (
	"fmt"
	"strings"
)

// args is a parsed command line.
type args struct {
	json  bool
	month *string // --month YYYY-MM
	date  *string // the positional YYYY-MM-DD
}

// action is what a command line asks for besides a lookup.
type action int

const (
	actRun action = iota
	actHelp
	actVersion
)

// usageError is a command line the parser refuses. It prints in clap's layout, as
// blood-lectionary's parser does, and exits 2.
type usageError struct {
	msg string // the sentence after "error: ", including any tip
}

func (e *usageError) Error() string {
	return "error: " + e.msg + "\n\nUsage: " + usageLine + "\n\nFor more information, try '--help'.\n"
}

// longNames are the long options offered as typo suggestions, in declaration order.
var longNames = []string{"json", "month"}

// parseArgs reads argv (without the program name) left to right. It stops at the first -h,
// --help, -V or --version and at the first error, so whichever comes first wins. A short-option
// cluster such as -hV is checked whole before it acts, and its first letter wins. --month always
// takes the next word as its value, and after -- every word is the date.
func parseArgs(argv []string) (args, action, error) {
	var a args
	operands := false
	for i := 0; i < len(argv); i++ {
		tok := argv[i]
		switch {
		case operands || tok == "-" || !strings.HasPrefix(tok, "-"):
			if a.date != nil {
				return a, actRun, &usageError{msg: fmt.Sprintf("unexpected argument '%s' found", tok)}
			}
			a.date = &tok
		case tok == "--":
			operands = true
		case strings.HasPrefix(tok, "--"):
			name, value, hasValue := strings.Cut(tok[2:], "=")
			flag := "--" + name
			if name == "" {
				flag = tok
			}
			switch name {
			case "json", "help", "version":
				if hasValue {
					return a, actRun, &usageError{msg: fmt.Sprintf("unexpected value '%s' for '%s' found; no more were expected", value, flag)}
				}
				switch name {
				case "help":
					return a, actHelp, nil
				case "version":
					return a, actVersion, nil
				}
				a.json = true
			case "month":
				if !hasValue {
					if i+1 == len(argv) {
						return a, actRun, &usageError{msg: "a value is required for '--month <YYYY-MM>' but none was supplied"}
					}
					i++
					value = argv[i]
				}
				if a.month != nil {
					return a, actRun, &usageError{msg: "the argument '--month <YYYY-MM>' cannot be used multiple times"}
				}
				a.month = &value
			default:
				return a, actRun, unknownFlag(flag)
			}
		default:
			act := actRun
			for _, c := range tok[1:] {
				switch {
				case c == 'h' && act == actRun:
					act = actHelp
				case c == 'V' && act == actRun:
					act = actVersion
				case c != 'h' && c != 'V':
					return a, actRun, unknownFlag("-" + string(c))
				}
			}
			if act != actRun {
				return a, act, nil
			}
		}
	}
	return a, actRun, nil
}

// unknownFlag is the error for a flag that names no option, with the closest long option when
// one is near enough, or else the tip to pass it after --.
func unknownFlag(flag string) error {
	msg := fmt.Sprintf("unexpected argument '%s' found\n\n  tip: ", flag)
	if s, ok := suggest(flag); ok {
		return &usageError{msg: msg + fmt.Sprintf("a similar argument exists: '--%s'", s)}
	}
	return &usageError{msg: msg + fmt.Sprintf("to pass '%s' as a value, use '-- %s'", flag, flag)}
}

// suggest returns the long option nearest to flag. The edit budget follows the bare name's
// length in bytes: none up to two, two up to six, three beyond. The name itself counts only
// when its dashes were wrong, as in ---json; ties keep declaration order.
func suggest(flag string) (string, bool) {
	bare := strings.TrimLeft(flag, "-")
	if bare == "" || len(bare) > 64 {
		return "", false
	}
	budget := 3
	switch {
	case len(bare) <= 2:
		budget = 0
	case len(bare) <= 6:
		budget = 2
	}
	exactAllowed := flag != "--"+bare
	if !exactAllowed && budget == 0 {
		return "", false
	}
	best, found := budget+1, ""
	for _, name := range longNames {
		if name == bare && !exactAllowed {
			continue
		}
		if d := osaDistance(name, bare); d <= budget && d < best {
			best, found = d, name
		}
	}
	return found, found != ""
}

// osaDistance is the optimal-string-alignment Damerau-Levenshtein distance between the bytes
// of a and b: insertions, deletions, substitutions and adjacent transpositions.
func osaDistance(a, b string) int {
	prev2 := make([]int, len(b)+1)
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d := min(prev[j-1]+cost, prev[j]+1, cur[j-1]+1)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d = min(d, prev2[j-2]+1)
			}
			cur[j] = d
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(b)]
}
