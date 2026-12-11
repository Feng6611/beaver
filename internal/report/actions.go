package report

import (
	"regexp"
	"strconv"
	"strings"
)

var shellWord = regexp.MustCompile(`^[a-zA-Z0-9_./:@+%=-]+$`)

func SafeText(s string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || r >= 0x80 && r <= 0x9f || r == 0x202e {
			return '�'
		}
		return r
	}, s)
}

// ActionCommand renders the exact argv as copyable shell words for review.
func ActionCommand(argv []string) string {
	words := make([]string, 0, len(argv))
	for _, arg := range argv {
		if SafeText(arg) != arg {
			words = append(words, strconv.QuoteToASCII(arg))
		} else if shellWord.MatchString(arg) {
			words = append(words, arg)
		} else {
			words = append(words, "'"+strings.ReplaceAll(arg, "'", "'\"'\"'")+"'")
		}
	}
	return strings.Join(words, " ")
}
