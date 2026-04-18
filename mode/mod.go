package mode

import (
	"regexp"
	"strings"
)

func Quote(s string) string {
	spaceRe := regexp.MustCompile(` {2,}`)

	trimPairs := func(s string, q byte) string {
		var pos []int
		for i := 0; i < len(s); i++ {
			if s[i] == q {
				pos = append(pos, i)
			}
		}
		if len(pos) < 2 {
			return s
		}

		for i := len(pos) - 1; i >= 1; i -= 2 {
			open := pos[i-1]
			close := pos[i]

			inner := s[open+1 : close]
			inner = strings.TrimSpace(inner)
			inner = spaceRe.ReplaceAllString(inner, " ")
			inner = strings.TrimSpace(inner)

			after := s[close+1:]
			after = strings.TrimLeft(after, " ")
			if len(after) > 0 {
				after = " " + after
			}

			s = s[:open+1] + inner + string(q) + after
		}
		return s
	}

	// Detect which quote type appears first — that is the OUTER quote.
	// Process INNER type first, then OUTER so trimming order is correct.
	singleIdx := strings.IndexByte(s, '\'')
	doubleIdx := strings.IndexByte(s, '"')

	switch {
	case singleIdx == -1 && doubleIdx == -1:
		// No quotes at all
	case singleIdx == -1 || (doubleIdx != -1 && doubleIdx < singleIdx):
		// Double quote is outer — process single (inner) first, then double (outer)
		s = trimPairs(s, '\'')
		s = trimPairs(s, '"')
	default:
		// Single quote is outer — process double (inner) first, then single (outer)
		s = trimPairs(s, '"')
		s = trimPairs(s, '\'')
	}

	s = spaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
