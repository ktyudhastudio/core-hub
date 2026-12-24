package whatsapp_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
	"app/usecases"
	"app/usecases/whatsapp"
)

// fakeProvider stands in for the WhatsApp provider, so these tests never depend on which one is used.
type fakeProvider struct {
	texts  []string
	media  []whatsapp.Media
	failed error
}

func (f *fakeProvider) SendText(_ context.Context, to, text string) error {
	f.texts = append(f.texts, to+":"+text)
	return f.failed
}

func (f *fakeProvider) SendMedia(_ context.Context, media whatsapp.Media) error {
	f.media = append(f.media, media)
	return f.failed
}

func (f *fakeProvider) Status(context.Context) (whatsapp.Status, error) {
	return whatsapp.Status{Connected: true}, f.failed
}

func TestMessageIsSent(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812-3456", "message": "halo"}).
		AssertStatus(http.StatusOK)

	if len(provider.texts) != 1 || provider.texts[0] != "0812-3456:halo" {
		t.Fatalf("sent = %v", provider.texts)
	}
}

func TestMessageRequiresRecipientAndText(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{}).AssertStatus(http.StatusUnprocessableEntity)

	if len(provider.texts) != 0 {
		t.Fatalf("sent = %v", provider.texts)
	}
}

func TestMediaIsSent(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.Upload("/api/v1/whatsapp/media", url.Values{"to": {"0812-3456"}, "caption": {"foto"}},
		webtest.FakeImage("file", "foto.png", 20, 20)).
		AssertStatus(http.StatusOK)

	if len(provider.media) != 1 || provider.media[0].Name != "foto.png" || provider.media[0].Caption != "foto" {
		t.Fatalf("sent = %+v", provider.media)
	}
}

func TestUnavailableProviderAnswersBadGateway(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{failed: whatsapp.ErrUnavailable}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "halo"}).
		AssertStatus(http.StatusBadGateway)
	client.Get("/api/v1/whatsapp/status").AssertStatus(http.StatusBadGateway)
}

func TestStatusReportsConnection(t *testing.T) {
	client := tests.SuperAdmin(t)
	usecases.From(client.Context()).WhatsApp = whatsapp.New(&fakeProvider{}, 0)

	client.Get("/api/v1/whatsapp/status").AssertStatus(http.StatusOK)
}

func TestWhatsAppRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/whatsapp/status").AssertStatus(http.StatusUnauthorized)
}

func TestSendsAreLoggedIncludingFailures(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "halo"}).AssertOK()
	client.Upload("/api/v1/whatsapp/media", url.Values{"to": {"0813"}, "caption": {"foto"}}, webtest.FakeImage("file", "foto.png", 20, 20)).AssertOK()
	provider.failed = whatsapp.ErrUnavailable
	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "lagi"}).AssertStatus(http.StatusBadGateway)

	client.GetJSON("/api/v1/whatsapp/messages").AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.status", "failed").
		AssertJSONPath("data.1.kind", "media").
		AssertJSONPath("data.1.file_name", "foto.png").
		AssertJSONPath("data.2.body", "halo")
	client.GetJSON("/api/v1/whatsapp/messages?status=failed").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON("/api/v1/whatsapp/messages?to=0813").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON("/api/v1/whatsapp/messages?search=halo").AssertOK().AssertJSONCount("data", 1)
}

func TestChatsGroupMessagesByRecipient(t *testing.T) {
	client := tests.SuperAdmin(t)
	usecases.From(client.Context()).WhatsApp = whatsapp.New(&fakeProvider{}, 0)

	for _, m := range [][2]string{{"0812", "satu"}, {"0813", "dua"}, {"0812", "tiga"}} {
		client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": m[0], "message": m[1]}).AssertOK()
	}

	client.GetJSON("/api/v1/whatsapp/chats").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.to", "0812").
		AssertJSONPath("data.0.messages_count", 2).
		AssertJSONPath("data.0.last_message.body", "tiga").
		AssertJSONPath("data.1.to", "0813")
	client.GetJSON("/api/v1/whatsapp/chats?search=dua").AssertOK().AssertJSONCount("data", 1)
}

func TestBroadcastSendsToEveryRecipientOnce(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/broadcasts", map[string]any{"recipients": []string{}, "message": "x"}).
		AssertStatus(http.StatusUnprocessableEntity)

	var batch string
	client.PostJSON("/api/v1/whatsapp/broadcasts", map[string]any{"recipients": []string{"0812", "0813", "0812"}, "message": "promo"}).
		AssertStatus(http.StatusAccepted).
		AssertJSONPath("data.total", 2).
		AssertJSONPathWhere("data.batch_id", func(v string) bool { batch = v; return v != "" })

	if len(provider.texts) != 2 {
		t.Fatalf("sent = %v", provider.texts)
	}

	client.GetJSON("/api/v1/whatsapp/broadcasts/"+batch).AssertOK().
		AssertJSONPath("data.total", 2).
		AssertJSONPath("data.sent", 2).
		AssertJSONPath("data.failed", 0).
		AssertJSONPath("data.pending", 0).
		AssertJSONCount("data.results", 2)
	client.GetJSON("/api/v1/whatsapp/broadcasts/unknown").AssertStatus(http.StatusNotFound)
	client.GetJSON("/api/v1/whatsapp/messages?batch_id="+batch).AssertOK().AssertJSONCount("data", 2)
}

func TestDashboardSummarisesTheLog(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "halo"}).AssertOK()
	provider.failed = whatsapp.ErrUnavailable
	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "gagal"}).AssertStatus(http.StatusBadGateway)

	client.GetJSON("/api/v1/dashboard").AssertOK().
		AssertJSONPath("data.totals.users", 1).
		AssertJSONPath("data.whatsapp.messages_total", 2).
		AssertJSONPath("data.whatsapp.messages_today", 2).
		AssertJSONPath("data.whatsapp.failed_total", 1).
		AssertJSONPath("data.whatsapp.success_rate", 50).
		AssertJSONPath("data.whatsapp.connected", nil).
		AssertJSONCount("data.messages_per_day", 14).
		AssertJSONPath("data.messages_per_day.13.sent", 1).
		AssertJSONPath("data.messages_per_day.13.failed", 1).
		AssertJSONCount("data.recent_messages", 2)
}
