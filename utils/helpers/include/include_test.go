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

func TestParseRejectsUnknownRelations(t *testing.T) {
	names, err := include.Parse("sessions, devices", "sessions", "devices")
	if err != nil || !slices.Equal(names, []string{"sessions", "devices"}) {
		t.Fatalf("Parse = %v, %v", names, err)
	}

	if _, err := include.Parse("sessions,posts", "sessions", "devices"); err == nil {
		t.Fatal("posts was accepted")
	}
}
