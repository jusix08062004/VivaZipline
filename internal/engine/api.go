package engine

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SecretBackend delegates credential storage to the OS keyring/Credential Manager (via Viva).
type SecretBackend struct {
	Store  func(service, account string, secret []byte) error
	Load   func(service, account string) ([]byte, error)
	Delete func(service, account string) error
}

var (
	secretBackendMu sync.RWMutex
	secretBackend   SecretBackend
)

// SetSecretBackend registers Viva's OS secret storage functions for site and proxy credentials.
func SetSecretBackend(b SecretBackend) {
	secretBackendMu.Lock()
	secretBackend = b
	secretBackendMu.Unlock()
}

// StoreCredential saves a password in the OS secret store when available.
func StoreCredential(account, password string) error {
	secretBackendMu.RLock()
	b := secretBackend
	secretBackendMu.RUnlock()
	if password == "" {
		if b.Delete != nil {
			return b.Delete("vivazipline", account)
		}
		return nil
	}
	if b.Store == nil {
		return nil
	}
	return b.Store("vivazipline", account, []byte(password))
}

// LoadCredential retrieves a password from the OS secret store when available.
func LoadCredential(account string) (string, error) {
	secretBackendMu.RLock()
	b := secretBackend
	secretBackendMu.RUnlock()
	if b.Load == nil {
		return "", errors.New("secret store unavailable")
	}
	data, err := b.Load("vivazipline", account)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ProbeVariant describes a video/audio stream quality option returned by ProbeURL.
type ProbeVariant struct {
	Label      string
	Bandwidth  int
	Resolution string
	Codecs     string
	FrameRate  float64
	AudioKey   string
}

// ProbeResult summarizes probing a URL, magnet link, torrent file, or cloud folder.
type ProbeResult struct {
	URL         string
	Name        string
	Dir         string
	Category    string
	Size        int64
	Resumable   bool
	Kind        string // "", "hls", "torrent", "cloud_folder"
	Mime        string
	Format      string
	IsTorrent   bool
	TorrentHash string
	Torrent     *TorrentProbeInfo
	Cloud       *CloudFolderProbe
	Variants    []ProbeVariant
	Audios      []*streamTrack
	Error       string
}

// ProbeURL inspects a URL (or magnet/torrent ref) and returns suggested filename, folder, size,
// and HLS/DASH quality variants for the native Add Link dialog.
func (m *Manager) ProbeURL(ctx context.Context, rawURL, title string, headers map[string]string) *ProbeResult {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return &ProbeResult{Error: "URL is empty"}
	}
	if isMagnet(rawURL) || strings.HasPrefix(rawURL, "torrent:") {
		tinfo := m.ProbeTorrentInfo(rawURL)
		res := &ProbeResult{
			URL:       rawURL,
			Kind:      "torrent",
			IsTorrent: true,
			Category:  tinfo.Category,
			Torrent:   tinfo,
		}
		if tinfo.Error != "" {
			res.Error = tinfo.Error
			return res
		}
		res.Name = tinfo.Name
		res.TorrentHash = tinfo.Hash
		res.Size = tinfo.Size
		res.Dir = tinfo.Dir
		return res
	}

	d := &Download{URL: rawURL, Headers: headers}
	if looksLikeHLS(rawURL) {
		return m.probeHLSResult(ctx, d, title)
	}
	pr, err := probe(ctx, d, rawURL, 0, -1)
	if errors.Is(err, errCloudFolder) {
		cf, ferr := m.ProbeCloudFolder(ctx, rawURL)
		if ferr != nil {
			return &ProbeResult{URL: rawURL, Error: downloadErrText(ferr, rawURL)}
		}
		return &ProbeResult{
			URL:       rawURL,
			Name:      cf.Name,
			Dir:       cf.Dir,
			Category:  cf.Category,
			Size:      cf.Size,
			Resumable: true,
			Kind:      "cloud_folder",
			Mime:      cf.Service + " folder",
			Cloud:     cf,
		}
	}
	if err != nil {
		return &ProbeResult{URL: rawURL, Error: downloadErrText(err, rawURL)}
	}
	if looksLikeTorrent(pr.mime, pr.name, pr.size) {
		mi, terr := m.torrentFromBody(pr.body)
		pr.body.Close()
		if terr != nil {
			return &ProbeResult{URL: rawURL, Error: "invalid torrent: " + terr.Error()}
		}
		tinfo := m.buildTorrentProbeInfo(mi.InfoHash, mi.Name, mi, nil, len(mi.AllTrackers()))
		tinfo.URL = torrentRef(mi.InfoHash)
		return &ProbeResult{
			URL:         tinfo.URL,
			Name:        mi.Name,
			Dir:         tinfo.Dir,
			Category:    tinfo.Category,
			Size:        mi.Total,
			IsTorrent:   true,
			Kind:        "torrent",
			TorrentHash: tinfo.Hash,
			Torrent:     tinfo,
		}
	}
	pr.body.Close()
	if isHLSMime(pr.mime) {
		return m.probeHLSResult(ctx, d, title)
	}
	m.mu.Lock()
	cat := m.categoryFor(pr.name)
	dir := m.dirFor(cat)
	name := m.uniqueName(dir, pr.name, nil)
	m.mu.Unlock()
	return &ProbeResult{
		URL:       rawURL,
		Name:      name,
		Dir:       dir,
		Category:  cat,
		Size:      pr.size,
		Resumable: pr.resumable,
		Mime:      pr.mime,
	}
}

