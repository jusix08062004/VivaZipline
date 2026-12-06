package core

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"vivazipline/internal/engine"
)

var (
	mu  sync.Mutex
	mgr *engine.Manager
)

// Init initializes or returns the singleton VivaZipline download manager for mobile platforms.
func Init(dataDir, defaultDownloadDir string) error {
	mu.Lock()
	defer mu.Unlock()

	if mgr != nil {
		return nil
	}
	dataDir = strings.TrimSpace(dataDir)
	if dataDir == "" {
		return errors.New("dataDir is required")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	if defaultDownloadDir = strings.TrimSpace(defaultDownloadDir); defaultDownloadDir != "" {
		_ = os.MkdirAll(defaultDownloadDir, 0o755)
	}

	_, settingsErr := os.Stat(filepath.Join(dataDir, "settings.json"))
	m := engine.NewManager(dataDir)
	st := m.SettingsSnapshot()
	if defaultDownloadDir != "" {
		cur := strings.TrimSpace(st.DownloadDir)
		if os.IsNotExist(settingsErr) || cur == "" || cur == "/Downloads" || !dirWritableBestEffort(cur) {
			st.DownloadDir = defaultDownloadDir
			_ = m.ApplySettings(st)
		}
	}
	m.StartBackgroundLoops()
	mgr = m
	return nil
}

func dirWritableBestEffort(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".vz-check-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func currentManager() *engine.Manager {
	mu.Lock()
	defer mu.Unlock()
	return mgr
}

// Shutdown pauses active downloads, flushes state, and closes the manager.
func Shutdown() {
	mu.Lock()
	m := mgr
	mgr = nil
	mu.Unlock()
	if m != nil {
		m.Shutdown()
	}
}

type DownloadItem struct {
	ID          string  `json:"id"`
	URL         string  `json:"url"`
	Name        string  `json:"name"`
	Dir         string  `json:"dir"`
	Category    string  `json:"category"`
	Size        int64   `json:"size"`
	Done        int64   `json:"done"`
	Speed       float64 `json:"speed"`
	ProgressPct float64 `json:"progressPct"`
	ETASeconds  int64   `json:"etaSeconds"`
	Status      string  `json:"status"`
	Error       string  `json:"error,omitempty"`
	Resumable   bool    `json:"resumable"`
	Workers     int32   `json:"workers"`
	Conns       int     `json:"conns"`
	Kind        string  `json:"kind,omitempty"`
	Added       int64   `json:"added"`
}

type SnapshotPayload struct {
	Version      string             `json:"version"`
	TotalSpeed   float64            `json:"totalSpeed"`
	SpeedHistory []float32          `json:"speedHistory,omitempty"`
	Downloads    []DownloadItem     `json:"downloads"`
	Queues       []engine.QView     `json:"queues,omitempty"`
	Update       *engine.UpdateView `json:"update,omitempty"`
	ActiveCount  int                `json:"activeCount"`
	DoneCount    int                `json:"doneCount"`
}

func computeProgressAndETA(dl engine.DLView) (pct float64, etaSec int64) {
	if dl.Size > 0 {
		pct = float64(dl.Done) * 100.0 / float64(dl.Size)
		if pct < 0 {
			pct = 0
		} else if pct > 100 {
			pct = 100
		}
		if dl.Status == engine.StDownloading && dl.Speed > 1 {
			rem := float64(dl.Size - dl.Done)
			if rem > 0 {
				etaSec = int64(math.Round(rem / dl.Speed))
			}
		}
	} else if dl.Kind == "hls" && dl.Parts > 0 {
		pct = dl.Prog * 100.0
		if pct < 0 {
			pct = 0
		} else if pct > 100 {
			pct = 100
		}
	} else if dl.Status == engine.StCompleted {
		pct = 100
	}
	return pct, etaSec
}

// SnapshotJSON returns the current download list, speed telemetry, and update state as JSON.
func SnapshotJSON() string {
	m := currentManager()
	if m == nil {
		return marshalJSON(SnapshotPayload{Version: engine.AppVersion, Downloads: []DownloadItem{}})
	}
	snap := m.Snapshot(nil)
	engine.RecordSpeedSamples(snap)

	out := SnapshotPayload{
		Version:      engine.AppVersion,
		TotalSpeed:   snap.TotalSpeed,
		SpeedHistory: engine.SpeedHistory(""),
		Downloads:    make([]DownloadItem, 0, len(snap.Downloads)),
		Queues:       snap.Queues,
		Update:       snap.Update,
	}
	for _, dl := range snap.Downloads {
		pct, eta := computeProgressAndETA(dl)
		if dl.Status == engine.StDownloading || dl.Status == engine.StConnecting {
			out.ActiveCount++
		} else if dl.Status == engine.StCompleted {
			out.DoneCount++
		}
		out.Downloads = append(out.Downloads, DownloadItem{
			ID:          dl.ID,
			URL:         dl.URL,
			Name:        dl.Name,
			Dir:         dl.Dir,
			Category:    dl.Category,
			Size:        dl.Size,
			Done:        dl.Done,
			Speed:       dl.Speed,
			ProgressPct: pct,
			ETASeconds:  eta,
			Status:      dl.Status,
			Error:       dl.Error,
			Resumable:   dl.Resumable,
			Workers:     dl.Workers,
			Conns:       dl.Conns,
			Kind:        dl.Kind,
			Added:       dl.Added.UnixMilli(),
		})
	}
	return marshalJSON(out)
}

type SegmentItem struct {
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Pos   int64  `json:"pos"`
	State string `json:"state"`
}

type DetailPayload struct {
	OK           bool                  `json:"ok"`
	Error        string                `json:"error,omitempty"`
	Item         *DownloadItem         `json:"item,omitempty"`
	Segments     []SegmentItem         `json:"segments,omitempty"`
	Logs         []engine.ConnLogEntry `json:"logs,omitempty"`
	SpeedHistory []float32             `json:"speedHistory,omitempty"`
}

// DetailJSON returns segment progress, speed history, and connection logs for download id.
func DetailJSON(id string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(DetailPayload{Error: "engine not initialized"})
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return marshalJSON(DetailPayload{Error: "id is empty"})
	}
	snap := m.Snapshot(map[string]bool{id: true})
	for _, dl := range snap.Downloads {
		if dl.ID != id {
			continue
		}
		pct, eta := computeProgressAndETA(dl)
		item := DownloadItem{
			ID:          dl.ID,
			URL:         dl.URL,
			Name:        dl.Name,
			Dir:         dl.Dir,
			Category:    dl.Category,
			Size:        dl.Size,
			Done:        dl.Done,
			Speed:       dl.Speed,
			ProgressPct: pct,
			ETASeconds:  eta,
			Status:      dl.Status,
			Error:       dl.Error,
			Resumable:   dl.Resumable,
			Workers:     dl.Workers,
			Conns:       dl.Conns,
			Kind:        dl.Kind,
			Added:       dl.Added.UnixMilli(),
		}
		segs := make([]SegmentItem, 0, len(dl.Segs))
		for _, sg := range dl.Segs {
			st, _ := sg[0].(int64)
			en, _ := sg[1].(int64)
			ps, _ := sg[2].(int64)
			state, _ := sg[3].(string)
			segs = append(segs, SegmentItem{Start: st, End: en, Pos: ps, State: state})
		}
		return marshalJSON(DetailPayload{
			OK:           true,
			Item:         &item,
			Segments:     segs,
			Logs:         engine.ConnLogs(id),
			SpeedHistory: engine.SpeedHistory(id),
		})
	}
	return marshalJSON(DetailPayload{Error: "download not found"})
}

