package bridge

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"vivazipline/internal/engine"
)

const (
	minExtVersion = "1.0.0"
	pairAskLife   = 2 * time.Minute
	extRecent     = 75 * time.Second
)

const (
	authSecret = "secret"
	authPaired = "paired"
)

type authCtxKey struct{}

func withAuth(r *http.Request, kind string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), authCtxKey{}, kind))
}

func authOf(r *http.Request) string {
	v, _ := r.Context().Value(authCtxKey{}).(string)
	return v
}

type serverSec struct {
	mu   sync.Mutex
	link extLinkState
	now  func() time.Time
}

func (s *Server) security() *serverSec {
	s.secOnce.Do(func() {
		sec := &serverSec{now: time.Now}
		sec.link.init()
		s.sec = sec
	})
	return s.sec
}

type extPair struct {
	ID      string    `json:"id"`
	Key     string    `json:"key"`
	Origin  string    `json:"origin"`
	Browser string    `json:"browser"`
	Added   time.Time `json:"added"`
	Seen    time.Time `json:"seen,omitempty"`
}

type pairAsk struct {
	ID, Origin, Browser, Version string
	Made                         time.Time
	State                        string
	Pair                         *extPair
}

type extLinkState struct {
	loaded                       bool
	pairs                        []*extPair
	asks                         map[string]*pairAsk
	nonces                       map[string]time.Time
	deniedAt                     time.Time
	via, version, minApp, origin string
	seen, oldSeen, pairSeen      time.Time
	waiting                      int
	announced                    map[string]bool
}

func (l *extLinkState) init() {
	l.asks = map[string]*pairAsk{}
	l.nonces = map[string]time.Time{}
	l.announced = map[string]bool{}
}

func extOrigin(o string) bool {
	return strings.HasPrefix(o, "chrome-extension://") ||
		strings.HasPrefix(o, "moz-extension://") ||
		strings.HasPrefix(o, "extension://") ||
		strings.HasPrefix(o, "safari-web-extension://")
}

func (s *Server) extRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	o := r.Header.Get("Origin")
	if extOrigin(o) {
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		w.Header().Set("Access-Control-Expose-Headers", "X-Zipline-Version, X-Zipline-Min-Ext")
		w.Header().Set("Vary", "Origin")
		w.Header().Set("X-Zipline-Version", engine.AppVersion)
		w.Header().Set("X-Zipline-Min-Ext", minExtVersion)
	}
	w.WriteHeader(http.StatusNoContent)
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) pairFile() string {
	if s.m == nil || s.m.DataDir() == "" {
		return ""
	}
	return filepath.Join(s.m.DataDir(), "extpair.json")
}

func (s *Server) pairsLocked() []*extPair {
	l := &s.sec.link
	if !l.loaded {
		l.loaded = true
		if p := s.pairFile(); p != "" {
			if b, err := os.ReadFile(p); err == nil {
				var list []*extPair
				if json.Unmarshal(b, &list) == nil {
					for _, x := range list {
						if x != nil && x.ID != "" {
							if x.Key = s.m.RevealSecret(x.Key); x.Key != "" {
								l.pairs = append(l.pairs, x)
							}
						}
					}
				}
			}
		}
	}
	return l.pairs
}

func (s *Server) savePairsLocked() {
	p := s.pairFile()
	if p == "" {
		return
	}
	out := make([]extPair, 0, len(s.sec.link.pairs))
	for _, x := range s.sec.link.pairs {
		c := *x
		c.Key = s.m.SealSecret(c.Key)
		out = append(out, c)
	}
	b, _ := json.MarshalIndent(out, "", " ")
	os.Remove(p + ".tmp")
	if os.WriteFile(p+".tmp", b, 0o600) == nil {
		os.Rename(p+".tmp", p)
	}
}

func extSig(key, method, uri, ts, nonce string, body []byte) string {
	bh := sha256.Sum256(body)
	mac := hmac.New(sha256.New, []byte(key))
	io.WriteString(mac, method+"\n"+uri+"\n"+ts+"\n"+nonce+"\n"+hex.EncodeToString(bh[:]))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) extGate(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	o := r.Header.Get("Origin")
	if o != "" && !extOrigin(o) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return nil, false
	}
	h := w.Header()
	if o != "" {
		h.Set("Access-Control-Allow-Origin", o)
		h.Set("Access-Control-Allow-Headers", "Content-Type, X-Zipline-Pair, X-Zipline-Time, X-Zipline-Nonce, X-Zipline-Sig, X-Zipline-Ext-Version, X-Zipline-Min-App")
		h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		h.Set("Access-Control-Expose-Headers", "X-Zipline-Version, X-Zipline-Min-Ext, X-Zipline-Proof")
		h.Set("Vary", "Origin")
	}
	h.Set("X-Zipline-Version", engine.AppVersion)
	h.Set("X-Zipline-Min-Ext", minExtVersion)
	if r.Method == http.MethodOptions {
		return nil, false
	}
	nonce := r.Header.Get("X-Zipline-Nonce")
	kind, key, ok := s.extAuth(w, r)
	if !ok {
		return nil, false
	}
	if kind == "" {
		if nonce != "" && s.token != "" {
			h.Set("X-Zipline-Proof", engine.LinkProof(s.token, nonce))
		}
		s.noteUnlinked(r)
		if r.URL.Path == "/api/ext/ping" {
			writeJSON(w, map[string]any{"app": "zipline", "version": engine.AppVersion, "minExt": minExtVersion, "pair": true})
			return nil, false
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "not paired", "pair": true})
		return nil, false
	}
	if nonce != "" {
		h.Set("X-Zipline-Proof", engine.LinkProof(key, nonce))
	}
	s.noteLinked(r, kind)
	return withAuth(r, kind), true
}

