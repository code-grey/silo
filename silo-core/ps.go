package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func formatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		m := int(d / time.Minute)
		s := int((d % time.Minute) / time.Second)
		return fmt.Sprintf("%dm%ds", m, s)
	}
	h := int(d / time.Hour)
	m := int((d % time.Hour) / time.Minute)
	return fmt.Sprintf("%dh%dm", h, m)
}

func formatPSCommand(args []string, fallback string) string {
	cmd := strings.Join(args, " ")
	if cmd == "" {
		cmd = fallback
	}
	if len(cmd) > 40 {
		return cmd[:37] + "..."
	}
	return cmd
}

func formatPSTable(snaps []LiveContainerSnapshot) string {
	if len(snaps) == 0 {
		return "No running Silo containers.\n"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%-8s %-10s %-8s %-21s %-9s %-7s %-8s %s\n",
		"PID", "IMAGE", "STATUS", "MEM", "PIDS", "CPU", "UPTIME", "COMMAND")
	b.WriteString(strings.Repeat("-", 96) + "\n")

	for _, s := range snaps {
		status := "RUNNING"
		if s.Frozen {
			status = "FROZEN"
		}
		memStr := formatBytes(s.MemCurrent)
		if s.MemMax > 0 {
			memStr = fmt.Sprintf("%s / %s", formatBytes(s.MemCurrent), formatBytes(s.MemMax))
		}
		pidsStr := fmt.Sprintf("%d", s.PIDsCurrent)
		if s.PIDsMax > 0 {
			pidsStr = fmt.Sprintf("%d/%d", s.PIDsCurrent, s.PIDsMax)
		}
		cpuStr := "-"
		if s.State.CPUsLimit > 0 {
			cpuStr = fmt.Sprintf("%.2gc", s.State.CPUsLimit)
		}
		fmt.Fprintf(&b, "%-8d %-10s %-8s %-21s %-9s %-7s %-8s %s\n",
			s.State.PID,
			s.State.Image,
			status,
			memStr,
			pidsStr,
			cpuStr,
			formatUptime(s.Uptime),
			formatPSCommand(s.State.Args, s.State.Payload),
		)
	}
	return b.String()
}

// runPS lists live Silo containers discovered via state manifests and cgroups v2 telemetry.
func runPS(args []string) int {
	quiet := false
	for _, arg := range args {
		switch arg {
		case "-q", "--quiet":
			quiet = true
		case "-h", "--help", "help":
			fmt.Println("Usage: silo ps [-q|--quiet]")
			fmt.Println("List currently running Silo containers with live cgroups v2 metrics.")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "Unknown ps flag: %s\n", arg)
			return 1
		}
	}

	snaps := collectLiveContainers()
	if quiet {
		for _, s := range snaps {
			fmt.Println(s.State.PID)
		}
		return 0
	}
	fmt.Print(formatPSTable(snaps))
	return 0
}
