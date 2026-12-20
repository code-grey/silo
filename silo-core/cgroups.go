package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultMemoryLimitBytes = "52428800" // 50 MB
	defaultPIDsLimit        = "50"       // Max 50 processes
	cpuPeriodUS             = 100000     // 100ms CFS bandwidth period
)

// CgroupConfig holds resolved Cgroups v2 limits for a container instance.
type CgroupConfig struct {
	MemoryLimitBytes string
	PIDsLimit        string
	CPUs             float64
	LogPath          string
}

// resolveCgroupConfig fills unset RunConfig resource fields with safe runtime defaults.
func resolveCgroupConfig(cfg *RunConfig) CgroupConfig {
	mem := defaultMemoryLimitBytes
	if cfg != nil && cfg.MemoryLimit != "" {
		mem = cfg.MemoryLimit
	}
	pids := defaultPIDsLimit
	if cfg != nil && cfg.PIDsLimit != "" {
		pids = cfg.PIDsLimit
	}
	var cpus float64
	if cfg != nil && cfg.CPUs > 0 {
		cpus = cfg.CPUs
	}
	return CgroupConfig{
		MemoryLimitBytes: mem,
		PIDsLimit:        pids,
		CPUs:             cpus,
	}
}

// formatCPUMaxQuota converts a fractional core limit into Cgroups v2 `cpu.max` format (`<quota> <period>`).
func formatCPUMaxQuota(cpus float64) string {
	quota := int64(cpus * float64(cpuPeriodUS))
	if quota < 1000 {
		quota = 1000 // Linux kernel minimum cpu.max quota is 1000 usec
	}
	return fmt.Sprintf("%d %d", quota, cpuPeriodUS)
}

// CrashReport is the machine-readable post-mortem record saved on container crashes
type CrashReport struct {
	Timestamp        string  `json:"timestamp"`
	ContainerPID     int     `json:"container_pid"`
	FailureReason    string  `json:"failure_reason"`
	MemoryLimitBytes string  `json:"memory_limit_bytes"`
	PeakMemoryBytes  string  `json:"peak_memory_bytes"`
	OOMKills         int     `json:"oom_kills"`
	LimitHitMax      string  `json:"limit_hit_max,omitempty"`
	PIDsLimit        string  `json:"pids_limit,omitempty"`
	PIDsMaxHits      int     `json:"pids_max_hits,omitempty"`
	CPUsLimit        float64 `json:"cpus_limit,omitempty"`
	TimeoutDuration  string  `json:"timeout_duration,omitempty"`
	CPUUsageUsec     int64   `json:"cpu_usage_usec,omitempty"`
	CPUThrottledNr   int64   `json:"cpu_throttled_nr,omitempty"`
	CPUThrottledUsec int64   `json:"cpu_throttled_usec,omitempty"`
	LogPath          string  `json:"log_path,omitempty"`
}

// GetRuntimeDir returns a private user-isolated directory for ephemeral instances, state, logs, and crashes.
// Prefers SILO_RUNTIME_DIR, then $XDG_RUNTIME_DIR/silo (mode 0700), falling back to /tmp/silo-<uid>.
func GetRuntimeDir() string {
	if dir := os.Getenv("SILO_RUNTIME_DIR"); dir != "" {
		return dir
	}
	if os.Geteuid() != 0 {
		if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
			return filepath.Join(xdg, "silo")
		}
	} else if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		if u, err := user.Lookup(sudoUser); err == nil {
			runDir := fmt.Sprintf("/run/user/%s", u.Uid)
			if st, err := os.Stat(runDir); err == nil && st.IsDir() {
				return filepath.Join(runDir, "silo")
			}
			return fmt.Sprintf("/tmp/silo-%s", u.Uid)
		}
	}
	return fmt.Sprintf("/tmp/silo-%d", os.Getuid())
}

