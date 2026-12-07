package git

import (
	"strings"
	"unicode"
)

// clean drops control characters (terminal escape sequences) from text that
// other people wrote. Newlines and tabs stay.
func clean(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\f", "\n").Replace(s)
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
