package bmap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type ProbeVerdict string

const (
	VerdictOK      ProbeVerdict = "ok"
	VerdictError   ProbeVerdict = "error"
	VerdictTimeout ProbeVerdict = "timeout"
	VerdictSkipped ProbeVerdict = "skipped"
)

type ProbeEntry struct {
	Key       string       `json:"key"`
	Label     string       `json:"label"`
	TxHex     string       `json:"tx"`
	RxHex     string       `json:"rx,omitempty"`
	Verdict   ProbeVerdict `json:"verdict"`
	ErrorCode *uint8       `json:"errorCode,omitempty"`
	ElapsedMs int64        `json:"elapsedMs"`
	Detail    string       `json:"detail,omitempty"`
}

type ProbeReport struct {
	mu      sync.RWMutex
	entries []ProbeEntry
}

func NewProbeReport() *ProbeReport {
	return &ProbeReport{}
}

func (r *ProbeReport) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = nil
}

func (r *ProbeReport) Record(e ProbeEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, e)
}

func (r *ProbeReport) Counts() (okN, errN, timeoutN, skipN int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, e := range r.entries {
		switch e.Verdict {
		case VerdictOK:
			okN++
		case VerdictError:
			errN++
		case VerdictTimeout:
			timeoutN++
		case VerdictSkipped:
			skipN++
		}
	}
	return
}

func (r *ProbeReport) Snapshot() []ProbeEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ProbeEntry, len(r.entries))
	copy(out, r.entries)
	return out
}

func (r *ProbeReport) FormatSummary(modelName, profileID, transportKind string) string {
	entries := r.Snapshot()
	okN, errN, toN, skN := r.Counts()
	var b strings.Builder
	fmt.Fprintf(&b, "=== Connector for Bose 1.0 Capability Probe Report ===\n")
	fmt.Fprintf(&b, "Generated: %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "Model: %s (profile=%s, transport=%s)\n", modelName, profileID, transportKind)
	fmt.Fprintf(&b, "Summary: ok=%d error=%d timeout=%d skipped=%d\n\n", okN, errN, toN, skN)
	for _, e := range entries {
		errPart := ""
		if e.ErrorCode != nil {
			errPart = fmt.Sprintf(" err=%s(%d)", ErrorName(*e.ErrorCode), *e.ErrorCode)
		}
		fmt.Fprintf(&b, "[%-7s] %-6s %-18s %4dms%s tx=%s rx=%s %s\n",
			e.Verdict, e.Key, e.Label, e.ElapsedMs, errPart, e.TxHex, e.RxHex, e.Detail)
	}
	return b.String()
}

// Persistent JSONL rolling diagnostics logger (1 MiB per file, 10 MiB / 7 days max, atomic append).
type DiagEvent struct {
	Timestamp string `json:"timestamp"`
	RunID     string `json:"runId"`
	Stage     string `json:"stage"` // A..I
	Level     string `json:"level"`
	Event     string `json:"event"`
	Detail    string `json:"detail"`
}

type DiagLogger struct {
	mu          sync.Mutex
	dir         string
	runID       string
	curFile     string
	curBytes    int64
	writeFails  int
	memFallback []DiagEvent
}

const (
	maxDiagFileBytes  = 1 << 20        // 1 MiB
	maxDiagTotalBytes = 10 << 20       // 10 MiB
	maxDiagAge        = 7 * 24 * time.Hour
)

func NewDiagLogger(baseDir string) *DiagLogger {
	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	d := &DiagLogger{
		dir:   filepath.Join(baseDir, "diagnostics", "logs"),
		runID: runID,
	}
	if baseDir != "" {
		_ = os.MkdirAll(d.dir, 0o700)
		d.pruneLocked()
	}
	d.Log("A", "info", "startup", "diagnostics logger initialized")
	return d
}

func (d *DiagLogger) Log(stage, level, event, detail string) {
	ev := DiagEvent{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		RunID:     d.runID,
		Stage:     stage,
		Level:     level,
		Event:     event,
		Detail:    detail,
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.dir == "" {
		d.pushFallbackLocked(ev)
		return
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return
	}
	line = append(line, '\n')
	if d.curFile == "" || d.curBytes+int64(len(line)) > maxDiagFileBytes {
		d.curFile = filepath.Join(d.dir, fmt.Sprintf("diag-%d.jsonl", time.Now().UnixNano()))
		d.curBytes = 0
	}
	f, err := os.OpenFile(d.curFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		d.writeFails++
		d.pushFallbackLocked(ev)
		return
	}
	n, werr := f.Write(line)
	_ = f.Close()
	if werr != nil {
		d.writeFails++
		d.pushFallbackLocked(ev)
		return
	}
	d.curBytes += int64(n)
}

func (d *DiagLogger) pushFallbackLocked(ev DiagEvent) {
	if len(d.memFallback) >= 256 {
		d.memFallback = d.memFallback[1:]
	}
	d.memFallback = append(d.memFallback, ev)
}

func (d *DiagLogger) pruneLocked() {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return
	}
	type fileMeta struct {
		path string
		mod  time.Time
		size int64
	}
	var files []fileMeta
	cutoff := time.Now().Add(-maxDiagAge)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		p := filepath.Join(d.dir, e.Name())
		info, ierr := e.Info()
		if ierr != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(p)
			continue
		}
		files = append(files, fileMeta{path: p, mod: info.ModTime(), size: info.Size()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.After(files[j].mod) })
	var total int64
	for _, fm := range files {
		total += fm.size
		if total > maxDiagTotalBytes {
			_ = os.Remove(fm.path)
		}
	}
}

func (d *DiagLogger) Dump(probeHeader string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var b strings.Builder
	if probeHeader != "" {
		b.WriteString(probeHeader)
		b.WriteString("\n")
	}
	health := "ok"
	if d.writeFails > 0 {
		health = "write-failed"
	}
	fmt.Fprintf(&b, "=== Persistent Diagnostics Log (runId=%s health=%s writeFails=%d) ===\n", d.runID, health, d.writeFails)
	if d.dir != "" {
		entries, err := os.ReadDir(d.dir)
		if err == nil {
			sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
			badLines := 0
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
					continue
				}
				f, ferr := os.Open(filepath.Join(d.dir, e.Name()))
				if ferr != nil {
					continue
				}
				sc := bufio.NewScanner(f)
				for sc.Scan() {
					txt := strings.TrimSpace(sc.Text())
					if txt == "" {
						continue
					}
					var check DiagEvent
					if json.Unmarshal([]byte(txt), &check) != nil {
						badLines++
						continue
					}
					b.WriteString(txt)
					b.WriteByte('\n')
				}
				_ = f.Close()
			}
			if badLines > 0 {
				fmt.Fprintf(&b, "# skipped_corrupt_tail_lines=%d\n", badLines)
			}
		}
	}
	if len(d.memFallback) > 0 {
		b.WriteString("=== Memory Fallback Buffer ===\n")
		for _, ev := range d.memFallback {
			if raw, err := json.Marshal(ev); err == nil {
				b.Write(raw)
				b.WriteByte('\n')
			}
		}
	}
	return b.String()
}
