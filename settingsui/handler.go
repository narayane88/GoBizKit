package settingsui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	gobizkit "github.com/narayane88/GoBizKit"
	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/licensing"
	"github.com/narayane88/GoBizKit/whatsapp"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

const csrfCookieName = "gobizkit_csrf"

// Options customizes the reusable GoBizKit settings UI.
// Host apps already using GoUILib/v4 directly may pass their own Themes, Catalog,
// and Renderer (or production GoUILib/v4 web.Options like CSPNonce, StaticCSSURL/SRI,
// OnlyThemes, FontCSS, and OnError) so styling, security, and cookies remain unified.
type Options struct {
	BasePath     string                          // URL mount prefix, default "/settings"
	AppName      string                          // Brand title in Navbar, default "GoBizKit Settings"
	BackURL      string                          // Optional "Back to App" button URL
	BackLabel    string                          // Optional custom back label
	DefaultTheme string                          // Optional GoUILib theme ID (e.g. "cobalt", "studio", "dusk", "auto")
	GoogleFonts  bool                            // Opt-in Noto Sans Devanagari + Inter CDN
	FontCSS      string                          // Optional self-hosted @font-face CSS (GoUILib v4)
	CSPNonce     string                          // Optional CSP nonce on inline <style>/<script> (GoUILib v4)
	StaticCSSURL string                          // Optional external immutable CSS URL (GoUILib v4 assets.WriteStaticDir)
	StaticJSURL  string                          // Optional external immutable JS URL (GoUILib v4 assets.WriteStaticDir)
	StaticCSSSRI string                          // Optional integrity="sha384-..." for StaticCSSURL
	StaticJSSRI  string                          // Optional integrity="sha384-..." for StaticJSURL
	OnlyThemes   []string                        // Optional curated theme ID subset emitted in CSS
	OnError      func(req *http.Request, err error) // Optional structured logging hook
	Themes       *theme.Manager                  // Optional host-owned GoUILib/v4 theme.Manager
	Catalog      *i18n.Catalog                   // Optional host-owned GoUILib/v4 i18n.Catalog
	Renderer     *web.Renderer                   // Optional host-owned GoUILib/v4 web.Renderer
}

// UI exposes both a standalone mountable http.Handler and embeddable GoUILib/v4 panels.
type UI struct {
	kit      *gobizkit.Manager
	opts     Options
	themes   *theme.Manager
	catalog  *i18n.Catalog
	renderer *web.Renderer
}

// New creates a reusable settings UI controller backed by kit.
func New(kit *gobizkit.Manager, opts ...Options) *UI {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	o.BasePath = strings.TrimRight(strings.TrimSpace(o.BasePath), "/")
	if o.BasePath == "" {
		o.BasePath = "/settings"
	}
	if o.AppName == "" {
		o.AppName = "GoBizKit Settings"
	}
	themes := ensureThemes(o.Themes, o.DefaultTheme)
	if o.DefaultTheme == "" && o.Themes == nil {
		deals := themes.Deal("fintech developer ledger console", 1)
		if len(deals) > 0 {
			themes.SetDefault(deals[0].Theme.ID)
		}
	}
	cat := ensureCatalog(o.Catalog)
	renderer := o.Renderer
	if renderer == nil {
		renderer = web.New(web.Options{
			Themes:       themes,
			Catalog:      cat,
			GoogleFonts:  o.GoogleFonts,
			FontCSS:      o.FontCSS,
			CSPNonce:     o.CSPNonce,
			StaticCSSURL: o.StaticCSSURL,
			StaticJSURL:  o.StaticJSURL,
			StaticCSSSRI: o.StaticCSSSRI,
			StaticJSSRI:  o.StaticJSSRI,
			OnlyThemes:   o.OnlyThemes,
			OnError:      o.OnError,
			CustomCSS:    SettingsCSS,
			CustomJS:     ClientScript(o.BasePath),
			CSRFTokenFn: func(req *http.Request) string {
				if req == nil {
					return ""
				}
				if c, err := req.Cookie(csrfCookieName); err == nil {
					return c.Value
				}
				return ""
			},
		})
	}
	return &UI{
		kit:      kit,
		opts:     o,
		themes:   themes,
		catalog:  cat,
		renderer: renderer,
	}
}

