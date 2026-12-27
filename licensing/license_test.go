package licensing_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narayane88/GoBizKit/config"
	"github.com/narayane88/GoBizKit/licensing"
)

func TestMachineIDFormat(t *testing.T) {
	id := licensing.MachineID()
	if !strings.HasPrefix(id, "BF-") || len(id) != 22 {
		t.Fatalf("unexpected MachineID format: %q", id)
	}
	if id != licensing.MachineID() {
		t.Fatalf("MachineID should be deterministic")
	}
}

func TestLicenseActivateValidateFeatureGateAndOfflineGrace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "30")
		w.Header().Set("X-RateLimit-Remaining", "29")
		switch r.URL.Path {
		case "/api/licenses/activate":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{
				"success": true,
				"message": "License activated successfully",
				"isPerpetual": true,
				"isExpired": false,
				"expiry": {"isPerpetual": true, "expiryStatus": "PERPETUAL", "expiryLabel": "Perpetual"},
				"product": {"id": "prod_1", "name": "BizERP", "slug": "bizerp", "version": "2.0.0"},
				"license": {"id": "lic_1", "key": "LIC-1111-2222", "type": "PERPETUAL", "status": "ACTIVE", "maxActivations": 5, "activationsUsed": 1, "activationsRemaining": 4, "hasAmc": true, "amcStatus": "ACTIVE"},
				"amc": {"hasAmc": true, "active": true, "status": "ACTIVE", "daysRemaining": 180},
				"featureKeys": ["FEAT_BIZERP_GST", "FEAT_BIZERP_WA"],
				"features": [{"featureKey": "FEAT_BIZERP_GST", "name": "GST Filing"}, {"featureKey": "FEAT_BIZERP_WA", "name": "WhatsApp Alerts"}]
			}`))
		case "/api/v1/validate":
			_, _ = w.Write([]byte(`{
				"valid": true,
				"message": "License is valid",
				"isPerpetual": true,
				"isExpired": false,
				"expiry": {"isPerpetual": true, "expiryStatus": "PERPETUAL", "expiryLabel": "Perpetual"},
				"product": {"id": "prod_1", "name": "BizERP", "slug": "bizerp", "version": "2.0.0"},
				"license": {"key": "LIC-1111-2222", "type": "PERPETUAL", "status": "ACTIVE", "maxActivations": 5, "currentActivations": 1, "user": {"name": "Nitin", "email": "admin@bizflash.in"}},
				"amc": {"hasAmc": true, "active": false, "status": "EXPIRED", "daysRemaining": -5},
				"featureKeys": ["FEAT_BIZERP_GST"]
			}`))
		case "/api/licenses/deactivate":
			_, _ = w.Write([]byte(`{"success": true, "message": "License deactivated successfully"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	var cached string
	cfg := config.LicenseConfig{
		Enabled:           true,
		BaseURL:           srv.URL,
		ProductID:         "bizerp",
		LicenseKey:        "LIC-1111-2222",
		MachineIDOverride: "BF-TEST-0001-0002-0003",
		OfflineGraceHours: 72,
	}
	mgr := licensing.NewManager(cfg, "unit-test-secret", func(signed string) {
		cached = signed
	})

	act, err := mgr.Activate(context.Background(), licensing.ActivateRequest{})
	if err != nil || !act.Success || act.RateLimit.Limit != 30 {
		t.Fatalf("Activate failed: %+v err=%v", act, err)
	}
	if !mgr.HasFeature("FEAT_BIZERP_GST") || !mgr.IsAMCActive() {
		t.Fatalf("expected FEAT_BIZERP_GST and active AMC after activation")
	}

	val, err := mgr.Validate(context.Background(), licensing.ValidateRequest{})
	if err != nil || !val.Valid || !val.NeedsAMCRenewal() {
		t.Fatalf("Validate failed: %+v err=%v", val, err)
	}
	if cached == "" {
		t.Fatalf("expected signed offline cache snapshot to be persisted")
	}

	srv.Close()
	cfg.CachedSnapshot = cached
	offlineMgr := licensing.NewManager(cfg, "unit-test-secret", nil)
	offlineRes, err := offlineMgr.Validate(context.Background(), licensing.ValidateRequest{})
	if err != nil {
		t.Fatalf("expected offline grace fallback, got err: %v", err)
	}
	if !offlineRes.Valid || !offlineRes.FromOfflineCache || !offlineRes.HasFeature("FEAT_BIZERP_GST") {
		t.Fatalf("unexpected offline validation result: %+v", offlineRes)
	}

	mw := licensing.RequireFeature(offlineMgr, "FEAT_LOCKED_MODULE", nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rr := httptest.NewRecorder()
	mw.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing feature, got %d", rr.Code)
	}
}
