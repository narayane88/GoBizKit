package licensing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// Client is a pure Go HTTP client for bizflash.in's license APIs.
type Client struct {
	cfg        config.LicenseConfig
	httpClient *http.Client
}

// NewClient constructs a bizflash.in License API client.
func NewClient(cfg config.LicenseConfig, httpClient ...*http.Client) *Client {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://bizflash.in"
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	hc := &http.Client{Timeout: timeout}
	if len(httpClient) > 0 && httpClient[0] != nil {
		hc = httpClient[0]
	}
	return &Client{
		cfg:        cfg,
		httpClient: hc,
	}
}

// Config returns a copy of the client's LicenseConfig.
func (c *Client) Config() config.LicenseConfig { return c.cfg }

// EffectiveMachineID returns the configured override or the auto-detected hardware MachineID.
func (c *Client) EffectiveMachineID() string {
	if s := strings.TrimSpace(c.cfg.MachineIDOverride); s != "" {
		return s
	}
	return MachineID()
}

// EffectiveHostname returns the configured override or the OS hostname.
func (c *Client) EffectiveHostname() string {
	if s := strings.TrimSpace(c.cfg.HostnameOverride); s != "" {
		return s
	}
	return Hostname()
}

// Activate binds a license key to this machine via POST /api/licenses/activate.
func (c *Client) Activate(ctx context.Context, req ActivateRequest) (*ActivateResponse, error) {
	if strings.TrimSpace(req.Key) == "" {
		req.Key = c.cfg.LicenseKey
	}
	if strings.TrimSpace(req.Key) == "" {
		return nil, errors.New("licensing: license key is required")
	}
	if strings.TrimSpace(req.MachineID) == "" {
		req.MachineID = c.EffectiveMachineID()
	}
	if strings.TrimSpace(req.Hostname) == "" {
		req.Hostname = c.EffectiveHostname()
	}
	var out ActivateResponse
	status, rl, err := c.postJSON(ctx, "/api/licenses/activate", req, &out)
	if err != nil {
		return nil, err
	}
	out.StatusCode = status
	out.RateLimit = rl
	return &out, nil
}

// Validate verifies a license key against POST /api/licenses/validate (or POST /api/v1/validate
// when ProductID is specified in req or config).
func (c *Client) Validate(ctx context.Context, req ValidateRequest) (*ValidateResponse, error) {
	if strings.TrimSpace(req.Key) == "" {
		req.Key = c.cfg.LicenseKey
	}
	if strings.TrimSpace(req.Key) == "" {
		return nil, errors.New("licensing: license key is required")
	}
	if strings.TrimSpace(req.MachineID) == "" {
		req.MachineID = c.EffectiveMachineID()
	}
	if strings.TrimSpace(req.ProductID) == "" {
		req.ProductID = c.cfg.ProductID
	}
	if strings.TrimSpace(req.Hostname) == "" {
		req.Hostname = c.EffectiveHostname()
	}

	var path string
	var payload map[string]any
	if req.ProductID != "" {
		path = "/api/v1/validate"
		payload = map[string]any{
			"licenseKey": req.Key,
			"key":        req.Key,
			"productId":  req.ProductID,
			"machineId":  req.MachineID,
		}
		if req.Hostname != "" {
			payload["hostname"] = req.Hostname
		}
		if req.IP != "" {
			payload["ip"] = req.IP
		}
	} else {
		path = "/api/licenses/validate"
		payload = map[string]any{
			"key":       req.Key,
			"machineId": req.MachineID,
		}
		if len(req.Metadata) > 0 {
			payload["metadata"] = req.Metadata
		}
	}

	var out ValidateResponse
	status, rl, err := c.postJSON(ctx, path, payload, &out)
	if err != nil {
		return nil, err
	}
	out.StatusCode = status
	out.RateLimit = rl
	out.CheckedAt = time.Now().UTC().Format(time.RFC3339)
	return &out, nil
}

// Deactivate unbinds this machine from the license via POST /api/licenses/deactivate.
func (c *Client) Deactivate(ctx context.Context, req DeactivateRequest) (*DeactivateResponse, error) {
	if strings.TrimSpace(req.Key) == "" {
		req.Key = c.cfg.LicenseKey
	}
	if strings.TrimSpace(req.Key) == "" {
		return nil, errors.New("licensing: license key is required")
	}
	if strings.TrimSpace(req.MachineID) == "" {
		req.MachineID = c.EffectiveMachineID()
	}
	var out DeactivateResponse
	status, rl, err := c.postJSON(ctx, "/api/licenses/deactivate", req, &out)
	if err != nil {
		return nil, err
	}
	out.StatusCode = status
	out.RateLimit = rl
	return &out, nil
}

func (c *Client) postJSON(ctx context.Context, path string, body any, out any) (int, RateLimitInfo, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, RateLimitInfo{}, fmt.Errorf("licensing: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return 0, RateLimitInfo{}, fmt.Errorf("licensing: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, RateLimitInfo{}, fmt.Errorf("licensing: POST %s failed: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	rl := parseRateLimit(resp.Header)
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, rl, fmt.Errorf("licensing: read response: %w", err)
	}

	if err := json.Unmarshal(raw, out); err != nil {
		if resp.StatusCode >= 400 {
			return resp.StatusCode, rl, &APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
		}
		return resp.StatusCode, rl, fmt.Errorf("licensing: decode response: %w", err)
	}
	return resp.StatusCode, rl, nil
}

func parseRateLimit(h http.Header) RateLimitInfo {
	var rl RateLimitInfo
	if v, err := strconv.Atoi(h.Get("X-RateLimit-Limit")); err == nil {
		rl.Limit = v
	}
	if v, err := strconv.Atoi(h.Get("X-RateLimit-Remaining")); err == nil {
		rl.Remaining = v
	}
	if v, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		rl.ResetUnix = v
	}
	return rl
}
