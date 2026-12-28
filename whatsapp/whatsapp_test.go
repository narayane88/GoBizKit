package whatsapp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/whatsapp"
)

func TestNormalizePhone(t *testing.T) {
	cases := []struct {
		in   string
		cc   string
		want string
	}{
		{"9960589622", "+91", "+919960589622"},
		{"09960589622", "+91", "+919960589622"},
		{"+91 99605-89622", "+91", "+919960589622"},
		{"919960589622", "+91", "+919960589622"},
		{"00919960589622", "+91", "+919960589622"},
	}
	for _, tc := range cases {
		got, err := whatsapp.NormalizePhone(tc.in, tc.cc)
		if err != nil {
			t.Fatalf("NormalizePhone(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("NormalizePhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWhatsAppClientV1Endpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"Unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/devices/add":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"5_sales_1","deviceName":"sales","status":"AUTHENTICATING","qr":{"base64Image":"data:image/png;base64,AAA="}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/devices":
			if r.URL.Query().Get("format") != "json" {
				t.Errorf("expected format=json on list devices")
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"devices":[{"id":"5_sales_1","name":"sales","deviceName":"sales","status":"CONNECTED","phoneNumber":"+919960589622"}],"format":"json"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/devices/sales/qr":
			if r.URL.Query().Get("format") == "image" {
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write([]byte("PNGDATA"))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"5_sales_1","deviceName":"sales","base64Image":"data:image/png;base64,BBB=","status":"AUTHENTICATING"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/send":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["deviceName"] != "sales" || body["to"] != "+919960589622" {
				t.Errorf("unexpected send body: %+v", body)
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"messageId":"msg_1","queueId":"q_1","status":"QUEUED","remainingCredits":999}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/bulk":
			_, _ = w.Write([]byte(`{"success":true,"data":{"batchId":"bulk_1","totalMessages":2,"queuedMessages":2,"failedMessages":0,"remainingCredits":997}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/messages/queue":
			_, _ = w.Write([]byte(`{"success":true,"data":{"queue":[{"id":"q_1","to":"+919960589622","status":"PENDING","deviceName":"sales"}],"statistics":{"pending":1,"totalInQueue":1}}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/messages/queue":
			_, _ = w.Write([]byte(`{"success":true,"data":{"cancelledCount":1,"queueId":"q_1"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/messages/history":
			_, _ = w.Write([]byte(`{"success":true,"data":{"messages":[{"id":"m_1","to":"+919960589622","status":"sent"}],"pagination":{"total":1,"limit":50},"summary":{"totalSent":1}}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/sales/check-whatsapp":
			_, _ = w.Write([]byte(`{"success":true,"data":{"phoneNumber":"+919960589622","isOnWhatsApp":true,"jid":"919960589622@s.whatsapp.net"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/servers":
			_, _ = w.Write([]byte(`{"success":true,"data":{"servers":[{"id":"srv_1","name":"Primary","status":"active","recommended":true}],"summary":{"total":1,"active":1,"recommendedServer":"srv_1"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/subscription":
			_, _ = w.Write([]byte(`{"success":true,"data":{"currentPackage":{"name":"Pro"},"usage":{"remainingCredits":999},"alerts":{"lowCredit":false}}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/devices/5_sales_1":
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"5_sales_1","deviceName":"sales","disconnectedFromServer":true}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"not found"}`))
		}
	}))
	defer srv.Close()

	c := whatsapp.NewClient(config.WhatsAppConfig{
		Enabled:            true,
		BaseURL:            srv.URL,
		APIKey:             "test-api-key",
		DefaultDeviceName:  "sales",
		DefaultCountryCode: "+91",
	})
	ctx := context.Background()

	added, err := c.AddDevice(ctx, whatsapp.AddDeviceRequest{DeviceName: "sales"})
	if err != nil || added.QR.DataURI() != "data:image/png;base64,AAA=" {
		t.Fatalf("AddDevice: %+v err=%v", added, err)
	}
	devs, err := c.ListDevices(ctx, "")
	if err != nil || len(devs) != 1 || devs[0].EffectiveName() != "sales" {
		t.Fatalf("ListDevices: %+v err=%v", devs, err)
	}
	qr, err := c.GetDeviceQR(ctx, "sales", 256)
	if err != nil || !strings.HasPrefix(qr.DataURI(), "data:image/png") {
		t.Fatalf("GetDeviceQR: %+v err=%v", qr, err)
	}
	pngBytes, err := c.GetDeviceQRImage(ctx, "sales", 256)
	if err != nil || string(pngBytes) != "PNGDATA" {
		t.Fatalf("GetDeviceQRImage: %q err=%v", string(pngBytes), err)
	}
	sent, err := c.SendText(ctx, "9960589622", "Hello from GoBizKit!")
	if err != nil || sent.RemainingCredits != 999 {
		t.Fatalf("SendText: %+v err=%v", sent, err)
	}
	bulk, err := c.SendBulk(ctx, whatsapp.BulkSendRequest{
		Messages: []whatsapp.BulkMessageItem{
			{To: "9960589622", Message: "Msg 1"},
			{To: "+919960589622", Message: "Msg 2"},
		},
	})
	if err != nil || bulk.QueuedMessages != 2 {
		t.Fatalf("SendBulk: %+v err=%v", bulk, err)
	}
	q, err := c.GetQueue(ctx, whatsapp.QueueFilter{})
	if err != nil || q.Statistics.Pending != 1 {
		t.Fatalf("GetQueue: %+v err=%v", q, err)
	}
	if _, err := c.CancelQueue(ctx, "q_1", ""); err != nil {
		t.Fatalf("CancelQueue: %v", err)
	}
	h, err := c.GetHistory(ctx, whatsapp.HistoryFilter{Limit: 10})
	if err != nil || h.Summary.TotalSent != 1 {
		t.Fatalf("GetHistory: %+v err=%v", h, err)
	}
	chk, err := c.CheckWhatsApp(ctx, "", "9960589622")
	if err != nil || !chk.IsOnWhatsApp {
		t.Fatalf("CheckWhatsApp: %+v err=%v", chk, err)
	}
	srvs, err := c.ListServers(ctx, "active", true)
	if err != nil || srvs.Summary.RecommendedServer != "srv_1" {
		t.Fatalf("ListServers: %+v err=%v", srvs, err)
	}
	sub, err := c.GetSubscription(ctx)
	if err != nil || sub.CurrentPackage["name"] != "Pro" {
		t.Fatalf("GetSubscription: %+v err=%v", sub, err)
	}
	if _, err := c.DeleteDevice(ctx, "5_sales_1"); err != nil {
		t.Fatalf("DeleteDevice: %v", err)
	}
}

func TestAutoDeviceNameAndAutoResolve(t *testing.T) {
	// 1. GenerateDeviceName always matches wa.bizflash.in rules
	g1 := whatsapp.GenerateDeviceName()
	if err := whatsapp.ValidateDeviceName(g1); err != nil {
		t.Fatalf("GenerateDeviceName() invalid %q: %v", g1, err)
	}
	g2 := whatsapp.GenerateDeviceName("Artha Book #1")
	if !strings.HasPrefix(g2, "arthabook1_") {
		t.Fatalf("GenerateDeviceName(prefix) = %q, expected sanitized prefix", g2)
	}
	if err := whatsapp.ValidateDeviceName(g2); err != nil {
		t.Fatalf("GenerateDeviceName(prefix) invalid %q: %v", g2, err)
	}

	var gotAddName string
	var gotSendDevice string
	var gotMsgType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/devices/add":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotAddName, _ = body["deviceName"].(string)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"success":true,"data":{"deviceId":"7_` + gotAddName + `_1","deviceName":"` + gotAddName + `","status":"AUTHENTICATING","qr":{"base64Image":"data:image/png;base64,AAA="}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/devices":
			_, _ = w.Write([]byte(`{"success":true,"data":{"devices":[{"id":"7_crmsales1_99","name":"crmsales1","deviceName":"crmsales1","status":"CONNECTED","phoneNumber":"919960589622"}],"format":"json"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/messages/send":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotSendDevice, _ = body["deviceName"].(string)
			gotMsgType, _ = body["messageType"].(string)
			_, _ = w.Write([]byte(`{"success":true,"data":{"messageId":"msg_2","queueId":"q_2","status":"QUEUED","remainingCredits":990}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/crmsales1/check-whatsapp":
			_, _ = w.Write([]byte(`{"success":true,"data":{"phoneNumber":"+919960589622","isOnWhatsApp":true,"jid":"919960589622@s.whatsapp.net"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"not found"}`))
		}
	}))
	defer srv.Close()

	// Notice DefaultDeviceName is intentionally empty!
	c := whatsapp.NewClient(config.WhatsAppConfig{
		Enabled:            true,
		BaseURL:            srv.URL,
		APIKey:             "test-key",
		DefaultDeviceName:  "",
		DefaultCountryCode: "+91",
	})
	ctx := context.Background()

	// AddDevice with empty DeviceName auto-generates a valid deviceName
	added, err := c.AddDevice(ctx, whatsapp.AddDeviceRequest{})
	if err != nil {
		t.Fatalf("AddDevice empty name failed: %v", err)
	}
	if gotAddName == "" || added.DeviceName != gotAddName {
		t.Fatalf("expected auto-generated deviceName, got req=%q res=%q", gotAddName, added.DeviceName)
	}

	// SendText with empty DefaultDeviceName auto-discovers CONNECTED device "crmsales1"
	sent, err := c.SendText(ctx, "9960589622", "Auto-resolved test")
	if err != nil || sent.Status != "QUEUED" {
		t.Fatalf("SendText auto-resolve failed: %+v err=%v", sent, err)
	}
	if gotSendDevice != "crmsales1" {
		t.Fatalf("expected auto-resolved deviceName crmsales1, got %q", gotSendDevice)
	}

	// SendDocument sets messageType="document" and auto-resolves device
	if _, err := c.SendDocument(ctx, "9960589622", "https://example.com/inv.pdf", "inv.pdf", "Invoice"); err != nil {
		t.Fatalf("SendDocument failed: %v", err)
	}
	if gotMsgType != "document" {
		t.Fatalf("expected messageType=document, got %q", gotMsgType)
	}

	// CheckWhatsApp with empty deviceName also auto-resolves
	chk, err := c.CheckWhatsApp(ctx, "", "9960589622")
	if err != nil || !chk.IsOnWhatsApp {
		t.Fatalf("CheckWhatsApp auto-resolve failed: %+v err=%v", chk, err)
	}

	// EnsureDevice returns existing CONNECTED device without creating a duplicate
	existing, created, err := c.EnsureDevice(ctx, "erp")
	if err != nil || existing == nil || created != nil || existing.EffectiveName() != "crmsales1" {
		t.Fatalf("EnsureDevice expected existing crmsales1, got existing=%+v created=%+v err=%v", existing, created, err)
	}
}
