package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"nhooyr.io/websocket"

	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/discovery"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/model"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/session"
)

const (
	pendingDir    = ".claude/hooks/pending"
	approveAllFlag = ".claude/hooks/approve-all.flag"
	hookConfigFile = ".claude/hooks/config.json"
)

func homePath(rel string) string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, rel)
}

type Handlers struct {
	mgr     *session.Manager
	cfgMu   sync.RWMutex
	cfg     HubConfig
}

func NewHandlers(mgr *session.Manager) *Handlers {
	h := &Handlers{mgr: mgr}
	h.cfg = h.loadConfig()
	return h
}

func BuildMux(mgr *session.Manager, staticDir string) *http.ServeMux {
	h := NewHandlers(mgr)
	inner := http.NewServeMux()

	inner.HandleFunc("GET /api/version", h.getVersion)
	inner.HandleFunc("GET /api/sessions", h.listSessions)
	inner.HandleFunc("GET /api/sessions/{id}", h.getSession)
	inner.HandleFunc("POST /api/sessions", h.startSession)
	inner.HandleFunc("DELETE /api/sessions/{id}", h.deleteSession)
	inner.HandleFunc("GET /api/sessions/{id}/ws", h.sessionWS)
	inner.HandleFunc("GET /api/pending", h.listPending)
	inner.HandleFunc("POST /api/pending/{id}/approve", h.approvePending)
	inner.HandleFunc("POST /api/pending/{id}/deny", h.denyPending)
	inner.HandleFunc("POST /api/pending/approve-all", h.approveAllPending)
	inner.HandleFunc("GET /api/config", h.getConfig)
	inner.HandleFunc("PUT /api/config", h.putConfig)
	inner.HandleFunc("POST /api/config/toggle-approve-all", h.toggleApproveAll)
	inner.HandleFunc("GET /api/mem/{rest...}", h.proxyMem)

	// Serve static web UI if a directory was provided.
	if staticDir != "" {
		inner.Handle("/", http.FileServer(http.Dir(staticDir)))
	}

	// Wrap everything in a CORS middleware so OPTIONS preflights are handled
	// before the method router sees them.
	mux := http.NewServeMux()
	mux.Handle("/", corsMiddleware(inner))
	return mux
}

// ── Version ────────────────────────────────────────────────────────────────

func (h *Handlers) getVersion(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, VersionInfo{Version: Version})
}

// ── Sessions ───────────────────────────────────────────────────────────────

func (h *Handlers) listSessions(w http.ResponseWriter, r *http.Request) {
	managed := h.mgr.List()
	managedPIDs := h.mgr.ManagedPIDs()

	// Merge in OS-discovered sessions (already-running terminals not started by hub).
	discovered := discovery.ScanProcesses(managedPIDs)

	all := append(managed, discovered...)
	if all == nil {
		all = []model.Session{}
	}
	jsonOK(w, all)
}

func (h *Handlers) getSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s, ok := h.mgr.Get(id)
	if !ok {
		errJSON(w, "session not found", http.StatusNotFound)
		return
	}
	snap := s.Session
	jsonOK(w, snap)
}

func (h *Handlers) startSession(w http.ResponseWriter, r *http.Request) {
	var req StartSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errJSON(w, "invalid body", http.StatusBadRequest)
		return
	}
	if req.Tool == "" {
		errJSON(w, "tool is required", http.StatusBadRequest)
		return
	}
	cwd := req.CWD
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	sess, err := h.mgr.Start(req.Tool, cwd, req.Args)
	if err != nil {
		errJSON(w, fmt.Sprintf("start session: %v", err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, sess)
}

func (h *Handlers) deleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h.mgr.Remove(id)
	w.WriteHeader(http.StatusNoContent)
}

// ── WebSocket terminal ─────────────────────────────────────────────────────

type wsResizeMsg struct {
	Type string `json:"type"`
	Rows uint16 `json:"rows"`
	Cols uint16 `json:"cols"`
}

