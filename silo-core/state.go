package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ContainerState stores live metadata for an active Silo container so daemonless tools
// like `silo mon` can discover, inspect, and control it without a background service.
type ContainerState struct {
	PID              int      `json:"pid"`
	StartTicks       string   `json:"start_ticks,omitempty"`
	Image            string   `json:"image"`
	Payload          string   `json:"payload"`
	Args             []string `json:"args"`
	StartedAt        string   `json:"started_at"`
	CgroupDir        string   `json:"cgroup_dir"`
	InstanceDir      string   `json:"instance_dir"`
	LowerDir         string   `json:"lower_dir"`
	UpperDir         string   `json:"upper_dir"`
	MergedDir        string   `json:"merged_dir"`
	LogPath          string   `json:"log_path,omitempty"`
	MemoryLimitBytes string   `json:"memory_limit_bytes"`
	PIDsLimit        string   `json:"pids_limit"`
	CPUsLimit        float64  `json:"cpus_limit,omitempty"`
	Timeout          string   `json:"timeout,omitempty"`
}

// LiveContainerSnapshot combines ContainerState with real-time Linux kernel Cgroups v2 & /proc telemetry.
type LiveContainerSnapshot struct {
	State         ContainerState
	Alive         bool
	Frozen        bool
	MemCurrent    int64
	MemPeak       int64
	MemMax        int64
	MemAnon       int64
	MemFile       int64
	MemKernel     int64
	PIDsCurrent   int64
	PIDsMax       int64
	CPUUsageUsec  int64
	CPUUserUsec   int64
	CPUSysUsec    int64
	CPUThrottled  int64
	Namespaces    map[string]string
	ChildProcInfo string
	Uptime        time.Duration
}

// FSEntry represents a single file or directory inside a container's OverlayFS or image rootfs.
type FSEntry struct {
	Name     string
	RelPath  string
	IsDir    bool
	Size     int64
	LayerTag string // "UPPER", "LOWER", "WHITE", "HOST"
}

// lockedWriter synchronizes concurrent writes from os/exec stdout/stderr pipe goroutines
// while enforcing a maximum capture cap so runaway output cannot exhaust host disk.
type lockedWriter struct {
	mu        sync.Mutex
	w         io.Writer
	maxBytes  int64
	written   int64
	truncated bool
}

func (lw *lockedWriter) Write(p []byte) (int, error) {
	lw.mu.Lock()
	defer lw.mu.Unlock()
	if lw.maxBytes > 0 {
		remaining := lw.maxBytes - lw.written
		if remaining <= 0 {
			if !lw.truncated {
				lw.truncated = true
				_, _ = lw.w.Write([]byte("\n[silo] log output truncated (10 MiB limit reached)\n"))
			}
			return len(p), nil
		}
		if int64(len(p)) > remaining {
			_, err := lw.w.Write(p[:remaining])
			lw.written += remaining
			if !lw.truncated {
				lw.truncated = true
				_, _ = lw.w.Write([]byte("\n[silo] log output truncated (10 MiB limit reached)\n"))
			}
			if err != nil {
				return 0, err
			}
			return len(p), nil
		}
	}
	n, err := lw.w.Write(p)
	lw.written += int64(n)
	return n, err
}

// GetStateDir returns the directory holding live container state files.
func GetStateDir() string {
	return filepath.Join(GetRuntimeDir(), "state")
}

// GetLogsDir returns the directory holding captured container output logs.
func GetLogsDir() string {
	return filepath.Join(GetRuntimeDir(), "logs")
}

// saveContainerState persists live metadata for a booted container.
func saveContainerState(state ContainerState) {
	dir := GetStateDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to create state dir %s: %v\n", dir, err)
		return
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to marshal container state: %v\n", err)
		return
	}
	path := filepath.Join(dir, fmt.Sprintf("state-%d.json", state.PID))
	if err := os.WriteFile(path, data, 0600); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to write container state %s: %v\n", path, err)
	}
}

// removeContainerState deletes the live state manifest when a container exits.
func removeContainerState(pid int) {
	if pid <= 0 {
		return
	}
	_ = os.Remove(filepath.Join(GetStateDir(), fmt.Sprintf("state-%d.json", pid)))
}

// isProcessAlive checks whether a host PID still exists and is accessible.
func isProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// readProcStartTicks extracts field 22 (starttime in clock ticks) from /proc/<pid>/stat
// so stale state manifests are never confused with a reused PID.
func readProcStartTicks(pid int) string {
	if pid <= 0 {
		return ""
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return ""
	}
	raw := string(data)
	closeParen := strings.LastIndexByte(raw, ')')
	if closeParen < 0 || closeParen+1 >= len(raw) {
		return ""
	}
	fields := strings.Fields(raw[closeParen+1:])
	// fields[0] is field 3 (state); starttime (field 22) is at index 19.
	if len(fields) <= 19 {
		return ""
	}
	return fields[19]
}

