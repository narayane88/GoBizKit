# GoBizKit — AI Assistant Usage Guide

Use this file as context when asking any AI coding assistant (Antigravity, Claude Code, Codex, Cursor, Copilot) to integrate **Email (SMTP)**, **WhatsApp (`wa.bizflash.in`)**, **License Manager (`bizflash.in`)**, and **reusable GoUILib settings pages** into a Go `1.26+` project.

---

## 1. Install & Module Boundary

```bash
go get github.com/narayane88/GoBizKit@v1.2.0
```

- **Module Path:** `github.com/narayane88/GoBizKit`
- **Core Packages (`config`, `store`, `email`, `whatsapp`, `licensing`, root):** Pure Go standard library — **zero `GoUILib` dependency**.
- **UI Package (`settingsui/`):** Imports `github.com/narayane88/GoUILib/v4` (`v4.0.0`) **strictly for rendering reusable settings UI**. Host projects that already use `GoUILib/v4` directly should pass their own `*theme.Manager`, `*i18n.Catalog`, and `*web.Renderer` (or v4 production `CSPNonce`, `StaticCSSURL`/`SRI`, `OnlyThemes`, `FontCSS`, `OnError`) into `settingsui.Options`.

---

## 2. Package Map

| Import Path | Key Entry Points |
| :--- | :--- |
| `github.com/narayane88/GoBizKit` | `New(ctx, Options)`, `Manager.Email()`, `Manager.WhatsApp()`, `Manager.License()`, `Manager.Settings()`, `Manager.SaveSettings()`, `Manager.UpdateSettings()` |
| `github.com/narayane88/GoBizKit/config` | `DefaultSettings()`, `Settings`, `EmailConfig`, `WhatsAppConfig`, `LicenseConfig`, `MaskSecret()` |
| `github.com/narayane88/GoBizKit/store` | `Store` interface, `NewFileStore(path, secret)`, `NewSQLStore(db, SQLOptions)`, `NewMemoryStore(initial)` |
| `github.com/narayane88/GoBizKit/email` | `NewClient(cfg)`, `Client.Send()`, `Client.SendTemplate()`, `Client.TestConnection()`, `Client.SendTest()`, `Client.Templates().Register()` |
| `github.com/narayane88/GoBizKit/whatsapp` | `NewClient(cfg)`, `AddDevice`, `EnsureDevice`, `GenerateDeviceName`, `ResolveDeviceName`, `ListDevices`, `GetDevice`, `GetDeviceQR`, `GetDeviceQRImage`, `DeleteDevice`, `GetDeviceSettings`, `UpdateDeviceSettings`, `TestDeviceWebhook`, `VerifyWebhookSignature`, `VerifyWebhookRequest`, `SendMessage`, `SendText`, `SendDocument`, `SendBulk`, `GetQueue`, `CancelQueue`, `GetHistory`, `MarkMessagesRead`, `SendInteractive`, `SendPoll`, `SendLocation`, `SendButtons`, `SendList`, `MessageAction`, `ReactToMessage`, `EditMessage`, `RevokeMessage`, `SendPresence`, `SetDisappearing`, `GroupsQuery`/`GroupsAction`, `NewslettersQuery`/`NewslettersAction`, `BusinessQuery`/`BusinessAction`, `PrivacyQuery`/`PrivacyAction`, `IdentityQuery`/`IdentityAction`, `CheckWhatsApp`, `ListServers`, `GetSubscription`, `NormalizePhone` |
| `github.com/narayane88/GoBizKit/licensing` | `NewManager(cfg, secret, onCache)`, `NewClient(cfg)`, `MachineID()`, `Hostname()`, `Activate`, `Validate`, `Deactivate`, `HasFeature`, `IsAMCActive`, `RequireValid`, `RequireFeature` |
| `github.com/narayane88/GoBizKit/settingsui` | `New(kit, Options)`, `UI.Handler()`, `UI.BuildState()`, `UI.RenderShell()`, `RenderTab()`, `OverviewPanel`, `EmailPanel`, `WhatsAppPanel`, `LicensePanel`, `RegisterI18n()`, `SettingsCSS`, `ClientScript()` |

---

## 3. Copy-Paste Integration Patterns

### A. Mount Standalone Settings Console (2 Lines)
```go
kit, err := gobizkit.New(ctx, gobizkit.Options{
	Store:                store.NewFileStore("./data/bizkit.enc.json", os.Getenv("BIZKIT_SECRET")),
	LicenseSigningSecret: os.Getenv("BIZKIT_LICENSE_SECRET"),
})
ui := settingsui.New(kit, settingsui.Options{
	BasePath:     "/admin/settings",
	AppName:      "Acme ERP",
	BackURL:      "/admin",
	DefaultTheme: "cobalt",
})
mux.Handle("/admin/settings", yourAdminAuth(ui.Handler()))
mux.Handle("/admin/settings/", yourAdminAuth(ui.Handler()))
```