func (s *Server) extAuth(w http.ResponseWriter, r *http.Request) (kind, key string, ok bool) {
	if t := r.Header.Get("X-Token"); t != "" && s.token != "" && hmac.Equal([]byte(t), []byte(s.token)) {
		return authSecret, s.token, true
	}
	id := r.Header.Get("X-Zipline-Pair")
	if id == "" {
		return "", "", true
	}
	bad := func() (string, string, bool) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "not paired", "pair": true})
		return "", "", false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
	if err != nil {
		return bad()
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	ts, nonce, sig := r.Header.Get("X-Zipline-Time"), r.Header.Get("X-Zipline-Nonce"), r.Header.Get("X-Zipline-Sig")
	ms, err := strconv.ParseInt(ts, 10, 64)
	sec := s.security()
	sec.mu.Lock()
	defer sec.mu.Unlock()
	now := sec.now()
	if err != nil || len(nonce) < 16 || len(nonce) > 64 {
		return bad()
	}
	if d := now.Sub(time.UnixMilli(ms)); d > 90*time.Second || d < -90*time.Second {
		return bad()
	}
	var p *extPair
	for _, x := range s.pairsLocked() {
		if x.ID == id {
			p = x
		}
	}
	if p == nil || !hmac.Equal([]byte(strings.ToLower(sig)), []byte(extSig(p.Key, r.Method, r.URL.RequestURI(), ts, nonce, body))) {
		return bad()
	}
	l := &sec.link
	for n, t := range l.nonces {
		if now.Sub(t) > 3*time.Minute {
			delete(l.nonces, n)
		}
	}
	if _, used := l.nonces[nonce]; used {
		return bad()
	}
	l.nonces[nonce] = now
	p.Seen = now
	return authPaired, p.Key, true
}

func (s *Server) noteLinked(r *http.Request, kind string) {
	native := r.Header.Get("X-Zipline-Via") == "native"
	if kind != authPaired && !native {
		return
	}
	sec := s.security()
	sec.mu.Lock()
	defer sec.mu.Unlock()
	l := &sec.link
	l.via, l.seen = "http", sec.now()
	l.origin = r.Header.Get("Origin")
	if native {
		l.via, l.origin = "native", r.Header.Get("X-Zipline-Ext-Origin")
	}
	l.version, l.minApp = clip(r.Header.Get("X-Zipline-Ext-Version"), 20), clip(r.Header.Get("X-Zipline-Min-App"), 20)
}

func (s *Server) noteUnlinked(r *http.Request) {
	if !extOrigin(r.Header.Get("Origin")) {
		return
	}
	sec := s.security()
	sec.mu.Lock()
	defer sec.mu.Unlock()
	if v := r.Header.Get("X-Zipline-Ext-Version"); v == "" {
		sec.link.oldSeen = sec.now()
	} else {
		sec.link.pairSeen = sec.now()
		sec.link.version, sec.link.minApp = clip(v, 20), clip(r.Header.Get("X-Zipline-Min-App"), 20)
	}
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (s *Server) extPairGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		o := r.Header.Get("Origin")
		if !extOrigin(o) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Zipline-Ext-Version, X-Zipline-Min-App")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Expose-Headers", "X-Zipline-Version, X-Zipline-Min-Ext")
		w.Header().Set("Vary", "Origin")
		w.Header().Set("X-Zipline-Version", engine.AppVersion)
		w.Header().Set("X-Zipline-Min-Ext", minExtVersion)
		if r.Method == http.MethodOptions {
			return
		}
		h(w, r)
	}
}

