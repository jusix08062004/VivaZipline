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
	"vivazipline/internal/qr"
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
	ID          string              `json:"id"`
	URL         string              `json:"url"`
	Name        string              `json:"name"`
	Dir         string              `json:"dir"`
	Category    string              `json:"category"`
	Size        int64               `json:"size"`
	Done        int64               `json:"done"`
	Speed       float64             `json:"speed"`
	ProgressPct float64             `json:"progressPct"`
	ETASeconds  int64               `json:"etaSeconds"`
	Status      string              `json:"status"`
	Error       string              `json:"error,omitempty"`
	Resumable   bool                `json:"resumable"`
	Workers     int32               `json:"workers"`
	Conns       int                 `json:"conns"`
	Kind        string              `json:"kind,omitempty"`
	Queue       string              `json:"queue,omitempty"`
	Added       int64               `json:"added"`
	Torrent     *engine.TorrentView `json:"torrent,omitempty"`
}

type SnapshotPayload struct {
	Version      string             `json:"version"`
	TotalSpeed   float64            `json:"totalSpeed"`
	SpeedHistory []float32          `json:"speedHistory,omitempty"`
	Downloads    []DownloadItem     `json:"downloads"`
	Queues       []engine.QView     `json:"queues,omitempty"`
	Profile      engine.ProfileView `json:"profile,omitempty"`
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
		Profile:      snap.Profile,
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
			Queue:       dl.Queue,
			Added:       dl.Added.UnixMilli(),
			Torrent:     dl.Torrent,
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
		tv, _ := m.TorrentDetail(id)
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
			Queue:       dl.Queue,
			Added:       dl.Added.UnixMilli(),
			Torrent:     tv,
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
	URL       string                   `json:"url"`
	Name      string                   `json:"name"`
	Dir       string                   `json:"dir"`
	Category  string                   `json:"category"`
	Size      int64                    `json:"size"`
	Resumable bool                     `json:"resumable"`
	Kind      string                   `json:"kind,omitempty"`
	Mime      string                   `json:"mime,omitempty"`
	IsTorrent bool                     `json:"isTorrent"`
	Variants  []engine.ProbeVariant    `json:"variants,omitempty"`
	Torrent   *engine.TorrentProbeInfo `json:"torrent,omitempty"`
	Cloud     *engine.CloudFolderProbe `json:"cloud,omitempty"`
	Error     string                   `json:"error,omitempty"`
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
		Torrent:   pr.Torrent,
		Cloud:     pr.Cloud,
		Error:     pr.Error,
	})
}

// ProbeTorrentFileJSON parses a local .torrent file and returns metadata and file list as JSON.
func ProbeTorrentFileJSON(filePath string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(engine.TorrentProbeInfo{Error: "engine not initialized"})
	}
	info, err := m.OpenTorrentFileInfo(strings.TrimSpace(filePath))
	if err != nil {
		return marshalJSON(engine.TorrentProbeInfo{Error: err.Error()})
	}
	if info == nil {
		return marshalJSON(engine.TorrentProbeInfo{Error: "invalid torrent file"})
	}
	return marshalJSON(info)
}

