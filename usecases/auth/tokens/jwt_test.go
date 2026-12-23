package tokens_test

import (
	"testing"
	"time"

	"app/usecases/auth/tokens"
)

func TestSignerParsesWhatItSigned(t *testing.T) {
	signer := tokens.Signer{Secret: []byte("rahasia")}

	token, err := signer.Sign("jti-1", "7", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	jti, err := signer.Parse(token)
	if err != nil || jti != "jti-1" {
		t.Fatalf("Parse = %q, %v", jti, err)
	}
}

func TestSignerRejectsBadTokens(t *testing.T) {
	signer := tokens.Signer{Secret: []byte("rahasia")}
	valid, _ := signer.Sign("jti-1", "7", time.Now().Add(time.Hour))
	expired, _ := signer.Sign("jti-1", "7", time.Now().Add(-time.Hour))
	foreign, _ := tokens.Signer{Secret: []byte("lain")}.Sign("jti-1", "7", time.Now().Add(time.Hour))

	cases := map[string]string{
		"random string": "VVrkCKfgrxKNuWlqu7HneFdLJ59DyiIca7T3maOE",
		"expired":       expired,
		"other secret":  foreign,
		"tampered":      valid[:len(valid)-2] + "xx",
		"empty":         "",
	}
	for name, token := range cases {
		if _, err := signer.Parse(token); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
