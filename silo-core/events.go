package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Exit events drive the web console's border blink for endings that are not crashes.
// They live apart from crash reports so the crash feed only lists kills.
const (
	reasonCleanExit    = "CLEAN_EXIT"
	reasonErrorExit    = "ERROR_EXIT"
	reasonSignal       = "SIGNAL_EXIT"
	reasonSetupFailure = "SETUP_FAILURE"

	maxExitEvents = 50
)

// exitReason classifies how `silo run` ended. It returns "" for a timeout,
// which already has its own crash report.
func exitReason(code int, started, interrupted bool) string {
	switch {
	case interrupted:
		return reasonSignal
	case code == 124 && !started:
		return ""
	case code > 128 && code <= 128+64:
		return reasonSignal
	case !started:
		return reasonSetupFailure
	case code == 0:
		return reasonCleanExit
	}
	return reasonErrorExit
}

func exitEventsDir() string { return filepath.Join(GetRuntimeDir(), "events") }

// saveExitEvent is best effort: a failure here must never change the exit code.
func saveExitEvent(pid int, reason string) {
	// A crash report already covers this ending. This runs after `silo run` has
	// cleaned up, so even a report written by whoever killed it is on disk.
	if reason == "" || hasRecentCrash(pid) {
		return
	}
	dir := exitEventsDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	now := time.Now()
	data, err := json.Marshal(CrashReport{
		Timestamp:     now.UTC().Format(time.RFC3339),
		ContainerPID:  pid,
		FailureReason: reason,
	})
	if err != nil {
		return
	}
	name := fmt.Sprintf("event-%d-%d.json", now.UnixNano(), pid)
	_ = os.WriteFile(filepath.Join(dir, name), data, 0600)

	// Names sort by time, so drop the oldest beyond the cap.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "event-") {
			names = append(names, e.Name())
		}
	}
	for i := 0; i < len(names)-maxExitEvents; i++ {
		_ = os.Remove(filepath.Join(dir, names[i]))
	}
}

// hasRecentCrash reports whether this PID got a crash report moments ago.
func hasRecentCrash(pid int) bool {
	if pid == 0 {
		return false
	}
	for _, cr := range collectRecentCrashes(maxExitEvents) {
		at, err := time.Parse(time.RFC3339, cr.Timestamp)
		if err == nil && cr.ContainerPID == pid && time.Since(at) < 15*time.Second {
			return true
		}
	}
	return false
}

func collectExitEvents() []CrashReport {
	dir := exitEventsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var events []CrashReport
	for i := len(entries) - 1; i >= 0; i-- { // newest first
		e := entries[i]
		if e.IsDir() || !strings.HasPrefix(e.Name(), "event-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var ev CrashReport
		if json.Unmarshal(data, &ev) == nil {
			events = append(events, ev)
		}
	}
	return events
}
