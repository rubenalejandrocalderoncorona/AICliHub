// Package api re-exports shared model types and adds API-only helpers.
package api

import "github.com/rubenalejandrocalderoncorona/aicilhub/internal/model"

// Re-export model types so callers can use api.Session, api.HubConfig etc.
type (
	Session             = model.Session
	ToolStatus          = model.ToolStatus
	PendingRequest      = model.PendingRequest
	HubConfig           = model.HubConfig
	StartSessionRequest = model.StartSessionRequest
	VersionInfo         = model.VersionInfo
)

const (
	StatusRunning = model.StatusRunning
	StatusWaiting = model.StatusWaiting
	StatusStopped = model.StatusStopped
	Version       = model.Version
)
