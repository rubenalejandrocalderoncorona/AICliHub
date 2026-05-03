package session

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/adapters"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/model"
)

// Session wraps a running AI CLI process and its pty.
type Session struct {
	model.Session
	ptmx    *os.File
	cmd     *exec.Cmd
	adapter adapters.ToolAdapter
	mu      sync.RWMutex
	subs    map[chan []byte]struct{}
}

// Manager tracks all active sessions.
type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func New() *Manager {
	return &Manager{sessions: make(map[string]*Session)}
}

// Start launches a new AI CLI session.
func (m *Manager) Start(tool, cwd string, args []string) (*model.Session, error) {
	adapter := adapters.Detect(tool)

	cmdArgs := append([]string{tool}, args...)
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("start pty: %w", err)
	}

	id := fmt.Sprintf("%d", cmd.Process.Pid)
	s := &Session{
		Session: model.Session{
			ID:        id,
			Tool:      adapter.Name(),
			CWD:       cwd,
			Project:   filepath.Base(cwd),
			Status:    model.StatusRunning,
			PID:       cmd.Process.Pid,
			StartedAt: time.Now(),
		},
		ptmx:    ptmx,
		cmd:     cmd,
		adapter: adapter,
		subs:    make(map[chan []byte]struct{}),
	}

	m.mu.Lock()
	m.sessions[id] = s
	m.mu.Unlock()

	go s.pump()
	go s.waitDone(m)

	snap := s.Session
	return &snap, nil
}

// pump reads pty output and broadcasts to all WebSocket subscribers.
func (s *Session) pump() {
	scanner := bufio.NewScanner(s.ptmx)
	for scanner.Scan() {
		line := scanner.Text()
		data := []byte(line + "\r\n")

		if evt := s.adapter.ParseLine(line); evt != nil {
			switch evt.Type {
			case "permission", "question":
				s.setStatus(model.StatusWaiting)
			case "stop":
				s.setStatus(model.StatusStopped)
			default:
				s.setStatus(model.StatusRunning)
			}
		}

		s.mu.RLock()
		for ch := range s.subs {
			select {
			case ch <- data:
			default:
			}
		}
		s.mu.RUnlock()
	}
}

func (s *Session) waitDone(m *Manager) {
	_ = s.cmd.Wait()
	s.setStatus(model.StatusStopped)
	s.ptmx.Close()
}

func (s *Session) setStatus(st model.ToolStatus) {
	s.mu.Lock()
	s.Session.Status = st
	s.mu.Unlock()
}

// Subscribe adds a channel that receives pty output bytes.
func (s *Session) Subscribe() chan []byte {
	ch := make(chan []byte, 64)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

// Unsubscribe removes a subscriber.
func (s *Session) Unsubscribe(ch chan []byte) {
	s.mu.Lock()
	delete(s.subs, ch)
	s.mu.Unlock()
}

// Write sends input to the pty (keyboard input from browser).
func (s *Session) Write(data []byte) (int, error) {
	return s.ptmx.Write(data)
}

// Resize sets the pty window size.
func (s *Session) Resize(rows, cols uint16) {
	pty.Setsize(s.ptmx, &pty.Winsize{Rows: rows, Cols: cols})
}

// Kill terminates the session process.
func (s *Session) Kill() {
	if s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
}

// List returns a snapshot of all managed sessions.
func (m *Manager) List() []model.Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		s.mu.RLock()
		out = append(out, s.Session)
		s.mu.RUnlock()
	}
	return out
}

// ManagedPIDs returns the set of PIDs already tracked by this manager.
func (m *Manager) ManagedPIDs() map[int]bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[int]bool, len(m.sessions))
	for _, s := range m.sessions {
		out[s.PID] = true
	}
	return out
}


// Get returns a session by ID.
func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[id]
	return s, ok
}

// Remove deletes a session from the manager.
func (m *Manager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		s.Kill()
		delete(m.sessions, id)
	}
}

// PTY exposes the raw pty for WebSocket bridging.
func (s *Session) PTY() io.ReadWriter {
	return s.ptmx
}
