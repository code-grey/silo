package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// RunConfig holds the validated configuration for container execution
type RunConfig struct {
	Image       string
	Volumes     []string
	Workdir     string
	MemoryLimit string
	PIDsLimit   string
	Timeout     time.Duration
	CPUs        float64
	AllowRoot   bool
	AllowNet    bool
	NoSeccomp   bool
	Init        bool
	EnvVars     []string
	PayloadArgs []string
}

// parseMemorySize converts human-readable memory strings (e.g. "512k", "128m", "1g") into byte count strings.
func parseMemorySize(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", fmt.Errorf("memory limit cannot be empty")
	}

	var multiplier float64 = 1
	numPart := s
	switch {
	case strings.HasSuffix(s, "gb"):
		multiplier = 1024 * 1024 * 1024
		numPart = strings.TrimSuffix(s, "gb")
	case strings.HasSuffix(s, "g"):
		multiplier = 1024 * 1024 * 1024
		numPart = strings.TrimSuffix(s, "g")
	case strings.HasSuffix(s, "mb"):
		multiplier = 1024 * 1024
		numPart = strings.TrimSuffix(s, "mb")
	case strings.HasSuffix(s, "m"):
		multiplier = 1024 * 1024
		numPart = strings.TrimSuffix(s, "m")
	case strings.HasSuffix(s, "kb"):
		multiplier = 1024
		numPart = strings.TrimSuffix(s, "kb")
	case strings.HasSuffix(s, "k"):
		multiplier = 1024
		numPart = strings.TrimSuffix(s, "k")
	case strings.HasSuffix(s, "b"):
		multiplier = 1
		numPart = strings.TrimSuffix(s, "b")
	}

	val, err := strconv.ParseFloat(strings.TrimSpace(numPart), 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return "", fmt.Errorf("invalid memory limit %q (examples: 512k, 128m, 1g)", raw)
	}

	bytesVal := int64(val * multiplier)
	if bytesVal <= 0 {
		return "", fmt.Errorf("memory limit %q must be > 0 bytes", raw)
	}
	return strconv.FormatInt(bytesVal, 10), nil
}

// parsePIDsLimit validates the process ceiling count (positive integer or "max").
func parsePIDsLimit(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "max" {
		return "max", nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return "", fmt.Errorf("invalid --pids limit %q (must be positive integer or 'max')", raw)
	}
	return strconv.Itoa(n), nil
}

// parseTimeout validates wall-clock execution timeout durations (e.g. "2s", "500ms").
func parseTimeout(raw string) (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid timeout %q (examples: 2s, 500ms, 1m)", raw)
	}
	return d, nil
}

// parseCPUs validates CPU bandwidth quotas in core units (e.g. 0.5, 1.5, 2).
func parseCPUs(raw string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("invalid --cpus value %q (must be > 0, e.g. 0.5, 1.5)", raw)
	}
	return v, nil
}

// nextFlagValue extracts a flag's value from either `--flag=val` or the following argument `--flag val`.
func nextFlagValue(args []string, idx int, key, inlineVal string, hasEq bool) (string, int, error) {
	if hasEq {
		if inlineVal == "" {
			return "", idx, fmt.Errorf("flag %s requires a non-empty value", key)
		}
		return inlineVal, idx, nil
	}
	if idx+1 >= len(args) {
		return "", idx, fmt.Errorf("flag %s requires a value", key)
	}
	return args[idx+1], idx + 1, nil
}

// parseVolumeArg parses and validates a volume string (e.g. ".", "./data:/data:ro", "/host:/container")
func parseVolumeArg(vol string) (string, error) {
	parts := strings.Split(vol, ":")
	if len(parts) == 0 || parts[0] == "" {
		return "", fmt.Errorf("invalid volume specification %q", vol)
	}
	if len(parts) > 3 {
		return "", fmt.Errorf("invalid volume specification %q (expected host[:container[:ro|rw]])", vol)
	}

	hostPath := parts[0]
	if hostPath == "." {
		if cwd, err := os.Getwd(); err == nil {
			hostPath = cwd
		}
	} else if abs, err := filepath.Abs(hostPath); err == nil {
		hostPath = abs
	}

	containerPath := "/workspace"
	mode := "rw"
	if len(parts) >= 2 && parts[1] != "" {
		containerPath = parts[1]
		if !filepath.IsAbs(containerPath) {
			containerPath = "/" + containerPath
		}
	}
	if len(parts) >= 3 && parts[2] != "" {
		switch parts[2] {
		case "ro", "rw":
			mode = parts[2]
		default:
			return "", fmt.Errorf("invalid volume mode %q in %q (allowed: ro, rw)", parts[2], vol)
		}
	}

	return fmt.Sprintf("%s:%s:%s", hostPath, containerPath, mode), nil
}

