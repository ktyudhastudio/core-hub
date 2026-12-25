package feature_test

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/usecases"
	"app/usecases/whatsapp"
)

type login struct{ token, refresh string }

type outbox struct{ messages []string }

func (o *outbox) SendText(_ context.Context, to, text string) error {
	o.messages = append(o.messages, to+":"+text)
	return nil
}
func (o *outbox) SendMedia(context.Context, whatsapp.Media) error { return nil }
func (o *outbox) ListChats(context.Context, string, int, int) (whatsapp.Chats, error) {
	return whatsapp.Chats{}, nil
}

func (o *outbox) ListMessages(context.Context, string, int, string) (whatsapp.ChatMessages, error) {
	return whatsapp.ChatMessages{}, nil
}

func (o *outbox) Forward(context.Context, whatsapp.Request) (whatsapp.Reply, error) {
	return whatsapp.Reply{}, nil
}

func (o *outbox) Status(context.Context) (whatsapp.Status, error) {
	return whatsapp.Status{Connected: true}, nil
}

var sixDigits = regexp.MustCompile(`\d{6}`)

func (o *outbox) lastCode(t *testing.T) string {
	t.Helper()

	if len(o.messages) == 0 {
		t.Fatal("no whatsapp message was sent")
	}

	_, text, _ := strings.Cut(o.messages[len(o.messages)-1], ":")

	return sixDigits.FindString(text)
}

func newClient(t *testing.T) (*laraveltest.Client, *outbox) {
	client := tests.New(t)
	sent := &outbox{}
	usecases.From(client.Context()).WhatsApp = whatsapp.New(sent, 0)

	return client, sent
}

func logIn(t *testing.T, client *laraveltest.Client, sent *outbox, user models.User) login {
	t.Helper()

	var tokens login
	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": *user.Whatsapp}).AssertOK()
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"whatsapp": *user.Whatsapp, "one_time_password": sent.lastCode(t)}).
		AssertOK().
		AssertJSONPathWhere("data.token", func(value string) bool { tokens.token = value; return value != "" }).
		AssertJSONPathWhere("data.refresh_token", func(value string) bool { tokens.refresh = value; return value != "" })

	return tokens
}

func newUser(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.Whatsapp("628111222333")))
}

func TestUsersCanLogInWithAOneTimePassword(t *testing.T) {
	client, sent := newClient(t)
	user := newUser(client)

	client.GetJSON("/api/v1/users").AssertStatus(http.StatusUnauthorized)
	client.WithToken("bukan-jwt").GetJSON("/api/v1/users").AssertStatus(http.StatusUnauthorized)

	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": "0811-1222-333"}).AssertOK()
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"whatsapp": *user.Whatsapp, "one_time_password": "000000"}).
		AssertStatus(http.StatusUnprocessableEntity)

	tokens := logIn(t, client, sent, user)

	client.WithToken(tokens.token).GetJSON("/api/v1/auth/me").AssertOK()
	client.WithToken(tokens.token).PostJSON("/api/v1/auth/logout", nil).AssertOK()
	client.WithToken(tokens.token).GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
}

func TestAnUnknownNumberGetsTheSameAnswerAndNoMessage(t *testing.T) {
	client, sent := newClient(t)

	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": "0899-0000-111"}).AssertOK()

	if len(sent.messages) != 0 {
		t.Fatalf("sent = %v", sent.messages)
	}
}

func TestACodeWorksOnlyOnce(t *testing.T) {
	client, sent := newClient(t)
	user := newUser(client)

	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": *user.Whatsapp}).AssertOK()
	credentials := map[string]string{"whatsapp": *user.Whatsapp, "one_time_password": sent.lastCode(t)}

	client.PostJSON("/api/v1/auth/otp/verify", credentials).AssertOK()
	client.PostJSON("/api/v1/auth/otp/verify", credentials).AssertStatus(http.StatusUnprocessableEntity)
}

