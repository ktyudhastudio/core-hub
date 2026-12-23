// Package include reads ?include=sessions,devices, the relations a client asks to load.
package include

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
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

// Rule fails the field when it names a relation outside the allowed list.
func Rule(allowed ...string) validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		for _, name := range Split(field.String()) {
			if !slices.Contains(allowed, name) {
				return field.Fail("The :attribute may only contain: " + strings.Join(allowed, ", ") + ".")
			}
		}

		return nil
	})
}
