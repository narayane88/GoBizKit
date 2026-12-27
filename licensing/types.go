package licensing

import (
	"fmt"
	"slices"
)

// RateLimitInfo captures X-RateLimit-* headers returned by bizflash.in.
type RateLimitInfo struct {
	Limit     int
	Remaining int
	ResetUnix int64
}

// ExpiryInfo matches bizflash.in's LicenseExpiryInfo payload.
type ExpiryInfo struct {
	ExpiresAt     *string `json:"expiresAt"`
	IsExpired     bool    `json:"isExpired"`
	IsPerpetual   bool    `json:"isPerpetual"`
	DaysRemaining *int    `json:"daysRemaining"`
	ExpiryStatus  string  `json:"expiryStatus"` // ACTIVE, EXPIRING_SOON, EXPIRED, PERPETUAL
	ExpiryLabel   string  `json:"expiryLabel"`
}

// AMCInfo matches bizflash.in's AmcStatusInfo payload.
type AMCInfo struct {
	HasAMC        bool    `json:"hasAmc"`
	Active        bool    `json:"active"`
	Status        string  `json:"status"` // ACTIVE, EXPIRING_SOON, EXPIRED, NONE
	ExpiresAt     *string `json:"expiresAt"`
	RenewedAt     *string `json:"renewedAt,omitempty"`
	DaysRemaining *int    `json:"daysRemaining"`
}

