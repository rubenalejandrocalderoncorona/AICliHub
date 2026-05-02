# AICliHub

Unified hub for managing AI coding CLI sessions — Claude Code, Gemini CLI, OpenAI Codex, and Aider — with three interfaces: TUI, web UI, and a macOS app.

## Stack

- **Server:** Go 1.24, `net/http`, `creack/pty`, `nhooyr.io/websocket`
- **TUI:** Go, `charmbracelet/bubbletea` + `charmbracelet/lipgloss`
- **Web:** Next.js 16 (App Router), React 19, TypeScript, Tailwind v4, xterm.js
- **macOS:** Swift AppKit + WKWebView (wraps the web UI)

## Key directories

- `apps/server/` — Go HTTP API + pty session manager
  - `internal/api/` — HTTP handlers (REST + WebSocket), CORS middleware
  - `internal/model/` — shared data types (Session, PendingRequest, HubConfig)
  - `internal/session/` — pty process lifecycle, output broadcasting
  - `internal/adapters/` — per-tool output parsers (claude, gemini, codex, aider, generic)
  - `cmd/server/` — `go run ./cmd/server` starts API on :8766
- `apps/tui/` — Bubble Tea TUI
  - `cmd/tui/` — `go run ./cmd/tui` launches the TUI
  - `internal/tui/` — root App model, panes (sessions, pending, config)
  - `internal/tui/client/` — typed HTTP client for the server API
- `apps/web/src/` — Next.js frontend
  - `app/page.tsx` — three-column layout (sidebar, terminal, right panel)
  - `components/` — Sidebar, TerminalPane, PendingPanel, ConfigPanel, NewSessionModal
  - `lib/api.ts` — typed fetch wrappers for all server endpoints
- `apps/macos/` — Swift WKWebView macOS wrapper
- `hooks/` — modified claude-alert-dispatcher.sh (reads timeout from config.json)

## Commands

```bash
# Start Go API server (port 8766)
cd apps/server && go run ./cmd/server

# Start web dev server (port 3000)
cd apps/web && npm run dev

# Launch TUI
cd apps/tui && go run ./cmd/tui

# Build macOS app
make macos-app

# Install hooks (copies to ~/.claude/hooks/ and updates settings.json)
bash install.sh
```

## How it works

- `apps/server` manages AI CLI processes as pty sessions; their stdout is broadcast over WebSocket to the xterm.js terminal in the browser.
- `PendingPanel` polls `GET /api/pending` every 2.5s — reads the `~/.claude/hooks/pending/` FIFO directory to find waiting permission requests.
- `POST /api/pending/{id}/approve` writes `"Approve"` to the named FIFO, unblocking the claude-alert-dispatcher hook.
- `ConfigPanel` controls `hookTimeoutSeconds` (written to `~/.claude/hooks/config.json`) and the approve-all flag (`~/.claude/hooks/approve-all.flag`).

## Code style

- Go: `gofmt`, errors returned via `errJSON`, no global state beyond the session `Manager`
- TypeScript: named exports, `"use client"` on interactive components, CSS vars via `--hub-*` tokens
- No test suite — verify manually via `make server` + `npm run dev`

## Architecture decisions

- `model` package breaks the `api`↔`session` import cycle — shared types live there, both packages import it
- Session IDs are the OS PID string — simple, unique per machine, no UUID needed
- pty broadcast uses buffered channels with `select { default: }` drops — slow subscribers don't block the pump goroutine
- The TUI polls via REST (not WebSocket) — simpler to implement; the 2.5s refresh is fine for session list and pending counts
