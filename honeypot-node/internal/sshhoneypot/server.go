// Package sshhoneypot implements a fake interactive SSH server that accepts
// any credentials, presents a believable shell prompt, and logs every
// command an attacker types. Command handling is pluggable via the
// ResponseFunc so this package has no knowledge of the LLM/Manager that will
// eventually generate responses — for now it uses a static stub responder.
package sshhoneypot

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

type Event struct {
	SessionID string
	Timestamp time.Time
	Type      string // "auth_attempt" | "command"
	Input     string
	Response  string
	RemoteIP  string
	User      string
}

type EventSink interface {
	Handle(Event)
}

type ResponseFunc func(session Session, command string) string

type Session struct {
	ID       string
	User     string
	RemoteIP string
	Started  time.Time
}

type Config struct {
	ListenAddr  string // e.g. ":2222"
	Hostname    string // fake hostname shown in the prompt, e.g. "prod-db-01"
	HostKeyPath string // path to a persistent SSH host key (generated if missing)
	BannerText  string // optional pre-auth SSH banner
	Sink        EventSink
	RespondFunc ResponseFunc
	IdleTimeout time.Duration
}

type Server struct {
	cfg Config
	srv *ssh.Server
}

func New(cfg Config) (*Server, error) {
	if cfg.RespondFunc == nil {
		cfg.RespondFunc = StubResponder
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = 5 * time.Minute
	}

	s := &Server{cfg: cfg}

	sshSrv := &ssh.Server{
		Addr:        cfg.ListenAddr,
		Banner:      cfg.BannerText,
		IdleTimeout: cfg.IdleTimeout,
		Handler:     s.handleSession,
		// Accept every password — the point is to let them in and observe.
		PasswordHandler: func(ctx ssh.Context, password string) bool {
			s.emit(Event{
				SessionID: string(ctx.SessionID()),
				Timestamp: time.Now(),
				Type:      "auth_attempt",
				Input:     fmt.Sprintf("user=%s password=%s", ctx.User(), password),
				RemoteIP:  remoteIP(ctx.RemoteAddr()),
				User:      ctx.User(),
			})
			return true
		},
		// Accept public keys too, for attackers that skip password auth.
		PublicKeyHandler: func(ctx ssh.Context, key ssh.PublicKey) bool {
			s.emit(Event{
				SessionID: string(ctx.SessionID()),
				Timestamp: time.Now(),
				Type:      "auth_attempt",
				Input:     fmt.Sprintf("user=%s pubkey_fingerprint=%s", ctx.User(), gossh.FingerprintSHA256(key)),
				RemoteIP:  remoteIP(ctx.RemoteAddr()),
				User:      ctx.User(),
			})
			return true
		},
	}

	if cfg.HostKeyPath != "" {
		if err := ensureHostKey(cfg.HostKeyPath); err != nil {
			return nil, fmt.Errorf("preparing host key: %w", err)
		}
		if err := sshSrv.SetOption(ssh.HostKeyFile(cfg.HostKeyPath)); err != nil {
			return nil, fmt.Errorf("loading host key: %w", err)
		}
	}

	s.srv = sshSrv
	return s, nil
}

// ListenAndServe starts the honeypot. Blocks until the listener errors.
func (s *Server) ListenAndServe() error {
	slog.Info("ssh honeypot listening", "addr", s.cfg.ListenAddr, "hostname", s.cfg.Hostname)
	return s.srv.ListenAndServe()
}

func (s *Server) handleSession(sess ssh.Session) {
	honeySess := Session{
		ID:       string(sess.Context().SessionID()),
		User:     sess.User(),
		RemoteIP: remoteIP(sess.RemoteAddr()),
		Started:  time.Now(),
	}

	slog.Info("session started", "session_id", honeySess.ID, "user", honeySess.User, "remote_ip", honeySess.RemoteIP)

	term := newFakeTerminal(sess, s.cfg.Hostname, honeySess.User)
	term.writeMOTD()

	reader := bufio.NewReader(sess)
	for {
		term.writePrompt()

		line, err := readLine(reader)
		if err != nil {
			if err != io.EOF {
				slog.Debug("session read error", "session_id", honeySess.ID, "err", err)
			}
			break
		}

		cmd := strings.TrimSpace(line)
		if cmd == "" {
			continue
		}

		if cmd == "exit" || cmd == "logout" {
			fmt.Fprintln(sess, "logout")
			break
		}

		response := s.cfg.RespondFunc(honeySess, cmd)
		fmt.Fprintln(sess, response)

		s.emit(Event{
			SessionID: honeySess.ID,
			Timestamp: time.Now(),
			Type:      "command",
			Input:     cmd,
			Response:  response,
			RemoteIP:  honeySess.RemoteIP,
			User:      honeySess.User,
		})
	}

	slog.Info("session ended", "session_id", honeySess.ID, "duration", time.Since(honeySess.Started))
}

func (s *Server) emit(e Event) {
	if s.cfg.Sink != nil {
		s.cfg.Sink.Handle(e)
	}
}

func remoteIP(addr net.Addr) string {
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String()
	}
	return host
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return line, nil
}