// GetCgroupBaseDir returns the base Cgroups v2 hierarchy path.
// For root: /sys/fs/cgroup
// For unprivileged user: the delegated user service slice
func GetCgroupBaseDir() string {
	if os.Geteuid() == 0 {
		return "/sys/fs/cgroup"
	}
	userSlice := fmt.Sprintf("/sys/fs/cgroup/user.slice/user-%d.slice/user@%d.service", os.Getuid(), os.Getuid())
	if _, err := os.Stat(userSlice); err == nil {
		return userSlice
	}
	userSliceSimple := fmt.Sprintf("/sys/fs/cgroup/user.slice/user-%d.slice", os.Getuid())
	if _, err := os.Stat(userSliceSimple); err == nil {
		return userSliceSimple
	}
	return "/sys/fs/cgroup"
}

// ensureSubtreeControllers ensures base cgroup exports cpu, memory, and pids to children
func ensureSubtreeControllers() {
	subtreePath := filepath.Join(GetCgroupBaseDir(), "cgroup.subtree_control")
	data, err := os.ReadFile(subtreePath)
	if err != nil {
		return
	}
	present := make(map[string]bool)
	for _, field := range strings.Fields(string(data)) {
		present[field] = true
	}
	var toEnable []string
	for _, ctrl := range []string{"cpu", "memory", "pids"} {
		if !present[ctrl] {
			toEnable = append(toEnable, "+"+ctrl)
		}
	}
	if len(toEnable) > 0 {
		_ = os.WriteFile(subtreePath, []byte(strings.Join(toEnable, " ")), 0644)
	}
}

func setupCgroup(pid int, limits CgroupConfig) (func(), error) {
	ensureSubtreeControllers()

	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", pid))

	// 1. Create per-container cgroup directory
	if err := os.MkdirAll(cgroupDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cgroup directory: %w", err)
	}

	cleanup := func() {
		// Kill all remaining processes in the cgroup (Linux 5.14+)
		_ = os.WriteFile(filepath.Join(cgroupDir, "cgroup.kill"), []byte("1"), 0644)
		for _, delay := range []time.Duration{2, 5, 10, 25, 50} {
			time.Sleep(delay * time.Millisecond)
			err := os.Remove(cgroupDir)
			if err == nil || os.IsNotExist(err) {
				return
			}
		}
	}

	// 2. Set memory limit (default 50 MB or custom -m/--memory)
	if err := os.WriteFile(filepath.Join(cgroupDir, "memory.max"), []byte(limits.MemoryLimitBytes), 0644); err != nil {
		cleanup()
		return nil, fmt.Errorf("failed to set memory.max: %w", err)
	}

	// Disable swap escape and kill the whole cgroup together on OOM
	_ = os.WriteFile(filepath.Join(cgroupDir, "memory.swap.max"), []byte("0"), 0644)
	_ = os.WriteFile(filepath.Join(cgroupDir, "memory.oom.group"), []byte("1"), 0644)

	// 3. Set pids limit with a temporary initialization floor (>= 32) so Go child runtime
	// threads can finish pivot_root before applyFinalPIDsLimit clamps to exact limits.PIDsLimit.
	initPids := limits.PIDsLimit
	if n, err := strconv.Atoi(limits.PIDsLimit); err == nil && n < 32 {
		initPids = "32"
	}
	if err := os.WriteFile(filepath.Join(cgroupDir, "pids.max"), []byte(initPids), 0644); err != nil {
		cleanup()
		return nil, fmt.Errorf("failed to set pids.max: %w", err)
	}

	// 4. Set optional CPU bandwidth limit via cpu.max (--cpus)
	if limits.CPUs > 0 {
		quotaVal := formatCPUMaxQuota(limits.CPUs)
		if err := os.WriteFile(filepath.Join(cgroupDir, "cpu.max"), []byte(quotaVal), 0644); err != nil {
			cleanup()
			return nil, fmt.Errorf("failed to set cpu.max (%s): %w", quotaVal, err)
		}
	}

	// 5. Attach container PID to cgroup.procs
	procsPath := filepath.Join(cgroupDir, "cgroup.procs")
	if err := os.WriteFile(procsPath, []byte(strconv.Itoa(pid)), 0644); err != nil {
		cleanup()
		return nil, fmt.Errorf("failed to attach pid to cgroup.procs: %w", err)
	}

	return cleanup, nil
}

