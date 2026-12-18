package main

import (
	"strings"
	"testing"
	"time"
)

func TestFormatPSTableAndUptime(t *testing.T) {
	if got := formatUptime(5 * time.Second); got != "5s" {
		t.Errorf("formatUptime(5s) = %q, want 5s", got)
	}
	if got := formatUptime(75 * time.Second); got != "1m15s" {
		t.Errorf("formatUptime(75s) = %q, want 1m15s", got)
	}
	if got := formatUptime(3900 * time.Second); got != "1h5m" {
		t.Errorf("formatUptime(3900s) = %q, want 1h5m", got)
	}

	empty := formatPSTable(nil)
	if !strings.Contains(empty, "No running Silo containers.") {
		t.Errorf("unexpected empty table: %q", empty)
	}

	snaps := []LiveContainerSnapshot{
		{
			State: ContainerState{
				PID:       1234,
				Image:     "alpine",
				Args:      []string{"/bin/sh", "-c", "sleep 10"},
				CPUsLimit: 0.5,
			},
			Frozen:      true,
			MemCurrent:  4 * 1024 * 1024,
			MemMax:      50 * 1024 * 1024,
			PIDsCurrent: 2,
			PIDsMax:     50,
			Uptime:      12 * time.Second,
		},
	}
	table := formatPSTable(snaps)
	for _, want := range []string{"PID", "IMAGE", "STATUS", "1234", "alpine", "FROZEN", "4.0 MB / 50.0 MB", "2/50", "0.5c", "12s", "/bin/sh -c sleep 10"} {
		if !strings.Contains(table, want) {
			t.Errorf("formatPSTable missing %q in:\n%s", want, table)
		}
	}
}
