package whatsapp_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	jobs "app/jobs/whatsapp"
	"app/tests"
	"app/usecases"
	"app/utils/integrations/whatsapp"
)

func TestMediaIsStoredAndQueuedForDelivery(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	queued := queuetest.New(client)

	client.Upload("/api/v1/whatsapp/media", url.Values{"to": {"0812-3456"}, "caption": {"foto"}},
		webtest.FakeImage("file", "foto.png", 20, 20)).
		AssertStatus(http.StatusAccepted)

	queued.AssertPushed(func(job queuetest.Job[jobs.SendMedia]) bool {
		return job.Job.To == "0812-3456" && job.Job.Caption == "foto" && job.Job.Path != ""
	})
}

func TestMediaRequiresRecipientAndFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	queued := queuetest.New(client)

	client.Upload("/api/v1/whatsapp/media", url.Values{}).AssertStatus(http.StatusUnprocessableEntity)

	queued.AssertNothingPushed()
}

func TestSendMediaJobCallsTheGatewayAndRemovesTheFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	gateway := httpclienttest.New(client)
	usecases.From(client.Context()).WhatsApp.Gateway = whatsapp.Client{URL: "https://wa.test", HMACPublicKey: "pub", HMACSecretKey: "secret"}

	if err := storage.Put(client.Context(), "whatsapp/foto.png", []byte("png")); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.SendMedia{To: "0812-3456", Path: "whatsapp/foto.png", Caption: "foto"}).AssertSucceeded()

	gateway.AssertSentCount(1)
	if exists, _ := storage.Exists(client.Context(), "whatsapp/foto.png"); exists {
		t.Fatal("media file was not removed after sending")
	}
}
