package settingsui

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// OverviewPanel renders the unified system health & integration cockpit.
func OverviewPanel(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		s := st.Settings

		emailState := ctx.T("bizkit.status.missing", "Not Configured")
		emailNote := "SMTP host not set"
		if s.Email.Enabled && s.Email.Host != "" {
			emailState = ctx.T("bizkit.status.enabled", "Enabled")
			emailNote = fmt.Sprintf("%s:%d (%s)", s.Email.Host, s.Email.Port, s.Email.Encryption)
		} else if s.Email.Host != "" {
			emailState = ctx.T("bizkit.status.disabled", "Disabled")
			emailNote = fmt.Sprintf("%s:%d", s.Email.Host, s.Email.Port)
		}

		waConnected := 0
		for _, d := range st.WADevices {
			if d.Status == "CONNECTED" {
				waConnected++
			}
		}
		waVal := ctx.T("bizkit.status.missing", "Not Configured")
		waNote := s.WhatsApp.BaseURL
		if s.WhatsApp.Enabled && s.WhatsApp.HasAPIKey() {
			waVal = fmt.Sprintf("%d / %d", waConnected, len(st.WADevices))
			waNote = ctx.T("bizkit.status.connected", "Connected") + " · " + s.WhatsApp.DefaultDeviceName
			if s.WhatsApp.DefaultDeviceName == "" {
				waNote = ctx.T("bizkit.status.connected", "Connected")
			}
		}

		licVal := ctx.T("bizkit.status.missing", "Not Configured")
		licNote := s.License.BaseURL
		amcVal := ctx.T("bizkit.lic.amcNone", "No AMC")
		amcNote := "bizflash.in"
		if st.LicenseState != nil {
			if st.LicenseState.Valid {
				if st.LicenseState.IsPerpetual {
					licVal = ctx.T("bizkit.status.perpetual", "Perpetual")
				} else if st.LicenseState.DaysRemaining != nil {
					licVal = fmt.Sprintf("%dd", *st.LicenseState.DaysRemaining)
				} else {
					licVal = ctx.T("bizkit.status.active", "Active")
				}
				if st.LicenseState.Product != nil {
					licNote = st.LicenseState.Product.Name
				}
			} else {
				licVal = ctx.T("bizkit.status.expired", "Expired")
				licNote = st.LicenseState.Message
			}
			if st.LicenseState.AMC != nil && st.LicenseState.AMC.HasAMC {
				if st.LicenseState.AMC.Active {
					amcVal = ctx.T("bizkit.lic.amcActive", "AMC Active")
					if st.LicenseState.AMC.DaysRemaining != nil {
						amcNote = fmt.Sprintf("%d days left", *st.LicenseState.AMC.DaysRemaining)
					}
				} else {
					amcVal = ctx.T("bizkit.lic.amcExpired", "AMC Renewal Needed")
					amcNote = st.LicenseState.AMC.Status
				}
			}
		}

		head := core.H("div", core.Attrs{"class": "gbk-page-head"},
			core.H("div", core.Attrs{"class": "gbk-page-title-wrap"},
				core.H("span", core.Attrs{"class": "gbk-icon-badge"}, icons.Render(icons.Activity, icons.Options{Size: core.SizeMD})),
				core.H("div", nil,
					typography.Heading(1, ctx.T("bizkit.overview.title", "System & Integration Health")),
					typography.Muted(ctx.T("bizkit.overview.subtitle", "Live status of outbound Email, WhatsApp gateway quota, and software license entitlements.")),
				),
			),
		)

		metrics := layout.MetricStrip([]layout.StripMetric{
			{Label: ctx.T("bizkit.nav.email", "Email (SMTP)"), Value: emailState, Note: emailNote},
			{Label: ctx.T("bizkit.nav.whatsapp", "WhatsApp"), Value: waVal, Note: waNote},
			{Label: ctx.T("bizkit.nav.license", "License"), Value: licVal, Note: licNote},
			{Label: "AMC Coverage", Value: amcVal, Note: amcNote},
		})

		cards := layout.ResponsiveGrid(layout.BreakpointCols{Base: 1, LG: 3}, "1rem",
			overviewServiceCard(
				ctx,
				icons.Mail,
				ctx.T("bizkit.nav.email", "Email (SMTP)"),
				s.Email.Enabled && s.Email.Host != "",
				emailNote,
				fmt.Sprintf("From: %s · Templates: 6 built-in", fallbackDash(s.Email.FromEmail)),
				st.BasePath+"?tab=email",
			),
			overviewServiceCard(
				ctx,
				icons.WhatsApp,
				ctx.T("bizkit.nav.whatsapp", "WhatsApp"),
				s.WhatsApp.Enabled && s.WhatsApp.HasAPIKey(),
				s.WhatsApp.BaseURL,
				fmt.Sprintf("Default device: %s · Country: %s", fallbackDash(s.WhatsApp.DefaultDeviceName), s.WhatsApp.DefaultCountryCode),
				st.BasePath+"?tab=whatsapp",
			),
			overviewServiceCard(
				ctx,
				icons.ShieldKey,
				ctx.T("bizkit.nav.license", "License"),
				st.LicenseState != nil && st.LicenseState.Valid,
				s.License.BaseURL,
				fmt.Sprintf("Machine ID: %s · Grace: %dh", st.MachineID, s.License.OfflineGraceHours),
				st.BasePath+"?tab=license",
			),
		)

		ledger := layout.Card(layout.CardProps{
			Title:    "Integration Architecture & Security Posture",
			Subtitle: "All credentials are stored encrypted at rest and never echoed back into rendered HTML.",
			Attrs:    core.Attrs{"data-ui-reveal": "true"},
		},
			layout.FeatureLedger([]layout.LedgerRow{
				{
					Index:  "01",
					Title:  "Encrypted Credential Storage",
					Detail: "SMTP Password, WhatsApp Bearer API Key, and License Key are protected with AES-256-GCM when using FileStore or SQLStore.",
					Meta:   "AES-256-GCM",
				},
				{
					Index:  "02",
					Title:  "WhatsApp Gateway Integration (wa.bizflash.in)",
					Detail: "Full /api/v1/* coverage: device provisioning, live QR pairing, E.164 phone normalization, single/bulk queuing, and credit telemetry.",
					Meta:   s.WhatsApp.BaseURL,
				},
				{
					Index:  "03",
					Title:  "License & AMC Enforcement (bizflash.in)",
					Detail: "Zero-CGo hardware fingerprinting, strict FEAT_* feature-key gating, AMC expiry visibility, and HMAC-signed offline grace caching.",
					Meta:   s.License.BaseURL,
				},
			}),
		)

		return layout.VStack(layout.StackProps{Gap: "1.25rem"},
			head,
			renderFlash(st.Flash),
			metrics,
			cards,
			ledger,
		).Render(ctx)
	})
}

