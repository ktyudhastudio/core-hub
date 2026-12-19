// Package text holds small helpers for working with strings.
package text

import "strings"

// Truncate trims surrounding whitespace and cuts s to at most max characters, adding "…" when it cut.
func Truncate(s string, max int) string {
	s = strings.TrimSpace(s)

	runes := []rune(s)
	if len(runes) <= max {
		return s
	}

	return string(runes[:max]) + "…"
}
