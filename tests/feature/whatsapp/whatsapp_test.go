package whatsapp_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/webtest"

	"app/tests"
	"app/usecases"
	"app/usecases/whatsapp"
)

// fakeProvider stands in for the WhatsApp provider, so these tests never depend on which one is used.
type fakeProvider struct {
	devices  []uuid.UUID
	texts    []string
	media    []whatsapp.Media
	failed   error
	forwards []whatsapp.Request
	reply    whatsapp.Reply
}

func (f *fakeProvider) Forward(_ context.Context, req whatsapp.Request) (whatsapp.Reply, error) {
	f.forwards = append(f.forwards, req)
	return f.reply, f.failed
}

func (f *fakeProvider) SendText(_ context.Context, device uuid.UUID, to, text string) error {
	f.devices = append(f.devices, device)
	f.texts = append(f.texts, to+":"+text)
	return f.failed
}

func (f *fakeProvider) SendMedia(_ context.Context, media whatsapp.Media) error {
	f.media = append(f.media, media)
	return f.failed
}

func (f *fakeProvider) Status(context.Context, uuid.UUID) (whatsapp.Status, error) {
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

func TestGatewayForwardsMethodPathQueryAndBody(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{reply: whatsapp.Reply{
		Data:  json.RawMessage(`{"subject":"Tim","size":3}`),
		Extra: map[string]json.RawMessage{"message": json.RawMessage(`"ok"`)},
	}}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PatchJSON("/api/v1/whatsapp/groups/123@g.us/subject?x=1", map[string]string{"subject": "Tim"}).
		AssertOK().
		AssertJSONPath("status", "success").
		AssertJSONPath("data.subject", "Tim").
		AssertJSONPath("message", "ok")

	if len(provider.forwards) != 1 {
		t.Fatalf("forwards = %v", provider.forwards)
	}
	got := provider.forwards[0]
	if got.Method != "PATCH" || got.Path != "/groups/123@g.us/subject" || got.Query.Get("x") != "1" || string(got.Body) != `{"subject":"Tim"}` {
		t.Fatalf("forwarded = %+v body=%s", got, got.Body)
	}
}

func TestGatewayMapsProviderPathNames(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.Delete("/api/v1/whatsapp/broadcast-lists/123@broadcast").AssertOK()
	client.GetJSON("/api/v1/whatsapp/connection").AssertOK().AssertJSONPath("status", "success")

	if provider.forwards[0].Method != "DELETE" || provider.forwards[0].Path != "/broadcast/list/123@broadcast" || provider.forwards[1].Path != "/connection" {
		t.Fatalf("forwards = %+v", provider.forwards)
	}
}

func TestGatewayAnswers422WithTheProvidersMessage(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{failed: &whatsapp.Rejected{Status: 400, Message: "jid is required"}}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.PostJSON("/api/v1/whatsapp/chat/read", map[string]string{}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("message", "jid is required")
}

func TestGatewayAnswers502WhenTheProviderIsUnavailable(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{failed: fmt.Errorf("%w: down", whatsapp.ErrUnavailable)}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.GetJSON("/api/v1/whatsapp/groups").AssertStatus(http.StatusBadGateway)
}

func TestGatewayDoesNotForwardWithoutPermission(t *testing.T) {
	client := tests.WithPermissions(t, "whatsapp-groups read")
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)

	client.GetJSON("/api/v1/whatsapp/groups").AssertOK()
	client.PostJSON("/api/v1/whatsapp/groups", map[string]string{}).AssertStatus(http.StatusForbidden)

	if len(provider.forwards) != 1 {
		t.Fatalf("forwards = %+v", provider.forwards)
	}
}

var _ = errors.New
