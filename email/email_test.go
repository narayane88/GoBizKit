package email_test

import (
	"bufio"
	"context"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/email"
)

type mockSMTP struct {
	ln       net.Listener
	mu       sync.Mutex
	mailFrom string
	rcptTo   []string
	data     string
	sawAuth  bool
}

func startMockSMTP(t *testing.T) *mockSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock smtp: %v", err)
	}
	m := &mockSMTP{ln: ln}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go m.handle(conn)
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return m
}

func (m *mockSMTP) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	w := bufio.NewWriter(conn)
	r := bufio.NewReader(conn)
	write := func(line string) {
		_, _ = w.WriteString(line + "\r\n")
		_ = w.Flush()
	}
	write("220 mock.smtp.local ESMTP")
	inData := false
	var dataBuf strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if inData {
			if trimmed == "." {
				inData = false
				m.mu.Lock()
				m.data = dataBuf.String()
				m.mu.Unlock()
				write("250 2.0.0 OK")
				continue
			}
			dataBuf.WriteString(line)
			continue
		}
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			write("250-mock.smtp.local")
			write("250 AUTH PLAIN LOGIN")
		case strings.HasPrefix(upper, "AUTH "):
			m.mu.Lock()
			m.sawAuth = true
			m.mu.Unlock()
			write("235 2.7.0 Authentication successful")
		case strings.HasPrefix(upper, "MAIL FROM:"):
			m.mu.Lock()
			m.mailFrom = trimmed
			m.mu.Unlock()
			write("250 2.1.0 OK")
		case strings.HasPrefix(upper, "RCPT TO:"):
			m.mu.Lock()
			m.rcptTo = append(m.rcptTo, trimmed)
			m.mu.Unlock()
			write("250 2.1.5 OK")
		case upper == "DATA":
			inData = true
			write("354 Start mail input")
		case upper == "NOOP":
			write("250 OK")
		case upper == "QUIT":
			write("221 Bye")
			return
		default:
			write("250 OK")
		}
	}
}

func TestEmailClientTestConnectionAndSend(t *testing.T) {
	srv := startMockSMTP(t)
	tcpAddr := srv.ln.Addr().(*net.TCPAddr)

	client := email.NewClient(config.EmailConfig{
		Enabled:    true,
		Host:       "127.0.0.1",
		Port:       tcpAddr.Port,
		Encryption: config.EncryptionNone,
		Username:   "user@example.com",
		Password:   "pass123",
		FromName:   "BizFlash",
		FromEmail:  "noreply@bizflash.in",
	})

	if err := client.TestConnection(context.Background()); err != nil {
		t.Fatalf("TestConnection: %v", err)
	}

	err := client.Send(context.Background(), email.Message{
		To:       []string{"alice@example.com"},
		CC:       []string{"bob@example.com"},
		Subject:  "Invoice Ready — बीजफ्लॅश",
		TextBody: "Plain text body",
		HTMLBody: "<p>HTML body</p>",
		Attachments: []email.Attachment{
			{Filename: "invoice.txt", Content: []byte("INV-1001")},
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	srv.mu.Lock()
	defer srv.mu.Unlock()
	if !srv.sawAuth {
		t.Fatalf("expected SMTP AUTH")
	}
	if len(srv.rcptTo) != 2 {
		t.Fatalf("expected 2 RCPT TO entries, got %d", len(srv.rcptTo))
	}
	if !strings.Contains(srv.data, "multipart/mixed") || !strings.Contains(srv.data, "invoice.txt") {
		t.Fatalf("expected multipart/mixed attachment in MIME payload")
	}
	if !strings.Contains(srv.data, "=?utf-8?q?") {
		t.Fatalf("expected UTF-8 Q-encoded Devanagari subject header")
	}
}

func TestEmailSendTestTemplate(t *testing.T) {
	srv := startMockSMTP(t)
	tcpAddr := srv.ln.Addr().(*net.TCPAddr)
	client := email.NewClient(config.EmailConfig{
		Enabled:    true,
		Host:       "127.0.0.1",
		Port:       tcpAddr.Port,
		Encryption: config.EncryptionNone,
		FromEmail:  "noreply@bizflash.in",
	})
	if err := client.SendTest(context.Background(), "dest@example.com", "", ""); err != nil {
		t.Fatalf("SendTest: %v", err)
	}
}