type AddRequest struct {
	URL           string            `json:"url"`
	TorrentPath   string            `json:"torrentPath,omitempty"`
	Name          string            `json:"name,omitempty"`
	Dir           string            `json:"dir,omitempty"`
	QueueID       string            `json:"queueId,omitempty"`
	Conns         int               `json:"conns,omitempty"`
	Variant       int               `json:"variant,omitempty"`
	Start         bool              `json:"start"`
	Headers       map[string]string `json:"headers,omitempty"`
	Select        []int             `json:"select,omitempty"`
	Seq           bool              `json:"seq,omitempty"`
	Ends          bool              `json:"ends,omitempty"`
	IsCloudFolder bool              `json:"isCloudFolder,omitempty"`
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
		if info, err := m.OpenTorrentFileInfo(p); err == nil && info != nil {
			if info.Error != "" {
				return marshalJSON(AddResult{Error: info.Error})
			}
			var skip []bool
			if len(req.Select) > 0 && info.FileCount > 0 {
				skip = make([]bool, info.FileCount)
				for i := range skip {
					skip[i] = true
				}
				for _, idx := range req.Select {
					if idx >= 0 && idx < len(skip) {
						skip[idx] = false
					}
				}
			}
			d, err := m.AddTorrent(engine.TorrentAdd{
				Hash:  info.Hash,
				Dir:   req.Dir,
				Skip:  skip,
				Start: req.Start,
				Seq:   req.Seq,
				Ends:  req.Ends,
			})
			if err != nil {
				return marshalJSON(AddResult{Error: err.Error()})
			}
			return marshalJSON(AddResult{OK: true, ID: d.ID})
		} else if req.TorrentPath != "" {
			if err != nil {
				return marshalJSON(AddResult{Error: err.Error()})
			}
			return marshalJSON(AddResult{Error: "failed to parse torrent file"})
		}
	}

	if req.URL == "" {
		return marshalJSON(AddResult{Error: "URL is empty"})
	}
	if req.IsCloudFolder {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		dls, err := m.AddCloudFolderSelection(ctx, req.URL, engine.AddReq{
			URL:     req.URL,
			Name:    req.Name,
			Dir:     req.Dir,
			QueueID: req.QueueID,
			Start:   req.Start,
			Headers: req.Headers,
		}, req.Select)
		if err != nil {
			return marshalJSON(AddResult{Error: err.Error()})
		}
		firstID := ""
		if len(dls) > 0 && dls[0] != nil {
			firstID = dls[0].ID
		}
		return marshalJSON(AddResult{OK: true, ID: firstID})
	}
	low := strings.ToLower(req.URL)
	if strings.HasPrefix(low, "magnet:") {
		d, err := m.AddTorrent(engine.TorrentAdd{
			Magnet: req.URL,
			Dir:    req.Dir,
			Start:  req.Start,
			Seq:    req.Seq,
			Ends:   req.Ends,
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
			Seq:   req.Seq,
			Ends:  req.Ends,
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
		QueueID: req.QueueID,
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

type TorrentOptionsRequest struct {
	Select []int `json:"select,omitempty"`
	Seq    *bool `json:"seq,omitempty"`
	Ends   *bool `json:"ends,omitempty"`
}

// SetTorrentOptionsJSON updates file selection or sequential/first-last priority options on a torrent download.
func SetTorrentOptionsJSON(id, reqJSON string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(AddResult{Error: "engine not initialized"})
	}
	id = strings.TrimSpace(id)
	var req TorrentOptionsRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		return marshalJSON(AddResult{Error: "invalid request json: " + err.Error()})
	}
	if req.Select != nil {
		tv, err := m.TorrentDetail(id)
		if err != nil {
			return marshalJSON(AddResult{Error: err.Error()})
		}
		total := max(tv.Count, len(tv.Files))
		for _, f := range tv.Files {
			if f.Index+1 > total {
				total = f.Index + 1
			}
		}
		if total > 0 {
			skip := make([]bool, total)
			for i := range skip {
				skip[i] = true
			}
			for _, idx := range req.Select {
				if idx >= 0 && idx < len(skip) {
					skip[idx] = false
				}
			}
			if err := m.SetTorrentFiles(id, skip); err != nil {
				return marshalJSON(AddResult{Error: err.Error()})
			}
		}
	}
	if req.Seq != nil || req.Ends != nil {
		if err := m.SetTorrentPick(id, nil, req.Seq, req.Ends); err != nil {
			return marshalJSON(AddResult{Error: err.Error()})
		}
	}
	return marshalJSON(AddResult{OK: true, ID: id})
}

// RecheckTorrent verifies downloaded torrent pieces on disk.
func RecheckTorrent(id string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		go m.CheckTorrents([]string{strings.TrimSpace(id)})
	}
}

type MobileSettings struct {
	DownloadDir     string  `json:"downloadDir"`
	CategoryFolders bool    `json:"categoryFolders"`
	UnpackOn        bool    `json:"unpackOn"`
	Conns           int     `json:"conns"`
	MaxActive       int     `json:"maxActive"`
	SpeedLimitOn    bool    `json:"speedLimitOn"`
	SpeedLimitKB    int     `json:"speedLimitKB"`
	Theme           string  `json:"theme"`
	Lang            string  `json:"lang"`
	AutoCheck       bool    `json:"autoCheck"`
	TorMaxPeers     int     `json:"torMaxPeers"`
	TorUpKB         int     `json:"torUpKB"`
	TorStopRatio    float64 `json:"torStopRatio"`
	TorNoDHT        bool    `json:"torNoDHT"`
}

