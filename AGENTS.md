# AGENTS.md — GoBizKit

Instructions for AI coding assistants (Antigravity, Claude Code, Codex, Cursor, OpenCode) working on or integrating **GoBizKit** (`github.com/narayane88/GoBizKit`).

## Architecture Rules
1. **Go `1.26+`, Zero CGo:** All packages must compile with `CGO_ENABLED=0` across Windows, Linux, and macOS.
2. **Strict `GoUILib/v4` Isolation:**
   - Core packages (`config/`, `store/`, `email/`, `whatsapp/`, `licensing/`, root `gobizkit.go`) MUST NEVER import `github.com/narayane88/GoUILib/v4` or any third-party dependency.
   - `github.com/narayane88/GoUILib/v4` (`v4.0.0`) is imported **only** in `settingsui/` (and `examples/demo/`) directly via `go.mod` — never vendor, copy, or add a local `replace` directive.
3. **Production API Parity:**
   - `whatsapp/` targets `https://wa.bizflash.in` `/api/v1/*` with Bearer API key auth.
   - `licensing/` targets `https://bizflash.in` `/api/licenses/{activate,validate,deactivate}` and `/api/v1/validate`. Never send JSON `null` for optional fields validated by Zod.
4. **Security & Secret Hygiene:**
   - Encrypt sensitive credentials (`Email.Password`, `WhatsApp.APIKey`, `License.LicenseKey`) at rest using AES-256-GCM in `FileStore` / `SQLStore`.
   - Never render raw secrets into HTML value attributes in `settingsui/`.
   - Keep CSRF verification on all POST form and JSON action endpoints.
5. **GoUILib Craft & i18n Parity:**
   - Use semantic `var(--ui-*)` tokens only in `settingsui/styles.go` (no hardcoded light/dark hex colors).
   - Every new `bizkit.*` i18n key MUST be added to `messagesEN`, `messagesHI`, and `messagesMR` in `settingsui/i18n.go`.
   - Every settings view MUST pass `GoUILib/audit.FullAudit` with **0 `FAIL` findings** across `en`, `hi`, and `mr`.

## Verification Command
```bash
go vet ./... && go test -v ./... && go build ./...
```
Verify zero `GoUILib` imports in core packages:
```bash
go list -f '{{.ImportPath}} -> {{.Imports}}' ./config ./store ./email ./whatsapp ./licensing .
```