// Renderer returns the underlying GoUILib/v4 web.Renderer.
func (u *UI) Renderer() *web.Renderer { return u.renderer }

// BuildState assembles live PageState for a given tab — useful when embedding
// RenderTab(state) directly inside a host GoUILib/v4 Web or Desktop app.
func (u *UI) BuildState(ctx context.Context, tab Tab, csrfToken string, flash *FlashMessage) PageState {
	s := u.kit.Settings()
	licClient := u.kit.License().Client()
	st := PageState{
		BasePath:     u.opts.BasePath,
		ActiveTab:    tab,
		CSRFToken:    csrfToken,
		Settings:     s,
		Flash:        flash,
		MachineID:    licClient.EffectiveMachineID(),
		Hostname:     licClient.EffectiveHostname(),
		LicenseState: u.kit.License().Status(),
	}

	if (tab == TabOverview || tab == TabWhatsApp) && s.WhatsApp.HasAPIKey() {
		waCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		wa := u.kit.WhatsApp()
		if devs, err := wa.ListDevices(waCtx, ""); err == nil {
			st.WADevices = devs
		} else {
			st.WAErr = err.Error()
		}
		if tab == TabWhatsApp {
			if srvs, err := wa.ListServers(waCtx, "active", true); err == nil {
				st.WAServers = srvs
			}
			if sub, err := wa.GetSubscription(waCtx); err == nil {
				st.WASubscription = sub
			}
			if q, err := wa.GetQueue(waCtx, whatsapp.QueueFilter{Limit: 25}); err == nil {
				st.WAQueue = q
			}
			if h, err := wa.GetHistory(waCtx, whatsapp.HistoryFilter{Limit: 20}); err == nil {
				st.WAHistory = h
			}
		}
	}
	return st
}

