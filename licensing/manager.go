package licensing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

type signedSnapshot struct {
	Payload   ValidateResponse `json:"payload"`
	MachineID string           `json:"machineId"`
	KeyHash   string           `json:"keyHash"`
	SavedAt   time.Time        `json:"savedAt"`
	Signature string           `json:"sig"`
}

// Manager coordinates online validation, activation, feature gating, AMC inspection,
// and tamper-evident HMAC-signed offline grace caching.
type Manager struct {
	mu            sync.RWMutex
	client        *Client
	signingSecret string
	lastStatus    *ValidateResponse
	lastChecked   time.Time
	onCacheUpdate func(signed string)
}

// NewManager creates a License Manager from cfg and an application-specific signingSecret
// used to HMAC-sign offline grace snapshots.
func NewManager(cfg config.LicenseConfig, signingSecret string, onCacheUpdate func(signed string)) *Manager {
	if signingSecret == "" {
		signingSecret = "gobizkit-default-license-signing-secret"
	}
	m := &Manager{
		client:        NewClient(cfg),
		signingSecret: signingSecret,
		onCacheUpdate: onCacheUpdate,
	}
	if cfg.CachedSnapshot != "" {
		if snap, err := m.verifySnapshot(cfg.CachedSnapshot, cfg.LicenseKey, m.client.EffectiveMachineID(), cfg.OfflineGraceHours); err == nil {
			m.lastStatus = snap
		}
	}
	return m
}

// Client returns the underlying License HTTP client.
func (m *Manager) Client() *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.client
}

// Status returns the most recently validated license state (may be nil before first check).
func (m *Manager) Status() *ValidateResponse {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.lastStatus == nil {
		return nil
	}
	cp := *m.lastStatus
	return &cp
}

// IsValid reports whether the current cached/validated license is valid.
func (m *Manager) IsValid() bool {
	st := m.Status()
	return st != nil && st.Valid && !st.IsExpired
}

// HasFeature checks if the active license grants featureKey (strictly by unique FeatureKey).
func (m *Manager) HasFeature(featureKey string) bool {
	st := m.Status()
	return st != nil && st.HasFeature(featureKey)
}

// IsAMCActive reports whether the license has an active AMC term.
func (m *Manager) IsAMCActive() bool {
	st := m.Status()
	return st != nil && st.IsAMCActive()
}

// Activate activates this device against bizflash.in and caches the verified license state.
func (m *Manager) Activate(ctx context.Context, req ActivateRequest) (*ActivateResponse, error) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()

	resp, err := client.Activate(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Success {
		v := &ValidateResponse{
			Valid:         true,
			Message:       resp.Message,
			ExpiresAt:     resp.ExpiresAt,
			DaysRemaining: resp.DaysRemaining,
			IsExpired:     resp.IsExpired,
			IsPerpetual:   resp.IsPerpetual,
			Expiry:        resp.Expiry,
			Product:       resp.Product,
			License:       resp.License,
			AMC:           resp.AMC,
			FeatureKeys:   resp.FeatureKeys,
			Features:      resp.Features,
			Activation:    resp.Activation,
			CheckedAt:     time.Now().UTC().Format(time.RFC3339),
			StatusCode:    resp.StatusCode,
			RateLimit:     resp.RateLimit,
		}
		m.storeValidSnapshot(v, req.Key, client.EffectiveMachineID())
	}
	return resp, nil
}

// Validate validates the license online against bizflash.in.
// If the server is unreachable due to a network error AND a valid HMAC-signed offline snapshot
// exists within OfflineGraceHours, the cached snapshot is returned with FromOfflineCache=true.
func (m *Manager) Validate(ctx context.Context, req ValidateRequest) (*ValidateResponse, error) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()

	cfg := client.Config()
	key := strings.TrimSpace(req.Key)
	if key == "" {
		key = cfg.LicenseKey
	}
	machineID := strings.TrimSpace(req.MachineID)
	if machineID == "" {
		machineID = client.EffectiveMachineID()
	}

	resp, err := client.Validate(ctx, req)
	if err != nil {
		if cfg.OfflineGraceHours > 0 && cfg.CachedSnapshot != "" {
			if cached, cacheErr := m.verifySnapshot(cfg.CachedSnapshot, key, machineID, cfg.OfflineGraceHours); cacheErr == nil {
				m.mu.Lock()
				m.lastStatus = cached
				m.mu.Unlock()
				return cached, nil
			}
		}
		return nil, err
	}

	m.mu.Lock()
	m.lastStatus = resp
	m.lastChecked = time.Now().UTC()
	m.mu.Unlock()

	if resp.Valid {
		m.storeValidSnapshot(resp, key, machineID)
	}
	return resp, nil
}

