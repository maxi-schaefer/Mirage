package httphoneypot

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"honeypot-node/internal/event"
)

const maxBodyBytes = 1 << 20

type Request struct {
	Method        string
	Path          string
	Query         string
	Headers       map[string]string
	Body          string
	RemoteIP      string
	BasicAuthUser string
	BasicAuthPass string
}

type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       string
}

type ResponseFunc func(req Request) Response

type Config struct {
	ListenAddr   string // e.g. ":8080"
	ServerBanner string // value for the Server response header, e.g. "nginx/1.18.0 (Ubuntu)"
	Sink         event.Sink
	RespondFunc  ResponseFunc
}

type Server struct {
	cfg Config
	srv *http.Server
}

func New(cfg Config) *Server {
	if cfg.RespondFunc == nil {
		cfg.RespondFunc = StubResponder
	}
	if cfg.ServerBanner == "" {
		cfg.ServerBanner = "nginx/1.18.0 (Ubuntu)"
	}

	s := &Server{cfg: cfg}

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRequest)

	s.srv = &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return s
}

// ListenAndServe starts the honeypot. Blocks until the listener errors.
func (s *Server) ListenAndServe() error {
	slog.Info("http honeypot listening", "addr", s.cfg.ListenAddr, "banner", s.cfg.ServerBanner)
	return s.srv.ListenAndServe()
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	sessionID := newRequestID()
	remoteIP := remoteIP(r.RemoteAddr)

	body, _ := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	defer r.Body.Close()

	headers := make(map[string]string, len(r.Header))
	for k := range r.Header {
		headers[k] = r.Header.Get(k)
	}

	req := Request{
		Method:   r.Method,
		Path:     r.URL.Path,
		Query:    r.URL.RawQuery,
		Headers:  headers,
		Body:     string(body),
		RemoteIP: remoteIP,
	}
	if user, pass, ok := r.BasicAuth(); ok {
		req.BasicAuthUser = user
		req.BasicAuthPass = pass
	}

	resp := s.cfg.RespondFunc(req)
	if resp.StatusCode == 0 {
		resp.StatusCode = http.StatusNotFound
	}

	w.Header().Set("Server", s.cfg.ServerBanner)
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(resp.StatusCode)
	fmt.Fprint(w, resp.Body)

	slog.Info("http request", "session_id", sessionID, "method", req.Method, "path", req.Path,
		"remote_ip", req.RemoteIP, "status", resp.StatusCode)

	s.emit(event.Event{
		SessionID: sessionID,
		Timestamp: time.Now(),
		Protocol:  "http",
		Type:      "request",
		Input:     fmt.Sprintf("%s %s?%s", req.Method, req.Path, req.Query),
		Response:  fmt.Sprintf("%d", resp.StatusCode),
		RemoteIP:  req.RemoteIP,
		User:      req.BasicAuthUser,
		Metadata:  requestMetadata(req, resp),
	})
}

func requestMetadata(req Request, resp Response) map[string]string {
	m := map[string]string{
		"method":     req.Method,
		"path":       req.Path,
		"status":     fmt.Sprintf("%d", resp.StatusCode),
		"user_agent": req.Headers["User-Agent"],
	}
	if req.BasicAuthUser != "" {
		m["basic_auth_user"] = req.BasicAuthUser
		m["basic_auth_pass"] = req.BasicAuthPass
	}
	if req.Body != "" {
		m["body"] = req.Body
	}
	return m
}

func (s *Server) emit(e event.Event) {
	if s.cfg.Sink != nil {
		s.cfg.Sink.Handle(e)
	}
}

func remoteIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

var requestCounter uint64

// newRequestID gives each request a short, sortable-ish identifier for
// correlating log lines. Good enough for a honeypot; not meant to be a UUID.
func newRequestID() string {
	requestCounter++
	return fmt.Sprintf("http-%d-%d", time.Now().UnixNano(), requestCounter)
}
