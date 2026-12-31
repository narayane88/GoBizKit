# Changelog

All notable changes to **GoBizKit** (`github.com/narayane88/GoBizKit`) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.2.0] - 2026-12-31

### Added — Full HyperMeow v2 WhatsApp Endpoints, Domain Webhooks & Read-Receipt Control
- **Device Settings & Real-Time Domain Webhooks (`whatsapp/webhooks.go`, `config/`, `store/`)**:
  - Added `AutoMarkRead`, `WebhookURL`, and encrypted `WebhookSecret` (`AES-256-GCM` in `FileStore` / `SQLStore`) to `config.WhatsAppConfig` and `whatsapp.AddDeviceRequest` / `whatsapp.Device`.
  - Added `GetDeviceSettings` (`GET /api/v1/devices/{id}/settings`), `UpdateDeviceSettings` (`PUT /api/v1/devices/{id}/settings`), and `TestDeviceWebhook` (`POST /api/v1/devices/{id}/webhook/test`).
  - Added pure-Go **`whatsapp.VerifyWebhookSignature`** and **`whatsapp.VerifyWebhookRequest`** for verifying HyperMeow v2 `X-Webhook-Signature: sha256=<hex>` HMAC-SHA256 payloads (`device.registered`, `connection.update`, `message.received`, `message.status`, `account.disconnected`, `webhook.test`).
- **Manual Read Receipts, Interactive Messages & Actions (`whatsapp/features_messages.go`)**:
  - `MarkMessagesRead` (`POST /api/v1/messages/read` — `"read"`, `"played"`, `"read-self"`).
  - `SendInteractive` (`POST /api/v1/messages/interactive` — all 13 HyperMeow types: `poll`, `buttons`, `hydratedButtons`, `list`, `carousel`, `flow`, `address`, `order`, `product`, `productList`, `sticker`, `phoneConsent`, `location`) + helpers `SendPoll`, `SendLocation`, `SendButtons`, `SendList`.
  - `MessageAction` (`POST /api/v1/messages/actions` — all 9 actions: `react`, `edit`, `revoke`, `presence`, `subscribe-presence`, `disappearing`, `status-message`, `status-privacy`, `reject-call`) + helpers `ReactToMessage`, `EditMessage`, `RevokeMessage`, `SendPresence`, `SetDisappearing`.
- **Groups, Newsletters, Business, Privacy & Identity (`whatsapp/features_domains.go`)**:
  - **Groups (`GET/POST /api/v1/groups`)**: `GroupsQuery`, `GroupsAction`, `ListGroups`, `GetGroupInfo`, `GetGroupInviteLink`, `CreateGroup`, `UpdateGroupParticipants`, `LeaveGroup`.
  - **Newsletters / Channels (`GET/POST /api/v1/newsletters`)**: `NewslettersQuery`, `NewslettersAction`, `ListNewsletters`, `FollowNewsletter`, `UnfollowNewsletter`.
  - **Business & Catalog (`GET/POST /api/v1/business`)**: `BusinessQuery`, `BusinessAction`, `GetBusinessProfile`, `GetBusinessCatalog`.
  - **Privacy & Blocklist (`GET/POST /api/v1/privacy`)**: `PrivacyQuery`, `PrivacyAction`, `GetPrivacySettings`, `GetBlocklist`, `BlockUser`, `UnblockUser`.
  - **Identity & Profile (`GET/POST /api/v1/identity`)**: `IdentityQuery`, `IdentityAction`, `ResolveLID`, `GetProfilePicture`, `GetQRLink`.
- **WhatsApp Settings UI (`settingsui/`)**:
  - Added Domain Webhook URL, masked HMAC-SHA256 Webhook Secret, and `autoMarkRead` switch inside **Advanced Options** on the WhatsApp page.
  - Added **Webhooks & v2** diagnostics tab with live **Sync Device Settings** (`POST /api/whatsapp/settings/sync`), **Test Webhook Ping** (`POST /api/whatsapp/webhook/test`), and HyperMeow v2 endpoint reference table.
  - Added 3 new i18n keys (`bizkit.wa.webhookTab`, `bizkit.wa.testWebhook`, `bizkit.wa.syncSettings`) across `en`, `hi`, and `mr` with 100% parity.

## [v1.1.1] - 2026-12-29

### Upgraded — GoUILib `v4.2.0`
- Upgraded `settingsui/` dependency to `github.com/narayane88/GoUILib/v4 v4.2.0` (includes 12 Accounting & ERP icons, NumberInput full-width stepper fix, and pure-Go ISO/IEC 15417 Code 128B SVG `data.Barcode` & `data.BarcodeLabel`).
- Updated `README.md` release install snippet and badges.

