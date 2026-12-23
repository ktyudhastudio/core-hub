// Package fcm holds the Firebase Cloud Messaging device use cases, one action per file.
package fcm

import fcmrepo "app/repositories/auth/fcm"

type Usecases struct {
	Callback   Callback
	Deactivate Deactivate
}

func New() Usecases {
	repo := fcmrepo.New()

	return Usecases{Callback: Callback{Repo: repo}, Deactivate: Deactivate{Repo: repo}}
}
