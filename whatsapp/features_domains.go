package whatsapp

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ==================== GROUPS (/api/v1/groups) ====================

// GroupsQueryRequest configures GET /api/v1/groups.
// Actions: list, info, invite-link, preview, requests, subgroups.
type GroupsQueryRequest struct {
	DeviceName string
	Action     string
	JID        string
	Code       string
	Reset      bool
}

// GroupsQuery executes a read-only Groups operation via GET /api/v1/groups.
func (c *Client) GroupsQuery(ctx context.Context, req GroupsQueryRequest) (map[string]any, error) {
	dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("deviceName", dn)
	q.Set("action", firstNonEmpty(strings.ToLower(req.Action), "list"))
	if req.JID != "" {
		q.Set("jid", req.JID)
	}
	if req.Code != "" {
		q.Set("code", req.Code)
	}
	if req.Reset {
		q.Set("reset", "true")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/groups?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GroupsActionRequest configures POST /api/v1/groups.
// Actions: create, join, update, leave, participants, requests, link, unlink.
type GroupsActionRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	Action     string         `json:"action"`
	JID        string         `json:"jid,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// GroupsAction executes a mutating Groups operation via POST /api/v1/groups.
func (c *Client) GroupsAction(ctx context.Context, req GroupsActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	req.Action = firstNonEmpty(strings.ToLower(req.Action), "create")
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/groups", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListGroups lists all joined WhatsApp groups on the device.
func (c *Client) ListGroups(ctx context.Context, deviceName ...string) (map[string]any, error) {
	return c.GroupsQuery(ctx, GroupsQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "list"})
}

// GetGroupInfo fetches metadata and participants for a group JID.
func (c *Client) GetGroupInfo(ctx context.Context, groupJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(groupJID, "groupJID"); err != nil {
		return nil, err
	}
	return c.GroupsQuery(ctx, GroupsQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "info", JID: groupJID})
}

// GetGroupInviteLink retrieves (or resets when reset=true) a group's invite link.
func (c *Client) GetGroupInviteLink(ctx context.Context, groupJID string, reset bool, deviceName ...string) (map[string]any, error) {
	if err := requireParam(groupJID, "groupJID"); err != nil {
		return nil, err
	}
	return c.GroupsQuery(ctx, GroupsQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "invite-link", JID: groupJID, Reset: reset})
}

// CreateGroup creates a new WhatsApp group with name and participant phone numbers/JIDs.
func (c *Client) CreateGroup(ctx context.Context, name string, participants []string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(name, "name"); err != nil {
		return nil, err
	}
	return c.GroupsAction(ctx, GroupsActionRequest{
		DeviceName: firstNonEmpty(deviceName...),
		Action:     "create",
		Payload:    map[string]any{"name": name, "participants": participants},
	})
}

// UpdateGroupParticipants adds, removes, promotes, or demotes participants in a group.
func (c *Client) UpdateGroupParticipants(ctx context.Context, groupJID, changeAction string, participants []string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(groupJID, "groupJID"); err != nil {
		return nil, err
	}
	return c.GroupsAction(ctx, GroupsActionRequest{
		DeviceName: firstNonEmpty(deviceName...),
		Action:     "participants",
		JID:        groupJID,
		Payload:    map[string]any{"action": changeAction, "participants": participants},
	})
}

// LeaveGroup exits a WhatsApp group.
func (c *Client) LeaveGroup(ctx context.Context, groupJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(groupJID, "groupJID"); err != nil {
		return nil, err
	}
	return c.GroupsAction(ctx, GroupsActionRequest{
		DeviceName: firstNonEmpty(deviceName...),
		Action:     "leave",
		JID:        groupJID,
	})
}

// ==================== NEWSLETTERS / CHANNELS (/api/v1/newsletters) ====================

// NewslettersQueryRequest configures GET /api/v1/newsletters.
// Actions: list, info, messages.
type NewslettersQueryRequest struct {
	DeviceName string
	Action     string
	JID        string
	Invite     string
	Count      int
	Before     string
}

// NewslettersQuery executes a read-only Channels/Newsletters query via GET /api/v1/newsletters.
func (c *Client) NewslettersQuery(ctx context.Context, req NewslettersQueryRequest) (map[string]any, error) {
	dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("deviceName", dn)
	q.Set("action", firstNonEmpty(strings.ToLower(req.Action), "list"))
	if req.JID != "" {
		q.Set("jid", req.JID)
	}
	if req.Invite != "" {
		q.Set("invite", req.Invite)
	}
	if req.Count > 0 {
		q.Set("count", strconv.Itoa(req.Count))
	}
	if req.Before != "" {
		q.Set("before", req.Before)
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/newsletters?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NewslettersActionRequest configures POST /api/v1/newsletters.
// Actions: create, update, delete, follow, unfollow, mute, react, view.
type NewslettersActionRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	Action     string         `json:"action"`
	JID        string         `json:"jid,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// NewslettersAction executes a Channels/Newsletters action via POST /api/v1/newsletters.
func (c *Client) NewslettersAction(ctx context.Context, req NewslettersActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	req.Action = firstNonEmpty(strings.ToLower(req.Action), "create")
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/newsletters", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListNewsletters lists followed/owned WhatsApp Channels (Newsletters).
func (c *Client) ListNewsletters(ctx context.Context, deviceName ...string) (map[string]any, error) {
	return c.NewslettersQuery(ctx, NewslettersQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "list"})
}

// FollowNewsletter follows a WhatsApp Channel by JID.
func (c *Client) FollowNewsletter(ctx context.Context, newsletterJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(newsletterJID, "newsletterJID"); err != nil {
		return nil, err
	}
	return c.NewslettersAction(ctx, NewslettersActionRequest{DeviceName: firstNonEmpty(deviceName...), Action: "follow", JID: newsletterJID})
}

// UnfollowNewsletter unfollows a WhatsApp Channel by JID.
func (c *Client) UnfollowNewsletter(ctx context.Context, newsletterJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(newsletterJID, "newsletterJID"); err != nil {
		return nil, err
	}
	return c.NewslettersAction(ctx, NewslettersActionRequest{DeviceName: firstNonEmpty(deviceName...), Action: "unfollow", JID: newsletterJID})
}

// ==================== BUSINESS & CATALOG (/api/v1/business) ====================

// BusinessQueryRequest configures GET /api/v1/business.
// Actions: profile, eligibility, linked-accounts, catalog, product, collections,
// compliance, order, resolve-link.
type BusinessQueryRequest struct {
	DeviceName string
	Action     string
	Phone      string
	ProductID  string
	OrderID    string
	Token      string
	Code       string
	Features   string
	After      string
	Limit      int
	ItemLimit  int
}

// BusinessQuery executes a WhatsApp Business read query via GET /api/v1/business.
func (c *Client) BusinessQuery(ctx context.Context, req BusinessQueryRequest) (map[string]any, error) {
	dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("deviceName", dn)
	q.Set("action", firstNonEmpty(strings.ToLower(req.Action), "catalog"))
	if req.Phone != "" {
		q.Set("phone", req.Phone)
	}
	if req.ProductID != "" {
		q.Set("productId", req.ProductID)
	}
	if req.OrderID != "" {
		q.Set("orderId", req.OrderID)
	}
	if req.Token != "" {
		q.Set("token", req.Token)
	}
	if req.Code != "" {
		q.Set("code", req.Code)
	}
	if req.Features != "" {
		q.Set("features", req.Features)
	}
	if req.After != "" {
		q.Set("after", req.After)
	}
	if req.Limit > 0 {
		q.Set("limit", strconv.Itoa(req.Limit))
	}
	if req.ItemLimit > 0 {
		q.Set("itemLimit", strconv.Itoa(req.ItemLimit))
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/business?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// BusinessActionRequest configures POST /api/v1/business.
// Actions: update-profile, set-cover-photo, delete-cover-photo, create-catalog,
// create-product, update-product, delete-products, product-visibility, appeal-product,
// create-collection, update-collection, delete-collections, appeal-collection,
// cart, update-compliance.
type BusinessActionRequest struct {
	DeviceName   string         `json:"deviceName,omitempty"`
	DeviceID     string         `json:"deviceId,omitempty"`
	Action       string         `json:"action"`
	ProductID    string         `json:"productId,omitempty"`
	CollectionID string         `json:"collectionId,omitempty"`
	Payload      map[string]any `json:"payload,omitempty"`
}

// BusinessAction executes a WhatsApp Business mutation via POST /api/v1/business.
func (c *Client) BusinessAction(ctx context.Context, req BusinessActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	if err := requireParam(req.Action, "action"); err != nil {
		return nil, err
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/business", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetBusinessProfile fetches the WhatsApp Business profile (for phone, or own account if empty).
func (c *Client) GetBusinessProfile(ctx context.Context, phone string, deviceName ...string) (map[string]any, error) {
	return c.BusinessQuery(ctx, BusinessQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "profile", Phone: phone})
}

// GetBusinessCatalog lists WhatsApp Business catalog products.
func (c *Client) GetBusinessCatalog(ctx context.Context, phone, afterCursor string, deviceName ...string) (map[string]any, error) {
	return c.BusinessQuery(ctx, BusinessQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "catalog", Phone: phone, After: afterCursor})
}

// ==================== PRIVACY & BLOCKLIST (/api/v1/privacy) ====================

// PrivacyQuery executes GET /api/v1/privacy (action: "settings" or "blocklist").
func (c *Client) PrivacyQuery(ctx context.Context, deviceName, action string, refresh bool) (map[string]any, error) {
	dn, err := c.ResolveDeviceName(ctx, deviceName)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("deviceName", dn)
	q.Set("action", firstNonEmpty(strings.ToLower(action), "settings"))
	if refresh {
		q.Set("refresh", "true")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/privacy?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PrivacyActionRequest configures POST /api/v1/privacy.
// Actions: set-privacy, block, unblock.
type PrivacyActionRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	Action     string         `json:"action"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// PrivacyAction executes POST /api/v1/privacy.
func (c *Client) PrivacyAction(ctx context.Context, req PrivacyActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	if err := requireParam(req.Action, "action"); err != nil {
		return nil, err
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/privacy", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetPrivacySettings retrieves WhatsApp privacy settings.
func (c *Client) GetPrivacySettings(ctx context.Context, refresh bool, deviceName ...string) (map[string]any, error) {
	return c.PrivacyQuery(ctx, firstNonEmpty(deviceName...), "settings", refresh)
}

// GetBlocklist retrieves the device's blocked contacts list.
func (c *Client) GetBlocklist(ctx context.Context, deviceName ...string) (map[string]any, error) {
	return c.PrivacyQuery(ctx, firstNonEmpty(deviceName...), "blocklist", false)
}

// BlockUser blocks a phone number or JID on WhatsApp.
func (c *Client) BlockUser(ctx context.Context, phoneOrJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(phoneOrJID, "phoneOrJID"); err != nil {
		return nil, err
	}
	return c.PrivacyAction(ctx, PrivacyActionRequest{
		DeviceName: firstNonEmpty(deviceName...),
		Action:     "block",
		Payload:    map[string]any{"jid": phoneOrJID, "phoneNumber": phoneOrJID},
	})
}

// UnblockUser unblocks a phone number or JID on WhatsApp.
func (c *Client) UnblockUser(ctx context.Context, phoneOrJID string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(phoneOrJID, "phoneOrJID"); err != nil {
		return nil, err
	}
	return c.PrivacyAction(ctx, PrivacyActionRequest{
		DeviceName: firstNonEmpty(deviceName...),
		Action:     "unblock",
		Payload:    map[string]any{"jid": phoneOrJID, "phoneNumber": phoneOrJID},
	})
}

// ==================== IDENTITY & PROFILE (/api/v1/identity) ====================

// IdentityQueryRequest configures GET /api/v1/identity.
// Actions: resolve-lid, resolve-username, verification-codes, profile-picture, qr-link, resolve-qr.
type IdentityQueryRequest struct {
	DeviceName string
	Action     string
	Phone      string
	JID        string
	Username   string
	Key        string
	Code       string
	Preview    bool
	Revoke     bool
}

// IdentityQuery executes GET /api/v1/identity.
func (c *Client) IdentityQuery(ctx context.Context, req IdentityQueryRequest) (map[string]any, error) {
	dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("deviceName", dn)
	q.Set("action", firstNonEmpty(strings.ToLower(req.Action), "resolve-lid"))
	if req.Phone != "" {
		q.Set("phone", req.Phone)
	}
	if req.JID != "" {
		q.Set("jid", req.JID)
	}
	if req.Username != "" {
		q.Set("username", req.Username)
	}
	if req.Key != "" {
		q.Set("key", req.Key)
	}
	if req.Code != "" {
		q.Set("code", req.Code)
	}
	if req.Preview {
		q.Set("preview", "true")
	}
	if req.Revoke {
		q.Set("revoke", "true")
	}
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/identity?"+q.Encode(), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// IdentityActionRequest configures POST /api/v1/identity.
// Actions: users-info, appstate-sync.
type IdentityActionRequest struct {
	DeviceName string         `json:"deviceName,omitempty"`
	DeviceID   string         `json:"deviceId,omitempty"`
	Action     string         `json:"action"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// IdentityAction executes POST /api/v1/identity.
func (c *Client) IdentityAction(ctx context.Context, req IdentityActionRequest) (map[string]any, error) {
	if strings.TrimSpace(req.DeviceID) == "" {
		dn, err := c.ResolveDeviceName(ctx, req.DeviceName)
		if err != nil {
			return nil, err
		}
		req.DeviceName = dn
	}
	if err := requireParam(req.Action, "action"); err != nil {
		return nil, err
	}
	req.Action = strings.ToLower(strings.TrimSpace(req.Action))
	var out map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/identity", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ResolveLID resolves a phone number to its WhatsApp LID.
func (c *Client) ResolveLID(ctx context.Context, phone string, deviceName ...string) (map[string]any, error) {
	if err := requireParam(phone, "phone"); err != nil {
		return nil, err
	}
	return c.IdentityQuery(ctx, IdentityQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "resolve-lid", Phone: phone})
}

// GetProfilePicture fetches a user/group profile picture URL.
func (c *Client) GetProfilePicture(ctx context.Context, phoneOrJID string, preview bool, deviceName ...string) (map[string]any, error) {
	req := IdentityQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "profile-picture", Preview: preview}
	if strings.Contains(phoneOrJID, "@") {
		req.JID = phoneOrJID
	} else {
		req.Phone = phoneOrJID
	}
	return c.IdentityQuery(ctx, req)
}

// GetQRLink fetches (or revokes and regenerates when revoke=true) the account's contact QR link.
func (c *Client) GetQRLink(ctx context.Context, revoke bool, deviceName ...string) (map[string]any, error) {
	return c.IdentityQuery(ctx, IdentityQueryRequest{DeviceName: firstNonEmpty(deviceName...), Action: "qr-link", Revoke: revoke})
}
