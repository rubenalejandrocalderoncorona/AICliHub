package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/rubenalejandrocalderoncorona/aicilhub/tui/internal/tui/client"
)

// pane identifies which panel has focus.
type pane int

const (
	paneSessions pane = iota
	panePending
	paneConfig
)

// ── Messages ───────────────────────────────────────────────────────────────

type sessionsLoadedMsg struct{ sessions []client.Session }
type pendingLoadedMsg struct{ pending []client.PendingRequest }
type configLoadedMsg struct{ cfg client.HubConfig }
type tickMsg time.Time
type errMsg struct{ err error }

// ── Model ──────────────────────────────────────────────────────────────────

// App is the root Bubble Tea model.
type App struct {
	c          *client.Client
	sessions   []client.Session
	pending    []client.PendingRequest
	cfg        client.HubConfig
	cursor     int
	pcursor    int
	activePane pane
	width      int
	height     int
	status     string
	cfgLoaded  bool
}

func New(c *client.Client) *App {
	return &App{c: c}
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(
		a.fetchSessions,
		a.fetchPending,
		a.fetchConfig,
		tea.Every(3*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) }),
	)
}

// ── Update ─────────────────────────────────────────────────────────────────

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return a.handleKey(msg)

	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height

	case sessionsLoadedMsg:
		a.sessions = msg.sessions
		a.status = ""

	case pendingLoadedMsg:
		a.pending = msg.pending

	case configLoadedMsg:
		a.cfg = msg.cfg
		a.cfgLoaded = true

	case errMsg:
		a.status = fmt.Sprintf("error: %v", msg.err)

	case tickMsg:
		return a, tea.Batch(a.fetchSessions, a.fetchPending)
	}

	return a, nil
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return a, tea.Quit

	case "1":
		a.activePane = paneSessions
	case "2":
		a.activePane = panePending
	case "3":
		a.activePane = paneConfig

	case "up", "k":
		switch a.activePane {
		case paneSessions:
			if a.cursor > 0 {
				a.cursor--
			}
		case panePending:
			if a.pcursor > 0 {
				a.pcursor--
			}
		}

	case "down", "j":
		switch a.activePane {
		case paneSessions:
			if a.cursor < len(a.sessions)-1 {
				a.cursor++
			}
		case panePending:
			if a.pcursor < len(a.pending)-1 {
				a.pcursor++
			}
		}

	case "a":
		if a.activePane == panePending && len(a.pending) > 0 {
			id := a.pending[a.pcursor].ID
			return a, func() tea.Msg {
				if err := a.c.ApprovePending(id); err != nil {
					return errMsg{err}
				}
				return pendingLoadedMsg{}
			}
		}

	case "d":
		if a.activePane == panePending && len(a.pending) > 0 {
			id := a.pending[a.pcursor].ID
			return a, func() tea.Msg {
				if err := a.c.DenyPending(id); err != nil {
					return errMsg{err}
				}
				return pendingLoadedMsg{}
			}
		}

	case "A":
		if a.activePane == panePending {
			return a, func() tea.Msg {
				if err := a.c.ApproveAllPending(); err != nil {
					return errMsg{err}
				}
				return pendingLoadedMsg{}
			}
		}

	case "t":
		if a.activePane == paneConfig {
			return a, func() tea.Msg {
				cfg, err := a.c.ToggleApproveAll()
				if err != nil {
					return errMsg{err}
				}
				return configLoadedMsg{cfg}
			}
		}
	}

	return a, nil
}

// ── Commands ───────────────────────────────────────────────────────────────

func (a *App) fetchSessions() tea.Msg {
	sessions, err := a.c.ListSessions()
	if err != nil {
		return errMsg{err}
	}
	return sessionsLoadedMsg{sessions}
}

func (a *App) fetchPending() tea.Msg {
	pending, err := a.c.ListPending()
	if err != nil {
		return errMsg{err}
	}
	return pendingLoadedMsg{pending}
}

func (a *App) fetchConfig() tea.Msg {
	cfg, err := a.c.GetConfig()
	if err != nil {
		return errMsg{err}
	}
	return configLoadedMsg{cfg}
}

// ── Styles ─────────────────────────────────────────────────────────────────

var (
	colorAccent  = lipgloss.Color("#6c63ff")
	colorGreen   = lipgloss.Color("#22c55e")
	colorYellow  = lipgloss.Color("#f59e0b")
	colorRed     = lipgloss.Color("#ef4444")
	colorMuted   = lipgloss.Color("#888888")
	colorBg      = lipgloss.Color("#0a0a0e")
	colorSurface = lipgloss.Color("#1a1a26")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			PaddingBottom(1)

	stylePaneHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorSurface)

	styleSelected = lipgloss.NewStyle().
			Background(colorSurface).
			Foreground(lipgloss.Color("#f0f0f0")).
			Bold(true)

	styleStatus = lipgloss.NewStyle().Foreground(colorMuted).Italic(true)

	styleHelp = lipgloss.NewStyle().Foreground(colorMuted)
)

func toolColor(tool string) lipgloss.Color {
	switch tool {
	case "claude":
		return lipgloss.Color("#e97856")
	case "gemini":
		return lipgloss.Color("#4285f4")
	case "codex":
		return lipgloss.Color("#10b981")
	case "aider":
		return lipgloss.Color("#a78bfa")
	default:
		return colorMuted
	}
}