// isContainerProcessMatch checks liveness while guarding against OS PID reuse.
func isContainerProcessMatch(st ContainerState) bool {
	if !isProcessAlive(st.PID) {
		return false
	}
	if st.StartTicks != "" {
		if cur := readProcStartTicks(st.PID); cur == "" || cur != st.StartTicks {
			return false
		}
	}
	if st.CgroupDir != "" && strings.HasPrefix(filepath.Base(st.CgroupDir), "silo-") {
		if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", st.PID)); err == nil {
			if !strings.Contains(string(data), filepath.Base(st.CgroupDir)) {
				return false
			}
		}
	}
	return true
}

// readNamespaces reads /proc/<pid>/ns/* symlink targets (e.g. "pid:[4026532401]").
func readNamespaces(pid int) map[string]string {
	ns := make(map[string]string)
	for _, kind := range []string{"pid", "mnt", "uts", "user", "net", "ipc", "cgroup"} {
		target, err := os.Readlink(fmt.Sprintf("/proc/%d/ns/%s", pid, kind))
		if err == nil {
			ns[kind] = target
		}
	}
	return ns
}

// collectLiveContainers scans active state manifests, prunes dead PIDs, and gathers live kernel metrics.
func collectLiveContainers() []LiveContainerSnapshot {
	dir := GetStateDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var snapshots []LiveContainerSnapshot
	now := time.Now()

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "state-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}
		var st ContainerState
		if err := json.Unmarshal(data, &st); err != nil {
			continue
		}

		// Auto-prune orphaned state manifests if the process vanished or PID was reused.
		if !isContainerProcessMatch(st) {
			_ = os.Remove(fullPath)
			continue
		}

		snap := LiveContainerSnapshot{
			State:      st,
			Alive:      true,
			Namespaces: readNamespaces(st.PID),
		}
		if started, err := time.Parse(time.RFC3339Nano, st.StartedAt); err == nil {
			snap.Uptime = now.Sub(started)
		}

		if st.CgroupDir != "" {
			if cur, err := readTrimmedFile(filepath.Join(st.CgroupDir, "memory.current")); err == nil {
				snap.MemCurrent, _ = strconv.ParseInt(cur, 10, 64)
			}
			if peak, err := readTrimmedFile(filepath.Join(st.CgroupDir, "memory.peak")); err == nil {
				snap.MemPeak, _ = strconv.ParseInt(peak, 10, 64)
			}
			memStats := readKeyValueFile(filepath.Join(st.CgroupDir, "memory.stat"))
			snap.MemAnon, _ = strconv.ParseInt(memStats["anon"], 10, 64)
			snap.MemFile, _ = strconv.ParseInt(memStats["file"], 10, 64)
			snap.MemKernel, _ = strconv.ParseInt(memStats["kernel"], 10, 64)

			if pidsCur, err := readTrimmedFile(filepath.Join(st.CgroupDir, "pids.current")); err == nil {
				snap.PIDsCurrent, _ = strconv.ParseInt(pidsCur, 10, 64)
			}

			if frozen, err := readTrimmedFile(filepath.Join(st.CgroupDir, "cgroup.freeze")); err == nil && frozen == "1" {
				snap.Frozen = true
			}

			cpuStats := readKeyValueFile(filepath.Join(st.CgroupDir, "cpu.stat"))
			snap.CPUUsageUsec, _ = strconv.ParseInt(cpuStats["usage_usec"], 10, 64)
			snap.CPUUserUsec, _ = strconv.ParseInt(cpuStats["user_usec"], 10, 64)
			snap.CPUSysUsec, _ = strconv.ParseInt(cpuStats["system_usec"], 10, 64)
			snap.CPUThrottled, _ = strconv.ParseInt(cpuStats["nr_throttled"], 10, 64)
		}
		snap.MemMax, _ = strconv.ParseInt(st.MemoryLimitBytes, 10, 64)
		snap.PIDsMax, _ = strconv.ParseInt(st.PIDsLimit, 10, 64)

		if comm, err := readTrimmedFile(fmt.Sprintf("/proc/%d/comm", st.PID)); err == nil {
			snap.ChildProcInfo = comm
		}

		snapshots = append(snapshots, snap)
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].State.StartedAt > snapshots[j].State.StartedAt
	})
	return snapshots
}

