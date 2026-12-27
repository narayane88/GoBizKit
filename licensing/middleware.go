package licensing

import "net/http"

// RequireValid is a net/http middleware that ensures a valid license is active before
// serving next. If onDenied is nil, responds with HTTP 402 Payment Required.
func RequireValid(mgr *Manager, onDenied http.HandlerFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if mgr == nil || !mgr.IsValid() {
				if onDenied != nil {
					onDenied(w, r)
					return
				}
				http.Error(w, "Active software license required", http.StatusPaymentRequired)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireFeature is a net/http middleware that enforces both a valid license AND the
// specific unique featureKey (e.g. "FEAT_ERP_REPORTS").
func RequireFeature(mgr *Manager, featureKey string, onDenied http.HandlerFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if mgr == nil || !mgr.HasFeature(featureKey) {
				if onDenied != nil {
					onDenied(w, r)
					return
				}
				http.Error(w, "License does not include required feature: "+featureKey, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
