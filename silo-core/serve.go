package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web/index.html
var serveIndexHTML []byte

//go:embed web/logo.jpg
var serveLogoJPG []byte

const (
	maxServeBodyBytes   = 1 << 20 // 1 MiB
	maxServeOutputBytes = 1 << 20 // 1 MiB captured stdout/stderr per HTTP run
	maxServeTimeout     = 60 * time.Second
)

// ServeConfig holds flags for `silo serve`.
type ServeConfig struct {
	Addr           string
	Token          string
	MaxConcurrent  int
	DefaultTimeout time.Duration
	DefaultMemory  string
}

type serveRunRequest struct {
	Image   string   `json:"image"`
	Code    string   `json:"code"`
	Command []string `json:"command"`
	Args    []string `json:"args"`
	Stdin   string   `json:"stdin"`
	Memory  string   `json:"memory"`
	PIDs    string   `json:"pids"`
	CPUs    float64  `json:"cpus"`
	Timeout string   `json:"timeout"`
	Net     bool     `json:"net"`
	Init    bool     `json:"init"`
}

type serveRunResponse struct {
	Stdout      string       `json:"stdout"`
	Stderr      string       `json:"stderr"`
	ExitCode    int          `json:"exit_code"`
	DurationMs  int64        `json:"duration_ms"`
	Image       string       `json:"image"`
	Truncated   bool         `json:"truncated,omitempty"`
	CrashReport *CrashReport `json:"crash_report,omitempty"`
	Error       string       `json:"error,omitempty"`
}

type serveImageEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version,omitempty"`
	Type        string `json:"type"`
	Cached      bool   `json:"cached"`
	SizeBytes   int64  `json:"size_bytes"`
}

type serveContainerView struct {
	LiveContainerSnapshot
	LogTail []string `json:"log_tail,omitempty"`
}

type limitedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	maxBytes  int
	truncated bool
}

func (lb *limitedBuffer) Write(p []byte) (int, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	rem := lb.maxBytes - lb.buf.Len()
	if rem <= 0 {
		lb.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		lb.buf.Write(p[:rem])
		lb.truncated = true
		return len(p), nil
	}
	lb.buf.Write(p)
	return len(p), nil
}

func (lb *limitedBuffer) String() string {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return lb.buf.String()
}

func (lb *limitedBuffer) WasTruncated() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return lb.truncated
}

type siloServer struct {
	cfg ServeConfig
	sem chan struct{}
	mux *http.ServeMux
}

func parseServeConfig(args []string) (ServeConfig, error) {
	cfg := ServeConfig{
		Addr:           "127.0.0.1:8080",
		MaxConcurrent:  4,
		DefaultTimeout: 5 * time.Second,
		DefaultMemory:  "64m",
	}
	for i := 0; i < len(args); i++ {
		key, inlineVal, hasEq := strings.Cut(args[i], "=")
		switch key {
		case "-h", "--help", "help":
			return cfg, fmt.Errorf("__help__")
		case "--addr":
			val, next, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return cfg, err
			}
			cfg.Addr = val
			i = next
		case "--token":
			val, next, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return cfg, err
			}
			cfg.Token = val
			i = next
		case "--max-concurrent":
			val, next, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return cfg, err
			}
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 || n > 64 {
				return cfg, fmt.Errorf("invalid --max-concurrent %q (must be 1..64)", val)
			}
			cfg.MaxConcurrent = n
			i = next
		case "--default-timeout":
			val, next, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return cfg, err
			}
			d, err := parseTimeout(val)
			if err != nil {
				return cfg, err
			}
			if d > maxServeTimeout {
				return cfg, fmt.Errorf("--default-timeout cannot exceed %s", maxServeTimeout)
			}
			cfg.DefaultTimeout = d
			i = next
		case "--default-memory":
			val, next, err := nextFlagValue(args, i, key, inlineVal, hasEq)
			if err != nil {
				return cfg, err
			}
			if _, err := parseMemorySize(val); err != nil {
				return cfg, err
			}
			cfg.DefaultMemory = val
			i = next
		default:
			return cfg, fmt.Errorf("unknown serve flag: %s", args[i])
		}
	}
	return cfg, nil
}

