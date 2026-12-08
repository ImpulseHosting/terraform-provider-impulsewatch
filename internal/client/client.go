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
	"regexp"
	"strings"
	"time"
)

const (
	DefaultAPIBaseURL  = "https://api.impulsewatch.io"
	DefaultProbeIPsURL = "https://fallback.status.impulsewatch.io/probe-ips.json"
)

var (
	ErrNotFound   = errors.New("resource not found")
	safeSegmentRE = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
)

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("impulsewatch API HTTP %d: %s", e.Status, e.Message)
}

type Client struct {
	APIKey      string
	BaseURL     string
	ProbeIPsURL string
	HTTPClient  *http.Client
	UserAgent   string
}

func New(apiKey, baseURL, probeIPsURL, version string) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultAPIBaseURL
	}
	if strings.TrimSpace(probeIPsURL) == "" {
		probeIPsURL = DefaultProbeIPsURL
	}
	ua := "terraform-provider-impulsewatch"
	if version != "" {
		ua += "/" + version
	}
	return &Client{
		APIKey:      strings.TrimSpace(apiKey),
		BaseURL:     strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		ProbeIPsURL: strings.TrimSpace(probeIPsURL),
		HTTPClient:  &http.Client{Timeout: 20 * time.Second},
		UserAgent:   ua,
	}
}

func safeSegment(v string) (string, error) {
	clean := strings.TrimSpace(v)
	if !safeSegmentRE.MatchString(clean) || strings.Contains(clean, "..") {
		return "", fmt.Errorf("invalid resource id %q", v)
	}
	return url.PathEscape(clean), nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, out any) error {
	if c.APIKey == "" {
		return errors.New("ImpulseWatch api_key is required")
	}
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var ep struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &ep)
		msg := ep.Error
		if msg == "" {
			msg = ep.Message
		}
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		return &APIError{Status: resp.StatusCode, Message: msg}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// --- Monitors ---

type MonitorHeartbeat struct {
	IngestToken string `json:"ingest_token,omitempty"`
}

type Monitor struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Type            string            `json:"type"`
	Target          string            `json:"target"`
	IntervalSec     int64             `json:"interval_sec"`
	TimeoutMS       int64             `json:"timeout_ms"`
	Regions         []string          `json:"regions"`
	Status          string            `json:"status"`
	AlertChannelIDs []string          `json:"alert_channel_ids,omitempty"`
	Config          map[string]any    `json:"config,omitempty"`
	Heartbeat       *MonitorHeartbeat `json:"heartbeat,omitempty"`
}

