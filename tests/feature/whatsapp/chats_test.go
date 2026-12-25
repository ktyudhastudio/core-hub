package whatsapp_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
	"app/usecases"
	"app/usecases/chats"
)

const secret = "rahasia-webhook"

const jid = "628123@s.whatsapp.net"

// deliver posts a signed webhook and returns the response.
func deliver(client *laraveltest.Client, id, event string, data map[string]any, mutate ...func(headers map[string]string, body []byte)) *webtest.Response {
	body, _ := json.Marshal(map[string]any{"id": id, "event": event, "occurredAt": time.Now().UTC().Format(time.RFC3339), "data": data})
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	headers := map[string]string{"X-Webhook-Id": id, "X-Webhook-Timestamp": timestamp, "X-Webhook-Signature": chats.Sign(secret, timestamp, body)}
	for _, m := range mutate {
		m(headers, body)
	}

	c := client
	for k, v := range headers {
		c = c.WithHeader(k, v)
	}

	return c.PostBody("/api/v1/webhooks/whatsapp", "application/json", body)
}

func upsert(client *laraveltest.Client, messageID string, at time.Time, extra map[string]any) *webtest.Response {
	data := map[string]any{"id": messageID, "jid": jid, "fromMe": false, "type": "text", "text": "halo " + messageID,
		"timestamp": at.UTC().Format(time.RFC3339), "isNew": true}
	for k, v := range extra {
		data[k] = v
	}

	return deliver(client, uuid.NewString(), "message.upsert", data)
}

func count(t *testing.T, client *laraveltest.Client, query string, args ...any) int {
	t.Helper()

	n, err := db.SelectOne[int](client.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestWebhookRejectsBadSignatureStaleTimestampAndDisabled(t *testing.T) {
	client := tests.New(t)
	data := map[string]any{"jid": jid}

	deliver(client, uuid.NewString(), "chat.read", data).AssertStatus(http.StatusAccepted).AssertJSONPath("status", "success")

	deliver(client, uuid.NewString(), "chat.read", data, func(h map[string]string, _ []byte) { h["X-Webhook-Signature"] = "00ff" }).
		AssertStatus(http.StatusUnauthorized)
	deliver(client, uuid.NewString(), "chat.read", data, func(h map[string]string, body []byte) {
		old := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
		h["X-Webhook-Timestamp"], h["X-Webhook-Signature"] = old, chats.Sign(secret, old, body)
	}).AssertStatus(http.StatusUnauthorized)
	deliver(client, uuid.NewString(), "chat.read", data, func(h map[string]string, body []byte) {
		h["X-Webhook-Signature"] = chats.Sign("lain", h["X-Webhook-Timestamp"], body)
	}).AssertStatus(http.StatusUnauthorized)

	usecases.From(client.Context()).Chats = chats.New("")
	deliver(client, uuid.NewString(), "chat.read", data).AssertStatus(http.StatusServiceUnavailable)
}

func TestWebhookValidatesShapeAndIgnoresUnknownEvents(t *testing.T) {
	client := tests.New(t)

	deliver(client, uuid.NewString(), "message.upsert", map[string]any{"jid": jid}).AssertStatus(http.StatusUnprocessableEntity)
	deliver(client, uuid.NewString(), "chat.delete", map[string]any{}).AssertStatus(http.StatusUnprocessableEntity)
	deliver(client, uuid.NewString(), "presence.update", map[string]any{"jid": jid}).AssertStatus(http.StatusAccepted)
}

func TestWebhookWithMalformedJSONIsRejectedByTheFramework(t *testing.T) {
	client := tests.New(t)
	body := []byte("{not json")
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	client.WithHeader("X-Webhook-Timestamp", timestamp).WithHeader("X-Webhook-Signature", chats.Sign(secret, timestamp, body)).
		PostBody("/api/v1/webhooks/whatsapp", "application/json", body).AssertStatus(http.StatusBadRequest)
}

func TestMessageUpsertIsIdempotentAndKeepsStatusForwardOnly(t *testing.T) {
	client := tests.New(t)
	at := time.Now().Add(-time.Hour)
	id := uuid.NewString()
	data := map[string]any{"id": "m1", "jid": jid, "fromMe": true, "type": "text", "text": "halo", "status": "sent", "timestamp": at.UTC().Format(time.RFC3339), "isNew": true}

	deliver(client, id, "message.upsert", data).AssertStatus(http.StatusAccepted)
	deliver(client, id, "message.upsert", data).AssertStatus(http.StatusAccepted) // retry of the same delivery
	client.AssertDatabaseCount("whatsapp_messages", 1).AssertDatabaseCount("whatsapp_message_events", 1)

	status := func(s string) {
		deliver(client, uuid.NewString(), "message.status", map[string]any{"id": "m1", "jid": jid, "status": s, "timestamp": at.UTC().Format(time.RFC3339)}).
			AssertStatus(http.StatusAccepted)
	}
	check := func(want string) {
		t.Helper()
		client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "m1", "status": want})
	}

	status("read")
	check("read")
	status("delivered") // older news must not downgrade
	check("read")

	// A later upsert of the same message with no text keeps the stored text and the further status.
	delete(data, "text")
	data["status"] = "pending"
	deliver(client, uuid.NewString(), "message.upsert", data).AssertStatus(http.StatusAccepted)
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "m1", "status": "read", "text": "halo"}).AssertDatabaseCount("whatsapp_messages", 1)

	status("failed")
	check("failed")
	status("read")
	check("failed")
}

