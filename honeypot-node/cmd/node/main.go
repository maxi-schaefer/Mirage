package main

import (
	"flag"
	"log/slog"
	"os"

	"honeypot-node/internal/event"
	"honeypot-node/internal/httphoneypot"
	"honeypot-node/internal/sshhoneypot"
)

func main() {
	var (
		sshListenAddr  = flag.String("ssh-listen", ":2222", "address for the fake SSH server to listen on")
		sshHostname    = flag.String("ssh-hostname", "prod-web-01", "fake hostname shown to attackers in shell prompts")
		sshHostKey     = flag.String("ssh-hostkey", "ssh_host_key", "path to persistent SSH host key (created if missing)")
		httpListenAddr = flag.String("http-listen", ":8080", "address for the fake HTTP server to listen on")
		httpBanner     = flag.String("http-banner", "nginx/1.18.0 (Ubuntu)", "value for the Server response header")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	sink := event.LogSink{}
	errCh := make(chan error, 2)

	sshSrv, err := sshhoneypot.New(sshhoneypot.Config{
		ListenAddr:  *sshListenAddr,
		Hostname:    *sshHostname,
		HostKeyPath: *sshHostKey,
		Sink:        sink,
	})
	if err != nil {
		slog.Error("failed to create ssh honeypot", "err", err)
		os.Exit(1)
	}
	go func() {
		errCh <- sshSrv.ListenAndServe()
	}()

	httpSrv := httphoneypot.New(httphoneypot.Config{
		ListenAddr:   *httpListenAddr,
		ServerBanner: *httpBanner,
		Sink:         sink,
	})
	go func() {
		errCh <- httpSrv.ListenAndServe()
	}()

	if err := <-errCh; err != nil {
		slog.Error("a honeypot listener stopped", "err", err)
		os.Exit(1)
	}
}
