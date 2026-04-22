// internal/util/slug.go
package util

import (
	"strings"
	"unicode"
)

// VERY simple slug generator for Russian-friendly URLs
func ToSlug(s string) string {
	translit := map[rune]string{
		'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i",
		'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t",
		'у': "u", 'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y", 'ь': "",
		'э': "e", 'ю': "yu", 'я': "ya",
	}
	var clean []rune
	for _, r := range s {
		lower := unicode.ToLower(r)
		if val, ok := translit[lower]; ok {
			clean = append(clean, []rune(val)...)
			continue
		}
		if unicode.IsLetter(lower) || unicode.IsDigit(lower) || lower == ' ' || lower == '-' {
			clean = append(clean, lower)
		}
	}
	slug := strings.ReplaceAll(string(clean), " ", "-")
	slug = strings.Trim(slug, "-")
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return slug
}
