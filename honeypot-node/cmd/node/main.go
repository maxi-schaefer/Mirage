package main

import (
	"flag"
	"log/slog"
	"os"

	"honeypot-node/internal/sshhoneypot"
)

func main() {
	var (
		listenAddr = flag.String("listen", ":2222", "address for the fake SSH server to listen on")
		hostname   = flag.String("hostname", "prod-web-01", "fake hostname shown to attackers in shell prompts")
		hostKey    = flag.String("hostkey", "ssh_host_key", "path to persistent SSH host key (created if missing)")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	srv, err := sshhoneypot.New(sshhoneypot.Config{
		ListenAddr:  *listenAddr,
		Hostname:    *hostname,
		HostKeyPath: *hostKey,
		Sink:        sshhoneypot.LogSink{},
	})
	if err != nil {
		slog.Error("failed to create ssh honeypot", "err", err)
		os.Exit(1)
	}

	if err := srv.ListenAndServe(); err != nil {
		slog.Error("ssh honeypot stopped", "err", err)
		os.Exit(1)
	}
}
