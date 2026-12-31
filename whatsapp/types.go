package whatsapp

import "fmt"

// APIError represents an error returned by wa.bizflash.in.
type APIError struct {
	StatusCode int
	Message    string
	RawBody    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("whatsapp api (HTTP %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("whatsapp api (HTTP %d)", e.StatusCode)
}

type apiEnvelope[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// QRCode holds pairing QR payload returned by /devices/add and /devices/{id}/qr.
type QRCode struct {
	Code         string   `json:"code,omitempty"`
	QRCode       string   `json:"qrCode,omitempty"`
	Base64Image  string   `json:"base64Image,omitempty"`
	ImageURL     string   `json:"imageUrl,omitempty"`
	DownloadURL  string   `json:"downloadUrl,omitempty"`
	ExpiresAt    string   `json:"expiresAt,omitempty"`
	Status       string   `json:"status,omitempty"`
	DeviceID     string   `json:"deviceId,omitempty"`
	DeviceName   string   `json:"deviceName,omitempty"`
	Instructions []string `json:"instructions,omitempty"`
}

// DataURI returns the best available data:image/png;base64,... string for direct <img src> rendering.
func (q *QRCode) DataURI() string {
	if q == nil {
		return ""
	}
	if q.Base64Image != "" {
		return q.Base64Image
	}
	if q.QRCode != "" {
		return q.QRCode
	}
	return q.Code
}

// AddDeviceRequest configures POST /api/v1/devices/add.
type AddDeviceRequest struct {
	DeviceName    string `json:"deviceName"`
	ServerID      string `json:"serverId,omitempty"`
	PhoneNumber   string `json:"phoneNumber,omitempty"`
	Description   string `json:"description,omitempty"`
	AutoMarkRead  *bool  `json:"autoMarkRead,omitempty"`
	WebhookURL    string `json:"webhookUrl,omitempty"`
	WebhookSecret string `json:"webhookSecret,omitempty"`
}

// AddDeviceResult represents the data field from POST /api/v1/devices/add.
type AddDeviceResult struct {
	DeviceID   string  `json:"deviceId"`
	DeviceName string  `json:"deviceName"`
	Status     string  `json:"status"`
	ServerID   string  `json:"serverId,omitempty"`
	ServerName string  `json:"serverName,omitempty"`
	ServerURL  string  `json:"serverUrl,omitempty"`
	QR         *QRCode `json:"qr,omitempty"`
	CreatedAt  string  `json:"createdAt,omitempty"`
}

// Device represents a WhatsApp device returned by GET /api/v1/devices and GET /api/v1/devices/{id}.
type Device struct {
	ID               string `json:"id"`
	DeviceID         string `json:"deviceId,omitempty"`
	Name             string `json:"name"`
	DeviceName       string `json:"deviceName"`
	PhoneNumber      string `json:"phoneNumber,omitempty"`
	Status           string `json:"status"`
	AutoMarkRead     bool   `json:"autoMarkRead,omitempty"`
	WebhookURL       string `json:"webhookUrl,omitempty"`
	HasWebhookSecret bool   `json:"hasWebhookSecret,omitempty"`
	LastActivity     string `json:"lastActivity,omitempty"`
	MessageCount     int    `json:"messageCount,omitempty"`
	ServerID         string `json:"serverId,omitempty"`
	ServerName       string `json:"serverName,omitempty"`
	ServerURL        string `json:"serverUrl,omitempty"`
	CreatedAt        string `json:"createdAt,omitempty"`
	UpdatedAt        string `json:"updatedAt,omitempty"`
}

// EffectiveName returns the deviceName suitable for POST /api/v1/messages/send.
func (d Device) EffectiveName() string {
	if d.DeviceName != "" {
		return d.DeviceName
	}
	return d.Name
}

// EffectiveID returns the unique deviceId.
func (d Device) EffectiveID() string {
	if d.DeviceID != "" {
		return d.DeviceID
	}
	return d.ID
}

// ListDevicesResult represents GET /api/v1/devices?format=json.
type ListDevicesResult struct {
	Devices []Device `json:"devices"`
	Format  string   `json:"format"`
}

// DeleteDeviceResult represents DELETE /api/v1/devices/{deviceId}.
type DeleteDeviceResult struct {
	DeviceID               string `json:"deviceId"`
	DeviceName             string `json:"deviceName"`
	DisconnectedFromServer bool   `json:"disconnectedFromServer"`
}

// SendMessageRequest configures POST /api/v1/messages/send.
// Note: DeviceName must be the device's name (not deviceId). If omitted, the client's DefaultDeviceName is used.
type SendMessageRequest struct {
	To            string `json:"to"`
	DeviceName    string `json:"deviceName"`
	Message       string `json:"message,omitempty"`
	MediaURL      string `json:"mediaUrl,omitempty"`
	AttachmentURL string `json:"attachmentUrl,omitempty"`
	FileName      string `json:"fileName,omitempty"`
	Caption       string `json:"caption,omitempty"`
	MessageType   string `json:"messageType,omitempty"` // text, image, video, audio, document
	Priority      int    `json:"priority,omitempty"`    // 0=normal, 1=high, 2=urgent
	ScheduledAt   string `json:"scheduledAt,omitempty"` // ISO 8601
}

// SendMessageResult represents POST /api/v1/messages/send response data.
type SendMessageResult struct {
	MessageID         string `json:"messageId"`
	QueueID           string `json:"queueId"`
	To                string `json:"to"`
	Message           string `json:"message"`
	DeviceName        string `json:"deviceName"`
	Status            string `json:"status"`
	QueuePosition     int    `json:"queuePosition"`
	Priority          int    `json:"priority"`
	ScheduledAt       string `json:"scheduledAt,omitempty"`
	EstimatedDelivery string `json:"estimatedDelivery,omitempty"`
	RemainingCredits  int    `json:"remainingCredits"`
}

// BulkMessageItem represents one item in POST /api/v1/messages/bulk.
type BulkMessageItem struct {
	To            string `json:"to"`
	Message       string `json:"message,omitempty"`
	MediaURL      string `json:"mediaUrl,omitempty"`
	AttachmentURL string `json:"attachmentUrl,omitempty"`
	FileName      string `json:"fileName,omitempty"`
	Caption       string `json:"caption,omitempty"`
	MessageType   string `json:"messageType,omitempty"`
	Priority      int    `json:"priority,omitempty"`
	ScheduledAt   string `json:"scheduledAt,omitempty"`
}

// BulkSendRequest configures POST /api/v1/messages/bulk (1–1000 items).
type BulkSendRequest struct {
	DeviceName string            `json:"deviceName"`
	Messages   []BulkMessageItem `json:"messages"`
	BatchID    string            `json:"batchId,omitempty"`
	Delay      int               `json:"delay,omitempty"` // ms stagger (default 1000)
}

// BulkSendResult represents POST /api/v1/messages/bulk response data.
type BulkSendResult struct {
	BatchID                 string `json:"batchId"`
	TotalMessages           int    `json:"totalMessages"`
	QueuedMessages          int    `json:"queuedMessages"`
	FailedMessages          int    `json:"failedMessages"`
	DeviceName              string `json:"deviceName"`
	DeviceStatus            string `json:"deviceStatus"`
	EstimatedCompletionTime string `json:"estimatedCompletionTime,omitempty"`
	RemainingCredits        int    `json:"remainingCredits"`
}

// QueueFilter filters GET /api/v1/messages/queue.
type QueueFilter struct {
	Status     string // PENDING, PROCESSING, SENT, FAILED, CANCELLED
	DeviceName string
	BatchID    string
	Limit      int // default 50, max 500
}

// QueueItem represents one queued message row.
type QueueItem struct {
	ID          string `json:"id"`
	To          string `json:"to"`
	Message     string `json:"message"`
	Status      string `json:"status"`
	Priority    int    `json:"priority"`
	Attempts    int    `json:"attempts"`
	ScheduledAt string `json:"scheduledAt,omitempty"`
	ProcessedAt string `json:"processedAt,omitempty"`
	LastError   string `json:"lastError,omitempty"`
	BatchID     string `json:"batchId,omitempty"`
	DeviceName  string `json:"deviceName"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// QueueStatistics summarizes live queue counts.
type QueueStatistics struct {
	Pending           int `json:"pending"`
	Processing        int `json:"processing"`
	Sent              int `json:"sent"`
	Failed            int `json:"failed"`
	Cancelled         int `json:"cancelled"`
	TotalInQueue      int `json:"totalInQueue"`
	EstimatedWaitTime int `json:"estimatedWaitTime"`
}

// QueueResult represents GET /api/v1/messages/queue response data.
type QueueResult struct {
	Queue      []QueueItem     `json:"queue"`
	Statistics QueueStatistics `json:"statistics"`
}

// CancelQueueResult represents DELETE /api/v1/messages/queue response data.
type CancelQueueResult struct {
	CancelledCount int    `json:"cancelledCount"`
	QueueID        string `json:"queueId,omitempty"`
	BatchID        string `json:"batchId,omitempty"`
}

// HistoryFilter filters GET /api/v1/messages/history.
type HistoryFilter struct {
	Limit      int
	Offset     int
	DeviceName string
	Status     string // sent, delivered, read, failed, pending
	BatchID    string
	Recipient  string
	FromDate   string // YYYY-MM-DD
	ToDate     string // YYYY-MM-DD
}

// HistoryMessage represents a sent message log item.
type HistoryMessage struct {
	ID            string `json:"id"`
	To            string `json:"to"`
	RecipientName string `json:"recipientName,omitempty"`
	Message       string `json:"message"`
	DeviceName    string `json:"deviceName"`
	Status        string `json:"status"`
	SentAt        string `json:"sentAt,omitempty"`
	DeliveredAt   string `json:"deliveredAt,omitempty"`
	ReadAt        string `json:"readAt,omitempty"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
	BatchID       string `json:"batchId,omitempty"`
	Via           string `json:"via,omitempty"`
	CreatedAt     string `json:"createdAt,omitempty"`
	UpdatedAt     string `json:"updatedAt,omitempty"`
}

// Pagination holds pagination metadata.
type Pagination struct {
	Total       int  `json:"total"`
	Limit       int  `json:"limit"`
	Offset      int  `json:"offset"`
	HasMore     bool `json:"hasMore"`
	CurrentPage int  `json:"currentPage"`
	TotalPages  int  `json:"totalPages"`
}

// HistorySummary holds message status totals.
type HistorySummary struct {
	TotalSent      int `json:"totalSent"`
	TotalDelivered int `json:"totalDelivered"`
	TotalRead      int `json:"totalRead"`
	TotalFailed    int `json:"totalFailed"`
	TotalPending   int `json:"totalPending"`
}

// HistoryResult represents GET /api/v1/messages/history response data.
type HistoryResult struct {
	Messages   []HistoryMessage `json:"messages"`
	Pagination Pagination       `json:"pagination"`
	Summary    HistorySummary   `json:"summary"`
}

// CheckWhatsAppResult represents POST /api/v1/accounts/{id}/check-whatsapp response data.
type CheckWhatsAppResult struct {
	PhoneNumber     string `json:"phoneNumber"`
	IsOnWhatsApp    bool   `json:"isOnWhatsApp"`
	JID             string `json:"jid,omitempty"`
	Name            string `json:"name,omitempty"`
	BusinessAccount bool   `json:"businessAccount"`
}

// ServerNode represents one WhatsApp server node from GET /api/v1/servers.
type ServerNode struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Location    string         `json:"location,omitempty"`
	Status      string         `json:"status"`
	Recommended bool           `json:"recommended,omitempty"`
	Capacity    map[string]any `json:"capacity,omitempty"`
	Performance map[string]any `json:"performance,omitempty"`
}

// ServersSummary summarizes server pool health.
type ServersSummary struct {
	Total             int    `json:"total"`
	Active            int    `json:"active"`
	Inactive          int    `json:"inactive"`
	Maintenance       int    `json:"maintenance"`
	TotalCapacity     int    `json:"totalCapacity"`
	AvailableCapacity int    `json:"availableCapacity"`
	RecommendedServer string `json:"recommendedServer,omitempty"`
}

// ServersResult represents GET /api/v1/servers response data.
type ServersResult struct {
	Servers []ServerNode   `json:"servers"`
	Summary ServersSummary `json:"summary"`
}

// SubscriptionAlerts captures quota threshold alerts from GET /api/v1/subscription.
type SubscriptionAlerts struct {
	LowCredit            bool `json:"lowCredit"`
	NearExpiry           bool `json:"nearExpiry"`
	OverLimit            bool `json:"overLimit"`
	InstanceLimitReached bool `json:"instanceLimitReached"`
}

// SubscriptionResult represents GET /api/v1/subscription response data.
type SubscriptionResult struct {
	CurrentPackage map[string]any     `json:"currentPackage,omitempty"`
	Usage          map[string]any     `json:"usage,omitempty"`
	Statistics     map[string]any     `json:"statistics,omitempty"`
	Billing        map[string]any     `json:"billing,omitempty"`
	Alerts         SubscriptionAlerts `json:"alerts"`
}
