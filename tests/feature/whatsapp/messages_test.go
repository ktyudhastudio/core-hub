package whatsapp_test

import (
	"net/http"
	"testing"

	"go.laravel.com/queuetest"

	jobs "app/jobs/whatsapp"
	"app/tests"
)

func TestMessagesAreQueuedForDelivery(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{"to": "0812-3456", "message": "halo"}).
		AssertStatus(http.StatusAccepted)

	queued.AssertPushed(func(job queuetest.Job[jobs.SendMessage]) bool {
		return job.Job.To == "0812-3456" && job.Job.Message == "halo"
	})
}

func TestMessagesRequireRecipientAndText(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.PostJSON("/api/v1/whatsapp/messages", map[string]string{}).AssertStatus(http.StatusUnprocessableEntity)

	queued.AssertNothingPushed()
}
