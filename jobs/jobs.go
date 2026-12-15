package jobs

import "app/jobs/whatsapp"

var All = []any{
	whatsapp.SendMessage{},
}
