package settingsui

import (
	"fmt"
	"strconv"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/navigation"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// WhatsAppPanel renders the reusable wa.bizflash.in Gateway, Device & QR Pairing,
// Quota Meter, Number Check, Queue, and Test Messaging settings page.
func WhatsAppPanel(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		wa := st.Settings.WhatsApp

		connected := 0
		for _, d := range st.WADevices {
			if d.Status == "CONNECTED" {
				connected++
			}
		}

		pkgName := "—"
		creditsStr := "—"
		var msgLimit, msgUsed, msgRem float64
		if st.WASubscription != nil {
			if v, ok := st.WASubscription.CurrentPackage["name"]; ok && v != nil {
				pkgName = fmt.Sprint(v)
			}
			msgLimit = asFloat(st.WASubscription.CurrentPackage["messageLimit"])
			msgUsed = asFloat(st.WASubscription.Usage["messagesUsed"])
			for _, k := range []string{"remainingCredits", "messagesRemaining", "creditsRemaining"} {
				if v, ok := st.WASubscription.Usage[k]; ok && v != nil {
					creditsStr = fmt.Sprint(v)
					msgRem = asFloat(v)
					break
				}
			}
			if msgLimit == 0 && (msgUsed > 0 || msgRem > 0) {
				msgLimit = msgUsed + msgRem
			}
		}
		queuePending := "0"
		if st.WAQueue != nil {
			queuePending = strconv.Itoa(st.WAQueue.Statistics.Pending + st.WAQueue.Statistics.Processing)
		}

		statusBadge := typography.DotBadge(ctx.T("bizkit.status.disabled", "Disabled"), core.ToneSecondary)
		if wa.Enabled && wa.HasAPIKey() {
			statusBadge = typography.DotBadge(ctx.T("bizkit.status.enabled", "Enabled"), core.ToneSuccess)
		}

		head := core.H("div", core.Attrs{"class": "gbk-page-head"},
			core.H("div", core.Attrs{"class": "gbk-page-title-wrap"},
				core.H("span", core.Attrs{"class": "gbk-icon-badge"}, icons.Render(icons.WhatsApp, icons.Options{Size: core.SizeMD})),
				core.H("div", nil,
					typography.Heading(1, ctx.T("bizkit.wa.title", "WhatsApp Gateway (wa.bizflash.in)")),
					typography.Muted(ctx.T("bizkit.wa.subtitle", "Connect Bearer API key, pair WhatsApp devices via live QR code, monitor credits, and test delivery.")),
				),
			),
			layout.HStack(layout.StackProps{Gap: "0.5rem", Align: "center", Wrap: true},
				statusBadge,
				buttons.Button(buttons.Props{
					Label:    ctx.T("bizkit.wa.addDevice", "Add Device"),
					Variant:  buttons.VariantSolid,
					Tone:     core.TonePrimary,
					Size:     core.SizeSM,
					IconLeft: icons.Plus,
					Disabled: !wa.HasAPIKey(),
					Attrs:    core.Attrs{"data-ui-modal-open": "gbk-wa-add-modal"},
				}),
			),
		)

		metrics := layout.MetricStrip([]layout.StripMetric{
			{Label: "Active Plan", Value: pkgName, Note: wa.BaseURL},
			{Label: "Connected Devices", Value: fmt.Sprintf("%d / %d", connected, len(st.WADevices)), Note: "Live /api/v1/devices"},
			{Label: "Remaining Credits", Value: creditsStr, Note: "Deducted after delivery"},
			{Label: "Active Queue", Value: queuePending, Note: "Pending + Processing"},
		})

		var quotaMeter core.Node
		if msgLimit > 0 {
			usedTone := core.TonePrimary
			if msgUsed/msgLimit >= 0.85 {
				usedTone = core.ToneWarning
			}
			quotaMeter = layout.Panel(
				charts.MeterBar("WhatsApp Message Credit Quota", []charts.MeterSegment{
					{Label: "Used", Value: msgUsed, Tone: usedTone},
					{Label: "Remaining", Value: msgRem, Tone: core.ToneSuccess},
				}, msgLimit),
			)
		}

		var alerts []core.Node
		if st.WAErr != "" {
			alerts = append(alerts, overlays.Alert("Gateway Notice", st.WAErr, core.ToneWarning, true))
		}
		if st.WASubscription != nil {
			a := st.WASubscription.Alerts
			if a.LowCredit || a.OverLimit {
				alerts = append(alerts, overlays.Alert("Low WhatsApp Message Credits", "Your wa.bizflash.in account is running low on message credits. Top up your package to prevent delivery interruptions.", core.ToneWarning, true))
			}
			if a.NearExpiry {
				alerts = append(alerts, overlays.Alert("Subscription Near Expiry", "Your WhatsApp subscription is nearing expiration. Renew in the wa.bizflash.in customer portal.", core.ToneWarning, true))
			}
			if a.InstanceLimitReached {
				alerts = append(alerts, overlays.Alert("Device Limit Reached", "Maximum WhatsApp devices reached for your current plan.", core.ToneInfo, true))
			}
		}

		serverOpts := []forms.SelectOption{
			{Value: "", Label: "Auto-select recommended active server", Selected: wa.DefaultServerID == ""},
		}
		if st.WAServers != nil {
			for _, srv := range st.WAServers.Servers {
				lbl := srv.Name
				if srv.Location != "" {
					lbl += " (" + srv.Location + ")"
				}
				if srv.Recommended {
					lbl += " ★"
				}
				serverOpts = append(serverOpts, forms.SelectOption{
					Value:    srv.ID,
					Label:    lbl,
					Selected: srv.ID == wa.DefaultServerID,
				})
			}
		}

		apiHint := ctx.T("bizkit.secret.keep", "Leave blank to keep the currently saved encrypted secret.")
		apiPlaceholder := "Paste Bearer API Key from wa.bizflash.in/customer/api-keys"
		if wa.HasAPIKey() {
			apiPlaceholder = "Saved (" + config.MaskSecret(wa.APIKey) + ")"
		}

		showAdv := ctx.T("bizkit.advanced.show", "Advanced Options")
		hideAdv := ctx.T("bizkit.advanced.hide", "Hide Advanced Options")

		// Default device selector (live dropdown when devices exist, fallback text input otherwise)
		var defaultDeviceControl core.Node
		if len(st.WADevices) > 0 {
			defDevOpts := make([]forms.SelectOption, 0, len(st.WADevices)+2)
			defDevOpts = append(defDevOpts, forms.SelectOption{
				Value:    "",
				Label:    "Auto-detect connected device",
				Selected: wa.DefaultDeviceName == "",
			})
			matchedSaved := false
			for _, d := range st.WADevices {
				dn := d.EffectiveName()
				if dn == wa.DefaultDeviceName {
					matchedSaved = true
				}
				lbl := fmt.Sprintf("%s (%s)", dn, d.Status)
				if d.PhoneNumber != "" {
					lbl = fmt.Sprintf("%s · %s (%s)", dn, d.PhoneNumber, d.Status)
				}
				defDevOpts = append(defDevOpts, forms.SelectOption{
					Value:    dn,
					Label:    lbl,
					Selected: dn == wa.DefaultDeviceName,
				})
			}
			if wa.DefaultDeviceName != "" && !matchedSaved {
				defDevOpts = append(defDevOpts, forms.SelectOption{
					Value:    wa.DefaultDeviceName,
					Label:    wa.DefaultDeviceName + " (configured)",
					Selected: true,
				})
			}
			defaultDeviceControl = forms.Select("wa-default-device", "defaultDeviceName", defDevOpts, "")
		} else {
			defaultDeviceControl = forms.TextInput(forms.InputProps{
				ID: "wa-default-device", Name: "defaultDeviceName", Value: wa.DefaultDeviceName,
				Placeholder: "Leave blank to auto-detect connected device", IconLeft: icons.Smartphone,
				EnterKeyHint: "next", AutoCapitalize: "none",
			})
		}

		whSecretPlaceholder := "Optional HMAC-SHA256 signing secret (X-Webhook-Signature)"
		if wa.HasWebhookSecret() {
			whSecretPlaceholder = "Saved (" + config.MaskSecret(wa.WebhookSecret) + ")"
		}

		cfgForm := core.H("form", core.Attrs{
			"method": "POST",
			"action": core.SafeURL(st.BasePath + "/save/whatsapp"),
			"class":  "ui-form-staged",
		},
			core.H("input", core.Attrs{"type": "hidden", "name": "csrf_token", "value": st.CSRFToken}),
			layout.VStack(layout.StackProps{Gap: "1rem"},
				layout.HStack(layout.StackProps{Justify: "between", Align: "center", Wrap: true, Gap: "0.75rem"},
					forms.Switch("wa-enabled", "enabled", "Enable WhatsApp messaging integration", wa.Enabled, false),
					core.If(wa.HasAPIKey(), typography.Badge(ctx.T("bizkit.status.configured", "Configured"), core.ToneSuccess, typography.BadgeSoft, icons.KeySquare)),
				),
				core.H("div", core.Attrs{"class": "gbk-form-grid"},
					forms.FormField(forms.FieldProps{ID: "wa-base-url", Label: "WhatsApp Server Base URL", Required: true},
						forms.TextInput(forms.InputProps{
							ID: "wa-base-url", Name: "baseUrl", Type: "url", Value: wa.BaseURL,
							Placeholder: "https://wa.bizflash.in", IconLeft: icons.Globe,
							InputMode: "url", EnterKeyHint: "next",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "wa-api-key", Label: "Bearer API Key", Hint: apiHint},
						forms.PasswordInput(forms.InputProps{
							ID: "wa-api-key", Name: "apiKey", Value: "",
							Placeholder: apiPlaceholder, EnterKeyHint: "next", AutoComplete: "new-password",
						}),
					),
					forms.FormField(forms.FieldProps{ID: "wa-default-device", Label: "Default Device Name (deviceName)", Hint: "Auto-detects your connected device when left blank."},
						defaultDeviceControl,
					),
					forms.FormField(forms.FieldProps{ID: "wa-country-code", Label: "Default Country Code (E.164)"},
						forms.TextInput(forms.InputProps{
							ID: "wa-country-code", Name: "defaultCountryCode", Value: wa.DefaultCountryCode,
							Placeholder: "+91", IconLeft: icons.Phone,
							InputMode: "tel", EnterKeyHint: "done",
						}),
					),
				),
				core.H("div", core.Attrs{"class": "gbk-adv-bar"},
					buttons.Button(buttons.Props{
						Label:    showAdv,
						Variant:  buttons.VariantGhost,
						Tone:     core.ToneSecondary,
						Size:     core.SizeXS,
						IconLeft: icons.CloudCog,
						Class:    "ui-disclosure-more",
						Attrs: core.Attrs{
							"data-ui-expand-target": "gbk-wa-adv",
							"data-label-more":       showAdv,
							"data-label-less":       hideAdv,
							"aria-expanded":         "false",
						},
					}),
				),
				core.H("div", core.Attrs{"id": "gbk-wa-adv", "class": "ui-grow-panel", "hidden": core.BoolAttrValue},
					layout.VStack(layout.StackProps{Gap: "0.9rem"},
						core.H("div", core.Attrs{"class": "gbk-form-grid"},
							forms.FormField(forms.FieldProps{ID: "wa-webhook-url", Label: "Domain Webhook URL (Real-Time Events)", Hint: "Receives device.registered, connection.update, message.received, message.status."},
								forms.TextInput(forms.InputProps{
									ID: "wa-webhook-url", Name: "webhookUrl", Type: "url", Value: wa.WebhookURL,
									Placeholder: "https://yourdomain.com/api/whatsapp-webhook", IconLeft: icons.Webhook,
									InputMode: "url", EnterKeyHint: "next",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "wa-webhook-secret", Label: "Webhook Signing Secret (HMAC-SHA256)", Hint: apiHint},
								forms.PasswordInput(forms.InputProps{
									ID: "wa-webhook-secret", Name: "webhookSecret", Value: "",
									Placeholder: whSecretPlaceholder, EnterKeyHint: "next", AutoComplete: "new-password",
								}),
							),
							forms.FormField(forms.FieldProps{ID: "wa-default-server", Label: "Preferred Server Node"},
								forms.Select("wa-default-server", "defaultServerId", serverOpts, ""),
							),
							forms.FormField(forms.FieldProps{ID: "wa-timeout", Label: "HTTP Timeout (seconds)"},
								forms.TextInput(forms.InputProps{
									ID: "wa-timeout", Name: "timeoutSeconds", Type: "number", Value: strconv.Itoa(wa.TimeoutSeconds),
									Placeholder: "20", InputMode: "numeric", EnterKeyHint: "done",
								}),
							),
						),
						forms.Switch("wa-auto-mark-read", "autoMarkRead", "Auto-mark incoming WhatsApp messages as read (off by default — use POST /api/v1/messages/read manually)", wa.AutoMarkRead, false),
						layout.HStack(layout.StackProps{Wrap: true, Gap: "1rem"},
							core.If(wa.HasAPIKey(), forms.Checkbox("wa-clear-key", "clearApiKey", "1", ctx.T("bizkit.secret.clear", "Clear stored secret on save"), "", false, false)),
							core.If(wa.HasWebhookSecret(), forms.Checkbox("wa-clear-wh-secret", "clearWebhookSecret", "1", "Clear webhook signing secret on save", "", false, false)),
						),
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
			Title:    "Gateway Credentials & Defaults",
			Subtitle: "Connects to public /api/v1/* endpoints using Bearer API Key authentication.",
		}, cfgForm)

		devRows := make([][]core.Node, 0, len(st.WADevices))
		for _, d := range st.WADevices {
			tone := core.ToneWarning
			switch d.Status {
			case "CONNECTED":
				tone = core.ToneSuccess
			case "ERROR", "DISCONNECTED":
				tone = core.ToneDanger
			}
			actions := layout.HStack(layout.StackProps{Gap: "0.35rem", Wrap: true, Justify: "end"},
				core.If(d.Status != "CONNECTED", buttons.Button(buttons.Props{
					Label:    ctx.T("bizkit.wa.scanQR", "Scan QR"),
					Variant:  buttons.VariantSoft,
					Tone:     core.TonePrimary,
					Size:     core.SizeXS,
					IconLeft: icons.QrCode,
					Attrs:    core.Attrs{"data-gbk-action": "wa-scan-qr", "data-device-id": d.EffectiveID()},
				})),
				buttons.Button(buttons.Props{
					AriaLabel: "Delete " + d.EffectiveName(),
					Variant:   buttons.VariantGhost,
					Tone:      core.ToneDanger,
					Size:      core.SizeXS,
					IconLeft:  icons.Trash,
					IconOnly:  true,
					Attrs:     core.Attrs{"data-gbk-action": "wa-delete-device", "data-device-id": d.EffectiveID()},
				}),
			)
			devRows = append(devRows, []core.Node{
				layout.VStack(layout.StackProps{Gap: "0.15rem"},
					typography.Code(d.EffectiveName()),
					typography.Caption(d.EffectiveID()),
				),
				core.Text(fallbackDash(d.PhoneNumber)),
				typography.DotBadge(d.Status, tone),
				core.Text(fallbackDash(d.ServerName)),
				core.Text(ctx.Digits(strconv.Itoa(d.MessageCount))),
				actions,
			})
		}

		devicesCard := layout.Card(layout.CardProps{
			Title:    ctx.T("bizkit.wa.devices", "Connected WhatsApp Devices"),
			Subtitle: "Pair new devices with live QR scanning or disconnect unused sessions.",
			HeaderRight: buttons.Button(buttons.Props{
				Label:    ctx.T("bizkit.wa.addDevice", "Add Device"),
				Variant:  buttons.VariantOutline,
				Tone:     core.TonePrimary,
				Size:     core.SizeXS,
				IconLeft: icons.Plus,
				Disabled: !wa.HasAPIKey(),
				Attrs:    core.Attrs{"data-ui-modal-open": "gbk-wa-add-modal"},
			}),
		},
			data.Table(data.TableProps{
				Striped:       true,
				StackOnMobile: true,
				EmptyText:     "No WhatsApp devices found yet. Save your Bearer API Key and click Add Device to pair via QR.",
				Columns: []data.Column{
					{Header: "Device Name"},
					{Header: "Phone"},
					{Header: "Status"},
					{Header: "Server"},
					{Header: "Sent", Align: "right"},
					{Header: "Actions", Align: "right"},
				},
				Rows: devRows,
			}),
		)

		devOpts := make([]forms.SelectOption, 0, len(st.WADevices)+1)
		if wa.DefaultDeviceName != "" {
			devOpts = append(devOpts, forms.SelectOption{Value: wa.DefaultDeviceName, Label: wa.DefaultDeviceName + " (default)", Selected: true})
		}
		for _, d := range st.WADevices {
			if d.EffectiveName() == wa.DefaultDeviceName {
				continue
			}
			devOpts = append(devOpts, forms.SelectOption{Value: d.EffectiveName(), Label: fmt.Sprintf("%s (%s)", d.EffectiveName(), d.Status)})
		}
		if len(devOpts) == 0 {
			devOpts = append(devOpts, forms.SelectOption{Value: "", Label: "Configure or add a device first"})
		}

		sendTab := layout.VStack(layout.StackProps{Gap: "0.9rem", Class: "ui-form-staged"},
			core.H("div", core.Attrs{"class": "gbk-form-grid"},
				forms.FormField(forms.FieldProps{ID: "wa-test-to", Label: "Recipient Phone (E.164 or 10-digit)", Required: true},
					forms.TextInput(forms.InputProps{
						ID: "wa-test-to", Name: "testTo", Type: "tel",
						Placeholder: "+919960589622", IconLeft: icons.Phone,
						InputMode: "tel", EnterKeyHint: "next",
					}),
				),
				forms.FormField(forms.FieldProps{ID: "wa-test-device", Label: "Sending Device (deviceName)"},
					forms.Select("wa-test-device", "testDevice", devOpts, ""),
				),
			),
			forms.FormField(forms.FieldProps{ID: "wa-test-message", Label: "Message Text"},
				forms.Textarea("wa-test-message", "testMessage", "Hello from GoBizKit! WhatsApp gateway test successful.", "", 3, false, false),
			),
			forms.FormField(forms.FieldProps{ID: "wa-test-media", Label: "Media / Document Public URL (Optional)"},
				forms.TextInput(forms.InputProps{
					ID: "wa-test-media", Name: "testMedia", Type: "url",
					Placeholder: "https://example.com/invoice.pdf", IconLeft: icons.Paperclip,
					InputMode: "url", EnterKeyHint: "send",
				}),
			),
			buttons.Button(buttons.Props{
				Label:    ctx.T("bizkit.wa.sendTest", "Send Test Message"),
				Variant:  buttons.VariantSoft,
				Tone:     core.ToneSuccess,
				IconLeft: icons.Send,
				Disabled: !wa.HasAPIKey(),
				Attrs:    core.Attrs{"data-gbk-action": "wa-send-test"},
			}),
		)

		checkTab := layout.VStack(layout.StackProps{Gap: "0.9rem", Class: "ui-form-staged"},
			core.H("div", core.Attrs{"class": "gbk-form-grid"},
				forms.FormField(forms.FieldProps{ID: "wa-check-phone", Label: "Phone Number to Verify", Required: true},
					forms.TextInput(forms.InputProps{
						ID: "wa-check-phone", Name: "checkPhone", Type: "tel",
						Placeholder: "+919960589622", IconLeft: icons.Phone,
						InputMode: "tel", EnterKeyHint: "search",
					}),
				),
				forms.FormField(forms.FieldProps{ID: "wa-check-device", Label: "Check Via Device"},
					forms.Select("wa-check-device", "checkDevice", devOpts, ""),
				),
			),
			buttons.Button(buttons.Props{
				Label:    ctx.T("bizkit.wa.checkNum", "Check Number"),
				Variant:  buttons.VariantOutline,
				Tone:     core.TonePrimary,
				IconLeft: icons.CheckCircle,
				Disabled: !wa.HasAPIKey(),
				Attrs:    core.Attrs{"data-gbk-action": "wa-check-number"},
			}),
		)

		var histRows [][]core.Node
		if st.WAHistory != nil {
			for _, m := range st.WAHistory.Messages {
				tone := core.ToneInfo
				switch m.Status {
				case "sent", "delivered", "read":
					tone = core.ToneSuccess
				case "failed":
					tone = core.ToneDanger
				}
				histRows = append(histRows, []core.Node{
					typography.Code(m.To),
					core.Text(m.DeviceName),
					typography.Badge(m.Status, tone, typography.BadgeSoft),
					core.Text(truncateStr(m.Message, 48)),
				})
			}
		}
		queueTab := data.Table(data.TableProps{
			Compact:       true,
			StackOnMobile: true,
			EmptyText:     "No recent WhatsApp messages found.",
			Columns: []data.Column{
				{Header: "Recipient"},
				{Header: "Device"},
				{Header: "Status"},
				{Header: "Message"},
			},
			Rows: histRows,
		})

		webhookTab := layout.VStack(layout.StackProps{Gap: "0.9rem", Class: "ui-form-staged"},
			core.H("div", core.Attrs{"class": "gbk-form-grid"},
				forms.FormField(forms.FieldProps{ID: "wa-webhook-device", Label: "Target Device"},
					forms.Select("wa-webhook-device", "webhookDevice", devOpts, ""),
				),
				forms.FormField(forms.FieldProps{ID: "wa-webhook-active-url", Label: "Configured Domain Webhook"},
					forms.TextInput(forms.InputProps{
						ID: "wa-webhook-active-url", Name: "webhookPreview", Value: fallbackDash(wa.WebhookURL),
						IconLeft: icons.Webhook, ReadOnly: true,
					}),
				),
			),
			layout.HStack(layout.StackProps{Wrap: true, Gap: "0.6rem"},
				buttons.Button(buttons.Props{
					Label:    ctx.T("bizkit.wa.syncSettings", "Sync Device Settings"),
					Variant:  buttons.VariantOutline,
					Tone:     core.TonePrimary,
					Size:     core.SizeSM,
					IconLeft: icons.Refresh,
					Disabled: !wa.HasAPIKey(),
					Attrs:    core.Attrs{"data-gbk-action": "wa-sync-settings"},
				}),
				buttons.Button(buttons.Props{
					Label:    ctx.T("bizkit.wa.testWebhook", "Test Webhook Ping"),
					Variant:  buttons.VariantSoft,
					Tone:     core.ToneSuccess,
					Size:     core.SizeSM,
					IconLeft: icons.Webhook,
					Disabled: !wa.HasAPIKey(),
					Attrs:    core.Attrs{"data-gbk-action": "wa-test-webhook"},
				}),
			),
			data.Table(data.TableProps{
				Compact:       true,
				StackOnMobile: true,
				Columns: []data.Column{
					{Header: "HyperMeow v2 Endpoint"},
					{Header: "GoBizKit SDK Methods"},
				},
				Rows: [][]core.Node{
					{typography.Code("GET/PUT /api/v1/devices/{id}/settings"), typography.Caption("GetDeviceSettings, UpdateDeviceSettings, TestDeviceWebhook")},
					{typography.Code("POST /api/v1/messages/read"), typography.Caption("MarkMessagesRead (manual read / played receipts)")},
					{typography.Code("POST /api/v1/messages/interactive"), typography.Caption("SendInteractive, SendPoll, SendLocation, SendButtons, SendList")},
					{typography.Code("POST /api/v1/messages/actions"), typography.Caption("MessageAction, ReactToMessage, EditMessage, RevokeMessage, SendPresence")},
					{typography.Code("GET/POST /api/v1/groups"), typography.Caption("GroupsQuery, GroupsAction, ListGroups, CreateGroup, LeaveGroup")},
					{typography.Code("GET/POST /api/v1/newsletters"), typography.Caption("NewslettersQuery, NewslettersAction, ListNewsletters, Follow/Unfollow")},
					{typography.Code("GET/POST /api/v1/business"), typography.Caption("BusinessQuery, BusinessAction, GetBusinessProfile, GetBusinessCatalog")},
					{typography.Code("GET/POST /api/v1/privacy"), typography.Caption("PrivacyQuery, PrivacyAction, GetPrivacySettings, BlockUser, UnblockUser")},
					{typography.Code("GET/POST /api/v1/identity"), typography.Caption("IdentityQuery, IdentityAction, ResolveLID, GetProfilePicture, GetQRLink")},
				},
			}),
		)

		toolsCard := layout.Card(layout.CardProps{
			Title:    "WhatsApp Diagnostics & Testing",
			Subtitle: "Verify live number registration, queue test messages, inspect delivery logs, and test domain webhooks.",
			Attrs:    core.Attrs{"data-ui-reveal": "true"},
		},
			navigation.Tabs("gbk-wa-tools", navigation.TabsPill, []navigation.TabItem{
				{ID: "send", Label: ctx.T("bizkit.wa.sendTest", "Send Test Message"), Icon: icons.Send, Content: sendTab, Active: true},
				{ID: "check", Label: ctx.T("bizkit.wa.checkNum", "Check Number"), Icon: icons.CheckCircle, Content: checkTab},
				{ID: "history", Label: ctx.T("bizkit.wa.queue", "Queue & History"), Icon: icons.Clock, Content: queueTab},
				{ID: "webhook", Label: ctx.T("bizkit.wa.webhookTab", "Webhooks & v2"), Icon: icons.Webhook, Content: webhookTab},
			}),
			core.H("div", core.Attrs{"id": "gbk-wa-result", "class": "gbk-action-result", "hidden": core.BoolAttrValue}),
		)

		addDeviceModal := overlays.Modal(overlays.ModalProps{
			ID:       "gbk-wa-add-modal",
			Title:    ctx.T("bizkit.wa.addDevice", "Add Device"),
			Subtitle: "Creates a new session on wa.bizflash.in (auto-names if left blank) and opens the QR scanner.",
			Size:     core.SizeMD,
			Body: layout.VStack(layout.StackProps{Gap: "0.9rem", Class: "ui-form-staged"},
				forms.FormField(forms.FieldProps{ID: "wa-new-device-name", Label: "Device Name (Optional — Auto-generated if blank)", Hint: "Letters, numbers, underscores, and hyphens only. Leave blank or click Auto to generate."},
					layout.HStack(layout.StackProps{Gap: "0.5rem", Align: "center"},
						forms.TextInput(forms.InputProps{
							ID: "wa-new-device-name", Name: "newDeviceName",
							Placeholder: "Auto-generated (e.g. wa_20261229_101500_a1b2)", IconLeft: icons.Smartphone,
							AutoCapitalize: "none", EnterKeyHint: "next",
						}),
						buttons.Button(buttons.Props{
							Label:    "Auto",
							Variant:  buttons.VariantOutline,
							Tone:     core.TonePrimary,
							Size:     core.SizeSM,
							IconLeft: icons.Refresh,
							Attrs:    core.Attrs{"data-gbk-action": "wa-gen-device-name"},
						}),
					),
				),
				forms.FormField(forms.FieldProps{ID: "wa-new-device-server", Label: "WhatsApp Server Node"},
					forms.Select("wa-new-device-server", "newDeviceServer", serverOpts, ""),
				),
				forms.FormField(forms.FieldProps{ID: "wa-new-device-desc", Label: "Description (Optional)"},
					forms.TextInput(forms.InputProps{
						ID: "wa-new-device-desc", Name: "newDeviceDesc",
						Placeholder: "Primary billing notifications device", EnterKeyHint: "done",
					}),
				),
				forms.Checkbox("wa-new-device-default", "newDeviceDefault", "1", "Set as Default Sending Device & Enable WhatsApp", "Automatically use this device for invoices, alerts, and reports.", true, false),
			),
			Footer: layout.HStack(layout.StackProps{Gap: "0.5rem", Justify: "end"},
				buttons.Button(buttons.Props{
					Label:   ctx.T("action.cancel", "Cancel"),
					Variant: buttons.VariantGhost,
					Tone:    core.ToneSecondary,
					Attrs:   core.Attrs{"data-ui-modal-close": "gbk-wa-add-modal"},
				}),
				buttons.Button(buttons.Props{
					Label:    "Create & Show QR",
					Variant:  buttons.VariantSolid,
					Tone:     core.TonePrimary,
					IconLeft: icons.QrCode,
					Attrs:    core.Attrs{"data-gbk-action": "wa-add-device"},
				}),
			),
		})

		qrModal := overlays.Modal(overlays.ModalProps{
			ID:       "gbk-qr-modal",
			Title:    ctx.T("bizkit.wa.qrTitle", "Pair WhatsApp Device"),
			Subtitle: ctx.T("bizkit.wa.qrSubtitle", "Scan this QR code with WhatsApp on your phone. Status updates automatically."),
			Size:     core.SizeSM,
			Body: core.H("div", core.Attrs{"class": "gbk-qr-stage"},
				core.H("div", core.Attrs{"id": "gbk-qr-device-name", "class": "ui-code"}, core.Text("")),
				core.H("div", core.Attrs{"id": "gbk-qr-skeleton"}, overlays.Skeleton("220px", "220px", "0.5rem")),
				core.H("img", core.Attrs{
					"id":     "gbk-qr-img",
					"class":  "gbk-qr-img",
					"alt":    "WhatsApp device pairing QR code",
					"src":    "",
					"hidden": core.BoolAttrValue,
				}),
				core.H("p", core.Attrs{"id": "gbk-qr-status", "class": "ui-text ui-text-muted"}, core.Text("Waiting for QR...")),
				typography.Caption("WhatsApp > Menu > Linked Devices > Link a Device"),
			),
			Footer: layout.HStack(layout.StackProps{Gap: "0.5rem", Justify: "between"},
				buttons.Button(buttons.Props{
					Label:    "Refresh QR",
					Variant:  buttons.VariantOutline,
					Tone:     core.ToneSecondary,
					Size:     core.SizeSM,
					IconLeft: icons.Refresh,
					Attrs:    core.Attrs{"data-gbk-action": "wa-refresh-qr"},
				}),
				buttons.Button(buttons.Props{
					Label:   ctx.T("action.close", "Close"),
					Variant: buttons.VariantSolid,
					Tone:    core.TonePrimary,
					Size:    core.SizeSM,
					Attrs:   core.Attrs{"data-ui-modal-close": "gbk-qr-modal"},
				}),
			),
		})

		nodes := []core.Node{head, renderFlash(st.Flash), metrics}
		if quotaMeter != nil {
			nodes = append(nodes, quotaMeter)
		}
		nodes = append(nodes, alerts...)
		nodes = append(nodes, configCard, devicesCard, toolsCard, addDeviceModal, qrModal)
		return layout.VStack(layout.StackProps{Gap: "1.25rem"}, nodes...).Render(ctx)
	})
}

func truncateStr(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen]) + "…"
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f
		}
	}
	return 0
}
