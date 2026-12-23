// Package include reads ?include=sessions,devices, the relations a client asks to load.
package include

import (
	"errors"
	"slices"
	"strings"
)

func Split(raw string) []string {
	var names []string

	for name := range strings.SplitSeq(raw, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}

// Parse returns the relations asked for, and fails on a name outside the allowed list.
func Parse(raw string, allowed ...string) ([]string, error) {
	names := Split(raw)

	for _, name := range names {
		if !slices.Contains(allowed, name) {
			return nil, errors.New("The include may only contain: " + strings.Join(allowed, ", ") + ".")
		}
	}

	return names, nil
}
