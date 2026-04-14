// internal/util/slug.go
package util

import (
	"strings"
	"unicode"
)

// VERY simple slug generator for Russian-friendly URLs
func ToSlug(s string) string {
	var clean []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' {
			clean = append(clean, unicode.ToLower(r))
		}
	}
	return strings.ReplaceAll(string(clean), " ", "-")
}