func TestTwoDevicesCanLogInAtTheSameTime(t *testing.T) {
	client, sent := newClient(t)
	user := newUser(client)

	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": *user.Whatsapp}).AssertOK()
	phoneCode := sent.lastCode(t)
	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": *user.Whatsapp}).AssertOK()
	laptopCode := sent.lastCode(t)

	var phone, laptop string
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"whatsapp": *user.Whatsapp, "one_time_password": laptopCode}).
		AssertJSONPathWhere("data.token", func(value string) bool { laptop = value; return value != "" })
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"whatsapp": *user.Whatsapp, "one_time_password": phoneCode}).
		AssertJSONPathWhere("data.token", func(value string) bool { phone = value; return value != "" })

	client.WithToken(phone).PostJSON("/api/v1/auth/logout", nil).AssertOK()

	client.WithToken(phone).GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
	client.WithToken(laptop).GetJSON("/api/v1/auth/me").AssertOK()
}

func TestRefreshTokensRotateTheLogin(t *testing.T) {
	client, sent := newClient(t)
	old := logIn(t, client, sent, newUser(client))

	var renewed string
	client.PostJSON("/api/v1/auth/refresh", map[string]string{"refresh_token": old.refresh}).
		AssertOK().
		AssertJSONPathWhere("data.token", func(value string) bool { renewed = value; return value != "" })

	client.WithToken(old.token).GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
	client.WithToken(renewed).GetJSON("/api/v1/auth/me").AssertOK()
	client.PostJSON("/api/v1/auth/refresh", map[string]string{"refresh_token": old.refresh}).
		AssertStatus(http.StatusUnauthorized)
}

func TestFCMDevicesBelongToTheLatestUser(t *testing.T) {
	client, sent := newClient(t)
	first := newUser(client)
	second := client.Create(factories.User.State(factories.Whatsapp("628444555666")))
	device := map[string]string{"fcm_token": "fcm-abc", "platform": "android", "user_agent": "okhttp", "device_id": "hp-1"}

	one, two := logIn(t, client, sent, first), logIn(t, client, sent, second)

	client.WithToken(one.token).PostJSON("/api/v1/auth/fcm/callback", map[string]string{"fcm_token": "x"}).
		AssertStatus(http.StatusUnprocessableEntity)

	client.WithToken(one.token).PostJSON("/api/v1/auth/fcm/callback", device).AssertOK()
	client.AssertDatabaseHas("auth_fcm_tokens", db.Values{"user_id": first.ID, "device_id": "hp-1", "status": "active"})

	client.WithToken(two.token).PostJSON("/api/v1/auth/fcm/callback", device).AssertOK()
	client.AssertDatabaseHas("auth_fcm_tokens", db.Values{"user_id": first.ID, "status": "inactive"})
	client.AssertDatabaseHas("auth_fcm_tokens", db.Values{"user_id": second.ID, "status": "active"})

	client.WithToken(two.token).PostJSON("/api/v1/auth/logout", map[string]string{"device_id": "hp-1"}).AssertOK()
	client.AssertDatabaseMissing("auth_fcm_tokens", db.Values{"user_id": second.ID, "status": "active"})
}

func TestVisitorsCanRegisterAndThenLogIn(t *testing.T) {
	client, sent := newClient(t)
	form := map[string]string{"name": "Budi", "email": "Budi@Example.com", "whatsapp": "0812-9999-0000"}

	client.PostJSON("/api/v1/auth/register", map[string]string{"name": "Budi"}).AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON("/api/v1/auth/register", form).AssertStatus(http.StatusCreated)
	client.AssertDatabaseHas("users", db.Values{"email": "budi@example.com", "whatsapp": "6281299990000"})
	client.PostJSON("/api/v1/auth/register", form).AssertStatus(http.StatusUnprocessableEntity)

	client.PostJSON("/api/v1/auth/otp/request", map[string]string{"whatsapp": "6281299990000"}).AssertOK()
	client.PostJSON("/api/v1/auth/otp/verify", map[string]string{"whatsapp": "6281299990000", "one_time_password": sent.lastCode(t)}).
		AssertOK()
}