// Handler returns a middleware-agnostic http.Handler ready to mount at BasePath:
//
//	mux.Handle("/settings/", ui.Handler())
//	mux.Handle("/settings", ui.Handler())
func (u *UI) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, u.opts.BasePath)
		if rel == "" {
			rel = "/"
		}
		switch {
		case r.Method == http.MethodGet && (rel == "/" || rel == "/overview" || rel == "/email" || rel == "/whatsapp" || rel == "/license"):
			u.handlePage(w, r, rel)
		case r.Method == http.MethodPost && rel == "/save/email":
			u.handleSaveEmail(w, r)
		case r.Method == http.MethodPost && rel == "/save/whatsapp":
			u.handleSaveWhatsApp(w, r)
		case r.Method == http.MethodPost && rel == "/save/license":
			u.handleSaveLicense(w, r)
		case r.Method == http.MethodPost && rel == "/api/email/test-connection":
			u.handleAPIEmailTestConn(w, r)
		case r.Method == http.MethodPost && rel == "/api/email/send-test":
			u.handleAPIEmailSendTest(w, r)
		case r.Method == http.MethodGet && rel == "/api/whatsapp/qr":
			u.handleAPIWhatsAppQR(w, r)
		case r.Method == http.MethodGet && rel == "/api/whatsapp/device-status":
			u.handleAPIWhatsAppDeviceStatus(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/devices/add":
			u.handleAPIWhatsAppAddDevice(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/devices/delete":
			u.handleAPIWhatsAppDeleteDevice(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/send-test":
			u.handleAPIWhatsAppSendTest(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/check-number":
			u.handleAPIWhatsAppCheckNumber(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/settings/sync":
			u.handleAPIWhatsAppSyncSettings(w, r)
		case r.Method == http.MethodPost && rel == "/api/whatsapp/webhook/test":
			u.handleAPIWhatsAppTestWebhook(w, r)
		case r.Method == http.MethodPost && rel == "/api/license/activate":
			u.handleAPILicenseActivate(w, r)
		case r.Method == http.MethodPost && rel == "/api/license/validate":
			u.handleAPILicenseValidate(w, r)
		case r.Method == http.MethodPost && rel == "/api/license/deactivate":
			u.handleAPILicenseDeactivate(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

func (u *UI) handlePage(w http.ResponseWriter, r *http.Request, rel string) {
	tab := parseTab(rel, r.URL.Query().Get("tab"))
	token := u.ensureCSRF(w, r)

	var flash *FlashMessage
	if msg := r.URL.Query().Get("saved"); msg == "1" {
		flash = &FlashMessage{Tone: "success", Title: "Saved", Message: "Settings saved and applied live."}
	} else if errMsg := r.URL.Query().Get("err"); errMsg != "" {
		flash = &FlashMessage{Tone: "danger", Title: "Validation Error", Message: errMsg}
	}

	st := u.BuildState(r.Context(), tab, token, flash)
	rctx := u.renderer.ContextFromRequest(r)
	syncGoUILibCookies(w, r, rctx)

	title := u.opts.AppName + " — " + tabTitle(rctx, tab)
	doc, err := u.renderer.RenderPage(rctx, title, u.RenderShell(st))
	if err != nil {
		if u.opts.OnError != nil {
			u.opts.OnError(r, err)
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(doc))
}

func (u *UI) handleSaveEmail(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		http.Error(w, "invalid CSRF token", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=email&err=Invalid+form", http.StatusSeeOther)
		return
	}
	err := u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
		s.Email.Enabled = r.FormValue("enabled") != ""
		s.Email.Host = r.FormValue("host")
		if p, err := strconv.Atoi(r.FormValue("port")); err == nil && p > 0 {
			s.Email.Port = p
		}
		s.Email.Encryption = config.EncryptionMode(r.FormValue("encryption"))
		if t, err := strconv.Atoi(r.FormValue("timeoutSeconds")); err == nil && t > 0 {
			s.Email.TimeoutSeconds = t
		}
		s.Email.Username = r.FormValue("username")
		if r.FormValue("clearPassword") == "1" {
			s.Email.Password = ""
		} else if pw := r.FormValue("password"); pw != "" {
			s.Email.Password = pw
		}
		s.Email.FromName = r.FormValue("fromName")
		s.Email.FromEmail = r.FormValue("fromEmail")
		s.Email.ReplyTo = r.FormValue("replyTo")
		s.Email.InsecureSkipVerify = r.FormValue("insecureSkipVerify") == "1"
	})
	if err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=email&err="+urlQueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, u.opts.BasePath+"?tab=email&saved=1", http.StatusSeeOther)
}

func (u *UI) handleSaveWhatsApp(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		http.Error(w, "invalid CSRF token", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=whatsapp&err=Invalid+form", http.StatusSeeOther)
		return
	}
	hadKey := u.kit.Settings().WhatsApp.HasAPIKey()
	newKey := strings.TrimSpace(r.FormValue("apiKey"))
	clearKey := r.FormValue("clearApiKey") == "1"

	err := u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
		enabled := r.FormValue("enabled") != ""
		// Auto-enable on first-time API key entry so sending works immediately.
		if !hadKey && newKey != "" && !clearKey {
			enabled = true
		}
		s.WhatsApp.Enabled = enabled
		s.WhatsApp.BaseURL = r.FormValue("baseUrl")
		if clearKey {
			s.WhatsApp.APIKey = ""
		} else if newKey != "" {
			s.WhatsApp.APIKey = newKey
		}
		s.WhatsApp.DefaultDeviceName = r.FormValue("defaultDeviceName")
		s.WhatsApp.DefaultServerID = r.FormValue("defaultServerId")
		s.WhatsApp.DefaultCountryCode = r.FormValue("defaultCountryCode")
		s.WhatsApp.AutoMarkRead = r.FormValue("autoMarkRead") != ""
		s.WhatsApp.WebhookURL = r.FormValue("webhookUrl")
		if r.FormValue("clearWebhookSecret") == "1" {
			s.WhatsApp.WebhookSecret = ""
		} else if ws := strings.TrimSpace(r.FormValue("webhookSecret")); ws != "" {
			s.WhatsApp.WebhookSecret = ws
		}
		if t, err := strconv.Atoi(r.FormValue("timeoutSeconds")); err == nil && t > 0 {
			s.WhatsApp.TimeoutSeconds = t
		}
	})
	if err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=whatsapp&err="+urlQueryEscape(err.Error()), http.StatusSeeOther)
		return
	}

	// Best-effort: if API key is configured and DefaultDeviceName is blank, auto-bind first CONNECTED device.
	cur := u.kit.Settings()
	if cur.WhatsApp.HasAPIKey() && strings.TrimSpace(cur.WhatsApp.DefaultDeviceName) == "" {
		probeCtx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		if dn, derr := u.kit.WhatsApp().ResolveDeviceName(probeCtx, ""); derr == nil && dn != "" {
			_ = u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
				if strings.TrimSpace(s.WhatsApp.DefaultDeviceName) == "" {
					s.WhatsApp.DefaultDeviceName = dn
				}
			})
		}
		cancel()
	}

	http.Redirect(w, r, u.opts.BasePath+"?tab=whatsapp&saved=1", http.StatusSeeOther)
}

func (u *UI) handleSaveLicense(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		http.Error(w, "invalid CSRF token", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=license&err=Invalid+form", http.StatusSeeOther)
		return
	}
	err := u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
		s.License.Enabled = r.FormValue("enabled") != ""
		s.License.BaseURL = r.FormValue("baseUrl")
		s.License.ProductID = r.FormValue("productId")
		if r.FormValue("clearLicenseKey") == "1" {
			s.License.LicenseKey = ""
			s.License.CachedSnapshot = ""
		} else if k := r.FormValue("licenseKey"); k != "" {
			s.License.LicenseKey = k
		}
		if g, err := strconv.Atoi(r.FormValue("offlineGraceHours")); err == nil && g >= 0 {
			s.License.OfflineGraceHours = g
		}
		if iv, err := strconv.Atoi(r.FormValue("validateIntervalMinutes")); err == nil && iv > 0 {
			s.License.ValidateIntervalMn = iv
		}
		s.License.MachineIDOverride = r.FormValue("machineIdOverride")
		s.License.HostnameOverride = r.FormValue("hostnameOverride")
	})
	if err != nil {
		http.Redirect(w, r, u.opts.BasePath+"?tab=license&err="+urlQueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, u.opts.BasePath+"?tab=license&saved=1", http.StatusSeeOther)
}

