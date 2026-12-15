package knowledge

import (
	"strings"
	"unicode"
)

// Lexemes keeps technical identifiers whole and adds overlapping Han pairs.
// Shorter aliases let a user find a path by a single segment.
func Lexemes(input string) string {
	var out strings.Builder
	var word []rune
	flush := func() {
		if len(word) == 0 {
			return
		}
		token := strings.Trim(string(word), ".:-")
		if token != "" {
			out.WriteString(token)
			out.WriteByte(' ')
			parts := strings.FieldsFunc(token, func(r rune) bool { return strings.ContainsRune("./:_-#", r) })
			if len(parts) > 1 {
				out.WriteString(strings.Join(parts, " "))
				out.WriteByte(' ')
			}
		}
		word = word[:0]
	}
	var last rune
	for _, r := range strings.ToLower(input) {
		if unicode.Is(unicode.Han, r) {
			flush()
			if last != 0 {
				out.WriteRune(last)
				out.WriteRune(r)
				out.WriteByte(' ')
			}
			out.WriteRune(r)
			out.WriteByte(' ')
			last = r
			continue
		}
		last = 0
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("./:_-#", r) {
			word = append(word, r)
		} else {
			flush()
		}
	}
	flush()
	return out.String()
}
