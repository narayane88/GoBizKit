package settingsui

import (
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/navigation"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/theme"
)

// RenderTab renders just the inner settings page node (without Navbar/Sidebar/HTML shell)
// so host applications that already use GoUILib/v4 directly can embed any tab inside
// their own Web or Desktop layout.
func RenderTab(st PageState) core.Node {
	switch st.ActiveTab {
	case TabEmail:
		return EmailPanel(st)
	case TabWhatsApp:
		return WhatsAppPanel(st)
	case TabLicense:
		return LicensePanel(st)
	default:
		return OverviewPanel(st)
	}
}

// RenderShell wraps RenderTab(st) inside a complete, device-responsive GoUILib v4.0.0
// shell featuring SkipLink, Navbar (with CommandPaletteTrigger, LanguageIconMenu &
// ThemeIconMenu), ResponsiveSidebar (with DensitySwitcher), semantic <main>,
// BottomNav for phones, Ctrl+K CommandPalette, and ToastContainer.
func (u *UI) RenderShell(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		navLinks := u.navLinks(ctx, st.ActiveTab)

		brand := core.H("a", core.Attrs{
			"href":  core.SafeURL(u.opts.BasePath),
			"class": "gbk-brand-link",
		},
			icons.Render(icons.Sliders, icons.Options{Size: core.SizeMD}),
			core.H("span", nil, core.Text(u.opts.AppName)),
		)

		headerActions := layout.HStack(layout.StackProps{Gap: "0.4rem", Align: "center"},
			core.If(u.opts.BackURL != "", buttons.Button(buttons.Props{
				Label:    u.backLabel(ctx),
				Href:     u.opts.BackURL,
				Variant:  buttons.VariantGhost,
				Tone:     core.ToneSecondary,
				Size:     core.SizeSM,
				IconLeft: icons.ArrowLeft,
			})),
			layout.HideOn("mobile", navigation.CommandPaletteTrigger("gbk-cmd-palette")),
			composite.LanguageIconMenu(u.catalog, composite.IconMenuOptions{IncludeDigits: true}),
			composite.ThemeIconMenu(u.themes, ctx.Theme()),
		)

		sidebarGroups := []navigation.SidebarGroup{
			{
				Heading: ctx.T("bizkit.nav.section", "Integrations"),
				Items:   navLinks,
			},
		}
		sidebarFooter := layout.VStack(layout.StackProps{Gap: "0.6rem"},
			composite.DensitySwitcher(),
			layout.VStack(layout.StackProps{Gap: "0.15rem"},
				typography.Caption("GoBizKit v1.1.0"),
				typography.Caption("UI: GoUILib v4.0.0"),
			),
		)

		mainContent := core.H("main", core.Attrs{"id": "main-content", "tabindex": "-1"},
			layout.Container("xl",
				core.H("div", core.Attrs{"class": "gbk-main-pad"}, RenderTab(st)),
			),
		)

		cmdPalette := overlays.CommandPalette(overlays.CommandPaletteProps{
			ID:    "gbk-cmd-palette",
			Title: ctx.T("bizkit.cmd.title", "Quick Jump & Settings Commands"),
			Groups: []overlays.CommandGroup{
				{
					Heading: ctx.T("bizkit.cmd.pages", "Settings Pages"),
					Items: []overlays.CommandItem{
						{Label: ctx.T("bizkit.nav.overview", "Overview"), Description: "Unified Email, WhatsApp & License health", Icon: icons.Activity, Href: u.opts.BasePath + "?tab=overview", Shortcut: []string{"G", "O"}},
						{Label: ctx.T("bizkit.nav.email", "Email (SMTP)"), Description: "SMTP host, STARTTLS/SMTPS, test delivery", Icon: icons.Mail, Href: u.opts.BasePath + "?tab=email", Shortcut: []string{"G", "E"}},
						{Label: ctx.T("bizkit.nav.whatsapp", "WhatsApp"), Description: "wa.bizflash.in devices, QR pairing & credits", Icon: icons.WhatsApp, Href: u.opts.BasePath + "?tab=whatsapp", Shortcut: []string{"G", "W"}},
						{Label: ctx.T("bizkit.nav.license", "License"), Description: "bizflash.in activation, AMC & FEAT_* ledger", Icon: icons.ShieldKey, Href: u.opts.BasePath + "?tab=license", Shortcut: []string{"G", "L"}},
					},
				},
				{
					Heading: ctx.T("bizkit.cmd.appearance", "Theme & Language"),
					Items: []overlays.CommandItem{
						{Label: "Theme: Cobalt", Description: "Technical modern minimal paper", Icon: icons.Palette, SetTheme: "cobalt"},
						{Label: "Theme: Studio", Description: "Editorial dot-grid proof paper", Icon: icons.Palette, SetTheme: "studio"},
						{Label: "Theme: Dusk", Description: "Atmospheric twilight dark slate", Icon: icons.Moon, SetTheme: "dusk"},
						{Label: "Theme: System Auto", Description: "Follow OS light/dark preference", Icon: icons.SunMoon, SetTheme: "auto"},
						{Label: "Language: English", Icon: icons.Languages, SetLang: "en"},
						{Label: "Language: हिन्दी (Hindi)", Icon: icons.Languages, SetLang: "hi"},
						{Label: "Language: मराठी (Marathi)", Icon: icons.Languages, SetLang: "mr"},
					},
				},
			},
		})

		return core.Fragment(
			navigation.SkipLink("main-content"),
			navigation.Navbar(brand, navLinks, headerActions),
			navigation.ResponsiveSidebar("gbk-settings-sidebar", ctx.T("bizkit.title", "Integration Settings"), sidebarGroups, sidebarFooter, mainContent),
			navigation.BottomNav(navLinks),
			cmdPalette,
			overlays.ToastContainer(),
		).Render(ctx)
	})
}

func (u *UI) navLinks(ctx *core.RenderContext, active Tab) []navigation.NavLink {
	base := u.opts.BasePath
	return []navigation.NavLink{
		{
			Label:  ctx.T("bizkit.nav.overview", "Overview"),
			Href:   base + "?tab=overview",
			Icon:   icons.Activity,
			Active: active == TabOverview || active == "",
		},
		{
			Label:  ctx.T("bizkit.nav.email", "Email (SMTP)"),
			Href:   base + "?tab=email",
			Icon:   icons.Mail,
			Active: active == TabEmail,
		},
		{
			Label:  ctx.T("bizkit.nav.whatsapp", "WhatsApp"),
			Href:   base + "?tab=whatsapp",
			Icon:   icons.WhatsApp,
			Active: active == TabWhatsApp,
		},
		{
			Label:  ctx.T("bizkit.nav.license", "License"),
			Href:   base + "?tab=license",
			Icon:   icons.ShieldKey,
			Active: active == TabLicense,
		},
	}
}

func (u *UI) backLabel(ctx *core.RenderContext) string {
	if u.opts.BackLabel != "" {
		return u.opts.BackLabel
	}
	return ctx.T("bizkit.nav.back", "Back to App")
}

func ensureThemes(m *theme.Manager, defaultTheme string) *theme.Manager {
	if m == nil {
		m = theme.DefaultManager
	}
	if defaultTheme != "" {
		m.SetDefault(defaultTheme)
	}
	return m
}

func ensureCatalog(c *i18n.Catalog) *i18n.Catalog {
	if c == nil {
		c = i18n.DefaultCatalog
	}
	RegisterI18n(c)
	return c
}
