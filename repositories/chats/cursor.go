package chats

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Cursor is a message position in a chat; clients get it as an opaque string and send it back as ?before=.
type Cursor struct {
	At time.Time
	ID string
}

var ErrInvalidCursor = errors.New("invalid cursor")

func (c Cursor) String() string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(c.At.UnixMicro(), 10) + "|" + c.ID))
}

func ParseCursor(raw string) (*Cursor, error) {
	if raw == "" {
		return nil, nil
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, ErrInvalidCursor
	}

	micros, id, ok := strings.Cut(string(decoded), "|")
	at, err := strconv.ParseInt(micros, 10, 64)
	if !ok || err != nil || id == "" {
		return nil, ErrInvalidCursor
	}

	return &Cursor{At: time.UnixMicro(at).UTC(), ID: id}, nil
}
