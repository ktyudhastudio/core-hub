package phone_test

import (
	"testing"

	"app/utils/helpers/phone"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"08123456":     "628123456",
		"+62 812 3456": "628123456",
		"8123456":      "628123456",
	}
	for in, want := range cases {
		if got := phone.Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}
