package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// FileStore persists settings atomically to a JSON file on disk.
// When an encryption key is provided, sensitive credentials (SMTP password,
// WhatsApp API key, License key) are encrypted at rest with AES-256-GCM.
type FileStore struct {
	path string
	key  []byte
	mu   sync.RWMutex
}

// NewFileStore creates a FileStore at path. Pass a non-empty secret passphrase
// (e.g. from an environment variable) to encrypt credentials at rest.
func NewFileStore(path string, encryptionSecret string) *FileStore {
	var key []byte
	if encryptionSecret != "" {
		key = DeriveKey(encryptionSecret)
	}
	return &FileStore{
		path: path,
		key:  key,
	}
}

// Path returns the backing file path.
func (f *FileStore) Path() string { return f.path }

// Load reads and decrypts settings from disk. If the file does not exist yet,
// DefaultSettings() is returned with no error.
func (f *FileStore) Load(_ context.Context) (*config.Settings, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	data, err := os.ReadFile(f.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return config.DefaultSettings(), nil
		}
		return nil, fmt.Errorf("store: read %s: %w", f.path, err)
	}

	s := config.DefaultSettings()
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("store: parse %s: %w", f.path, err)
	}
	if err := decryptSettings(s, f.key); err != nil {
		return nil, err
	}
	s.Normalize()
	return s, nil
}

// Save encrypts secrets and atomically writes settings to disk.
func (f *FileStore) Save(_ context.Context, s *config.Settings) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	cp := s.Clone()
	cp.Normalize()
	cp.UpdatedAt = time.Now().UTC()

	if err := encryptSettings(cp, f.key); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return fmt.Errorf("store: marshal settings: %w", err)
	}

	dir := filepath.Dir(f.path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("store: mkdir %s: %w", dir, err)
		}
	}

	tmpPath := f.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("store: write temp file: %w", err)
	}
	if err := os.Rename(tmpPath, f.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("store: rename temp file: %w", err)
	}
	return nil
}

func encryptSettings(s *config.Settings, key []byte) error {
	if len(key) == 0 {
		return nil
	}
	var err error
	if s.Email.Password, err = EncryptString(s.Email.Password, key); err != nil {
		return fmt.Errorf("store: encrypt email password: %w", err)
	}
	if s.WhatsApp.APIKey, err = EncryptString(s.WhatsApp.APIKey, key); err != nil {
		return fmt.Errorf("store: encrypt whatsapp api key: %w", err)
	}
	if s.WhatsApp.WebhookSecret, err = EncryptString(s.WhatsApp.WebhookSecret, key); err != nil {
		return fmt.Errorf("store: encrypt whatsapp webhook secret: %w", err)
	}
	if s.License.LicenseKey, err = EncryptString(s.License.LicenseKey, key); err != nil {
		return fmt.Errorf("store: encrypt license key: %w", err)
	}
	return nil
}

func decryptSettings(s *config.Settings, key []byte) error {
	var err error
	if s.Email.Password, err = DecryptString(s.Email.Password, key); err != nil {
		return fmt.Errorf("store: decrypt email password: %w", err)
	}
	if s.WhatsApp.APIKey, err = DecryptString(s.WhatsApp.APIKey, key); err != nil {
		return fmt.Errorf("store: decrypt whatsapp api key: %w", err)
	}
	if s.WhatsApp.WebhookSecret, err = DecryptString(s.WhatsApp.WebhookSecret, key); err != nil {
		return fmt.Errorf("store: decrypt whatsapp webhook secret: %w", err)
	}
	if s.License.LicenseKey, err = DecryptString(s.License.LicenseKey, key); err != nil {
		return fmt.Errorf("store: decrypt license key: %w", err)
	}
	return nil
}
