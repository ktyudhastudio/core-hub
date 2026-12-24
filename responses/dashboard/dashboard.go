// Package dashboard shapes the dashboard for JSON.
package dashboard

import (
	"math"

	"app/responses"
	whatsappresponse "app/responses/whatsapp"
	"app/usecases/dashboard"
)

type Dashboard struct {
	Totals struct {
		Users         int `json:"users"`
		Roles         int `json:"roles"`
		Permissions   int `json:"permissions"`
		APIKeysActive int `json:"api_keys_active"`
	} `json:"totals"`
	WhatsApp struct {
		Connected     *bool   `json:"connected"`
		MessagesTotal int     `json:"messages_total"`
		MessagesToday int     `json:"messages_today"`
		FailedTotal   int     `json:"failed_total"`
		SuccessRate   float64 `json:"success_rate"`
	} `json:"whatsapp"`
	MessagesPerDay []Day                      `json:"messages_per_day"`
	RecentMessages []whatsappresponse.Message `json:"recent_messages"`
}

type Day struct {
	Date   string `json:"date"`
	Sent   int    `json:"sent"`
	Failed int    `json:"failed"`
}

// New reports the WhatsApp provider as connected, not connected, or nil when it could not be asked.
func New(res dashboard.Result, connected *bool) Dashboard {
	var d Dashboard
	d.Totals.Users, d.Totals.Roles, d.Totals.Permissions, d.Totals.APIKeysActive =
		res.Totals.Users, res.Totals.Roles, res.Totals.Permissions, res.Totals.APIKeysActive

	d.WhatsApp.Connected = connected
	d.WhatsApp.MessagesTotal, d.WhatsApp.MessagesToday, d.WhatsApp.FailedTotal =
		res.Messages.Total, res.Messages.Today, res.Messages.Failed
	if done := res.Messages.Sent + res.Messages.Failed; done > 0 {
		d.WhatsApp.SuccessRate = math.Round(float64(res.Messages.Sent)/float64(done)*1000) / 10
	}

	d.MessagesPerDay = responses.Collection(res.PerDay, func(day dashboard.Day) Day {
		return Day{Date: day.Date, Sent: day.Sent, Failed: day.Failed}
	})
	d.RecentMessages = responses.Collection(res.Recent, whatsappresponse.NewMessage)

	return d
}
