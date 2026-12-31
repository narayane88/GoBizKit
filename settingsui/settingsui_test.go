package settingsui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	gobizkit "github.com/narayane88/GoBizKit"
	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/settingsui"
	"github.com/narayane88/GoBizKit/store"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestSettingsUIAuditAndSecretMasking(t *testing.T) {
	initial := config.DefaultSettings()
	initial.Email.Enabled = true
	initial.Email.Host = "smtp.example.com"
	initial.Email.FromEmail = "noreply@bizflash.in"
	initial.Email.Password = "ULTRA_SECRET_SMTP_PASS"
	initial.WhatsApp.APIKey = ""
	initial.WhatsApp.WebhookSecret = "ULTRA_SECRET_WH_SIGNING"
	initial.License.LicenseKey = "ULTRA_SECRET_LIC_KEY"

	kit, err := gobizkit.New(context.Background(), gobizkit.Options{
		Store: store.NewMemoryStore(initial),
	})
	if err != nil {
		t.Fatalf("gobizkit.New: %v", err)
	}

	cat := i18n.NewCatalog()
	ui := settingsui.New(kit, settingsui.Options{
		BasePath: "/settings",
		AppName:  "BizERP Console",
		BackURL:  "/",
		Catalog:  cat,
	})

	handler := ui.Handler()
	tabs := []string{"overview", "email", "whatsapp", "license"}
	langs := []string{"en", "hi", "mr"}

	for _, tab := range tabs {
		for _, lang := range langs {
			req := httptest.NewRequest(http.MethodGet, "/settings?tab="+tab+"&lang="+lang, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("GET tab=%s lang=%s: got HTTP %d", tab, lang, rr.Code)
			}
			html := rr.Body.String()
			if strings.Contains(html, "ULTRA_SECRET_SMTP_PASS") || strings.Contains(html, "ULTRA_SECRET_LIC_KEY") || strings.Contains(html, "ULTRA_SECRET_WH_SIGNING") {
				t.Fatalf("tab=%s leaked raw secret into HTML response!", tab)
			}
			if !strings.Contains(html, "gbk-cmd-palette") || !strings.Contains(html, "ui-skip-link") {
				t.Fatalf("tab=%s missing GoUILib v4 CommandPalette or SkipLink", tab)
			}

			rep := audit.FullAudit("settings-"+tab+"-"+lang, html, theme.DefaultManager, cat)
			if !rep.Pass() {
				t.Fatalf("GoUILib/v4 audit failed for tab=%s lang=%s:\n%s", tab, lang, rep.FormatText())
			}
		}
	}
}

func TestSettingsUISavePreservesExistingSecrets(t *testing.T) {
	initial := config.DefaultSettings()
	initial.Email.Enabled = true
	initial.Email.Host = "smtp.example.com"
	initial.Email.FromEmail = "noreply@bizflash.in"
	initial.Email.Password = "KEEP_ME_SECRET"

	kit, err := gobizkit.New(context.Background(), gobizkit.Options{
		Store: store.NewMemoryStore(initial),
	})
	if err != nil {
		t.Fatalf("gobizkit.New: %v", err)
	}

	ui := settingsui.New(kit)
	handler := ui.Handler()

	getRR := httptest.NewRecorder()
	handler.ServeHTTP(getRR, httptest.NewRequest(http.MethodGet, "/settings?tab=email", nil))
	cookies := getRR.Result().Cookies()
	var csrf string
	for _, c := range cookies {
		if c.Name == "gobizkit_csrf" {
			csrf = c.Value
		}
	}
	if csrf == "" {
		t.Fatalf("expected CSRF cookie on GET")
	}

	form := url.Values{}
	form.Set("csrf_token", csrf)
	form.Set("enabled", "on")
	form.Set("host", "smtp.updated.com")
	form.Set("port", "587")
	form.Set("encryption", "starttls")
	form.Set("fromEmail", "noreply@bizflash.in")
	form.Set("password", "")

	postReq := httptest.NewRequest(http.MethodPost, "/settings/save/email", strings.NewReader(form.Encode()))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postReq.AddCookie(&http.Cookie{Name: "gobizkit_csrf", Value: csrf})
	postRR := httptest.NewRecorder()
	handler.ServeHTTP(postRR, postReq)

	if postRR.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect on save, got %d", postRR.Code)
	}
	got := kit.Settings()
	if got.Email.Host != "smtp.updated.com" {
		t.Fatalf("expected updated host, got %q", got.Email.Host)
	}
	if got.Email.Password != "KEEP_ME_SECRET" {
		t.Fatalf("expected blank password submission to preserve existing secret, got %q", got.Email.Password)
	}
}
