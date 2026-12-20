package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseServeConfig(t *testing.T) {
	cfg, err := parseServeConfig([]string{"--addr", "0.0.0.0:9090", "--token", "secret123", "--max-concurrent", "8", "--default-timeout", "10s", "--default-memory", "128m"})
	if err != nil {
		t.Fatalf("parseServeConfig failed: %v", err)
	}
	if cfg.Addr != "0.0.0.0:9090" || cfg.Token != "secret123" || cfg.MaxConcurrent != 8 || cfg.DefaultTimeout != 10*time.Second || cfg.DefaultMemory != "128m" {
		t.Errorf("unexpected ServeConfig: %+v", cfg)
	}

	for _, bad := range [][]string{
		{"--max-concurrent", "0"},
		{"--max-concurrent", "999"},
		{"--default-timeout", "999s"},
		{"--default-memory", "bad"},
		{"--nope"},
	} {
		if _, err := parseServeConfig(bad); err == nil {
			t.Errorf("parseServeConfig(%v) expected error, got nil", bad)
		}
	}
}

func TestBuildServeRunArgsValidation(t *testing.T) {
	cfg := ServeConfig{DefaultMemory: "64m", DefaultTimeout: 5 * time.Second}
	args, img, err := buildServeRunArgs(serveRunRequest{
		Image:   "python",
		Code:    "print(1)",
		PIDs:    "16",
		CPUs:    0.5,
		Timeout: "2s",
	}, cfg, "/tmp/main.py")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if img != "python" || !slices.Contains(args, "--pids") || !slices.Contains(args, "--cpus") || !slices.Contains(args, "/tmp/main.py") {
		t.Errorf("unexpected args: %v", args)
	}

	for _, bad := range []serveRunRequest{
		{Image: "../escape", Command: []string{"/bin/sh"}},
		{Image: "nonexistent", Command: []string{"/bin/sh"}},
		{Image: "alpine"}, // neither code nor command
		{Image: "alpine", Command: []string{"/bin/sh"}, Timeout: "120s"},
	} {
		if _, _, err := buildServeRunArgs(bad, cfg, ""); err == nil {
			t.Errorf("expected buildServeRunArgs(%+v) error, got nil", bad)
		}
	}
}

func TestServeAuthAndEndpoints(t *testing.T) {
	srv := newSiloServer(ServeConfig{
		Addr:           "127.0.0.1:0",
		Token:          "tok-xyz",
		MaxConcurrent:  2,
		DefaultTimeout: 5 * time.Second,
		DefaultMemory:  "64m",
	})
	h := srv.Handler()

	// Index HTML is served cleanly without auth
	reqIdx := httptest.NewRequest("GET", "/", nil)
	wIdx := httptest.NewRecorder()
	h.ServeHTTP(wIdx, reqIdx)
	if wIdx.Code != http.StatusOK || !strings.Contains(wIdx.Body.String(), "SILO://SERVE") {
		t.Fatalf("GET / failed: code=%d", wIdx.Code)
	}

	// Logo and favicon are embedded and served without auth
	for _, p := range []string{"/logo.jpg", "/favicon.ico"} {
		reqLogo := httptest.NewRequest("GET", p, nil)
		wLogo := httptest.NewRecorder()
		h.ServeHTTP(wLogo, reqLogo)
		if wLogo.Code != http.StatusOK || wLogo.Header().Get("Content-Type") != "image/jpeg" || wLogo.Body.Len() == 0 {
			t.Fatalf("GET %s failed: code=%d type=%s len=%d", p, wLogo.Code, wLogo.Header().Get("Content-Type"), wLogo.Body.Len())
		}
	}

	// Health endpoint returns JSON
	reqHealth := httptest.NewRequest("GET", "/api/health", nil)
	wHealth := httptest.NewRecorder()
	h.ServeHTTP(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK {
		t.Fatalf("GET /api/health failed: code=%d", wHealth.Code)
	}
	var hp map[string]any
	if err := json.Unmarshal(wHealth.Body.Bytes(), &hp); err != nil || hp["status"] != "ok" {
		t.Fatalf("unexpected /api/health JSON: %s", wHealth.Body.String())
	}

	// Protected endpoint rejects missing token
	reqUnauth := httptest.NewRequest("GET", "/api/containers", nil)
	wUnauth := httptest.NewRecorder()
	h.ServeHTTP(wUnauth, reqUnauth)
	if wUnauth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without token, got %d", wUnauth.Code)
	}

	// Protected endpoint accepts valid bearer token
	reqAuth := httptest.NewRequest("GET", "/api/images", nil)
	reqAuth.Header.Set("Authorization", "Bearer tok-xyz")
	wAuth := httptest.NewRecorder()
	h.ServeHTTP(wAuth, reqAuth)
	if wAuth.Code != http.StatusOK || !strings.Contains(wAuth.Body.String(), `"alpine"`) {
		t.Errorf("GET /api/images with token failed: code=%d body=%s", wAuth.Code, wAuth.Body.String())
	}

	// Action on unknown PID returns 404 (never signals arbitrary host PID)
	reqKill := httptest.NewRequest("POST", "/api/containers/99999999/kill", nil)
	reqKill.Header.Set("Authorization", "Bearer tok-xyz")
	wKill := httptest.NewRecorder()
	h.ServeHTTP(wKill, reqKill)
	if wKill.Code != http.StatusNotFound {
		t.Errorf("expected 404 for non-silo PID kill, got %d", wKill.Code)
	}
}

