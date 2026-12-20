package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	sidebarWidth    = 30
	sidebarMinWidth = 130 // narrower than this, the focused window gets too cramped
	tabCount        = 4
)

var tabNames = [tabCount]string{"Containers", "Resources", "Files", "Crashes"}

func colored(color, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}

// sidebarHeader is a filled bar across the sidebar, so sections stand apart.
func sidebarHeader(title string) string {
	return lipgloss.NewStyle().
		Bold(true).Foreground(lipgloss.Color("16")).Background(lipgloss.Color("86")).
		Width(sidebarWidth-4).Padding(0, 1).
		Render(title)
}

// fitPane clips lines to the pane's inner size so content never wraps or overflows.
func fitPane(style lipgloss.Style, lines []string, width, height int) string {
	if len(lines) > height-2 {
		lines = lines[:height-2]
	}
	clip := lipgloss.NewStyle().MaxWidth(width - 4)
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = clip.Render(line)
	}
	return style.Width(width).Height(height).Render(strings.Join(out, "\n"))
}

// cleanLine strips control characters (including terminal escapes) from container output.
func cleanLine(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case r < 32 || (r >= 127 && r < 160):
			return -1
		}
		return r
	}, ansi.Strip(s))
}

// tailWithTrace returns the last n log lines. Chatty programs push Silo's trace out
// of view, so if none is left the newest trace line takes the first slot.
func (m *monModel) tailWithTrace(path string, n int) []string {
	const marker = "[silo:thought]"
	if n <= 0 {
		return nil
	}
	all := m.cachedLogTail(path, 0)
	if len(all) <= n {
		return all
	}
	tail := all[len(all)-n:]
	if n < 2 || strings.Contains(strings.Join(tail, "\n"), marker) {
		return tail
	}
	for i := len(all) - n - 1; i >= 0; i-- {
		if strings.Contains(all[i], marker) {
			return append([]string{all[i]}, tail[1:]...)
		}
	}
	return tail
}

// crashTally returns one coloured "LABEL n" entry per failure type present.
func crashTally(crashes []CrashReport) []string {
	counts := make(map[string]int)
	for _, cr := range crashes {
		counts[cr.FailureReason]++
	}
	var out []string
	for _, k := range []struct{ reason, label string }{
		{"OUT_OF_MEMORY_KILL", "OOM"}, {"TIME_LIMIT_EXCEEDED", "TLE"},
		{"PID_LIMIT_BREACHED", "PID"}, {"MANUAL_KILL", "MANUAL"},
	} {
		if n := counts[k.reason]; n > 0 {
			_, color, _ := crashStyle(k.reason)
			out = append(out, colored(color, fmt.Sprintf("%s %d", k.label, n)))
		}
	}
	return out
}

func (m *monModel) renderNavbar(width int) string {
	var b strings.Builder
	for i, name := range tabNames {
		label := fmt.Sprintf(" %d %s ", i+1, name)
		st := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
		if i == m.focus {
			bg := "24"
			if m.navFocused {
				bg = "51"
			}
			st = st.Bold(true).Background(lipgloss.Color(bg)).Foreground(lipgloss.Color("231"))
			if m.navFocused {
				st = st.Foreground(lipgloss.Color("16"))
			}
		}
		b.WriteString(st.Render(label) + " ")
	}
	if m.navFocused {
		b.WriteString(colored("51", " ←/→ switch  Enter open"))
	} else {
		b.WriteString(colored("239", " Esc menu  s sidebar"))
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(b.String())
}

// renderSidebar is the at-a-glance column: totals, failures, selection and busiest containers.
func (m *monModel) renderSidebar(width, height int) string {
	var paused int
	var mem, pids int64
	for _, c := range m.containers {
		if c.Frozen {
			paused++
		}
		mem += c.MemCurrent
		pids += c.PIDsCurrent
	}
	lines := []string{
		sidebarHeader("AT A GLANCE"),
		fmt.Sprintf("Running  %d   Paused  %d", len(m.containers)-paused, paused),
		fmt.Sprintf("Memory   %s", formatBytes(mem)),
		fmt.Sprintf("Procs    %d", pids),
		fmt.Sprintf("Session  %.0f%% of CPU", m.hostCPUPct/cpuCores(0)),
		"",
		sidebarHeader("FAILURES (last 12)"),
	}
	if tally := crashTally(m.crashes); len(tally) > 0 {
		lines = append(lines, tally...)
	} else {
		lines = append(lines, colored("42", "none"))
	}

	if m.selectedIdx < len(m.containers) {
		c := m.containers[m.selectedIdx]
		ratio := 0.0
		if c.MemMax > 0 {
			ratio = float64(c.MemCurrent) / float64(c.MemMax)
		}
		lines = append(lines, "",
			sidebarHeader("SELECTED"),
			fmt.Sprintf("#%d %s", c.State.PID, c.State.Image),
			"CPU "+coresText(m.cpuPercent[c.State.PID], cpuCores(c.State.CPUsLimit)),
			"RAM "+renderProgressBar(ratio, 16, ratioColor(ratio)),
		)

		busy := append([]LiveContainerSnapshot(nil), m.containers...)
		sort.SliceStable(busy, func(i, j int) bool {
			return m.cpuPercent[busy[i].State.PID] > m.cpuPercent[busy[j].State.PID]
		})
		lines = append(lines, "", sidebarHeader("BUSIEST"))
		for _, b := range busy[:minInt(len(busy), 3)] {
			lines = append(lines, fmt.Sprintf("#%d %-7s %3.0f%%", b.State.PID, truncateRunes(b.State.Image, 7), m.cpuPercent[b.State.PID]))
		}
	}

	lines = append(lines, "",
		sidebarHeader("HOST"),
		m.host.Mode+" mode",
		fmt.Sprintf("Images %d (%s)", m.host.Images, formatBytes(m.host.ImgBytes)),
	)
	// The trace takes whatever height is left after the borders, gap, rule and title.
	// Each entry needs two rows: a blank and the entry.
	if trace := m.traceLines((height - len(lines) - 5) / 2); len(trace) > 0 {
		lines = append(lines, "", colored("239", strings.Repeat("─", width-4)), sidebarHeader("RUNTIME TRACE"))
		for _, entry := range trace {
			lines = append(lines, "", entry)
		}
	}
	style := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("239")).Padding(0, 1)
	return fitPane(style, lines, width, height)
}

