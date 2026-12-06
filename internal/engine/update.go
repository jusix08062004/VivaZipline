package engine

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	vivaupdate "github.com/vivaui/viva/update"
)

// UpdateSettings configures background update checks.
type UpdateSettings struct {
	Check string `json:"check"` // "", "on", "off"
}

var (
	updateAPI  = "https://api.github.com/repos/jusix08062004/VivaZipline/releases/latest" // replaced in tests
	updateFrom = "https://github.com/jusix08062004/VivaZipline/releases/download/"        // allowed download base; replaced in tests
	updatePage = "https://github.com/jusix08062004/VivaZipline/releases/"                 // release page base; replaced in tests
)

// UpdateView represents the latest update check, download, and install status for the UI.
type UpdateView struct {
	Current  string   `json:"current"`
	Version  string   `json:"version,omitempty"`  // newer version ("" when already up to date)
	Notes    []string `json:"notes,omitempty"`    // release changelog bullet lines
	Page     string   `json:"page,omitempty"`     // release HTML URL
	Asset    string   `json:"asset,omitempty"`    // matching asset filename for this OS/arch
	URL      string   `json:"url,omitempty"`      // verified asset download URL
	Kind     string   `json:"kind,omitempty"`     // "nsis", "zip-exe", "macos-zip", "tar.gz", "deb", "rpm", "dmg"
	Install  bool     `json:"install,omitempty"`  // true when in-app silent self-update is supported
	Checked  int64    `json:"checked,omitempty"`  // Unix ms timestamp of last check
	Checking bool     `json:"checking,omitempty"` // true while CheckUpdateAsync is in progress
	Error    string   `json:"error,omitempty"`    // human-readable check/install error
	State    string   `json:"state,omitempty"`    // "", "downloading", "verifying", "installing", "failed"
	Step     string   `json:"step,omitempty"`     // fine-grained install phase label
	Pct      int      `json:"pct,omitempty"`      // download progress 0..100

	digest string // "sha256:<hex>"
	size   int64
}

type updater struct {
	view UpdateView
	told string
	busy bool
}

type assetCandidate struct {
	name    string
	kind    string
	install bool
}

// updateLoop checks 1 minute after startup and then every 24 hours while enabled.
func (m *Manager) updateLoop() {
	_ = os.RemoveAll(filepath.Join(m.dataDir, "update"))
	t := time.NewTimer(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-m.quit:
			return
		case <-t.C:
		}
		m.mu.Lock()
		chk := m.settings.Updates.Check
		due := chk != "off" && time.Since(time.UnixMilli(m.upd.view.Checked)) > 23*time.Hour
		m.mu.Unlock()
		if due {
			m.CheckUpdate(context.Background())
		}
		t.Reset(time.Hour)
	}
}

// updateView returns a copy of the cached update state for Snapshot (caller holds m.mu).
func (m *Manager) updateView() *UpdateView {
	if m.upd.view.Checked == 0 && m.upd.view.State == "" && !m.upd.view.Checking {
		return nil
	}
	v := m.upd.view
	return &v
}

// UpdateStateSnapshot returns the current UpdateView safely for direct UI reads.
func (m *Manager) UpdateStateSnapshot() *UpdateView {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.updateView()
}

// CheckUpdateAsync triggers an immediate update check in a background goroutine if not already busy.
func (m *Manager) CheckUpdateAsync() {
	m.mu.Lock()
	if m.upd.view.Checking || m.upd.busy {
		m.mu.Unlock()
		return
	}
	m.upd.view.Current = appVersion
	m.upd.view.Checking = true
	m.upd.view.Error = ""
	m.mu.Unlock()
	notifyUIChange()

	go func() {
		m.CheckUpdate(context.Background())
	}()
}

// CheckUpdate queries GitHub Releases synchronously and updates Manager state.
func (m *Manager) CheckUpdate(ctx context.Context) UpdateView {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	v, err := fetchUpdate(ctx)
	m.mu.Lock()
	m.upd.view.Checking = false
	if err != nil {
		m.upd.view.Current = appVersion
		m.upd.view.Checked = time.Now().UnixMilli()
		m.upd.view.Error = err.Error()
		out := m.upd.view
		m.mu.Unlock()
		notifyUIChange()
		return out
	}
	if m.upd.busy {
		v.State, v.Step, v.Pct = m.upd.view.State, m.upd.view.Step, m.upd.view.Pct
	}
	m.upd.view = v
	shouldNotify := v.Version != "" && m.upd.told != v.Version
	if shouldNotify {
		m.upd.told = v.Version
	}
	m.mu.Unlock()

	if shouldNotify {
		m.notify("update", "", fmt.Sprintf("VivaZipline %s", v.Version))
	}
	notifyUIChange()
	return v
}

