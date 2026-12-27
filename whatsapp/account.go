package whatsapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// CheckWhatsApp verifies whether phoneNumber is registered on WhatsApp via
// POST /api/v1/accounts/{deviceIDOrName}/check-whatsapp.
func (c *Client) CheckWhatsApp(ctx context.Context, deviceIDOrName, phoneNumber string) (*CheckWhatsAppResult, error) {
	id := strings.TrimSpace(deviceIDOrName)
	if id == "" {
		id = c.cfg.DefaultDeviceName
	}
	if id == "" {
		return nil, fmt.Errorf("whatsapp: deviceId or deviceName is required")
	}
	phone, err := NormalizePhone(phoneNumber, c.cfg.DefaultCountryCode)
	if err != nil {
		return nil, err
	}
	var out CheckWhatsAppResult
	err = c.doJSON(ctx, http.MethodPost,
		"/api/v1/accounts/"+url.PathEscape(id)+"/check-whatsapp",
		map[string]string{"phoneNumber": phone},
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListServers lists available WhatsApp server nodes via GET /api/v1/servers.
func (c *Client) ListServers(ctx context.Context, statusFilter string, includeHealth bool) (*ServersResult, error) {
	q := url.Values{}
	if s := strings.TrimSpace(statusFilter); s != "" {
		q.Set("status", s)
	}
	if !includeHealth {
		q.Set("includeHealth", "false")
	} else {
		q.Set("includeHealth", "true")
	}
	var out ServersResult
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/servers?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSubscription returns active package, message credits, device limits, and threshold alerts
// via GET /api/v1/subscription.
func (c *Client) GetSubscription(ctx context.Context) (*SubscriptionResult, error) {
	var out SubscriptionResult
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/subscription", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
