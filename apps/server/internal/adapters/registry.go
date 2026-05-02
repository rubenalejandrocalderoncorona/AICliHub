package adapters

import "strings"

// Event is a parsed event from an AI tool's output stream.
type Event struct {
	Type    string // "tool_call" | "permission" | "question" | "output" | "stop"
	Payload string
}

// ToolAdapter abstracts per-tool output parsing and detection.
type ToolAdapter interface {
	Name() string
	// Detect returns true if cmd matches this tool (e.g. binary name check).
	Detect(cmd string) bool
	// ParseLine inspects one line of stdout/stderr and returns an Event if notable.
	ParseLine(line string) *Event
}

// Registry maps tool names to adapters.
var registry []ToolAdapter

func init() {
	registry = []ToolAdapter{
		&ClaudeAdapter{},
		&GeminiAdapter{},
		&CodexAdapter{},
		&AiderAdapter{},
	}
}

// Detect returns the matching adapter for cmd, or GenericAdapter as fallback.
func Detect(cmd string) ToolAdapter {
	base := filepath_base(cmd)
	for _, a := range registry {
		if a.Detect(base) {
			return a
		}
	}
	return &GenericAdapter{}
}

// filepath_base extracts the binary name without path.
func filepath_base(cmd string) string {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return cmd
	}
	p := parts[0]
	idx := strings.LastIndex(p, "/")
	if idx >= 0 {
		return p[idx+1:]
	}
	return p
}
