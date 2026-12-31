<div align="center">

<img src="docs/hero-banner.svg" alt="GoBizKit — Installable Go Library for Email, WhatsApp, License Manager & Reusable Settings Pages" width="100%" />

<p>
  <a href="https://github.com/narayane88/GoBizKit/releases/latest"><img src="https://img.shields.io/github/v/release/narayane88/GoBizKit?color=0ea5e9&label=release&style=flat-square" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/Core_SDK-Pure_Stdlib-16a34a?style=flat-square" alt="Pure Stdlib Core" />
  <img src="https://img.shields.io/badge/Settings_UI-GoUILib_v4.2.0-7c3aed?style=flat-square" alt="GoUILib v4.2.0" />
  <img src="https://img.shields.io/badge/Languages-EN_%7C_%E0%A4%B9%E0%A4%BF%E0%A4%A8%E0%A5%8D%E0%A4%A6%E0%A5%80_%7C_%E0%A4%AE%E0%A4%B0%E0%A4%BE%E0%A4%A0%E0%A5%80-ec4899?style=flat-square" alt="EN HI MR" />
  <img src="https://img.shields.io/badge/License-MIT-64748b?style=flat-square" alt="MIT License" />
</p>

<p>
  <strong>GoBizKit</strong> is an installable Go <code>1.26+</code> library combining <strong>SMTP Email</strong>, <strong>WhatsApp Gateway (<code>wa.bizflash.in</code>)</strong>, and <strong>License &amp; AMC Management (<code>bizflash.in</code>)</strong> with <strong>AES-256-GCM encrypted persistence</strong> and modern, responsive, multilingual <strong>reusable settings pages</strong> powered by <a href="https://github.com/narayane88/GoUILib/releases/tag/v4.2.0">GoUILib v4.2.0</a>.
</p>

<p>
  <a href="#install"><strong>Install</strong></a> ·
  <a href="#visual-guide--reusable-settings-pages"><strong>Visual Guide</strong></a> ·
  <a href="#architecture"><strong>Architecture</strong></a> ·
  <a href="#quick-start"><strong>Quick Start</strong></a> ·
  <a href="#embedding-into-your-own-gouilib-project"><strong>Embed in GoUILib</strong></a> ·
  <a href="AI_USAGE.md"><strong>AI Guide</strong></a> ·
  <a href="CHANGELOG.md"><strong>Changelog</strong></a>
</p>

</div>

---

## Install

Requires **Go `1.26+`**. Core packages (`config`, `store`, `email`, `whatsapp`, `licensing`) use the **Go standard library only**. `github.com/narayane88/GoUILib/v4` (`v4.2.0`) is imported **strictly inside `settingsui/`** for UI rendering — never vendored or copied — so your project continues using `GoUILib/v4` directly.

```bash
go get github.com/narayane88/GoBizKit@v1.2.0
```

---

## Visual Guide — Reusable Settings Pages

Mount all 4 responsive settings pages in two lines (`mux.Handle("/settings/", ui.Handler())`) or embed individual `core.Node` panels inside your own `GoUILib/v4` Web or Desktop app. Every page adapts cleanly across **58 WCAG-verified themes** (plus `auto` system mode), **383 SVG icons**, **`@layer` + `@container` + `oklch()` CSS**, **`Ctrl+K` Command Palette**, **Density Switcher**, **320px–4K screens**, and **English / हिन्दी / मराठी** with optional Devanagari digits (`०-९`).

### 1. Unified System & Integration Health (`Overview` — Cobalt Theme)
Live health cockpit showing SMTP status, WhatsApp connected devices, license validity, AMC coverage, and encrypted security posture.

<img src="docs/screenshots/overview-settings.png" alt="GoBizKit Overview settings page in Cobalt theme" width="100%" />

### 2. Email (SMTP) Configuration & Live Diagnostics (`Email` — Studio Theme)
STARTTLS (`587`) / SMTPS (`465`) / Plain configuration, one-click provider presets (Gmail, Outlook/M365, Zoho India, Hostinger, Mailpit), encrypted masked passwords, **Test Connection**, **Send Test Email**, and 6 built-in transactional templates.

<img src="docs/screenshots/email-settings.png" alt="GoBizKit Email SMTP settings page in Studio theme" width="100%" />

