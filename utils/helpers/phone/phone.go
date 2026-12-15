// Package phone normalizes Indonesian phone numbers.
package phone

import "strings"

// Normalize turns 0812…, 812…, or +62 812… into 62812….
func Normalize(number string) string {
	var digits strings.Builder
	for _, r := range number {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}

	n := digits.String()
	switch {
	case strings.HasPrefix(n, "0"):
		return "62" + n[1:]
	case strings.HasPrefix(n, "8"):
		return "62" + n
	}

	return n
}