func (m *Manager) probeHLSResult(ctx context.Context, d *Download, title string) *ProbeResult {
	info, err := m.resolveHLS(ctx, d, d.URL, 0)
	if err != nil {
		return &ProbeResult{URL: d.URL, Kind: "hls", Error: downloadErrText(err, d.URL)}
	}
	m.mu.Lock()
	dir := m.dirFor("Video")
	name := m.uniqueName(dir, hlsName(d.URL, title, info.Ext), nil)
	m.mu.Unlock()
	res := &ProbeResult{
		URL:       d.URL,
		Name:      name,
		Dir:       dir,
		Category:  "Video",
		Size:      -1,
		Resumable: true,
		Kind:      "hls",
		Format:    info.Format,
		Mime:      "video stream (" + info.Format + ")",
		Audios:    info.Audios,
	}
	for _, v := range info.Variants {
		label := v.Resolution
		if label == "" {
			label = fmt.Sprintf("%d kbps", v.Bandwidth/1000)
		} else if v.Bandwidth > 0 {
			label = fmt.Sprintf("%s (%d kbps)", v.Resolution, v.Bandwidth/1000)
		}
		if v.FrameRate > 0 {
			label += fmt.Sprintf(" %.0ffps", v.FrameRate)
		}
		res.Variants = append(res.Variants, ProbeVariant{
			Label:      label,
			Bandwidth:  v.Bandwidth,
			Resolution: v.Resolution,
			Codecs:     v.Codecs,
			FrameRate:  v.FrameRate,
		})
	}
	if info.DRM {
		res.Error = "this video is DRM-protected, so it can't be downloaded"
	} else if info.Live && info.Format == "DASH" {
		res.Error = "this is a live DASH stream; only live HLS streams are supported"
	}
	return res
}

// DataDir returns the manager's data directory.
func (m *Manager) DataDir() string {
	return m.dataDir
}

// StartBackgroundLoops starts background maintenance loops (keep-awake guard and daily update checks).
func (m *Manager) StartBackgroundLoops() {
	go m.keepAwakeLoop()
	go m.updateLoop()
}

// Shutdown pauses active downloads, saves state, and cleanly closes the manager.
func (m *Manager) Shutdown() {
	select {
	case <-m.quit:
	default:
		close(m.quit)
	}
	m.dropAllEarly()
	m.rememberRunning()
	m.Pause(m.AllRunningIDs())
	m.closeTorrentNet()
	time.Sleep(300 * time.Millisecond)
	for m.saving.Load() {
		time.Sleep(10 * time.Millisecond)
	}
	m.save()
	m.closeClean()
}

// AllRunningIDs returns IDs of currently running downloads.
func (m *Manager) AllRunningIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for _, d := range m.list {
		if d.running {
			ids = append(ids, d.ID)
		}
	}
	return ids
}

// AllResumableIDs returns IDs of paused or errored downloads that can be resumed.
func (m *Manager) AllResumableIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for _, d := range m.list {
		if !d.running && d.Status != StCompleted {
			ids = append(ids, d.ID)
		}
	}
	return ids
}

// PauseAll pauses all running downloads.
func (m *Manager) PauseAll() {
	ids := m.AllRunningIDs()
	if len(ids) > 0 {
		m.Pause(ids)
	}
	notifyUIChange()
}

// ResumeAll starts all paused/errored/queued downloads.
func (m *Manager) ResumeAll() {
	ids := m.AllResumableIDs()
	if len(ids) > 0 {
		m.Start(ids)
	}
	notifyUIChange()
}