// isExplicitVolumeArg reports whether the token following `-v` should be consumed as a volume spec.
func isExplicitVolumeArg(next string) bool {
	if strings.Contains(next, ":") || next == "." {
		return true
	}
	if !strings.HasPrefix(next, "-") {
		if info, err := os.Stat(next); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

// mapHostPayloadToVolume maps a host file inside a bind-mounted volume to its in-container path.
func mapHostPayloadToVolume(hostPayload string, volumes []string) (string, bool) {
	absPayload, err := filepath.Abs(hostPayload)
	if err != nil {
		return "", false
	}
	for _, spec := range volumes {
		parts := strings.Split(spec, ":")
		if len(parts) < 2 {
			continue
		}
		hostVol := filepath.Clean(parts[0])
		containerVol := filepath.Clean("/" + parts[1])
		rel, err := filepath.Rel(hostVol, absPayload)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if rel == "." {
			return containerVol, true
		}
		return filepath.ToSlash(filepath.Join(containerVol, rel)), true
	}
	return "", false
}

// parseRunConfig extracts and validates flags from the command line arguments
func parseRunConfig(args []string) (*RunConfig, error) {
	cfg := &RunConfig{}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			cfg.PayloadArgs = args[i+1:]
			break
		}
		if !strings.HasPrefix(arg, "-") {
			cfg.PayloadArgs = args[i:]
			break
		}

		key, inlineVal, hasEq := strings.Cut(arg, "=")
		switch key {
		case "--image":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			cfg.Image = val
			i = nextIdx
		case "-w", "--workdir":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			cfg.Workdir = val
			i = nextIdx
		case "-m", "--memory":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			memBytes, err := parseMemorySize(val)
			if err != nil {
				return nil, err
			}
			cfg.MemoryLimit = memBytes
			i = nextIdx
		case "--pids":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			pidsVal, err := parsePIDsLimit(val)
			if err != nil {
				return nil, err
			}
			cfg.PIDsLimit = pidsVal
			i = nextIdx
		case "-t", "--timeout":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			d, err := parseTimeout(val)
			if err != nil {
				return nil, err
			}
			cfg.Timeout = d
			i = nextIdx
		case "--cpus":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			cpus, err := parseCPUs(val)
			if err != nil {
				return nil, err
			}
			cfg.CPUs = cpus
			i = nextIdx
		case "--allow-root":
			cfg.AllowRoot = true
		case "--net":
			cfg.AllowNet = true
		case "--no-seccomp":
			cfg.NoSeccomp = true
		case "--init":
			cfg.Init = true
		case "-e", "--env":
			val, nextIdx, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return nil, err
			}
			if !strings.Contains(val, "=") {
				if hostVal, ok := os.LookupEnv(val); ok {
					cfg.EnvVars = append(cfg.EnvVars, val+"="+hostVal)
				}
			} else {
				envKey, _, _ := strings.Cut(val, "=")
				if envKey == "" {
					return nil, fmt.Errorf("invalid environment variable %q", val)
				}
				cfg.EnvVars = append(cfg.EnvVars, val)
			}
			i = nextIdx
		case "-v", "--volume":
			if hasEq {
				v, err := parseVolumeArg(inlineVal)
				if err != nil {
					return nil, err
				}
				cfg.Volumes = append(cfg.Volumes, v)
			} else if i+1 < len(args) && isExplicitVolumeArg(args[i+1]) {
				i++
				v, err := parseVolumeArg(args[i])
				if err != nil {
					return nil, err
				}
				cfg.Volumes = append(cfg.Volumes, v)
			} else {
				if cwd, err := os.Getwd(); err == nil {
					cfg.Volumes = append(cfg.Volumes, fmt.Sprintf("%s:/workspace:rw", cwd))
				}
			}
		default:
			return nil, fmt.Errorf("unknown run flag: %s", arg)
		}
	}

	if len(cfg.PayloadArgs) == 0 {
		return nil, fmt.Errorf("no command or payload specified to run")
	}

	// Auto-default working directory to /workspace if a volume is mounted to /workspace
	if cfg.Workdir == "" && len(cfg.Volumes) > 0 {
		for _, v := range cfg.Volumes {
			if strings.Contains(v, ":/workspace:") {
				cfg.Workdir = "/workspace"
				break
			}
		}
	}

	return cfg, nil
}