func newSiloServer(cfg ServeConfig) *siloServer {
	s := &siloServer{
		cfg: cfg,
		sem: make(chan struct{}, cfg.MaxConcurrent),
		mux: http.NewServeMux(),
	}

	s.mux.HandleFunc("GET /{$}", s.handleIndex)
	s.mux.HandleFunc("GET /logo.jpg", s.handleLogo)
	s.mux.HandleFunc("GET /favicon.ico", s.handleLogo)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/images", s.withAuth(s.handleImages))
	s.mux.HandleFunc("GET /api/containers", s.withAuth(s.handleContainers))
	s.mux.HandleFunc("GET /api/crashes", s.withAuth(s.handleCrashes))
	s.mux.HandleFunc("DELETE /api/crashes", s.withAuth(s.handleClearCrashes))
	s.mux.HandleFunc("POST /api/run", s.withAuth(s.handleRun))
	s.mux.HandleFunc("POST /api/containers/{pid}/freeze", s.withAuth(s.handleContainerAction("freeze")))
	s.mux.HandleFunc("POST /api/containers/{pid}/resume", s.withAuth(s.handleContainerAction("resume")))
	s.mux.HandleFunc("POST /api/containers/{pid}/kill", s.withAuth(s.handleContainerAction("kill")))
	s.mux.HandleFunc("GET /api/stream", s.withAuth(s.handleStream))
	return s
}

func (s *siloServer) Handler() http.Handler {
	return s.mux
}

func (s *siloServer) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Token == "" {
			next(w, r)
			return
		}
		var provided string
		if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
			provided = strings.TrimPrefix(auth, "Bearer ")
		} else if r.URL.Path == "/api/stream" {
			// EventSource in browsers cannot set custom Authorization headers.
			provided = r.URL.Query().Get("token")
		}
		if len(provided) != len(s.cfg.Token) || subtle.ConstantTimeCompare([]byte(provided), []byte(s.cfg.Token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized: valid bearer token required"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *siloServer) handleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(serveIndexHTML)
}

func (s *siloServer) handleLogo(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(serveLogoJPG)
}

func readHostVitals() map[string]any {
	out := map[string]any{
		"host_cpus": runtime.NumCPU(),
	}
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		var totalKB, availKB int64
		for _, ln := range strings.Split(string(data), "\n") {
			fields := strings.Fields(ln)
			if len(fields) < 2 {
				continue
			}
			switch fields[0] {
			case "MemTotal:":
				totalKB, _ = strconv.ParseInt(fields[1], 10, 64)
			case "MemAvailable:":
				availKB, _ = strconv.ParseInt(fields[1], 10, 64)
			}
		}
		if totalKB > 0 {
			usedKB := totalKB - availKB
			if usedKB < 0 {
				usedKB = 0
			}
			out["host_mem_total_bytes"] = totalKB * 1024
			out["host_mem_used_bytes"] = usedKB * 1024
		}
	}
	if load, err := readTrimmedFile("/proc/loadavg"); err == nil {
		if fields := strings.Fields(load); len(fields) > 0 {
			if v, err := strconv.ParseFloat(fields[0], 64); err == nil {
				out["host_load_1m"] = v
			}
		}
	}
	if up, err := readTrimmedFile("/proc/uptime"); err == nil {
		if fields := strings.Fields(up); len(fields) > 0 {
			if v, err := strconv.ParseFloat(fields[0], 64); err == nil {
				out["host_uptime_sec"] = int64(v)
			}
		}
	}
	return out
}