## [v1.1.0] - 2026-12-29

### Upgraded — GoUILib `v4.0.0` (`github.com/narayane88/GoUILib/v4`)
- **Official Go `/v4` Module Path (`go.mod`)**: Upgraded from the `v2.1.0` pseudo-version to official `github.com/narayane88/GoUILib/v4 v4.0.0`, cleanly isolated to `settingsui/` and `examples/demo/` (core SDK packages remain 100% Go stdlib).
- **Modern CSS Architecture & Craft Layer (`settingsui/`)**:
  - Powered by GoUILib v4's modular `@layer tokens, base, components, utilities;`, inline-size `@container` queries, and perceptual `oklch()` relative tints.
  - Wired GoUILib v4's native 9-principle craft layer: staged form focus (`.ui-form-staged`), Hick's Law progressive disclosure (`Advanced Options` via `data-ui-expand-target` + `.ui-grow-panel` & `.ui-hick-actions`), scroll mask reveals (`data-ui-reveal="true"`), radial iris QR reveal + instant `overlays.Skeleton` placeholder, and `window.goui.confirm()` / `window.goui.announce()` feedback.
- **Enterprise Shell & Live Quota Visualizations**:
  - Added keyboard-navigable **`Ctrl+K` `overlays.CommandPalette`** (with responsive `layout.HideOn("mobile", ...)` navbar trigger) for instant jumping across Overview, Email, WhatsApp, License, Themes (including System `auto`), and Languages (`EN` / `HI` / `MR`).
  - Added **`navigation.SkipLink`** + semantic `<main id="main-content">` landmark and **`composite.DensitySwitcher()`** (`compact` / `comfortable` / `spacious`, persisted via `gouilib_density` cookie).
  - Added pure-SVG **`charts.MeterBar`** visualizations for **WhatsApp Message Credit Quota** and **License Device Activation Seats**, plus v4 icons (`icons.ShieldKey`, `icons.KeySquare`, `icons.CloudCog`).
- **Production `settingsui.Options` Pass-Through**:
  - Exposed GoUILib v4 production `web.Options` directly on `settingsui.Options`: `CSPNonce`, `FontCSS`, `StaticCSSURL`, `StaticJSURL`, `StaticCSSSRI`, `StaticJSSRI`, `OnlyThemes`, `OnError`, and automatic `<meta name="csrf-token">` injection (`CSRFTokenFn`) with dual `X-GoBizKit-CSRF` / `X-CSRF-Token` verification.
- **i18n Parity & Audit Gates**:
  - Added 5 new keys (`bizkit.advanced.*`, `bizkit.cmd.*`) across `en`, `hi`, and `mr`; passes `GoUILib/v4/audit.FullAudit` (including `R09`) with **0 `FAIL` findings**.

## [v1.0.1] - 2026-12-28

### Added
- **Auto Device Name Generation (`whatsapp.GenerateDeviceName`, `Client.EnsureDevice`)**:
  - `whatsapp.GenerateDeviceName(prefix ...string)` creates valid `wa.bizflash.in` device names matching `^[a-zA-Z0-9_-]+$`.
  - `Client.AddDevice` now automatically generates a unique `deviceName` when `AddDeviceRequest.DeviceName` is left blank.
  - `Client.EnsureDevice(ctx, prefix)` returns an existing `CONNECTED` device or creates a new auto-named device with QR payload.
  - `Client.SendDocument` helper and automatic `messageType` inference (`document` / `image` / `video` / `audio`) for media/file attachments and data URIs.
- **Automatic Connected Device Resolution (`Client.ResolveDeviceName`)**:
  - `SendText`, `SendMessage`, `SendBulk`, and `CheckWhatsApp` now automatically discover and cache the account's active `CONNECTED` device from `/api/v1/devices` whenever `deviceName` and `DefaultDeviceName` are empty (with automatic stale-cache retry).
- **Enhanced WhatsApp Settings UI (`settingsui/`)**:
  - Live dropdown selector for **Default Device Name** populated from `/api/v1/devices` (with `"Auto-detect connected device"` default).
  - Optional **Device Name** input in the **Add Device** modal with an **Auto** generator button and **"Set as Default Sending Device & Enable WhatsApp"** toggle.
  - Automatic first-time enablement and default device binding on API key save and QR pairing completion.

## [v1.0.0] - 2026-12-27