// SettingsSnapshot returns a copy of current settings with OS keyring secrets hydrated.
func (m *Manager) SettingsSnapshot() Settings {
	m.mu.Lock()
	st := m.settings
	st.Queues = append([]Queue(nil), st.Queues...)
	st.Categories = append([]Category(nil), st.Categories...)
	st.Sites = append([]SiteRule(nil), st.Sites...)
	st.SkipSites = append([]string(nil), st.SkipSites...)
	m.mu.Unlock()
	if st.Proxy.Pass == "" {
		if pw, err := LoadCredential("proxy"); err == nil && pw != "" {
			st.Proxy.Pass = pw
		}
	}
	return st
}

// ApplySettings validates, stores secrets in the OS keyring, and applies new settings.
func (m *Manager) ApplySettings(st Settings) error {
	if strings.TrimSpace(st.DownloadDir) == "" {
		return errors.New("download folder cannot be empty")
	}
	if st.Proxy.Mode == "manual" && strings.TrimSpace(st.Proxy.URL) != "" {
		if _, err := parseProxyURL(st.Proxy.URL); err != nil {
			return err
		}
	}
	_ = StoreCredential("proxy", st.Proxy.Pass)
	for _, site := range st.Sites {
		if site.Site != "" && site.Pass != "" {
			_ = StoreCredential("site:"+strings.ToLower(site.Site), site.Pass)
		}
	}

	m.mu.Lock()
	st.Phone = m.settings.Phone
	m.mergeSecrets(&st)
	old := m.settings.Queues
	st.Traffic.Override, st.Traffic.Until = m.settings.Traffic.Override, m.settings.Traffic.Until
	m.settings = st
	m.normalizeSettings()
	m.keepSchedState(old)
	m.applyLimit()
	for _, d := range m.list {
		if d.Queue != "" && m.queueByID(d.Queue) == nil {
			d.Queue = ""
			if d.Status == StQueued {
				d.Status = StPaused
			}
		}
	}
	m.dirty = true
	proxy := m.settings.Proxy
	m.mu.Unlock()
	setProxySettings(proxy)
	m.restartTorrentListener()
	m.torrentNetChanged()
	m.kick()
	notifyUIChange()
	return nil
}

// SetThemePref persists the active UI theme in settings.json immediately.
func (m *Manager) SetThemePref(theme string) {
	switch theme {
	case "", "light", "dark", "ocean", "emerald", "sunset", "nord":
	default:
		return
	}
	m.mu.Lock()
	changed := m.settings.Theme != theme
	if changed {
		m.settings.Theme = theme
		m.dirty = true
	}
	m.mu.Unlock()
	if changed {
		m.save()
	}
}

// SetIconPref persists the chosen application icon style in settings.json immediately.
func (m *Manager) SetIconPref(icon string) {
	icon = strings.TrimSpace(strings.ToLower(icon))
	switch icon {
	case "", "auto", "light", "dark", "ocean", "emerald", "sunset", "classic":
	default:
		return
	}
	m.mu.Lock()
	changed := m.settings.Icon != icon
	if changed {
		m.settings.Icon = icon
		m.dirty = true
	}
	m.mu.Unlock()
	if changed {
		m.save()
	}
}

// SetLangPref persists the active UI language code in settings.json immediately.
func (m *Manager) SetLangPref(lang string) {
	lang = strings.TrimSpace(strings.ToLower(lang))
	if lang == "" {
		return
	}
	m.mu.Lock()
	changed := m.settings.Lang != lang
	if changed {
		m.settings.Lang = lang
		m.dirty = true
	}
	m.mu.Unlock()
	if changed {
		m.save()
	}
}

// SetFontPref persists the chosen UI interface font preset in settings.json immediately.
func (m *Manager) SetFontPref(font string) {
	font = strings.TrimSpace(strings.ToLower(font))
	switch font {
	case "", "system", "inter", "manrope", "ibm-plex-sans":
	default:
		return
	}
	m.mu.Lock()
	changed := m.settings.Font != font
	if changed {
		m.settings.Font = font
		m.dirty = true
	}
	m.mu.Unlock()
	if changed {
		m.save()
	}
}

// SetAutostartPref persists whether VivaZipline launches on OS startup.
func (m *Manager) SetAutostartPref(on bool) {
	m.mu.Lock()
	changed := m.settings.Autostart != on
	if changed {
		m.settings.Autostart = on
		m.dirty = true
	}
	m.mu.Unlock()
	if changed {
		m.save()
		notifyUIChange()
	}
}

