package whatsapp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SendMessage queues a text or media WhatsApp message via POST /api/v1/messages/send.
// Phone numbers are automatically normalized to E.164 format (+[country][number]).
// If req.DeviceName is empty, DefaultDeviceName from config is used.
func (c *Client) SendMessage(ctx context.Context, req SendMessageRequest) (*SendMessageResult, error) {
	phone, err := NormalizePhone(req.To, c.cfg.DefaultCountryCode)
	if err != nil {
		return nil, err
	}
	req.To = phone
	if strings.TrimSpace(req.DeviceName) == "" {
		req.DeviceName = c.cfg.DefaultDeviceName
	}
	if strings.TrimSpace(req.DeviceName) == "" {
		return nil, fmt.Errorf("whatsapp: deviceName is required (pass in request or configure DefaultDeviceName)")
	}
	if strings.TrimSpace(req.Message) == "" &&
		strings.TrimSpace(req.MediaURL) == "" &&
		strings.TrimSpace(req.AttachmentURL) == "" &&
		strings.TrimSpace(req.FileName) == "" {
		return nil, fmt.Errorf("whatsapp: message text or mediaUrl/attachmentUrl is required")
	}
	var out SendMessageResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/messages/send", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendText is a convenience helper for sending a single text message using DefaultDeviceName (or explicit deviceName).
func (c *Client) SendText(ctx context.Context, to, message string, deviceName ...string) (*SendMessageResult, error) {
	dn := c.cfg.DefaultDeviceName
	if len(deviceName) > 0 && strings.TrimSpace(deviceName[0]) != "" {
		dn = strings.TrimSpace(deviceName[0])
	}
	return c.SendMessage(ctx, SendMessageRequest{
		To:         to,
		DeviceName: dn,
		Message:    message,
	})
}

// SendBulk queues 1–1000 messages in a single batch via POST /api/v1/messages/bulk.
func (c *Client) SendBulk(ctx context.Context, req BulkSendRequest) (*BulkSendResult, error) {
	if strings.TrimSpace(req.DeviceName) == "" {
		req.DeviceName = c.cfg.DefaultDeviceName
	}
	if strings.TrimSpace(req.DeviceName) == "" {
		return nil, fmt.Errorf("whatsapp: deviceName is required for bulk send")
	}
	if len(req.Messages) == 0 {
		return nil, fmt.Errorf("whatsapp: at least 1 message is required for bulk send")
	}
	if len(req.Messages) > 1000 {
		return nil, fmt.Errorf("whatsapp: bulk send supports at most 1000 messages per batch (got %d)", len(req.Messages))
	}

	normalized := make([]BulkMessageItem, len(req.Messages))
	for i, item := range req.Messages {
		p, err := NormalizePhone(item.To, c.cfg.DefaultCountryCode)
		if err != nil {
			return nil, fmt.Errorf("whatsapp: item %d: %w", i, err)
		}
		item.To = p
		normalized[i] = item
	}
	req.Messages = normalized
	if req.Delay <= 0 {
		req.Delay = 1000
	}

	var out BulkSendResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/messages/bulk", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetQueue fetches queued messages and queue statistics via GET /api/v1/messages/queue.
func (c *Client) GetQueue(ctx context.Context, filter QueueFilter) (*QueueResult, error) {
	q := url.Values{}
	if filter.Status != "" {
		q.Set("status", filter.Status)
	}
	if filter.DeviceName != "" {
		q.Set("deviceName", filter.DeviceName)
	}
	if filter.BatchID != "" {
		q.Set("batchId", filter.BatchID)
	}
	if filter.Limit > 0 {
		if filter.Limit > 500 {
			filter.Limit = 500
		}
		q.Set("limit", strconv.Itoa(filter.Limit))
	}
	path := "/api/v1/messages/queue"
	if qs := q.Encode(); qs != "" {
		path += "?" + qs
	}
	var out QueueResult
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelQueue cancels PENDING/PROCESSING messages by queueId or batchId via DELETE /api/v1/messages/queue.
func (c *Client) CancelQueue(ctx context.Context, queueID, batchID string) (*CancelQueueResult, error) {
	q := url.Values{}
	if s := strings.TrimSpace(queueID); s != "" {
		q.Set("queueId", s)
	}
	if s := strings.TrimSpace(batchID); s != "" {
		q.Set("batchId", s)
	}
	if len(q) == 0 {
		return nil, fmt.Errorf("whatsapp: either queueId or batchId is required")
	}
	var out CancelQueueResult
	if err := c.doJSON(ctx, http.MethodDelete, "/api/v1/messages/queue?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetHistory retrieves paginated sent message delivery logs via GET /api/v1/messages/history.
func (c *Client) GetHistory(ctx context.Context, filter HistoryFilter) (*HistoryResult, error) {
	q := url.Values{}
	if filter.Limit > 0 {
		if filter.Limit > 1000 {
			filter.Limit = 1000
		}
		q.Set("limit", strconv.Itoa(filter.Limit))
	}
	if filter.Offset > 0 {
		q.Set("offset", strconv.Itoa(filter.Offset))
	}
	if filter.DeviceName != "" {
		q.Set("deviceName", filter.DeviceName)
	}
	if filter.Status != "" {
		q.Set("status", filter.Status)
	}
	if filter.BatchID != "" {
		q.Set("batchId", filter.BatchID)
	}
	if filter.Recipient != "" {
		q.Set("recipient", filter.Recipient)
	}
	if filter.FromDate != "" {
		q.Set("fromDate", filter.FromDate)
	}
	if filter.ToDate != "" {
		q.Set("toDate", filter.ToDate)
	}
	path := "/api/v1/messages/history"
	if qs := q.Encode(); qs != "" {
		path += "?" + qs
	}
	var out HistoryResult
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