func TestStatusBeforeTheMessageIsAppliedWhenItArrives(t *testing.T) {
	client := tests.New(t)
	at := time.Now().Add(-time.Hour)

	deliver(client, uuid.NewString(), "message.status", map[string]any{"id": "m1", "jid": jid, "status": "delivered", "timestamp": time.Now().UTC().Format(time.RFC3339)}).
		AssertStatus(http.StatusAccepted)
	client.AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "m1", "type": "unknown"})

	upsert(client, "m1", at, map[string]any{"fromMe": true, "status": "sent"}).AssertStatus(http.StatusAccepted)

	client.AssertDatabaseCount("whatsapp_messages", 1).
		AssertDatabaseHas("whatsapp_messages", db.Values{"message_id": "m1", "status": "delivered", "type": "text", "text": "halo m1"})
}

func TestUnreadCountsNewIncomingMessagesOnlyOnceAndChatReadResetsIt(t *testing.T) {
	client := tests.New(t)
	now := time.Now()

	upsert(client, "m1", now.Add(-3*time.Minute), nil)
	upsert(client, "m2", now.Add(-2*time.Minute), nil)
	upsert(client, "m3", now.Add(-time.Minute), map[string]any{"fromMe": true}) // outgoing
	upsert(client, "m0", now.Add(-time.Hour), map[string]any{"isNew": false})   // history sync
	upsert(client, "m2", now.Add(-2*time.Minute), nil)                          // same message, new delivery

	client.AssertDatabaseHas("whatsapp_chats", db.Values{"jid": jid, "unread_count": 2, "last_message_id": "m3"})

	deliver(client, uuid.NewString(), "chat.read", map[string]any{"jid": jid}).AssertStatus(http.StatusAccepted)
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"jid": jid, "unread_count": 0})
}

func TestChatUpsertAndContactUpdateSetTheName(t *testing.T) {
	client := tests.SuperAdmin(t)

	deliver(client, uuid.NewString(), "chat.upsert", map[string]any{"jid": jid, "name": "Budi", "isGroup": false, "unreadCount": 4, "updatedAt": time.Now().UTC().Format(time.RFC3339)}).
		AssertStatus(http.StatusAccepted)
	deliver(client, uuid.NewString(), "chat.upsert", map[string]any{"jid": jid, "isGroup": false, "unreadCount": 4}).AssertStatus(http.StatusAccepted)
	client.AssertDatabaseHas("whatsapp_chats", db.Values{"jid": jid, "name": "Budi", "unread_count": 4})

	deliver(client, uuid.NewString(), "contact.update", map[string]any{"jid": jid, "name": "Budi S"}).AssertStatus(http.StatusAccepted)
	client.GetJSON("/api/v1/whatsapp/chats").AssertOK().AssertJSONPath("data.0.name", "Budi S").AssertJSONPath("data.0.last_message", nil)
}

func TestChatDeleteRemovesTheChatAndItsMessages(t *testing.T) {
	client := tests.New(t)

	upsert(client, "m1", time.Now(), nil)
	upsert(client, "m2", time.Now(), map[string]any{"jid": "999@s.whatsapp.net"})
	deliver(client, uuid.NewString(), "chat.delete", map[string]any{"jid": jid}).AssertStatus(http.StatusAccepted)

	client.AssertDatabaseCount("whatsapp_chats", 1).AssertDatabaseCount("whatsapp_messages", 1)
}

