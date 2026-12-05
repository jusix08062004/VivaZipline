package engine

import (
	"fmt"
	"sync"
	"time"
)

const (
	maxSpeedSamples = 60
	maxConnLogLines = 120
)

// ConnLogEntry records one connection, retry, mirror, or status event for a download.
type ConnLogEntry struct {
	Time    time.Time
	Level   string // "info", "warn", "error"
	Message string
}

// DownloadMetrics stores a rolling speed history and connection log for one download.
type DownloadMetrics struct {
	mu           sync.Mutex
	speedHistory []float32 // KB/s or B/s samples (we store bytes/sec as float32)
	logs         []ConnLogEntry
	lastSample   time.Time
}

type metricsRegistry struct {
	mu        sync.Mutex
	perDL     map[string]*DownloadMetrics
	globalSpd []float32
	lastGlob  time.Time
}

var metrics = &metricsRegistry{
	perDL: make(map[string]*DownloadMetrics),
}

func (r *metricsRegistry) forID(id string) *DownloadMetrics {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.perDL[id]
	if m == nil {
		m = &DownloadMetrics{}
		r.perDL[id] = m
	}
	return m
}

// AppendConnLog records a connection or worker event for download id.
func AppendConnLog(id, level, format string, args ...any) {
	if id == "" {
		return
	}
	msg := fmt.Sprintf(format, args...)
	dm := metrics.forID(id)
	dm.mu.Lock()
	dm.logs = append(dm.logs, ConnLogEntry{
		Time:    time.Now(),
		Level:   level,
		Message: msg,
	})
	if len(dm.logs) > maxConnLogLines {
		dm.logs = dm.logs[len(dm.logs)-maxConnLogLines:]
	}
	dm.mu.Unlock()
}

// RecordSpeedSamples captures per-download and total speed points at most once per 500ms.
func RecordSpeedSamples(snap Snapshot) {
	now := time.Now()
	metrics.mu.Lock()
	if now.Sub(metrics.lastGlob) >= 500*time.Millisecond {
		metrics.lastGlob = now
		metrics.globalSpd = appendSample(metrics.globalSpd, float32(snap.TotalSpeed))
	}
	metrics.mu.Unlock()

	for i := range snap.Downloads {
		dl := &snap.Downloads[i]
		if dl.Status != StDownloading && dl.Status != StConnecting {
			continue
		}
		dm := metrics.forID(dl.ID)
		dm.mu.Lock()
		if now.Sub(dm.lastSample) >= 500*time.Millisecond {
			dm.lastSample = now
			dm.speedHistory = appendSample(dm.speedHistory, float32(dl.Speed))
		}
		dm.mu.Unlock()
	}
}

func appendSample(dst []float32, v float32) []float32 {
	dst = append(dst, v)
	if len(dst) > maxSpeedSamples {
		dst = dst[len(dst)-maxSpeedSamples:]
	}
	return dst
}

// SpeedHistory returns a copy of the rolling speed samples (bytes/sec) for a download (or global if id == "").
func SpeedHistory(id string) []float32 {
	if id == "" {
		metrics.mu.Lock()
		out := append([]float32(nil), metrics.globalSpd...)
		metrics.mu.Unlock()
		return out
	}
	dm := metrics.forID(id)
	dm.mu.Lock()
	out := append([]float32(nil), dm.speedHistory...)
	dm.mu.Unlock()
	return out
}

// ConnLogs returns a copy of connection log entries for download id.
func ConnLogs(id string) []ConnLogEntry {
	if id == "" {
		return nil
	}
	dm := metrics.forID(id)
	dm.mu.Lock()
	out := append([]ConnLogEntry(nil), dm.logs...)
	dm.mu.Unlock()
	return out
}

// ForgetMetrics removes cached metrics when a download is deleted.
func ForgetMetrics(id string) {
	metrics.mu.Lock()
	delete(metrics.perDL, id)
	metrics.mu.Unlock()
}
