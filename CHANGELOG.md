# Changelog

All notable changes to **GoBizKit** (`github.com/narayane88/GoBizKit`) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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
