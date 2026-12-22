package email_test

import (
	"crypto/tls"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"github.com/estmaxime/parkly/services/notification/internal/config"
	"github.com/estmaxime/parkly/services/notification/internal/email"
)

// smtpBehavior is what an smtpServer does besides accepting every email.
type smtpBehavior struct {
	// failures is how many emails it refuses with refusal before it accepts one.
	failures int
	refusal  string
	// hangUp closes the connection right after an email is accepted.
	hangUp bool
	// startTLS is offered when it is set.
	startTLS *tls.Config
}

// smtpServer is an SMTP server that keeps the emails it gets.
type smtpServer struct {
	smtpBehavior

	port int

	mu       sync.Mutex
	conns    []net.Conn
	attempts int
	raw      []string
}

func newSMTPServer(t *testing.T, behavior smtpBehavior) *smtpServer {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("unexpected address %v", listener.Addr())
	}

	s := &smtpServer{smtpBehavior: behavior, port: addr.Port}

	var conns sync.WaitGroup

	conns.Go(func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			s.mu.Lock()
			s.conns = append(s.conns, conn)
			s.mu.Unlock()

			conns.Go(func() { s.serve(conn) })
		}
	})

	t.Cleanup(func() {
		_ = listener.Close()

		// go-mail leaves a connection open when TLS or the login fails.
		s.mu.Lock()
		for _, conn := range s.conns {
			_ = conn.Close()
		}
		s.mu.Unlock()

		conns.Wait()
	})

	return s
}

func (s *smtpServer) serve(raw net.Conn) {
	conn := textproto.NewConn(raw)
	defer conn.Close()

	// A failed write needs no handling: the next read fails too.
	reply := func(line string) { conn.PrintfLine("%s", line) } //nolint:errcheck // see above

	reply("220 test")

	for {
		line, err := conn.ReadLine()
		if err != nil {
			return
		}

		switch command := strings.ToUpper(line); {
		case strings.HasPrefix(command, "EHLO") && s.startTLS != nil:
			reply("250-test")
			reply("250 STARTTLS")
		case command == "STARTTLS":
			reply("220 go ahead")

			// The client has to refuse the certificate, so nothing follows.
			_ = tls.Server(raw, s.startTLS).Handshake() //nolint:errcheck,noctx // fails, and ends with the connection

			return
		case strings.HasPrefix(command, "MAIL") && s.refuse():
			reply(s.refusal)
		case command == "DATA":
			reply("354 go ahead")

			body, readErr := io.ReadAll(conn.DotReader())
			if readErr != nil {
				return
			}

			s.mu.Lock()
			s.raw = append(s.raw, string(body))
			s.mu.Unlock()

			reply("250 ok")

			if s.hangUp {
				return
			}
		case command == "QUIT":
			reply("221 bye")

			return
		default:
			reply("250 ok")
		}
	}
}

func (s *smtpServer) refuse() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.attempts++

	return s.attempts <= s.failures
}

func (s *smtpServer) received() (int, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.attempts, s.raw
}

// message is an email as the recipient reads it.
type message struct {
	header  mail.Header
	subject string
	plain   string
	html    string
}

// only returns the one email the server got.
func (s *smtpServer) only(t *testing.T) message {
	t.Helper()

	_, raw := s.received()
	if len(raw) != 1 {
		t.Fatalf("expected 1 email, got %d", len(raw))
	}

	parsed, err := mail.ReadMessage(strings.NewReader(raw[0]))
	if err != nil {
		t.Fatalf("read message: %v", err)
	}

	subject, err := new(mime.WordDecoder).DecodeHeader(parsed.Header.Get("Subject"))
	if err != nil {
		t.Fatalf("decode subject: %v", err)
	}

	mediaType, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("expected multipart/alternative, got %q (%v)", mediaType, err)
	}

	parts := multipart.NewReader(parsed.Body, params["boundary"])

	return message{
		header:  parsed.Header,
		subject: subject,
		plain:   nextPart(t, parts, "text/plain"),
		html:    nextPart(t, parts, "text/html"),
	}
}

func nextPart(t *testing.T, parts *multipart.Reader, wantType string) string {
	t.Helper()

	part, err := parts.NextPart()
	if err != nil {
		t.Fatalf("next part: %v", err)
	}

	if got := part.Header.Get("Content-Type"); !strings.HasPrefix(got, wantType) {
		t.Fatalf("expected a %s part, got %q", wantType, got)
	}

	body, err := io.ReadAll(part)
	if err != nil {
		t.Fatalf("read part: %v", err)
	}

	return string(body)
}

// newMailer returns a mailer that talks to s in clear text.
func newMailer(t *testing.T, s *smtpServer, appURL string) email.Mailer {
	t.Helper()

	cfg := mailerConfig(s)
	cfg.AppURL = appURL
	cfg.DisableTLS = true

	return mustNew(t, cfg)
}

func mailerConfig(s *smtpServer) *config.EmailConfig {
	return &config.EmailConfig{
		Host:         "127.0.0.1",
		Port:         s.port,
		Sender:       "Parkly <no-reply@parkly.test>",
		SupportEmail: "support@parkly.test",
	}
}

func mustNew(t *testing.T, cfg *config.EmailConfig) email.Mailer {
	t.Helper()

	mailer, err := email.New(cfg)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	return mailer
}
