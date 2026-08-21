package event

import "time"

type Event struct {
	SessionID string
	Timestamp time.Time
	Protocol  string // "ssh" | "http"
	Type      string // e.g. "auth_attempt", "command" (ssh); "request" (http)
	Input     string
	Response  string
	RemoteIP  string
	User      string
	Metadata  map[string]string // protocol-specific extras (path, method, status, headers...)
}

type Sink interface {
	Handle(Event)
}