func (h *Handlers) sessionWS(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s, ok := h.mgr.Get(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // allow browser origin
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	ctx := conn.CloseRead(context.Background())
	ch := s.Subscribe()
	defer s.Unsubscribe(ch)

	// browser → pty
	go func() {
		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				return
			}
			// Check if it's a resize message
			var resize wsResizeMsg
			if json.Unmarshal(msg, &resize) == nil && resize.Type == "resize" {
				s.Resize(resize.Rows, resize.Cols)
				continue
			}
			s.Write(msg)
		}
	}()

	// pty → browser
	for {
		select {
		case data, open := <-ch:
			if !open {
				return
			}
			if err := conn.Write(ctx, websocket.MessageBinary, data); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// ── Pending approvals ──────────────────────────────────────────────────────

func (h *Handlers) listPending(w http.ResponseWriter, r *http.Request) {
	dir := homePath(pendingDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		jsonOK(w, []PendingRequest{})
		return
	}

	timeout := time.Duration(h.loadConfig().HookTimeoutSeconds) * time.Second
	var out []PendingRequest
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		fi, err := os.Stat(path)
		if err != nil || fi.Mode()&os.ModeNamedPipe == 0 {
			continue
		}
		pid := e.Name()

		// Skip (and clean up) FIFOs whose dispatcher process is no longer alive.
		if !processAlive(pid) {
			os.Remove(path)
			continue
		}

		project, prompt := pendingMeta(pid)
		out = append(out, PendingRequest{
			ID:        pid,
			SessionID: project,
			Type:      "permission",
			Prompt:    prompt,
			FIFOPath:  path,
			ExpiresAt: fi.ModTime().Add(timeout),
		})
	}
	if out == nil {
		out = []PendingRequest{}
	}
	jsonOK(w, out)
}

// pendingMeta reads the dispatcher process args to extract the project name
// and the tool/command being requested.
// The dispatcher is invoked as:
//   claude-alert-dispatcher.sh permission <tty> <group> <title> <subtitle> <message>
// where <group> = "claude-perm-<project>" and <message> = the command snippet.
func pendingMeta(dispatcherPID string) (project, prompt string) {
	out, err := exec.Command("ps", "-p", dispatcherPID, "-o", "args=").Output()
	if err != nil {
		return dispatcherPID, "Permission request"
	}
	// ps output may quote args — strip surrounding quotes from each token.
	raw := strings.TrimSpace(string(out))
	args := strings.Fields(raw)
	for i := range args {
		args[i] = strings.Trim(args[i], `"'`)
	}
	for i, a := range args {
		if strings.Contains(a, "-perm-") {
			parts := strings.SplitN(a, "-perm-", 2)
			if len(parts) == 2 {
				project = strings.Trim(parts[1], `"'`)
			}
		}
		if i == len(args)-1 && project != "" {
			prompt = a
		}
	}
	if project == "" {
		project = dispatcherPID
	}
	if prompt == "" {
		prompt = "Permission request"
	}
	return project, prompt
}

func (h *Handlers) approvePending(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := writeToFIFO(id, "Approve"); err != nil {
		errJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) denyPending(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := writeToFIFO(id, "deny"); err != nil {
		errJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) approveAllPending(w http.ResponseWriter, r *http.Request) {
	dir := homePath(pendingDir)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() {
			_ = writeToFIFO(e.Name(), "Approve")
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeToFIFO(id, value string) error {
	for _, c := range id {
		if c < '0' || c > '9' {
			return fmt.Errorf("invalid pending id")
		}
	}
	path := homePath(filepath.Join(pendingDir, id))

	// Verify the dispatcher is still alive before trying to write.
	if !processAlive(id) {
		return fmt.Errorf("dispatcher process %s is no longer running", id)
	}

	// The dispatcher's `cat "$FIFO"` holds the read end open, so a blocking
	// open returns immediately. We use a short deadline via a goroutine to
	// avoid hanging if the reader disappears between the check and the open.
	type result struct {
		f   *os.File
		err error
	}
	ch := make(chan result, 1)
	go func() {
		f, err := os.OpenFile(path, os.O_WRONLY, os.ModeNamedPipe)
		ch <- result{f, err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			return fmt.Errorf("open fifo: %w", r.err)
		}
		defer r.f.Close()
		_, err := fmt.Fprintln(r.f, value)
		return err
	case <-time.After(3 * time.Second):
		return fmt.Errorf("timeout opening fifo (reader may have exited)")
	}
}

// processAlive returns true if a process with the given numeric PID string exists.
func processAlive(pid string) bool {
	out, err := exec.Command("kill", "-0", pid).Output()
	_ = out
	return err == nil
}

// ── Config ─────────────────────────────────────────────────────────────────

func (h *Handlers) getConfig(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadConfig()
	cfg.ApproveAllActive = fileExists(homePath(approveAllFlag))
	jsonOK(w, cfg)
}

func (h *Handlers) putConfig(w http.ResponseWriter, r *http.Request) {
	var cfg HubConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		errJSON(w, "invalid body", http.StatusBadRequest)
		return
	}
	if cfg.HookTimeoutSeconds < 10 {
		cfg.HookTimeoutSeconds = 10
	}
	if err := h.saveConfig(cfg); err != nil {
		errJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, cfg)
}

func (h *Handlers) toggleApproveAll(w http.ResponseWriter, r *http.Request) {
	flag := homePath(approveAllFlag)
	if fileExists(flag) {
		os.Remove(flag)
	} else {
		os.MkdirAll(filepath.Dir(flag), 0755)
		f, _ := os.Create(flag)
		if f != nil {
			f.Close()
		}
	}
	cfg := h.loadConfig()
	cfg.ApproveAllActive = fileExists(flag)
	jsonOK(w, cfg)
}

// ── Mem viewer proxy ───────────────────────────────────────────────────────

const memViewerPort = "37777"

// proxyMem forwards GET /api/mem/{path}?{query} → http://localhost:37777/api/{path}?{query}
// This lets the web UI (served on a different port) reach the mem viewer without CORS issues.
func (h *Handlers) proxyMem(w http.ResponseWriter, r *http.Request) {
	rest := r.PathValue("rest")
	target := "http://localhost:" + memViewerPort + "/api/" + rest
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	resp, err := http.Get(target)
	if err != nil {
		errJSON(w, "mem viewer unavailable: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// ── Helpers ────────────────────────────────────────────────────────────────

func (h *Handlers) loadConfig() HubConfig {
	cfg := HubConfig{HookTimeoutSeconds: 300}
	data, err := os.ReadFile(homePath(hookConfigFile))
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	if cfg.HookTimeoutSeconds == 0 {
		cfg.HookTimeoutSeconds = 300
	}
	cfg.ApproveAllActive = fileExists(homePath(approveAllFlag))
	return cfg
}

func (h *Handlers) saveConfig(cfg HubConfig) error {
	path := homePath(hookConfigFile)
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// corsMiddleware handles OPTIONS preflights and adds CORS headers to all responses.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// withCORS kept for reference — now unused, middleware handles it.
func withCORS(h http.HandlerFunc) http.HandlerFunc { return h }

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func errJSON(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

var _ = model.Version // keep model import used
