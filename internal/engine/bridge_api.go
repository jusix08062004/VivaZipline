package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"
)

// AppVersion exposes the Zipline-compatible backend protocol version.
var AppVersion = appVersion

// ProtectedMsg explains why DRM/protected links are refused.
const ProtectedMsg = protectedMsg

// KnownFile is an exported alias for knownFile.
type KnownFile = knownFile

// LinkCand is an exported alias for linkCand.
type LinkCand = linkCand

// GiveBackJob is an exported alias for giveBackJob.
type GiveBackJob = giveBackJob

// CleanBrowserHeaders filters browser request headers for safe replay.
func CleanBrowserHeaders(in map[string]string) map[string]string { return cleanBrowserHeaders(in) }

// CleanSplit sanitizes split video/audio URLs.
func CleanSplit(in []string) []string { return cleanSplit(in) }

// ProtectedLink reports whether u is on a protected streaming site.
func ProtectedLink(u string, headers map[string]string) bool { return protectedLink(u, headers) }

// ProtectedSplit reports whether any split stream URL is protected.
func ProtectedSplit(urls []string, headers map[string]string) bool {
	return protectedSplit(urls, headers)
}

// IsFTP reports whether u uses ftp/ftps.
func IsFTP(u string) bool { return isFTP(u) }

// IsMagnet reports whether s is a magnet URI.
func IsMagnet(s string) bool { return isMagnet(s) }

// ValidateMagnet checks whether raw is a valid magnet URI.
func ValidateMagnet(raw string) error {
	_, err := parseMagnet(raw)
	return err
}

// DetachProcess detaches cmd on Unix systems so native host launches survive browser exit.
func DetachProcess(cmd *exec.Cmd) { detach(cmd) }

// Logf writes to the Zipline backend log file.
func Logf(format string, args ...any) { logf(format, args...) }

// SealSecret protects a secret string using the engine vault.
func (m *Manager) SealSecret(s string) string {
	if m == nil || m.vault == nil {
		return s
	}
	return m.vault.protect(s)
}

// RevealSecret opens a vault-protected string.
func (m *Manager) RevealSecret(s string) string {
	if m == nil || m.vault == nil {
		return s
	}
	return usableSecret(m.vault.reveal(s))
}

// NoteTakenBrowser records a browser-taken download while its Add dialog is open.
func (m *Manager) NoteTakenBrowser(id string, job GiveBackJob) {
	m.noteTaken(id, job)
}

// HasWaitingLinks reports whether any stopped download is waiting for a refreshed link.
func (m *Manager) HasWaitingLinks() bool {
	return m.hasWaitingLinks()
}

// TryLinks tests candidate links against waiting or matching downloads.
func (m *Manager) TryLinks(ctx context.Context, links []LinkCand, ua, targetID string) *Download {
	return m.tryLinks(ctx, links, ua, targetID)
}

// ExtRefreshCheck runs the extension refresh link matching logic.
func (m *Manager) ExtRefreshCheck(ctx context.Context, id string, links []LinkCand, ua string, done bool) (matched, gone bool) {
	m.mu.Lock()
	d := m.byID[id]
	waiting := d != nil && d.Link == "refreshing"
	m.mu.Unlock()
	if !waiting {
		return d != nil && d.Link == "", true
	}
	if len(links) > 0 {
		if m.tryLinks(ctx, links, ua, id) != nil {
			return true, false
		}
	}
	if done {
		m.mu.Lock()
		if d.Link == "refreshing" {
			m.linkNeeded(d)
		}
		m.mu.Unlock()
	}
	return false, false
}

// ExtCheckProbe probes a URL on behalf of the browser extension before taking over a download.
func (m *Manager) ExtCheckProbe(ctx context.Context, u string, headers map[string]string) (size int64, name, mime string, resumable bool, err error) {
	pr, err := probe(ctx, &Download{URL: u, Headers: headers}, u, 0, -1)
	if err != nil {
		return 0, "", "", false, err
	}
	pr.body.Close()
	return pr.size, pr.name, pr.mime, pr.resumable, nil
}

