package engine

import (
	"context"
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"vivazipline/internal/filename"
)

// Shared folders (Google Drive, OneDrive, Yandex Disk, pCloud, MEGA, Pixeldrain, Catbox albums): the
// Add dialog lists the files in one like a metalink's, to download all of them (keeping the folders,
// inside a folder named after the shared one) or just one. Each file becomes a download of its own, with a link that resolves to
// that file, so it resumes like any share link.

type cloudFile struct {
	Path string // inside the shared folder, "/" between folders
	Size int64  // -1 when the service doesn't say
	URL  string // a link to just this file
}

type cloudFolder struct {
	Service string
	Name    string
	Files   []cloudFile
	More    bool // the list was cut short (too many files, or folders too deep)
}

const (
	maxFolderFiles = 2000
	maxFolderDepth = 8
)

var errNotFolder = errors.New("not a shared folder")

// listCloudFolder lists a shared folder's files; errNotFolder for a link to a single file.
func listCloudFolder(ctx context.Context, raw string) (*cloudFolder, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errNotFolder
	}
	switch cloudService(raw) {
	case "Google Drive":
		if gdriveFolderID(u) != "" {
			return gdriveFolder(ctx, u)
		}
	case "OneDrive":
		return onedriveFolder(ctx, raw)
	case "Yandex Disk":
		return yandexFolder(ctx, raw)
	case "pCloud":
		return pcloudFolder(ctx, raw)
	case "MEGA":
		return megaFolder(ctx, raw)
	case "Pixeldrain":
		return pixeldrainFolder(ctx, raw)
	case "Catbox":
		return catboxFolder(ctx, raw)
	}
	return nil, errNotFolder
}

// Folders the Add dialog has listed, so adding doesn't list them again.
var folderCache = struct {
	sync.Mutex
	m map[string]folderEntry
}{m: map[string]folderEntry{}}

type folderEntry struct {
	f  *cloudFolder
	at time.Time
}

func cacheCloudFolder(u string, f *cloudFolder) {
	folderCache.Lock()
	defer folderCache.Unlock()
	for k, e := range folderCache.m {
		if time.Since(e.at) > 30*time.Minute {
			delete(folderCache.m, k)
		}
	}
	folderCache.m[u] = folderEntry{f, time.Now()}
}

func cachedCloudFolder(u string) *cloudFolder {
	folderCache.Lock()
	defer folderCache.Unlock()
	if e, ok := folderCache.m[u]; ok && time.Since(e.at) < 30*time.Minute {
		return e.f
	}
	return nil
}

// CloudFolderProbe describes a shared folder's files for the Add dialog.
type CloudFolderProbe struct {
	Name     string           `json:"name"`
	Size     int64            `json:"size"`
	Category string           `json:"category"`
	Dir      string           `json:"dir"`
	Service  string           `json:"service"`
	More     bool             `json:"more,omitempty"`
	Files    []CloudFileProbe `json:"files"`
}

// CloudFileProbe is one file inside a shared folder probe.
type CloudFileProbe struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// ProbeCloudFolder resolves a shared folder URL into its file listing.
func (m *Manager) ProbeCloudFolder(ctx context.Context, rawURL string) (*CloudFolderProbe, error) {
	cf, err := listCloudFolder(ctx, rawURL)
	if err == nil && len(cf.Files) == 0 {
		err = errors.New("the shared folder is empty")
	}
	if err != nil {
		return nil, err
	}
	cacheCloudFolder(rawURL, cf)
	list := make([]CloudFileProbe, 0, len(cf.Files))
	var total int64
	known := true
	for _, f := range cf.Files {
		list = append(list, CloudFileProbe{Name: f.Path, Size: f.Size})
		if f.Size >= 0 {
			total += f.Size
		} else {
			known = false
		}
	}
	if !known {
		total = -1
	}
	name, one := folderName(cf), filename.Clean(path.Base(cf.Files[0].Path))
	m.mu.Lock()
	cat := "General"
	if len(cf.Files) == 1 {
		cat = m.categoryFor(one)
	}
	dir := m.dirFor(cat)
	m.mu.Unlock()
	if len(cf.Files) == 1 {
		name = one
	}
	return &CloudFolderProbe{
		Name:     name,
		Size:     total,
		Category: cat,
		Dir:      dir,
		Service:  cf.Service,
		More:     cf.More,
		Files:    list,
	}, nil
}

// AddCloudFolder adds a shared folder's files (one, or all with MetaFile -1). All of them go into a
// folder named after the shared one, with its folders inside.
func (m *Manager) AddCloudFolder(r AddReq, cf *cloudFolder) []*Download {
	pick := cf.Files
	if r.MetaFile >= 0 && r.MetaFile < len(cf.Files) {
		pick = cf.Files[r.MetaFile : r.MetaFile+1]
	}
	base := r.Dir
	if base == "" {
		m.mu.Lock()
		base = m.dirFor("General")
		m.mu.Unlock()
	}
	var out []*Download
	for _, f := range pick {
		rr := r
		rr.Meta, rr.URL, rr.Size, rr.Mirrors = false, f.URL, f.Size, nil
		if len(pick) > 1 {
			rr.Name, rr.Checksum = path.Base(f.Path), ""
			rr.Dir = filepath.Join(append([]string{base}, folderParts(folderName(cf)+"/"+path.Dir(f.Path))...)...)
		} else {
			if rr.Name == "" {
				rr.Name = path.Base(f.Path)
			}
			rr.Dir = base
		}
		out = append(out, m.Add(rr))
	}
	return out
}

// folderName is the shared folder's name as a folder on this computer.
func folderName(cf *cloudFolder) string {
	if n := filename.CleanOrEmpty(cf.Name); n != "" {
		return n
	}
	return cf.Service
}

// folderParts turns a path inside a shared folder into safe folder names (no "..", nothing a
// system forbids).
func folderParts(p string) []string {
	var out []string
	for _, s := range strings.Split(p, "/") {
		if s = filename.CleanOrEmpty(s); s != "" && s != "." && s != ".." {
			out = append(out, s)
		}
	}
	return out
}

// AddCloudFolderSelection adds selected indices (or all files when indices is nil) from a shared cloud folder URL.
func (m *Manager) AddCloudFolderSelection(ctx context.Context, rawURL string, r AddReq, indices []int) ([]*Download, error) {
	cf := cachedCloudFolder(rawURL)
	if cf == nil {
		var err error
		cf, err = listCloudFolder(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if len(cf.Files) == 0 {
			return nil, errors.New("that shared folder is empty")
		}
		cacheCloudFolder(rawURL, cf)
	}
	if len(cf.Files) == 0 {
		return nil, errors.New("that shared folder is empty")
	}
	subset := &cloudFolder{
		Service: cf.Service,
		Name:    cf.Name,
		More:    cf.More,
	}
	if indices == nil {
		subset.Files = append([]cloudFile(nil), cf.Files...)
	} else {
		seen := make(map[int]bool, len(indices))
		for _, idx := range indices {
			if idx >= 0 && idx < len(cf.Files) && !seen[idx] {
				seen[idx] = true
				subset.Files = append(subset.Files, cf.Files[idx])
			}
		}
	}
	if len(subset.Files) == 0 {
		return nil, errors.New("no files selected")
	}
	r.MetaFile = -1
	out := m.AddCloudFolder(r, subset)
	notifyUIChange()
	return out, nil
}
