package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nhooyr.io/websocket"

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

func BuildMux(mgr *session.Manager) *http.ServeMux {
	h := NewHandlers(mgr)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/version", withCORS(h.getVersion))
	mux.HandleFunc("GET /api/sessions", withCORS(h.listSessions))
	mux.HandleFunc("GET /api/sessions/{id}", withCORS(h.getSession))
	mux.HandleFunc("POST /api/sessions", withCORS(h.startSession))
	mux.HandleFunc("DELETE /api/sessions/{id}", withCORS(h.deleteSession))
	mux.HandleFunc("GET /api/sessions/{id}/ws", h.sessionWS) // no CORS wrapper — WS handles it
	mux.HandleFunc("GET /api/pending", withCORS(h.listPending))
	mux.HandleFunc("POST /api/pending/{id}/approve", withCORS(h.approvePending))
	mux.HandleFunc("POST /api/pending/{id}/deny", withCORS(h.denyPending))
	mux.HandleFunc("POST /api/pending/approve-all", withCORS(h.approveAllPending))
	mux.HandleFunc("GET /api/config", withCORS(h.getConfig))
	mux.HandleFunc("PUT /api/config", withCORS(h.putConfig))
	mux.HandleFunc("POST /api/config/toggle-approve-all", withCORS(h.toggleApproveAll))

	return mux
}

// ── Version ────────────────────────────────────────────────────────────────

func (h *Handlers) getVersion(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, VersionInfo{Version: Version})
}

// ── Sessions ───────────────────────────────────────────────────────────────

func (h *Handlers) listSessions(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, h.mgr.List())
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
		out = append(out, PendingRequest{
			ID:       e.Name(),
			Type:     "permission",
			Prompt:   "Permission request",
			FIFOPath: path,
			ExpiresAt: fi.ModTime().Add(time.Duration(h.loadConfig().HookTimeoutSeconds) * time.Second),
		})
	}
	if out == nil {
		out = []PendingRequest{}
	}
	jsonOK(w, out)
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
	// Sanitize: id must be all digits (it's a PID)
	for _, c := range id {
		if c < '0' || c > '9' {
			return fmt.Errorf("invalid pending id")
		}
	}
	path := homePath(filepath.Join(pendingDir, id))
	f, err := os.OpenFile(path, os.O_WRONLY, os.ModeNamedPipe)
	if err != nil {
		return fmt.Errorf("open fifo: %w", err)
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, value)
	return err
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

func withCORS(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h(w, r)
	}
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func errJSON(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

var _ = model.Version // ensure model import is used
