package bridge

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"vivazipline/internal/engine"
)

// Server is the optional local-only HTTP bridge for the browser extension (extension/)
// and single-instance / native-messaging host commands. It serves no web UI.
type Server struct {
	m       *engine.Manager
	token   string
	port    int
	secOnce sync.Once
	sec     *serverSec
	onQuit  func()
}

// NewServer creates a bridge Server bound to manager m on port.
func NewServer(m *engine.Manager, port int, onQuit func()) *Server {
	tb := make([]byte, 32)
	rand.Read(tb)
	return &Server{
		m:      m,
		token:  hex.EncodeToString(tb),
		port:   port,
		onQuit: onQuit,
	}
}

// Token returns the per-run secret written to run.json for local CLI/native-host auth.
func (s *Server) Token() string { return s.token }

// Handler returns the HTTP handler for the extension & CLI bridge routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.extRoot)
	mux.HandleFunc("/api/ext/ping", s.ext(s.extPing))
	mux.HandleFunc("/api/ext/add", s.ext(s.extAdd))
	mux.HandleFunc("/api/ext/check", s.ext(s.extCheck))
	mux.HandleFunc("/api/ext/links", s.ext(s.extLinks))
	mux.HandleFunc("/api/ext/grab", s.ext(s.extGrab))
	mux.HandleFunc("/api/ext/scan", s.ext(s.extScan))
	mux.HandleFunc("/api/ext/refresh", s.ext(s.extRefresh))
	mux.HandleFunc("/api/ext/jobs", s.ext(s.extJobs))
	mux.HandleFunc("/api/ext/cookies", s.ext(s.extCookies))
	mux.HandleFunc("/api/ext/settings", s.ext(s.extSettings))
	mux.HandleFunc("/api/ext/show", s.ext(s.extShow))
	mux.HandleFunc("/api/ext/cli", s.ext(s.secretOnly(s.extCLI)))
	mux.HandleFunc("/api/ext/pair", s.extPairGate(s.extPair))
	mux.HandleFunc("/api/ext/wait", s.ext(s.extWait))
	mux.HandleFunc("/api/quit", s.tokenAuth(s.quitH))
	return mux
}

func (s *Server) tokenAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get("X-Token")
		if tok == "" || s.token == "" || !hmac.Equal([]byte(tok), []byte(s.token)) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if nonce := r.Header.Get("X-Zipline-Nonce"); nonce != "" {
			w.Header().Set("X-Zipline-Proof", engine.LinkProof(s.token, nonce))
		}
		h(w, r)
	}
}

func (s *Server) ext(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r2, ok := s.extGate(w, r)
		if !ok {
			return
		}
		h(w, r2)
	}
}

func (s *Server) secretOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if authOf(r) != authSecret {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func (s *Server) quitH(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
	if s.onQuit != nil {
		go s.onQuit()
	}
}

func (s *Server) extPing(w http.ResponseWriter, r *http.Request) {
	cfg, jobs := s.m.NoteExtSeen()
	res := map[string]any{
		"app":     "zipline",
		"ok":      true,
		"config":  cfg,
		"refresh": jobs,
		"grab":    s.m.TakeGrabAsks(),
	}
	s.m.JobsReply(res)
	writeJSON(w, res)
}

func (s *Server) extShow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Page string `json:"page"`
	}
	_ = readJSON(r, &req)
	if req.Page == "browser" {
		s.m.UICommand("browser")
	}
	go s.m.BringToFront()
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) extAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL       string            `json:"url"`
		Name      string            `json:"name"`
		Referer   string            `json:"referer"`
		Origin    string            `json:"origin"`
		Cookie    string            `json:"cookie"`
		UserAgent string            `json:"userAgent"`
		Title     string            `json:"title"`
		Headers   map[string]string `json:"headers"`
		Method    string            `json:"method"`
		Body      []byte            `json:"body"`
		Known     *engine.KnownFile `json:"known"`
		Taken     bool              `json:"taken"`
		Private   bool              `json:"private"`
		AutoStart *bool             `json:"autoStart,omitempty"`
		Ctx       json.RawMessage   `json:"ctx"`
		Split     []string          `json:"split"`
	}
	if readJSON(r, &req) != nil || !(strings.HasPrefix(req.URL, "http://") || strings.HasPrefix(req.URL, "https://") || engine.IsFTP(req.URL) || engine.IsMagnet(req.URL)) || len(req.Body) > 1<<20 || len(req.Ctx) > 4<<10 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	autoStart := req.AutoStart != nil && *req.AutoStart
	split := engine.CleanSplit(req.Split)
	if engine.ProtectedLink(req.URL, map[string]string{"Referer": req.Referer}) || len(split) > 0 && engine.ProtectedSplit(split, map[string]string{"Referer": req.Referer}) {
		writeJSON(w, map[string]any{"ok": false, "error": engine.ProtectedMsg, "protected": true})
		return
	}
	if engine.IsMagnet(req.URL) {
		if err := engine.ValidateMagnet(req.URL); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if autoStart {
			if _, err := s.m.ExtStartTorrent(req.URL); err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true})
			return
		}
		s.m.ExtAddPrompt(engine.Prompt{URL: strings.TrimSpace(req.URL), Source: "browser", Private: req.Private})
		s.m.BringToFront()
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	h := engine.CleanBrowserHeaders(req.Headers)
	if req.Referer != "" {
		h["Referer"] = req.Referer
	}
	if req.Origin != "" {
		h["Origin"] = req.Origin
	}
	if req.Cookie != "" {
		h["Cookie"] = req.Cookie
	}
	if req.UserAgent != "" {
		h["User-Agent"] = req.UserAgent
	}
	title := strings.TrimSpace(req.Title)
	if r := []rune(title); len(r) > 120 {
		title = string(r[:120])
	}
	name := ""
	if req.Name != "" {
		name = filepath.Base(req.Name)
	}
	p := engine.Prompt{
		URL:     req.URL,
		Name:    name,
		Headers: h,
		Source:  "browser",
		Title:   title,
		Known:   req.Known,
		Taken:   req.Taken,
		Private: req.Private,
		Split:   split,
	}
	if strings.EqualFold(req.Method, "POST") {
		p.Method, p.Body = "POST", req.Body
	}
	prompt := func() {
		if autoStart {
			s.m.ExtStartDownload(p)
			return
		}
		id := s.m.ExtAddPrompt(p)
		if p.Taken {
			back := map[string]string{}
			for k, v := range h {
				if k != "Cookie" && k != "Authorization" {
					back[k] = v
				}
			}
			s.m.ExtNoteTakenCtx(id, p.URL, p.Method, p.Body, back, name, req.Ctx)
		}
		s.m.BringToFront()
	}
	if p.Method == "" && len(split) == 0 && s.m.HasWaitingLinks() {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if s.m.TryLinks(ctx, []engine.LinkCand{{URL: req.URL, Referer: req.Referer, Cookie: h["Cookie"]}}, h["User-Agent"], "") != nil {
				return
			}
			prompt()
		}()
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	prompt()
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) extRefresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        string            `json:"id"`
		Links     []engine.LinkCand `json:"links"`
		UserAgent string            `json:"userAgent"`
		Done      bool              `json:"done"`
	}
	if readJSON(r, &req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	matched, gone := s.m.ExtRefreshCheck(ctx, req.ID, req.Links, req.UserAgent, req.Done)
	if gone {
		writeJSON(w, map[string]any{"ok": true, "matched": matched, "gone": true})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "matched": matched})
}

