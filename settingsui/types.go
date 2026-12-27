package settingsui

import (
	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/licensing"
	"github.com/narayane88/GoBizKit/whatsapp"
)

// Tab identifies one of the four reusable settings pages.
type Tab string

const (
	TabOverview Tab = "overview"
	TabEmail    Tab = "email"
	TabWhatsApp Tab = "whatsapp"
	TabLicense  Tab = "license"
)

// FlashMessage holds a user-facing banner message after a POST save/action.
type FlashMessage struct {
	Tone    string // success, warning, danger, info
	Title   string
	Message string
}

// PageState aggregates live configuration and runtime diagnostics passed to each panel renderer.
type PageState struct {
	BasePath     string
	ActiveTab    Tab
	CSRFToken    string
	Settings     *config.Settings
	Flash        *FlashMessage
	MachineID    string
	Hostname     string
	LicenseState *licensing.ValidateResponse

	// Live WhatsApp diagnostics (fetched on-demand when configured)
	WADevices      []whatsapp.Device
	WAServers      *whatsapp.ServersResult
	WASubscription *whatsapp.SubscriptionResult
	WAQueue        *whatsapp.QueueResult
	WAHistory      *whatsapp.HistoryResult
	WAErr          string
}
