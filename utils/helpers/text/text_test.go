package text_test

import (
	"testing"

	"app/utils/helpers/text"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"  halo  ", 10, "halo"},
		{"abcdef", 3, "abc…"},
		{"héllo wörld", 5, "héllo…"},
		{"", 3, ""},
	}
	for _, c := range cases {
		if got := text.Truncate(c.in, c.max); got != c.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
}
