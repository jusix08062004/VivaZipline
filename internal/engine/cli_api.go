package engine

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ErrLocked indicates another VivaZipline instance already owns the data directory lock.
var ErrLocked = errLocked

// CLIUsage is the command-line usage text.
const CLIUsage = cliUsage

// VersionText returns the version summary string.
func VersionText() string { return versionText() }

// OpenLog opens the rotating log file in dataDir.
func OpenLog(dataDir string) error { return openLog(dataDir) }

// CloseLog flushes and closes the log file.
func CloseLog() { closeLog() }

// SetupCrashOutput redirects panic output to crash.log in dataDir.
func SetupCrashOutput(dataDir string) { setupCrashOutput(dataDir) }

// MakePrivateDir creates a user-private directory (0700 on Unix).
func MakePrivateDir(dir string) error { return makePrivateDir(dir) }

// LockInstance acquires the single-instance file lock in dir.
func LockInstance(dir string) (*instanceLock, error) { return lockInstance(dir) }

// Release releases the instance lock.
func (l *instanceLock) ReleaseLock() {
	if l != nil {
		l.Release()
	}
}

// ParseCLI parses CLI flags and URLs.
func ParseCLI(args []string, windows bool) (*CLIRequest, error) { return parseCLI(args, windows) }

// Empty reports whether the CLIRequest contains no actions or URLs.
func (r *CLIRequest) Empty() bool { return r.empty() }

// CLIMessage displays or prints a CLI error/info message.
func CLIMessage(s string, isErr bool) { cliMessage(s, isErr) }

// CLIPrefix prepends "VivaZipline: " when missing.
func CLIPrefix(msg string) string { return cliPrefix(msg) }

var urlRe = regexp.MustCompile(`^https?://\S+$`)

// StartClipboardMonitor watches the clipboard when ClipboardMonitor is enabled in settings.
func StartClipboardMonitor(m *Manager) {
	var last string
	lastSeq := clipboardSeq()
	armed := false
	for {
		select {
		case <-m.quit:
			return
		default:
		}
		time.Sleep(900 * time.Millisecond)
		m.mu.Lock()
		on := m.settings.ClipboardMonitor
		m.mu.Unlock()
		if !on {
			armed = false
			continue
		}
		if !armed {
			last, _ = readClipboard()
			lastSeq = clipboardSeq()
			armed = true
			continue
		}
		if seq := clipboardSeq(); seq != 0 {
			if seq == lastSeq {
				continue
			}
			lastSeq = seq
		}
		t, err := readClipboard()
		if err != nil || t == last {
			continue
		}
		last = t
		if m.offerClipboard(strings.TrimSpace(t)) {
			bringToFront()
			notifyUIChange()
		}
	}
}

func (m *Manager) offerClipboard(t string) bool {
	if isMagnet(t) && !strings.ContainsAny(t, " \n") {
		m.AddPrompt(Prompt{URL: t, Source: "clipboard"})
		return true
	}
	if !urlRe.MatchString(t) || protectedURL(t) {
		return false
	}
	u, err := url.Parse(t)
	if err != nil {
		return false
	}
	m.mu.Lock()
	cat := m.categoryFor(u.Path)
	m.mu.Unlock()
	if cat == "General" && cloudService(t) == "" {
		return false
	}
	m.AddPrompt(Prompt{URL: t, Source: "clipboard"})
	return true
}

// SendToRunning forwards a CLIRequest to an already running instance.
func SendToRunning(req *CLIRequest) int {
	a, err := waitApp(appDataDir(), 10*time.Second)
	if err != nil {
		cliMessage("VivaZipline: couldn't reach the running app: "+err.Error(), true)
		return 1
	}
	if req.empty() {
		if err := a.post("api/ext/show", map[string]any{}, nil); err != nil {
			cliMessage("VivaZipline: couldn't reach the running app: "+err.Error(), true)
			return 1
		}
		return 0
	}
	var res struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		Note  string `json:"note"`
	}
	if err := a.post("api/ext/cli", req, &res); err != nil {
		cliMessage("VivaZipline: couldn't reach the running app: "+err.Error(), true)
		return 1
	}
	if !res.OK {
		cliMessage(cliPrefix(res.Error), true)
		return 1
	}
	if res.Note != "" {
		cliPrint("VivaZipline: " + res.Note)
	}
	return 0
}

// RunWithoutApp executes one-off CLI commands when no instance is running.
func RunWithoutApp(req *CLIRequest) int {
	onlyQuit := req.Quit && len(req.URLs) == 0 && req.StartQueue == "" && req.StopQueue == "" && req.Import == "" && req.Export == ""
	if onlyQuit {
		cliPrint("VivaZipline isn't running.")
		return 0
	}
	if len(req.URLs) == 0 && req.StartQueue == "" && req.Import == "" {
		if req.Export != "" {
			dir := appDataDir()
			st, _ := loadState(filepath.Join(dir, "settings.json"), defaultSettings(), "settings")
			list, _ := loadState[dlList](filepath.Join(dir, "downloads.json"), nil, "download list")
			m := &Manager{settings: st, byID: map[string]*Download{}, vault: newVault(dir)}
			for _, d := range list {
				if d != nil && d.ID != "" {
					m.vault.openDownload(d)
					m.list = append(m.list, d)
				}
			}
			fmtName := "json"
			if strings.EqualFold(filepath.Ext(req.Export), ".txt") {
				fmtName = "txt"
			}
			b, _ := m.Export(fmtName, nil, false)
			if err := os.WriteFile(req.Export, b, 0o644); err != nil {
				cliMessage("VivaZipline: "+err.Error(), true)
				return 1
			}
			cliPrint(fmt.Sprintf("VivaZipline: exported %s to %s", plural(len(m.list), "download"), req.Export))
		}
		if req.StopQueue != "" {
			cliPrint("VivaZipline isn't running, so no queue is running.")
		}
		return 0
	}
	exe, err := os.Executable()
	if err != nil {
		cliMessage("VivaZipline: "+err.Error(), true)
		return 1
	}
	var args []string
	if req.Silent || req.NoWindow || len(req.URLs) == 0 {
		args = []string{"--nowindow"}
	}
	cmd := exec.Command(exe, args...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		cliMessage("VivaZipline: couldn't start: "+err.Error(), true)
		return 1
	}
	cmd.Process.Release()
	if _, err := waitApp(appDataDir(), 15*time.Second); err != nil {
		cliMessage("VivaZipline: started, but it didn't answer in time", true)
		return 1
	}
	req.Quit = false
	return SendToRunning(req)
}
