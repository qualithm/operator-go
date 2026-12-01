package operator

import (
	"context"
	"fmt"
	"net/http"
)

// CreateDeviceInput is the request body for [Client.CreateDevice].
type CreateDeviceInput struct {
	ScopeID string `json:"scopeId"`
}

// UpdateDeviceInput is the request body for [Client.UpdateDevice]. At least
// one field must be set.
type UpdateDeviceInput struct {
	Name    string `json:"name,omitempty"`
	ScopeID string `json:"scopeId,omitempty"`
	// Parked, when set, parks or unparks the device: a parked device can't
	// connect or write until a member unparks it, and its credentials and
	// history stay.
	Parked *bool `json:"parked,omitempty"`
}

// ListDevices returns a page of devices for the token's team.
func (c *Client) ListDevices(ctx context.Context, cursor string, limit int) (Page[Device], error) {
	var out Page[Device]
	err := c.do(ctx, http.MethodGet, "{team}/devices"+pageQuery(cursor, limit), nil, &out)
	return out, err
}

// ListScopeDevices returns a page of the team's devices in one scope, not
// counting the scopes under it; see [Client.ListScopeSubtreeDevices].
func (c *Client) ListScopeDevices(ctx context.Context, scopeID string, cursor string, limit int) (Page[Device], error) {
	var out Page[Device]
	err := c.do(ctx, http.MethodGet, "{team}/devices"+filterQuery("scopeId", scopeID, cursor, limit), nil, &out)
	return out, err
}

// GetDevice retrieves a single device by ID.
func (c *Client) GetDevice(ctx context.Context, deviceID string) (Device, error) {
	var out Device
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("{team}/devices/%s", deviceID), nil, &out)
	return out, err
}

// CreateDevice creates a device in a scope.
func (c *Client) CreateDevice(ctx context.Context, in CreateDeviceInput) (Device, error) {
	var out Device
	err := c.do(ctx, http.MethodPost, "{team}/devices", in, &out)
	return out, err
}

// UpdateDevice renames a device and/or moves it to another scope in the same
// zone. This endpoint returns no resource body.
func (c *Client) UpdateDevice(ctx context.Context, deviceID string, in UpdateDeviceInput) error {
	return c.do(ctx, http.MethodPatch, fmt.Sprintf("{team}/devices/%s", deviceID), in, nil)
}

// DeleteDevice deletes a device and cascades revocation to its credentials.
func (c *Client) DeleteDevice(ctx context.Context, deviceID string) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("{team}/devices/%s", deviceID), nil, nil)
}
