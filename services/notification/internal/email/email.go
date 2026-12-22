// Package email renders the emails in templates/ and sends them over SMTP.
package email

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"net/textproto"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wneessen/go-mail"

	netmail "net/mail"

	"github.com/estmaxime/parkly/services/notification/internal/config"
)

const (
	_defaultRetryTime = 500 * time.Millisecond
	_maxAttempts      = 3

	// _implicitTLSPort is the port where a connection starts with TLS.
	_implicitTLSPort = 465
	// _permanentFailure is the first SMTP code that says not to try again.
	_permanentFailure = 500
)

//go:embed "templates"
var templateFS embed.FS

// Mailer sends emails through an SMTP server. It can be used concurrently.
type Mailer struct {
	client       *mail.Client
	sender       *netmail.Address
	supportEmail string
	appURL       string
}

// New returns a Mailer, or an error if cfg can't work. It doesn't connect: Send
// does, for each email.
func New(cfg *config.EmailConfig) (Mailer, error) {
	const op = "email.New"

	sender, err := netmail.ParseAddress(cfg.Sender)
	if err != nil {
		return Mailer{}, fmt.Errorf("%s: sender: %w", op, err)
	}

	options := []mail.Option{mail.WithPort(cfg.Port), mail.WithTLSPolicy(mail.TLSMandatory)}

	switch {
	case cfg.DisableTLS:
		options = append(options, mail.WithTLSPolicy(mail.NoTLS))
	case cfg.Port == _implicitTLSPort:
		options = append(options, mail.WithSSL())
	}

	if cfg.Username != "" {
		options = append(options, mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername(cfg.Username), mail.WithPassword(cfg.Password))
	}

	client, err := mail.NewClient(cfg.Host, options...)
	if err != nil {
		return Mailer{}, fmt.Errorf("%s: %w", op, err)
	}

	return Mailer{
		client:       client,
		sender:       sender,
		supportEmail: cfg.SupportEmail,
		appURL:       strings.TrimSuffix(cfg.AppURL, "/"),
	}, nil
}

// Send renders templateFile (one of the Template constants) with data, the type
// named after it, and sends it to recipient.
//
// It tries up to three times, but not again after the server refused the email
// for good. Canceling ctx stops it from connecting or trying again; an attempt
// that is already connected ends within the client's timeout (15 seconds). If
// the connection breaks before the server's answer, the retry can deliver the
// email twice, with the same Message-ID.
func (m Mailer) Send(ctx context.Context, recipient, templateFile string, data any) error {
	const op = "email.Send"

	msg, err := m.message(recipient, templateFile, data)
	if err != nil {
		return fmt.Errorf("%s: %s: %w", op, templateFile, err)
	}

	for attempt := 1; ; attempt++ {
		err = m.client.DialAndSendWithContext(ctx, msg)
		// Only saying goodbye failed if the server already accepted the email.
		if err == nil || msg.IsDelivered() {
			return nil
		}

		if attempt == _maxAttempts || isPermanent(err) {
			return fmt.Errorf("%s: %s: %w", op, templateFile, err)
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: %s: %w", op, templateFile, errors.Join(ctx.Err(), err))
		case <-time.After(_defaultRetryTime):
		}
	}
}

// message builds the email that Send sends.
func (m Mailer) message(recipient, templateFile string, data any) (*mail.Msg, error) {
	body, err := m.render(templateFile, data)
	if err != nil {
		return nil, err
	}

	unsubscribe, err := unsubscribeURL(data)
	if err != nil {
		return nil, err
	}

	msg := mail.NewMsg(mail.WithNoDefaultUserAgent())
	msg.FromMailAddress(m.sender)

	if err = msg.To(recipient); err != nil {
		return nil, fmt.Errorf("recipient: %w", err)
	}

	if err = msg.ReplyTo(m.supportEmail); err != nil {
		return nil, fmt.Errorf("support email: %w", err)
	}

	_, domain, _ := strings.Cut(m.sender.Address, "@")

	msg.Subject(body.subject)
	msg.SetMessageIDWithValue(uuid.NewString() + "@" + domain)
	msg.SetGenHeader("Auto-Submitted", "auto-generated") // no out-of-office replies

	if unsubscribe != "" {
		msg.SetGenHeader(mail.HeaderListUnsubscribe, "<"+unsubscribe+">")
		msg.SetGenHeader(mail.HeaderListUnsubscribePost, "List-Unsubscribe=One-Click")
	}

	msg.SetBodyString(mail.TypeTextPlain, body.plainBody)
	msg.AddAlternativeString(mail.TypeTextHTML, body.htmlBody)

	return msg, nil
}

// isPermanent reports whether the server refused with a 5xx code: a wrong
// password or an unknown recipient stays wrong on the next attempt.
func isPermanent(err error) bool {
	if sendErr, ok := errors.AsType[*mail.SendError](err); ok {
		return sendErr.ErrorCode() >= _permanentFailure
	}

	if smtpErr, ok := errors.AsType[*textproto.Error](err); ok {
		return smtpErr.Code >= _permanentFailure
	}

	return false
}