// Deactivate deactivates this device on bizflash.in and clears the local cached validation state.
func (m *Manager) Deactivate(ctx context.Context, req DeactivateRequest) (*DeactivateResponse, error) {
	m.mu.RLock()
	client := m.client
	cb := m.onCacheUpdate
	m.mu.RUnlock()

	resp, err := client.Deactivate(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Success {
		m.mu.Lock()
		m.lastStatus = nil
		m.mu.Unlock()
		if cb != nil {
			cb("")
		}
	}
	return resp, nil
}

func (m *Manager) storeValidSnapshot(v *ValidateResponse, key, machineID string) {
	m.mu.Lock()
	m.lastStatus = v
	m.lastChecked = time.Now().UTC()
	cb := m.onCacheUpdate
	if key == "" {
		key = m.client.cfg.LicenseKey
	}
	signed, err := m.signSnapshot(*v, key, machineID)
	if err == nil {
		m.client.cfg.CachedSnapshot = signed
	}
	m.mu.Unlock()

	if err == nil && cb != nil {
		cb(signed)
	}
}

func (m *Manager) signSnapshot(v ValidateResponse, key, machineID string) (string, error) {
	v.FromOfflineCache = false
	snap := signedSnapshot{
		Payload:   v,
		MachineID: machineID,
		KeyHash:   hashKey(key),
		SavedAt:   time.Now().UTC(),
	}
	macBytes, err := m.computeMAC(snap.Payload, snap.MachineID, snap.KeyHash, snap.SavedAt)
	if err != nil {
		return "", err
	}
	snap.Signature = base64.StdEncoding.EncodeToString(macBytes)
	raw, err := json.Marshal(snap)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

func (m *Manager) verifySnapshot(encoded, key, machineID string, graceHours int) (*ValidateResponse, error) {
	if graceHours <= 0 {
		return nil, errors.New("licensing: offline grace period disabled")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("licensing: decode offline cache: %w", err)
	}
	var snap signedSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("licensing: unmarshal offline cache: %w", err)
	}
	if snap.MachineID != machineID || snap.KeyHash != hashKey(key) {
		return nil, errors.New("licensing: offline cache mismatch for machine or license key")
	}
	expectedMAC, err := m.computeMAC(snap.Payload, snap.MachineID, snap.KeyHash, snap.SavedAt)
	if err != nil {
		return nil, err
	}
	gotMAC, err := base64.StdEncoding.DecodeString(snap.Signature)
	if err != nil || !hmac.Equal(expectedMAC, gotMAC) {
		return nil, errors.New("licensing: offline cache signature invalid")
	}
	if time.Since(snap.SavedAt) > time.Duration(graceHours)*time.Hour {
		return nil, errors.New("licensing: offline grace period expired")
	}
	if snap.Payload.ExpiresAt != nil && *snap.Payload.ExpiresAt != "" {
		if exp, err := time.Parse(time.RFC3339, *snap.Payload.ExpiresAt); err == nil && time.Now().After(exp) {
			return nil, errors.New("licensing: cached license has expired")
		}
	}
	res := snap.Payload
	res.FromOfflineCache = true
	return &res, nil
}

func (m *Manager) computeMAC(v ValidateResponse, machineID, keyHash string, savedAt time.Time) ([]byte, error) {
	canonical, err := json.Marshal(struct {
		Payload   ValidateResponse `json:"p"`
		MachineID string           `json:"m"`
		KeyHash   string           `json:"k"`
		SavedAt   int64            `json:"t"`
	}{
		Payload:   v,
		MachineID: machineID,
		KeyHash:   keyHash,
		SavedAt:   savedAt.Unix(),
	})
	if err != nil {
		return nil, err
	}
	h := hmac.New(sha256.New, []byte(m.signingSecret))
	h.Write(canonical)
	return h.Sum(nil), nil
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	return base64.StdEncoding.EncodeToString(sum[:16])
}
