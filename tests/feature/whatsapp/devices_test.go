package whatsapp_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
	"app/usecases"
	"app/usecases/whatsapp"
	"app/usecases/whatsappdevices"
)

const internalToken = "rahasia-internal"

type fakeManager struct {
	syncs   int
	removed []uuid.UUID
	failed  error
}

func (f *fakeManager) SyncDevices(context.Context) error {
	f.syncs++
	return f.failed
}

func (f *fakeManager) RemoveDevice(_ context.Context, device uuid.UUID) error {
	f.removed = append(f.removed, device)
	return f.failed
}

func manage(client *laraveltest.Client, provider *fakeManager) {
	usecases.From(client.Context()).WhatsAppDevices = whatsappdevices.New(provider, internalToken)
}

func defaultDevice(t *testing.T, client *laraveltest.Client) models.WhatsAppDevice {
	t.Helper()

	device, err := model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return device
}

func addDevice(t *testing.T, client *laraveltest.Client, name string) models.WhatsAppDevice {
	t.Helper()

	device := models.WhatsAppDevice{Name: name, Enabled: true}
	if err := model.Create(client.Context(), &device); err != nil {
		t.Fatal(err)
	}

	return device
}

func TestADeviceIsAddedAndTheProviderIsTold(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeManager{}
	manage(client, provider)

	client.PostJSON("/api/v1/whatsapp/devices", map[string]string{}).AssertStatus(http.StatusUnprocessableEntity)
	client.PostJSON("/api/v1/whatsapp/devices", map[string]string{"name": "CS 2"}).AssertStatus(http.StatusCreated).
		AssertJSONPath("data.name", "CS 2").
		AssertJSONPath("data.status", "close").
		AssertJSONPath("data.enabled", true).
		AssertJSONPath("data.is_default", false)

	if provider.syncs != 1 {
		t.Fatalf("syncs = %d", provider.syncs)
	}
	client.GetJSON("/api/v1/whatsapp/devices").AssertOK().AssertJSONPath("pagination.total", 2)
}

func TestADeviceIsAddedWhileTheProviderIsDown(t *testing.T) {
	client := tests.SuperAdmin(t)
	manage(client, &fakeManager{failed: whatsapp.ErrUnavailable})

	client.PostJSON("/api/v1/whatsapp/devices", map[string]string{"name": "CS 2"}).AssertStatus(http.StatusCreated)
}

func TestAnotherDeviceTakesTheDefaultOver(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeManager{}
	manage(client, provider)
	old, device := defaultDevice(t, client), addDevice(t, client, "CS 2")

	client.PatchJSON("/api/v1/whatsapp/devices/"+device.ID.String(), map[string]any{"is_default": true, "enabled": false}).
		AssertOK().
		AssertJSONPath("data.name", "CS 2").
		AssertJSONPath("data.is_default", true).
		AssertJSONPath("data.enabled", false)

	client.AssertDatabaseHas("whatsapp_devices", db.Values{"id": old.ID, "is_default": false})
	if provider.syncs != 1 {
		t.Fatalf("syncs = %d", provider.syncs)
	}
}

func TestADeviceIsUnlinkedBeforeItIsDeleted(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeManager{failed: whatsapp.ErrUnavailable}
	manage(client, provider)
	device := addDevice(t, client, "CS 2")
	path := "/api/v1/whatsapp/devices/" + device.ID.String()

	client.Delete(path).AssertStatus(http.StatusBadGateway)
	client.AssertDatabaseHas("whatsapp_devices", db.Values{"id": device.ID})

	provider.failed = nil
	client.Delete(path).AssertOK()
	client.AssertDatabaseMissing("whatsapp_devices", db.Values{"id": device.ID})
	if len(provider.removed) != 2 || provider.removed[1] != device.ID {
		t.Fatalf("removed = %v", provider.removed)
	}
}

func TestDevicesNeedPermission(t *testing.T) {
	client := tests.WithPermissions(t, "whatsapp-devices read")
	manage(client, &fakeManager{})

	client.GetJSON("/api/v1/whatsapp/devices").AssertOK()
	client.PostJSON("/api/v1/whatsapp/devices", map[string]string{"name": "x"}).AssertStatus(http.StatusForbidden)
}

