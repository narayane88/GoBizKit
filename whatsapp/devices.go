package whatsapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ResolveDeviceName returns the deviceName to use for messaging and account operations.
// Priority: explicit argument -> configured DefaultDeviceName -> auto-discovered CONNECTED
// device (cached for 60s) -> first available device on the account.
func (c *Client) ResolveDeviceName(ctx context.Context, explicit string) (string, error) {
	if dn := strings.TrimSpace(explicit); dn != "" {
		return dn, nil
	}
	if dn := strings.TrimSpace(c.cfg.DefaultDeviceName); dn != "" {
		return dn, nil
	}

	c.devMu.Lock()
	if c.resolvedDevice != "" && time.Since(c.resolvedAt) < 60*time.Second {
		dn := c.resolvedDevice
		c.devMu.Unlock()
		return dn, nil
	}
	c.devMu.Unlock()

	devs, err := c.ListDevices(ctx, "")
	if err != nil {
		return "", fmt.Errorf("whatsapp: deviceName not configured and auto-discovery failed: %w", err)
	}
	var picked string
	for _, d := range devs {
		if strings.EqualFold(strings.TrimSpace(d.Status), "CONNECTED") && d.EffectiveName() != "" {
			picked = d.EffectiveName()
			break
		}
	}
	if picked == "" {
		for _, d := range devs {
			if d.EffectiveName() != "" {
				picked = d.EffectiveName()
				break
			}
		}
	}
	if picked == "" {
		return "", fmt.Errorf("whatsapp: no WhatsApp device found (pair a device or configure DefaultDeviceName)")
	}

	c.devMu.Lock()
	c.resolvedDevice = picked
	c.resolvedAt = time.Now()
	c.devMu.Unlock()
	return picked, nil
}

// ClearDeviceCache forces the next auto-resolved call to re-query /api/v1/devices.
func (c *Client) ClearDeviceCache() {
	c.devMu.Lock()
	c.resolvedDevice = ""
	c.resolvedAt = time.Time{}
	c.devMu.Unlock()
}

// AddDevice creates a new WhatsApp device and starts session pairing via POST /api/v1/devices/add.
// If req.DeviceName is empty, a valid unique deviceName is automatically generated via GenerateDeviceName().
func (c *Client) AddDevice(ctx context.Context, req AddDeviceRequest) (*AddDeviceResult, error) {
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	if req.DeviceName == "" {
		req.DeviceName = GenerateDeviceName()
	}
	if err := ValidateDeviceName(req.DeviceName); err != nil {
		return nil, err
	}
	if req.ServerID == "" && c.cfg.DefaultServerID != "" {
		req.ServerID = c.cfg.DefaultServerID
	}
	if req.AutoMarkRead == nil && c.cfg.AutoMarkRead {
		v := true
		req.AutoMarkRead = &v
	}
	if req.WebhookURL == "" && c.cfg.WebhookURL != "" {
		req.WebhookURL = c.cfg.WebhookURL
	}
	if req.WebhookSecret == "" && c.cfg.WebhookSecret != "" {
		req.WebhookSecret = c.cfg.WebhookSecret
	}
	var out AddDeviceResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/devices/add", req, &out); err != nil {
		return nil, err
	}
	if out.DeviceName == "" {
		out.DeviceName = req.DeviceName
	}
	c.ClearDeviceCache()
	return &out, nil
}

// EnsureDevice returns an already-CONNECTED device if one exists on the account;
// otherwise it creates a brand-new auto-named device (using optional prefix) and
// returns its AddDeviceResult (with QR payload ready for pairing).
func (c *Client) EnsureDevice(ctx context.Context, prefix string) (*Device, *AddDeviceResult, error) {
	devs, err := c.ListDevices(ctx, "")
	if err == nil {
		for i := range devs {
			if strings.EqualFold(strings.TrimSpace(devs[i].Status), "CONNECTED") && devs[i].EffectiveName() != "" {
				d := devs[i]
				return &d, nil, nil
			}
		}
	}
	created, err := c.AddDevice(ctx, AddDeviceRequest{
		DeviceName: GenerateDeviceName(prefix),
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, created, nil
}

// ListDevices fetches all devices owned by the API key via GET /api/v1/devices?format=json.
// Optional status filter: CONNECTED, CONNECTING, AUTHENTICATING, DISCONNECTED, ERROR.
func (c *Client) ListDevices(ctx context.Context, statusFilter string) ([]Device, error) {
	q := url.Values{}
	q.Set("format", "json")
	if s := strings.TrimSpace(statusFilter); s != "" {
		q.Set("status", s)
	}
	var out ListDevicesResult
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/devices?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out.Devices, nil
}

// GetDevice retrieves one device by deviceId or deviceName via GET /api/v1/devices/{id}.
func (c *Client) GetDevice(ctx context.Context, deviceIDOrName string) (*Device, error) {
	id := strings.TrimSpace(deviceIDOrName)
	if id == "" {
		return nil, fmt.Errorf("whatsapp: deviceId or deviceName is required")
	}
	var out Device
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/devices/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDeviceQR retrieves the QR pairing payload (including data:image/png;base64,...) via GET /api/v1/devices/{id}/qr.
func (c *Client) GetDeviceQR(ctx context.Context, deviceIDOrName string, size int) (*QRCode, error) {
	id := strings.TrimSpace(deviceIDOrName)
	if id == "" {
		return nil, fmt.Errorf("whatsapp: deviceId or deviceName is required")
	}
	q := url.Values{}
	q.Set("format", "json")
	if size >= 100 && size <= 1000 {
		q.Set("size", strconv.Itoa(size))
	}
	var out QRCode
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/devices/"+url.PathEscape(id)+"/qr?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDeviceQRImage fetches raw PNG bytes via GET /api/v1/devices/{id}/qr?format=image.
func (c *Client) GetDeviceQRImage(ctx context.Context, deviceIDOrName string, size int) ([]byte, error) {
	id := strings.TrimSpace(deviceIDOrName)
	if id == "" {
		return nil, fmt.Errorf("whatsapp: deviceId or deviceName is required")
	}
	q := url.Values{}
	q.Set("format", "image")
	if size >= 100 && size <= 1000 {
		q.Set("size", strconv.Itoa(size))
	}
	raw, _, err := c.doRaw(ctx, http.MethodGet, "/api/v1/devices/"+url.PathEscape(id)+"/qr?"+q.Encode())
	return raw, err
}

// DeleteDevice disconnects and removes a WhatsApp device via DELETE /api/v1/devices/{id}.
func (c *Client) DeleteDevice(ctx context.Context, deviceIDOrName string) (*DeleteDeviceResult, error) {
	id := strings.TrimSpace(deviceIDOrName)
	if id == "" {
		return nil, fmt.Errorf("whatsapp: deviceId or deviceName is required")
	}
	var out DeleteDeviceResult
	if err := c.doJSON(ctx, http.MethodDelete, "/api/v1/devices/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
