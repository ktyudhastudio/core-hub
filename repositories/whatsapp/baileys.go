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
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/usecases/whatsapp"
	"app/utils/helpers/phone"
	"app/utils/helpers/text"
)

// Baileys has no authentication of its own, so keep it on a private network.
type Baileys struct {
	URL string
}

var _ whatsapp.Repository = Baileys{}

func NewBaileys(env *config.Env) Baileys {
	return Baileys{URL: env.String("WHATSAPP_URL", "")}
}

func (b Baileys) SendText(ctx context.Context, to, text string) error {
	_, err := b.request().
		JSON(map[string]string{"jid": jid(to), "text": text}).
		Post(ctx, "/api/v1/messages/text")
	return describe(err)
}

func (b Baileys) SendMedia(ctx context.Context, media whatsapp.Media) error {
	mimetype := mime.TypeByExtension(filepath.Ext(media.Name))

	_, err := b.request().
		Attach("file", httpclient.AttachData(media.Data, media.Name)).
		Form(url.Values{"jid": {jid(media.To)}, "caption": {media.Caption}, "fileName": {media.Name}, "mimetype": {mimetype}}).
		Post(ctx, "/api/v1/media/"+mediaKind(mimetype))
	return describe(err)
}

func (b Baileys) Status(ctx context.Context) (whatsapp.Status, error) {
	res, err := b.request().Get(ctx, "/api/v1/status")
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

type chatJSON struct {
	JID         string  `json:"jid"`
	Name        *string `json:"name"`
	IsGroup     bool    `json:"isGroup"`
	UnreadCount int     `json:"unreadCount"`
	LastMessage *struct {
		ID        string    `json:"id"`
		FromMe    bool      `json:"fromMe"`
		Type      string    `json:"type"`
		Text      *string   `json:"text"`
		FileName  *string   `json:"fileName"`
		Status    *string   `json:"status"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"lastMessage"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (b Baileys) ListChats(ctx context.Context, search string, page, limit int) (whatsapp.Chats, error) {
	query := url.Values{"page": {strconv.Itoa(page)}, "limit": {strconv.Itoa(limit)}}
	if search != "" {
		query.Set("search", search)
	}

	res, err := b.request().Get(ctx, "/api/v1/chats?"+query.Encode())
	if err != nil {
		return whatsapp.Chats{}, describe(err)
	}

	var body struct {
		Data  []chatJSON `json:"data"`
		Total int        `json:"total"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return whatsapp.Chats{}, fmt.Errorf("read whatsapp chats: %w", err)
	}

	chats := whatsapp.Chats{Items: make([]whatsapp.Chat, len(body.Data)), Total: body.Total}
	for i, c := range body.Data {
		chats.Items[i] = whatsapp.Chat{JID: c.JID, Name: c.Name, IsGroup: c.IsGroup, UnreadCount: c.UnreadCount, UpdatedAt: c.UpdatedAt}
		if m := c.LastMessage; m != nil {
			chats.Items[i].LastMessage = &whatsapp.LastMessage{ID: m.ID, FromMe: m.FromMe, Type: m.Type, Text: m.Text, FileName: m.FileName, Status: m.Status, Timestamp: m.Timestamp}
		}
	}

	return chats, nil
}

func (b Baileys) ListMessages(ctx context.Context, chat string, limit int, before string) (whatsapp.ChatMessages, error) {
	query := url.Values{"limit": {strconv.Itoa(limit)}}
	if before != "" {
		query.Set("before", before)
	}

	res, err := b.request().Get(ctx, "/api/v1/chats/"+url.PathEscape(chat)+"/messages?"+query.Encode())
	if err != nil {
		return whatsapp.ChatMessages{}, describe(err)
	}

	var body struct {
		Data []struct {
			ID        string    `json:"id"`
			JID       string    `json:"jid"`
			FromMe    bool      `json:"fromMe"`
			SenderJID *string   `json:"senderJid"`
			PushName  *string   `json:"pushName"`
			Type      string    `json:"type"`
			Text      *string   `json:"text"`
			Caption   *string   `json:"caption"`
			FileName  *string   `json:"fileName"`
			Mimetype  *string   `json:"mimetype"`
			Status    *string   `json:"status"`
			Timestamp time.Time `json:"timestamp"`
			QuotedID  *string   `json:"quotedId"`
		} `json:"data"`
		NextBefore *string `json:"nextBefore"`
	}
	if err := json.Unmarshal(res.Body, &body); err != nil {
		return whatsapp.ChatMessages{}, fmt.Errorf("read whatsapp messages: %w", err)
	}

	messages := whatsapp.ChatMessages{Items: make([]whatsapp.ChatMessage, len(body.Data)), NextBefore: body.NextBefore}
	for i, m := range body.Data {
		messages.Items[i] = whatsapp.ChatMessage{ID: m.ID, JID: m.JID, FromMe: m.FromMe, SenderJID: m.SenderJID, PushName: m.PushName, Type: m.Type,
			Text: m.Text, Caption: m.Caption, FileName: m.FileName, Mimetype: m.Mimetype, Status: m.Status, Timestamp: m.Timestamp, QuotedID: m.QuotedID}
	}

	return messages, nil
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

	res, err := client.Send(ctx, req.Method, "/api/v1"+req.Path)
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
		return fmt.Errorf("%w: not connected to WhatsApp or its chat store is unavailable", whatsapp.ErrUnavailable)
	case errors.As(err, &status):
		return fmt.Errorf("whatsapp provider returned HTTP %d: %s", status.Response.Status, text.Truncate(status.Response.Text(), 200))
	case errors.As(err, &conn):
		return fmt.Errorf("%w: %w", whatsapp.ErrUnavailable, err)
	}

	return fmt.Errorf("whatsapp request failed: %w", err)
}
