package whatsapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/utils/helpers/phone"
)

// Client talks to the WhatsApp gateway, which authenticates each request with an HMAC of its timestamp.
type Client struct {
	URL           string
	HMACPublicKey string
	HMACSecretKey string
	Message       string
}

func New(env *config.Env) Client {
	return Client{
		URL:           env.String("WHATSAPP_URL", ""),
		HMACPublicKey: env.String("WHATSAPP_HMAC_PUBLIC_KEY", ""),
		HMACSecretKey: env.String("WHATSAPP_HMAC_SECRET_KEY", ""),
		Message:       env.String("WHATSAPP_MESSAGE", ""),
	}
}

// SendMessage sends text to a phone number, or to a chat or group id that already carries its @c.us / @g.us suffix.
func (c Client) SendMessage(ctx context.Context, to, message string) error {
	if err := c.ready(); err != nil {
		return err
	}

	_, err := c.request().
		JSON(map[string]string{"to": ChatID(to), "message": message}).
		Post(ctx, "/api/whatsapp/send-message-global")
	return describe(err)
}

// SendMedia uploads a file under the given name with an optional caption.
func (c Client) SendMedia(ctx context.Context, to, name string, data []byte, caption string) error {
	if err := c.ready(); err != nil {
		return err
	}

	_, err := c.request().
		Attach("file", httpclient.AttachData(data, name)).
		Form(url.Values{"to": {ChatID(to)}, "caption": {caption}}).
		Post(ctx, "/api/whatsapp/send-media-global")
	return describe(err)
}

func (c Client) request() *httpclient.Client {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	mac := hmac.New(sha256.New, []byte(c.HMACSecretKey))
	mac.Write([]byte(timestamp))

	return httpclient.BaseURL(c.URL).
		Headers(map[string]string{
			"X-key":       c.HMACPublicKey,
			"X-timestamp": timestamp,
			"X-token":     hex.EncodeToString(mac.Sum(nil)),
		}).
		Timeout(2 * time.Minute).
		EnsureSuccessful()
}

// ChatID returns the gateway's chat id for a phone number.
// Values that already contain "@" (a chat or group id) are returned untouched.
func ChatID(to string) string {
	if strings.Contains(to, "@") {
		return to
	}

	return phone.Normalize(to) + "@c.us"
}

func (c Client) ready() error {
	if c.URL == "" {
		return errors.New("WHATSAPP_URL is not set")
	}

	return nil
}

// describe says where a gateway call failed: no connection, timeout, or a rejecting status.
func describe(err error) error {
	if err == nil {
		return nil
	}

	var status *httpclient.StatusError
	var conn *httpclient.ConnectionError

	switch {
	case errors.As(err, &status):
		return fmt.Errorf("gateway returned HTTP %d: %s: %w", status.Response.Status, snippet(status.Response.Text()), err)
	case errors.As(err, &conn) && conn.Timeout():
		return fmt.Errorf("gateway timed out: %w", err)
	case errors.As(err, &conn):
		return fmt.Errorf("gateway unreachable: %w", err)
	}

	return fmt.Errorf("gateway request failed: %w", err)
}

func snippet(body string) string {
	body = strings.TrimSpace(body)
	if len(body) > 200 {
		return body[:200] + "…"
	}

	return body
}