// applyFinalPIDsLimit clamps pids.max to the exact configured value right before child syscall.Exec.
func applyFinalPIDsLimit(pid int, limits CgroupConfig) error {
	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", pid))
	if err := os.WriteFile(filepath.Join(cgroupDir, "pids.max"), []byte(limits.PIDsLimit), 0644); err != nil {
		return fmt.Errorf("failed to clamp pids.max to %s: %w", limits.PIDsLimit, err)
	}
	return nil
}

// saveCrashReport persists the structured post-mortem JSON to the user's runtime crash directory
func saveCrashReport(report CrashReport) {
	if filePath, err := writeCrashReport(report); err == nil {
		Thought("CrashDump", "Saved structured crash report to %s", filePath)
	}
}

const maxCrashReports = 200

// parseCrashFilenameUnix extracts the unix seconds timestamp from "crash-<unix>-<pid>.json".
func parseCrashFilenameUnix(name string) (int64, bool) {
	if !strings.HasPrefix(name, "crash-") || !strings.HasSuffix(name, ".json") {
		return 0, false
	}
	trimmed := strings.TrimSuffix(strings.TrimPrefix(name, "crash-"), ".json")
	idx := strings.IndexByte(trimmed, '-')
	if idx <= 0 {
		return 0, false
	}
	ts, err := strconv.ParseInt(trimmed[:idx], 10, 64)
	if err != nil {
		return 0, false
	}
	return ts, true
}

// writeCrashReport is saveCrashReport without the trace line, for use inside the TUI.
func writeCrashReport(report CrashReport) (string, error) {
	crashesDir := filepath.Join(GetRuntimeDir(), "crashes")
	if err := os.MkdirAll(crashesDir, 0700); err != nil {
		return "", err
	}

	fileName := fmt.Sprintf("crash-%d-%d.json", time.Now().Unix(), report.ContainerPID)
	filePath := filepath.Join(crashesDir, fileName)

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return filePath, err
	}

	// Keep crashes/ bounded on disk (newest maxCrashReports files retained).
	if entries, err := os.ReadDir(crashesDir); err == nil {
		type crashFile struct {
			name string
			ts   int64
		}
		var files []crashFile
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if ts, ok := parseCrashFilenameUnix(e.Name()); ok {
				files = append(files, crashFile{name: e.Name(), ts: ts})
			}
		}
		if len(files) > maxCrashReports {
			sort.Slice(files, func(i, j int) bool {
				if files[i].ts != files[j].ts {
					return files[i].ts < files[j].ts
				}
				return files[i].name < files[j].name
			})
			for i := 0; i < len(files)-maxCrashReports; i++ {
				_ = os.Remove(filepath.Join(crashesDir, files[i].name))
			}
		}
	}

	return filePath, nil
}

// readKeyValueFile parses whitespace-delimited `key value` files such as memory.events, pids.events, and cpu.stat.
func readKeyValueFile(path string) map[string]string {
	result := make(map[string]string)
	data, err := os.ReadFile(path)
	if err != nil {
		return result
	}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Fields(line)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}
	return result
}

// ExecutionSummary captures final per-execution cgroup and timing metrics after
// the container child exits and before cgroup teardown. Pointer fields remain nil
// (JSON null, CLI "N/A") when the underlying kernel metric is unavailable.
//
// Measurement boundary: ElapsedMs is measured with Go's monotonic clock from the
// pre-exec release handshake (just before signalling the child to invoke syscall.Exec)
// until cmd.Wait() returns. It excludes image resolution, OverlayFS setup, and
// namespace/cgroup creation before release, and includes process exit cleanup
// prior to wait(2) returning.
type ExecutionSummary struct {
	ExitCode         int     `json:"exit_code"`
	ElapsedMs        float64 `json:"elapsed_ms"`
	MemoryPeakBytes  *int64  `json:"memory_peak_bytes"`
	CPUUsageUsec     *int64  `json:"cpu_usage_usec"`
	CPUUserUsec      *int64  `json:"cpu_user_usec"`
	CPUSystemUsec    *int64  `json:"cpu_system_usec"`
	CPUThrottledNr   *int64  `json:"cpu_throttled_nr"`
	CPUThrottledUsec *int64  `json:"cpu_throttled_usec"`
}

