package main

import (
	"testing"
	"time"
)

func TestExitReason(t *testing.T) {
	for _, c := range []struct {
		code                 int
		started, interrupted bool
		want                 string
	}{
		{0, true, false, reasonCleanExit},
		{3, true, false, reasonErrorExit},
		{139, true, false, reasonSignal},
		{0, true, true, reasonSignal},
		{130, false, false, reasonSignal},
		{1, false, false, reasonSetupFailure},
		{124, false, false, ""},
	} {
		if got := exitReason(c.code, c.started, c.interrupted); got != c.want {
			t.Errorf("exitReason(%d, %v, %v) = %q, want %q", c.code, c.started, c.interrupted, got, c.want)
		}
	}
}

func TestExitEventsSkipKilledContainersAndStayCapped(t *testing.T) {
	t.Setenv("SILO_RUNTIME_DIR", t.TempDir())
	for i := 1; i <= maxExitEvents+5; i++ {
		saveExitEvent(i, reasonCleanExit)
	}
	events := collectExitEvents()
	if len(events) != maxExitEvents || events[0].ContainerPID != maxExitEvents+5 {
		t.Fatalf("got %d events, newest PID %d", len(events), events[0].ContainerPID)
	}

	saveCrashReport(CrashReport{Timestamp: time.Now().UTC().Format(time.RFC3339), ContainerPID: 999, FailureReason: "MANUAL_KILL"})
	saveExitEvent(999, reasonSignal)
	if newest := collectExitEvents()[0]; newest.ContainerPID == 999 {
		t.Fatalf("killed container also got an exit event: %+v", newest)
	}
}
