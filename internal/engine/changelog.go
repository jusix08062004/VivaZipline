package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ReleaseNoteEntry represents a single published GitHub Release changelog entry.
type ReleaseNoteEntry struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	URL     string   `json:"url"`
	NotesEn []string `json:"notesEn,omitempty"`
	NotesRu []string `json:"notesRu,omitempty"`
}

// NotesForLang returns localized release bullet items for lang (Russian/CIS -> NotesRu, else NotesEn).
func (r ReleaseNoteEntry) NotesForLang(lang string) []string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ru", "uk", "be", "kk", "ky", "uz", "tk", "tt", "az":
		if len(r.NotesRu) > 0 {
			return r.NotesRu
		}
		return r.NotesEn
	default:
		if len(r.NotesEn) > 0 {
			return r.NotesEn
		}
		return r.NotesRu
	}
}

var (
	releasesAPI = "https://api.github.com/repos/jusix08062004/VivaZipline/releases?per_page=30"

	releasesCacheMu sync.Mutex
	releasesCached  []ReleaseNoteEntry
	releasesFetched time.Time

	changelogJunkLineRe = regexp.MustCompile(`(?i)(\bAGENTS\.md\b|\.github/workflows|Manager\.loop|ShellExecuteW|MainActivity\.kt|ci\.yml|release\.yml|deploy-web\.yml|viva vet|go vet)`)
)

type ghReleaseListItem struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	PublishedAt string `json:"published_at"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	Draft       bool   `json:"draft"`
}

// FetchReleaseChangelog returns release history from GitHub Releases (cached for 15 minutes
// in memory and persisted to dataDir/releases_cache.json when available).
func FetchReleaseChangelog(ctx context.Context, dataDir string) ([]ReleaseNoteEntry, error) {
	releasesCacheMu.Lock()
	if len(releasesCached) > 0 && time.Since(releasesFetched) < 15*time.Minute {
		out := append([]ReleaseNoteEntry(nil), releasesCached...)
		releasesCacheMu.Unlock()
		return out, nil
	}
	releasesCacheMu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return loadCachedReleases(dataDir), err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VivaZipline/"+AppVersion)

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		cached := loadCachedReleases(dataDir)
		if len(cached) > 0 {
			return cached, nil
		}
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		cached := loadCachedReleases(dataDir)
		if len(cached) > 0 {
			return cached, nil
		}
		return nil, errors.New("releases API returned HTTP " + resp.Status)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return loadCachedReleases(dataDir), err
	}

	var items []ghReleaseListItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return loadCachedReleases(dataDir), err
	}

	entries := make([]ReleaseNoteEntry, 0, len(items))
	for _, it := range items {
		if it.Draft || strings.TrimSpace(it.TagName) == "" {
			continue
		}
		date := ""
		if len(it.PublishedAt) >= 10 {
			date = it.PublishedAt[:10]
		}
		en, ru := parseBilingualReleaseNotes(it.Body)
		if len(en) == 0 && len(ru) == 0 {
			continue
		}
		ver := strings.TrimSpace(it.TagName)
		if !strings.HasPrefix(ver, "v") {
			ver = "v" + ver
		}
		entries = append(entries, ReleaseNoteEntry{
			Version: ver,
			Date:    date,
			URL:     it.HTMLURL,
			NotesEn: en,
			NotesRu: ru,
		})
	}

	if len(entries) > 0 {
		releasesCacheMu.Lock()
		releasesCached = append([]ReleaseNoteEntry(nil), entries...)
		releasesFetched = time.Now()
		releasesCacheMu.Unlock()
		saveCachedReleases(dataDir, entries)
	}
	return entries, nil
}

func parseBilingualReleaseNotes(body string) (en, ru []string) {
	section := ""
	var fallback []string
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		low := strings.ToLower(line)
		if strings.HasPrefix(low, "## ") {
			switch {
			case strings.Contains(low, "english"):
				section = "en"
			case strings.Contains(low, "рус") || strings.Contains(low, "russian"):
				section = "ru"
			default:
				section = "other"
			}
			continue
		}
		if strings.HasPrefix(low, "**full changelog**") || strings.HasPrefix(low, "---") {
			continue
		}
		clean := strings.TrimLeft(line, "-*• ")
		clean = strings.TrimSpace(clean)
		if clean == "" || changelogJunkLineRe.MatchString(clean) {
			continue
		}
		// Strip markdown bold markers for crisp UI text rendering.
		clean = strings.ReplaceAll(clean, "**", "")
		switch section {
		case "en":
			en = append(en, clean)
		case "ru":
			ru = append(ru, clean)
		default:
			if section == "" {
				fallback = append(fallback, clean)
			}
		}
	}
	if len(en) == 0 && len(ru) == 0 && len(fallback) > 0 {
		en = fallback
	}
	return en, ru
}

func loadCachedReleases(dataDir string) []ReleaseNoteEntry {
	releasesCacheMu.Lock()
	if len(releasesCached) > 0 {
		out := append([]ReleaseNoteEntry(nil), releasesCached...)
		releasesCacheMu.Unlock()
		return out
	}
	releasesCacheMu.Unlock()

	if strings.TrimSpace(dataDir) == "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(dataDir, "releases_cache.json"))
	if err != nil {
		return nil
	}
	var out []ReleaseNoteEntry
	if err := json.Unmarshal(b, &out); err != nil || len(out) == 0 {
		return nil
	}
	return out
}

func saveCachedReleases(dataDir string, entries []ReleaseNoteEntry) {
	if strings.TrimSpace(dataDir) == "" || len(entries) == 0 {
		return
	}
	if b, err := json.Marshal(entries); err == nil {
		_ = os.WriteFile(filepath.Join(dataDir, "releases_cache.json"), b, 0o600)
	}
}