// ToggleSpeedLimit enables or disables the global speed limiter.
func (m *Manager) ToggleSpeedLimit(on bool, kb int) {
	m.mu.Lock()
	m.settings.SpeedLimitOn = on
	if kb > 0 {
		m.settings.SpeedLimitKB = kb
	}
	m.applyLimit()
	m.dirty = true
	m.mu.Unlock()
	notifyUIChange()
}

// SetDownloadConns sets the desired connection count (1..32) for a download or default settings.
func (m *Manager) SetDownloadConns(id string, conns int) {
	conns = min(max(conns, 1), 32)
	m.mu.Lock()
	if id == "" {
		m.settings.Conns = conns
	} else if d := m.byID[id]; d != nil {
		d.Conns = conns
	}
	m.dirty = true
	m.mu.Unlock()
	notifyUIChange()
}

// SetDownloadSpeedLimit sets a per-download speed limit in KB/s (0 = unlimited).
func (m *Manager) SetDownloadSpeedLimit(id string, kb int) {
	if kb < 0 {
		kb = 0
	}
	m.mu.Lock()
	if d := m.byID[id]; d != nil {
		d.LimitKB = kb
		d.lim.SetRate(int64(kb) * 1024)
		m.dirty = true
	}
	m.mu.Unlock()
	notifyUIChange()
}

// OpenDownloadFile opens the completed file with the OS default application.
func (m *Manager) OpenDownloadFile(id string) error {
	m.mu.Lock()
	d := m.byID[id]
	var p string
	var altPath string
	if d != nil {
		p = filepath.Join(d.Dir, d.FileName)
		if d.Torrent != nil {
			if ih, ok := d.Torrent.hash(); ok {
				if mi := m.loadTorrent(ih); mi != nil {
					st := newStorage(mi, d.Dir, d.Torrent.Skip, d.Torrent.InfoHash)
					if mi.Multi {
						altPath = st.root
					} else if len(mi.Files) > 0 {
						altPath = st.filePath(0)
					}
				}
			}
		}
	}
	m.mu.Unlock()
	if p == "" {
		return errors.New("download not found")
	}
	st, err := os.Stat(p)
	if err != nil && altPath != "" && altPath != p {
		if ast, aerr := os.Stat(altPath); aerr == nil {
			p, st, err = altPath, ast, nil
		}
	}
	if err != nil {
		return err
	}
	if st.IsDir() {
		revealPath(p)
		return nil
	}
	return openPath(p)
}

// RevealDownloadFile shows the file in Explorer / Finder / file manager.
func (m *Manager) RevealDownloadFile(id string) error {
	m.mu.Lock()
	d := m.byID[id]
	var p string
	if d != nil {
		p = filepath.Join(d.Dir, d.FileName)
	}
	m.mu.Unlock()
	if p == "" {
		return errors.New("download not found")
	}
	revealPath(p)
	return nil
}

// DownloadURL returns the clean URL (without credentials) for copying.
func (m *Manager) DownloadURL(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d := m.byID[id]; d != nil {
		return stripURLPass(d.URL)
	}
	return ""
}

// AddWithConns adds a download with an explicit connection count (1..32) if > 0.
func (m *Manager) AddWithConns(r AddReq, conns int) *Download {
	d := m.Add(r)
	if conns > 0 {
		conns = min(max(conns, 1), 32)
		m.mu.Lock()
		d.Conns = conns
		m.dirty = true
		m.mu.Unlock()
	}
	notifyUIChange()
	return d
}

// NoteExtSeen records a browser extension check-in and returns its config + pending refresh jobs.
func (m *Manager) NoteExtSeen() (map[string]any, []refreshJob) {
	m.mu.Lock()
	m.extSeen = time.Now()
	cfg := map[string]any{
		"skipSites":    m.settings.SkipSites,
		"keys":         m.settings.Keys,
		"torrents":     !m.settings.Torrent.NoBrowser,
		"protected":    protectedSites,
		"protectedMsg": protectedMsg,
		"browser":      m.settings.Browser,
		"theme":        m.settings.Theme,
	}
	jobs := m.takeRefreshJobs()
	m.mu.Unlock()
	return cfg, jobs
}

// UICommand dispatches a UI command ("add", "browser", etc.) to the native window.
func (m *Manager) UICommand(cmd string) {
	m.uiCommand(cmd)
	if h := currentHooks(); h.OnCommand != nil {
		h.OnCommand(cmd)
	}
	notifyUIChange()
}

// BringToFront wakes and raises the native Viva window.
func (m *Manager) BringToFront() {
	bringToFront()
}

