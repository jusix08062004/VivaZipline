//go:build !windows

package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

func makeSparse(f *os.File) {} // ext4/APFS/btrfs truncate already creates sparse files

func clipboardSeq() uint32 { return 0 }

func readClipboard() (string, error) {
	var cmds [][]string
	if runtime.GOOS == "darwin" {
		cmds = [][]string{{"pbpaste"}}
	} else {
		cmds = [][]string{{"wl-paste", "-n"}, {"xclip", "-o", "-selection", "clipboard"}, {"xsel", "-ob"}}
	}
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		out, err := exec.Command(c[0], c[1:]...).Output()
		if err == nil {
			return string(out), nil
		}
	}
	return "", errors.New("no clipboard tool")
}

func startAndReap(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func openPath(p string) error {
	clean := strings.TrimSpace(p)
	if clean == "" {
		return errors.New("empty path")
	}
	if runtime.GOOS == "darwin" {
		return startAndReap(exec.Command("open", clean))
	}
	return startAndReap(exec.Command("xdg-open", clean))
}

func revealPath(p string) {
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(p); err == nil {
			_ = startAndReap(exec.Command("open", "-R", p))
			return
		}
		_ = startAndReap(exec.Command("open", filepath.Dir(p)))
		return
	}
	_ = startAndReap(exec.Command("xdg-open", filepath.Dir(p)))
}

// OpenPath opens a downloaded file or URL with the OS default handler.
func OpenPath(p string) error { return openPath(p) }

// RevealPath highlights a downloaded file in Explorer/Finder/file manager.
func RevealPath(p string) { revealPath(p) }

func openWindow(url string) { bringToFront() }

func focusAppWindow() bool { return false }

func shutdownComputer() {
	if runtime.GOOS == "darwin" {
		exec.Command("osascript", "-e", `tell app "System Events" to shut down`).Run()
	} else {
		exec.Command("systemctl", "poweroff").Run()
	}
}

func hideConsole(c *exec.Cmd) {}

// detach lets a started process outlive this one (the command line starting Zipline in the background).
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// autoScanner: ClamAV if installed (exit 0 = clean, 1 = infected).
func autoScanner(file string) (string, []string, string) {
	for _, n := range []string{"clamdscan", "clamscan"} {
		if p, err := exec.LookPath(n); err == nil {
			args := []string{"--no-summary", file}
			if st, err := os.Stat(file); err == nil && st.IsDir() && n == "clamscan" { // a torrent's folder
				args = []string{"--no-summary", "--recursive", file}
			}
			if n == "clamdscan" {
				args = []string{"--no-summary", "--fdpass", file}
			}
			return p, args, "ClamAV"
		}
	}
	return "", nil, ""
}

func cliPrint(s string) { fmt.Println(s) }

func cliMessage(s string, isErr bool) {
	if isErr {
		fmt.Fprintln(os.Stderr, s)
		return
	}
	fmt.Println(s)
}