func overviewServiceCard(ctx *core.RenderContext, ic icons.Name, title string, healthy bool, endpoint, summary, href string) core.Node {
	badge := typography.DotBadge(ctx.T("bizkit.status.missing", "Not Configured"), core.ToneWarning)
	if healthy {
		badge = typography.DotBadge(ctx.T("bizkit.status.active", "Active"), core.ToneSuccess)
	}
	return layout.Card(layout.CardProps{
		Title:       title,
		Subtitle:    endpoint,
		HeaderRight: badge,
		Interactive: true,
		Footer: layout.HStack(layout.StackProps{Justify: "between", Align: "center"},
			icons.Render(ic, icons.Options{Size: core.SizeMD}),
			buttons.Button(buttons.Props{
				Label:     ctx.T("bizkit.overview.configure", "Configure"),
				Href:      href,
				Variant:   buttons.VariantOutline,
				Tone:      core.TonePrimary,
				Size:      core.SizeSM,
				IconRight: icons.ArrowRight,
			}),
		),
	},
		typography.Muted(summary),
	)
}

func renderFlash(f *FlashMessage) core.Node {
	if f == nil || (f.Title == "" && f.Message == "") {
		return nil
	}
	tone := core.ToneInfo
	switch f.Tone {
	case "success":
		tone = core.ToneSuccess
	case "warning":
		tone = core.ToneWarning
	case "danger":
		tone = core.ToneDanger
	}
	return overlays.Alert(f.Title, f.Message, tone, true)
}

func fallbackDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}
