package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Session mirrors the server model.Session type.
type Session struct {
	ID        string    `json:"id"`
	Tool      string    `json:"tool"`
	CWD       string    `json:"cwd"`
	Project   string    `json:"project"`
	Status    string    `json:"status"`
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
}

// PendingRequest mirrors the server model.PendingRequest type.
type PendingRequest struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Prompt    string    `json:"prompt"`
	Options   []string  `json:"options,omitempty"`
	FIFOPath  string    `json:"fifo_path"`
	ExpiresAt time.Time `json:"expires_at"`
}

// HubConfig mirrors the server model.HubConfig type.
type HubConfig struct {
	HookTimeoutSeconds int  `json:"hookTimeoutSeconds"`
	ApproveAllActive   bool `json:"approveAllActive"`
}

// Client talks to the aicilhub server REST API.
type Client struct {
	base string
	http *http.Client
}

func New(base string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *Client) ListSessions() ([]Session, error) {
	var out []Session
	return out, c.get("/api/sessions", &out)
}

func (c *Client) ListPending() ([]PendingRequest, error) {
	var out []PendingRequest
	return out, c.get("/api/pending", &out)
}

func (c *Client) ApprovePending(id string) error {
	return c.post(fmt.Sprintf("/api/pending/%s/approve", id), nil)
}

func (c *Client) DenyPending(id string) error {
	return c.post(fmt.Sprintf("/api/pending/%s/deny", id), nil)
}

func (c *Client) ApproveAllPending() error {
	return c.post("/api/pending/approve-all", nil)
}

func (c *Client) GetConfig() (HubConfig, error) {
	var cfg HubConfig
	return cfg, c.get("/api/config", &cfg)
}

func (c *Client) ToggleApproveAll() (HubConfig, error) {
	var cfg HubConfig
	return cfg, c.post("/api/config/toggle-approve-all", &cfg)
}

func (c *Client) get(path string, out any) error {
	resp, err := c.http.Get(c.base + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) post(path string, out any) error {
	resp, err := c.http.Post(c.base+path, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