func (s *Server) extCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL       string `json:"url"`
		Referer   string `json:"referer"`
		Cookie    string `json:"cookie"`
		UserAgent string `json:"userAgent"`
	}
	if readJSON(r, &req) != nil || !(strings.HasPrefix(req.URL, "http://") || strings.HasPrefix(req.URL, "https://")) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if engine.ProtectedLink(req.URL, map[string]string{"Referer": req.Referer}) {
		writeJSON(w, map[string]any{"ok": false, "error": engine.ProtectedMsg, "protected": true})
		return
	}
	h := map[string]string{}
	if req.Referer != "" {
		h["Referer"] = req.Referer
	}
	if req.Cookie != "" {
		h["Cookie"] = req.Cookie
	}
	if req.UserAgent != "" {
		h["User-Agent"] = req.UserAgent
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	sz, name, mime, resumable, err := s.m.ExtCheckProbe(ctx, req.URL, h)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "size": sz, "name": name, "mime": mime, "resumable": resumable})
}

func (s *Server) extLinks(w http.ResponseWriter, r *http.Request) {
	var p engine.PageLinks
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&p) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	count, err := s.m.ExtHandleLinks(p)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.m.BringToFront()
	writeJSON(w, map[string]any{"ok": true, "count": count})
}

func (s *Server) extGrab(w http.ResponseWriter, r *http.Request) {
	var b engine.BrowserLinks
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&b) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := s.m.ExtFeedGrab(b); err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) extScan(w http.ResponseWriter, r *http.Request) {
	var p struct {
		Page    string            `json:"page"`
		Title   string            `json:"title"`
		Cookies map[string]string `json:"cookies"`
	}
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	s.m.ExtStartScan(p.Page, strings.TrimSpace(p.Title), p.Cookies)
	s.m.BringToFront()
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) extJobs(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Wait int `json:"wait"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	writeJSON(w, s.m.ExtWaitJobs(r.Context(), req.Wait))
}

func (s *Server) extCookies(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Job     string            `json:"job"`
		Cookies map[string]string `json:"cookies"`
	}
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ok := s.m.DeliverExtCookies(req.Job, req.Cookies)
	writeJSON(w, map[string]any{"ok": ok})
}

func (s *Server) extSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled     *bool    `json:"enabled"`
		Takeover    *bool    `json:"takeover"`
		AutoStart   *bool    `json:"autoStart"`
		MinKB       *int     `json:"minKB"`
		SkipTypes   *string  `json:"skipTypes"`
		VideoButton *bool    `json:"videoButton"`
		NoButton    []string `json:"noButton"`
	}
	if r.Method != http.MethodPost || readJSON(r, &req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	out := s.m.UpdateBrowserSettings(req.Enabled, req.Takeover, req.AutoStart, req.MinKB, req.SkipTypes, req.VideoButton, req.NoButton)
	writeJSON(w, map[string]any{"ok": true, "browser": out})
}

func (s *Server) extCLI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.Header.Get("Origin") != "" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var req engine.CLIRequest
	if readJSON(r, &req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	note, err := s.m.ExtApplyCLI(&req)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "note": note})
}

func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20)).Decode(dst)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
