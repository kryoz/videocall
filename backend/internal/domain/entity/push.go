package entity

import "time"

type PushSubscription struct {
	Endpoint   string
	Expiration time.Time
	Keys       PushKeys
}

type PushKeys struct {
	P256dh string
	Auth   string
}
