package adapters

import "strings"

// GeminiAdapter handles Gemini CLI sessions.
type GeminiAdapter struct{}

func (a *GeminiAdapter) Name() string { return "gemini" }

func (a *GeminiAdapter) Detect(cmd string) bool {
	return cmd == "gemini"
}

func (a *GeminiAdapter) ParseLine(line string) *Event {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(lower, "do you want to proceed") || strings.Contains(lower, "allow this"):
		return &Event{Type: "permission", Payload: line}
	case strings.Contains(lower, "tool call:") || strings.Contains(lower, "using tool"):
		return &Event{Type: "tool_call", Payload: line}
	case strings.Contains(lower, "done") || strings.Contains(lower, "finished"):
		return &Event{Type: "stop", Payload: line}
	default:
		return nil
	}
}
