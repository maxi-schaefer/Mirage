package event

import "log/slog"

type LogSink struct{}

func (LogSink) Handle(e Event) {
	args := []any{
		"session_id", e.SessionID,
		"protocol", e.Protocol,
		"type", e.Type,
		"user", e.User,
		"remote_ip", e.RemoteIP,
		"input", e.Input,
		"response", e.Response,
	}
	for k, v := range e.Metadata {
		args = append(args, k, v)
	}
	slog.Info("event", args...)
}
