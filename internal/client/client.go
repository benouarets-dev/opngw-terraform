// Package client implements a typed HTTP client for the opngw Management API (/api?api-version=1).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound is returned when the opngw API responds with HTTP 404.
var ErrNotFound = errors.New("resource not found")

// Client communicates with an opngw control plane over HTTPS using a scoped Bearer API token.
type Client struct {
	BaseURL  string
	Token    string
	TenantID string
	HTTP     *http.Client
}

// New constructs a Management API client.
func New(endpoint, token, tenantID string) (*Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if trimmed == "" {
		return nil, errors.New("endpoint must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid endpoint %q: must be an http(s) URL", endpoint)
	}
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("token must not be empty")
	}
	return &Client{
		BaseURL:  trimmed,
		Token:    token,
		TenantID: strings.TrimSpace(tenantID),
		HTTP:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

type apiError struct {
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (c *Client) do(ctx context.Context, method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		buf, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var ae apiError
		if json.Unmarshal(raw, &ae) == nil && ae.Message != "" {
			return fmt.Errorf("opngw API %s %s (%d %s): %s", method, path, resp.StatusCode, ae.Code, ae.Message)
		}
		return fmt.Errorf("opngw API %s %s returned HTTP %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode response from %s %s: %w", method, path, err)
		}
	}
	return nil
}

func (c *Client) tenantPath(tenantID, suffix string) (string, error) {
	t := strings.TrimSpace(tenantID)
	if t == "" {
		t = c.TenantID
	}
	if t == "" {
		return "", errors.New("tenant_id must be set on the provider or resource")
	}
	sep := "?"
	if strings.Contains(suffix, "?") {
		sep = "&"
	}
	return "/api/tenants/" + url.PathEscape(t) + suffix + sep + "api-version=1", nil
}

// ----------------------------------------------------------------------------- Pools