### 3. WhatsApp Gateway & Live QR Pairing (`WhatsApp` — Cobalt Theme)
Full `https://wa.bizflash.in` `/api/v1/*` console with active package & pure-SVG `charts.MeterBar` credit quota gauge, Bearer API key management, auto-detecting default device dropdown, collapsible Advanced Options, live device table with **Add Device** (auto-naming) & **Scan QR** auto-polling modal, WhatsApp number checker, test sender, and delivery history.

<img src="docs/screenshots/whatsapp-settings.png" alt="GoBizKit WhatsApp wa.bizflash.in settings page in Cobalt theme" width="100%" />

### 4. License Manager, AMC & Feature Keys (`License` — Dusk Dark Theme)
Full `https://bizflash.in` console with zero-CGo hardware **Machine ID** copy box, **Activate / Validate / Deactivate** controls, expiry metrics & pure-SVG `charts.MeterBar` activation seat gauge, AMC renewal alerts, HMAC-signed offline grace window, and unlocked `FEAT_*` feature ledger.

<img src="docs/screenshots/license-settings.png" alt="GoBizKit License Manager bizflash.in settings page in Dusk dark theme" width="100%" />

### 5. Mobile-First Responsive & Marathi Devanagari (`मराठी` — Dracula Theme)
Compact `LanguageIconMenu` + `ThemeIconMenu`, Devanagari numeral toggle (`०-९`), stacked mobile cards, and thumb-friendly fixed `BottomNav` (auto-tucks when virtual keyboard opens).

<div align="center">
  <img src="docs/screenshots/marathi-mobile.png" alt="GoBizKit mobile settings page in Marathi with Dracula theme" width="380" />
</div>

---

## Architecture

<div align="center">
  <img src="docs/architecture.svg" alt="GoBizKit Modular Architecture Diagram" width="100%" />
</div>

| Package | Dependencies | Responsibility |
| :--- | :---: | :--- |
| `github.com/narayane88/GoBizKit` | Stdlib only | Unified `Manager` facade with hot-reload across Email, WhatsApp, and License clients |
| `github.com/narayane88/GoBizKit/config` | Stdlib only | Typed `Settings`, `EmailConfig`, `WhatsAppConfig`, `LicenseConfig`, validation & secret masking |
| `github.com/narayane88/GoBizKit/store` | Stdlib only | Pluggable `Store` interface, AES-256-GCM `FileStore`, `database/sql` `SQLStore`, `MemoryStore` |
| `github.com/narayane88/GoBizKit/email` | Stdlib only | Pure Go SMTP (STARTTLS/SMTPS/Plain, AUTH PLAIN/LOGIN), MIME + attachments, UTF-8/Devanagari subjects, 6 templates |
| `github.com/narayane88/GoBizKit/whatsapp` | Stdlib only | Complete `wa.bizflash.in` `/api/v1/*` client (all 21 endpoints: devices, QR, send/bulk/queue/history, domain webhooks + HMAC verification, read receipts, interactive messages, actions, groups, newsletters, business, privacy, identity), E.164 normalizer |
| `github.com/narayane88/GoBizKit/licensing` | Stdlib only | Complete `bizflash.in` client (`/api/licenses/*` & `/api/v1/validate`), zero-CGo `MachineID()`, `HasFeature("FEAT_*")`, AMC helpers, HMAC-signed offline grace cache, HTTP middlewares |
| `github.com/narayane88/GoBizKit/settingsui` | `GoUILib/v4@v4.2.0` | Reusable standalone `http.Handler` + embeddable `core.Node` panels (`OverviewPanel`, `EmailPanel`, `WhatsAppPanel`, `LicensePanel`), `Ctrl+K` CommandPalette, `DensitySwitcher`, `charts.MeterBar`, CSRF, CSP/SRI options, EN/HI/MR i18n |

---

## Quick Start

### 1. Initialize GoBizKit & Mount Reusable Settings Pages

