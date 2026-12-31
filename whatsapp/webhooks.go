package whatsapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// DeviceSettings represents per-device read-receipt and external webhook settings
// from GET / PUT /api/v1/devices/{deviceId}/settings.
type DeviceSettings struct {
	DeviceID         string `json:"deviceId,omitempty"`
	DeviceName       string `json:"deviceName,omitempty"`
	AutoMarkRead     bool   `json:"autoMarkRead"`
	WebhookURL       string `json:"webhookUrl,omitempty"`
	HasWebhookSecret bool   `json:"hasWebhookSecret"`
	SyncedToServer   bool   `json:"syncedToServer,omitempty"`
	ServerError      string `json:"serverError,omitempty"`
}

// UpdateDeviceSettingsRequest configures PUT /api/v1/devices/{deviceId}/settings.
// Use pointer fields so callers can update any subset without clobbering other fields.
type UpdateDeviceSettingsRequest struct {
	AutoMarkRead  *bool   `json:"autoMarkRead,omitempty"`
	WebhookURL    *string `json:"webhookUrl,omitempty"`
	WebhookSecret *string `json:"webhookSecret,omitempty"`
}

// WebhookTestResult represents POST /api/v1/devices/{deviceId}/webhook/test.
type WebhookTestResult struct {
	Success    bool   `json:"success"`
	TargetURL  string `json:"targetUrl,omitempty"`
	StatusCode int    `json:"statusCode,omitempty"`
	LatencyMs  int64  `json:"latencyMs,omitempty"`
	Error      string `json:"error,omitempty"`
}

// WebhookEvent represents a real-time HyperMeow v2 webhook payload pushed to your external domain.
// Events include: device.registered, connection.update, message.received, message.status,
// account.disconnected, and webhook.test.
type WebhookEvent struct {
	Event     string         `json:"event"`
	AccountID string         `json:"accountId"`
	Timestamp string         `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

// GetDeviceSettings reads per-device autoMarkRead and external webhook settings via
// GET /api/v1/devices/{deviceIdOrName}/settings.
func (c *Client) GetDeviceSettings(ctx context.Context, deviceIDOrName string) (*DeviceSettings, error) {
	id, err := c.ResolveDeviceName(ctx, deviceIDOrName)
	if err != nil {
		return nil, err
	}
	var out DeviceSettings
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/devices/"+url.PathEscape(id)+"/settings", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDeviceSettings updates per-device autoMarkRead, webhookUrl, and/or webhookSecret
// without interrupting the active WhatsApp session via PUT /api/v1/devices/{deviceIdOrName}/settings.
func (c *Client) UpdateDeviceSettings(ctx context.Context, deviceIDOrName string, req UpdateDeviceSettingsRequest) (*DeviceSettings, error) {
	id, err := c.ResolveDeviceName(ctx, deviceIDOrName)
	if err != nil {
		return nil, err
	}
	if req.AutoMarkRead == nil && req.WebhookURL == nil && req.WebhookSecret == nil {
		return nil, errors.New("whatsapp: provide autoMarkRead, webhookUrl, or webhookSecret")
	}
	var out DeviceSettings
	if err := c.doJSON(ctx, http.MethodPut, "/api/v1/devices/"+url.PathEscape(id)+"/settings", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TestDeviceWebhook triggers a synchronous signed webhook.test ping to the device's
// registered external webhookUrl via POST /api/v1/devices/{deviceIdOrName}/webhook/test.
func (c *Client) TestDeviceWebhook(ctx context.Context, deviceIDOrName string) (*WebhookTestResult, error) {
	id, err := c.ResolveDeviceName(ctx, deviceIDOrName)
	if err != nil {
		return nil, err
	}
	var out WebhookTestResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/devices/"+url.PathEscape(id)+"/webhook/test", map[string]any{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyWebhookSignature verifies the HyperMeow v2 X-Webhook-Signature header
// (`sha256=<hex>`) computed as HMAC-SHA256(secret, timestamp + "." + rawBody).
func VerifyWebhookSignature(rawBody []byte, timestamp, signature, secret string) bool {
	if strings.TrimSpace(secret) == "" || strings.TrimSpace(signature) == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(strings.TrimSpace(signature)))
}

// VerifyWebhookRequest reads an incoming webhook HTTP request body, optionally verifies
// X-Webhook-Signature using secret (when secret is non-empty), and unmarshals WebhookEvent.
func VerifyWebhookRequest(r *http.Request, secret string) ([]byte, *WebhookEvent, error) {
	if r == nil || r.Body == nil {
		return nil, nil, errors.New("whatsapp: nil webhook request")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return nil, nil, fmt.Errorf("whatsapp: read webhook body: %w", err)
	}
	if strings.TrimSpace(secret) != "" {
		ts := r.Header.Get("X-Webhook-Timestamp")
		sig := r.Header.Get("X-Webhook-Signature")
		if !VerifyWebhookSignature(raw, ts, sig, secret) {
			return raw, nil, errors.New("whatsapp: invalid webhook signature")
		}
	}
	var ev WebhookEvent
	if err := json.Unmarshal(raw, &ev); err != nil {
		return raw, nil, fmt.Errorf("whatsapp: parse webhook json: %w", err)
	}
	if ev.Event == "" {
		ev.Event = r.Header.Get("X-Webhook-Event")
	}
	return raw, &ev, nil
}