// TakePrompts returns and clears pending prompts (e.g., from extension or CLI).
func (m *Manager) TakePrompts() []Prompt {
	m.mu.Lock()
	out := append([]Prompt(nil), m.prompts...)
	m.prompts = nil
	m.mu.Unlock()
	return out
}

// ParseHTTPURL checks whether s looks like an http(s) or magnet URL.
func ParseHTTPURL(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, "\r\n") {
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(s), "magnet:?") {
		return s, true
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", false
	}
	if u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "ftp" || u.Scheme == "ftps" {
		return s, true
	}
	return "", false
}

// GrabJobView is an immutable UI-friendly snapshot of a site grabber or page-links job.
type GrabJobView struct {
	ID       string      `json:"id"`
	URL      string      `json:"url"`
	Title    string      `json:"title,omitempty"`
	State    string      `json:"state"`
	Error    string      `json:"error,omitempty"`
	Pages    int         `json:"pages"`
	Queued   int         `json:"queued"`
	Skipped  int         `json:"skipped"`
	Failed   int         `json:"failed"`
	FromPage bool        `json:"fromPage,omitempty"`
	Project  string      `json:"project,omitempty"`
	Files    []GrabFile  `json:"files"`
	Opts     GrabOptions `json:"opts"`
}

func grabJobToView(j *GrabJob) *GrabJobView {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	files := make([]GrabFile, len(j.Files))
	copy(files, j.Files)
	return &GrabJobView{
		ID:       j.ID,
		URL:      j.Opts.URL,
		Title:    j.Title,
		State:    j.State,
		Error:    j.Error,
		Pages:    j.Pages,
		Queued:   j.Queued,
		Skipped:  j.Skipped,
		Failed:   j.Failed,
		FromPage: j.FromPage,
		Project:  j.Project,
		Files:    files,
		Opts:     j.Opts.withoutLogins(),
	}
}

// StartGrab launches a site-grabber crawl and returns its initial job snapshot.
func (m *Manager) StartGrab(o GrabOptions, project string) (*GrabJobView, error) {
	if m.grab == nil {
		return nil, errors.New("grabber unavailable")
	}
	j, err := m.grab.Start(o, project)
	if err != nil {
		return nil, err
	}
	return grabJobToView(j), nil
}

// GrabJobSnapshot returns a snapshot of a grabber or page-links job by ID.
func (m *Manager) GrabJobSnapshot(id string) (*GrabJobView, bool) {
	if m.grab == nil {
		return nil, false
	}
	j := m.grab.Job(id)
	if j == nil {
		return nil, false
	}
	return grabJobToView(j), true
}

// StopGrab cancels a running site-grabber scan.
func (m *Manager) StopGrab(id string) {
	if m.grab == nil {
		return
	}
	if j := m.grab.Job(id); j != nil {
		j.stop()
	}
}

// ResumeGrab resumes a stopped site-grabber scan from remaining pages.
func (m *Manager) ResumeGrab(id string) (*GrabJobView, error) {
	if m.grab == nil {
		return nil, errors.New("grabber unavailable")
	}
	j, err := m.grab.Resume(id)
	if err != nil {
		return nil, err
	}
	return grabJobToView(j), nil
}

// AddGrabFiles adds selected URLs from a grabber job into the download queue.
func (m *Manager) AddGrabFiles(r GrabAddReq) (int, error) {
	if m.grab == nil {
		return 0, errors.New("grabber unavailable")
	}
	n, err := m.grab.AddFiles(r)
	if err == nil {
		notifyUIChange()
	}
	return n, err
}

// GrabProjects returns saved recurring site-grabber projects.
func (m *Manager) GrabProjects() []*GrabProject {
	if m.grab == nil {
		return nil
	}
	return m.grab.Projects()
}

// SaveGrabProject persists a recurring grabber project.
func (m *Manager) SaveGrabProject(p GrabProject, jobID string) (*GrabProject, error) {
	if m.grab == nil {
		return nil, errors.New("grabber unavailable")
	}
	return m.grab.SaveProject(p, jobID)
}

// DeleteGrabProject deletes a saved grabber project by ID.
func (m *Manager) DeleteGrabProject(id string) {
	if m.grab != nil {
		m.grab.DeleteProject(id)
	}
}

// RunGrabProject triggers a saved grabber project immediately.
func (m *Manager) RunGrabProject(id string) (*GrabJobView, error) {
	if m.grab == nil {
		return nil, errors.New("grabber unavailable")
	}
	j, err := m.grab.RunProject(id, false)
	if err != nil {
		return nil, err
	}
	return grabJobToView(j), nil
}
