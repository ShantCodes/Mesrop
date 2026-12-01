package dictionary

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Normalize returns the NFC normalized form of the input string.
// It also trims leading and trailing whitespace.
func Normalize(input string) string {
	trimmed := strings.TrimSpace(input)
	return norm.NFC.String(trimmed)
}