// renderStack draws the unfocused sections as small widgets, stacked in one column.
func (m *monModel) renderStack(width, height int, crashBorder string) string {
	var panes []string
	left := height
	remaining := tabCount - 1
	for tab := 0; tab < tabCount; tab++ {
		if tab == m.focus {
			continue
		}
		h := left / remaining
		// The crash widget is last and carries the log tail, so it takes a larger share.
		if m.focus != focusCrashes && tab != focusCrashes {
			h = height * 3 / 10
		}
		left -= h
		remaining--

		border := "239"
		if tab == focusCrashes {
			border = crashBorder
		}
		style := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(border)).Padding(0, 1)
		lines := []string{colored("86", fmt.Sprintf("[%d] %s", tab+1, strings.ToUpper(tabNames[tab])))}
		lines = append(lines, m.widgetLines(tab, width-4, h-3)...)
		panes = append(panes, fitPane(style, lines, width, h))
	}
	return lipgloss.JoinVertical(lipgloss.Left, panes...)
}

// widgetLines summarises one section in at most rows lines.
func (m *monModel) widgetLines(tab, width, rows int) []string {
	var lines []string
	selected := m.selectedIdx < len(m.containers)
	switch tab {
	case focusContainers:
		if len(m.containers) == 0 {
			return []string{"No active containers", "[n] launch a demo"}
		}
		first := maxInt(0, m.selectedIdx-(rows-1))
		for i := first; i < minInt(len(m.containers), first+rows); i++ {
			c := m.containers[i]
			cursor := "  "
			if i == m.selectedIdx {
				cursor = colored("39", "▶ ")
			}
			state := colored("42", "RUN ")
			if c.Frozen {
				state = colored("214", "PAUS")
			}
			lines = append(lines, fmt.Sprintf("%s#%d %s %3.0f%% %s", cursor, c.State.PID, state, m.cpuPercent[c.State.PID], c.State.Image))
		}

	case focusResources:
		maxCPU := 100 * cpuCores(0)
		cpu, mem, hist := m.hostCPUPct/maxCPU, 0.0, m.hostCPUHist
		label := "containers " + formatBytes(m.containerMemory())
		if selected {
			c := m.containers[m.selectedIdx]
			maxCPU = 100 * cpuCores(c.State.CPUsLimit)
			cpu = math.Min(1, m.cpuPercent[c.State.PID]/maxCPU)
			if c.MemMax > 0 {
				mem = float64(c.MemCurrent) / float64(c.MemMax)
			}
			hist = m.cpuHistory[c.State.PID]
			label = fmt.Sprintf("#%d %s/%s", c.State.PID, formatBytes(c.MemCurrent), formatBytes(c.MemMax))
		}
		barW := width - 6
		lines = append(lines, label, "CPU "+renderProgressBar(cpu, barW, ratioColor(cpu)))
		if selected {
			lines = append(lines, "RAM "+renderProgressBar(mem, barW, ratioColor(mem)))
		}
		if chartH := rows - len(lines); chartH >= 2 {
			lines = append(lines, renderBrailleChart(hist, width, chartH, maxCPU, "39")...)
		}

	case focusFS:
		lines = append(lines, colored("244", m.fsRelPath))
		first := maxInt(0, m.fsCursor-(rows-2))
		for i := first; i < minInt(len(m.fsEntries), first+rows-1); i++ {
			name := m.fsEntries[i].Name
			if m.fsEntries[i].IsDir {
				name += "/"
			}
			if i == m.fsCursor {
				name = colored("39", "▶ ") + name
			} else {
				name = "  " + name
			}
			lines = append(lines, name)
		}

	case focusCrashes:
		if len(m.crashes) == 0 {
			return []string{colored("42", "No failures recorded")}
		}
		lines = append(lines, strings.Join(crashTally(m.crashes), "  "))
		shown := m.crashes[minInt(m.crashIdx, len(m.crashes)-1):]
		for _, cr := range shown[:minInt(len(shown), maxInt(1, minInt(3, rows-5)))] {
			title, color, _ := crashStyle(cr.FailureReason)
			lines = append(lines, colored(color, fmt.Sprintf("#%d %s", cr.ContainerPID, title)))
		}
		lines = append(lines, colored("244", fmt.Sprintf("── log tail #%d ──", shown[0].ContainerPID)))
		for _, ln := range m.tailWithTrace(shown[0].LogPath, rows-len(lines)) {
			lines = append(lines, cleanLine(ln))
		}
	}
	return lines
}