func (s *siloServer) healthPayload() map[string]any {
	_, _, kernelRel := parseKernelVersion()
	aaLabel, err := readTrimmedFile("/proc/self/attr/current")
	if err != nil {
		aaLabel = "unavailable"
	}
	mode := "rootless"
	if os.Geteuid() == 0 {
		mode = "root"
	}
	payload := map[string]any{
		"status":            "ok",
		"version":           Version,
		"kernel":            kernelRel,
		"mode":              mode,
		"runtime_dir":       GetRuntimeDir(),
		"apparmor_label":    aaLabel,
		"auth_required":     s.cfg.Token != "",
		"active_containers": len(collectLiveContainers()),
		"max_concurrent":    s.cfg.MaxConcurrent,
		"in_flight_runs":    len(s.sem),
		"default_memory":    s.cfg.DefaultMemory,
		"default_timeout":   s.cfg.DefaultTimeout.String(),
	}
	for k, v := range readHostVitals() {
		payload[k] = v
	}
	return payload
}

func (s *siloServer) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.healthPayload())
}

func (s *siloServer) handleImages(w http.ResponseWriter, _ *http.Request) {
	imagesDir := GetImagesDir()
	out := make([]serveImageEntry, 0, len(ImageCatalog))
	for name, spec := range ImageCatalog {
		imgPath := filepath.Join(imagesDir, name)
		cached := isRootfsValid(filepath.Join(imgPath, "rootfs"))
		var sz int64
		if cached {
			sz, _ = getDirSize(imgPath)
		}
		imgType := "official"
		if spec.ApkPackage != "" {
			imgType = "synthesized"
		}
		out = append(out, serveImageEntry{
			Name:        name,
			Description: spec.Description,
			Version:     spec.Version,
			Type:        imgType,
			Cached:      cached,
			SizeBytes:   sz,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	writeJSON(w, http.StatusOK, out)
}

func snapshotContainersWithLogs() []serveContainerView {
	snaps := collectLiveContainers()
	views := make([]serveContainerView, 0, len(snaps))
	for _, sn := range snaps {
		views = append(views, serveContainerView{
			LiveContainerSnapshot: sn,
			LogTail:               readLogTail(sn.State.LogPath, 8),
		})
	}
	return views
}

func (s *siloServer) handleContainers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, snapshotContainersWithLogs())
}

func (s *siloServer) handleCrashes(w http.ResponseWriter, _ *http.Request) {
	reports := collectRecentCrashes(30)
	if reports == nil {
		reports = []CrashReport{}
	}
	writeJSON(w, http.StatusOK, reports)
}

func (s *siloServer) handleClearCrashes(w http.ResponseWriter, _ *http.Request) {
	crashesDir := filepath.Join(GetRuntimeDir(), "crashes")
	if err := removeAllSafe(crashesDir); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = os.MkdirAll(crashesDir, 0700)
	writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
}

func extensionForImage(image string) string {
	switch image {
	case "python":
		return ".py"
	case "node":
		return ".js"
	case "ruby":
		return ".rb"
	case "perl":
		return ".pl"
	case "php":
		return ".php"
	case "debian", "ubuntu":
		return ".bash"
	default:
		return ".sh"
	}
}

func buildServeRunArgs(req serveRunRequest, cfg ServeConfig, scriptPath string) ([]string, string, error) {
	img := strings.TrimSpace(req.Image)
	if img == "" {
		img = "alpine"
	}
	if err := validateImageName(img); err != nil {
		return nil, "", err
	}
	if _, ok := ImageCatalog[img]; !ok {
		return nil, "", fmt.Errorf("unknown image %q", img)
	}

	memRaw := strings.TrimSpace(req.Memory)
	if memRaw == "" {
		memRaw = cfg.DefaultMemory
	}
	if _, err := parseMemorySize(memRaw); err != nil {
		return nil, "", err
	}

	timeout := cfg.DefaultTimeout
	if strings.TrimSpace(req.Timeout) != "" {
		d, err := parseTimeout(req.Timeout)
		if err != nil {
			return nil, "", err
		}
		if d > maxServeTimeout {
			return nil, "", fmt.Errorf("timeout %s exceeds server max %s", d, maxServeTimeout)
		}
		timeout = d
	}

	cliArgs := []string{"run", "--image", img, "-m", memRaw, "-t", timeout.String()}
	if strings.TrimSpace(req.PIDs) != "" {
		p, err := parsePIDsLimit(req.PIDs)
		if err != nil {
			return nil, "", err
		}
		cliArgs = append(cliArgs, "--pids", p)
	}
	if req.CPUs > 0 {
		if req.CPUs > 64 {
			return nil, "", fmt.Errorf("cpus value %.2f exceeds server max 64", req.CPUs)
		}
		cliArgs = append(cliArgs, "--cpus", strconv.FormatFloat(req.CPUs, 'f', -1, 64))
	}
	if req.Net {
		cliArgs = append(cliArgs, "--net")
	}
	if req.Init {
		cliArgs = append(cliArgs, "--init")
	}

	if scriptPath != "" {
		cliArgs = append(cliArgs, scriptPath)
		cliArgs = append(cliArgs, req.Args...)
	} else if len(req.Command) > 0 {
		cliArgs = append(cliArgs, "--")
		cliArgs = append(cliArgs, req.Command...)
	} else {
		return nil, "", fmt.Errorf("either 'code' or 'command' must be provided")
	}

	return cliArgs, img, nil
}

func newestCrashSince(dir string, existing map[string]bool) *CrashReport {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var newest *CrashReport
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || existing[e.Name()] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var rep CrashReport
		if err := json.Unmarshal(data, &rep); err != nil {
			continue
		}
		if newest == nil || rep.Timestamp > newest.Timestamp {
			cp := rep
			newest = &cp
		}
	}
	return newest
}

