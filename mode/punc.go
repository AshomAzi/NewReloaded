package mode

import (
	"regexp"
	"strings"
)

func Punc(s string) string {
	// Step 1: Remove spaces BEFORE punctuation
	s = regexp.MustCompile(`\s+([,!?.])`).ReplaceAllString(s, "$1")

	// Step 2: Ensure exactly ONE space AFTER punctuation when followed by a word char
	s = regexp.MustCompile(`([,!?.])(\s*)([a-zA-Z0-9])`).ReplaceAllString(s, "$1 $3")

	// Step 3: Collapse any remaining multi-spaces to one
	s = regexp.MustCompile(` {2,}`).ReplaceAllString(s, " ")

	return strings.TrimSpace(s)
}
