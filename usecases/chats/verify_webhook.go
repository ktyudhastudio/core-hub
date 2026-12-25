package chats

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

var (
	ErrWebhookDisabled = errors.New("webhook disabled")
	ErrBadSignature    = errors.New("invalid webhook signature")
	ErrStaleTimestamp  = errors.New("webhook timestamp out of range")
)

// MaxClockSkew is how far a webhook's timestamp may be from our clock, either way.
const MaxClockSkew = 5 * time.Minute

type VerifyWebhook struct{ Secret string }

// Execute checks a delivery signed as hex(HMAC-SHA256(secret, timestamp + "." + rawBody)). timestamp is unix seconds.
func (v VerifyWebhook) Execute(now time.Time, timestamp, signature string, body []byte) error {
	if v.Secret == "" {
		return ErrWebhookDisabled
	}

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrStaleTimestamp
	}
	if skew := now.Sub(time.Unix(seconds, 0)); skew > MaxClockSkew || skew < -MaxClockSkew {
		return ErrStaleTimestamp
	}

	mac := hmac.New(sha256.New, []byte(v.Secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)

	given, err := hex.DecodeString(signature)
	if err != nil || !hmac.Equal(given, mac.Sum(nil)) {
		return ErrBadSignature
	}

	return nil
}

// Sign is the signature a sender computes; tests and tools use it.
func Sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)

	return hex.EncodeToString(mac.Sum(nil))
}
