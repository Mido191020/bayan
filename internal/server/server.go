package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Mido191020/bayan/internal/agy"
	"github.com/Mido191020/bayan/internal/bidi"
)

//go:embed web/*
var embeddedWeb embed.FS

// Config controls server bindings, AGY directory location, and browser lifecycle behavior.
type Config struct {
	AGYDir              string
	InitialConversation string
	Version             string
	AutoExitOnClose     bool
	ShutdownFn          func()
}

// Server serves the bayan UI, REST APIs, and live SSE transcript watcher on localhost.
type Server struct {
	cfg           Config
	mux           *http.ServeMux
	activeClients atomic.Int32
	hadClient     atomic.Bool
	exitMu        sync.Mutex
	exitTimer     *time.Timer
}

// New constructs a Server configured for the given AGY data directory.
func New(cfg Config) (*Server, error) {
	webSub, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		return nil, fmt.Errorf("sub web fs: %w", err)
	}

	s := &Server{
		cfg: cfg,
		mux: http.NewServeMux(),
	}

	fileServer := http.FileServer(http.FS(webSub))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fileServer.ServeHTTP(w, r)
	})
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/sessions", s.handleSessions)
	s.mux.HandleFunc("/api/conversation", s.handleConversation)
	s.mux.HandleFunc("/api/render", s.handleRender)
	s.mux.HandleFunc("/api/events", s.handleEvents)

	return s, nil
}

// Handler returns the HTTP handler for the server.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": s.cfg.Version,
		"agyDir":  s.cfg.AGYDir,
	})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessions, activeID, err := agy.DiscoverSessions(s.cfg.AGYDir, 60)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"activeId":  activeID,
		"initialId": s.cfg.InitialConversation,
		"sessions":  sessions,
	})
}

func (s *Server) handleConversation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessions, activeID, _ := agy.DiscoverSessions(s.cfg.AGYDir, 60)

	targetID := r.URL.Query().Get("id")
	if targetID == "" {
		if s.cfg.InitialConversation != "" {
			targetID = s.cfg.InitialConversation
		} else {
			targetID = activeID
		}
	}
	if targetID == "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no conversations found in AGY directory"})
		return
	}

	conv, err := agy.LoadConversation(s.cfg.AGYDir, targetID)
	if err != nil {
		status := http.StatusInternalServerError
		if os.IsNotExist(err) {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}

	for _, sess := range sessions {
		if sess.ID == conv.ID {
			conv.Workspace = sess.Workspace
			break
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"conversation": conv,
	})
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Markdown string `json:"markdown"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON payload"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"html":      bidi.RenderMarkdown(req.Markdown),
		"direction": bidi.ClassifyDirection(req.Markdown),
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	s.onClientConnect()
	defer s.onClientDisconnect()

	watchedID := r.URL.Query().Get("id")
	if watchedID != "" && !agy.IsValidConversationID(watchedID) {
		watchedID = ""
	}

	lastState := s.snapshotState(watchedID, true)
	sendSSEEvent(w, flusher, "ready", map[string]any{
		"activeId":  lastState.activeID,
		"watchedId": watchedID,
	})

	pollTicker := time.NewTicker(250 * time.Millisecond)
	pingTicker := time.NewTicker(15 * time.Second)
	defer pollTicker.Stop()
	defer pingTicker.Stop()

	ticks := 0
	for {
		select {
		case <-r.Context().Done():
			return
		case <-pingTicker.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case <-pollTicker.C:
			ticks++
			rescanBrain := ticks%4 == 0
			cur := s.snapshotState(watchedID, rescanBrain)
			if cur.historySig != lastState.historySig ||
				cur.watchedSig != lastState.watchedSig ||
				cur.activeSig != lastState.activeSig ||
				cur.activeID != lastState.activeID {
				lastState = cur
				sendSSEEvent(w, flusher, "update", map[string]any{
					"activeId":  cur.activeID,
					"watchedId": watchedID,
				})
			}
		}
	}
}

type watchSnapshot struct {
	activeID   string
	historySig string
	watchedSig string
	activeSig  string
}

func (s *Server) snapshotState(watchedID string, rescanBrain bool) watchSnapshot {
	var snap watchSnapshot
	snap.historySig = fileSignature(filepath.Join(s.cfg.AGYDir, "history.jsonl"))

	if rescanBrain {
		_, activeID, _ := agy.DiscoverSessions(s.cfg.AGYDir, 1)
		snap.activeID = activeID
	}
	if snap.activeID != "" {
		if p, _, ok := agy.ResolveTranscriptPath(s.cfg.AGYDir, snap.activeID); ok {
			snap.activeSig = fileSignature(p)
		}
	}
	if watchedID != "" {
		if p, _, ok := agy.ResolveTranscriptPath(s.cfg.AGYDir, watchedID); ok {
			snap.watchedSig = fileSignature(p)
		}
	}
	return snap
}

func fileSignature(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
}

func sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, eventName string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, data)
	flusher.Flush()
}

func (s *Server) onClientConnect() {
	s.hadClient.Store(true)
	s.activeClients.Add(1)

	s.exitMu.Lock()
	if s.exitTimer != nil {
		s.exitTimer.Stop()
		s.exitTimer = nil
	}
	s.exitMu.Unlock()
}

func (s *Server) onClientDisconnect() {
	remaining := s.activeClients.Add(-1)
	if !s.cfg.AutoExitOnClose || s.cfg.ShutdownFn == nil {
		return
	}
	if remaining <= 0 && s.hadClient.Load() {
		s.exitMu.Lock()
		if s.exitTimer != nil {
			s.exitTimer.Stop()
		}
		s.exitTimer = time.AfterFunc(6*time.Second, func() {
			if s.activeClients.Load() <= 0 {
				s.cfg.ShutdownFn()
			}
		})
		s.exitMu.Unlock()
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