func (s *siloServer) handleRun(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxServeBodyBytes)
	var req serveRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, serveRunResponse{Error: "invalid JSON body: " + err.Error()})
		return
	}

	// Non-blocking concurrency guard so HTTP callers cannot exhaust host RAM/PIDs.
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		writeJSON(w, http.StatusTooManyRequests, serveRunResponse{Error: "server busy: max concurrent containers reached"})
		return
	}

	var scriptPath string
	if req.Code != "" {
		tmpDir, err := os.MkdirTemp("", "silo-serve-payload-*")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, serveRunResponse{Error: "failed to allocate payload scratch dir"})
			return
		}
		defer os.RemoveAll(tmpDir)

		imgForExt := strings.TrimSpace(req.Image)
		if imgForExt == "" {
			imgForExt = "alpine"
		}
		scriptPath = filepath.Join(tmpDir, "main"+extensionForImage(imgForExt))
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0700); err != nil {
			writeJSON(w, http.StatusInternalServerError, serveRunResponse{Error: "failed to stage payload"})
			return
		}
	}

	cliArgs, targetImg, err := buildServeRunArgs(req, s.cfg, scriptPath)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, serveRunResponse{Error: err.Error()})
		return
	}

	crashesDir := filepath.Join(GetRuntimeDir(), "crashes")
	beforeCrashes := make(map[string]bool)
	if entries, err := os.ReadDir(crashesDir); err == nil {
		for _, e := range entries {
			beforeCrashes[e.Name()] = true
		}
	}

	exe := resolveSiloExecutable()
	ctx, cancel := context.WithTimeout(r.Context(), maxServeTimeout+5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, cliArgs...)
	cmd.Env = append(os.Environ(), "SILO_TEE_LOG=1")
	if req.Stdin != "" {
		cmd.Stdin = strings.NewReader(req.Stdin)
	}
	stdoutBuf := &limitedBuffer{maxBytes: maxServeOutputBytes}
	stderrBuf := &limitedBuffer{maxBytes: maxServeOutputBytes}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	start := time.Now()
	runErr := cmd.Run()
	dur := time.Since(start)

	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				exitCode = 128 + int(ws.Signal())
			} else {
				exitCode = exitErr.ExitCode()
			}
		} else {
			exitCode = 1
		}
	}

	resp := serveRunResponse{
		Stdout:      stdoutBuf.String(),
		Stderr:      stderrBuf.String(),
		ExitCode:    exitCode,
		DurationMs:  dur.Milliseconds(),
		Image:       targetImg,
		Truncated:   stdoutBuf.WasTruncated() || stderrBuf.WasTruncated(),
		CrashReport: newestCrashSince(crashesDir, beforeCrashes),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *siloServer) handleContainerAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pidStr := r.PathValue("pid")
		pid, err := strconv.Atoi(pidStr)
		if err != nil || pid <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid container pid"})
			return
		}

		// Verify the requested PID belongs to an active Silo container before touching cgroups.
		var target *LiveContainerSnapshot
		for _, snap := range collectLiveContainers() {
			if snap.State.PID == pid {
				cp := snap
				target = &cp
				break
			}
		}
		if target == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("active silo container pid %d not found", pid)})
			return
		}

		switch action {
		case "freeze":
			err = setFreezeState(*target, true)
		case "resume":
			err = setFreezeState(*target, false)
		case "kill":
			err = killCgroupContainer(*target)
		default:
			err = fmt.Errorf("unknown action %q", action)
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": action + "_ok", "pid": pid})
	}
}

