package adapters

import "strings"

// CodexAdapter handles OpenAI Codex CLI sessions.
type CodexAdapter struct{}

func (a *CodexAdapter) Name() string { return "codex" }

func (a *CodexAdapter) Detect(cmd string) bool {
	return cmd == "codex"
}

func (a *CodexAdapter) ParseLine(line string) *Event {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(lower, "approve") || strings.Contains(lower, "allow?"):
		return &Event{Type: "permission", Payload: line}
	case strings.Contains(lower, "running:") || strings.Contains(lower, "executing:"):
		return &Event{Type: "tool_call", Payload: line}
	case strings.Contains(lower, "task complete") || strings.Contains(lower, "exiting"):
		return &Event{Type: "stop", Payload: line}
	default:
		return nil
	}
}
