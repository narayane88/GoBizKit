package settingsui

import (
	"fmt"
	"strconv"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/licensing"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// LicensePanel renders the reusable bizflash.in License Activation, Validation,
// Machine Identity, AMC Coverage, Seat Meter, and Feature Keys (FEAT_*) settings page.
func LicensePanel(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		l := st.Settings.License
		ls := st.LicenseState

		statusText := ctx.T("bizkit.status.missing", "Not Configured")
		statusTone := core.ToneWarning
		validityText := "—"
		validityNote := "Not validated yet"
		activationsText := "—"
		activationsNote := "Per-machine seat quota"
		amcText := ctx.T("bizkit.lic.amcNone", "No AMC")
		amcNote := "Annual Maintenance Contract"
		var seatsUsed, seatsMax float64

		if ls != nil {
			if ls.Valid {
				statusText = ctx.T("bizkit.status.active", "Active")
				statusTone = core.ToneSuccess
				if ls.FromOfflineCache {
					statusText = ctx.T("bizkit.status.offline", "Offline Cache")
					statusTone = core.ToneInfo
				}
			} else {
				statusText = ctx.T("bizkit.status.expired", "Expired")
				statusTone = core.ToneDanger
			}

			if ls.IsPerpetual {
				validityText = ctx.T("bizkit.status.perpetual", "Perpetual")
				validityNote = "No software expiry"
			} else if ls.DaysRemaining != nil {
				validityText = fmt.Sprintf("%d days", *ls.DaysRemaining)
				if ls.Expiry != nil && ls.Expiry.ExpiryLabel != "" {
					validityNote = "Until " + ls.Expiry.ExpiryLabel
				}
			}
			if ls.License != nil && ls.License.MaxActivations > 0 {
				seatsUsed = float64(ls.License.UsedActivations())
				seatsMax = float64(ls.License.MaxActivations)
				activationsText = fmt.Sprintf("%d / %d", ls.License.UsedActivations(), ls.License.MaxActivations)
				activationsNote = fmt.Sprintf("Type: %s", fallbackDash(ls.License.Type))
			}
			if ls.AMC != nil && ls.AMC.HasAMC {
				if ls.AMC.Active {
					amcText = ctx.T("bizkit.lic.amcActive", "AMC Active")
					if ls.AMC.DaysRemaining != nil {
						amcNote = fmt.Sprintf("%d days remaining", *ls.AMC.DaysRemaining)
					}
				} else {
					amcText = ctx.T("bizkit.lic.amcExpired", "AMC Renewal Needed")
					amcNote = "Updates & support expired"
				}
			}
		}

		head := core.H("div", core.Attrs{"class": "gbk-page-head"},
			core.H("div", core.Attrs{"class": "gbk-page-title-wrap"},
				core.H("span", core.Attrs{"class": "gbk-icon-badge"}, icons.Render(icons.ShieldKey, icons.Options{Size: core.SizeMD})),
				core.H("div", nil,
					typography.Heading(1, ctx.T("bizkit.lic.title", "License Manager (bizflash.in)")),
					typography.Muted(ctx.T("bizkit.lic.subtitle", "Activate this machine, validate entitlements, inspect AMC coverage, and audit unlocked feature keys.")),
				),
			),
			typography.DotBadge(statusText, statusTone),
		)

		metrics := layout.MetricStrip([]layout.StripMetric{
			{Label: "License Status", Value: statusText, Note: l.BaseURL},
			{Label: "Software Validity", Value: validityText, Note: validityNote},
			{Label: "Activations", Value: activationsText, Note: activationsNote},
			{Label: "AMC Status", Value: amcText, Note: amcNote},
		})

		var seatMeter core.Node
		if seatsMax > 0 {
			rem := seatsMax - seatsUsed
			if rem < 0 {
				rem = 0
			}
			seatMeter = layout.Panel(
				charts.MeterBar("Device Activation Seats", []charts.MeterSegment{
					{Label: "Active Seats", Value: seatsUsed, Tone: core.TonePrimary},
					{Label: "Available", Value: rem, Tone: core.ToneSuccess},
				}, seatsMax),
			)
		}

		var alerts []core.Node
		if ls != nil {
			if ls.FromOfflineCache {
				alerts = append(alerts, overlays.Alert("Running on Signed Offline Grace Cache", fmt.Sprintf("License server was unreachable; verified HMAC-signed cache is active (grace window: %d hours).", l.OfflineGraceHours), core.ToneInfo, true))
			}
			if !ls.Valid && ls.Message != "" {
				alerts = append(alerts, overlays.Alert("License Validation Alert", ls.Message, core.ToneDanger, false))
			}
			if ls.NeedsAMCRenewal() {
				alerts = append(alerts, overlays.Alert("AMC Renewal Recommended", "Your Annual Maintenance Contract (AMC) has expired or is expiring soon. Perpetual software continues to run, while updates and priority support require AMC renewal on bizflash.in.", core.ToneWarning, true))
			}
		}

		metaPairs := []data.DescPair{
			{Key: "Hostname", Value: st.Hostname},
			{Key: "Product", Value: productLabel(ls, l.ProductID)},
			{Key: "Plan", Value: planLabel(ls)},
			{Key: "License Holder", Value: ownerLabel(ls)},
			{Key: "Last Checked", Value: lastCheckedLabel(ls)},
		}

		machineCard := layout.Card(layout.CardProps{
			Title:    ctx.T("bizkit.lic.machineTitle", "Machine Identity & Activation"),
			Subtitle: "Zero-CGo deterministic hardware fingerprint bound to this machine.",
		},
			layout.VStack(layout.StackProps{Gap: "1rem"},
				core.H("div", core.Attrs{"class": "gbk-mono-box"},
					core.H("span", nil, core.Text(st.MachineID)),
					buttons.Button(buttons.Props{
						Label:    ctx.T("action.copy", "Copy"),
						Variant:  buttons.VariantOutline,
						Tone:     core.ToneSecondary,
						Size:     core.SizeXS,
						IconLeft: icons.Copy,
						CopyText: st.MachineID,
					}),
				),
				data.DescriptionList(metaPairs),
				layout.HStack(layout.StackProps{Wrap: true, Gap: "0.6rem", Class: "ui-hick-actions"},
					buttons.Button(buttons.Props{
						Label:    ctx.T("bizkit.lic.activate", "Activate Device"),
						Variant:  buttons.VariantSolid,
						Tone:     core.TonePrimary,
						Size:     core.SizeSM,
						IconLeft: icons.Zap,
						Disabled: !l.HasLicenseKey(),
						Attrs:    core.Attrs{"data-gbk-action": "lic-activate"},
					}),
					buttons.Button(buttons.Props{
						Label:    ctx.T("bizkit.lic.validate", "Validate Now"),
						Variant:  buttons.VariantOutline,
						Tone:     core.TonePrimary,
						Size:     core.SizeSM,
						IconLeft: icons.Refresh,
						Disabled: !l.HasLicenseKey(),
						Attrs:    core.Attrs{"data-gbk-action": "lic-validate"},
					}),
					buttons.Button(buttons.Props{
						Label:    ctx.T("bizkit.lic.deactivate", "Deactivate Machine"),
						Variant:  buttons.VariantGhost,
						Tone:     core.ToneDanger,
						Size:     core.SizeSM,
						IconLeft: icons.LogOut,
						Disabled: !l.HasLicenseKey(),
						Attrs:    core.Attrs{"data-gbk-action": "lic-deactivate"},
					}),
				),
				core.H("div", core.Attrs{"id": "gbk-lic-result", "class": "gbk-action-result", "hidden": core.BoolAttrValue}),
			),
		)

		keyHint := ctx.T("bizkit.secret.keep", "Leave blank to keep the currently saved encrypted secret.")
		keyPlaceholder := "LIC-XXXX-XXXX-XXXX-XXXX"
		if l.HasLicenseKey() {
			keyPlaceholder = "Saved (" + config.MaskSecret(l.LicenseKey) + ")"
		}

		showAdv := ctx.T("bizkit.advanced.show", "Advanced Options")
		hideAdv := ctx.T("bizkit.advanced.hide", "Hide Advanced Options")

		cfgForm := core.H("form", core.Attrs{
			"method": "POST",
			"action": core.SafeURL(st.BasePath + "/save/license"),
			"class":  "ui-form-staged",
		},
			core.H("input", core.Attrs{"type": "hidden", "name": "csrf_token", "value": st.CSRFToken}),
			layout.VStack(layout.StackProps{Gap: "1rem"},
				layout.HStack(layout.StackProps{Justify: "between", Align: "center", Wrap: true, Gap: "0.75rem"},
					forms.Switch("lic-enabled", "enabled", "Enable software license enforcement", l.Enabled, false),
					core.If(l.HasLicenseKey(), typography.Badge(ctx.T("bizkit.status.configured", "Configured"), core.ToneSuccess, typography.BadgeSoft, icons.KeySquare)),
				),
				core.H("div", core.Attrs{"class": "gbk-form-grid"},
					forms.FormField(forms.FieldProps{ID: "lic-base-url", Label: "License Server URL", Required: true},
						forms.TextInput(forms.InputProps{
							ID: "lic-base-url", Name: "baseUrl", Type: "url", Value: l.BaseURL,
							Placeholder: "https://bizflash.in", IconLeft: icons.Globe,
							InputMode: "url", EnterKeyHint: "next",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "lic-product-id", Label: "Product ID or Slug", Hint: "Optional; enables product-scoped /api/v1/validate."},
						forms.TextInput(forms.InputProps{
							ID: "lic-product-id", Name: "productId", Value: l.ProductID,
							Placeholder: "e.g. bizerp-pro", IconLeft: icons.Package,
							AutoCapitalize: "none", EnterKeyHint: "next",
						}),
					),
					core.H("div", core.Attrs{"class": "gbk-col-span-2"},
						forms.FormField(forms.FieldProps{ID: "lic-key", Label: "License Key", Hint: keyHint},
							forms.PasswordInput(forms.InputProps{
								ID: "lic-key", Name: "licenseKey", Value: "",
								Placeholder: keyPlaceholder, EnterKeyHint: "done", AutoComplete: "off",
							}),
						),
					),
				),
				core.H("div", core.Attrs{"class": "gbk-adv-bar"},
					buttons.Button(buttons.Props{
						Label:    showAdv,
						Variant:  buttons.VariantGhost,
						Tone:     core.ToneSecondary,
						Size:     core.SizeXS,
						IconLeft: icons.Sliders,
						Class:    "ui-disclosure-more",
						Attrs: core.Attrs{
							"data-ui-expand-target": "gbk-lic-adv",
							"data-label-more":       showAdv,
							"data-label-less":       hideAdv,
							"aria-expanded":         "false",
						},
					}),
				),
				core.H("div", core.Attrs{"id": "gbk-lic-adv", "class": "ui-grow-panel", "hidden": core.BoolAttrValue},
					layout.VStack(layout.StackProps{Gap: "0.9rem"},
						core.H("div", core.Attrs{"class": "gbk-form-grid"},
							forms.FormField(forms.FieldProps{ID: "lic-grace", Label: "Offline Grace Window (hours)", Hint: "0 disables offline cache fallback."},
								forms.TextInput(forms.InputProps{
									ID: "lic-grace", Name: "offlineGraceHours", Type: "number", Value: strconv.Itoa(l.OfflineGraceHours),
									Placeholder: "72", InputMode: "numeric", EnterKeyHint: "next",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "lic-interval", Label: "Re-validation Interval (minutes)"},
								forms.TextInput(forms.InputProps{
									ID: "lic-interval", Name: "validateIntervalMinutes", Type: "number", Value: strconv.Itoa(l.ValidateIntervalMn),
									Placeholder: "60", InputMode: "numeric", EnterKeyHint: "next",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "lic-machine-override", Label: "Machine ID Override (Optional)", Hint: "Leave blank to auto-detect hardware ID."},
								forms.TextInput(forms.InputProps{
									ID: "lic-machine-override", Name: "machineIdOverride", Value: l.MachineIDOverride,
									Placeholder: st.MachineID, IconLeft: icons.Cpu,
									AutoCapitalize: "none", EnterKeyHint: "next",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "lic-host-override", Label: "Hostname Override (Optional)"},
								forms.TextInput(forms.InputProps{
									ID: "lic-host-override", Name: "hostnameOverride", Value: l.HostnameOverride,
									Placeholder: st.Hostname, IconLeft: icons.Monitor,
									EnterKeyHint: "done",
								}),
							),
						),
						core.If(l.HasLicenseKey(), forms.Checkbox("lic-clear-key", "clearLicenseKey", "1", ctx.T("bizkit.secret.clear", "Clear stored secret on save"), "", false, false)),
					),
				),
				layout.HStack(layout.StackProps{Justify: "end", Align: "center", Wrap: true, Gap: "0.75rem", Class: "ui-hick-actions"},
					buttons.Button(buttons.Props{
						Type:     "submit",
						Label:    ctx.T("bizkit.save", "Save Settings"),
						Variant:  buttons.VariantSolid,
						Tone:     core.TonePrimary,
						IconLeft: icons.Save,
					}),
				),
			),
		)

		configCard := layout.Card(layout.CardProps{
			Title:    "License Server & Offline Grace Settings",
			Subtitle: "Save your license key first, then click Activate Device or Validate Now.",
		}, cfgForm)

		var featRows [][]core.Node
		if ls != nil {
			if len(ls.Features) > 0 {
				for _, f := range ls.Features {
					featRows = append(featRows, []core.Node{
						typography.Code(f.FeatureKey),
						core.Text(f.Name),
						typography.Badge(fallbackDash(f.Category), core.ToneSecondary, typography.BadgeSoft),
						core.Text(fallbackDash(f.Description)),
						typography.Badge("Unlocked", core.ToneSuccess, typography.BadgeSoft, icons.Check),
					})
				}
			} else {
				for _, key := range ls.FeatureKeys {
					featRows = append(featRows, []core.Node{
						typography.Code(key),
						core.Text(key),
						typography.Badge("General", core.ToneSecondary, typography.BadgeSoft),
						core.Text("—"),
						typography.Badge("Unlocked", core.ToneSuccess, typography.BadgeSoft, icons.Check),
					})
				}
			}
		}

		featuresCard := layout.Card(layout.CardProps{
			Title:    ctx.T("bizkit.lic.featuresTitle", "Unlocked Feature Keys (FEAT_*)"),
			Subtitle: "Gate application modules strictly via kit.License().HasFeature(\"FEAT_...\").",
			Attrs:    core.Attrs{"data-ui-reveal": "true"},
		},
			data.Table(data.TableProps{
				Striped:       true,
				StackOnMobile: true,
				EmptyText:     "No licensed feature keys loaded yet. Activate or validate a license key to inspect entitlements.",
				Columns: []data.Column{
					{Header: "Feature Key"},
					{Header: "Module Name"},
					{Header: "Category"},
					{Header: "Description"},
					{Header: "Entitlement", Align: "right"},
				},
				Rows: featRows,
			}),
		)

		nodes := []core.Node{head, renderFlash(st.Flash), metrics}
		if seatMeter != nil {
			nodes = append(nodes, seatMeter)
		}
		nodes = append(nodes, alerts...)
		nodes = append(nodes,
			layout.ResponsiveGrid(layout.BreakpointCols{Base: 1, XL: 2}, "1.25rem",
				configCard,
				machineCard,
			),
			featuresCard,
		)
		return layout.VStack(layout.StackProps{Gap: "1.25rem"}, nodes...).Render(ctx)
	})
}

func productLabel(ls *licensing.ValidateResponse, configuredID string) string {
	if ls != nil && ls.Product != nil && ls.Product.Name != "" {
		if ls.Product.Version != "" {
			return fmt.Sprintf("%s v%s (%s)", ls.Product.Name, ls.Product.Version, ls.Product.Slug)
		}
		return ls.Product.Name
	}
	return fallbackDash(configuredID)
}

func planLabel(ls *licensing.ValidateResponse) string {
	if ls != nil && ls.License != nil {
		if ls.License.PlanName != "" {
			return ls.License.PlanName
		}
		if ls.License.Type != "" {
			return ls.License.Type
		}
	}
	return "—"
}

func ownerLabel(ls *licensing.ValidateResponse) string {
	if ls != nil && ls.License != nil && ls.License.User != nil {
		u := ls.License.User
		if u.Company != "" {
			return fmt.Sprintf("%s — %s (%s)", u.Name, u.Company, u.Email)
		}
		if u.Name != "" {
			return fmt.Sprintf("%s (%s)", u.Name, u.Email)
		}
		if u.Email != "" {
			return u.Email
		}
	}
	return "—"
}

func lastCheckedLabel(ls *licensing.ValidateResponse) string {
	if ls != nil && ls.CheckedAt != "" {
		return ls.CheckedAt
	}
	return "Never"
}
