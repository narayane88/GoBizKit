package whatsapp

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	e164Regex       = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	deviceNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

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
