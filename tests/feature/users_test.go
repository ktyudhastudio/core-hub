package feature_test

import (
	"net/http"
	"strconv"
	"testing"

	"app/tests"
)

func TestUsersCanBeManaged(t *testing.T) {
	client := tests.Authenticated(t)

	payload := map[string]string{"name": "Budi", "email": "budi@example.com", "password": "rahasia123"}

	client.PostJSON("/api/v1/users", payload).AssertStatus(http.StatusCreated)
	client.PostJSON("/api/v1/users", payload).AssertStatus(http.StatusUnprocessableEntity)
	client.GetJSON("/api/v1/users").AssertOK()

	url := "/api/v1/users/" + strconv.Itoa(1)

	client.GetJSON(url).AssertOK()
	client.PutJSON(url, map[string]string{"name": "Budi S", "email": "budi@example.com"}).AssertOK()
	client.DeleteJSON(url).AssertStatus(http.StatusNoContent)
	client.GetJSON(url).AssertStatus(http.StatusNotFound)
}
