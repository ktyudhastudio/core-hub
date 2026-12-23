package feature_test

import (
	"net/http"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanLogInWithABearerToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.GetJSON("/api/v1/users").AssertStatus(http.StatusUnauthorized)

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": user.Email, "password": "salah"}).
		AssertStatus(http.StatusUnprocessableEntity)

	var token string
	client.PostJSON("/api/v1/auth/login", map[string]string{"email": user.Email, "password": "password"}).
		AssertOK().
		AssertJSONPathWhere("data.token", func(value string) bool { token = value; return value != "" })

	client.WithToken(token).GetJSON("/api/v1/auth/me").AssertOK()
	client.WithToken(token).DeleteJSON("/api/v1/auth/logout").AssertStatus(http.StatusNoContent)
	client.WithToken(token).GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
}
