// Package dashboard shapes the dashboard for JSON.
package dashboard

import (
	"app/usecases/chats"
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
		Connected      *bool `json:"connected"`
		MessagesToday  int   `json:"messages_today"`
		MessagesTotal  int   `json:"messages_total"`
		IncomingToday  int   `json:"incoming_today"`
		OutgoingToday  int   `json:"outgoing_today"`
		FailedTotal    int   `json:"failed_total"`
		MessagesPerDay []Day `json:"messages_per_day"`
	} `json:"whatsapp"`
}

type Day struct {
	Date     string `json:"date"`
	Incoming int    `json:"incoming"`
	Outgoing int    `json:"outgoing"`
	Failed   int    `json:"failed"`
}

// New reports the WhatsApp provider as connected, not connected, or nil when it could not be asked.
func New(totals dashboard.Totals, messages chats.Stats, connected *bool) Dashboard {
	var d Dashboard
	d.Totals.Users, d.Totals.Roles, d.Totals.Permissions, d.Totals.APIKeysActive =
		totals.Users, totals.Roles, totals.Permissions, totals.APIKeysActive
	d.WhatsApp.Connected = connected
	d.WhatsApp.MessagesToday, d.WhatsApp.MessagesTotal, d.WhatsApp.IncomingToday, d.WhatsApp.OutgoingToday, d.WhatsApp.FailedTotal =
		messages.Today, messages.Total, messages.IncomingToday, messages.OutgoingToday, messages.FailedTotal
	d.WhatsApp.MessagesPerDay = make([]Day, len(messages.PerDay))
	for i, day := range messages.PerDay {
		d.WhatsApp.MessagesPerDay[i] = Day{Date: day.Date, Incoming: day.Incoming, Outgoing: day.Outgoing, Failed: day.Failed}
	}

	return d
}