func (u *UI) handleAPIEmailTestConn(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	if err := u.kit.Email().TestConnection(r.Context()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "SMTP connection and authentication succeeded."})
}

func (u *UI) handleAPIEmailSendTest(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	if err := u.kit.Email().SendTest(r.Context(), req.To, req.Subject, req.Note); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": fmt.Sprintf("Test email sent to %s.", req.To)})
}

func (u *UI) handleAPIWhatsAppQR(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	qr, err := u.kit.WhatsApp().GetDeviceQR(r.Context(), id, 256)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"deviceId":  qr.DeviceID,
		"status":    qr.Status,
		"dataUri":   qr.DataURI(),
		"expiresAt": qr.ExpiresAt,
	})
}

func (u *UI) handleAPIWhatsAppDeviceStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	dev, err := u.kit.WhatsApp().GetDevice(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	// When a device connects via QR pairing, ensure DefaultDeviceName & Enabled are ready immediately.
	if strings.EqualFold(dev.Status, "CONNECTED") && dev.EffectiveName() != "" {
		cur := u.kit.Settings()
		if strings.TrimSpace(cur.WhatsApp.DefaultDeviceName) == "" || !cur.WhatsApp.Enabled {
			_ = u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
				if strings.TrimSpace(s.WhatsApp.DefaultDeviceName) == "" {
					s.WhatsApp.DefaultDeviceName = dev.EffectiveName()
				}
				if s.WhatsApp.HasAPIKey() {
					s.WhatsApp.Enabled = true
				}
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"deviceId":    dev.EffectiveID(),
		"deviceName":  dev.EffectiveName(),
		"status":      dev.Status,
		"phoneNumber": dev.PhoneNumber,
	})
}