type ghRelease struct {
	Tag    string `json:"tag_name"`
	Page   string `json:"html_url"`
	Body   string `json:"body"`
	Draft  bool   `json:"draft"`
	Pre    bool   `json:"prerelease"`
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Size   int64  `json:"size"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

var releaseTag = regexp.MustCompile(`^v?(\d+(?:\.\d+){1,3})$`)

func applyUpdateAuth(req *http.Request) {
	if tok := strings.TrimSpace(os.Getenv("VIVAZIPLINE_UPDATE_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
}

func fetchUpdate(ctx context.Context) (UpdateView, error) {
	v := UpdateView{Current: appVersion, Checked: time.Now().UnixMilli()}
	req, err := http.NewRequestWithContext(ctx, "GET", updateAPI, nil)
	if err != nil {
		return v, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VivaZipline/"+appVersion)
	applyUpdateAuth(req)

	resp, err := httpClient.Do(req)
	if err != nil {
		return v, fmt.Errorf("couldn't reach GitHub: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return v, fmt.Errorf("no public releases found (GitHub 404)")
	}
	if resp.StatusCode != http.StatusOK {
		return v, fmt.Errorf("GitHub answered %s", resp.Status)
	}

	var r ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&r); err != nil {
		return v, fmt.Errorf("GitHub's answer couldn't be read: %v", err)
	}
	tag := releaseTag.FindStringSubmatch(r.Tag)
	if tag == nil || r.Draft || r.Pre || !versionLess(appVersion, tag[1]) {
		return v, nil
	}

	v.Version, v.Notes = tag[1], releaseNotes(r.Body)
	if strings.HasPrefix(r.Page, updatePage) {
		v.Page = r.Page
	}

	var shaSumsURL string
	for _, a := range r.Assets {
		if a.Name == "SHA256SUMS.txt" && a.URL == updateFrom+r.Tag+"/SHA256SUMS.txt" {
			shaSumsURL = a.URL
			break
		}
	}

	candidates := updateAssetsFor(v.Version)
	for _, cand := range candidates {
		for _, a := range r.Assets {
			if strings.EqualFold(a.Name, cand.name) && a.URL == updateFrom+r.Tag+"/"+a.Name {
				v.Asset = a.Name
				v.URL = a.URL
				v.Kind = cand.kind
				v.size = a.Size
				v.digest = a.Digest
				if !strings.HasPrefix(strings.ToLower(v.digest), "sha256:") && shaSumsURL != "" {
					if hexSum, err := fetchSHA256FromSums(ctx, shaSumsURL, a.Name); err == nil && hexSum != "" {
						v.digest = "sha256:" + hexSum
					}
				}
				v.Install = cand.install && strings.HasPrefix(strings.ToLower(v.digest), "sha256:")
				return v, nil
			}
		}
	}
	return v, nil
}

func fetchSHA256FromSums(ctx context.Context, sumsURL, targetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", sumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "VivaZipline/"+appVersion)
	applyUpdateAuth(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksums status %s", resp.Status)
	}
	sc := bufio.NewScanner(io.LimitReader(resp.Body, 512<<10))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 {
			sum := strings.TrimSpace(fields[0])
			name := strings.TrimPrefix(strings.TrimSpace(fields[len(fields)-1]), "*")
			if strings.EqualFold(name, targetName) && len(sum) == 64 {
				return strings.ToLower(sum), nil
			}
		}
	}
	return "", sc.Err()
}

var noteBy = regexp.MustCompile(`\s+by @[\w-]+ in https?://\S+$`)

// releaseNotes reads markdown changelog bullet points (GitHub release notes format).
func releaseNotes(body string) []string {
	var out []string
	in := false
	hasSection := false
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "## ") {
			hasSection = true
			in = strings.EqualFold(l, "## What's Changed") || strings.EqualFold(l, "## Changes")
			continue
		}
		if (in || !hasSection) && (strings.HasPrefix(l, "* ") || strings.HasPrefix(l, "- ")) && len(out) < 12 {
			n := noteBy.ReplaceAllString(strings.TrimSpace(l[2:]), "")
			if len(n) > 200 {
				n = n[:200] + "…"
			}
			if n != "" {
				out = append(out, n)
			}
		}
	}
	return out
}

