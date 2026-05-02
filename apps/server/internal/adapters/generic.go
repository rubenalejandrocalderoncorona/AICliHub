package adapters

// GenericAdapter is the fallback for unknown tools — raw pty passthrough, no parsing.
type GenericAdapter struct{}

func (a *GenericAdapter) Name() string { return "generic" }

func (a *GenericAdapter) Detect(cmd string) bool { return false }

func (a *GenericAdapter) ParseLine(line string) *Event { return nil }
