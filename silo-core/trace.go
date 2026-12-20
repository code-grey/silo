package main

import (
	"fmt"
	"sort"
	"time"
)

const (
	maxTraceStarts  = 50
	startTraceColor = "149" // lime, as in the web console
)

// traceLabels are short enough to fit the sidebar; colours come from crashStyle.
var traceLabels = map[string]string{
	"MANUAL_KILL":         "killed",
	"OUT_OF_MEMORY_KILL":  "OOM",
	"TIME_LIMIT_EXCEEDED": "time limit",
	"PID_LIMIT_BREACHED":  "proc limit",
	reasonCleanExit:       "finished",
	reasonErrorExit:       "error",
	reasonSignal:          "signal",
	reasonSetupFailure:    "setup fail",
}

// noteStarts remembers containers seen running, so their start stays in the trace.
func (m *monModel) noteStarts() {
	if m.starts == nil {
		m.starts = make(map[string]ContainerState)
	}
	for _, c := range m.containers {
		m.starts[fmt.Sprintf("%d|%s", c.State.PID, c.State.StartedAt)] = c.State
	}
	for len(m.starts) > maxTraceStarts {
		oldest, at := "", ""
		for k, s := range m.starts {
			if oldest == "" || s.StartedAt < at {
				oldest, at = k, s.StartedAt
			}
		}
		delete(m.starts, oldest)
	}
}

// traceLines lists the newest starts and endings, at most rows of them.
func (m *monModel) traceLines(rows int) []string {
	type entry struct {
		at           time.Time
		color, label string
		pid          int
	}
	var all []entry
	add := func(stamp, color, label string, pid int) {
		if at, err := time.Parse(time.RFC3339, stamp); err == nil {
			all = append(all, entry{at, color, label, pid})
		}
	}
	for _, list := range [][]CrashReport{m.crashes, m.events} {
		for _, r := range list {
			label, ok := traceLabels[r.FailureReason]
			if !ok {
				label = r.FailureReason
			}
			_, color, _ := crashStyle(r.FailureReason)
			add(r.Timestamp, color, label, r.ContainerPID)
		}
	}
	for _, s := range m.starts {
		add(s.StartedAt, startTraceColor, "started", s.PID)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].at.After(all[j].at) })

	var out []string
	for _, e := range all[:maxInt(0, minInt(rows, len(all)))] {
		line := e.at.Local().Format("15:04:05") + " " + e.label
		if e.pid > 0 {
			line += fmt.Sprintf(" #%d", e.pid)
		}
		out = append(out, colored(e.color, line))
	}
	return out
}