// Pool represents a target pool in opngw.
type Pool struct {
	ID          string   `json:"id"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Targets     []string `json:"targets"`
	TLS         bool     `json:"tls"`
	Protocol    string   `json:"protocol"`
	SlowStartMS *int64   `json:"slow_start_ms,omitempty"`
}

// PoolInput is the payload for creating or updating a pool.
type PoolInput struct {
	Name        string   `json:"name"`
	Targets     []string `json:"targets"`
	TLS         bool     `json:"tls"`
	Protocol    string   `json:"protocol,omitempty"`
	SlowStartMS *int64   `json:"slow_start_ms,omitempty"`
}

func (c *Client) ListPools(ctx context.Context, tenantID string) ([]Pool, error) {
	p, err := c.tenantPath(tenantID, "/pools")
	if err != nil {
		return nil, err
	}
	var out []Pool
	return out, c.do(ctx, http.MethodGet, p, nil, &out)
}

func (c *Client) CreatePool(ctx context.Context, tenantID string, input PoolInput) (*Pool, error) {
	p, err := c.tenantPath(tenantID, "/pools")
	if err != nil {
		return nil, err
	}
	var out Pool
	return &out, c.do(ctx, http.MethodPost, p, input, &out)
}

func (c *Client) UpdatePool(ctx context.Context, tenantID, id string, input PoolInput) (*Pool, error) {
	p, err := c.tenantPath(tenantID, "/pools/"+url.PathEscape(id))
	if err != nil {
		return nil, err
	}
	var out Pool
	return &out, c.do(ctx, http.MethodPut, p, input, &out)
}

func (c *Client) DeletePool(ctx context.Context, tenantID, id string) error {
	p, err := c.tenantPath(tenantID, "/pools/"+url.PathEscape(id))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, p, nil, nil)
}

// ----------------------------------------------------------------------------- APIs

// API represents an opngw API grouping routes.
type API struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
}

func (c *Client) ListAPIs(ctx context.Context, tenantID string) ([]API, error) {
	p, err := c.tenantPath(tenantID, "/apis")
	if err != nil {
		return nil, err
	}
	var out []API
	return out, c.do(ctx, http.MethodGet, p, nil, &out)
}

func (c *Client) CreateAPI(ctx context.Context, tenantID, name string) (*API, error) {
	p, err := c.tenantPath(tenantID, "/apis")
	if err != nil {
		return nil, err
	}
	var out API
	return &out, c.do(ctx, http.MethodPost, p, map[string]string{"name": name}, &out)
}

func (c *Client) DeleteAPI(ctx context.Context, tenantID, id string) error {
	p, err := c.tenantPath(tenantID, "/apis/"+url.PathEscape(id))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, p, nil, nil)
}

// ----------------------------------------------------------------------------- Routes

// RouteAccess models route authentication settings.
type RouteAccess struct {
	Public bool          `json:"public,omitempty"`
	APIKey *APIKeyAccess `json:"api_key,omitempty"`
}

// APIKeyAccess requires a tenant API key with optional scopes.
type APIKeyAccess struct {
	Scopes []string `json:"scopes"`
}

// RouteCache models per-route response caching (M13).
type RouteCache struct {
	Enabled           bool  `json:"enabled"`
	DefaultTTLSeconds int64 `json:"default_ttl_seconds"`
	MaxTTLSeconds     int64 `json:"max_ttl_seconds,omitempty"`
	Tiered            bool  `json:"tiered"`
}

// Route represents a gateway route.
type Route struct {
	ID          string      `json:"id"`
	TenantID    string      `json:"tenant_id"`
	APIID       string      `json:"api_id"`
	Host        *string     `json:"host,omitempty"`
	Prefix      string      `json:"prefix"`
	PoolID      string      `json:"pool_id"`
	StripPrefix bool        `json:"strip_prefix"`
	Access      RouteAccess `json:"access"`
	WebSockets  bool        `json:"websockets"`
	TimeoutMS   *int64      `json:"timeout_ms,omitempty"`
	Cache       *RouteCache `json:"cache,omitempty"`
}

// RouteInput creates or updates a route.
type RouteInput struct {
	APIID       string      `json:"api_id"`
	Host        *string     `json:"host,omitempty"`
	Prefix      string      `json:"prefix"`
	PoolID      string      `json:"pool_id"`
	StripPrefix bool        `json:"strip_prefix"`
	Access      RouteAccess `json:"access"`
	WebSockets  bool        `json:"websockets"`
	TimeoutMS   *int64      `json:"timeout_ms,omitempty"`
	Cache       *RouteCache `json:"cache,omitempty"`
}

func (c *Client) ListRoutes(ctx context.Context, tenantID string) ([]Route, error) {
	p, err := c.tenantPath(tenantID, "/routes")
	if err != nil {
		return nil, err
	}
	var out []Route
	return out, c.do(ctx, http.MethodGet, p, nil, &out)
}

func (c *Client) CreateRoute(ctx context.Context, tenantID string, input RouteInput) (*Route, error) {
	p, err := c.tenantPath(tenantID, "/routes")
	if err != nil {
		return nil, err
	}
	var out Route
	return &out, c.do(ctx, http.MethodPost, p, input, &out)
}

func (c *Client) UpdateRoute(ctx context.Context, tenantID, id string, input RouteInput) (*Route, error) {
	p, err := c.tenantPath(tenantID, "/routes/"+url.PathEscape(id))
	if err != nil {
		return nil, err
	}
	var out Route
	return &out, c.do(ctx, http.MethodPut, p, input, &out)
}

func (c *Client) DeleteRoute(ctx context.Context, tenantID, id string) error {
	p, err := c.tenantPath(tenantID, "/routes/"+url.PathEscape(id))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, p, nil, nil)
}

// ----------------------------------------------------------------------------- Firewall rules

// RuleAction is the action payload of a custom firewall rule.
type RuleAction struct {
	Type   string `json:"type"`
	Status *int64 `json:"status,omitempty"`
}

// FirewallRule represents a custom tenant firewall rule.
type FirewallRule struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	Position    int64      `json:"position"`
	Description string     `json:"description"`
	Expression  string     `json:"expression"`
	Action      RuleAction `json:"action"`
	Enabled     bool       `json:"enabled"`
}

// FirewallRuleInput creates or replaces a firewall rule.
type FirewallRuleInput struct {
	Position    int64      `json:"position"`
	Description string     `json:"description"`
	Expression  string     `json:"expression"`
	Action      RuleAction `json:"action"`
	Enabled     bool       `json:"enabled"`
}

func (c *Client) ListFirewallRules(ctx context.Context, tenantID string) ([]FirewallRule, error) {
	p, err := c.tenantPath(tenantID, "/firewall/rules")
	if err != nil {
		return nil, err
	}
	var out []FirewallRule
	return out, c.do(ctx, http.MethodGet, p, nil, &out)
}

func (c *Client) CreateFirewallRule(ctx context.Context, tenantID string, input FirewallRuleInput) (*FirewallRule, error) {
	p, err := c.tenantPath(tenantID, "/firewall/rules")
	if err != nil {
		return nil, err
	}
	var out FirewallRule
	return &out, c.do(ctx, http.MethodPost, p, input, &out)
}

func (c *Client) UpdateFirewallRule(ctx context.Context, tenantID, id string, input FirewallRuleInput) (*FirewallRule, error) {
	p, err := c.tenantPath(tenantID, "/firewall/rules/"+url.PathEscape(id))
	if err != nil {
		return nil, err
	}
	var out FirewallRule
	return &out, c.do(ctx, http.MethodPut, p, input, &out)
}

func (c *Client) DeleteFirewallRule(ctx context.Context, tenantID, id string) error {
	p, err := c.tenantPath(tenantID, "/firewall/rules/"+url.PathEscape(id))
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, p, nil, nil)
}

// ----------------------------------------------------------------------------- Developer Portal

// PortalSettings models tenant self-hosted developer portal settings (M13).
type PortalSettings struct {
	TenantID          string   `json:"tenant_id,omitempty"`
	Enabled           bool     `json:"enabled"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	PublicDocs        bool     `json:"public_docs"`
	SelfServiceKeys   bool     `json:"self_service_keys"`
	AllowedScopes     []string `json:"allowed_scopes"`
	MaxKeysPerUser    int64    `json:"max_keys_per_user"`
	DefaultKeyTTLDays int64    `json:"default_key_ttl_days"`
}

