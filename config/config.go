package config

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

// EncryptionMode defines SMTP transport encryption.
type EncryptionMode string

const (
	EncryptionSTARTTLS EncryptionMode = "starttls"
	EncryptionSMTPS    EncryptionMode = "smtps"
	EncryptionNone     EncryptionMode = "none"
)

// Settings holds the unified configuration for Email, WhatsApp (wa.bizflash.in),
// and License Manager (bizflash.in).
type Settings struct {
	Email     EmailConfig    `json:"email"`
	WhatsApp  WhatsAppConfig `json:"whatsapp"`
	License   LicenseConfig  `json:"license"`
	UpdatedAt time.Time      `json:"updatedAt,omitempty"`
}

// EmailConfig configures the pure Go SMTP client.
type EmailConfig struct {
	Enabled            bool           `json:"enabled"`
	Host               string         `json:"host"`
	Port               int            `json:"port"`
	Encryption         EncryptionMode `json:"encryption"`
	Username           string         `json:"username"`
	Password           string         `json:"password"`
	FromName           string         `json:"fromName"`
	FromEmail          string         `json:"fromEmail"`
	ReplyTo            string         `json:"replyTo,omitempty"`
	TimeoutSeconds     int            `json:"timeoutSeconds,omitempty"`
	InsecureSkipVerify bool           `json:"insecureSkipVerify,omitempty"`
}

// WhatsAppConfig configures the wa.bizflash.in /api/v1/* integration.
type WhatsAppConfig struct {
	Enabled            bool   `json:"enabled"`
	BaseURL            string `json:"baseUrl"`
	APIKey             string `json:"apiKey"`
	DefaultDeviceName  string `json:"defaultDeviceName"`
	DefaultServerID    string `json:"defaultServerId,omitempty"`
	DefaultCountryCode string `json:"defaultCountryCode,omitempty"`
	AutoMarkRead       bool   `json:"autoMarkRead,omitempty"`
	WebhookURL         string `json:"webhookUrl,omitempty"`
	WebhookSecret      string `json:"webhookSecret,omitempty"`
	TimeoutSeconds     int    `json:"timeoutSeconds,omitempty"`
}

// LicenseConfig configures the bizflash.in license validation & activation integration.
type LicenseConfig struct {
	Enabled            bool   `json:"enabled"`
	BaseURL            string `json:"baseUrl"`
	ProductID          string `json:"productId"`
	LicenseKey         string `json:"licenseKey"`
	MachineIDOverride  string `json:"machineIdOverride,omitempty"`
	HostnameOverride   string `json:"hostnameOverride,omitempty"`
	OfflineGraceHours  int    `json:"offlineGraceHours,omitempty"`
	ValidateIntervalMn int    `json:"validateIntervalMinutes,omitempty"`
	TimeoutSeconds     int    `json:"timeoutSeconds,omitempty"`
	CachedSnapshot     string `json:"cachedSnapshot,omitempty"` // HMAC-signed offline cache payload
}

// DefaultSettings returns production-ready defaults targeting wa.bizflash.in and bizflash.in.
func DefaultSettings() *Settings {
	return &Settings{
		Email: EmailConfig{
			Enabled:        false,
			Port:           587,
			Encryption:     EncryptionSTARTTLS,
			FromName:       "BizFlash Notifications",
			TimeoutSeconds: 15,
		},
		WhatsApp: WhatsAppConfig{
			Enabled:            false,
			BaseURL:            "https://wa.bizflash.in",
			DefaultCountryCode: "+91",
			TimeoutSeconds:     20,
		},
		License: LicenseConfig{
			Enabled:            false,
			BaseURL:            "https://bizflash.in",
			OfflineGraceHours:  72,
			ValidateIntervalMn: 60,
			TimeoutSeconds:     15,
		},
	}
}

// Clone returns a deep copy of Settings.
func (s *Settings) Clone() *Settings {
	if s == nil {
		return DefaultSettings()
	}
	cp := *s
	return &cp
}