func (c *Client) CreateMonitor(ctx context.Context, payload map[string]any) (*Monitor, error) {
	var out Monitor
	if err := c.doJSON(ctx, http.MethodPost, "/v1/monitors", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetMonitor(ctx context.Context, id string) (*Monitor, error) {
	seg, err := safeSegment(id)
	if err != nil {
		return nil, err
	}
	var out Monitor
	if err := c.doJSON(ctx, http.MethodGet, "/v1/monitors/"+seg, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateMonitor(ctx context.Context, id string, payload map[string]any) (*Monitor, error) {
	seg, err := safeSegment(id)
	if err != nil {
		return nil, err
	}
	var out Monitor
	if err := c.doJSON(ctx, http.MethodPatch, "/v1/monitors/"+seg, payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteMonitor(ctx context.Context, id string) error {
	seg, err := safeSegment(id)
	if err != nil {
		return err
	}
	err = c.doJSON(ctx, http.MethodDelete, "/v1/monitors/"+seg, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// --- Alert Channels ---

type AlertChannel struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Type    string         `json:"type"`
	Enabled bool           `json:"enabled"`
	Config  map[string]any `json:"config,omitempty"`
}

func (c *Client) CreateAlertChannel(ctx context.Context, payload map[string]any) (*AlertChannel, error) {
	var out AlertChannel
	if err := c.doJSON(ctx, http.MethodPost, "/v1/alert-channels", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetAlertChannel(ctx context.Context, id string) (*AlertChannel, error) {
	var resp struct {
		AlertChannels []AlertChannel `json:"alert_channels"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/v1/alert-channels", nil, &resp); err != nil {
		return nil, err
	}
	for i := range resp.AlertChannels {
		if resp.AlertChannels[i].ID == id {
			ch := resp.AlertChannels[i]
			return &ch, nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) UpdateAlertChannel(ctx context.Context, id string, payload map[string]any) (*AlertChannel, error) {
	seg, err := safeSegment(id)
	if err != nil {
		return nil, err
	}
	var out AlertChannel
	if err := c.doJSON(ctx, http.MethodPatch, "/v1/alert-channels/"+seg, payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteAlertChannel(ctx context.Context, id string) error {
	seg, err := safeSegment(id)
	if err != nil {
		return err
	}
	err = c.doJSON(ctx, http.MethodDelete, "/v1/alert-channels/"+seg, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// --- Status Pages ---

type StatusPage struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	CustomDomain string   `json:"custom_domain,omitempty"`
	MonitorIDs   []string `json:"monitor_ids,omitempty"`
	IsPublic     bool     `json:"is_public"`
	Noindex      bool     `json:"noindex"`
	WhiteLabel   bool     `json:"white_label"`
}

func (c *Client) CreateStatusPage(ctx context.Context, payload map[string]any) (*StatusPage, error) {
	var out StatusPage
	if err := c.doJSON(ctx, http.MethodPost, "/v1/status-pages", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetStatusPage(ctx context.Context, id string) (*StatusPage, error) {
	var resp struct {
		StatusPages []StatusPage `json:"status_pages"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/v1/status-pages", nil, &resp); err != nil {
		return nil, err
	}
	for i := range resp.StatusPages {
		if resp.StatusPages[i].ID == id {
			sp := resp.StatusPages[i]
			return &sp, nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) UpdateStatusPage(ctx context.Context, id string, payload map[string]any) (*StatusPage, error) {
	seg, err := safeSegment(id)
	if err != nil {
		return nil, err
	}
	var out StatusPage
	if err := c.doJSON(ctx, http.MethodPatch, "/v1/status-pages/"+seg, payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteStatusPage(ctx context.Context, id string) error {
	seg, err := safeSegment(id)
	if err != nil {
		return err
	}
	err = c.doJSON(ctx, http.MethodDelete, "/v1/status-pages/"+seg, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// --- Maintenance Windows ---

type MaintenanceWindow struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	StartsAt   string   `json:"starts_at"`
	EndsAt     string   `json:"ends_at"`
	MonitorIDs []string `json:"monitor_ids,omitempty"`
	Message    string   `json:"message,omitempty"`
}

func (c *Client) CreateMaintenanceWindow(ctx context.Context, payload map[string]any) (*MaintenanceWindow, error) {
	var out MaintenanceWindow
	if err := c.doJSON(ctx, http.MethodPost, "/v1/maintenance-windows", payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetMaintenanceWindow(ctx context.Context, id string) (*MaintenanceWindow, error) {
	var resp struct {
		Windows []MaintenanceWindow `json:"maintenance_windows"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/v1/maintenance-windows", nil, &resp); err != nil {
		return nil, err
	}
	for i := range resp.Windows {
		if resp.Windows[i].ID == id {
			w := resp.Windows[i]
			return &w, nil
		}
	}
	return nil, ErrNotFound
}

func (c *Client) DeleteMaintenanceWindow(ctx context.Context, id string) error {
	seg, err := safeSegment(id)
	if err != nil {
		return err
	}
	err = c.doJSON(ctx, http.MethodDelete, "/v1/maintenance-windows/"+seg, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// --- Probe IPs Data Source ---

type ProbeRegion struct {
	Region string `json:"region"`
	City   string `json:"city"`
	IPv4   string `json:"ipv4"`
	IPv6   string `json:"ipv6"`
	Active bool   `json:"active"`
}

type ProbeIPsFeed struct {
	Version   string        `json:"version"`
	UpdatedAt string        `json:"updated_at"`
	IPv4CIDRs []string      `json:"ipv4_cidrs"`
	IPv6CIDRs []string      `json:"ipv6_cidrs"`
	Regions   []ProbeRegion `json:"regions"`
}

func (c *Client) FetchProbeIPs(ctx context.Context) (*ProbeIPsFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.ProbeIPsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{Status: resp.StatusCode, Message: "failed to fetch probe IPs"}
	}
	var out ProbeIPsFeed
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