### B. Embed Settings Panels Into an Existing `GoUILib/v4` App
```go
settingsui.RegisterI18n(myCatalog)

renderer := web.New(web.Options{
	Themes:    myThemes,
	Catalog:   myCatalog,
	CustomCSS: myAppCSS + "\n" + settingsui.SettingsCSS,
	CustomJS:  myAppJS + "\n" + settingsui.ClientScript("/settings"),
})

ui := settingsui.New(kit, settingsui.Options{
	BasePath: "/settings",
	Themes:   myThemes,
	Catalog:  myCatalog,
	Renderer: renderer,
})
// Mount POST/API routes via ui.Handler() OR render just the panel node:
state := ui.BuildState(r.Context(), settingsui.TabLicense, csrfToken, nil)
node := settingsui.RenderTab(state)
```

### C. WhatsApp (`wa.bizflash.in`) — Send Text & Media
```go
// Text message (10-digit Indian numbers auto-normalized to +91...)
res, err := kit.WhatsApp().SendText(ctx, "9960589622", "Payment received: ₹2,500")

// PDF / image attachment
res, err = kit.WhatsApp().SendMessage(ctx, whatsapp.SendMessageRequest{
	To:          "+919960589622",
	DeviceName:  "sales_01", // ALWAYS deviceName, NEVER deviceId!
	MediaURL:    "https://cdn.example.com/invoice-1042.pdf",
	FileName:    "invoice-1042.pdf",
	Caption:     "Invoice #1042 attached",
	MessageType: "document",
})

// Interactive poll, reactions, manual read receipts & webhook verification
_, err = kit.WhatsApp().SendPoll(ctx, "+919960589622", "Delivery slot?", []string{"Morning", "Evening"}, 1)
_, err = kit.WhatsApp().MarkMessagesRead(ctx, whatsapp.MarkReadRequest{
	Chat: "919960589622@s.whatsapp.net", MessageIDs: []string{"3EB0C767"}, ReceiptType: "read",
})
_, ev, err := whatsapp.VerifyWebhookRequest(r, kit.Settings().WhatsApp.WebhookSecret)
```

### D. License Manager (`bizflash.in`) — Activate, Feature Gate & AMC
```go
// First-time device activation
_, err := kit.License().Activate(ctx, licensing.ActivateRequest{})

// Periodic / startup validation (automatically falls back to HMAC-signed offline cache on network outage)
val, err := kit.License().Validate(ctx, licensing.ValidateRequest{})
if err != nil || !val.Valid {
	// Block protected app functionality
}

// Strict feature gating by unique FeatureKey (NEVER by display name)
if kit.License().HasFeature("FEAT_BIZERP_GST") {
	// Enable GST module
}

// Separate AMC check (perpetual software still runs when AMC expires)
if val.NeedsAMCRenewal() {
	// Show AMC renewal banner
}
```

### E. Email (SMTP) — Raw MIME Attachment & Template
```go
// Built-in template ("welcome", "license_key", "order_confirmation", "subscription_renewal", "payment_failed", "test_email")
err := kit.Email().SendTemplate(ctx, []string{"user@example.com"}, "order_confirmation", map[string]any{
	"OrderNumber": "ORD-2026-0042",
	"Total":       "₹4,999",
	"OrderURL":    "https://app.example.com/orders/42",
})

// Custom email with PDF attachment
err = kit.Email().Send(ctx, email.Message{
	To:       []string{"user@example.com"},
	Subject:  "Invoice #1042 — बीजफ्लॅश",
	HTMLBody: "<p>Please find your invoice attached.</p>",
	TextBody: "Please find your invoice attached.",
	Attachments: []email.Attachment{
		{Filename: "invoice-1042.pdf", Content: pdfBytes},
	},
})
```

---

## 4. Critical API Rules & Gotchas (Already Handled by GoBizKit)

1. **WhatsApp `deviceName` vs `deviceId`:** `POST /api/v1/messages/send` and `/bulk` require `deviceName` (not `deviceId`). Always pass `device.EffectiveName()`.
2. **WhatsApp E.164 Phone Format:** `wa.bizflash.in` enforces `^\+[1-9]\d{1,14}$`. `whatsapp.Client` calls `NormalizePhone()` automatically using `DefaultCountryCode` (`+91`).
3. **WhatsApp QR Rendering:** `qr.DataURI()` already returns `data:image/png;base64,...` — place directly in `<img src="...">`; never re-encode through a QR generator.
4. **License `bizflash.in` Zod Strictness:** Do not serialize `null` for optional fields like `metadata`; `licensing.Client` omits empty fields automatically.
5. **License Feature Gating:** Always check `HasFeature("FEAT_...")` using the unique `featureKey`, never display names.
6. **Secret Safety in UI:** `settingsui` never outputs raw passwords, API keys, or license keys into HTML `<input value="...">`. Leaving a password field blank during save preserves the stored encrypted secret.
7. **Middleware-Agnostic Settings Handler:** `settingsui.Handler()` enforces CSRF tokens on all POSTs, and intentionally leaves authentication to the host app so you can wrap it with your own admin auth/session middleware.