func TestLimitedBufferTruncation(t *testing.T) {
	lb := &limitedBuffer{maxBytes: 8}
	_, _ = lb.Write([]byte("123456"))
	_, _ = lb.Write([]byte("7890abcd"))
	if lb.String() != "12345678" || !lb.WasTruncated() {
		t.Errorf("got (%q, truncated=%v), want (12345678, true)", lb.String(), lb.WasTruncated())
	}
}

func TestServeHardeningAndCache(t *testing.T) {
	cfg := ServeConfig{Addr: "127.0.0.1:0", MaxConcurrent: 2, DefaultTimeout: 5 * time.Second, DefaultMemory: "64m"}
	srv := newSiloServer(cfg)
	h := srv.Handler()

	// Invalid CPUs (NaN, Inf, negative) must be rejected cleanly.
	for _, bad := range []float64{-0.5, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, _, err := buildServeRunArgs(serveRunRequest{Image: "alpine", Code: "true", CPUs: bad}, cfg, "/tmp/x"); err == nil {
			t.Errorf("expected error for cpus=%v", bad)
		}
	}

	// Trailing garbage after JSON body must fail with 400.
	reqTrail := httptest.NewRequest("POST", "/api/run", strings.NewReader(`{"image":"alpine","code":"true"}{"extra":1}`))
	wTrail := httptest.NewRecorder()
	h.ServeHTTP(wTrail, reqTrail)
	if wTrail.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for trailing JSON data, got %d", wTrail.Code)
	}
	if !strings.Contains(wTrail.Body.String(), `"resources":null`) {
		t.Errorf("expected explicit null resources on rejected /api/run, got %s", wTrail.Body.String())
	}

	// Validation happens before acquiring s.sem (fill s.sem to prove invalid request still returns 400, not 429).
	srv.sem <- struct{}{}
	srv.sem <- struct{}{}
	reqBad := httptest.NewRequest("POST", "/api/run", strings.NewReader(`{"image":"nope","code":"true"}`))
	wBad := httptest.NewRecorder()
	h.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for unknown image even when server busy, got %d", wBad.Code)
	}
	<-srv.sem
	<-srv.sem

	// Shared SSE snapshot cache returns valid JSON and identical bytes within TTL.
	b1, err := srv.cachedStreamPayload()
	if err != nil || !strings.Contains(string(b1), `"active_containers"`) {
		t.Fatalf("cachedStreamPayload failed: err=%v body=%s", err, string(b1))
	}
	b2, err := srv.cachedStreamPayload()
	if err != nil || string(b1) != string(b2) {
		t.Errorf("expected cached SSE snapshot reuse within TTL")
	}

	// Panic recovery middleware returns 500 JSON instead of crashing the server.
	srv.mux.HandleFunc("GET /api/__panic_test", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	wPan := httptest.NewRecorder()
	h.ServeHTTP(wPan, httptest.NewRequest("GET", "/api/__panic_test", nil))
	if wPan.Code != http.StatusInternalServerError || !strings.Contains(wPan.Body.String(), "internal server error") {
		t.Errorf("expected 500 JSON on recovered panic, got code=%d body=%s", wPan.Code, wPan.Body.String())
	}

	// signalShutdown is idempotent.
	srv.signalShutdown()
	srv.signalShutdown()
	select {
	case <-srv.shutdownCh:
	default:
		t.Errorf("expected shutdownCh to be closed")
	}
}