func TestFeaturesActAsTheDeviceInThePathOrTheDefault(t *testing.T) {
	client := tests.SuperAdmin(t)
	provider := &fakeProvider{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(provider, 0)
	first, second := defaultDevice(t, client), addDevice(t, client, "CS 2")
	body := map[string]string{"to": "0812", "message": "halo"}
	scoped := "/api/v1/whatsapp/devices/" + second.ID.String()

	client.PostJSON("/api/v1/whatsapp/messages", body).AssertOK()
	client.PostJSON(scoped+"/messages", body).AssertOK()
	client.PostJSON(scoped+"/broadcasts", map[string]any{"recipients": []string{"0812"}, "message": "promo"}).AssertStatus(http.StatusAccepted)
	client.GetJSON(scoped + "/groups/1@g.us").AssertOK()
	client.PostJSON("/api/v1/whatsapp/devices/"+uuid.New().String()+"/messages", body).AssertNotFound()

	if fmt.Sprint(provider.devices) != fmt.Sprint([]uuid.UUID{first.ID, second.ID, second.ID}) {
		t.Fatalf("sent as %v", provider.devices)
	}
	if got := provider.forwards[0]; got.Device != second.ID || got.Path != "/groups/1@g.us" {
		t.Fatalf("forwarded = %+v", got)
	}
}

func TestWithoutADefaultDeviceACallMustNameOne(t *testing.T) {
	client := tests.SuperAdmin(t)
	if _, err := model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812", "message": "halo"}).
		AssertStatus(http.StatusUnprocessableEntity)
}

// asOwner calls the internal API as one provider process.
func asOwner(client *laraveltest.Client, owner string, seq int) *laraveltest.Client {
	return client.WithToken(internalToken).WithHeader("X-Lease-Owner", owner).WithHeader("X-Write-Seq", fmt.Sprint(seq))
}

func internalSetup(t *testing.T) (*laraveltest.Client, models.WhatsAppDevice, string) {
	client := tests.New(t)
	manage(client, &fakeManager{})
	device := defaultDevice(t, client)

	return client, device, "/api/internal/whatsapp/devices/" + device.ID.String()
}

func TestTheInternalAPINeedsItsToken(t *testing.T) {
	client, _, path := internalSetup(t)

	client.GetJSON("/api/internal/whatsapp/devices").AssertUnauthorized()
	client.WithToken("salah").WithHeader("X-Lease-Owner", "bot-a").GetJSON(path + "/creds").AssertUnauthorized()

	usecases.From(client.Context()).WhatsAppDevices = whatsappdevices.New(&fakeManager{}, "")
	client.WithToken("").GetJSON("/api/internal/whatsapp/devices").AssertStatus(http.StatusServiceUnavailable)
}

func TestTheLoginIsStoredEncryptedAndReadBack(t *testing.T) {
	client, device, path := internalSetup(t)
	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()

	asOwner(client, "bot-a", 0).GetJSON(path+"/creds").AssertOK().AssertJSONPath("data.creds", nil)
	asOwner(client, "bot-a", 1).PutJSON(path+"/creds", map[string]string{"creds": `{"noiseKey":"abc"}`}).AssertOK()
	asOwner(client, "bot-a", 2).PutJSON(path+"/keys", map[string]any{
		"set": map[string]any{"session": map[string]string{"628.0": "s1", "629:1.0": "s2"}, "pre-key": map[string]string{"1": "p1"}},
	}).AssertOK()
	asOwner(client, "bot-a", 3).PutJSON(path+"/keys", map[string]any{
		"set":    map[string]any{"session": map[string]string{"628.0": "s1-baru"}},
		"delete": map[string]any{"pre-key": []string{"1"}},
	}).AssertOK()

	asOwner(client, "bot-a", 0).GetJSON(path+"/creds").AssertJSONPath("data.creds", `{"noiseKey":"abc"}`)
	response := asOwner(client, "bot-a", 0).PostJSON(path+"/keys/lookup", map[string]any{"type": "session", "ids": []string{"628.0", "629:1.0", "x"}}).AssertOK()
	if body := response.Body; !strings.Contains(body, `"628.0":"s1-baru"`) || !strings.Contains(body, `"629:1.0":"s2"`) || strings.Contains(body, `"x"`) {
		t.Fatalf("keys = %s", body)
	}
	client.AssertDatabaseMissing("whatsapp_auth_keys", db.Values{"device_id": device.ID, "type": "pre-key"})
	client.AssertDatabaseMissing("whatsapp_auth_keys", db.Values{"value": "s2"})

	asOwner(client, "bot-a", 4).DeleteJSON(path + "/login").AssertOK()
	asOwner(client, "bot-a", 0).GetJSON(path+"/creds").AssertJSONPath("data.creds", nil)
	client.AssertDatabaseCount("whatsapp_auth_keys", 0)
}

func TestLinkingWritesManyKeysAtOnce(t *testing.T) {
	client, _, path := internalSetup(t)
	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()

	keys := map[string]string{}
	for i := range 2500 {
		keys[fmt.Sprint(i)] = strings.Repeat("k", 200)
	}
	asOwner(client, "bot-a", 1).PutJSON(path+"/keys", map[string]any{"set": map[string]any{"pre-key": keys}}).AssertOK()
	client.AssertDatabaseCount("whatsapp_auth_keys", 2500)
}

func TestOnlyTheLeaseOwnerTouchesTheLogin(t *testing.T) {
	client, _, path := internalSetup(t)
	creds := map[string]string{"creds": "a"}
	asOwner(client, "bot-a", 1).PutJSON(path+"/creds", creds).AssertStatus(http.StatusConflict)

	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()
	asOwner(client, "bot-b", 0).PutJSON(path+"/lease", nil).AssertStatus(http.StatusConflict)
	asOwner(client, "bot-b", 1).PutJSON(path+"/creds", creds).AssertStatus(http.StatusConflict)
	asOwner(client, "bot-b", 0).GetJSON(path + "/creds").AssertStatus(http.StatusConflict)

	if _, err := model.Query[models.WhatsAppDevice]().Where("is_default", "=", true).
		Update(client.Context(), db.Values{"lease_expires_at": time.Now().UTC().Add(-time.Second)}); err != nil {
		t.Fatal(err)
	}
	asOwner(client, "bot-b", 0).PutJSON(path+"/lease", nil).AssertOK()
	asOwner(client, "bot-a", 9).PutJSON(path+"/creds", creds).AssertStatus(http.StatusConflict)
	asOwner(client, "bot-b", 1).PutJSON(path+"/creds", creds).AssertOK()

	asOwner(client, "bot-b", 0).DeleteJSON(path + "/lease").AssertOK()
	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()
}

func TestADelayedOlderWriteDoesNotReplaceANewerOne(t *testing.T) {
	client, _, path := internalSetup(t)
	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()

	asOwner(client, "bot-a", 6).PutJSON(path+"/creds", map[string]string{"creds": "baru"}).AssertOK()
	asOwner(client, "bot-a", 5).PutJSON(path+"/creds", map[string]string{"creds": "lama"}).AssertOK()

	asOwner(client, "bot-a", 0).GetJSON(path+"/creds").AssertJSONPath("data.creds", "baru")
}

func TestStatusIsReportedAndClosesWithTheLease(t *testing.T) {
	client, device, path := internalSetup(t)
	asOwner(client, "bot-a", 0).PutJSON(path+"/lease", nil).AssertOK()

	asOwner(client, "bot-a", 1).PutJSON(path+"/status", map[string]any{"status": "ngawur"}).AssertStatus(http.StatusUnprocessableEntity)
	asOwner(client, "bot-a", 1).PutJSON(path+"/status", map[string]any{"status": "open", "jid": "628@s.whatsapp.net"}).AssertOK()
	client.AssertDatabaseHas("whatsapp_devices", db.Values{"id": device.ID, "status": "open", "jid": "628@s.whatsapp.net"})

	asOwner(client, "bot-a", 0).DeleteJSON(path + "/lease").AssertOK()
	client.AssertDatabaseHas("whatsapp_devices", db.Values{"id": device.ID, "status": "close"})
}

func TestTheProviderListsOnlyEnabledDevices(t *testing.T) {
	client, _, _ := internalSetup(t)
	off := addDevice(t, client, "Mati")
	if err := model.Update(client.Context(), &off, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}

	client.WithToken(internalToken).GetJSON("/api/internal/whatsapp/devices").AssertOK().
		AssertJSONPath("data.0.name", "Utama").
		AssertJSONPathWhere("data", func(v []any) bool { return len(v) == 1 })
}
