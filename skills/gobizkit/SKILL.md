---
name: gobizkit
description: Integrate Email (SMTP), WhatsApp (wa.bizflash.in), License Manager (bizflash.in), encrypted settings storage, and reusable GoUILib v4.0.0 settings pages into any Go 1.26+ project using github.com/narayane88/GoBizKit.
---

# GoBizKit Integration Skill

Use this skill when adding **Email (SMTP)**, **WhatsApp (`wa.bizflash.in`)**, **License & AMC Management (`bizflash.in`)**, or **reusable settings pages** to a Go Web or Desktop project.

## Install
```bash
go get github.com/narayane88/GoBizKit@v1.2.0
```

## Integration Workflow
1. **Wire Persistence & Unified Manager:**
   - Choose `store.NewFileStore(path, secret)` (AES-256-GCM encrypted JSON), `store.NewSQLStore(db, opts)` (`database/sql`), or implement `store.Store`.
   - Create `kit, err := gobizkit.New(ctx, gobizkit.Options{Store: st, LicenseSigningSecret: secret})`.
2. **Use Headless Core SDKs Anywhere (Zero UI Dependency):**
   - **Email:** `kit.Email().Send(ctx, email.Message{...})` or `kit.Email().SendTemplate(ctx, to, "license_key", data)`.
   - **WhatsApp (`wa.bizflash.in`):** `kit.WhatsApp().SendText`, `SendMessage`, `SendDocument`, `SendBulk`, `AddDevice`, `GetDeviceQR`, `GetDeviceSettings`/`UpdateDeviceSettings`/`TestDeviceWebhook`, `VerifyWebhookRequest`, `MarkMessagesRead`, `SendInteractive`/`SendPoll`/`SendLocation`, `MessageAction`/`ReactToMessage`, `Groups*`, `Newsletters*`, `Business*`, `Privacy*`, `Identity*`, `CheckWhatsApp`, `GetSubscription`. Always pass `deviceName` (never `deviceId`) for sends.
   - **Licensing (`bizflash.in`):** `kit.License().Activate(...)`, `Validate(...)`, `HasFeature("FEAT_...")`, `IsAMCActive()`, and `licensing.RequireFeature(...)` middleware.
3. **Mount or Embed Reusable Settings Pages (`settingsui/`):**
   - **Quick Mount:** `mux.Handle("/settings/", adminAuthMiddleware(settingsui.New(kit).Handler()))`.
   - **Embed in Host `GoUILib/v4` App:** Call `settingsui.RegisterI18n(myCat)`, pass host `Themes`/`Catalog`/`Renderer` (or v4 `CSPNonce`, `StaticCSSURL`/`SRI`, `OnlyThemes`, `FontCSS`) via `settingsui.Options`, and embed `settingsui.RenderTab(ui.BuildState(...))` (`core.Node`).
4. **Verify:**
   - Run `go vet ./... && go test -v ./...`.
   - Verify rendered pages pass `GoUILib/v4/audit.FullAudit` with 0 `FAIL` findings across `en`, `hi`, and `mr`.
