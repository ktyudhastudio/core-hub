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

func TestBroadcastSendsToEveryRecipientOnce(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/broadcasts", map[string]any{"recipients": []string{}, "message": "x"}).
		AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON("/api/v1/whatsapp/broadcasts", map[string]any{"recipients": []string{"0812", "0813", "0812"}, "message": "promo"}).
		AssertStatus(http.StatusAccepted).
		AssertJSONPath("data.total", 2).
		AssertJSONPathWhere("data.batch_id", func(v string) bool { return v != "" })

	if len(provider.texts) != 2 || provider.texts[0] != "0812:promo" || provider.texts[1] != "0813:promo" {
		t.Fatalf("sent = %v", provider.texts)
	}
}

func TestABroadcastKeepsGoingWhenARecipientFails(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{failed: whatsapp.ErrUnavailable}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/broadcasts", map[string]any{"recipients": []string{"0812", "0813"}, "message": "promo"}).
		AssertStatus(http.StatusAccepted)

	if len(provider.texts) != 2 {
		t.Fatalf("sent = %v", provider.texts)
	}
}

func TestDashboardCountsTheApp(t *testing.T) {
	client := tests.SuperAdmin(t)
	usecases.From(client.Context()).WhatsApp = whatsapp.New(&fakeProvider{}, 0)

	client.GetJSON("/api/v1/dashboard").AssertOK().
		AssertJSONPath("data.totals.users", 1).
		AssertJSONPath("data.whatsapp.connected", true)
}
