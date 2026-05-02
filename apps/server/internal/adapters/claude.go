package adapters

import "strings"

// ClaudeAdapter handles Claude Code CLI sessions.
// Claude Code uses structured hook JSON via stdin/stdout (not parsed from pty
// output); the adapter detects the binary and classifies sessions.
type ClaudeAdapter struct{}

func (a *ClaudeAdapter) Name() string { return "claude" }

func (a *ClaudeAdapter) Detect(cmd string) bool {
	return cmd == "claude"
}

func (a *ClaudeAdapter) ParseLine(line string) *Event {
	lower := strings.ToLower(line)
	switch {
	case strings.Contains(lower, "permission required") || strings.Contains(lower, "auth needed"):
		return &Event{Type: "permission", Payload: line}
	case strings.Contains(lower, "session finished") || strings.Contains(lower, "claude has finished"):
		return &Event{Type: "stop", Payload: line}
	case strings.Contains(lower, "waiting") || strings.Contains(lower, "question"):
		return &Event{Type: "question", Payload: line}
	default:
		return nil
	}
}
