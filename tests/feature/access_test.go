package feature_test

import (
	"net/http"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAccessEndpointsRequirePermission(t *testing.T) {
	client := tests.Authenticated(t)

	client.GetJSON("/api/v1/roles").AssertStatus(http.StatusForbidden)
	client.GetJSON("/api/v1/permissions").AssertStatus(http.StatusForbidden)
}

func TestSuperAdminManagesRolesAndPermissions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	role, _, err := model.FirstOrCreate[models.Role](client.Context(), db.Values{"name": models.SuperAdminRole}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(client.Context(), &admin, "roles", role.ID); err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&admin)

	var permissionID int64
	client.PostJSON("/api/v1/permissions", map[string]string{"name": "posts read"}).AssertStatus(http.StatusCreated).
		AssertJSONPathWhere("data.id", func(id int64) bool { permissionID = id; return id > 0 })
	client.PostJSON("/api/v1/permissions", map[string]string{"name": "posts read"}).AssertStatus(http.StatusUnprocessableEntity)
	client.PostJSON("/api/v1/permissions", map[string]string{"name": "invalid"}).AssertStatus(http.StatusUnprocessableEntity)

	var roleID int64
	client.PostJSON("/api/v1/roles", map[string]string{"name": "editor"}).AssertStatus(http.StatusCreated).
		AssertJSONPathWhere("data.id", func(id int64) bool { roleID = id; return id > 0 })
	client.PostJSON("/api/v1/roles", map[string]string{"name": "editor"}).AssertStatus(http.StatusUnprocessableEntity)

	roleURL := "/api/v1/roles/" + strconv.FormatInt(roleID, 10)

	client.PutJSON(roleURL+"/permissions", map[string]any{"permission_ids": []int64{permissionID}}).AssertOK().
		AssertJSONCount("data.permissions", 1).AssertJSONPath("data.permissions.0.name", "posts read")
	client.PutJSON(roleURL+"/permissions", map[string]any{"permission_ids": []int64{permissionID + 99}}).AssertStatus(http.StatusUnprocessableEntity)
	client.GetJSON("/api/v1/roles").AssertOK()
	client.PutJSON(roleURL, map[string]string{"name": "writer"}).AssertOK().AssertJSONPath("data.name", "writer")

	other := client.Create(factories.User)
	userURL := "/api/v1/users/" + strconv.FormatInt(other.ID, 10)

	client.PutJSON(userURL+"/roles", map[string]any{"role_ids": []int64{roleID}}).AssertOK().
		AssertJSONPath("data.roles.0.name", "writer")
	client.GetJSON(userURL+"?include=roles").AssertOK().AssertJSONCount("data.roles", 1)

	client.DeleteJSON(roleURL).AssertOK()
	client.GetJSON(roleURL).AssertStatus(http.StatusNotFound)
}

