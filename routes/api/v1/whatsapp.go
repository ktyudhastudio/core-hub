package v1

import (
	"go.laravel.com/routing"

	"app/handlers/api/v1/whatsapp/broadcasts"
	"app/handlers/api/v1/whatsapp/devices"
	"app/handlers/api/v1/whatsapp/gateway"
	"app/handlers/api/v1/whatsapp/media"
	"app/handlers/api/v1/whatsapp/messages"
	"app/handlers/api/v1/whatsapp/status"
)

// passthrough is every WhatsApp provider feature that needs no code of its own: the call goes to the
// provider unchanged. Public paths are under /whatsapp; the provider's path differs only where noted.
var passthrough = []struct{ method, path, provider, permission string }{
	{"POST", "/messages/delete", "/messages/delete", "whatsapp send"},
	{"POST", "/messages/edit", "/messages/edit", "whatsapp send"},
	{"POST", "/messages/poll", "/messages/poll", "whatsapp send"},
	{"POST", "/media/image", "/media/image", "whatsapp send"},
	{"POST", "/media/video", "/media/video", "whatsapp send"},
	{"POST", "/media/audio", "/media/audio", "whatsapp send"},
	{"POST", "/media/document", "/media/document", "whatsapp send"},
	{"POST", "/media/sticker", "/media/sticker", "whatsapp send"},
	{"POST", "/social/react", "/social/react", "whatsapp send"},
	{"POST", "/social/react/remove", "/social/react/remove", "whatsapp send"},
	{"POST", "/social/location", "/social/location", "whatsapp send"},
	{"POST", "/social/contact", "/social/contact", "whatsapp send"},
	{"POST", "/social/group-invite", "/social/group-invite", "whatsapp send"},
	{"POST", "/social/pin", "/social/pin", "whatsapp send"},
	{"POST", "/social/unpin", "/social/unpin", "whatsapp send"},
	{"POST", "/chat/read", "/chat/read", "whatsapp-chats manage"},
	{"POST", "/chat/archive", "/chat/archive", "whatsapp-chats manage"},
	{"POST", "/chat/mute", "/chat/mute", "whatsapp-chats manage"},
	{"POST", "/chat/pin", "/chat/pin", "whatsapp-chats manage"},
	{"POST", "/chat/delete", "/chat/delete", "whatsapp-chats manage"},
	{"POST", "/chat/presence", "/chat/presence", "whatsapp-chats manage"},
	{"POST", "/chat/presence/subscribe", "/chat/presence/subscribe", "whatsapp-chats manage"},
	{"GET", "/groups", "/groups", "whatsapp-groups read"},
	{"POST", "/groups", "/groups", "whatsapp-groups manage"},
	{"POST", "/groups/join", "/groups/join", "whatsapp-groups manage"},
	{"GET", "/group-invites/{code}", "/groups/invite-info/{code}", "whatsapp-groups read"},
	{"GET", "/groups/{jid}", "/groups/{jid}", "whatsapp-groups read"},
	{"POST", "/groups/{jid}/participants", "/groups/{jid}/participants", "whatsapp-groups manage"},
	{"PATCH", "/groups/{jid}/subject", "/groups/{jid}/subject", "whatsapp-groups manage"},
	{"PATCH", "/groups/{jid}/description", "/groups/{jid}/description", "whatsapp-groups manage"},
	{"PATCH", "/groups/{jid}/setting", "/groups/{jid}/setting", "whatsapp-groups manage"},
	{"PATCH", "/groups/{jid}/member-add-mode", "/groups/{jid}/member-add-mode", "whatsapp-groups manage"},
	{"PATCH", "/groups/{jid}/ephemeral", "/groups/{jid}/ephemeral", "whatsapp-groups manage"},
	{"POST", "/groups/{jid}/leave", "/groups/{jid}/leave", "whatsapp-groups manage"},
	{"GET", "/groups/{jid}/invite-link", "/groups/{jid}/invite-link", "whatsapp-groups read"},
	{"POST", "/groups/{jid}/invite-link/revoke", "/groups/{jid}/invite-link/revoke", "whatsapp-groups manage"},
	{"GET", "/groups/{jid}/join-requests", "/groups/{jid}/join-requests", "whatsapp-groups read"},
	{"POST", "/groups/{jid}/join-requests", "/groups/{jid}/join-requests", "whatsapp-groups manage"},
	{"POST", "/privacy/block", "/privacy/block", "whatsapp-privacy manage"},
	{"POST", "/privacy/unblock", "/privacy/unblock", "whatsapp-privacy manage"},
	{"GET", "/privacy/settings", "/privacy/settings", "whatsapp-privacy read"},
	{"GET", "/privacy/blocklist", "/privacy/blocklist", "whatsapp-privacy read"},
	{"PATCH", "/privacy/last-seen", "/privacy/last-seen", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/online", "/privacy/online", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/profile-picture", "/privacy/profile-picture", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/status", "/privacy/status", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/read-receipts", "/privacy/read-receipts", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/groups-add", "/privacy/groups-add", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/calls", "/privacy/calls", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/messages", "/privacy/messages", "whatsapp-privacy manage"},
	{"PATCH", "/privacy/disappearing-mode", "/privacy/disappearing-mode", "whatsapp-privacy manage"},
	{"POST", "/status-updates", "/broadcast/status", "whatsapp broadcast"},
	{"POST", "/broadcast-lists/send", "/broadcast/list/send", "whatsapp broadcast"},
	{"DELETE", "/broadcast-lists/{jid}", "/broadcast/list/{jid}", "whatsapp broadcast"},
	{"POST", "/calls/reject", "/calls/reject", "whatsapp-calls manage"},
	{"GET", "/connection", "/connection", "whatsapp-connection manage"},
	{"POST", "/connection/pairing-code", "/connection/pairing-code", "whatsapp-connection manage"},
	{"POST", "/connection/logout", "/connection/logout", "whatsapp-connection manage"},
	{"POST", "/connection/reconnect", "/connection/reconnect", "whatsapp-connection manage"},
}

func whatsapp(route *routing.Router) {
	route = route.Where("device", routing.UUID)
	route.Prefix("/whatsapp").Name("whatsapp.").Resource("devices", devices.Resource)

	// Every feature acts as the device in the path; the paths without one act as the default device.
	whatsappFeatures(route, "/whatsapp")
	whatsappFeatures(route, "/whatsapp/devices/{device}")
}

func whatsappFeatures(route *routing.Router, prefix string) {
	route.Post(prefix+"/messages", messages.Store)
	route.Post(prefix+"/broadcasts", broadcasts.Store)
	route.Post(prefix+"/media", media.Store)
	route.Get(prefix+"/status", status.Index)

	for _, p := range passthrough {
		handler := gateway.Forward(p.method, p.provider, p.permission)
		path := prefix + p.path

		switch p.method {
		case "GET":
			route.Get(path, handler)
		case "POST":
			route.Post(path, handler)
		case "PATCH":
			route.Patch(path, handler)
		case "DELETE":
			route.Delete(path, handler)
		}
	}
}
