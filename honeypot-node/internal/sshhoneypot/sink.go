package sshhoneypot

import "log/slog"

// LogSink is a minimal EventSink that just logs structured events to stdout.
// This is a stand-in for the future ManagerClient sink that will forward
// events over gRPC/HTTPS to the central Manager.
type LogSink struct{}

func (LogSink) Handle(e Event) {
	slog.Info("event",
		"session_id", e.SessionID,
		"type", e.Type,
		"user", e.User,
		"remote_ip", e.RemoteIP,
		"input", e.Input,
		"response", e.Response,
	)
}
