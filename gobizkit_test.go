package gobizkit_test

import (
	"context"
	"path/filepath"
	"testing"

	gobizkit "github.com/narayane88/GoBizKit"
	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/store"
)

func TestManagerHotReloadAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.enc.json")
	fs := store.NewFileStore(path, "test-secret-key")

	var changedCount int
	kit, err := gobizkit.New(context.Background(), gobizkit.Options{
		Store:                fs,
		LicenseSigningSecret: "lic-sign-secret",
		OnSettingsChanged: func(_ *config.Settings) {
			changedCount++
		},
	})
	if err != nil {
		t.Fatalf("gobizkit.New: %v", err)
	}

	err = kit.UpdateSettings(context.Background(), func(s *config.Settings) {
		s.Email.Enabled = true
		s.Email.Host = "smtp.bizflash.in"
		s.Email.FromEmail = "noreply@bizflash.in"
		s.WhatsApp.Enabled = true
		s.WhatsApp.APIKey = "wa_key_123"
		s.WhatsApp.DefaultDeviceName = "sales_01"
		s.License.Enabled = true
		s.License.LicenseKey = "LIC-9999"
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if changedCount != 1 {
		t.Fatalf("expected OnSettingsChanged to fire once, got %d", changedCount)
	}
	if kit.Email().Config().Host != "smtp.bizflash.in" {
		t.Fatalf("email client did not hot-reload")
	}
	if kit.WhatsApp().Config().DefaultDeviceName != "sales_01" {
		t.Fatalf("whatsapp client did not hot-reload")
	}
	if kit.License().Client().Config().LicenseKey != "LIC-9999" {
		t.Fatalf("license client did not hot-reload")
	}
}
