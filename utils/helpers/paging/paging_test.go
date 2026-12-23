package paging_test

import (
	"testing"

	"app/utils/helpers/paging"
)

func TestLimit(t *testing.T) {
	cases := map[string]int{"": 10, "abc": 10, "0": 10, "-5": 10, "25": 25, "100": 100, "500": 100}
	for in, want := range cases {
		if got := paging.Limit(in); got != want {
			t.Errorf("Limit(%q) = %d, want %d", in, got, want)
		}
	}
}
