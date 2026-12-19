package safepath_test

import (
	"testing"

	"app/utils/helpers/safepath"
)

func TestValid(t *testing.T) {
	cases := map[string]bool{
		"laporan":      true,
		"laporan/2026": true,
		"a_b-c/d":      true,
		"":             false,
		"..":           false,
		"a/../b":       false,
		"/abs":         false,
		"a//b":         false,
		"a b":          false,
		"a/":           false,
	}
	for in, want := range cases {
		if got := safepath.Valid(in); got != want {
			t.Errorf("Valid(%q) = %v, want %v", in, got, want)
		}
	}
}