// collectRecentCrashes reads structured crash post-mortem JSONs newest-first,
// sorting filenames by embedded timestamp before opening files so disk I/O stays bounded by limit.
func collectRecentCrashes(limit int) []CrashReport {
	dir := filepath.Join(GetRuntimeDir(), "crashes")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	type crashEntry struct {
		name string
		ts   int64
		ok   bool
	}
	var candidates []crashEntry
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		ts, ok := parseCrashFilenameUnix(entry.Name())
		candidates = append(candidates, crashEntry{name: entry.Name(), ts: ts, ok: ok})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].ok != candidates[j].ok {
			return candidates[i].ok
		}
		if candidates[i].ts != candidates[j].ts {
			return candidates[i].ts > candidates[j].ts
		}
		return candidates[i].name > candidates[j].name
	})

	var reports []CrashReport
	for _, cand := range candidates {
		if limit > 0 && len(reports) >= limit {
			break
		}
		data, err := os.ReadFile(filepath.Join(dir, cand.name))
		if err != nil {
			continue
		}
		var rep CrashReport
		if err := json.Unmarshal(data, &rep); err == nil {
			reports = append(reports, rep)
		}
	}

	sort.Slice(reports, func(i, j int) bool {
		return reports[i].Timestamp > reports[j].Timestamp
	})
	return reports
}

// sanitizeTerminalText strips ANSI/OSC escape sequences and control bytes from container logs
// so untrusted output rendered inside `silo mon` cannot manipulate the host terminal.
func sanitizeTerminalText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == 0x1b {
			if i+1 < len(s) && s[i+1] == '[' {
				i += 2
				for i < len(s) && !(s[i] >= 0x40 && s[i] <= 0x7e) {
					i++
				}
				continue
			}
			if i+1 < len(s) && s[i+1] == ']' {
				i += 2
				for i < len(s) && s[i] != 0x07 && !(s[i] == '\\' && i > 0 && s[i-1] == 0x1b) {
					i++
				}
				continue
			}
			continue
		}
		if ch < 0x20 && ch != '\n' && ch != '\t' {
			continue
		}
		if ch == 0x7f {
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// readLogTail reads only the trailing 64 KiB window of a container log file and returns up to maxLines lines.
func readLogTail(logPath string, maxLines int) []string {
	if logPath == "" {
		return nil
	}
	f, err := os.Open(logPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	const tailWindow int64 = 64 * 1024
	if info, err := f.Stat(); err == nil && info.Size() > tailWindow {
		_, _ = f.Seek(info.Size()-tailWindow, io.SeekStart)
	}
	data, err := io.ReadAll(io.LimitReader(f, tailWindow))
	if err != nil {
		return nil
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = sanitizeTerminalText(text)
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines
}

// listContainerFS lists directory entries inside a container's OverlayFS upperdir or merged view,
// tagging modified upper-layer files and whiteout deletions without requiring setns.
func listContainerFS(upperDir, mergedRoot, relPath string, upperOnly bool) []FSEntry {
	cleanRel := filepath.Clean("/" + relPath)
	if cleanRel == "/" {
		cleanRel = ""
	}
	sub := strings.TrimPrefix(cleanRel, "/")

	baseDir := mergedRoot
	if upperOnly || baseDir == "" {
		baseDir = upperDir
	}
	if baseDir == "" {
		return nil
	}

	targetDir := filepath.Join(baseDir, sub)
	if !isWithinDir(baseDir, targetDir) {
		return nil
	}
	if err := ensureSafeArchiveAncestors(baseDir, targetDir); err != nil {
		return nil
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil && !upperOnly && upperDir != "" {
		// Fall back to upperDir if /proc/<pid>/root isn't accessible (e.g. non-dumpable or exited).
		targetDir = filepath.Join(upperDir, sub)
		if !isWithinDir(upperDir, targetDir) || ensureSafeArchiveAncestors(upperDir, targetDir) != nil {
			return nil
		}
		entries, err = os.ReadDir(targetDir)
		if err != nil {
			return nil
		}
	} else if err != nil {
		return nil
	}

	out := make([]FSEntry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		childRel := "/" + filepath.ToSlash(filepath.Join(sub, name))
		info, _ := e.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}

		isSym := e.Type()&os.ModeSymlink != 0
		isDir := e.IsDir() && !isSym

		tag := "LOWER"
		if isSym {
			tag = "LINK"
		} else if strings.HasPrefix(name, ".wh.") {
			tag = "WHITE"
		} else if upperDir != "" {
			if _, uErr := os.Stat(filepath.Join(upperDir, sub, name)); uErr == nil {
				tag = "UPPER"
			}
		} else {
			tag = "CACHE"
		}

		out = append(out, FSEntry{
			Name:     name,
			RelPath:  childRel,
			IsDir:    isDir,
			Size:     sz,
			LayerTag: tag,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return out[i].Name < out[j].Name
	})
	return out
}