// Feature represents one structured product feature assigned to a license.
type Feature struct {
	ID          string `json:"id,omitempty"`
	FeatureKey  string `json:"featureKey"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
}

// ProductInfo summarizes the licensed product.
type ProductInfo struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Version       string  `json:"version,omitempty"`
	ExpiresAt     *string `json:"expiresAt,omitempty"`
	DaysRemaining *int    `json:"daysRemaining,omitempty"`
	IsExpired     bool    `json:"isExpired"`
	IsPerpetual   bool    `json:"isPerpetual"`
	ExpiryStatus  string  `json:"expiryStatus,omitempty"`
	ExpiryLabel   string  `json:"expiryLabel,omitempty"`
	AMCExpiresAt  *string `json:"amcExpiresAt,omitempty"`
	AMCStatus     string  `json:"amcStatus,omitempty"`
}

// UserInfo represents the license owner (returned by /api/v1/validate).
type UserInfo struct {
	ID      string `json:"id,omitempty"`
	Email   string `json:"email,omitempty"`
	Name    string `json:"name,omitempty"`
	Company string `json:"company,omitempty"`
}

// ActivationInfo describes a device activation record.
type ActivationInfo struct {
	ID          string `json:"id,omitempty"`
	MachineID   string `json:"machineId"`
	Hostname    string `json:"hostname,omitempty"`
	ActivatedAt string `json:"activatedAt,omitempty"`
	LastSeen    string `json:"lastSeen,omitempty"`
}

// LicenseSummary holds license status, limits, and plan info.
type LicenseSummary struct {
	ID                   string    `json:"id,omitempty"`
	Key                  string    `json:"key"`
	Type                 string    `json:"type,omitempty"`   // PERPETUAL, SUBSCRIPTION, TRIAL, FLOATING, NODE_LOCKED
	Status               string    `json:"status,omitempty"` // ACTIVE, EXPIRED, SUSPENDED, REVOKED
	ExpiresAt            *string   `json:"expiresAt,omitempty"`
	DaysRemaining        *int      `json:"daysRemaining,omitempty"`
	IsExpired            bool      `json:"isExpired"`
	IsPerpetual          bool      `json:"isPerpetual"`
	ExpiryStatus         string    `json:"expiryStatus,omitempty"`
	ExpiryLabel          string    `json:"expiryLabel,omitempty"`
	HasAMC               bool      `json:"hasAmc"`
	AMCExpiresAt         *string   `json:"amcExpiresAt,omitempty"`
	AMCStatus            string    `json:"amcStatus,omitempty"`
	MaxActivations       int       `json:"maxActivations,omitempty"`
	CurrentActivations   int       `json:"currentActivations,omitempty"`
	ActivationsUsed      int       `json:"activationsUsed,omitempty"`
	ActivationsRemaining int       `json:"activationsRemaining,omitempty"`
	PlanName             string    `json:"planName,omitempty"`
	PlanType             string    `json:"planType,omitempty"`
	User                 *UserInfo `json:"user,omitempty"`
}

// UsedActivations normalizes CurrentActivations vs ActivationsUsed across bizflash.in endpoints.
func (l LicenseSummary) UsedActivations() int {
	if l.ActivationsUsed > 0 {
		return l.ActivationsUsed
	}
	return l.CurrentActivations
}

// ActivateRequest configures POST /api/licenses/activate.
type ActivateRequest struct {
	Key       string         `json:"key"`
	MachineID string         `json:"machineId"`
	Hostname  string         `json:"hostname,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// ActivateResponse represents POST /api/licenses/activate.
type ActivateResponse struct {
	Success             bool             `json:"success"`
	Message             string           `json:"message,omitempty"`
	ExpiresAt           *string          `json:"expiresAt,omitempty"`
	DaysRemaining       *int             `json:"daysRemaining,omitempty"`
	IsExpired           bool             `json:"isExpired"`
	IsPerpetual         bool             `json:"isPerpetual"`
	Expiry              *ExpiryInfo      `json:"expiry,omitempty"`
	Product             *ProductInfo     `json:"product,omitempty"`
	Activation          *ActivationInfo  `json:"activation,omitempty"`
	License             *LicenseSummary  `json:"license,omitempty"`
	AMC                 *AMCInfo         `json:"amc,omitempty"`
	FeatureKeys         []string         `json:"featureKeys,omitempty"`
	Features            []Feature        `json:"features,omitempty"`
	MaxActivations      int              `json:"maxActivations,omitempty"`
	ActivationsUsed     int              `json:"activationsUsed,omitempty"`
	ExistingActivations []ActivationInfo `json:"existingActivations,omitempty"`
	StatusCode          int              `json:"-"`
	RateLimit           RateLimitInfo    `json:"-"`
}

// ValidateRequest configures POST /api/licenses/validate or POST /api/v1/validate.
type ValidateRequest struct {
	Key       string         `json:"key,omitempty"`
	ProductID string         `json:"productId,omitempty"` // If set, uses /api/v1/validate (ID or slug)
	MachineID string         `json:"machineId,omitempty"`
	Hostname  string         `json:"hostname,omitempty"`
	IP        string         `json:"ip,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// ValidateResponse represents the normalized license validation snapshot from bizflash.in.
type ValidateResponse struct {
	Valid              bool            `json:"valid"`
	Message            string          `json:"message,omitempty"`
	ExpiresAt          *string         `json:"expiresAt,omitempty"`
	DaysRemaining      *int            `json:"daysRemaining,omitempty"`
	IsExpired          bool            `json:"isExpired"`
	IsPerpetual        bool            `json:"isPerpetual"`
	Expiry             *ExpiryInfo     `json:"expiry,omitempty"`
	Product            *ProductInfo    `json:"product,omitempty"`
	License            *LicenseSummary `json:"license,omitempty"`
	AMC                *AMCInfo        `json:"amc,omitempty"`
	FeatureKeys        []string        `json:"featureKeys,omitempty"`
	Features           []Feature       `json:"features,omitempty"`
	Activation         *ActivationInfo `json:"activation,omitempty"`
	MaxActivations     int             `json:"maxActivations,omitempty"`
	CurrentActivations int             `json:"currentActivations,omitempty"`
	FromOfflineCache   bool            `json:"fromOfflineCache,omitempty"`
	CheckedAt          string          `json:"checkedAt,omitempty"`
	StatusCode         int             `json:"-"`
	RateLimit          RateLimitInfo   `json:"-"`
}

// HasFeature checks strictly by unique FeatureKey (e.g. "FEAT_ERP_REPORTS") as required by bizflash.in.
func (v *ValidateResponse) HasFeature(featureKey string) bool {
	if v == nil || !v.Valid {
		return false
	}
	return slices.Contains(v.FeatureKeys, featureKey)
}

// IsAMCActive reports whether AMC is present and currently active.
func (v *ValidateResponse) IsAMCActive() bool {
	return v != nil && v.Valid && v.AMC != nil && v.AMC.HasAMC && v.AMC.Active
}

// NeedsAMCRenewal reports whether the license includes AMC whose term has expired or is expiring soon.
func (v *ValidateResponse) NeedsAMCRenewal() bool {
	if v == nil || v.AMC == nil || !v.AMC.HasAMC {
		return false
	}
	return !v.AMC.Active || v.AMC.Status == "EXPIRING_SOON" || v.AMC.Status == "EXPIRED"
}

// DeactivateRequest configures POST /api/licenses/deactivate.
type DeactivateRequest struct {
	Key       string `json:"key"`
	MachineID string `json:"machineId"`
}

// DeactivateResponse represents POST /api/licenses/deactivate.
type DeactivateResponse struct {
	Success            bool            `json:"success"`
	Message            string          `json:"message,omitempty"`
	License            *LicenseSummary `json:"license,omitempty"`
	DeactivatedMachine *struct {
		MachineID      string `json:"machineId"`
		Hostname       string `json:"hostname"`
		WasActivatedAt string `json:"wasActivatedAt"`
		DeactivatedAt  string `json:"deactivatedAt"`
	} `json:"deactivatedMachine,omitempty"`
	StatusCode int           `json:"-"`
	RateLimit  RateLimitInfo `json:"-"`
}

// APIError is returned when the license server cannot be reached or returns an unparseable error.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("licensing api (HTTP %d): %s", e.StatusCode, e.Message)
}