// newContainerCmd builds the isolated child process command with namespaces, UID/GID maps, overlay env, and sync pipes.
func newContainerCmd(childArgs []string, overlay *OverlayFS, cfg *RunConfig, readyW, goR *os.File, logTee io.Writer) *exec.Cmd {
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, childArgs...)...)

	cloneFlags := uintptr(syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS | cloneNewIPC)
	if !cfg.AllowNet {
		cloneFlags |= syscall.CLONE_NEWNET
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: cloneFlags,
		Pdeathsig:  syscall.SIGKILL,
	}

	if os.Geteuid() != 0 {
		Thought("UserNamespace", "Unprivileged execution detected: enabling CLONE_NEWUSER with host UID %d ➔ container UID 0 mapping", os.Getuid())
		cmd.SysProcAttr.Cloneflags |= syscall.CLONE_NEWUSER
		cmd.SysProcAttr.UidMappings = []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getuid(), Size: 1},
		}
		cmd.SysProcAttr.GidMappings = []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getgid(), Size: 1},
		}
		cmd.SysProcAttr.GidMappingsEnableSetgroups = false
	}

	// Pass only internal SILO_* bootstrap settings and explicit -e/--env vars (never leak host os.Environ).
	cmd.Env = []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"SILO_INSTANCE=" + overlay.InstanceDir,
		"SILO_LOWER=" + overlay.LowerDir,
		"SILO_UPPER=" + overlay.UpperDir,
		"SILO_WORK=" + overlay.WorkDir,
		"SILO_MERGED=" + overlay.MergedDir,
		"SILO_SYNC=1",
	}
	if cfg.NoSeccomp {
		cmd.Env = append(cmd.Env, "SILO_NO_SECCOMP=1")
	}
	if cfg.Init {
		cmd.Env = append(cmd.Env, "SILO_INIT=1")
	}
	if cfg.AllowNet {
		cmd.Env = append(cmd.Env, "SILO_NET=1")
	}
	for idx, kv := range cfg.EnvVars {
		cmd.Env = append(cmd.Env, fmt.Sprintf("SILO_PASS_ENV_%d=%s", idx, kv))
	}

	if len(cfg.Volumes) > 0 {
		cmd.Env = append(cmd.Env, "SILO_VOLUMES="+strings.Join(cfg.Volumes, ";"))
		Thought("Storage", "Volume mount configured: %s", strings.Join(cfg.Volumes, ", "))
	}
	if cfg.Workdir != "" {
		cmd.Env = append(cmd.Env, "SILO_WORKDIR="+cfg.Workdir)
		Thought("Storage", "Target working directory: '%s'", cfg.Workdir)
	}

	cmd.ExtraFiles = []*os.File{readyW, goR}
	cmd.Stdin = os.Stdin
	if logTee != nil {
		cmd.Stdout = io.MultiWriter(os.Stdout, logTee)
		cmd.Stderr = io.MultiWriter(os.Stderr, logTee)
	} else {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	return cmd
}