func (s *Server) extPair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      string `json:"id"`
		Version string `json:"version"`
		Browser string `json:"browser"`
	}
	if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	origin := r.Header.Get("Origin")
	sec := s.security()
	sec.mu.Lock()
	l := &sec.link
	now := sec.now()
	for id, a := range l.asks {
		if now.Sub(a.Made) > pairAskLife {
			delete(l.asks, id)
		}
	}
	if req.ID != "" {
		a := l.asks[req.ID]
		res := map[string]any{"state": "expired"}
		if a != nil && a.Origin == origin {
			res["state"] = a.State
			switch a.State {
			case "allowed":
				res["pair"], res["key"] = a.Pair.ID, a.Pair.Key
				delete(l.asks, req.ID)
			case "denied":
				delete(l.asks, req.ID)
			}
		}
		sec.mu.Unlock()
		writeJSON(w, res)
		return
	}
	if now.Sub(l.deniedAt) < 30*time.Second {
		sec.mu.Unlock()
		writeJSON(w, map[string]any{"state": "denied"})
		return
	}
	for _, a := range l.asks {
		if a.State == "pending" {
			sec.mu.Unlock()
			writeJSON(w, map[string]any{"state": "busy"})
			return
		}
	}
	a := &pairAsk{ID: randHex(16), Origin: origin, Browser: clip(req.Browser, 60), Version: clip(req.Version, 20), Made: now, State: "pending"}
	l.asks[a.ID] = a
	sec.mu.Unlock()
	if s.m != nil {
		s.m.ExtAddPrompt(engine.Prompt{Kind: "pair", JobID: a.ID, URL: origin, Title: a.Browser, Name: a.Version, Source: "browser"})
		go s.m.BringToFront()
	}
	writeJSON(w, map[string]any{"id": a.ID, "state": "pending"})
}

// AnswerPairing allows or denies a browser extension HTTP pairing request from the native UI.
func (s *Server) AnswerPairing(id string, allow bool) {
	sec := s.security()
	sec.mu.Lock()
	defer sec.mu.Unlock()
	l := &sec.link
	pairs := s.pairsLocked()
	a := l.asks[id]
	if a == nil || a.State != "pending" || sec.now().Sub(a.Made) > pairAskLife {
		return
	}
	if allow {
		a.State = "allowed"
		a.Pair = &extPair{ID: randHex(8), Key: randHex(32), Origin: a.Origin, Browser: a.Browser, Added: sec.now()}
		l.pairs = append(pairs, a.Pair)
		s.savePairsLocked()
	} else {
		a.State, l.deniedAt = "denied", sec.now()
	}
}

// LinkStatus returns a short human-readable status string of the browser extension connection.
func (s *Server) LinkStatus() string {
	sec := s.security()
	sec.mu.Lock()
	defer sec.mu.Unlock()
	l := &sec.link
	now := sec.now()
	recent := func(t time.Time) bool { return !t.IsZero() && now.Sub(t) < extRecent }
	switch {
	case l.waiting > 0 || l.via == "native" && recent(l.seen):
		return "Connected (native host)"
	case l.via == "http" && recent(l.seen):
		return "Connected (HTTP paired)"
	case recent(l.oldSeen):
		return "Outdated extension"
	case recent(l.pairSeen):
		return "Not paired"
	default:
		return "Not connected"
	}
}

var wakeHub = struct {
	sync.Mutex
	ch  chan struct{}
	gen int64
}{ch: make(chan struct{})}

func wakeExtension() {
	wakeHub.Lock()
	close(wakeHub.ch)
	wakeHub.ch = make(chan struct{})
	wakeHub.gen++
	wakeHub.Unlock()
}

func wakeState() (<-chan struct{}, int64) {
	wakeHub.Lock()
	defer wakeHub.Unlock()
	return wakeHub.ch, wakeHub.gen
}

func (s *Server) notePending() {
	now := s.m.PendingExtIDs()
	sec := s.security()
	sec.mu.Lock()
	l := &sec.link
	fresh := false
	for k := range now {
		if !l.announced[k] {
			fresh = true
		}
	}
	l.announced = now
	sec.mu.Unlock()
	if fresh {
		wakeExtension()
	}
}

func (s *Server) extWait(w http.ResponseWriter, r *http.Request) {
	t, _ := strconv.Atoi(r.URL.Query().Get("t"))
	if t <= 0 || t > 55 {
		t = 25
	}
	since, err := strconv.ParseInt(r.URL.Query().Get("gen"), 10, 64)
	if err != nil {
		since = -1
	}
	if r.Header.Get("X-Zipline-Via") == "native" {
		sec := s.security()
		sec.mu.Lock()
		sec.link.waiting++
		sec.mu.Unlock()
		defer func() {
			sec.mu.Lock()
			sec.link.waiting--
			sec.link.seen = sec.now()
			sec.mu.Unlock()
		}()
	}
	ch, gen := wakeState()
	if since >= 0 && since != gen {
		writeJSON(w, map[string]any{"wake": true, "gen": gen})
		return
	}
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	end := time.NewTimer(time.Duration(t) * time.Second)
	defer end.Stop()
	for {
		select {
		case <-ch:
			_, gen = wakeState()
			writeJSON(w, map[string]any{"wake": true, "gen": gen})
			return
		case <-tick.C:
			s.notePending()
		case <-end.C:
			writeJSON(w, map[string]any{"wake": false, "gen": gen})
			return
		case <-r.Context().Done():
			return
		}
	}
}
