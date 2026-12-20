package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTraceLinesNewestFirstAndCapped(t *testing.T) {
	m := &monModel{
		crashes: []CrashReport{{Timestamp: "2026-01-01T10:00:02Z", ContainerPID: 2, FailureReason: "OUT_OF_MEMORY_KILL"}},
		events:  []CrashReport{{Timestamp: "2026-01-01T10:00:03Z", FailureReason: reasonSetupFailure}},
		containers: []LiveContainerSnapshot{
			{State: ContainerState{PID: 1, StartedAt: "2026-01-01T10:00:01.5Z"}},
		},
	}
	m.noteStarts()
	m.containers = nil // the start must stay after the container has gone

	got := m.traceLines(10)
	for i, want := range []string{"setup fail", "OOM #2", "started #1"} {
		if i >= len(got) || !strings.HasSuffix(ansi.Strip(got[i]), want) {
			t.Fatalf("line %d: want suffix %q in %q", i, want, got)
		}
	}
	if n := len(m.traceLines(2)); n != 2 {
		t.Errorf("rows=2 gave %d lines", n)
	}
	if n := len(m.traceLines(-3)); n != 0 {
		t.Errorf("negative rows gave %d lines", n)
	}
}
