package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCollectExecutionSummaryMissingAndPartialMetrics(t *testing.T) {
	// Completely missing cgroup directory: all optional fields must be nil (JSON null, CLI N/A).
	missing := collectExecutionSummary(filepath.Join(t.TempDir(), "does-not-exist"), 0, 1250*time.Microsecond)
	if missing.ExitCode != 0 || missing.ElapsedMs != 1.25 {
		t.Fatalf("unexpected base fields: %+v", missing)
	}
	if missing.MemoryPeakBytes != nil || missing.CPUUsageUsec != nil || missing.CPUUserUsec != nil ||
		missing.CPUSystemUsec != nil || missing.CPUThrottledNr != nil || missing.CPUThrottledUsec != nil {
		t.Fatalf("expected all missing metrics to be nil, got %+v", missing)
	}

	raw, err := json.Marshal(missing)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	for _, key := range []string{
		"memory_peak_bytes", "cpu_usage_usec", "cpu_user_usec",
		"cpu_system_usec", "cpu_throttled_nr", "cpu_throttled_usec",
	} {
		val, exists := obj[key]
		if !exists || val != nil {
			t.Errorf("expected key %q to exist as JSON null, got exists=%v val=%v (%s)", key, exists, val, string(raw))
		}
	}

	var buf bytes.Buffer
	printExecutionSummary(&buf, missing)
	line := buf.String()
	for _, want := range []string{"exit=0", "elapsed=1.25 ms", "mem_peak=N/A", "cpu=N/A (user N/A, sys N/A)", "throttled=N/A"} {
		if !strings.Contains(line, want) {
			t.Errorf("expected %q in CLI summary %q", want, line)
		}
	}

	// Partial cpu.stat (no throttle keys, missing memory.peak) and negative/malformed values.
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "memory.peak"), []byte("not-a-number\n"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "cpu.stat"), []byte("usage_usec 4200\nuser_usec 3000\nsystem_usec -5\n"), 0644)
	partial := collectExecutionSummary(dir, 0, 5*time.Millisecond)
	if partial.MemoryPeakBytes != nil {
		t.Errorf("expected invalid memory.peak to be nil, got %v", *partial.MemoryPeakBytes)
	}
	if partial.CPUUsageUsec == nil || *partial.CPUUsageUsec != 4200 {
		t.Errorf("expected cpu_usage_usec=4200, got %v", partial.CPUUsageUsec)
	}
	if partial.CPUUserUsec == nil || *partial.CPUUserUsec != 3000 {
		t.Errorf("expected cpu_user_usec=3000, got %v", partial.CPUUserUsec)
	}
	if partial.CPUSystemUsec != nil {
		t.Errorf("expected negative system_usec to be nil, got %v", *partial.CPUSystemUsec)
	}
	if partial.CPUThrottledNr != nil || partial.CPUThrottledUsec != nil {
		t.Errorf("expected absent throttle counters to stay nil, got nr=%v usec=%v", partial.CPUThrottledNr, partial.CPUThrottledUsec)
	}
}

func TestCollectExecutionSummaryCompleteAndZeroValues(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "memory.peak"), []byte("2097152\n"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "cpu.stat"), []byte(
		"usage_usec 850\nuser_usec 500\nsystem_usec 350\nnr_throttled 0\nthrottled_usec 0\n",
	), 0644)

	sum := collectExecutionSummary(dir, 0, 900*time.Microsecond)
	if sum.MemoryPeakBytes == nil || *sum.MemoryPeakBytes != 2097152 {
		t.Fatalf("unexpected memory_peak_bytes: %v", sum.MemoryPeakBytes)
	}
	if sum.CPUThrottledNr == nil || *sum.CPUThrottledNr != 0 {
		t.Fatalf("expected explicit kernel zero nr_throttled=0, got %v", sum.CPUThrottledNr)
	}
	if sum.CPUThrottledUsec == nil || *sum.CPUThrottledUsec != 0 {
		t.Fatalf("expected explicit kernel zero throttled_usec=0, got %v", sum.CPUThrottledUsec)
	}

	out := formatExecutionSummary(sum)
	for _, want := range []string{"exit=0", "elapsed=0.90 ms", "mem_peak=2.0 MB", "cpu=850 µs (user 500 µs, sys 350 µs)", "throttled=0x (0 µs)"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in %q", want, out)
		}
	}
}

func TestDecodeExecutionSummaryAndEnvOverrides(t *testing.T) {
	if got := decodeExecutionSummary(strings.NewReader("")); got != nil {
		t.Errorf("expected nil for empty IPC payload, got %+v", got)
	}
	if got := decodeExecutionSummary(strings.NewReader("{bad json")); got != nil {
		t.Errorf("expected nil for malformed IPC payload, got %+v", got)
	}
	valid := `{"exit_code":0,"elapsed_ms":3.25,"memory_peak_bytes":1024,"cpu_usage_usec":500,"cpu_user_usec":300,"cpu_system_usec":200,"cpu_throttled_nr":null,"cpu_throttled_usec":null}`
	got := decodeExecutionSummary(strings.NewReader(valid))
	if got == nil || got.ElapsedMs != 3.25 || got.MemoryPeakBytes == nil || *got.MemoryPeakBytes != 1024 || got.CPUThrottledNr != nil {
		t.Fatalf("unexpected decoded summary: %+v", got)
	}

	env := envWithOverrides([]string{"PATH=/bin", "SILO_SUMMARY_FD=99", "KEEP=1"}, summaryIPCEnv, "SILO_SUMMARY_FD=3", "SILO_TEE_LOG=1")
	count := 0
	for _, kv := range env {
		if strings.HasPrefix(kv, summaryIPCEnv+"=") {
			count++
			if kv != "SILO_SUMMARY_FD=3" {
				t.Errorf("unexpected %s entry: %s", summaryIPCEnv, kv)
			}
		}
	}
	if count != 1 {
		t.Errorf("expected exactly 1 %s entry, got %d in %v", summaryIPCEnv, count, env)
	}
}

func TestWriteExecutionSummaryIPCIgnoresUnsafeFD(t *testing.T) {
	for _, bad := range []string{"", "0", "1", "2", "abc"} {
		t.Setenv(summaryIPCEnv, bad)
		writeExecutionSummaryIPC(ExecutionSummary{ExitCode: 0, ElapsedMs: 1.0})
	}
}
