package store_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/store"
)

func TestFileStoreEncryptionAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bizkit.json")
	fs := store.NewFileStore(path, "super-secret-passphrase")

	// Load on non-existent file returns defaults
	def, err := fs.Load(context.Background())
	if err != nil {
		t.Fatalf("Load missing file: %v", err)
	}
	if def.WhatsApp.BaseURL != "https://wa.bizflash.in" || def.License.BaseURL != "https://bizflash.in" {
		t.Fatalf("unexpected default URLs: wa=%q lic=%q", def.WhatsApp.BaseURL, def.License.BaseURL)
	}

	def.Email.Enabled = true
	def.Email.Host = "smtp.example.com"
	def.Email.FromEmail = "noreply@bizflash.in"
	def.Email.Password = "smtp-secret-123"
	def.WhatsApp.Enabled = true
	def.WhatsApp.APIKey = "wa_live_secret_999"
	def.WhatsApp.WebhookSecret = "whsec_secret_888"
	def.License.Enabled = true
	def.License.LicenseKey = "LIC-ABCD-1234-EFGH"

	if err := fs.Save(context.Background(), def); err != nil {
		t.Fatalf("Save: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	rawStr := string(raw)
	for _, secret := range []string{"smtp-secret-123", "wa_live_secret_999", "whsec_secret_888", "LIC-ABCD-1234-EFGH"} {
		if strings.Contains(rawStr, secret) {
			t.Fatalf("plaintext secret %q leaked into stored file", secret)
		}
	}
	if !strings.Contains(rawStr, "enc:v1:") {
		t.Fatalf("expected enc:v1: ciphertext prefix in stored file")
	}

	loaded, err := fs.Load(context.Background())
	if err != nil {
		t.Fatalf("Load saved: %v", err)
	}
	if loaded.Email.Password != "smtp-secret-123" ||
		loaded.WhatsApp.APIKey != "wa_live_secret_999" ||
		loaded.WhatsApp.WebhookSecret != "whsec_secret_888" ||
		loaded.License.LicenseKey != "LIC-ABCD-1234-EFGH" {
		t.Fatalf("decrypted secrets did not round-trip accurately")
	}
}

func TestConfigValidationAndMasking(t *testing.T) {
	s := config.DefaultSettings()
	s.Email.Enabled = true
	if err := s.Validate(); err == nil {
		t.Fatalf("expected validation error for missing email host")
	}
	if got := config.MaskSecret("wa_live_1234567890"); got != "wa••••••7890" {
		t.Fatalf("unexpected mask: %q", got)
	}
}