func TestChatsAreListedNewestFirstWithLastMessageAndPagination(t *testing.T) {
	client := tests.SuperAdmin(t)
	now := time.Now()

	upsert(client, "a1", now.Add(-2*time.Hour), map[string]any{"jid": "1@s.whatsapp.net", "pushName": "Ani"})
	upsert(client, "b1", now.Add(-time.Hour), map[string]any{"jid": "2@s.whatsapp.net", "pushName": "Budi", "fromMe": true, "status": "sent"})
	upsert(client, "g1", now.Add(-time.Minute), map[string]any{"jid": "120@g.us", "type": "image", "text": nil, "fileName": "f.png"})

	client.GetJSON("/api/v1/whatsapp/chats?page_limit=2").AssertOK().
		AssertJSONPath("data.0.jid", "120@g.us").
		AssertJSONPath("data.0.is_group", true).
		AssertJSONPath("data.0.last_message.type", "image").
		AssertJSONPath("data.0.last_message.file_name", "f.png").
		AssertJSONPath("data.1.jid", "2@s.whatsapp.net").
		AssertJSONPath("data.1.last_message.from_me", true).
		AssertJSONPath("data.1.last_message.status", "sent").
		AssertJSONPath("pagination.total", 3).
		AssertJSONPath("pagination.last_page", 2)

	client.GetJSON("/api/v1/whatsapp/chats?search=ani").AssertOK().
		AssertJSONPath("pagination.total", 1).
		AssertJSONPath("data.0.name", "Ani").
		AssertJSONPath("data.0.unread_count", 1)
}

func TestMessagesPageBackThroughTheCursor(t *testing.T) {
	client := tests.SuperAdmin(t)
	now := time.Now().Truncate(time.Second)

	for i := 1; i <= 5; i++ {
		upsert(client, fmt.Sprintf("m%d", i), now.Add(time.Duration(i-10)*time.Minute), nil)
	}
	upsert(client, "other", now, map[string]any{"jid": "999@s.whatsapp.net"})

	path := "/api/v1/whatsapp/chats/" + jid + "/messages"
	first := client.GetJSON(path+"?limit=2").AssertOK().
		AssertJSONPath("data.0.id", "m5").
		AssertJSONPath("data.0.jid", jid).
		AssertJSONPath("data.0.text", "halo m5").
		AssertJSONPath("data.1.id", "m4")

	type pageOf struct {
		NextBefore string `json:"next_before"`
	}
	page := first.JSON[pageOf]()
	if page.NextBefore == "" {
		t.Fatal("next_before missing")
	}

	second := client.GetJSON(path+"?limit=2&before="+page.NextBefore).AssertOK().
		AssertJSONPath("data.0.id", "m3").AssertJSONPath("data.1.id", "m2")
	if page = second.JSON[pageOf](); page.NextBefore == "" {
		t.Fatal("second next_before missing")
	}

	client.GetJSON(path+"?limit=2&before="+page.NextBefore).AssertOK().
		AssertJSONPath("data.0.id", "m1").AssertJSONPath("next_before", nil)

	client.GetJSON(path + "?before=garbage").AssertStatus(http.StatusUnprocessableEntity)
}

func TestChatsNeedTheReadPermission(t *testing.T) {
	client := tests.WithPermissions(t, "whatsapp send")

	client.GetJSON("/api/v1/whatsapp/chats").AssertStatus(http.StatusForbidden)
	client.GetJSON("/api/v1/whatsapp/chats/628@s.whatsapp.net/messages").AssertStatus(http.StatusForbidden)
}

func TestDashboardCountsMessagesPerUTCDay(t *testing.T) {
	client := tests.SuperAdmin(t)
	now := time.Now().UTC()

	upsert(client, "in1", now, nil)
	upsert(client, "in2", now, nil)
	upsert(client, "out1", now, map[string]any{"fromMe": true, "status": "failed"})
	upsert(client, "old", now.AddDate(0, 0, -3), map[string]any{"fromMe": true})
	upsert(client, "ancient", now.AddDate(0, 0, -30), nil)

	today, threeDaysAgo := now.Format(time.DateOnly), now.AddDate(0, 0, -3).Format(time.DateOnly)
	client.GetJSON("/api/v1/dashboard").AssertOK().
		AssertJSONPath("data.whatsapp.messages_total", 5).
		AssertJSONPath("data.whatsapp.messages_today", 3).
		AssertJSONPath("data.whatsapp.incoming_today", 2).
		AssertJSONPath("data.whatsapp.outgoing_today", 1).
		AssertJSONPath("data.whatsapp.failed_total", 1).
		AssertJSONPath("data.whatsapp.messages_per_day.13.date", today).
		AssertJSONPath("data.whatsapp.messages_per_day.13.incoming", 2).
		AssertJSONPath("data.whatsapp.messages_per_day.13.failed", 1).
		AssertJSONPath("data.whatsapp.messages_per_day.10.date", threeDaysAgo).
		AssertJSONPath("data.whatsapp.messages_per_day.10.outgoing", 1).
		AssertJSONPath("data.whatsapp.messages_per_day.0.incoming", 0)
}