func (c *Client) GetPortal(ctx context.Context, tenantID string) (*PortalSettings, error) {
	p, err := c.tenantPath(tenantID, "/portal")
	if err != nil {
		return nil, err
	}
	var out PortalSettings
	return &out, c.do(ctx, http.MethodGet, p, nil, &out)
}

func (c *Client) UpdatePortal(ctx context.Context, tenantID string, input PortalSettings) (*PortalSettings, error) {
	p, err := c.tenantPath(tenantID, "/portal")
	if err != nil {
		return nil, err
	}
	var out PortalSettings
	return &out, c.do(ctx, http.MethodPut, p, input, &out)
}

// ----------------------------------------------------------------------------- Deployments & Usage

// DeploymentResult is returned by POST /deployments.
type DeploymentResult struct {
	Deployment struct {
		Revision      int64 `json:"revision"`
		ConfigVersion int64 `json:"config_version"`
		Routes        int64 `json:"routes"`
	} `json:"deployment"`
}

func (c *Client) Deploy(ctx context.Context, tenantID string) (*DeploymentResult, error) {
	p, err := c.tenantPath(tenantID, "/deployments")
	if err != nil {
		return nil, err
	}
	var out DeploymentResult
	return &out, c.do(ctx, http.MethodPost, p, nil, &out)
}

// UsageSummary is returned by GET /usage.
type UsageSummary struct {
	TenantID      string `json:"tenant_id"`
	Days          int64  `json:"days"`
	Since         string `json:"since"`
	TotalRequests int64  `json:"total_requests"`
}

func (c *Client) GetUsage(ctx context.Context, tenantID string, days int64) (*UsageSummary, error) {
	suffix := "/usage"
	if days > 0 {
		suffix = fmt.Sprintf("/usage?days=%d", days)
	}
	p, err := c.tenantPath(tenantID, suffix)
	if err != nil {
		return nil, err
	}
	var out UsageSummary
	return &out, c.do(ctx, http.MethodGet, p, nil, &out)
}