// Normalize trims whitespace and applies sane fallback defaults without mutating secrets.
func (s *Settings) Normalize() {
	if s == nil {
		return
	}
	s.Email.Host = strings.TrimSpace(s.Email.Host)
	s.Email.Username = strings.TrimSpace(s.Email.Username)
	s.Email.FromName = strings.TrimSpace(s.Email.FromName)
	s.Email.FromEmail = strings.TrimSpace(s.Email.FromEmail)
	s.Email.ReplyTo = strings.TrimSpace(s.Email.ReplyTo)
	if s.Email.Port <= 0 {
		if s.Email.Encryption == EncryptionSMTPS {
			s.Email.Port = 465
		} else {
			s.Email.Port = 587
		}
	}
	switch s.Email.Encryption {
	case EncryptionSTARTTLS, EncryptionSMTPS, EncryptionNone:
	default:
		if s.Email.Port == 465 {
			s.Email.Encryption = EncryptionSMTPS
		} else {
			s.Email.Encryption = EncryptionSTARTTLS
		}
	}
	if s.Email.TimeoutSeconds <= 0 {
		s.Email.TimeoutSeconds = 15
	}

	s.WhatsApp.BaseURL = strings.TrimRight(strings.TrimSpace(s.WhatsApp.BaseURL), "/")
	if s.WhatsApp.BaseURL == "" {
		s.WhatsApp.BaseURL = "https://wa.bizflash.in"
	}
	s.WhatsApp.APIKey = strings.TrimSpace(s.WhatsApp.APIKey)
	s.WhatsApp.DefaultDeviceName = strings.TrimSpace(s.WhatsApp.DefaultDeviceName)
	s.WhatsApp.DefaultServerID = strings.TrimSpace(s.WhatsApp.DefaultServerID)
	s.WhatsApp.DefaultCountryCode = strings.TrimSpace(s.WhatsApp.DefaultCountryCode)
	s.WhatsApp.WebhookURL = strings.TrimSpace(s.WhatsApp.WebhookURL)
	s.WhatsApp.WebhookSecret = strings.TrimSpace(s.WhatsApp.WebhookSecret)
	if s.WhatsApp.DefaultCountryCode == "" {
		s.WhatsApp.DefaultCountryCode = "+91"
	} else if !strings.HasPrefix(s.WhatsApp.DefaultCountryCode, "+") {
		s.WhatsApp.DefaultCountryCode = "+" + s.WhatsApp.DefaultCountryCode
	}
	if s.WhatsApp.TimeoutSeconds <= 0 {
		s.WhatsApp.TimeoutSeconds = 20
	}

	s.License.BaseURL = strings.TrimRight(strings.TrimSpace(s.License.BaseURL), "/")
	if s.License.BaseURL == "" {
		s.License.BaseURL = "https://bizflash.in"
	}
	s.License.ProductID = strings.TrimSpace(s.License.ProductID)
	s.License.LicenseKey = strings.TrimSpace(s.License.LicenseKey)
	s.License.MachineIDOverride = strings.TrimSpace(s.License.MachineIDOverride)
	s.License.HostnameOverride = strings.TrimSpace(s.License.HostnameOverride)
	if s.License.OfflineGraceHours < 0 {
		s.License.OfflineGraceHours = 0
	}
	if s.License.ValidateIntervalMn <= 0 {
		s.License.ValidateIntervalMn = 60
	}
	if s.License.TimeoutSeconds <= 0 {
		s.License.TimeoutSeconds = 15
	}
}

// Validate checks EmailConfig fields when Email is enabled.
func (c EmailConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.Host) == "" {
		return errors.New("email: SMTP host is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("email: invalid SMTP port %d", c.Port)
	}
	if strings.TrimSpace(c.FromEmail) == "" {
		return errors.New("email: from email address is required")
	}
	if _, err := mail.ParseAddress(c.FromEmail); err != nil {
		return fmt.Errorf("email: invalid from email address: %w", err)
	}
	if c.ReplyTo != "" {
		if _, err := mail.ParseAddress(c.ReplyTo); err != nil {
			return fmt.Errorf("email: invalid reply-to address: %w", err)
		}
	}
	return nil
}

// Validate checks WhatsAppConfig fields when WhatsApp is enabled.
func (c WhatsAppConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if err := validateHTTPURL(c.BaseURL, "whatsapp base URL"); err != nil {
		return err
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("whatsapp: API key is required")
	}
	if strings.TrimSpace(c.WebhookURL) != "" {
		if err := validateHTTPURL(c.WebhookURL, "whatsapp webhook URL"); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks LicenseConfig fields when License is enabled.
func (c LicenseConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if err := validateHTTPURL(c.BaseURL, "license base URL"); err != nil {
		return err
	}
	if strings.TrimSpace(c.LicenseKey) == "" {
		return errors.New("license: license key is required")
	}
	return nil
}

// Validate validates all enabled sections.
func (s *Settings) Validate() error {
	if s == nil {
		return errors.New("settings cannot be nil")
	}
	if err := s.Email.Validate(); err != nil {
		return err
	}
	if err := s.WhatsApp.Validate(); err != nil {
		return err
	}
	if err := s.License.Validate(); err != nil {
		return err
	}
	return nil
}

// HasEmailPassword reports whether an SMTP password is configured.
func (c EmailConfig) HasPassword() bool { return strings.TrimSpace(c.Password) != "" }

// HasAPIKey reports whether a WhatsApp Bearer API key is configured.
func (c WhatsAppConfig) HasAPIKey() bool { return strings.TrimSpace(c.APIKey) != "" }

// HasWebhookSecret reports whether a WhatsApp webhook HMAC signing secret is configured.
func (c WhatsAppConfig) HasWebhookSecret() bool { return strings.TrimSpace(c.WebhookSecret) != "" }

// HasLicenseKey reports whether a license key is configured.
func (c LicenseConfig) HasLicenseKey() bool { return strings.TrimSpace(c.LicenseKey) != "" }

// MaskSecret returns a safe preview string (e.g. "sk_••••9f2a") without leaking the secret.
func MaskSecret(secret string) string {
	s := strings.TrimSpace(secret)
	if s == "" {
		return ""
	}
	if len(s) <= 6 {
		return "••••••••"
	}
	return s[:2] + "••••••" + s[len(s)-4:]
}

func validateHTTPURL(raw, label string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s must be a valid http(s) URL", label)
	}
	return nil
}
