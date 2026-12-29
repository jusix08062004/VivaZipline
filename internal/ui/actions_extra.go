package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vivaui/viva/app"
)

func (m *Model) importLinksDialog() {
	if m.Manager == nil {
		return
	}
	t := m.T()
	paths, err := app.OpenFiles(app.OpenFileOptions{
		Title: t.CtxImport,
		Filters: []app.FileFilter{
			{Name: "Downloads (*.json, *.txt, *.ef2)", Pattern: "*.json;*.txt;*.ef2"},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	b, rerr := os.ReadFile(paths[0])
	if rerr != nil {
		m.ShowErrorToast(rerr.Error())
		return
	}
	res, ierr := m.Manager.Import(string(b), "main", false, true)
	if ierr != nil {
		m.ShowErrorToast(ierr.Error())
		return
	}
	m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
	m.ShowSuccessToast(fmt.Sprintf(t.ImportSuccessFmt, res.Added, res.Format))
}

func (m *Model) exportDownloadsDialog(format string) {
	if m.Manager == nil {
		return
	}
	t := m.T()
	data, suggested := m.Manager.Export(format, nil, false)
	title := t.CtxExportJSON
	ext := "json"
	filters := []app.FileFilter{{Name: "JSON (*.json)", Pattern: "*.json"}}
	if format == "txt" {
		title = t.CtxExportLinks
		ext = "txt"
		filters = []app.FileFilter{{Name: "Text (*.txt)", Pattern: "*.txt"}}
	}
	dest, err := app.SaveFile(app.SaveFileOptions{
		Title:            title,
		SuggestedName:    suggested,
		DefaultExtension: ext,
		Filters:          filters,
	})
	if err != nil || strings.TrimSpace(dest) == "" {
		return
	}
	if werr := os.WriteFile(dest, data, 0o600); werr != nil {
		m.ShowErrorToast(werr.Error())
		return
	}
	m.ShowSuccessToast(fmt.Sprintf(t.ExportSuccessFmt, filepath.Base(dest)))
}

func (m *Model) moveDownloadFolderDialog(id string) {
	if m.Manager == nil || id == "" {
		return
	}
	t := m.T()
	dir, err := app.OpenDirectory(app.OpenDirectoryOptions{
		Title: t.MoveFolderTitle,
	})
	if err != nil || strings.TrimSpace(dir) == "" {
		return
	}
	go func() {
		if merr := m.Manager.MoveDownload(id, dir); merr != nil {
			m.Post(func() {
				m.ShowErrorToast(merr.Error())
			})
			return
		}
		m.Post(func() {
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
			m.ShowSuccessToast(t.MoveSuccessToast)
		})
	}()
}

func (m *Model) unpackDownloadNow(id string) {
	if m.Manager == nil || id == "" {
		return
	}
	go func() {
		m.Manager.UnpackNow([]string{id})
		m.Post(func() {
			m.ShowToast(m.T().UnpackStartedToast)
		})
	}()
}

func (m *Model) scanDownloadNow(id string) {
	if m.Manager == nil || id == "" {
		return
	}
	go func() {
		m.Manager.ScanNow([]string{id})
		m.Post(func() {
			m.ShowToast(m.T().ScanStartedToast)
		})
	}()
}

func (m *Model) setProfilePref(id string) {
	if m.Manager == nil {
		return
	}
	go func() {
		if err := m.Manager.SetProfile(id); err != nil {
			m.Post(func() { m.ShowErrorToast(err.Error()) })
			return
		}
		m.Post(func() {
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
		})
	}()
}

func (m *Model) carryOnQuota(id string) {
	if m.Manager == nil || id == "" {
		return
	}
	go func() {
		if err := m.Manager.QuotaCarryOn(id); err != nil {
			m.Post(func() { m.ShowErrorToast(err.Error()) })
			return
		}
		m.Post(func() {
			m.RefreshFromSnapshot(m.Manager.Snapshot(nil))
		})
	}()
}

func (m *Model) toggleTorrentShare(id string, currentlySeeding bool) {
	if m.Manager == nil || id == "" {
		return
	}
	go func() {
		if currentlySeeding {
			m.Manager.StopSharing(id)
		} else if err := m.Manager.ShareAgain(id); err != nil {
			m.Post(func() { m.ShowErrorToast(err.Error()) })
			return
		}
		m.Post(func() {
			m.refreshDetailTorrent()
			m.ShowToast(m.T().TorShareToggled)
		})
	}()
}

func isArchiveFileName(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	for _, ext := range []string{".zip", ".tar", ".tar.gz", ".tgz", ".tar.bz2", ".tbz2", ".tar.xz", ".txz"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

func (m *Model) applyDownloadSpeedLimit(id string, kb int) {
	if m.Manager == nil || id == "" {
		return
	}
	if kb < 0 {
		kb = 0
	}
	m.Manager.SetDownloadSpeedLimit(id, kb)
}
