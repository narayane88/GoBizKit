package email

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"path/filepath"
	"strings"
	"time"
)

// Attachment represents a file attached to an outgoing email.
type Attachment struct {
	Filename    string
	ContentType string // inferred from Filename extension if omitted
	Content     []byte
}

// Message defines an email to send via Client.
type Message struct {
	FromName    string
	FromEmail   string
	ReplyTo     string
	To          []string
	CC          []string
	BCC         []string
	Subject     string
	TextBody    string
	HTMLBody    string
	Attachments []Attachment
	Headers     map[string]string
}

// AllRecipients returns deduplicated envelope recipients across To, CC, and BCC.
func (m Message) AllRecipients() ([]string, error) {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(m.To)+len(m.CC)+len(m.BCC))
	for _, list := range [][]string{m.To, m.CC, m.BCC} {
		for _, raw := range list {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" {
				continue
			}
			addr, err := mail.ParseAddress(trimmed)
			if err != nil {
				return nil, fmt.Errorf("email: invalid recipient %q: %w", raw, err)
			}
			key := strings.ToLower(addr.Address)
			if _, ok := seen[key]; !ok {
				seen[key] = struct{}{}
				out = append(out, addr.Address)
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("email: at least one recipient (To/CC/BCC) is required")
	}
	return out, nil
}