// cpuStatDetails preserves presence/absence of individual cpu.stat counters.
type cpuStatDetails struct {
	UsageUsec     *int64
	UserUsec      *int64
	SystemUsec    *int64
	ThrottledNr   *int64
	ThrottledUsec *int64
}

func parseOptionalNonNegInt64(raw string) *int64 {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v < 0 {
		return nil
	}
	return &v
}

// readPeakMemoryBytes reads memory.peak as bytes, returning nil if missing or invalid.
func readPeakMemoryBytes(cgroupDir string) *int64 {
	if cgroupDir == "" {
		return nil
	}
	peakData, err := os.ReadFile(filepath.Join(cgroupDir, "memory.peak"))
	if err != nil {
		return nil
	}
	return parseOptionalNonNegInt64(string(peakData))
}

// readPeakMemory reads memory.peak for a container cgroup, returning "N/A" if unavailable.
func readPeakMemory(cgroupDir string) string {
	peak := readPeakMemoryBytes(cgroupDir)
	if peak == nil {
		return "N/A"
	}
	return strconv.FormatInt(*peak, 10)
}

// readCPUStatDetails reads cpu.stat counters without fabricating zeros for missing keys.
func readCPUStatDetails(cgroupDir string) cpuStatDetails {
	if cgroupDir == "" {
		return cpuStatDetails{}
	}
	stats := readKeyValueFile(filepath.Join(cgroupDir, "cpu.stat"))
	if len(stats) == 0 {
		return cpuStatDetails{}
	}
	return cpuStatDetails{
		UsageUsec:     parseOptionalNonNegInt64(stats["usage_usec"]),
		UserUsec:      parseOptionalNonNegInt64(stats["user_usec"]),
		SystemUsec:    parseOptionalNonNegInt64(stats["system_usec"]),
		ThrottledNr:   parseOptionalNonNegInt64(stats["nr_throttled"]),
		ThrottledUsec: parseOptionalNonNegInt64(stats["throttled_usec"]),
	}
}

// readCPUStatMetrics extracts CPU usage and CFS throttling counters from cpu.stat.
func readCPUStatMetrics(cgroupDir string) (usageUsec, nrThrottled, throttledUsec int64) {
	d := readCPUStatDetails(cgroupDir)
	if d.UsageUsec != nil {
		usageUsec = *d.UsageUsec
	}
	if d.ThrottledNr != nil {
		nrThrottled = *d.ThrottledNr
	}
	if d.ThrottledUsec != nil {
		throttledUsec = *d.ThrottledUsec
	}
	return usageUsec, nrThrottled, throttledUsec
}

// collectExecutionSummary gathers final per-execution resource metrics from the
// container cgroup before teardown. Missing metrics stay nil (never zero-filled).
func collectExecutionSummary(cgroupDir string, exitCode int, elapsed time.Duration) ExecutionSummary {
	if elapsed < 0 {
		elapsed = 0
	}
	elapsedMs := math.Round(float64(elapsed.Nanoseconds())/1e3) / 1e3
	cpu := readCPUStatDetails(cgroupDir)
	return ExecutionSummary{
		ExitCode:         exitCode,
		ElapsedMs:        elapsedMs,
		MemoryPeakBytes:  readPeakMemoryBytes(cgroupDir),
		CPUUsageUsec:     cpu.UsageUsec,
		CPUUserUsec:      cpu.UserUsec,
		CPUSystemUsec:    cpu.SystemUsec,
		CPUThrottledNr:   cpu.ThrottledNr,
		CPUThrottledUsec: cpu.ThrottledUsec,
	}
}

func formatOptionalBytes(b *int64) string {
	if b == nil {
		return "N/A"
	}
	return formatBytes(*b)
}

func formatDurationUsec(usec int64) string {
	if usec < 1000 {
		return fmt.Sprintf("%d µs", usec)
	}
	return fmt.Sprintf("%.2f ms", float64(usec)/1000.0)
}

func formatOptionalUsec(u *int64) string {
	if u == nil {
		return "N/A"
	}
	return formatDurationUsec(*u)
}