func statusDot(status string) string {
	switch status {
	case "running":
		return lipgloss.NewStyle().Foreground(colorGreen).Render("●")
	case "waiting":
		return lipgloss.NewStyle().Foreground(colorYellow).Render("◉")
	case "stopped":
		return lipgloss.NewStyle().Foreground(colorMuted).Render("○")
	default:
		return "○"
	}
}

// ── View ───────────────────────────────────────────────────────────────────

func (a *App) View() string {
	if a.width == 0 {
		return "Loading…"
	}

	leftW := 28
	rightW := 30
	midW := a.width - leftW - rightW - 4

	left := a.viewSessions(leftW)
	mid := a.viewMain(midW)
	right := a.viewRight(rightW)

	cols := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(leftW).Render(left),
		lipgloss.NewStyle().Width(midW).BorderLeft(true).BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorSurface).PaddingLeft(1).Render(mid),
		lipgloss.NewStyle().Width(rightW).BorderLeft(true).BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorSurface).PaddingLeft(1).Render(right),
	)

	statusLine := styleStatus.Render(a.status)
	help := styleHelp.Render("1=sessions  2=pending  3=config  ↑↓=nav  a=approve  d=deny  A=approve-all  t=toggle-approve  q=quit")

	return lipgloss.JoinVertical(lipgloss.Left,
		styleTitle.Render("  AICliHub"),
		cols,
		"",
		statusLine,
		help,
	)
}

func (a *App) viewSessions(w int) string {
	header := stylePaneHeader.Width(w - 2).Render("Sessions")
	if len(a.sessions) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left, header,
			styleStatus.Render("  no active sessions"))
	}
	rows := []string{header}
	for i, s := range a.sessions {
		toolStyle := lipgloss.NewStyle().Foreground(toolColor(s.Tool)).Bold(true)
		line := fmt.Sprintf("%s %s  %s",
			statusDot(s.Status),
			toolStyle.Render(fmt.Sprintf("%-7s", s.Tool)),
			s.Project,
		)
		if a.activePane == paneSessions && i == a.cursor {
			line = styleSelected.Width(w - 2).Render(line)
		}
		rows = append(rows, line)
	}
	return strings.Join(rows, "\n")
}

func (a *App) viewMain(w int) string {
	if a.activePane != paneSessions || len(a.sessions) == 0 {
		return styleStatus.Render("Select a session")
	}
	if a.cursor >= len(a.sessions) {
		return ""
	}
	s := a.sessions[a.cursor]
	lines := []string{
		stylePaneHeader.Width(w - 2).Render("Session Detail"),
		fmt.Sprintf("ID:      %s", s.ID),
		fmt.Sprintf("Tool:    %s", lipgloss.NewStyle().Foreground(toolColor(s.Tool)).Bold(true).Render(s.Tool)),
		fmt.Sprintf("Project: %s", s.Project),
		fmt.Sprintf("CWD:     %s", s.CWD),
		fmt.Sprintf("Status:  %s %s", statusDot(s.Status), s.Status),
		fmt.Sprintf("PID:     %d", s.PID),
		fmt.Sprintf("Started: %s", s.StartedAt.Format("15:04:05")),
		"",
		styleStatus.Render("Open the web UI to view the live terminal."),
	}
	return strings.Join(lines, "\n")
}

func (a *App) viewRight(w int) string {
	switch a.activePane {
	case panePending, paneSessions:
		return a.viewPending(w)
	case paneConfig:
		return a.viewConfig(w)
	default:
		return a.viewPending(w)
	}
}

func (a *App) viewPending(w int) string {
	header := stylePaneHeader.Width(w - 2).Render(fmt.Sprintf("Pending (%d)", len(a.pending)))
	if len(a.pending) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left, header,
			styleStatus.Render("  nothing waiting"))
	}
	rows := []string{header}
	for i, p := range a.pending {
		icon := lipgloss.NewStyle().Foreground(colorYellow).Render("⚠")
		line := fmt.Sprintf("%s %s", icon, truncate(p.Prompt, w-4))
		if a.activePane == panePending && i == a.pcursor {
			line = styleSelected.Width(w - 2).Render(line)
		}
		rows = append(rows, line)
	}
	rows = append(rows, "", styleHelp.Render("a=approve  d=deny  A=all"))
	return strings.Join(rows, "\n")
}

func (a *App) viewConfig(w int) string {
	header := stylePaneHeader.Width(w - 2).Render("Config")
	approveLabel := "OFF"
	approveColor := colorMuted
	if a.cfg.ApproveAllActive {
		approveLabel = "ON"
		approveColor = colorGreen
	}
	lines := []string{
		header,
		fmt.Sprintf("Timeout:     %ds", a.cfg.HookTimeoutSeconds),
		fmt.Sprintf("Approve-All: %s", lipgloss.NewStyle().Foreground(approveColor).Bold(true).Render(approveLabel)),
		"",
		styleHelp.Render("t = toggle approve-all"),
		styleHelp.Render("Edit timeout in web UI"),
	}
	return strings.Join(lines, "\n")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