// BuildMIME constructs a standards-compliant RFC 5322 + MIME message with
// UTF-8 Q-encoding for non-ASCII headers (e.g. Hindi/Marathi Devanagari subjects),
// multipart/alternative (plain + HTML), and multipart/mixed attachments.
func (m Message) BuildMIME(defaultFromName, defaultFromEmail, defaultReplyTo string) (envelopeFrom string, raw []byte, err error) {
	fromEmail := strings.TrimSpace(m.FromEmail)
	if fromEmail == "" {
		fromEmail = strings.TrimSpace(defaultFromEmail)
	}
	if fromEmail == "" {
		return "", nil, errors.New("email: sender FromEmail is required")
	}
	parsedFrom, err := mail.ParseAddress(fromEmail)
	if err != nil {
		return "", nil, fmt.Errorf("email: invalid FromEmail %q: %w", fromEmail, err)
	}
	fromName := strings.TrimSpace(m.FromName)
	if fromName == "" {
		fromName = strings.TrimSpace(defaultFromName)
	}
	fromHeader := parsedFrom.Address
	if fromName != "" {
		fromHeader = (&mail.Address{Name: fromName, Address: parsedFrom.Address}).String()
	}

	replyTo := strings.TrimSpace(m.ReplyTo)
	if replyTo == "" {
		replyTo = strings.TrimSpace(defaultReplyTo)
	}

	if _, err := m.AllRecipients(); err != nil {
		return "", nil, err
	}

	var buf bytes.Buffer
	writeHeader(&buf, "From", fromHeader)
	if len(m.To) > 0 {
		writeHeader(&buf, "To", strings.Join(cleanAddresses(m.To), ", "))
	}
	if len(m.CC) > 0 {
		writeHeader(&buf, "Cc", strings.Join(cleanAddresses(m.CC), ", "))
	}
	if replyTo != "" {
		writeHeader(&buf, "Reply-To", sanitizeHeaderValue(replyTo))
	}
	writeHeader(&buf, "Subject", mime.QEncoding.Encode("utf-8", sanitizeHeaderValue(m.Subject)))
	writeHeader(&buf, "Date", time.Now().UTC().Format(time.RFC1123Z))
	writeHeader(&buf, "Message-ID", generateMessageID(parsedFrom.Address))
	writeHeader(&buf, "MIME-Version", "1.0")
	for k, v := range m.Headers {
		cleanKey := sanitizeHeaderValue(k)
		if cleanKey == "" {
			continue
		}
		writeHeader(&buf, cleanKey, sanitizeHeaderValue(v))
	}

	textBody := m.TextBody
	htmlBody := m.HTMLBody
	if textBody == "" && htmlBody == "" {
		textBody = m.Subject
	}

	hasAttachments := len(m.Attachments) > 0
	hasBothBodies := textBody != "" && htmlBody != ""

	if !hasAttachments && !hasBothBodies {
		if htmlBody != "" {
			writeHeader(&buf, "Content-Type", `text/html; charset="utf-8"`)
			writeHeader(&buf, "Content-Transfer-Encoding", "base64")
			buf.WriteString("\r\n")
			writeBase64Lines(&buf, []byte(htmlBody))
		} else {
			writeHeader(&buf, "Content-Type", `text/plain; charset="utf-8"`)
			writeHeader(&buf, "Content-Transfer-Encoding", "base64")
			buf.WriteString("\r\n")
			writeBase64Lines(&buf, []byte(textBody))
		}
		return parsedFrom.Address, buf.Bytes(), nil
	}

	if !hasAttachments && hasBothBodies {
		altBoundary := randomBoundary("alt")
		writeHeader(&buf, "Content-Type", fmt.Sprintf(`multipart/alternative; boundary="%s"`, altBoundary))
		buf.WriteString("\r\n")
		writeAlternativeParts(&buf, altBoundary, textBody, htmlBody)
		return parsedFrom.Address, buf.Bytes(), nil
	}

	mixedBoundary := randomBoundary("mix")
	writeHeader(&buf, "Content-Type", fmt.Sprintf(`multipart/mixed; boundary="%s"`, mixedBoundary))
	buf.WriteString("\r\n")

	if hasBothBodies {
		altBoundary := randomBoundary("alt")
		fmt.Fprintf(&buf, "--%s\r\n", mixedBoundary)
		fmt.Fprintf(&buf, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", altBoundary)
		writeAlternativeParts(&buf, altBoundary, textBody, htmlBody)
	} else if htmlBody != "" {
		fmt.Fprintf(&buf, "--%s\r\n", mixedBoundary)
		buf.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		writeBase64Lines(&buf, []byte(htmlBody))
	} else {
		fmt.Fprintf(&buf, "--%s\r\n", mixedBoundary)
		buf.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		writeBase64Lines(&buf, []byte(textBody))
	}

	for _, att := range m.Attachments {
		name := filepath.Base(strings.TrimSpace(att.Filename))
		if name == "" || name == "." {
			name = "attachment.bin"
		}
		ct := strings.TrimSpace(att.ContentType)
		if ct == "" {
			ct = mime.TypeByExtension(filepath.Ext(name))
		}
		if ct == "" {
			ct = "application/octet-stream"
		}
		encodedName := mime.QEncoding.Encode("utf-8", name)
		fmt.Fprintf(&buf, "--%s\r\n", mixedBoundary)
		fmt.Fprintf(&buf, "Content-Type: %s; name=\"%s\"\r\n", ct, encodedName)
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		fmt.Fprintf(&buf, "Content-Disposition: attachment; filename=\"%s\"\r\n\r\n", encodedName)
		writeBase64Lines(&buf, att.Content)
	}

	fmt.Fprintf(&buf, "--%s--\r\n", mixedBoundary)
	return parsedFrom.Address, buf.Bytes(), nil
}

func writeAlternativeParts(buf *bytes.Buffer, boundary, textBody, htmlBody string) {
	fmt.Fprintf(buf, "--%s\r\n", boundary)
	buf.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	writeBase64Lines(buf, []byte(textBody))

	fmt.Fprintf(buf, "--%s\r\n", boundary)
	buf.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	writeBase64Lines(buf, []byte(htmlBody))

	fmt.Fprintf(buf, "--%s--\r\n", boundary)
}

func writeHeader(buf *bytes.Buffer, key, value string) {
	fmt.Fprintf(buf, "%s: %s\r\n", key, value)
}

func sanitizeHeaderValue(v string) string {
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return strings.TrimSpace(v)
}

func cleanAddresses(in []string) []string {
	out := make([]string, 0, len(in))
	for _, a := range in {
		if s := sanitizeHeaderValue(a); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func writeBase64Lines(buf *bytes.Buffer, data []byte) {
	encoded := base64.StdEncoding.EncodeToString(data)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		buf.WriteString(encoded[i:end])
		buf.WriteString("\r\n")
	}
}

func randomBoundary(prefix string) string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("gobizkit_%s_%s", prefix, hex.EncodeToString(b[:]))
}

func generateMessageID(fromAddr string) string {
	domain := "localhost"
	if parts := strings.Split(fromAddr, "@"); len(parts) == 2 && parts[1] != "" {
		domain = parts[1]
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), hex.EncodeToString(b[:]), domain)
}
