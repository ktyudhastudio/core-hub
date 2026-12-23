package feature_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func createKey(t *testing.T, as *laraveltest.Client, label string) (id int64, token string) {
	t.Helper()

	as.PostJSON("/api/v1/auth/api-keys", map[string]any{"label": label}).
		AssertStatus(http.StatusCreated).
		AssertJSONPathWhere("data.id", func(value int64) bool { id = value; return id > 0 }).
		AssertJSONPathWhere("data.token", func(value string) bool { token = value; return value != "" })

	return id, token
}

func TestAPIKeysCanBeManagedByTheirOwner(t *testing.T) {
	client, sent := newClient(t)
	as := client.WithToken(logIn(t, client, sent, newUser(client)).token)

	as.PostJSON("/api/v1/auth/api-keys", map[string]any{}).AssertStatus(http.StatusUnprocessableEntity)
	as.PostJSON("/api/v1/auth/api-keys", map[string]any{"label": "x", "expires_in_days": 5000}).
		AssertStatus(http.StatusUnprocessableEntity)

	id, _ := createKey(t, as, "Integrasi billing")
	url := "/api/v1/auth/api-keys/" + strconv.FormatInt(id, 10)

	as.GetJSON("/api/v1/auth/api-keys").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.label", "Integrasi billing").
		AssertJSONMissingPath("data.0.token")
	as.GetJSON(url).AssertOK().AssertJSONMissingPath("data.token")

	as.PutJSON(url, map[string]string{"label": "Billing v2"}).AssertOK().AssertJSONPath("data.label", "Billing v2")

	as.DeleteJSON(url).AssertOK().AssertJSONPath("message", "Successfully.")
	as.GetJSON(url).AssertStatus(http.StatusNotFound)
	as.GetJSON("/api/v1/auth/api-keys").AssertOK().AssertJSONCount("data", 0)
}

func TestAPIKeyCanBePersistent(t *testing.T) {
	client, sent := newClient(t)
	as := client.WithToken(logIn(t, client, sent, newUser(client)).token)

	as.PostJSON("/api/v1/auth/api-keys", map[string]any{"label": "Permanen", "persistent": true}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("data.persistent", true).
		AssertJSONPath("data.expires_at", nil)
	as.PostJSON("/api/v1/auth/api-keys", map[string]any{"label": "Biasa"}).
		AssertStatus(http.StatusCreated).
		AssertJSONPathWhere("data.token", func(token string) bool {
			client.WithToken(token).GetJSON("/api/v1/users").AssertOK()
			return true
		})
}

func TestAnAPIKeyIsAShortOpaqueSecret(t *testing.T) {
	client, sent := newClient(t)
	as := client.WithToken(logIn(t, client, sent, newUser(client)).token)

	_, key := createKey(t, as, "Integrasi")

	if !strings.HasPrefix(key, "chk_") || len(key) != 44 {
		t.Fatalf("key = %q, want chk_ plus 40 characters", key)
	}
	client.WithToken("chk_" + strings.Repeat("x", 40)).GetJSON("/api/v1/users").AssertStatus(http.StatusUnauthorized)
}

func TestAnAPIKeyOpensResourcesButNotAccountRoutes(t *testing.T) {
	client, sent := newClient(t)
	as := client.WithToken(logIn(t, client, sent, newUser(client)).token)
	id, key := createKey(t, as, "Integrasi")
	withKey := client.WithToken(key)

	withKey.GetJSON("/api/v1/users").AssertOK()
	withKey.GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
	withKey.GetJSON("/api/v1/auth/api-keys").AssertStatus(http.StatusUnauthorized)
	withKey.PostJSON("/api/v1/auth/api-keys", map[string]string{"label": "turunan"}).AssertStatus(http.StatusUnauthorized)

	as.DeleteJSON("/api/v1/auth/api-keys/"+strconv.FormatInt(id, 10)).AssertOK().AssertJSONPath("message", "Successfully.")
	withKey.GetJSON("/api/v1/users").AssertStatus(http.StatusUnauthorized)
}

func TestAnAPIKeyBelongsToOneUser(t *testing.T) {
	client, sent := newClient(t)
	owner := client.WithToken(logIn(t, client, sent, newUser(client)).token)
	other := client.Create(factories.User.State(factories.Whatsapp("628999888777")))
	stranger := client.WithToken(logIn(t, client, sent, other).token)

	id, _ := createKey(t, owner, "Milik pemilik")
	url := "/api/v1/auth/api-keys/" + strconv.FormatInt(id, 10)

	stranger.GetJSON(url).AssertStatus(http.StatusNotFound)
	stranger.PutJSON(url, map[string]string{"label": "curian"}).AssertStatus(http.StatusNotFound)
	stranger.DeleteJSON(url).AssertStatus(http.StatusNotFound)
	stranger.GetJSON("/api/v1/auth/api-keys").AssertOK().AssertJSONCount("data", 0)
}

func TestTokensKnowWhatTheyAreFor(t *testing.T) {
	client, sent := newClient(t)
	user := newUser(client)
	as := client.WithToken(logIn(t, client, sent, user).token)
	createKey(t, as, "Integrasi")

	as.GetJSON("/api/v1/users/"+strconv.FormatInt(user.ID, 10)+"?include=sessions").AssertOK().
		AssertJSONCount("data.sessions", 2).
		AssertJSONFragment(map[string]string{"name": models.UserAccessToken}).
		AssertJSONFragment(map[string]string{"name": models.APIKey})
}
