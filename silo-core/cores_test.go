package main

import (
	"runtime"
	"testing"
)

func TestCPUCoresAndText(t *testing.T) {
	all := float64(runtime.NumCPU())
	if got := cpuCores(0); got != all {
		t.Errorf("no limit: got %v, want %v", got, all)
	}
	if got := cpuCores(0.25); got != 0.25 {
		t.Errorf("limit: got %v, want 0.25", got)
	}
	if got := cpuCores(all + 8); got != all {
		t.Errorf("limit above the machine: got %v, want %v", got, all)
	}
	if got := coresText(391, 4); got != "3.91 of 4 cores" {
		t.Errorf("got %q", got)
	}
	if got := coresText(27, 0.25); got != "0.25 of 0.25 cores" {
		t.Errorf("reading above the limit: got %q", got)
	}
}
