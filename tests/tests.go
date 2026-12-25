package tests

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                 "testing",
			"APP_DEBUG":               "true",
			"BCRYPT_ROUNDS":           "4",
			"BROADCAST_CONNECTION":    "discard",
			"CACHE_STORE":             "memory",
			"FEATURE_STORE":           "memory",
			"INERTIA_SSR":             "false",
			"JWT_SECRET":              "secret-untuk-testing",
			"MAIL_MAILER":             "log",
			"OTEL_SDK_DISABLED":       "true",
			"QUEUE_CONNECTION":        "sync",
			"SEARCH_ENGINE":           "database",
			"SESSION_DRIVER":          "memory",
			"SMS_SENDER":              "log",
			"WHATSAPP_WEBHOOK_SECRET": "rahasia-webhook",
			"WORKFLOW_STORE":          "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

func Authenticated(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := New(t, with...)
	user := client.Create(factories.User)

	return client.ActingAs(&user)
}

// SuperAdmin acts as a user holding the super-admin role, which passes every permission check.
func SuperAdmin(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := New(t, with...)
	user := client.Create(factories.User)
	GrantRole(t, client, &user, models.SuperAdminRole)

	return client.ActingAs(&user)
}

// GrantRole gives the user a role holding exactly the named permissions; the super-admin role holds none.
func GrantRole(t testing.TB, client *laraveltest.Client, user *models.User, roleName string, permissions ...string) {
	t.Helper()

	role, _, err := model.FirstOrCreate[models.Role](client.Context(), db.Values{"name": roleName}, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ids []int64
	for _, name := range permissions {
		permission, _, err := model.FirstOrCreate[models.Permission](client.Context(), db.Values{"name": name}, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, permission.ID)
	}

	if _, err := model.Sync(client.Context(), &role, "permissions", ids); err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(client.Context(), user, "roles", role.ID); err != nil {
		t.Fatal(err)
	}
}

// WithPermissions acts as a user whose only role holds exactly the named permissions.
func WithPermissions(t testing.TB, permissions ...string) *laraveltest.Client {
	client := New(t)
	user := client.Create(factories.User)
	GrantRole(t, client, &user, "tester", permissions...)

	return client.ActingAs(&user)
}