func formatOptionalThrottle(nr, dur *int64) string {
	if nr == nil && dur == nil {
		return "N/A"
	}
	nrStr := "N/A"
	if nr != nil {
		nrStr = fmt.Sprintf("%dx", *nr)
	}
	return fmt.Sprintf("%s (%s)", nrStr, formatOptionalUsec(dur))
}

// formatExecutionSummary renders a compact single-line human-readable resource summary.
func formatExecutionSummary(sum ExecutionSummary) string {
	return fmt.Sprintf(
		"Silo: Summary | exit=%d | elapsed=%.2f ms | mem_peak=%s | cpu=%s (user %s, sys %s) | throttled=%s",
		sum.ExitCode,
		sum.ElapsedMs,
		formatOptionalBytes(sum.MemoryPeakBytes),
		formatOptionalUsec(sum.CPUUsageUsec),
		formatOptionalUsec(sum.CPUUserUsec),
		formatOptionalUsec(sum.CPUSystemUsec),
		formatOptionalThrottle(sum.CPUThrottledNr, sum.CPUThrottledUsec),
	)
}

func printExecutionSummary(w io.Writer, sum ExecutionSummary) {
	if w == nil {
		return
	}
	_, _ = fmt.Fprintln(w, formatExecutionSummary(sum))
}

const summaryIPCEnv = "SILO_SUMMARY_FD"

// writeExecutionSummaryIPC writes the structured JSON ExecutionSummary to the dedicated
// anonymous pipe fd provided by `silo serve`. It never falls back to stdout/stderr or logs.
func writeExecutionSummaryIPC(sum ExecutionSummary) {
	raw := strings.TrimSpace(os.Getenv(summaryIPCEnv))
	if raw == "" {
		return
	}
	fd, err := strconv.Atoi(raw)
	if err != nil || fd < 3 {
		return
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return
	}
	f := os.NewFile(uintptr(fd), "silo-summary-ipc")
	if f == nil {
		return
	}
	defer f.Close()
	data, err := json.Marshal(sum)
	if err != nil {
		return
	}
	_, _ = f.Write(append(data, '\n'))
}

// logCPUStats prints Cgroups v2 cpu.stat telemetry to stderr when CPU limits are active.
func logCPUStats(pid int, limits CgroupConfig) {
	if limits.CPUs <= 0 {
		return
	}
	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", pid))
	stats := readKeyValueFile(filepath.Join(cgroupDir, "cpu.stat"))
	if len(stats) == 0 {
		return
	}
	Thought("Cgroups v2", "CPU telemetry (quota %.2f cores): usage=%sµs (user=%sµs, sys=%sµs), throttled=%sx (%sµs)",
		limits.CPUs, stats["usage_usec"], stats["user_usec"], stats["system_usec"], stats["nr_throttled"], stats["throttled_usec"])
}

// reportTimeout emits a TIME_LIMIT_EXCEEDED catastrophe post-mortem and structured JSON crash dump.
func reportTimeout(pid int, timeout time.Duration, limits CgroupConfig) {
	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", pid))
	peakStr := readPeakMemory(cgroupDir)
	usageUsec, nrThrottled, throttledUsec := readCPUStatMetrics(cgroupDir)

	fmt.Fprintln(os.Stderr, "\n================== SILO CATASTROPHE POST-MORTEM ==================")
	fmt.Fprintln(os.Stderr, "CRITICAL: Container exceeded wall-clock timeout (TIME_LIMIT_EXCEEDED)!")
	fmt.Fprintf(os.Stderr, "• Timeout Limit : %v\n", timeout)
	fmt.Fprintf(os.Stderr, "• Peak Memory   : %s bytes\n", peakStr)
	if usageUsec > 0 {
		fmt.Fprintf(os.Stderr, "• CPU Consumed  : %d µs (throttled %d times / %d µs)\n", usageUsec, nrThrottled, throttledUsec)
	}
	fmt.Fprintln(os.Stderr, "==================================================================")

	saveCrashReport(CrashReport{
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
		ContainerPID:     pid,
		FailureReason:    "TIME_LIMIT_EXCEEDED",
		MemoryLimitBytes: limits.MemoryLimitBytes,
		PeakMemoryBytes:  peakStr,
		PIDsLimit:        limits.PIDsLimit,
		CPUsLimit:        limits.CPUs,
		TimeoutDuration:  timeout.String(),
		CPUUsageUsec:     usageUsec,
		CPUThrottledNr:   nrThrottled,
		CPUThrottledUsec: throttledUsec,
		LogPath:          limits.LogPath,
	})
}