// updateAssetsFor selects candidate release assets for the running OS/arch/install mode,
// matching the filenames emitted by `go tool viva package` in .github/workflows/release.yml.
var updateAssetsFor = func(ver string) []assetCandidate {
	exe, _ := os.Executable()
	dirWritable := func(dir string) bool {
		if dir == "" {
			return false
		}
		f, err := os.CreateTemp(dir, ".vz-perm-*")
		if err != nil {
			return false
		}
		name := f.Name()
		_ = f.Close()
		_ = os.Remove(name)
		return true
	}

	switch runtime.GOOS {
	case "windows":
		arch := runtime.GOARCH
		exeDir := filepath.Dir(exe)
		writable := dirWritable(exeDir)
		setupName := fmt.Sprintf("VivaZipline-%s-windows-%s-setup.exe", ver, arch)
		zipName := fmt.Sprintf("VivaZipline-%s-windows-%s.zip", ver, arch)
		if _, err := os.Stat(filepath.Join(exeDir, "Uninstall.exe")); err == nil {
			return []assetCandidate{
				{name: setupName, kind: "nsis", install: writable},
				{name: zipName, kind: "zip-exe", install: writable},
			}
		}
		return []assetCandidate{
			{name: zipName, kind: "zip-exe", install: writable},
			{name: setupName, kind: "nsis", install: false},
		}

	case "darwin":
		arch := runtime.GOARCH
		bundleDir, inBundle := darwinAppBundleDir(exe)
		canInstall := inBundle && dirWritable(filepath.Dir(bundleDir))
		return []assetCandidate{
			{name: fmt.Sprintf("VivaZipline-%s-darwin-universal.zip", ver), kind: "macos-zip", install: canInstall},
			{name: fmt.Sprintf("VivaZipline-%s-darwin-%s.zip", ver, arch), kind: "macos-zip", install: canInstall},
			{name: fmt.Sprintf("VivaZipline-%s-darwin-%s.dmg", ver, arch), kind: "dmg", install: false},
		}

	case "linux":
		if runtime.GOARCH != "amd64" {
			return nil
		}
		tarName := fmt.Sprintf("VivaZipline-%s-linux-amd64.tar.gz", ver)
		if exe == "/usr/bin/vivazipline" || exe == "/usr/local/bin/vivazipline" ||
			exe == "/usr/bin/VivaZipline" || exe == "/usr/local/bin/VivaZipline" {
			rel, _ := os.ReadFile("/etc/os-release")
			s := strings.ToLower(string(rel))
			switch {
			case strings.Contains(s, "debian") || strings.Contains(s, "ubuntu"):
				return []assetCandidate{
					{name: fmt.Sprintf("vivazipline_%s_amd64.deb", ver), kind: "deb", install: false},
					{name: tarName, kind: "tar.gz", install: false},
				}
			case strings.Contains(s, "fedora") || strings.Contains(s, "rhel") || strings.Contains(s, "suse"):
				return []assetCandidate{
					{name: fmt.Sprintf("vivazipline-%s-1.x86_64.rpm", ver), kind: "rpm", install: false},
					{name: tarName, kind: "tar.gz", install: false},
				}
			}
		}
		writable := dirWritable(filepath.Dir(exe))
		return []assetCandidate{
			{name: tarName, kind: "tar.gz", install: writable},
		}
	}
	return nil
}

func darwinAppBundleDir(exe string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		resolved = exe
	}
	macosDir := filepath.Dir(resolved)
	contentsDir := filepath.Dir(macosDir)
	bundleDir := filepath.Dir(contentsDir)
	if filepath.Base(macosDir) == "MacOS" && filepath.Base(contentsDir) == "Contents" && strings.HasSuffix(bundleDir, ".app") {
		return bundleDir, true
	}
	return "", false
}

// DownloadUpdateAsset adds the matching release package to the download list when in-app self-update is not available.
func (m *Manager) DownloadUpdateAsset() error {
	m.mu.Lock()
	v := m.upd.view
	m.mu.Unlock()
	if v.URL == "" {
		return errors.New("no release package URL available")
	}
	if m.Add(AddReq{URL: v.URL, Name: v.Asset, Start: true}) == nil {
		return errors.New("could not queue release package")
	}
	notifyUIChange()
	return nil
}

// InstallUpdate downloads, verifies SHA-256, and hands off replacement to Viva's cross-platform updater.
func (m *Manager) InstallUpdate() error {
	m.mu.Lock()
	v := m.upd.view
	if m.upd.busy {
		m.mu.Unlock()
		return errors.New("VivaZipline is already updating")
	}
	if !v.Install || v.URL == "" {
		m.mu.Unlock()
		return errors.New("in-app self-update is unavailable for this installation")
	}
	m.upd.busy = true
	m.upd.view.State = "downloading"
	m.upd.view.Step = ""
	m.upd.view.Pct = 0
	m.upd.view.Error = ""
	m.mu.Unlock()
	notifyUIChange()

	go func() {
		err := m.fetchAndInstall(v)
		m.mu.Lock()
		m.upd.busy = false
		if err != nil {
			m.upd.view.State = "failed"
			m.upd.view.Step = ""
			m.upd.view.Error = err.Error()
		}
		m.mu.Unlock()
		if err != nil {
			m.notify("updateErr", "", "VivaZipline update failed: "+err.Error())
		}
		notifyUIChange()
	}()
	return nil
}

