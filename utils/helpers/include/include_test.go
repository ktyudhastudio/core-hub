package include_test

import (
	"slices"
	"testing"

	"app/utils/helpers/include"
)

func TestSplit(t *testing.T) {
	cases := map[string][]string{
		"":                              nil,
		"sessions":                      {"sessions"},
		" sessions , devices,,sessions": {"sessions", "devices"},
	}
	for in, want := range cases {
		if got := include.Split(in); !slices.Equal(got, want) {
			t.Errorf("Split(%q) = %v, want %v", in, got, want)
		}
	}
}