func (s *siloServer) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sendSnapshot := func() error {
		payload := map[string]any{
			"timestamp":  time.Now().UTC().Format(time.RFC3339Nano),
			"health":     s.healthPayload(),
			"containers": snapshotContainersWithLogs(),
			"crashes":    collectRecentCrashes(15),
			"endings":    collectExitEvents(), // non-crash endings, for the border blink
		}
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	if err := sendSnapshot(); err != nil {
		return
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if err := sendSnapshot(); err != nil {
				return
			}
		}
	}
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// runServe starts the headless foreground REST + SSE API server and embedded web UI.
func runServe(args []string) int {
	cfg, err := parseServeConfig(args)
	if err != nil {
		if err.Error() == "__help__" {
			fmt.Println("Usage: silo serve [flags]")
			fmt.Println("  --addr <host:port>         Listen address (default 127.0.0.1:8080)")
			fmt.Println("  --token <secret>           Require Bearer token on API endpoints")
			fmt.Println("  --max-concurrent <n>       Max concurrent HTTP /api/run containers (default 4, max 64)")
			fmt.Println("  --default-timeout <dur>    Default execution timeout (default 5s, max 60s)")
			fmt.Println("  --default-memory <size>    Default container memory limit (default 64m)")
			return 0
		}
		fmt.Fprintf(os.Stderr, "Silo Error: %v\n", err)
		return 1
	}

	if !isLoopbackAddr(cfg.Addr) && cfg.Token == "" {
		fmt.Fprintf(os.Stderr, "WARNING: Binding 'silo serve' to non-loopback address %s WITHOUT --token exposes container execution on the network!\n", cfg.Addr)
	}

	s := newSiloServer(cfg)
	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	errCh := make(chan error, 1)
	go func() {
		fmt.Fprintf(os.Stderr, "[silo:serve] Listening on http://%s (max-concurrent=%d, auth=%v)\n",
			cfg.Addr, cfg.MaxConcurrent, cfg.Token != "")
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case sig := <-sigCh:
		fmt.Fprintf(os.Stderr, "\n[silo:serve] Intercepted %v, shutting down...\n", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		return 0
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Silo Error: server failed: %v\n", err)
			return 1
		}
		return 0
	}
}

// unused guard to guarantee io import stays used across build tweaks
var _ = io.Discard