// inspectCgroup analyzes cgroup events and prints a diagnostic post-mortem before teardown.
// Returns true if a resource catastrophe (OOM kill or PID ceiling breach) was recorded.
func inspectCgroup(pid int, limits CgroupConfig) bool {
	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", pid))

	events := readKeyValueFile(filepath.Join(cgroupDir, "memory.events"))
	if len(events) == 0 {
		return false
	}

	peakStr := readPeakMemory(cgroupDir)
	usageUsec, nrThrottled, throttledUsec := readCPUStatMetrics(cgroupDir)

	oomKillsCount, _ := strconv.Atoi(events["oom_kill"])
	if oomKillsCount > 0 {
		maxHits := events["max"]
		memBytesInt, _ := strconv.ParseInt(limits.MemoryLimitBytes, 10, 64)
		fmt.Fprintln(os.Stderr, "\n================== SILO CATASTROPHE POST-MORTEM ==================")
		fmt.Fprintln(os.Stderr, "CRITICAL: Container was terminated by the Linux OOM Killer!")
		fmt.Fprintf(os.Stderr, "• Failure Cause : Memory ceiling exceeded (%s bytes / %s)\n", limits.MemoryLimitBytes, formatBytes(memBytesInt))
		fmt.Fprintf(os.Stderr, "• Peak Memory   : %s bytes\n", peakStr)
		fmt.Fprintf(os.Stderr, "• OOM Kills     : %d\n", oomKillsCount)
		if maxHits != "" {
			fmt.Fprintf(os.Stderr, "• Limit Hit Max : %s times\n", maxHits)
		}
		fmt.Fprintln(os.Stderr, "==================================================================")

		saveCrashReport(CrashReport{
			Timestamp:        time.Now().UTC().Format(time.RFC3339),
			ContainerPID:     pid,
			FailureReason:    "OUT_OF_MEMORY_KILL",
			MemoryLimitBytes: limits.MemoryLimitBytes,
			PeakMemoryBytes:  peakStr,
			OOMKills:         oomKillsCount,
			LimitHitMax:      maxHits,
			CPUsLimit:        limits.CPUs,
			CPUUsageUsec:     usageUsec,
			CPUThrottledNr:   nrThrottled,
			CPUThrottledUsec: throttledUsec,
			LogPath:          limits.LogPath,
		})
		return true
	}

	// 2. Check PIDs events (Fork bomb protection)
	pidsEvents := readKeyValueFile(filepath.Join(cgroupDir, "pids.events"))
	pidsHits, _ := strconv.Atoi(pidsEvents["max"])
	if pidsHits > 0 {
		fmt.Fprintln(os.Stderr, "\n================== SILO CATASTROPHE POST-MORTEM ==================")
		fmt.Fprintln(os.Stderr, "WARNING: Process creation limit was breached (Fork Bomb Prevention)!")
		fmt.Fprintf(os.Stderr, "• Process Limit : %s max processes\n", limits.PIDsLimit)
		fmt.Fprintf(os.Stderr, "• Breached Count: %d times fork() failed\n", pidsHits)
		fmt.Fprintln(os.Stderr, "==================================================================")

		saveCrashReport(CrashReport{
			Timestamp:        time.Now().UTC().Format(time.RFC3339),
			ContainerPID:     pid,
			FailureReason:    "PID_LIMIT_BREACHED",
			PIDsLimit:        limits.PIDsLimit,
			PIDsMaxHits:      pidsHits,
			PeakMemoryBytes:  peakStr,
			MemoryLimitBytes: limits.MemoryLimitBytes,
			CPUsLimit:        limits.CPUs,
			CPUUsageUsec:     usageUsec,
			CPUThrottledNr:   nrThrottled,
			CPUThrottledUsec: throttledUsec,
			LogPath:          limits.LogPath,
		})
		return true
	}
	return false
}