func run(cfg *RunConfig) (code int) {
	// Record how the run ended, whichever path returns.
	var pid int
	var started, interrupted, timedOut bool
	defer func() {
		if timedOut {
			return
		}
		saveExitEvent(pid, exitReason(code, started, interrupted))
	}()

	if os.Geteuid() == 0 && !cfg.AllowRoot {
		fmt.Fprintln(os.Stderr, "Silo Error: Refusing to run container payload as root (UID 0 disables CLONE_NEWUSER user-namespace isolation).")
		fmt.Fprintln(os.Stderr, "Run 'silo' without sudo, or pass '--allow-root' if you explicitly intend unisolated root execution.")
		return 1
	}

	targetPayload := cfg.PayloadArgs[0]

	// Phase 1: Pre-Flight Runtime Detection
	inspection := InspectPayload(targetPayload)
	targetImage := inspection.RecommendedImage
	if cfg.Image != "" {
		targetImage = cfg.Image
		Thought("PreFlight", "Explicit image specified by user: '%s' (payload: %s)", targetImage, inspection.Reason)
	} else {
		Thought("PreFlight", "Payload analysis: %s ➔ Selected image '%s'", inspection.Reason, targetImage)
	}

	// Phase 2: Ensure Image is cached or pulled/synthesized
	baseRootfs, err := EnsureImage(targetImage)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Silo Error: Failed to resolve rootfs for '%s': %v\n", targetImage, err)
		return 1
	}

	// Phase 3: Setup Ephemeral OverlayFS Layer
	Thought("Storage", "Preparing ephemeral OverlayFS workspace on host...")
	overlay, err := PrepareOverlay(baseRootfs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Silo Error: Failed to prepare overlayfs: %v\n", err)
		return 1
	}
	defer func() {
		Thought("Storage", "Purging ephemeral OverlayFS layer (%s)...", overlay.InstanceDir)
		_ = overlay.Cleanup()
	}()

	childArgs := append([]string{}, cfg.PayloadArgs...)

	// Phase 4: Payload Resolution (map into mounted volume, or inject host file into ephemeral upperdir)
	if info, err := os.Stat(targetPayload); err == nil && !info.IsDir() {
		if mappedPath, inVol := mapHostPayloadToVolume(targetPayload, cfg.Volumes); inVol {
			childArgs[0] = mappedPath
		} else {
			// Resolve absolute symlinks (e.g. Alpine /bin/sh -> /bin/busybox) inside baseRootfs,
			// never against the host filesystem, so hosts lacking /bin/busybox don't overwrite the container shell.
			inRootfs := filepath.IsAbs(targetPayload) && !strings.HasPrefix(targetPayload, ".") && rootfsFileExists(baseRootfs, targetPayload)
			if !inRootfs {
				injectedPath, err := overlay.InjectPayload(targetPayload)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Silo Error: Failed to inject host payload '%s': %v\n", targetPayload, err)
					return 1
				}
				Thought("Payload", "Ingested host file '%s' into ephemeral upperdir (%s) — host directory remains 100%% private", targetPayload, injectedPath)
				childArgs[0] = injectedPath
			}
		}
	}

	// Auto-wrap scripts/bytecode with detected interpreter unless the caller already invokes that interpreter.
	if len(inspection.Runner) > 0 && len(childArgs) > 0 && filepath.Base(childArgs[0]) != filepath.Base(inspection.Runner[0]) {
		childArgs = append(append([]string{}, inspection.Runner...), childArgs...)
		Thought("Runner", "Auto-wrapping execution with interpreter: %s", strings.Join(childArgs, " "))
	}

	readyR, readyW, err := os.Pipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Silo Error: Failed to create sync pipe: %v\n", err)
		return 1
	}
	goR, goW, err := os.Pipe()
	if err != nil {
		_ = readyR.Close()
		_ = readyW.Close()
		fmt.Fprintf(os.Stderr, "Silo Error: Failed to create sync pipe: %v\n", err)
		return 1
	}

	var logPath string
	var logFile *os.File
	var logTee io.Writer
	if !isInteractiveTTY() || os.Getenv("SILO_TEE_LOG") == "1" {
		if err := os.MkdirAll(GetLogsDir(), 0700); err == nil {
			candidatePath := filepath.Join(GetLogsDir(), filepath.Base(overlay.InstanceDir)+".log")
			if lf, err := os.OpenFile(candidatePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600); err == nil {
				logPath = candidatePath
				logFile = lf
				logTee = &lockedWriter{w: lf, maxBytes: 10 << 20}
			}
		}
	}
	if logFile != nil {
		defer func() {
			_ = logFile.Close()
			if !started {
				_ = os.Remove(logPath)
				return
			}
			pruneOldLogs(GetLogsDir(), maxRetainedLogs)
		}()
	}

	cmd := newContainerCmd(childArgs, overlay, cfg, readyW, goR, logTee)

	Thought("Namespaces", "Spawning container supervisor with CLONE_NEWUTS | CLONE_NEWPID | CLONE_NEWNS...")
	if err := cmd.Start(); err != nil {
		if os.IsPermission(err) && os.Geteuid() != 0 {
			if offerRootlessAutoFix() {
				cmd = newContainerCmd(childArgs, overlay, cfg, readyW, goR, logTee)
				err = cmd.Start()
			}
		}
		if err != nil {
			_ = readyR.Close()
			_ = readyW.Close()
			_ = goR.Close()
			_ = goW.Close()
			fmt.Fprintf(os.Stderr, "Error running the run command - %s\n", err)
			return 1
		}
	}
	_ = readyW.Close()
	_ = goR.Close()
	pid = cmd.Process.Pid
	fmt.Fprintf(os.Stderr, "Silo: Container booted successfully (Host PID: %d)\n", cmd.Process.Pid)

	limits := resolveCgroupConfig(cfg)
	limits.LogPath = logPath
	Thought("Cgroups v2", "Allocating cgroup (mem=%sB, pids=%s, cpus=%.2f) for host PID %d...", limits.MemoryLimitBytes, limits.PIDsLimit, limits.CPUs, cmd.Process.Pid)
	cleanupCgroup, err := setupCgroup(cmd.Process.Pid, limits)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Silo Error: Failed to setup cgroups: %v\n", err)
		if os.Geteuid() != 0 {
			fmt.Fprintln(os.Stderr, "Tip: Run 'silo wrench' to inspect Cgroups v2 delegation and systemd user slice readiness.")
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = readyR.Close()
		_ = goW.Close()
		return 1
	}
	defer func() {
		Thought("Cgroups v2", "Destroying cgroup for host PID %d...", cmd.Process.Pid)
		cleanupCgroup()
	}()

	cgroupDir := filepath.Join(GetCgroupBaseDir(), fmt.Sprintf("silo-%d", cmd.Process.Pid))
	var timeoutStr string
	if cfg.Timeout > 0 {
		timeoutStr = cfg.Timeout.String()
	}
	saveContainerState(ContainerState{
		PID:              cmd.Process.Pid,
		StartTicks:       readProcStartTicks(cmd.Process.Pid),
		Image:            targetImage,
		Payload:          targetPayload,
		Args:             cfg.PayloadArgs,
		StartedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		CgroupDir:        cgroupDir,
		InstanceDir:      overlay.InstanceDir,
		LowerDir:         overlay.LowerDir,
		UpperDir:         overlay.UpperDir,
		MergedDir:        overlay.MergedDir,
		LogPath:          logPath,
		MemoryLimitBytes: limits.MemoryLimitBytes,
		PIDsLimit:        limits.PIDsLimit,
		CPUsLimit:        limits.CPUs,
		Timeout:          timeoutStr,
	})
	defer removeContainerState(cmd.Process.Pid)

	sigChan := make(chan os.Signal, 2)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	var timeoutCh <-chan time.Time
	if cfg.Timeout > 0 {
		Thought("Limits", "Enforcing execution timeout: %v", cfg.Timeout)
		timer := time.NewTimer(cfg.Timeout)
		defer timer.Stop()
		timeoutCh = timer.C
	}

	// Wait for child to finish Go runtime setup + pivot_root under active signal/timeout guards.
	type readyRes struct {
		n   int
		err error
	}
	readyCh := make(chan readyRes, 1)
	go func() {
		buf := make([]byte, 1)
		n, err := readyR.Read(buf)
		readyCh <- readyRes{n: n, err: err}
	}()

	select {
	case res := <-readyCh:
		if res.err != nil || res.n != 1 {
			fmt.Fprintln(os.Stderr, "Silo Error: Container child aborted before completing pre-exec handshake")
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			_ = readyR.Close()
			_ = goW.Close()
			return 1
		}
	case <-timeoutCh:
		timedOut = true
		fmt.Fprintf(os.Stderr, "\nSilo: Execution timeout reached (%v) during container setup. Terminating PID %d...\n", cfg.Timeout, cmd.Process.Pid)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = readyR.Close()
		_ = goW.Close()
		reportTimeout(cmd.Process.Pid, cfg.Timeout, limits)
		return 124
	case sig := <-sigChan:
		interrupted = true
		fmt.Fprintf(os.Stderr, "\nSilo: Intercepted %v during container setup. Terminating PID %d...\n", sig, cmd.Process.Pid)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = readyR.Close()
		_ = goW.Close()
		return 130
	}

	if err := applyFinalPIDsLimit(cmd.Process.Pid, limits); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Error: %v\n", err)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = readyR.Close()
		_ = goW.Close()
		return 1
	}
	// Measure payload execution monotonically from pre-exec release until cmd.Wait() returns.
	execStart := time.Now()
	_, _ = goW.Write([]byte{1})
	started = true
	_ = readyR.Close()
	_ = goW.Close()

	done := make(chan error, 1)

	go func() {
		done <- cmd.Wait()
	}()

	var cmdErr error

	select {
	case cmdErr = <-done:
		if cmdErr != nil {
			fmt.Fprintf(os.Stderr, "Silo: Container exited with error: %v\n", cmdErr)
		} else {
			fmt.Fprintln(os.Stderr, "Silo: Container exited cleanly.")
		}

	case <-timeoutCh:
		timedOut = true
		fmt.Fprintf(os.Stderr, "\nSilo: Execution timeout reached (%v). Terminating container PID %d...\n", cfg.Timeout, cmd.Process.Pid)
		_ = cmd.Process.Kill()
		<-done
		elapsed := time.Since(execStart)
		reportTimeout(cmd.Process.Pid, cfg.Timeout, limits)
		writeExecutionSummaryIPC(collectExecutionSummary(cgroupDir, 124, elapsed))
		return 124

	case sig := <-sigChan:
		interrupted = true
		fmt.Fprintf(os.Stderr, "\nSilo: Intercepted %v. Proxying SIGTERM to container PID %d...\n", sig, cmd.Process.Pid)

		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			fmt.Fprintf(os.Stderr, "Silo Error: Failed to signal container: %v\n", err)
		}

		select {
		case cmdErr = <-done:
			fmt.Fprintln(os.Stderr, "Silo: Container safely terminated.")
		case <-time.After(10 * time.Second):
			fmt.Fprintln(os.Stderr, "Silo: Timeout reached (10s). Force killing container (SIGKILL)...")
			_ = cmd.Process.Kill()
			cmdErr = <-done
		case <-sigChan:
			fmt.Fprintln(os.Stderr, "\nSilo: Second signal intercepted. Force killing container (SIGKILL)...")
			_ = cmd.Process.Kill()
			cmdErr = <-done
		}
	}

	elapsed := time.Since(execStart)

	logCPUStats(cmd.Process.Pid, limits)

	catastrophe := inspectCgroup(cmd.Process.Pid, limits)
	exitCode := 0
	if cmdErr != nil {
		if exitError, ok := cmdErr.(*exec.ExitError); ok {
			if ws, ok := exitError.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				exitCode = 128 + int(ws.Signal())
			} else {
				exitCode = exitError.ExitCode()
			}
		} else {
			exitCode = 1
		}
	} else if catastrophe {
		exitCode = 1
	}

	summary := collectExecutionSummary(cgroupDir, exitCode, elapsed)
	writeExecutionSummaryIPC(summary)
	if exitCode == 0 && !interrupted {
		printExecutionSummary(os.Stderr, summary)
	}
	return exitCode
}

const maxRetainedLogs = 50

// pruneOldLogs keeps logs/ bounded on disk by removing the oldest inactive container log files.
func pruneOldLogs(logsDir string, maxRetained int) {
	if logsDir == "" || maxRetained <= 0 {
		return
	}
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		return
	}

	activeLogs := make(map[string]bool)
	for _, snap := range collectLiveContainers() {
		if snap.State.LogPath != "" {
			activeLogs[filepath.Clean(snap.State.LogPath)] = true
		}
	}

	type logEntry struct {
		path    string
		modNano int64
	}
	var inactive []logEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		fullPath := filepath.Clean(filepath.Join(logsDir, e.Name()))
		if activeLogs[fullPath] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		inactive = append(inactive, logEntry{path: fullPath, modNano: info.ModTime().UnixNano()})
	}
	if len(inactive) <= maxRetained {
		return
	}
	sort.Slice(inactive, func(i, j int) bool {
		if inactive[i].modNano != inactive[j].modNano {
			return inactive[i].modNano < inactive[j].modNano
		}
		return inactive[i].path < inactive[j].path
	})
	for i := 0; i < len(inactive)-maxRetained; i++ {
		_ = os.Remove(inactive[i].path)
	}
}