// ExtHandleLinks registers page links from the browser extension and opens a prompt.
func (m *Manager) ExtHandleLinks(p PageLinks) (int, error) {
	j, err := m.grab.FromPage(p)
	if err != nil {
		return 0, err
	}
	title := p.Title
	if len(title) > 120 {
		title = title[:120]
	}
	m.pickerOpen(j.ID)
	m.AddPrompt(Prompt{URL: p.Page, Title: title, Kind: "links", JobID: j.ID, Source: "browser", Private: p.Private})
	notifyUIChange()
	return len(j.Files), nil
}

// ExtFeedGrab feeds browser-discovered script links into a running site grabber job.
func (m *Manager) ExtFeedGrab(b BrowserLinks) error {
	if err := m.grab.FeedLinks(b); err != nil {
		return err
	}
	m.pickerOpen(b.JobID)
	return nil
}

// ExtStartScan creates a browser-authenticated scan prompt from "Scan this site".
func (m *Manager) ExtStartScan(page, title string, cookies map[string]string) {
	id := m.grab.NewSession(page, cookies)
	m.AddPrompt(Prompt{URL: page, Title: title, Kind: "scan", JobID: id, Source: "browser"})
	notifyUIChange()
}

// ExtApplyCLI runs a CLIRequest (from second instance or native host).
func (m *Manager) ExtApplyCLI(req *CLIRequest) (string, error) {
	note, err := m.ApplyCLI(req)
	if err == nil {
		notifyUIChange()
	}
	return note, err
}

// ExtAddPrompt adds a prompt from the extension and wakes the native window.
func (m *Manager) ExtAddPrompt(p Prompt) string {
	id := m.AddPrompt(p)
	notifyUIChange()
	return id
}

// ExtStartDownload immediately adds and starts a download sent from the browser extension without opening the Add dialog.
func (m *Manager) ExtStartDownload(p Prompt) *Download {
	req := AddReq{
		URL:     p.URL,
		Name:    p.Name,
		Dir:     p.Dir,
		Start:   true,
		QueueID: p.QueueID,
		Headers: p.Headers,
		Split:   p.Split,
		Method:  p.Method,
		Body:    p.Body,
		Private: p.Private,
	}
	if p.Known != nil {
		if req.Name == "" {
			req.Name = p.Known.Name
		}
		if p.Known.Size > 0 {
			req.Size = p.Known.Size
		}
	}
	d := m.Add(req)
	notifyUIChange()
	return d
}

// ExtStartTorrent immediately adds and starts a magnet download sent from the browser extension.
func (m *Manager) ExtStartTorrent(magnet string) (*Download, error) {
	d, err := m.AddTorrent(TorrentAdd{
		Magnet: strings.TrimSpace(magnet),
		Start:  true,
	})
	if err == nil {
		notifyUIChange()
	}
	return d, err
}

// ExtNoteTakenCtx records a browser takeover job with raw context JSON.
func (m *Manager) ExtNoteTakenCtx(id, urlStr, method string, body []byte, headers map[string]string, name string, rawCtx json.RawMessage) {
	m.noteTaken(id, giveBackJob{URL: urlStr, Method: method, Body: body, Headers: headers, Filename: name, Ctx: rawCtx})
}

// PendingExtIDs returns the set of pending refresh/grab IDs waiting for the browser extension.
func (m *Manager) PendingExtIDs() map[string]bool {
	out := map[string]bool{}
	if m == nil {
		return out
	}
	m.mu.Lock()
	for id, j := range m.refresh {
		if j.taken.IsZero() {
			out["r"+id] = true
		}
	}
	m.mu.Unlock()
	if g := m.grab; g != nil {
		g.mu.Lock()
		for _, j := range g.jobs {
			j.mu.Lock()
			for _, c := range j.scan.collects {
				if c.State == "waiting" && c.taken.IsZero() {
					out["g"+c.ID] = true
				}
			}
			j.mu.Unlock()
		}
		g.mu.Unlock()
	}
	return out
}

// TakeGrabAsks returns queued browser-scan asks for the extension ping reply.
func (m *Manager) TakeGrabAsks() any {
	if m == nil || m.grab == nil {
		return nil
	}
	return m.grab.takeAsks()
}

var _ = http.MethodGet
