package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	gobizkit "github.com/narayane88/GoBizKit"
	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/licensing"
	"github.com/narayane88/GoBizKit/settingsui"
	"github.com/narayane88/GoBizKit/store"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/render/desktop"
	"github.com/narayane88/GoUILib/v4/render/web"
)

func main() {
	mode := flag.String("mode", "web", "Run mode: web or desktop")
	addr := flag.String("addr", ":8090", "HTTP listen address in web mode")
	file := flag.String("store", filepath.Join(".", "gobizkit-settings.enc.json"), "Encrypted JSON settings file path")
	secret := flag.String("secret", "demo-dev-encryption-key-change-me", "AES-256-GCM encryption secret")
	themeID := flag.String("theme", "cobalt", "Default GoUILib v4.0.0 theme ID")
	seedDemo := flag.Bool("seed-demo", false, "Run with an in-memory mock wa.bizflash.in + bizflash.in server for previewing populated UI")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st store.Store = store.NewFileStore(*file, *secret)
	if *seedDemo {
		mockSrv := startDemoBackend()
		defer mockSrv.Close()
		s := config.DefaultSettings()
		s.Email = config.EmailConfig{
			Enabled:        true,
			Host:           "smtp.bizflash.in",
			Port:           587,
			Encryption:     config.EncryptionSTARTTLS,
			Username:       "noreply@bizflash.in",
			Password:       "demo-smtp-app-password",
			FromName:       "BizFlash Notifications",
			FromEmail:      "noreply@bizflash.in",
			ReplyTo:        "support@bizflash.in",
			TimeoutSeconds: 15,
		}
		s.WhatsApp = config.WhatsAppConfig{
			Enabled:            true,
			BaseURL:            mockSrv.URL,
			APIKey:             "wa_live_demo_key_998877",
			DefaultDeviceName:  "bizflash_billing_01",
			DefaultServerID:    "srv-mumbai-01",
			DefaultCountryCode: "+91",
			TimeoutSeconds:     15,
		}
		s.License = config.LicenseConfig{
			Enabled:            true,
			BaseURL:            mockSrv.URL,
			ProductID:          "bizerp-pro",
			LicenseKey:         "BF-PRO-2026-9941-XZ88",
			OfflineGraceHours:  72,
			ValidateIntervalMn: 60,
			TimeoutSeconds:     15,
		}
		st = store.NewMemoryStore(s)
	}

	kit, err := gobizkit.New(ctx, gobizkit.Options{
		Store:                st,
		LicenseSigningSecret: *secret,
	})
	if err != nil {
		log.Fatalf("init gobizkit: %v", err)
	}

	if *seedDemo {
		_, _ = kit.License().Validate(ctx, licensing.ValidateRequest{})
	}

	ui := settingsui.New(kit, settingsui.Options{
		BasePath:     "/settings",
		AppName:      "BizFlash Control Panel",
		DefaultTheme: *themeID,
	})

	if *mode == "desktop" {
		app := desktop.New(desktop.Config{
			Title:  "GoBizKit — Integration Settings",
			Width:  1320,
			Height: 860,
			WebOpts: web.Options{
				CustomCSS: settingsui.SettingsCSS,
				CustomJS:  settingsui.ClientScript("/settings"),
			},
		})
		log.Printf("Launching GoBizKit Desktop Settings Window...")
		if err := app.Run(ctx, func(_ *core.RenderContext) core.Node {
			return ui.RenderShell(ui.BuildState(ctx, settingsui.TabOverview, "desktop-session", nil))
		}); err != nil {
			log.Fatal(err)
		}
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/settings", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})
	mux.Handle("/settings", ui.Handler())
	mux.Handle("/settings/", ui.Handler())

	fmt.Printf("GoBizKit Settings UI running at http://localhost%s/settings\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func startDemoBackend() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/devices":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"format": "json",
					"devices": []map[string]any{
						{
							"id":           "5_bizflash_billing_01_17979202",
							"name":         "bizflash_billing_01",
							"deviceName":   "bizflash_billing_01",
							"phoneNumber":  "+919960589622",
							"status":       "CONNECTED",
							"serverName":   "Mumbai Primary (IN-1)",
							"messageCount": 1482,
						},
						{
							"id":           "5_crm_support_desk_17979299",
							"name":         "crm_support_desk",
							"deviceName":   "crm_support_desk",
							"phoneNumber":  "",
							"status":       "AUTHENTICATING",
							"serverName":   "Mumbai Primary (IN-1)",
							"messageCount": 0,
						},
					},
				},
			})
		case r.URL.Path == "/api/v1/servers":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"servers": []map[string]any{
						{"id": "srv-mumbai-01", "name": "Mumbai Primary", "location": "IN-West", "status": "active", "recommended": true},
						{"id": "srv-pune-02", "name": "Pune Edge", "location": "IN-West", "status": "active"},
					},
					"summary": map[string]any{"total": 2, "active": 2, "recommendedServer": "srv-mumbai-01"},
				},
			})
		case r.URL.Path == "/api/v1/subscription":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"currentPackage": map[string]any{"name": "Business Pro 25K", "messageLimit": 25000},
					"usage":          map[string]any{"messagesUsed": 6580, "remainingCredits": 18420},
					"alerts":         map[string]any{"lowCredit": false, "nearExpiry": false},
				},
			})
		case r.URL.Path == "/api/v1/messages/queue":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"queue":      []any{},
					"statistics": map[string]any{"pending": 3, "processing": 1, "sent": 1482},
				},
			})
		case r.URL.Path == "/api/v1/messages/history":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"messages": []map[string]any{
						{"id": "m1", "to": "+919960589622", "deviceName": "bizflash_billing_01", "status": "delivered", "message": "Invoice #INV-2026-1042 for ₹14,500 is ready."},
						{"id": "m2", "to": "+918983063144", "deviceName": "bizflash_billing_01", "status": "read", "message": "Your BizERP Pro license key has been activated."},
					},
					"summary": map[string]any{"totalSent": 1482, "totalDelivered": 1460, "totalRead": 1290},
				},
			})
		case r.URL.Path == "/api/v1/validate" || r.URL.Path == "/api/licenses/validate":
			exp := "2027-12-27T00:00:00Z"
			amcExp := "2027-01-18T00:00:00Z"
			_ = json.NewEncoder(w).Encode(map[string]any{
				"valid":         true,
				"message":       "License is valid",
				"expiresAt":     exp,
				"daysRemaining": 365,
				"isExpired":     false,
				"isPerpetual":   false,
				"expiry": map[string]any{
					"expiresAt":     exp,
					"isExpired":     false,
					"isPerpetual":   false,
					"daysRemaining": 365,
					"expiryStatus":  "ACTIVE",
					"expiryLabel":   "2027-12-27",
				},
				"product": map[string]any{
					"id": "prod_bizerp", "name": "BizERP Pro Suite", "slug": "bizerp-pro", "version": "4.2.0",
				},
				"license": map[string]any{
					"key": "BF-PRO-2026-9941-XZ88", "type": "SUBSCRIPTION", "status": "ACTIVE",
					"planName": "Enterprise + AMC", "maxActivations": 5, "currentActivations": 2,
					"hasAmc": true, "amcStatus": "EXPIRING_SOON",
					"user": map[string]any{"name": "Nitin Narayane", "company": "BizFlash Solution", "email": "admin@bizflash.in"},
				},
				"amc": map[string]any{
					"hasAmc": true, "active": true, "status": "EXPIRING_SOON", "expiresAt": amcExp, "daysRemaining": 22,
				},
				"featureKeys": []string{"FEAT_BIZERP_GST", "FEAT_BIZERP_WHATSAPP", "FEAT_BIZERP_TALLY_SYNC", "FEAT_BIZERP_MULTI_BRANCH"},
				"features": []map[string]any{
					{"featureKey": "FEAT_BIZERP_GST", "name": "GST & E-Invoicing", "category": "Compliance", "description": "Automated GSTR-1/2B reconciliation & IRN generation"},
					{"featureKey": "FEAT_BIZERP_WHATSAPP", "name": "WhatsApp Billing Alerts", "category": "Messaging", "description": "Direct invoice & payment reminders via wa.bizflash.in"},
					{"featureKey": "FEAT_BIZERP_TALLY_SYNC", "name": "Tally Prime Two-Way Sync", "category": "ERP", "description": "Real-time ledger & voucher synchronization"},
					{"featureKey": "FEAT_BIZERP_MULTI_BRANCH", "name": "Multi-Branch Consolidated Reports", "category": "Enterprise", "description": "Consolidated P&L and stock across branches"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"demo route not mocked"}`))
		}
	}))
}
