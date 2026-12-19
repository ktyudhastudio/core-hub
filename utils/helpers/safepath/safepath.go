// Package safepath validates relative paths that come from user input.
package safepath

import "regexp"

// Pattern allows nested paths like "laporan/2026", each segment limited to safe characters so no ".." gets through.
const Pattern = `^[A-Za-z0-9_-]+(/[A-Za-z0-9_-]+)*$`

var re = regexp.MustCompile(Pattern)

// Valid reports whether p is a safe relative path.
func Valid(p string) bool { return re.MatchString(p) }
