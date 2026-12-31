// Package dashboard shapes the dashboard for JSON.
package dashboard

import (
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
		Connected *bool `json:"connected"`
	} `json:"whatsapp"`
}

// New reports the WhatsApp provider as connected, not connected, or nil when it could not be asked.
func New(totals dashboard.Totals, connected *bool) Dashboard {
	var d Dashboard
	d.Totals.Users, d.Totals.Roles, d.Totals.Permissions, d.Totals.APIKeysActive =
		totals.Users, totals.Roles, totals.Permissions, totals.APIKeysActive
	d.WhatsApp.Connected = connected

	return d
}
