// Package whatsapp is the data layer for WhatsApp: it talks to the whatsapp-baileys service.
// Everything specific to that service (paths, field names, JID format) stays in this file.
package whatsapp

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/usecases/whatsapp"
	"app/usecases/whatsappdevices"
	"app/utils/helpers/phone"
	"app/utils/helpers/text"
)

// Baileys has no authentication of its own, so keep it on a private network.
type Baileys struct {
	URL string
}

var (
	_ whatsapp.Repository      = Baileys{}
	_ whatsappdevices.Provider = Baileys{}
)

func NewBaileys(env *config.Env) Baileys {
	return Baileys{URL: env.String("WHATSAPP_URL", "")}
}

func (b Baileys) SendText(ctx context.Context, device uuid.UUID, to, text string) error {
	_, err := b.request().
		JSON(map[string]string{"jid": jid(to), "text": text}).
		Post(ctx, devicePath(device)+"/messages/text")
	return describe(err)
}

func (b Baileys) SendMedia(ctx context.Context, media whatsapp.Media) error {
	mimetype := mime.TypeByExtension(filepath.Ext(media.Name))

	_, err := b.request().
		Attach("file", httpclient.AttachData(media.Data, media.Name)).
		Form(url.Values{"jid": {jid(media.To)}, "caption": {media.Caption}, "fileName": {media.Name}, "mimetype": {mimetype}}).
		Post(ctx, devicePath(media.Device)+"/media/"+mediaKind(mimetype))
	return describe(err)
}

func (b Baileys) Status(ctx context.Context, device uuid.UUID) (whatsapp.Status, error) {
	res, err := b.request().Get(ctx, devicePath(device)+"/status")
	if err != nil {
		return whatsapp.Status{}, describe(err)
	}

	var body struct {
		Data struct {
			Connected bool `json:"connected"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return whatsapp.Status{}, fmt.Errorf("read whatsapp status: %w", err)
	}

	return whatsapp.Status{Connected: body.Data.Connected}, nil
}

// Forward sends the call to Baileys as is. A 4xx comes back as *whatsapp.Rejected with Baileys' own message.
func (b Baileys) Forward(ctx context.Context, req whatsapp.Request) (whatsapp.Reply, error) {
	client := b.request()
	if len(req.Body) > 0 {
		client = client.Body(req.Body, req.ContentType)
	}
	if len(req.Query) > 0 {
		client = client.Query(req.Query)
	}

	res, err := client.Send(ctx, req.Method, devicePath(req.Device)+req.Path)
	if err != nil {
		var status *httpclient.StatusError
		if errors.As(err, &status) && status.Response.Status >= 400 && status.Response.Status < 500 {
			return whatsapp.Reply{}, &whatsapp.Rejected{Status: status.Response.Status, Message: rejection(status.Response.Body)}
		}
		return whatsapp.Reply{}, describe(err)
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return whatsapp.Reply{}, fmt.Errorf("read whatsapp response: %w", err)
	}

	reply := whatsapp.Reply{Data: body["data"], Extra: map[string]json.RawMessage{}}
	for key, value := range body {
		if key != "data" && key != "success" && key != "status" {
			reply.Extra[key] = value
		}
	}

	return reply, nil
}

// SyncDevices has the provider compare its running devices with ours now.
func (b Baileys) SyncDevices(ctx context.Context) error {
	_, err := b.request().Timeout(5*time.Second).Post(ctx, "/api/v1/devices/sync")
	return describe(err)
}

func (b Baileys) RemoveDevice(ctx context.Context, device uuid.UUID) error {
	_, err := b.request().Timeout(30*time.Second).Delete(ctx, devicePath(device))
	return describe(err)
}

func devicePath(device uuid.UUID) string {
	return "/api/v1/devices/" + device.String()
}

// rejection reads Baileys' error message ({success:false, message, error:{message}}).
func rejection(body []byte) string {
	var e struct {
		Message string `json:"message"`
		Error   struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &e)

	return cmp.Or(e.Error.Message, e.Message, "invalid request")
}

func (b Baileys) request() *httpclient.Client {
	return httpclient.BaseURL(b.URL).Timeout(2 * time.Minute).EnsureSuccessful()
}

// jid turns a phone number into a WhatsApp JID; a value with "@" is already a chat or group id.
func jid(to string) string {
	if strings.Contains(to, "@") {
		return to
	}

	return phone.Normalize(to) + "@s.whatsapp.net"
}

func mediaKind(mimetype string) string {
	switch kind, _, _ := strings.Cut(mimetype, "/"); kind {
	case "image", "video", "audio":
		return kind
	}

	return "document"
}

// describe says where a call failed. A connection failure or a bot that is not connected to
// WhatsApp (503) wraps whatsapp.ErrUnavailable so handlers can answer 502.
func describe(err error) error {
	if err == nil {
		return nil
	}

	var status *httpclient.StatusError
	var conn *httpclient.ConnectionError

	switch {
	case errors.As(err, &status) && status.Response.Status == 503:
		return fmt.Errorf("%w: the device is not running or not connected to WhatsApp", whatsapp.ErrUnavailable)
	case errors.As(err, &status):
		return fmt.Errorf("whatsapp provider returned HTTP %d: %s", status.Response.Status, text.Truncate(status.Response.Text(), 200))
	case errors.As(err, &conn):
		return fmt.Errorf("%w: %w", whatsapp.ErrUnavailable, err)
	}

	return fmt.Errorf("whatsapp request failed: %w", err)
}
