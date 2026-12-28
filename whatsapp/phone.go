package whatsapp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	e164Regex       = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	deviceNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// GenerateDeviceName creates a valid wa.bizflash.in deviceName matching ^[a-zA-Z0-9_-]+$.
// An optional prefix (e.g. "erp", "billing") is sanitized and prepended; defaults to "wa".
func GenerateDeviceName(prefix ...string) string {
	p := "wa"
	if len(prefix) > 0 {
		var clean strings.Builder
		for _, r := range strings.TrimSpace(prefix[0]) {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
				clean.WriteRune(r)
			}
		}
		if s := strings.Trim(clean.String(), "_-"); s != "" {
			if len(s) > 20 {
				s = s[:20]
			}
			p = strings.ToLower(s)
		}
	}
	var rb [2]byte
	_, _ = rand.Read(rb[:])
	return fmt.Sprintf("%s_%s_%s", p, time.Now().Format("20060102_150405"), hex.EncodeToString(rb[:]))
}

// NormalizePhone normalizes a phone number into strict E.164 format (^\+[1-9]\d{1,14}$)
// required by wa.bizflash.in /api/v1/messages/send and /check-whatsapp.
// If defaultCountryCode is empty, "+91" is used for 10-digit local numbers.
func NormalizePhone(raw, defaultCountryCode string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("whatsapp: phone number is required")
	}
	cc := strings.TrimSpace(defaultCountryCode)
	if cc == "" {
		cc = "+91"
	} else if !strings.HasPrefix(cc, "+") {
		cc = "+" + cc
	}

	hasPlus := strings.HasPrefix(s, "+")
	var digits strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if d == "" {
		return "", fmt.Errorf("whatsapp: invalid phone number %q", raw)
	}

	var candidate string
	switch {
	case hasPlus:
		candidate = "+" + d
	case strings.HasPrefix(d, "00") && len(d) > 4:
		candidate = "+" + strings.TrimLeft(d, "0")
	case len(d) == 10:
		candidate = cc + d
	case len(d) == 11 && strings.HasPrefix(d, "0"):
		candidate = cc + d[1:]
	default:
		candidate = "+" + d
	}

	if !e164Regex.MatchString(candidate) {
		return "", fmt.Errorf("whatsapp: phone number %q normalized to invalid E.164 %q (expected +[country][number])", raw, candidate)
	}
	return candidate, nil
}

// ValidateDeviceName checks wa.bizflash.in's deviceName regex (/^[a-zA-Z0-9_-]+$/).
func ValidateDeviceName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("whatsapp: deviceName is required")
	}
	if !deviceNameRegex.MatchString(name) {
		return fmt.Errorf("whatsapp: deviceName %q must match ^[a-zA-Z0-9_-]+$", name)
	}
	return nil
}
