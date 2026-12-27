package whatsapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// AddDevice creates a new WhatsApp device and starts session pairing via POST /api/v1/devices/add.
func (c *Client) AddDevice(ctx context.Context, req AddDeviceRequest) (*AddDeviceResult, error) {
	if err := ValidateDeviceName(req.DeviceName); err != nil {
		return nil, err
	}
	if req.ServerID == "" && c.cfg.DefaultServerID != "" {
		req.ServerID = c.cfg.DefaultServerID
	}
	var out AddDeviceResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/devices/add", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
