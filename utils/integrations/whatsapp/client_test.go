package whatsapp_test

import (
	"testing"

	"app/utils/integrations/whatsapp"
)

func TestChatIDNormalizesPhoneNumbers(t *testing.T) {
	cases := map[string]string{
		"08123456":     "628123456@c.us",
		"+62 812 3456": "628123456@c.us",
		"8123456":      "628123456@c.us",
		"123@g.us":     "123@g.us",
	}
	for in, want := range cases {
		if got := whatsapp.ChatID(in); got != want {
			t.Errorf("ChatID(%q) = %q, want %q", in, got, want)
		}
	}
}
