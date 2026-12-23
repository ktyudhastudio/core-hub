package feature_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanBeManaged(t *testing.T) {
	client := tests.Authenticated(t)

	payload := map[string]string{"name": "Budi", "email": "budi@example.com", "whatsapp": "0812-3456-7890"}

	var id int64
	client.PostJSON("/api/v1/users", payload).AssertStatus(http.StatusCreated).
		AssertJSONPathWhere("data.id", func(value int64) bool { id = value; return id > 0 })
	client.PostJSON("/api/v1/users", payload).AssertStatus(http.StatusUnprocessableEntity)
	client.GetJSON("/api/v1/users").AssertOK()

	url := "/api/v1/users/" + strconv.FormatInt(id, 10)

	client.GetJSON(url).AssertOK()
	client.PutJSON(url, map[string]string{"name": "Budi S", "email": "budi@example.com", "whatsapp": "0812-3456-7890"}).AssertOK()
	client.DeleteJSON(url).AssertOK().AssertJSONPath("message", "Successfully.")
	client.GetJSON(url).AssertStatus(http.StatusNotFound)
}

func TestUsersArePaginatedByPageLimit(t *testing.T) {
	client := tests.Authenticated(t)
	client.CreateMany(4, factories.User)

	client.GetJSON("/api/v1/users?page_limit=2&page=2").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPathWhere("pagination.current_page", func(page int) bool { return page == 2 }).
		AssertJSONPathWhere("pagination.per_page", func(size int) bool { return size == 2 }).
		AssertJSONPathWhere("pagination.total", func(total int) bool { return total == 5 }).
		AssertJSONPathWhere("pagination.from", func(from int) bool { return from == 3 }).
		AssertJSONPathWhere("pagination.to", func(to int) bool { return to == 4 }).
		AssertJSONPathWhere("pagination.next_page_url", func(link string) bool { return strings.Contains(link, "page_limit=2") })

	client.GetJSON("/api/v1/users?page_limit=500").
		AssertJSONPathWhere("pagination.per_page", func(size int) bool { return size == 100 })
}

func TestUsersCanBeSearchedFilteredAndSorted(t *testing.T) {
	client := tests.Authenticated(t)
	client.Create(factories.User.State(factories.Named("Budi Santoso"), factories.Whatsapp("628111000111")))
	client.Create(factories.User.State(factories.Named("Agus Salim"), factories.Whatsapp("628222000222"), factories.Unverified))

	client.GetJSON("/api/v1/users?search=santoso").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.name", "Budi Santoso")

	client.GetJSON("/api/v1/users?search=628222").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.name", "Agus Salim")

	client.GetJSON("/api/v1/users?verified=false").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.name", "Agus Salim")

	client.GetJSON("/api/v1/users?search=Salim&sort_by=name&order=desc&page_limit=1").AssertOK().
		AssertJSONPathWhere("pagination.per_page", func(size int) bool { return size == 1 })

	client.GetJSON("/api/v1/users?search=%25").AssertOK().AssertJSONCount("data", 0)

	client.GetJSON("/api/v1/users?sort_by=name&order=desc").AssertOK().
		AssertJSONPathWhere("data.0.name", func(name string) bool { return name != "Agus Salim" })
}

func TestUsersLoadTheRelationsThatAreAskedFor(t *testing.T) {
	client, sent := newClient(t)
	user := newUser(client)
	tokens := logIn(t, client, sent, user)
	as := client.WithToken(tokens.token)

	as.PostJSON("/api/v1/auth/fcm/callback", map[string]string{
		"fcm_token": "fcm-abc", "platform": "android", "user_agent": "okhttp", "device_id": "hp-1",
	}).AssertOK()

	url := "/api/v1/users/" + strconv.FormatInt(user.ID, 10)

	as.GetJSON(url).AssertOK().AssertJSONMissingPath("data.sessions").AssertJSONMissingPath("data.devices")

	as.GetJSON(url+"?include=sessions,devices").AssertOK().
		AssertJSONCount("data.sessions", 1).
		AssertJSONCount("data.devices", 1).
		AssertJSONPath("data.devices.0.device_id", "hp-1").
		AssertJSONMissingPath("data.sessions.0.token")

	as.GetJSON("/api/v1/users?include=devices").AssertOK().AssertJSONCount("data.0.devices", 1)

	as.GetJSON(url + "?include=posts").AssertStatus(http.StatusUnprocessableEntity)
}
