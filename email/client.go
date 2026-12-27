package email

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// Client is a pure Go SMTP email sender with zero third-party dependencies.
// It supports STARTTLS (587), Implicit TLS/SMTPS (465), plain local SMTP,
// AUTH PLAIN, AUTH LOGIN, MIME HTML+Text messages, attachments, and templates.
type Client struct {
	cfg       config.EmailConfig
	templates *TemplateRegistry
}

// NewClient creates a new Email Client from cfg.
func NewClient(cfg config.EmailConfig) *Client {
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 15
	}
	if cfg.Port <= 0 {
		if cfg.Encryption == config.EncryptionSMTPS {
			cfg.Port = 465
		} else {
			cfg.Port = 587
		}
	}
	if cfg.Encryption == "" {
		if cfg.Port == 465 {
			cfg.Encryption = config.EncryptionSMTPS
		} else {
			cfg.Encryption = config.EncryptionSTARTTLS
		}
	}
	return &Client{
		cfg:       cfg,
		templates: DefaultTemplates(),
	}
}

// Config returns a copy of the client's SMTP configuration.
func (c *Client) Config() config.EmailConfig { return c.cfg }

// Templates returns the client's TemplateRegistry for registering custom templates.
func (c *Client) Templates() *TemplateRegistry { return c.templates }

// TestConnection dials the SMTP server, completes TLS/STARTTLS and authentication,
// issues a NOOP check, and closes cleanly without sending any email.
func (c *Client) TestConnection(ctx context.Context) error {
	if strings.TrimSpace(c.cfg.Host) == "" {
		return errors.New("email: SMTP host is required")
	}
	sc, err := c.dialAndAuth(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = sc.Close() }()
	if err := sc.Noop(); err != nil {
		return fmt.Errorf("email: SMTP NOOP failed: %w", err)
	}
	_ = sc.Quit()
	return nil
}

// Send delivers a single MIME email message using the configured SMTP server.
func (c *Client) Send(ctx context.Context, msg Message) error {
	if !c.cfg.Enabled && strings.TrimSpace(c.cfg.Host) == "" {
		return errors.New("email: SMTP is not configured")
	}
	if strings.TrimSpace(c.cfg.Host) == "" {
		return errors.New("email: SMTP host is required")
	}
	recipients, err := msg.AllRecipients()
	if err != nil {
		return err
	}
	envelopeFrom, raw, err := msg.BuildMIME(c.cfg.FromName, c.cfg.FromEmail, c.cfg.ReplyTo)
	if err != nil {
		return err
	}

	sc, err := c.dialAndAuth(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = sc.Close() }()

	if err := sc.Mail(envelopeFrom); err != nil {
		return fmt.Errorf("email: MAIL FROM failed: %w", err)
	}
	for _, rcpt := range recipients {
		if err := sc.Rcpt(rcpt); err != nil {
			return fmt.Errorf("email: RCPT TO %s failed: %w", rcpt, err)
		}
	}
	w, err := sc.Data()
	if err != nil {
		return fmt.Errorf("email: DATA failed: %w", err)
	}
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return fmt.Errorf("email: write body failed: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("email: close DATA failed: %w", err)
	}
	_ = sc.Quit()
	return nil
}

// SendTemplate renders a named template from Templates() and sends it to the recipient(s).
func (c *Client) SendTemplate(ctx context.Context, to []string, templateName string, data any, attachments ...Attachment) error {
	subject, htmlBody, textBody, err := c.templates.Render(templateName, data)
	if err != nil {
		return err
	}
	return c.Send(ctx, Message{
		To:          to,
		Subject:     subject,
		HTMLBody:    htmlBody,
		TextBody:    textBody,
		Attachments: attachments,
	})
}

// SendTest sends a clean verification email to verify end-to-end SMTP delivery.
func (c *Client) SendTest(ctx context.Context, toEmail, customSubject, customNote string) error {
	if strings.TrimSpace(toEmail) == "" {
		return errors.New("email: test recipient email is required")
	}
	subject := strings.TrimSpace(customSubject)
	if subject == "" {
		subject = "GoBizKit SMTP Test Email"
	}
	note := strings.TrimSpace(customNote)
	if note == "" {
		note = "Your SMTP configuration is working properly and ready to send transactional emails."
	}
	return c.SendTemplate(ctx, []string{toEmail}, "test_email", map[string]any{
		"Subject":    subject,
		"Note":       note,
		"Host":       c.cfg.Host,
		"Port":       c.cfg.Port,
		"Encryption": strings.ToUpper(string(c.cfg.Encryption)),
		"SentAt":     time.Now().Format("2006-01-02 15:04:05 MST"),
	})
}

func (c *Client) dialAndAuth(ctx context.Context) (*smtp.Client, error) {
	timeout := time.Duration(c.cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	addr := net.JoinHostPort(c.cfg.Host, strconv.Itoa(c.cfg.Port))
	tlsCfg := &tls.Config{
		ServerName:         c.cfg.Host,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: c.cfg.InsecureSkipVerify,
	}

	dialer := &net.Dialer{Timeout: timeout}
	var conn net.Conn
	var err error

	if c.cfg.Encryption == config.EncryptionSMTPS {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, fmt.Errorf("email: dial %s failed: %w", addr, err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(timeout))
	}

	sc, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("email: smtp handshake failed: %w", err)
	}

	if c.cfg.Encryption == config.EncryptionSTARTTLS {
		if ok, _ := sc.Extension("STARTTLS"); ok {
			if err := sc.StartTLS(tlsCfg); err != nil {
				_ = sc.Close()
				return nil, fmt.Errorf("email: STARTTLS failed: %w", err)
			}
		} else {
			_ = sc.Close()
			return nil, errors.New("email: server does not advertise STARTTLS")
		}
	}

	if strings.TrimSpace(c.cfg.Username) != "" {
		if err := authenticate(sc, c.cfg.Host, c.cfg.Username, c.cfg.Password); err != nil {
			_ = sc.Close()
			return nil, fmt.Errorf("email: SMTP auth failed: %w", err)
		}
	}

	return sc, nil
}

func authenticate(sc *smtp.Client, host, user, pass string) error {
	ok, mechanisms := sc.Extension("AUTH")
	if !ok {
		return nil
	}
	upper := strings.ToUpper(mechanisms)
	if strings.Contains(upper, "PLAIN") {
		if err := sc.Auth(smtp.PlainAuth("", user, pass, host)); err == nil {
			return nil
		}
	}
	if strings.Contains(upper, "LOGIN") {
		return sc.Auth(&loginAuth{username: user, password: pass})
	}
	return sc.Auth(smtp.PlainAuth("", user, pass, host))
}

// loginAuth implements SMTP AUTH LOGIN (required by Office365, Exchange, and many cPanel relays).
type loginAuth struct {
	username string
	password string
}

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte{}, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	switch {
	case strings.Contains(prompt, "user"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "pass"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unexpected AUTH LOGIN challenge: %q", string(fromServer))
	}
}