func (u *UI) handleAPIWhatsAppAddDevice(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var payload struct {
		whatsapp.AddDeviceRequest
		SetAsDefault *bool `json:"setAsDefault,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	if strings.TrimSpace(payload.DeviceName) == "" {
		payload.DeviceName = whatsapp.GenerateDeviceName()
	}
	res, err := u.kit.WhatsApp().AddDevice(r.Context(), payload.AddDeviceRequest)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	wantDefault := (payload.SetAsDefault != nil && *payload.SetAsDefault) || strings.TrimSpace(u.kit.Settings().WhatsApp.DefaultDeviceName) == ""
	if wantDefault && res.DeviceName != "" {
		_ = u.kit.UpdateSettings(r.Context(), func(s *config.Settings) {
			s.WhatsApp.DefaultDeviceName = res.DeviceName
			if s.WhatsApp.HasAPIKey() {
				s.WhatsApp.Enabled = true
			}
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"deviceId":   res.DeviceID,
		"deviceName": res.DeviceName,
		"status":     res.Status,
		"dataUri":    res.QR.DataURI(),
	})
}

func (u *UI) handleAPIWhatsAppDeleteDevice(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	res, err := u.kit.WhatsApp().DeleteDevice(r.Context(), req.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": res})
}

func (u *UI) handleAPIWhatsAppSendTest(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req whatsapp.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	res, err := u.kit.WhatsApp().SendMessage(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"messageId":        res.MessageID,
		"queueId":          res.QueueID,
		"status":           res.Status,
		"remainingCredits": res.RemainingCredits,
	})
}

func (u *UI) handleAPIWhatsAppCheckNumber(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req struct {
		PhoneNumber string `json:"phoneNumber"`
		DeviceName  string `json:"deviceName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	res, err := u.kit.WhatsApp().CheckWhatsApp(r.Context(), req.DeviceName, req.PhoneNumber)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"phoneNumber":     res.PhoneNumber,
		"isOnWhatsApp":    res.IsOnWhatsApp,
		"jid":             res.JID,
		"businessAccount": res.BusinessAccount,
	})
}

func (u *UI) handleAPIWhatsAppSyncSettings(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req struct {
		DeviceName string `json:"deviceName"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	cfg := u.kit.Settings().WhatsApp
	autoRead := cfg.AutoMarkRead
	whURL := cfg.WebhookURL
	upd := whatsapp.UpdateDeviceSettingsRequest{
		AutoMarkRead: &autoRead,
		WebhookURL:   &whURL,
	}
	if cfg.WebhookSecret != "" {
		sec := cfg.WebhookSecret
		upd.WebhookSecret = &sec
	}
	res, err := u.kit.WhatsApp().UpdateDeviceSettings(r.Context(), req.DeviceName, upd)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"deviceId":         res.DeviceID,
		"deviceName":       res.DeviceName,
		"autoMarkRead":     res.AutoMarkRead,
		"webhookUrl":       res.WebhookURL,
		"hasWebhookSecret": res.HasWebhookSecret,
		"syncedToServer":   res.SyncedToServer,
		"serverError":      res.ServerError,
	})
}

func (u *UI) handleAPIWhatsAppTestWebhook(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	var req struct {
		DeviceName string `json:"deviceName"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	res, err := u.kit.WhatsApp().TestDeviceWebhook(r.Context(), req.DeviceName)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"success":    res.Success,
		"targetUrl":  res.TargetURL,
		"statusCode": res.StatusCode,
		"latencyMs":  res.LatencyMs,
		"error":      res.Error,
	})
}

