package settingsui

import (
	"fmt"
	"strconv"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// EmailPanel renders the reusable SMTP Email Settings & Diagnostics page.
func EmailPanel(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		e := st.Settings.Email

		statusBadge := typography.DotBadge(ctx.T("bizkit.status.disabled", "Disabled"), core.ToneSecondary)
		if e.Enabled && e.Host != "" {
			statusBadge = typography.DotBadge(ctx.T("bizkit.status.enabled", "Enabled"), core.ToneSuccess)
		}

		head := core.H("div", core.Attrs{"class": "gbk-page-head"},
			core.H("div", core.Attrs{"class": "gbk-page-title-wrap"},
				core.H("span", core.Attrs{"class": "gbk-icon-badge"}, icons.Render(icons.Mail, icons.Options{Size: core.SizeMD})),
				core.H("div", nil,
					typography.Heading(1, ctx.T("bizkit.email.title", "Email (SMTP) Configuration")),
					typography.Muted(ctx.T("bizkit.email.subtitle", "Configure outbound transactional SMTP delivery with STARTTLS, SMTPS, and reusable templates.")),
				),
			),
			statusBadge,
		)

		presetsBar := core.H("div", core.Attrs{"class": "gbk-preset-row"},
			presetBtn("Gmail", "smtp.gmail.com", "587", "starttls"),
			presetBtn("Outlook / M365", "smtp.office365.com", "587", "starttls"),
			presetBtn("Zoho India", "smtp.zoho.in", "465", "smtps"),
			presetBtn("Hostinger / cPanel", "smtp.hostinger.com", "465", "smtps"),
			presetBtn("Local Mailpit", "127.0.0.1", "1025", "none"),
		)

		pwHint := ctx.T("bizkit.secret.keep", "Leave blank to keep the currently saved encrypted secret.")
		pwPlaceholder := "Enter SMTP password or app password"
		if e.HasPassword() {
			pwPlaceholder = "Saved (" + config.MaskSecret(e.Password) + ")"
		}

		showAdv := ctx.T("bizkit.advanced.show", "Advanced Options")
		hideAdv := ctx.T("bizkit.advanced.hide", "Hide Advanced Options")

		smtpForm := core.H("form", core.Attrs{
			"method": "POST",
			"action": core.SafeURL(st.BasePath + "/save/email"),
			"class":  "ui-form-staged",
		},
			core.H("input", core.Attrs{"type": "hidden", "name": "csrf_token", "value": st.CSRFToken}),
			layout.VStack(layout.StackProps{Gap: "1rem"},
				layout.HStack(layout.StackProps{Justify: "between", Align: "center", Wrap: true, Gap: "0.75rem"},
					forms.Switch("email-enabled", "enabled", "Enable outbound SMTP email delivery", e.Enabled, false),
					core.If(e.HasPassword(), typography.Badge(ctx.T("bizkit.status.configured", "Configured"), core.ToneSuccess, typography.BadgeSoft, icons.Lock)),
				),
				layout.VStack(layout.StackProps{Gap: "0.35rem"},
					typography.Caption(ctx.T("bizkit.email.presets", "Quick SMTP Presets")),
					presetsBar,
				),
				core.H("div", core.Attrs{"class": "gbk-form-grid"},
					forms.FormField(forms.FieldProps{ID: "email-host", Label: "SMTP Host", Required: true},
						forms.TextInput(forms.InputProps{
							ID: "email-host", Name: "host", Value: e.Host,
							Placeholder: "smtp.gmail.com", IconLeft: icons.Server,
							InputMode: "url", EnterKeyHint: "next", AutoCapitalize: "none",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "email-port", Label: "SMTP Port", Required: true},
						forms.TextInput(forms.InputProps{
							ID: "email-port", Name: "port", Type: "number", Value: strconv.Itoa(e.Port),
							Placeholder: "587", InputMode: "numeric", EnterKeyHint: "next",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "email-encryption", Label: "Transport Encryption"},
						forms.Select("email-encryption", "encryption", []forms.SelectOption{
							{Value: string(config.EncryptionSTARTTLS), Label: "STARTTLS (587)", Selected: e.Encryption == config.EncryptionSTARTTLS},
							{Value: string(config.EncryptionSMTPS), Label: "SMTPS / Implicit TLS (465)", Selected: e.Encryption == config.EncryptionSMTPS},
							{Value: string(config.EncryptionNone), Label: "None / Plain (Local Dev)", Selected: e.Encryption == config.EncryptionNone},
						}, ""),
					),
					forms.FormField(forms.FieldProps{ID: "email-from-email", Label: "From Email Address", Required: true},
						forms.TextInput(forms.InputProps{
							ID: "email-from-email", Name: "fromEmail", Type: "email", Value: e.FromEmail,
							Placeholder: "noreply@bizflash.in", IconLeft: icons.Mail,
							InputMode: "email", EnterKeyHint: "next",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "email-username", Label: "SMTP Username"},
						forms.TextInput(forms.InputProps{
							ID: "email-username", Name: "username", Value: e.Username,
							Placeholder: "noreply@yourdomain.com", IconLeft: icons.User,
							InputMode: "email", EnterKeyHint: "next", AutoCapitalize: "none",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "email-password", Label: "SMTP Password / App Password", Hint: pwHint},
						forms.PasswordInput(forms.InputProps{
							ID: "email-password", Name: "password", Value: "",
							Placeholder: pwPlaceholder, EnterKeyHint: "next", AutoComplete: "new-password",
						}),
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
							"data-ui-expand-target": "gbk-email-adv",
							"data-label-more":       showAdv,
							"data-label-less":       hideAdv,
							"aria-expanded":         "false",
						},
					}),
				),
				core.H("div", core.Attrs{"id": "gbk-email-adv", "class": "ui-grow-panel", "hidden": core.BoolAttrValue},
					layout.VStack(layout.StackProps{Gap: "0.9rem"},
						core.H("div", core.Attrs{"class": "gbk-form-grid"},
							forms.FormField(forms.FieldProps{ID: "email-from-name", Label: "Sender Display Name"},
								forms.TextInput(forms.InputProps{
									ID: "email-from-name", Name: "fromName", Value: e.FromName,
									Placeholder: "BizFlash Solution", EnterKeyHint: "next",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "email-timeout", Label: "Timeout (seconds)"},
								forms.TextInput(forms.InputProps{
									ID: "email-timeout", Name: "timeoutSeconds", Type: "number", Value: strconv.Itoa(e.TimeoutSeconds),
									Placeholder: "15", InputMode: "numeric", EnterKeyHint: "next",
								}),
							),
							core.H("div", core.Attrs{"class": "gbk-col-span-2"},
								forms.FormField(forms.FieldProps{ID: "email-reply-to", Label: "Reply-To Email (Optional)"},
									forms.TextInput(forms.InputProps{
										ID: "email-reply-to", Name: "replyTo", Type: "email", Value: e.ReplyTo,
										Placeholder: "support@bizflash.in", IconLeft: icons.Inbox,
										InputMode: "email", EnterKeyHint: "done",
									}),
								),
							),
						),
						layout.HStack(layout.StackProps{Wrap: true, Gap: "1rem"},
							forms.Checkbox("email-skip-tls", "insecureSkipVerify", "1", "Skip TLS certificate verification", "Use only for self-signed internal relays", e.InsecureSkipVerify, false),
							core.If(e.HasPassword(), forms.Checkbox("email-clear-pw", "clearPassword", "1", ctx.T("bizkit.secret.clear", "Clear stored secret on save"), "", false, false)),
						),
					),
				),
				layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem", Justify: "end", Class: "ui-hick-actions"},
					buttons.Button(buttons.Props{
						Label:    ctx.T("bizkit.email.testConn", "Test Connection"),
						Variant:  buttons.VariantOutline,
						Tone:     core.ToneSecondary,
						IconLeft: icons.Wifi,
						Attrs:    core.Attrs{"data-gbk-action": "email-test-conn"},
					}),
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
			Title:    "SMTP Server Settings",
			Subtitle: "Supports STARTTLS (587), Implicit TLS (465), AUTH PLAIN & AUTH LOGIN.",
		}, smtpForm)

		testCard := layout.Card(layout.CardProps{
			Title:    ctx.T("bizkit.email.sendTest", "Send Test Email"),
			Subtitle: "Verify live end-to-end delivery using the currently saved SMTP credentials.",
		},
			layout.VStack(layout.StackProps{Gap: "0.9rem", Class: "ui-form-staged"},
				forms.FormField(forms.FieldProps{ID: "email-test-to", Label: "Recipient Email", Required: true},
					forms.TextInput(forms.InputProps{
						ID: "email-test-to", Name: "testTo", Type: "email",
						Placeholder: "you@example.com", IconLeft: icons.Mail,
						InputMode: "email", EnterKeyHint: "next",
					}),
				),
				forms.FormField(forms.FieldProps{ID: "email-test-subject", Label: "Subject"},
					forms.TextInput(forms.InputProps{
						ID: "email-test-subject", Name: "testSubject",
						Value: "GoBizKit SMTP Test Email", EnterKeyHint: "next",
					}),
				),
				forms.FormField(forms.FieldProps{ID: "email-test-note", Label: "Message Note"},
					forms.Textarea("email-test-note", "testNote", "Optional note included in the test email...", "", 3, false, false),
				),
				buttons.Button(buttons.Props{
					Label:    ctx.T("bizkit.email.sendTest", "Send Test Email"),
					Variant:  buttons.VariantSoft,
					Tone:     core.TonePrimary,
					Block:    true,
					IconLeft: icons.Send,
					Attrs:    core.Attrs{"data-gbk-action": "email-send-test"},
				}),
				core.H("div", core.Attrs{"id": "gbk-email-result", "class": "gbk-action-result", "hidden": core.BoolAttrValue}),
			),
		)

		templatesCard := layout.Card(layout.CardProps{
			Title:    ctx.T("bizkit.email.templates", "Built-in Transactional Templates"),
			Subtitle: "Ready to invoke via kit.Email().SendTemplate(ctx, to, name, data).",
			Attrs:    core.Attrs{"data-ui-reveal": "true"},
		},
			data.Table(data.TableProps{
				Compact:       true,
				StackOnMobile: true,
				Columns: []data.Column{
					{Header: "Template Key"},
					{Header: "Purpose"},
					{Header: "Key Fields"},
				},
				Rows: [][]core.Node{
					{typography.Code("welcome"), core.Text("New account onboarding"), typography.Caption("UserName, AppName, LoginURL")},
					{typography.Code("license_key"), core.Text("License key delivery"), typography.Caption("ProductName, LicenseKey, ExpiryDate")},
					{typography.Code("order_confirmation"), core.Text("Order receipt"), typography.Caption("OrderNumber, Total, OrderURL")},
					{typography.Code("subscription_renewal"), core.Text("Renewal confirmation"), typography.Caption("ProductName, Amount, RenewalDate")},
					{typography.Code("payment_failed"), core.Text("Payment retry alert"), typography.Caption("ProductName, RetryURL")},
					{typography.Code("test_email"), core.Text("SMTP diagnostics"), typography.Caption("Subject, Note, Host, Port")},
				},
			}),
		)

		return layout.VStack(layout.StackProps{Gap: "1.25rem"},
			head,
			renderFlash(st.Flash),
			layout.ResponsiveGrid(layout.BreakpointCols{Base: 1, XL: 2}, "1.25rem",
				configCard,
				layout.VStack(layout.StackProps{Gap: "1.25rem"}, testCard, templatesCard),
			),
		).Render(ctx)
	})
}

func presetBtn(label, host, port, enc string) core.Node {
	return buttons.Button(buttons.Props{
		Label:   label,
		Variant: buttons.VariantOutline,
		Tone:    core.ToneSecondary,
		Size:    core.SizeXS,
		Shape:   buttons.ShapePill,
		Attrs: core.Attrs{
			"data-gbk-smtp-preset": label,
			"data-host":            host,
			"data-port":            port,
			"data-enc":             enc,
			"title":                fmt.Sprintf("%s:%s (%s)", host, port, enc),
		},
	})
}
