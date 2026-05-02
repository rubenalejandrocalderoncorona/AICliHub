package model

import "time"

const Version = "v0.1.0"

// ToolStatus represents a session's current state.
type ToolStatus string

const (
	StatusRunning ToolStatus = "running"
	StatusWaiting ToolStatus = "waiting"
	StatusStopped ToolStatus = "stopped"
)

// Session is a running AI CLI tool process managed by the hub.
type Session struct {
	ID        string     `json:"id"`
	Tool      string     `json:"tool"`
	CWD       string     `json:"cwd"`
	Project   string     `json:"project"`
	Status    ToolStatus `json:"status"`
	PID       int        `json:"pid"`
	TTY       string     `json:"tty,omitempty"`
	StartedAt time.Time  `json:"started_at"`
}

// PendingRequest is a blocking hook call waiting for user action.
type PendingRequest struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id,omitempty"`
	Type      string    `json:"type"`
	Prompt    string    `json:"prompt"`
	Options   []string  `json:"options,omitempty"`
	FIFOPath  string    `json:"fifo_path"`
	ExpiresAt time.Time `json:"expires_at"`
}

// HubConfig is the persisted hub configuration.
type HubConfig struct {
	HookTimeoutSeconds int  `json:"hookTimeoutSeconds"`
	ApproveAllActive   bool `json:"approveAllActive"`
}

// StartSessionRequest is the POST /api/sessions body.
type StartSessionRequest struct {
	Tool string   `json:"tool"`
	CWD  string   `json:"cwd"`
	Args []string `json:"args,omitempty"`
}

// VersionInfo is GET /api/version response.
type VersionInfo struct {
	Version string `json:"version"`
}