```go
package main

import (
	"context"
	"log"
	"net/http"

	gobizkit "github.com/narayane88/GoBizKit"
	"github.com/narayane88/GoBizKit/settingsui"
	"github.com/narayane88/GoBizKit/store"
)

func main() {
	ctx := context.Background()

	// Persist credentials encrypted at rest with AES-256-GCM
	kit, err := gobizkit.New(ctx, gobizkit.Options{
		Store:                store.NewFileStore("./bizkit-settings.enc.json", "replace-with-env-secret"),
		LicenseSigningSecret: "replace-with-license-hmac-secret",
	})
	if err != nil {
		log.Fatal(err)
	}

	ui := settingsui.New(kit, settingsui.Options{
		BasePath:     "/settings",
		AppName:      "My ERP Console",
		BackURL:      "/",
		DefaultTheme: "cobalt",
	})

	mux := http.NewServeMux()
	// Wrap ui.Handler() with your own admin authentication middleware
	mux.Handle("/settings", ui.Handler())
	mux.Handle("/settings/", ui.Handler())

	log.Println("Settings ready at http://localhost:8080/settings")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 2. Send Email, Send WhatsApp & Check License Feature Keys

```go
// Send a templated email
_ = kit.Email().SendTemplate(ctx, []string{"customer@example.com"}, "license_key", map[string]any{
	"ProductName": "BizERP Pro",
	"LicenseKey":  "BF-PRO-2026-9941-XZ88",
	"ExpiryDate":  "2027-12-27",
})

// Send a WhatsApp message via wa.bizflash.in (auto-normalizes 10-digit Indian numbers to +91...)
res, err := kit.WhatsApp().SendText(ctx, "9960589622", "Your invoice #INV-1042 is ready!")
if err == nil {
	log.Printf("Queued %s · Remaining credits: %d", res.QueueID, res.RemainingCredits)
}

// Validate license & gate modules strictly by unique FeatureKey (FEAT_*)
val, err := kit.License().Validate(ctx, licensing.ValidateRequest{})
if err == nil && val.HasFeature("FEAT_BIZERP_GST") {
	// Enable GST & E-Invoicing module
}
if val != nil && val.NeedsAMCRenewal() {
	// Show AMC renewal banner without blocking perpetual core software
}
```

### 3. Protect HTTP Routes with License Middleware

```go
mux.Handle("/api/gst/", licensing.RequireFeature(kit.License(), "FEAT_BIZERP_GST", nil)(gstHandler))
```

---

## Embedding Into Your Own `GoUILib/v4` Project

If your project already uses `github.com/narayane88/GoUILib/v4` directly, pass your own `*theme.Manager`, `*i18n.Catalog`, and `*web.Renderer` (or v4 production options like `CSPNonce`, `StaticCSSURL`/`StaticCSSSRI`, `OnlyThemes`, `FontCSS`, `OnError`) to `settingsui.New(...)`, and embed any panel directly inside your existing Navbar/Sidebar or Desktop window:

```go
settingsui.RegisterI18n(myCatalog)

ui := settingsui.New(kit, settingsui.Options{
	BasePath: "/admin/settings",
	Themes:   myThemeManager,
	Catalog:  myCatalog,
	Renderer: myWebRenderer, // include settingsui.SettingsCSS & settingsui.ClientScript("/admin/settings")
})

// Embed just the WhatsApp panel inside your own layout:
state := ui.BuildState(r.Context(), settingsui.TabWhatsApp, csrfToken, nil)
panelNode := settingsui.RenderTab(state) // returns core.Node
```

---

## Run the Interactive Preview Demo

```bash
# Seeded preview mode (no real credentials required to explore all 4 settings pages)
go run ./examples/demo --mode=web --addr=:8090 --seed-demo

# Standalone Desktop window mode (zero CGo via GoUILib/render/desktop)
go run ./examples/demo --mode=desktop --seed-demo
```

---

## AI Assistant Support

- **[AI_USAGE.md](AI_USAGE.md)** — Complete package map, copy-paste Go snippets, and `wa.bizflash.in` / `bizflash.in` integration gotchas.
- **[AGENTS.md](AGENTS.md)** — Repository architecture rules & verification commands for Claude Code, Codex, Cursor, OpenCode, and Antigravity.
- **[skills/gobizkit/SKILL.md](skills/gobizkit/SKILL.md)** — Drop-in agent skill for integrating GoBizKit into any Go project.
- **[CHANGELOG.md](CHANGELOG.md)** — Full version history.