func (m *Manager) fetchAndInstall(v UpdateView) error {
	dir := filepath.Join(m.dataDir, "update")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	p := filepath.Join(dir, v.Asset)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", v.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "VivaZipline/"+appVersion)
	applyUpdateAuth(req)

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("couldn't download update: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("couldn't download update: GitHub answered %s", resp.Status)
	}

	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	buf := make([]byte, 256<<10)
	var n int64
	lastPct := -1
	total := v.size
	if total <= 0 && resp.ContentLength > 0 {
		total = resp.ContentLength
	}
	for {
		k, rerr := resp.Body.Read(buf)
		if k > 0 {
			if _, werr := f.Write(buf[:k]); werr != nil {
				_ = f.Close()
				_ = os.Remove(p)
				return werr
			}
			h.Write(buf[:k])
			n += int64(k)
			if total > 0 {
				pct := int(min(n*100/total, 100))
				if pct != lastPct {
					lastPct = pct
					m.mu.Lock()
					m.upd.view.Pct = pct
					m.mu.Unlock()
					notifyUIChange()
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = f.Close()
			_ = os.Remove(p)
			return fmt.Errorf("couldn't download update: %v", rerr)
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(p)
		return err
	}

	m.mu.Lock()
	m.upd.view.State = "verifying"
	m.upd.view.Pct = 100
	m.mu.Unlock()
	notifyUIChange()

	got := "sha256:" + hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, v.digest) || (v.size > 0 && n != v.size) {
		_ = os.Remove(p)
		return errors.New("downloaded package failed SHA-256 verification and was deleted")
	}
	markFromInternet(p, "", "")

	m.mu.Lock()
	m.upd.view.State = "installing"
	m.mu.Unlock()
	notifyUIChange()

	quitFn := func() {
		if !requestUIQuit() {
			m.Quit()
		}
	}
	if err := runInstaller(v, p, func(step string) {
		m.mu.Lock()
		m.upd.view.Step = step
		m.mu.Unlock()
		notifyUIChange()
	}, quitFn); err != nil {
		return fmt.Errorf("couldn't install update: %v", err)
	}
	return nil
}

// runInstaller dispatches verified artifact installation via github.com/vivaui/viva/update.
// Replaced in unit tests to verify the end-to-end download & checksum flow safely.
var runInstaller = func(v UpdateView, artifactPath string, onStep func(string), quit func()) error {
	var opts vivaupdate.InstallOptions
	opts.Version = v.Version
	opts.Progress = onStep

	switch v.Kind {
	case "nsis":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "windows", Arch: runtime.GOARCH, Format: vivaupdate.FormatNSIS}
		opts.App = "VivaZipline"

	case "zip-exe":
		staging, err := stageWindowsPortableZip(artifactPath)
		if err != nil {
			return err
		}
		defer os.RemoveAll(staging)
		opts.Payload = staging
		opts.Asset = vivaupdate.Asset{OS: "windows", Arch: runtime.GOARCH, Format: vivaupdate.FormatZIP}

	case "macos-zip":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "darwin", Arch: runtime.GOARCH, Format: vivaupdate.FormatZIP}
		opts.App = "dev.vivazipline.app"

	case "tar.gz":
		opts.Artifact = artifactPath
		opts.Asset = vivaupdate.Asset{OS: "linux", Arch: runtime.GOARCH, Format: vivaupdate.FormatTarGz}
		opts.App = "VivaZipline"

	default:
		return fmt.Errorf("unsupported update package kind %q", v.Kind)
	}

	return vivaupdate.Install(opts, quit)
}

func stageWindowsPortableZip(zipPath string) (string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeBase := filepath.Base(exe)

	staging, err := os.MkdirTemp("", "vivazipline-stage-*")
	if err != nil {
		return "", err
	}

	found := false
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(f.Name)
		if strings.EqualFold(base, exeBase) || strings.EqualFold(base, "vivazipline.exe") {
			rc, err := f.Open()
			if err != nil {
				_ = os.RemoveAll(staging)
				return "", err
			}
			dstPath := filepath.Join(staging, exeBase)
			out, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				_ = rc.Close()
				_ = os.RemoveAll(staging)
				return "", err
			}
			_, copyErr := io.Copy(out, io.LimitReader(rc, 512<<20))
			closeErr := out.Close()
			_ = rc.Close()
			if copyErr != nil || closeErr != nil {
				_ = os.RemoveAll(staging)
				if copyErr != nil {
					return "", copyErr
				}
				return "", closeErr
			}
			markFromInternet(dstPath, "", "")
			found = true
			break
		}
	}
	if !found {
		_ = os.RemoveAll(staging)
		return "", errors.New("executable not found inside Windows update archive")
	}
	return staging, nil
}
