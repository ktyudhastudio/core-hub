package whatsapp_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	jobs "app/jobs/whatsapp"
	"app/tests"
	"app/usecases"
	"app/utils/integrations/whatsapp"
)

func TestSendMessageJobCallsTheGateway(t *testing.T) {
	client := tests.New(t)
	gateway := httpclienttest.New(client)
	usecases.From(client.Context()).WhatsApp.Gateway = whatsapp.Client{URL: "https://wa.test", HMACPublicKey: "pub", HMACSecretKey: "secret"}

	client.Attempt(jobs.SendMessage{To: "0812-3456", Message: "halo"}).AssertSucceeded()

	gateway.AssertSentCount(1)
}
