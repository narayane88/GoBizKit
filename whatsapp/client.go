package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// Client is a pure Go client for wa.bizflash.in's public /api/v1/* endpoints.
type Client struct {
	cfg        config.WhatsAppConfig
	httpClient *http.Client

	devMu          sync.Mutex
	resolvedDevice string
	resolvedAt     time.Time
}

// NewClient creates a WhatsApp v1 API client from cfg.
func NewClient(cfg config.WhatsAppConfig, httpClient ...*http.Client) *Client {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://wa.bizflash.in"
	}
	if cfg.DefaultCountryCode == "" {
		cfg.DefaultCountryCode = "+91"
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 20 * time.Second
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

// Config returns a copy of the client's WhatsAppConfig.
func (c *Client) Config() config.WhatsAppConfig { return c.cfg }

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, out any) error {
	if strings.TrimSpace(c.cfg.APIKey) == "" {
		return errors.New("whatsapp: API key is required")
	}
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("whatsapp: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("whatsapp: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp: %s %s failed: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("whatsapp: read response: %w", err)
	}

	var env apiEnvelope[json.RawMessage]
	if err := json.Unmarshal(raw, &env); err != nil {
		if resp.StatusCode >= 400 {
			return &APIError{StatusCode: resp.StatusCode, Message: http.StatusText(resp.StatusCode), RawBody: string(raw)}
		}
		return fmt.Errorf("whatsapp: decode response: %w", err)
	}

	if resp.StatusCode >= 400 || !env.Success {
		msg := strings.TrimSpace(env.Error)
		if msg == "" {
			msg = strings.TrimSpace(env.Message)
		}
		if msg == "" && resp.StatusCode >= 400 {
			msg = http.StatusText(resp.StatusCode)
		}
		return &APIError{StatusCode: resp.StatusCode, Message: msg, RawBody: string(raw)}
	}

	if out != nil {
		if len(env.Data) > 0 && string(env.Data) != "null" {
			if err := json.Unmarshal(env.Data, out); err != nil {
				return fmt.Errorf("whatsapp: decode data: %w", err)
			}
		} else {
			if err := json.Unmarshal(raw, out); err != nil {
				return fmt.Errorf("whatsapp: decode response body: %w", err)
			}
		}
	}
	return nil
}

func (c *Client) doRaw(ctx context.Context, method, path string) ([]byte, string, error) {
	if strings.TrimSpace(c.cfg.APIKey) == "" {
		return nil, "", errors.New("whatsapp: API key is required")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, nil)
	if err != nil {
		return nil, "", fmt.Errorf("whatsapp: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("whatsapp: %s %s failed: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, "", fmt.Errorf("whatsapp: read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		var env apiEnvelope[any]
		msg := http.StatusText(resp.StatusCode)
		if json.Unmarshal(raw, &env) == nil && env.Error != "" {
			msg = env.Error
		}
		return nil, "", &APIError{StatusCode: resp.StatusCode, Message: msg, RawBody: string(raw)}
	}
	return raw, resp.Header.Get("Content-Type"), nil
}
