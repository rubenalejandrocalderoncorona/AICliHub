package adapters

import "strings"

// AiderAdapter handles Aider AI pair programmer sessions.
type AiderAdapter struct{}

func (a *AiderAdapter) Name() string { return "aider" }

func (a *AiderAdapter) Detect(cmd string) bool {
	return cmd == "aider"
}

func (a *AiderAdapter) ParseLine(line string) *Event {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(lower, "apply edits?") || strings.Contains(lower, "run shell command?"):
		return &Event{Type: "permission", Payload: line}
	case strings.Contains(lower, "applied edit") || strings.Contains(lower, "no changes"):
		return &Event{Type: "stop", Payload: line}
	default:
		return nil
	}
}