### Added
- **Unified Facade (`gobizkit.go`)**: `gobizkit.Manager` tying settings persistence with thread-safe live hot-reload across Email, WhatsApp, and License clients (`SaveSettings`, `UpdateSettings`, `OnSettingsChanged`).
- **Typed Config & Encrypted Persistence (`config/`, `store/`)**:
  - `config.Settings` (`EmailConfig`, `WhatsAppConfig`, `LicenseConfig`) with URL/email validation and `MaskSecret()` helper.
  - Pluggable `store.Store` interface (`Load` / `Save`).
  - `store.FileStore`: Atomic JSON file store with **AES-256-GCM encryption** for SMTP passwords, WhatsApp API keys, and License keys.
  - `store.SQLStore`: Generic `database/sql` single-table store compatible with PostgreSQL, SQLite, and MySQL (zero driver lock-in).
  - `store.MemoryStore`: Thread-safe in-memory store for tests and prototypes.
- **Pure Go Email SDK (`email/`)**:
  - Zero-dependency SMTP client supporting STARTTLS (`587`), Implicit TLS/SMTPS (`465`), Plain (`25`/`1025`), `AUTH PLAIN`, and `AUTH LOGIN`.
  - Full RFC 5322/MIME builder supporting `multipart/alternative` (HTML + Plain Text), `multipart/mixed` file attachments, CC/BCC/Reply-To, and UTF-8 Q-encoded headers (Devanagari-safe).
  - `TestConnection(ctx)`, `SendTest(ctx, to, subject, note)`, and 6 built-in Go `html/template` transactional templates (`welcome`, `license_key`, `order_confirmation`, `subscription_renewal`, `payment_failed`, `test_email`) with custom `Register(...)` support.
- **WhatsApp v1 SDK (`whatsapp/`) — `https://wa.bizflash.in`**:
  - Full coverage of all 11 public `/api/v1/*` endpoints: `AddDevice`, `ListDevices`, `GetDevice`, `GetDeviceQR`, `GetDeviceQRImage`, `DeleteDevice`, `SendMessage`, `SendText`, `SendBulk` (up to 1000), `GetQueue`, `CancelQueue`, `GetHistory`, `CheckWhatsApp`, `ListServers`, and `GetSubscription`.
  - Strict E.164 phone normalizer (`NormalizePhone`) and `deviceName` validator (`ValidateDeviceName`).
  - Typed `*whatsapp.APIError` with HTTP status and server message.
- **License Manager SDK (`licensing/`) — `https://bizflash.in`**:
  - Full coverage of `/api/licenses/activate`, `/api/licenses/validate`, `/api/v1/validate` (product-scoped), and `/api/licenses/deactivate`.
  - Zero-CGo cross-platform hardware fingerprint (`MachineID()` → `BF-XXXX-XXXX-XXXX-XXXX`) and `Hostname()`.
  - Strict unique feature-key gating (`HasFeature("FEAT_...")`), AMC coverage helpers (`IsAMCActive()`, `NeedsAMCRenewal()`), `X-RateLimit-*` header parsing, and tamper-evident **HMAC-SHA256 offline grace cache**.
  - Drop-in `net/http` middlewares: `licensing.RequireValid` and `licensing.RequireFeature`.
- **Reusable Settings Pages (`settingsui/`) — Powered by `GoUILib v2.1.0`**:
  - Strict separation: `GoUILib` is imported **only** in `settingsui/` for UI creation; core SDK packages remain 100% stdlib.
  - 4 responsive, WCAG-audited pages: **Overview**, **Email (SMTP)**, **WhatsApp (`wa.bizflash.in` + Live QR Pairing Modal)**, and **License (`bizflash.in` + Machine ID Copy + AMC + `FEAT_*` Ledger)**.
  - Full **English (`en`) / Hindi (`hi`, हिन्दी) / Marathi (`mr`, मराठी)** i18n parity verified by `GoUILib/audit.FullAudit` with zero `FAIL` findings.
  - Both mountable `http.Handler` (CSRF-protected, secret-preserving saves, AJAX test/QR endpoints) and embeddable `core.Node` panels (`RenderTab`, `OverviewPanel`, `EmailPanel`, `WhatsAppPanel`, `LicensePanel`) for host apps already using `GoUILib` directly.
- **Documentation, AI Guides & Demo**:
  - Runnable Web + Desktop demo (`examples/demo` with `--seed-demo`).
  - Visual `README.md` with hero banner SVG, architecture SVG, and real screenshots.
  - `AI_USAGE.md`, `AGENTS.md`, and `skills/gobizkit/SKILL.md` for AI coding assistants.
