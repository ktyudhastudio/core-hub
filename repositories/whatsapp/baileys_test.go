package whatsapp

import "testing"

func TestJIDNormalizesPhoneNumbers(t *testing.T) {
	cases := map[string]string{
		"08123456":     "628123456@s.whatsapp.net",
		"+62 812 3456": "628123456@s.whatsapp.net",
		"123@g.us":     "123@g.us",
	}
	for in, want := range cases {
		if got := jid(in); got != want {
			t.Errorf("jid(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMediaKindFollowsTheMimeType(t *testing.T) {
	cases := map[string]string{"image/png": "image", "video/mp4": "video", "audio/ogg": "audio", "application/pdf": "document", "": "document"}
	for in, want := range cases {
		if got := mediaKind(in); got != want {
			t.Errorf("mediaKind(%q) = %q, want %q", in, got, want)
		}
	}
}
