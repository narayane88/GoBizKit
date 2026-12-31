package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// MarkReadRequest configures POST /api/v1/messages/read to manually mark incoming
// WhatsApp messages as read ("read" or ""), audio played ("played"), or "read-self".
type MarkReadRequest struct {
	DeviceName  string   `json:"deviceName,omitempty"`
	DeviceID    string   `json:"deviceId,omitempty"`
	Chat        string   `json:"chat"`
	Sender      string   `json:"sender,omitempty"`
	MessageIDs  []string `json:"messageIds"`
	ReceiptType string   `json:"receiptType,omitempty"` // "", "read", "played", "read-self"
}

// MarkMessagesRead manually sends read/played receipts via POST /api/v1/messages/read.
func (c *Client) MarkMessagesRead(ctx context.Context, req MarkReadRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	if strings.TrimSpace(req.Chat) == "" {
		return nil, errors.New("whatsapp: chat JID or phone is required")
	}
	if len(req.MessageIDs) == 0 {
		return nil, errors.New("whatsapp: at least one messageId is required")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/messages/read", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// InteractiveMessageRequest configures POST /api/v1/messages/interactive.
// Supported Type values: poll, buttons, hydratedButtons, list, carousel, flow,
// address, order, product, productList, sticker, phoneConsent, location.
// Alternatively, supply Message directly as a raw HyperMeow message object.
type InteractiveMessageRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	To         string         `json:"to"`
	Type       string         `json:"type,omitempty"`
	Payload    any            `json:"payload,omitempty"`
	Message    map[string]any `json:"message,omitempty"`
}

// SendInteractive sends any HyperMeow interactive/business message via POST /api/v1/messages/interactive.
func (c *Client) SendInteractive(ctx context.Context, req InteractiveMessageRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	to := strings.TrimSpace(req.To)
	if to == "" {
		return nil, errors.New("whatsapp: recipient 'to' is required")
	}
	// Preserve JIDs (e.g. group @g.us or @s.whatsapp.net); normalize plain phone numbers to E.164.
	if !strings.Contains(to, "@") {
		if norm, err := NormalizePhone(to, c.cfg.DefaultCountryCode); err == nil {
			to = norm
		}
	}
	req.To = to
	if req.Message == nil && (strings.TrimSpace(req.Type) == "" || req.Payload == nil) {
		return nil, errors.New("whatsapp: either message or type+payload is required")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/messages/interactive", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SendPoll sends a WhatsApp poll via POST /api/v1/messages/interactive (type="poll").
func (c *Client) SendPoll(ctx context.Context, to, question string, options []string, selectableCount int, deviceName ...string) (map[string]any, error) {
	if selectableCount <= 0 {
		selectableCount = 1
	}
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.SendInteractive(ctx, InteractiveMessageRequest{
		DeviceName: dn,
		To:         to,
		Type:       "poll",
		Payload: map[string]any{
			"name":            question,
			"options":         options,
			"selectableCount": selectableCount,
		},
	})
}

// SendLocation sends a map location pin via POST /api/v1/messages/interactive (type="location").
func (c *Client) SendLocation(ctx context.Context, to string, latitude, longitude float64, name, address string, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.SendInteractive(ctx, InteractiveMessageRequest{
		DeviceName: dn,
		To:         to,
		Type:       "location",
		Payload: map[string]any{
			"latitude":  latitude,
			"longitude": longitude,
			"name":      name,
			"address":   address,
		},
	})
}

// SendButtons sends an interactive buttons message via POST /api/v1/messages/interactive (type="buttons").
func (c *Client) SendButtons(ctx context.Context, to string, buttonsPayload map[string]any, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.SendInteractive(ctx, InteractiveMessageRequest{
		DeviceName: dn,
		To:         to,
		Type:       "buttons",
		Payload:    buttonsPayload,
	})
}

// SendList sends an interactive list picker message via POST /api/v1/messages/interactive (type="list").
func (c *Client) SendList(ctx context.Context, to string, listPayload map[string]any, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.SendInteractive(ctx, InteractiveMessageRequest{
		DeviceName: dn,
		To:         to,
		Type:       "list",
		Payload:    listPayload,
	})
}

// MessageActionRequest configures POST /api/v1/messages/actions.
// Supported Action values: react, edit, revoke, presence, subscribe-presence,
// disappearing, status-message, status-privacy, reject-call.
type MessageActionRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	Action     string         `json:"action"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// MessageAction invokes a unified HyperMeow message/chat action via POST /api/v1/messages/actions.
func (c *Client) MessageAction(ctx context.Context, req MessageActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	if req.Action == "" {
		return nil, errors.New("whatsapp: action is required")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/messages/actions", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ReactToMessage sends (or clears with empty emoji) an emoji reaction to a message.
func (c *Client) ReactToMessage(ctx context.Context, chat, messageID, emoji, sender string, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.MessageAction(ctx, MessageActionRequest{
		DeviceName: dn,
		Action:     "react",
		Payload: map[string]any{
			"chat":      chat,
			"messageId": messageID,
			"emoji":     emoji,
			"sender":    sender,
		},
	})
}

// EditMessage edits a previously sent text message.
func (c *Client) EditMessage(ctx context.Context, chat, messageID, newText string, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.MessageAction(ctx, MessageActionRequest{
		DeviceName: dn,
		Action:     "edit",
		Payload: map[string]any{
			"chat":      chat,
			"messageId": messageID,
			"text":      newText,
		},
	})
}

// RevokeMessage deletes/revokes a sent message for everyone.
func (c *Client) RevokeMessage(ctx context.Context, chat, messageID, sender string, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.MessageAction(ctx, MessageActionRequest{
		DeviceName: dn,
		Action:     "revoke",
		Payload: map[string]any{
			"chat":      chat,
			"messageId": messageID,
			"sender":    sender,
		},
	})
}

// SendPresence updates typing/recording/online presence (e.g. "composing", "paused", "recording", "available").
func (c *Client) SendPresence(ctx context.Context, chat, state string, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.MessageAction(ctx, MessageActionRequest{
		DeviceName: dn,
		Action:     "presence",
		Payload: map[string]any{
			"chat":  chat,
			"state": state,
		},
	})
}

// SetDisappearing sets disappearing messages timer (in seconds; 0 disables) on a chat.
func (c *Client) SetDisappearing(ctx context.Context, chat string, durationSeconds int, deviceName ...string) (map[string]any, error) {
	dn := ""
	if len(deviceName) > 0 {
		dn = deviceName[0]
	}
	return c.MessageAction(ctx, MessageActionRequest{
		DeviceName: dn,
		Action:     "disappearing",
		Payload: map[string]any{
			"chat":     chat,
			"duration": durationSeconds,
		},
	})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func requireParam(val, name string) error {
	if strings.TrimSpace(val) == "" {
		return fmt.Errorf("whatsapp: %s is required", name)
	}
	return nil
}
