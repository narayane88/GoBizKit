package settingsui

import (
	"github.com/narayane88/GoUILib/components/buttons"
	"github.com/narayane88/GoUILib/components/composite"
	"github.com/narayane88/GoUILib/components/layout"
	"github.com/narayane88/GoUILib/components/navigation"
	"github.com/narayane88/GoUILib/components/overlays"
	"github.com/narayane88/GoUILib/components/typography"
	"github.com/narayane88/GoUILib/core"
	"github.com/narayane88/GoUILib/i18n"
	"github.com/narayane88/GoUILib/icons"
	"github.com/narayane88/GoUILib/theme"
)

// RenderTab renders just the inner settings page node (without Navbar/Sidebar/HTML shell)
// so host applications that already use GoUILib directly can embed any tab inside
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

// RenderShell wraps RenderTab(st) inside a complete, device-responsive GoUILib v2.1.0
// shell featuring Navbar (with LanguageIconMenu + ThemeIconMenu), ResponsiveSidebar,
// BottomNav for phones, and ToastContainer.
func (u *UI) RenderShell(st PageState) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		navLinks := u.navLinks(ctx, st.ActiveTab)

		brand := core.H("a", core.Attrs{
			"href":  core.SafeURL(u.opts.BasePath),
			"class": "ui-hstack",
			"style": "gap:0.55rem;align-items:center;text-decoration:none;color:inherit;font-weight:700;",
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
			composite.LanguageIconMenu(u.catalog, composite.IconMenuOptions{IncludeDigits: true}),
			composite.ThemeIconMenu(u.themes, ctx.Theme()),
		)

		sidebarGroups := []navigation.SidebarGroup{
			{
				Heading: ctx.T("bizkit.nav.section", "Integrations"),
				Items:   navLinks,
			},
		}
		sidebarFooter := layout.VStack(layout.StackProps{Gap: "0.25rem"},
			typography.Caption("GoBizKit v1.0.0"),
			typography.Caption("UI: GoUILib v2.1.0"),
		)

		mainContent := layout.Container("xl",
			core.H("div", core.Attrs{"class": "gbk-main-pad"}, RenderTab(st)),
		)

		return core.Fragment(
			navigation.Navbar(brand, navLinks, headerActions),
			navigation.ResponsiveSidebar("gbk-settings-sidebar", ctx.T("bizkit.title", "Integration Settings"), sidebarGroups, sidebarFooter, mainContent),
			navigation.BottomNav(navLinks),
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
			Icon:   icons.ShieldCheck,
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

// DefaultThemeManager returns theme.DefaultManager configured with a crisp technical material default.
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