func (u *UI) handleAPILicenseActivate(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	res, err := u.kit.License().Activate(r.Context(), licensing.ActivateRequest{})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !res.Success {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": res.Message})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": res.Message, "data": res})
}

func (u *UI) handleAPILicenseValidate(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	res, err := u.kit.License().Validate(r.Context(), licensing.ValidateRequest{})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"valid":   res.Valid,
		"message": res.Message,
		"data":    res,
	})
}

func (u *UI) handleAPILicenseDeactivate(w http.ResponseWriter, r *http.Request) {
	if !u.verifyCSRF(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid CSRF token"})
		return
	}
	res, err := u.kit.License().Deactivate(r.Context(), licensing.DeactivateRequest{})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !res.Success {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": res.Message})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": res.Message})
}

func (u *UI) ensureCSRF(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(csrfCookieName); err == nil && len(c.Value) >= 32 {
		return c.Value
	}
	var b [24]byte
	_, _ = rand.Read(b[:])
	token := hex.EncodeToString(b[:])
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7,
	})
	return token
}

func (u *UI) verifyCSRF(r *http.Request) bool {
	c, err := r.Cookie(csrfCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	got := r.Header.Get("X-GoBizKit-CSRF")
	if got == "" {
		got = r.Header.Get("X-CSRF-Token")
	}
	if got == "" {
		_ = r.ParseForm()
		got = r.FormValue("csrf_token")
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(got)) == 1
}

func parseTab(rel, queryTab string) Tab {
	raw := strings.ToLower(strings.TrimSpace(queryTab))
	if raw == "" {
		raw = strings.TrimPrefix(strings.ToLower(rel), "/")
	}
	switch Tab(raw) {
	case TabEmail:
		return TabEmail
	case TabWhatsApp:
		return TabWhatsApp
	case TabLicense:
		return TabLicense
	default:
		return TabOverview
	}
}

func tabTitle(ctx *core.RenderContext, t Tab) string {
	switch t {
	case TabEmail:
		return ctx.T("bizkit.nav.email", "Email (SMTP)")
	case TabWhatsApp:
		return ctx.T("bizkit.nav.whatsapp", "WhatsApp")
	case TabLicense:
		return ctx.T("bizkit.nav.license", "License")
	default:
		return ctx.T("bizkit.nav.overview", "Overview")
	}
}

func syncGoUILibCookies(w http.ResponseWriter, r *http.Request, ctx *core.RenderContext) {
	if r.URL.Query().Get("theme") != "" {
		http.SetCookie(w, &http.Cookie{Name: "gouilib_theme", Value: ctx.Theme(), Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
	}
	if r.URL.Query().Get("lang") != "" {
		http.SetCookie(w, &http.Cookie{Name: "gouilib_lang", Value: ctx.Lang(), Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
	}
	if r.URL.Query().Get("digits") != "" {
		v := "0"
		if ctx.DevanagariDigits {
			v = "1"
		}
		http.SetCookie(w, &http.Cookie{Name: "gouilib_digits", Value: v, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
	}
	if d := r.URL.Query().Get("density"); d == "compact" || d == "comfortable" || d == "spacious" {
		http.SetCookie(w, &http.Cookie{Name: "gouilib_density", Value: d, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func urlQueryEscape(s string) string {
	r := strings.NewReplacer(" ", "+", "&", "%26", "?", "%3F", "=", "%3D", "#", "%23")
	return r.Replace(s)
}