func SettingsJSON() string {
	m := currentManager()
	if m == nil {
		return marshalJSON(MobileSettings{Conns: 16, MaxActive: 6, SpeedLimitKB: 1024, Theme: "light", Lang: "ru", AutoCheck: true, TorMaxPeers: 60})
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
		DownloadDir:     st.DownloadDir,
		CategoryFolders: st.CategoryFolders,
		UnpackOn:        st.Unpack.On,
		Conns:           st.Conns,
		MaxActive:       st.MaxActive,
		SpeedLimitOn:    st.SpeedLimitOn,
		SpeedLimitKB:    st.SpeedLimitKB,
		Theme:           theme,
		Lang:            lang,
		AutoCheck:       st.Updates.Check != "off",
		TorMaxPeers:     st.Torrent.MaxPeers,
		TorUpKB:         st.Torrent.UpKB,
		TorStopRatio:    st.Torrent.SeedRatio,
		TorNoDHT:        st.Torrent.NoDHT,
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
	st.CategoryFolders = in.CategoryFolders
	st.Unpack.On = in.UnpackOn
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
	if in.TorMaxPeers > 0 {
		st.Torrent.MaxPeers = min(max(in.TorMaxPeers, 5), 500)
	}
	if in.TorUpKB >= 0 {
		st.Torrent.UpKB = in.TorUpKB
	}
	if in.TorStopRatio >= 0 {
		st.Torrent.SeedRatio = in.TorStopRatio
	}
	st.Torrent.NoDHT = in.TorNoDHT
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

// ReplaceURLJSON updates the source URL of an interrupted HTTP download.
func ReplaceURLJSON(id, newURL string) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(AddResult{Error: "engine not initialized"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := m.ReplaceDownloadURL(ctx, strings.TrimSpace(id), strings.TrimSpace(newURL)); err != nil {
		return marshalJSON(AddResult{Error: err.Error()})
	}
	return marshalJSON(AddResult{OK: true, ID: strings.TrimSpace(id)})
}

// Redownload restarts a download from scratch.
func Redownload(id string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		id = strings.TrimSpace(id)
		m.Redownload([]string{id})
		m.Start([]string{id})
	}
}

// ClearCompleted clears finished downloads and returns the count removed.
func ClearCompleted() int {
	if m := currentManager(); m != nil {
		return m.ClearCompleted()
	}
	return 0
}

// ClearHistory removes all download history (and optionally files) and returns count removed.
func ClearHistory(withFiles bool) int {
	if m := currentManager(); m != nil {
		return m.ClearHistory(withFiles)
	}
	return 0
}

// ToggleTorrentShareJSON stops or resumes seeding on a completed torrent.
func ToggleTorrentShareJSON(id string, stop bool) string {
	m := currentManager()
	if m == nil {
		return marshalJSON(AddResult{Error: "engine not initialized"})
	}
	id = strings.TrimSpace(id)
	if stop {
		m.StopSharing(id)
	} else if err := m.ShareAgain(id); err != nil {
		return marshalJSON(AddResult{Error: err.Error()})
	}
	return marshalJSON(AddResult{OK: true, ID: id})
}

// UnpackNow extracts completed archives in the background.
func UnpackNow(id string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		m.UnpackNow([]string{strings.TrimSpace(id)})
	}
}

// SetQueue assigns a download to a queue.
func SetQueue(id, qid string) {
	if m := currentManager(); m != nil && strings.TrimSpace(id) != "" {
		m.SetQueue([]string{strings.TrimSpace(id)}, strings.TrimSpace(qid))
	}
}

// StartQueue starts a queue immediately.
func StartQueue(qid string) {
	if m := currentManager(); m != nil && strings.TrimSpace(qid) != "" {
		m.StartQueue(strings.TrimSpace(qid), false)
	}
}

// StopQueue stops a running queue.
func StopQueue(qid string) {
	if m := currentManager(); m != nil && strings.TrimSpace(qid) != "" {
		m.StopQueue(strings.TrimSpace(qid))
	}
}

// EncodeQRJSON generates a QR code boolean matrix for a URL or magnet string.
func EncodeQRJSON(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return `{"ok":false,"error":"empty"}`
	}
	code, err := qr.Encode(text)
	if err != nil {
		return marshalJSON(map[string]any{"ok": false, "error": err.Error()})
	}
	rows := make([]string, code.Size)
	for y := 0; y < code.Size; y++ {
		var sb strings.Builder
		sb.Grow(code.Size)
		for x := 0; x < code.Size; x++ {
			if code.Dark(x, y) {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		rows[y] = sb.String()
	}
	return marshalJSON(map[string]any{"ok": true, "size": code.Size, "rows": rows})
}

func marshalJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"json marshal failed"}`
	}
	return string(b)
}
