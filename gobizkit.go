// Package gobizkit provides an installable, pure Go 1.26+ toolkit combining
// SMTP Email, WhatsApp (wa.bizflash.in /api/v1/*), and License Manager (bizflash.in)
// with encrypted pluggable settings persistence.
//
// Core packages have zero dependency on GoUILib/v4. For reusable, responsive,
// EN/HI/MR settings pages built with github.com/narayane88/GoUILib/v4@v4.0.0,
// import github.com/narayane88/GoBizKit/settingsui.
package gobizkit

import (
	"context"
	"fmt"
	"sync"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/email"
	"github.com/narayane88/GoBizKit/licensing"
	"github.com/narayane88/GoBizKit/store"
	"github.com/narayane88/GoBizKit/whatsapp"
)

// Options configures a unified GoBizKit Manager.
type Options struct {
	Store                store.Store
	LicenseSigningSecret string // used to HMAC-sign offline license grace cache
	OnSettingsChanged    func(s *config.Settings)
}

// Manager ties together settings persistence and live-reloading Email, WhatsApp,
// and License clients. Updating settings through SaveSettings or settingsui
// immediately refreshes all service clients safely.
type Manager struct {
	mu       sync.RWMutex
	store    store.Store
	opts     Options
	settings *config.Settings
	email    *email.Client
	whatsapp *whatsapp.Client
	license  *licensing.Manager
}

// New initializes a Manager by loading settings from opts.Store (or MemoryStore if nil).
func New(ctx context.Context, opts Options) (*Manager, error) {
	if opts.Store == nil {
		opts.Store = store.NewMemoryStore(config.DefaultSettings())
	}
	s, err := opts.Store.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("gobizkit: load settings: %w", err)
	}
	s.Normalize()

	m := &Manager{
		store: opts.Store,
		opts:  opts,
	}
	m.applySettingsLocked(s)
	return m, nil
}

// Settings returns a safe copy of the active Settings.
func (m *Manager) Settings() *config.Settings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Clone()
}

// SaveSettings validates, persists, and hot-reloads all service clients.
func (m *Manager) SaveSettings(ctx context.Context, s *config.Settings) error {
	if s == nil {
		return fmt.Errorf("gobizkit: settings cannot be nil")
	}
	cp := s.Clone()
	cp.Normalize()
	if err := cp.Validate(); err != nil {
		return err
	}
	if err := m.store.Save(ctx, cp); err != nil {
		return err
	}
	m.mu.Lock()
	m.applySettingsLocked(cp)
	cb := m.opts.OnSettingsChanged
	m.mu.Unlock()

	if cb != nil {
		cb(cp.Clone())
	}
	return nil
}

// UpdateSettings loads the current settings, applies fn, validates, saves, and hot-reloads clients.
func (m *Manager) UpdateSettings(ctx context.Context, fn func(s *config.Settings)) error {
	cp := m.Settings()
	fn(cp)
	return m.SaveSettings(ctx, cp)
}

// Email returns the active SMTP email client.
func (m *Manager) Email() *email.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.email
}

// WhatsApp returns the active wa.bizflash.in client.
func (m *Manager) WhatsApp() *whatsapp.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.whatsapp
}

// License returns the active bizflash.in License Manager.
func (m *Manager) License() *licensing.Manager {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.license
}

func (m *Manager) applySettingsLocked(s *config.Settings) {
	cp := s.Clone()
	cp.Normalize()
	m.settings = cp
	m.email = email.NewClient(cp.Email)
	m.whatsapp = whatsapp.NewClient(cp.WhatsApp)
	m.license = licensing.NewManager(cp.License, m.opts.LicenseSigningSecret, func(signed string) {
		m.mu.Lock()
		if m.settings != nil {
			m.settings.License.CachedSnapshot = signed
			snapCopy := m.settings.Clone()
			m.mu.Unlock()
			_ = m.store.Save(context.Background(), snapCopy)
			return
		}
		m.mu.Unlock()
	})
}