type ProbePayload struct {
	URL       string                `json:"url"`
	Name      string                `json:"name"`
	Dir       string                `json:"dir"`
	Category  string                `json:"category"`
	Size      int64                 `json:"size"`
	Resumable bool                  `json:"resumable"`
	Kind      string                `json:"kind,omitempty"`
	Mime      string                `json:"mime,omitempty"`
	IsTorrent bool                  `json:"isTorrent"`
	Variants  []engine.ProbeVariant `json:"variants,omitempty"`
	Error     string                `json:"error,omitempty"`
}

// ProbeJSON inspects a URL, magnet link, or torrent reference and returns metadata/variants as JSON.
func ProbeJSON(rawURL string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(ProbePayload{Error: "engine not initialized"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pr := m.ProbeURL(ctx, rawURL, "", nil)
	if pr == nil {
		return marshalJSON(ProbePayload{URL: rawURL, Error: "probe failed"})
	}
	return marshalJSON(ProbePayload{
		URL:       pr.URL,
		Name:      pr.Name,
		Dir:       pr.Dir,
		Category:  pr.Category,
		Size:      pr.Size,
		Resumable: pr.Resumable,
		Kind:      pr.Kind,
		Mime:      pr.Mime,
		IsTorrent: pr.IsTorrent,
		Variants:  pr.Variants,
		Error:     pr.Error,
	})
}

type AddRequest struct {
	URL         string            `json:"url"`
	TorrentPath string            `json:"torrentPath,omitempty"`
	Name        string            `json:"name,omitempty"`
	Dir         string            `json:"dir,omitempty"`
	Conns       int               `json:"conns,omitempty"`
	Variant     int               `json:"variant,omitempty"`
	Start       bool              `json:"start"`
	Headers     map[string]string `json:"headers,omitempty"`
}

type AddResult struct {
	OK    bool   `json:"ok"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

// AddDownloadJSON creates (and optionally starts) a download from JSON AddRequest.
func AddDownloadJSON(reqJSON string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(AddResult{Error: "engine not initialized"})
	}
	var req AddRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		return marshalJSON(AddResult{Error: "invalid request json: " + err.Error()})
	}
	req.URL = strings.TrimSpace(req.URL)
	req.TorrentPath = strings.TrimSpace(req.TorrentPath)
	req.Name = strings.TrimSpace(req.Name)
	req.Dir = strings.TrimSpace(req.Dir)
	if req.Dir == "" {
		req.Dir = m.SettingsSnapshot().DownloadDir
	}

	if req.TorrentPath != "" || strings.HasSuffix(strings.ToLower(req.URL), ".torrent") {
		p := req.TorrentPath
		if p == "" {
			p = req.URL
		}
		if info, err := m.OpenTorrentFile(p); err == nil {
			hash, _ := info["hash"].(string)
			d, err := m.AddTorrent(engine.TorrentAdd{
				Hash:  hash,
				Dir:   req.Dir,
				Start: req.Start,
			})
			if err != nil {
				return marshalJSON(AddResult{Error: err.Error()})
			}
			return marshalJSON(AddResult{OK: true, ID: d.ID})
		} else if req.TorrentPath != "" {
			return marshalJSON(AddResult{Error: err.Error()})
		}
	}

	if req.URL == "" {
		return marshalJSON(AddResult{Error: "URL is empty"})
	}
	low := strings.ToLower(req.URL)
	if strings.HasPrefix(low, "magnet:") {
		d, err := m.AddTorrent(engine.TorrentAdd{
			Magnet: req.URL,
			Dir:    req.Dir,
			Start:  req.Start,
		})
		if err != nil {
			return marshalJSON(AddResult{Error: err.Error()})
		}
		return marshalJSON(AddResult{OK: true, ID: d.ID})
	}
	if strings.HasPrefix(low, "torrent:") {
		hash := strings.TrimPrefix(req.URL, "torrent:")
		d, err := m.AddTorrent(engine.TorrentAdd{
			Hash:  hash,
			Dir:   req.Dir,
			Start: req.Start,
		})
		if err != nil {
			return marshalJSON(AddResult{Error: err.Error()})
		}
		return marshalJSON(AddResult{OK: true, ID: d.ID})
	}

	conns := req.Conns
	if conns <= 0 {
		conns = m.SettingsSnapshot().Conns
	}
	if conns <= 0 {
		conns = 16
	}
	conns = min(max(conns, 1), 32)

	addReq := engine.AddReq{
		URL:     req.URL,
		Name:    req.Name,
		Dir:     req.Dir,
		Start:   req.Start,
		Variant: req.Variant,
		Headers: req.Headers,
	}
	if addReq.Dir != "" {
		addReq.Dir = filepath.Clean(addReq.Dir)
	}
	d := m.AddWithConns(addReq, conns)
	if d == nil {
		return marshalJSON(AddResult{Error: "could not create download"})
	}
	return marshalJSON(AddResult{OK: true, ID: d.ID})
}

func Start(id string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		m.Start([]string{id})
	}
}

func Pause(id string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		m.Pause([]string{id})
	}
}

func Delete(id string, withFile bool) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		m.Remove([]string{id}, withFile)
	}
}

func PauseAll() {
	if m := currentManager(); m != nil {
		m.PauseAll()
	}
}

func ResumeAll() {
	if m := currentManager(); m != nil {
		m.ResumeAll()
	}
}

type MobileSettings struct {
	DownloadDir  string `json:"downloadDir"`
	Conns        int    `json:"conns"`
	MaxActive    int    `json:"maxActive"`
	SpeedLimitOn bool   `json:"speedLimitOn"`
	SpeedLimitKB int    `json:"speedLimitKB"`
	Theme        string `json:"theme"`
	Lang         string `json:"lang"`
	AutoCheck    bool   `json:"autoCheck"`
}

func SettingsJSON() string {
	m := currentManager()
	if m == nil {
		return marshalJSON(MobileSettings{Conns: 16, MaxActive: 6, SpeedLimitKB: 1024, Theme: "light", Lang: "ru", AutoCheck: true})
	}
	st := m.SettingsSnapshot()
	theme := st.Theme
	if theme == "" {
		theme = "light"
	}
	lang := st.Lang
	if lang == "" {
		lang = "ru"
	}
	return marshalJSON(MobileSettings{
		DownloadDir:  st.DownloadDir,
		Conns:        st.Conns,
		MaxActive:    st.MaxActive,
		SpeedLimitOn: st.SpeedLimitOn,
		SpeedLimitKB: st.SpeedLimitKB,
		Theme:        theme,
		Lang:         lang,
		AutoCheck:    st.Updates.Check != "off",
	})
}

func UpdateSettingsJSON(reqJSON string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(AddResult{Error: "engine not initialized"})
	}
	var in MobileSettings
	if err := json.Unmarshal([]byte(reqJSON), &in); err != nil {
		return marshalJSON(AddResult{Error: "invalid settings json: " + err.Error()})
	}
	st := m.SettingsSnapshot()
	if strings.TrimSpace(in.DownloadDir) != "" {
		st.DownloadDir = strings.TrimSpace(in.DownloadDir)
		_ = os.MkdirAll(st.DownloadDir, 0o755)
	}
	if in.Conns > 0 {
		st.Conns = min(max(in.Conns, 1), 32)
	}
	if in.MaxActive > 0 {
		st.MaxActive = min(max(in.MaxActive, 1), 20)
	}
	st.SpeedLimitOn = in.SpeedLimitOn
	if in.SpeedLimitKB > 0 {
		st.SpeedLimitKB = in.SpeedLimitKB
	}
	if in.Theme != "" {
		st.Theme = in.Theme
	}
	if in.Lang != "" {
		st.Lang = in.Lang
	}
	if in.AutoCheck {
		st.Updates.Check = "on"
	} else {
		st.Updates.Check = "off"
	}
	if err := m.ApplySettings(st); err != nil {
		return marshalJSON(AddResult{Error: err.Error()})
	}
	return marshalJSON(AddResult{OK: true})
}

func CheckUpdateJSON() string {
	m := currentManager()
	if m == nil {
		return marshalJSON(engine.UpdateView{Current: engine.AppVersion, Error: "engine not initialized"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return marshalJSON(m.CheckUpdate(ctx))
}

func marshalJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"json marshal failed"}`
	}
	return string(b)
}