func TestRolePermissionsGrantAccess(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	role := client.Create(factories.Role)
	permission, _, err := model.FirstOrCreate[models.Permission](client.Context(), db.Values{"name": "roles manage"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	client = client.ActingAs(&user)

	client.GetJSON("/api/v1/roles").AssertStatus(http.StatusForbidden)

	if _, err := model.Sync(client.Context(), &role, "permissions", []int64{permission.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(client.Context(), &user, "roles", role.ID); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/v1/roles").AssertOK()
	client.GetJSON("/api/v1/permissions").AssertStatus(http.StatusForbidden)
}

func TestEveryEndpointChecksItsPermission(t *testing.T) {
	cases := []struct {
		method, url, permission string
	}{
		{http.MethodGet, "/api/v1/users", "users read"},
		{http.MethodGet, "/api/v1/dashboard", "dashboard read"},
		{http.MethodGet, "/api/v1/whatsapp/status", "whatsapp status"},
		{http.MethodPost, "/api/v1/whatsapp/messages", "whatsapp send"},
		{http.MethodPost, "/api/v1/whatsapp/media", "whatsapp send"},
		{http.MethodPost, "/api/v1/whatsapp/broadcasts", "whatsapp broadcast"},
		{http.MethodPost, "/api/v1/whatsapp/messages/edit", "whatsapp send"},
		{http.MethodPost, "/api/v1/whatsapp/media/sticker", "whatsapp send"},
		{http.MethodPost, "/api/v1/whatsapp/social/react", "whatsapp send"},
		{http.MethodPost, "/api/v1/whatsapp/chat/read", "whatsapp-chats manage"},
		{http.MethodGet, "/api/v1/whatsapp/groups", "whatsapp-groups read"},
		{http.MethodGet, "/api/v1/whatsapp/groups/123@g.us", "whatsapp-groups read"},
		{http.MethodPost, "/api/v1/whatsapp/groups", "whatsapp-groups manage"},
		{http.MethodPatch, "/api/v1/whatsapp/groups/123@g.us/subject", "whatsapp-groups manage"},
		{http.MethodGet, "/api/v1/whatsapp/privacy/settings", "whatsapp-privacy read"},
		{http.MethodPatch, "/api/v1/whatsapp/privacy/last-seen", "whatsapp-privacy manage"},
		{http.MethodPost, "/api/v1/whatsapp/status-updates", "whatsapp broadcast"},
		{http.MethodDelete, "/api/v1/whatsapp/broadcast-lists/123@broadcast", "whatsapp broadcast"},
		{http.MethodPost, "/api/v1/whatsapp/calls/reject", "whatsapp-calls manage"},
		{http.MethodGet, "/api/v1/whatsapp/connection", "whatsapp-connection manage"},
		{http.MethodPost, "/api/v1/whatsapp/connection/logout", "whatsapp-connection manage"},
		{http.MethodGet, "/api/v1/cloudflare-storage/files", "storage-files read"},
		{http.MethodPost, "/api/v1/cloudflare-storage/files", "storage-files upload"},
		{http.MethodGet, "/api/v1/cloudflare-storage/folders", "storage-folders read"},
		{http.MethodPost, "/api/v1/cloudflare-storage/folders", "storage-folders create"},
	}

	for _, c := range cases {
		t.Run(c.method+" "+c.url, func(t *testing.T) {
			call(tests.WithPermissions(t, "roles read"), c.method, c.url).AssertStatus(http.StatusForbidden)
		})
	}
}

func call(client *laraveltest.Client, method, url string) *webtest.Response {
	switch method {
	case http.MethodPost:
		return client.PostJSON(url, map[string]any{})
	case http.MethodPatch:
		return client.PatchJSON(url, map[string]any{})
	case http.MethodDelete:
		return client.Delete(url)
	}

	return client.GetJSON(url)
}

func TestAPermissionOpensItsEndpoint(t *testing.T) {
	client := tests.WithPermissions(t, "users read")

	client.GetJSON("/api/v1/users").AssertOK()
	client.PostJSON("/api/v1/users", map[string]any{}).AssertStatus(http.StatusForbidden)
}

func TestMeListsRolesAndPermissions(t *testing.T) {
	client := tests.WithPermissions(t, "users read", "whatsapp send")
	client.GetJSON("/api/v1/auth/me").AssertOK().
		AssertJSONPath("data.roles.0", "tester").
		AssertJSONCount("data.permissions", 2).
		AssertJSONPath("data.permissions.0", "users read").
		AssertJSONPath("data.is_super_admin", false)

	admin := tests.SuperAdmin(t)
	admin.GetJSON("/api/v1/auth/me").AssertOK().
		AssertJSONPath("data.roles.0", models.SuperAdminRole).
		AssertJSONPath("data.is_super_admin", true)
}

func TestUsersCanEditTheirOwnProfileWithoutAPermission(t *testing.T) {
	client := tests.WithPermissions(t)
	other := client.Create(factories.User.State(factories.Whatsapp("628999888777")))

	client.PutJSON("/api/v1/auth/me", map[string]string{"name": "Budi S", "email": "budi.s@example.com", "whatsapp": "0812-3456-7890"}).AssertOK().
		AssertJSONPath("data.name", "Budi S").
		AssertJSONPath("data.whatsapp", "6281234567890").
		AssertJSONPath("data.roles.0", "tester")
	client.PutJSON("/api/v1/auth/me", map[string]string{"name": "Budi S", "email": other.Email, "whatsapp": *other.Whatsapp}).
		AssertStatus(http.StatusUnprocessableEntity)
}
