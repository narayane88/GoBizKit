package whatsapp_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/whatsapp"
)

func TestWhatsAppHyperMeowV2Endpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-v2-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"Unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/devices/add":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["webhookUrl"] != "https://app.example.com/wh" || body["webhookSecret"] != "whsec_123" {
				t.Errorf("expected webhook fields on add device, got %+v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"dev_1","deviceName":"sales_01","status":"AUTHENTICATING"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/devices/sales_01/settings":
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"dev_1","deviceName":"sales_01","autoMarkRead":false,"webhookUrl":"https://app.example.com/wh","hasWebhookSecret":true}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/devices/sales_01/settings":
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"dev_1","deviceName":"sales_01","autoMarkRead":true,"webhookUrl":"https://app.example.com/wh2","hasWebhookSecret":true,"syncedToServer":true}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/devices/sales_01/webhook/test":
			_, _ = w.Write([]byte(`{"success":true,"targetUrl":"https://app.example.com/wh2","statusCode":200,"latencyMs":42}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/read":
			_, _ = w.Write([]byte(`{"success":true,"data":{"marked":1}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/interactive":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["type"] == "" && body["message"] == nil {
				t.Errorf("expected interactive type or message: %+v", body)
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"messageId":"int_1"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/actions":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			_, _ = w.Write([]byte(`{"success":true,"data":{"action":"` + body["action"].(string) + `"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/groups":
			_, _ = w.Write([]byte(`{"success":true,"data":{"groups":[{"jid":"12345@g.us","name":"Team"}]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/groups":
			_, _ = w.Write([]byte(`{"success":true,"data":{"jid":"99999@g.us"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/newsletters":
			_, _ = w.Write([]byte(`{"success":true,"data":{"newsletters":[]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/newsletters":
			_, _ = w.Write([]byte(`{"success":true,"data":{"followed":true}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/business":
			_, _ = w.Write([]byte(`{"success":true,"data":{"business":"BizFlash"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/business":
			_, _ = w.Write([]byte(`{"success":true,"data":{"updated":true}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/privacy":
			_, _ = w.Write([]byte(`{"success":true,"data":{"lastSeen":"contacts"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/privacy":
			_, _ = w.Write([]byte(`{"success":true,"data":{"blocked":true}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/identity":
			_, _ = w.Write([]byte(`{"success":true,"data":{"lid":"12345@lid"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/identity":
			_, _ = w.Write([]byte(`{"success":true,"data":{"synced":true}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"not found: ` + r.Method + " " + r.URL.Path + `"}`))
		}
	}))
	defer srv.Close()

	c := whatsapp.NewClient(config.WhatsAppConfig{
		Enabled:            true,
		BaseURL:            srv.URL,
		APIKey:             "test-v2-key",
		DefaultDeviceName:  "sales_01",
		DefaultCountryCode: "+91",
		WebhookURL:         "https://app.example.com/wh",
		WebhookSecret:      "whsec_123",
	})
	ctx := context.Background()

	if _, err := c.AddDevice(ctx, whatsapp.AddDeviceRequest{DeviceName: "sales_01"}); err != nil {
		t.Fatalf("AddDevice with webhook defaults: %v", err)
	}
	ds, err := c.GetDeviceSettings(ctx, "")
	if err != nil || !ds.HasWebhookSecret || ds.WebhookURL != "https://app.example.com/wh" {
		t.Fatalf("GetDeviceSettings: %+v err=%v", ds, err)
	}
	autoRead := true
	newURL := "https://app.example.com/wh2"
	upd, err := c.UpdateDeviceSettings(ctx, "", whatsapp.UpdateDeviceSettingsRequest{AutoMarkRead: &autoRead, WebhookURL: &newURL})
	if err != nil || !upd.AutoMarkRead || !upd.SyncedToServer {
		t.Fatalf("UpdateDeviceSettings: %+v err=%v", upd, err)
	}
	ping, err := c.TestDeviceWebhook(ctx, "")
	if err != nil || !ping.Success || ping.StatusCode != 200 || ping.LatencyMs != 42 {
		t.Fatalf("TestDeviceWebhook: %+v err=%v", ping, err)
	}

	if _, err := c.MarkMessagesRead(ctx, whatsapp.MarkReadRequest{
		Chat:        "919876543210@s.whatsapp.net",
		MessageIDs:  []string{"3EB0C767"},
		ReceiptType: "read",
	}); err != nil {
		t.Fatalf("MarkMessagesRead: %v", err)
	}
	if _, err := c.SendPoll(ctx, "9960589622", "Preferred slot?", []string{"Morning", "Evening"}, 1); err != nil {
		t.Fatalf("SendPoll: %v", err)
	}
	if _, err := c.SendLocation(ctx, "9960589622", 18.5204, 73.8567, "Pune", "Maharashtra"); err != nil {
		t.Fatalf("SendLocation: %v", err)
	}
	if _, err := c.ReactToMessage(ctx, "919960589622@s.whatsapp.net", "3EB0C767", "👍", ""); err != nil {
		t.Fatalf("ReactToMessage: %v", err)
	}
	if _, err := c.EditMessage(ctx, "919960589622@s.whatsapp.net", "3EB0C767", "Updated text"); err != nil {
		t.Fatalf("EditMessage: %v", err)
	}
	if _, err := c.RevokeMessage(ctx, "919960589622@s.whatsapp.net", "3EB0C767", ""); err != nil {
		t.Fatalf("RevokeMessage: %v", err)
	}
	if _, err := c.SendPresence(ctx, "919960589622@s.whatsapp.net", "composing"); err != nil {
		t.Fatalf("SendPresence: %v", err)
	}
	if _, err := c.SetDisappearing(ctx, "919960589622@s.whatsapp.net", 86400); err != nil {
		t.Fatalf("SetDisappearing: %v", err)
	}

	if _, err := c.ListGroups(ctx); err != nil {
		t.Fatalf("ListGroups: %v", err)
	}
	if _, err := c.CreateGroup(ctx, "BizFlash Ops", []string{"+919960589622"}); err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	if _, err := c.ListNewsletters(ctx); err != nil {
		t.Fatalf("ListNewsletters: %v", err)
	}
	if _, err := c.FollowNewsletter(ctx, "120363000@newsletter"); err != nil {
		t.Fatalf("FollowNewsletter: %v", err)
	}
	if _, err := c.GetBusinessProfile(ctx, ""); err != nil {
		t.Fatalf("GetBusinessProfile: %v", err)
	}
	if _, err := c.BusinessAction(ctx, whatsapp.BusinessActionRequest{Action: "update-profile", Payload: map[string]any{"description": "BizFlash"}}); err != nil {
		t.Fatalf("BusinessAction: %v", err)
	}
	if _, err := c.GetPrivacySettings(ctx, true); err != nil {
		t.Fatalf("GetPrivacySettings: %v", err)
	}
	if _, err := c.BlockUser(ctx, "911234567890@s.whatsapp.net"); err != nil {
		t.Fatalf("BlockUser: %v", err)
	}
	if _, err := c.ResolveLID(ctx, "+919960589622"); err != nil {
		t.Fatalf("ResolveLID: %v", err)
	}
	if _, err := c.IdentityAction(ctx, whatsapp.IdentityActionRequest{Action: "appstate-sync"}); err != nil {
		t.Fatalf("IdentityAction: %v", err)
	}
}

func TestVerifyWebhookSignatureAndRequest(t *testing.T) {
	secret := "whsec_super_secret"
	ts := "1798712345"
	body := []byte(`{"event":"message.received","accountId":"sales_01","timestamp":"2026-12-31T12:30:00Z","data":{"messageId":"M1"}}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !whatsapp.VerifyWebhookSignature(body, ts, sig, secret) {
		t.Fatalf("expected valid webhook signature")
	}
	if whatsapp.VerifyWebhookSignature(body, ts, "sha256=deadbeef", secret) {
		t.Fatalf("expected tampered signature to fail")
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header.Set("X-Webhook-Timestamp", ts)
	req.Header.Set("X-Webhook-Signature", sig)
	req.Header.Set("X-Webhook-Event", "message.received")

	_, ev, err := whatsapp.VerifyWebhookRequest(req, secret)
	if err != nil {
		t.Fatalf("VerifyWebhookRequest: %v", err)
	}
	if ev.Event != "message.received" || ev.AccountID != "sales_01" {
		t.Fatalf("unexpected parsed WebhookEvent: %+v", ev)
	}
}
