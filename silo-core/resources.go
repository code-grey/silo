package main

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// resourceLines explains the selected container's usage (or the host slice when idle).
func (m *monModel) resourceLines(width, height int) []string {
	chartW := maxInt(14, minInt(80, (width-6)/2-axisWidth))
	chartH := maxInt(2, minInt(12, height-17)) // 15 other lines plus the border
	mixW := maxInt(12, minInt(40, width-24))

	if m.selectedIdx >= len(m.containers) {
		return m.idleResourceLines(chartW, chartH)
	}
	c := m.containers[m.selectedIdx]

	barW := maxInt(10, minInt(40, width-20))
	bar := func(name string, ratio float64) string {
		return fmt.Sprintf("%-10s%s %3.0f%%", name, renderProgressBar(ratio, barW, ratioColor(ratio)), ratio*100)
	}

	memRatio := 0.0
	if c.MemMax > 0 {
		memRatio = float64(c.MemCurrent) / float64(c.MemMax)
	}
	cores := cpuCores(c.State.CPUsLimit)
	cpuScale := cores * 100 // 100% of one core per core allowed
	cpuNote := coresText(m.cpuPercent[c.State.PID], cores) + " (no CPU limit set)"
	if c.State.CPUsLimit > 0 {
		cpuNote = fmt.Sprintf("%s (its limit), slowed %d times", coresText(m.cpuPercent[c.State.PID], cores), c.CPUThrottled)
	}
	pidsRatio := 0.0
	if c.PIDsMax > 0 {
		pidsRatio = float64(c.PIDsCurrent) / float64(c.PIDsMax)
	}

	lines := []string{
		colored("39", fmt.Sprintf("RESOURCES :: PID %d (%s)", c.State.PID, c.State.Image)),
		bar("MEMORY", memRatio),
		colored("244", fmt.Sprintf("  %s used of %s allowed, peak %s", formatBytes(c.MemCurrent), formatBytes(c.MemMax), formatBytes(c.MemPeak))),
		m.cacheLine(),
		bar("CPU", math.Min(1, m.cpuPercent[c.State.PID]/cpuScale)),
		colored("244", "  "+cpuNote),
		bar("PROCESSES", pidsRatio),
		colored("244", fmt.Sprintf("  %d running of %s allowed", c.PIDsCurrent, c.State.PIDsLimit)),
		"Bar key:  " + colored("42", "■ normal") + "  " + colored("214", "■ high (60%+)") + "  " + colored("196", "■ near limit (85%+)"),
	}

	lines = append(lines, chartBlock(chartW,
		chart{"CPU % of allowed", renderBrailleChart(m.cpuHistory[c.State.PID], chartW, chartH, cpuScale, ""), 100, "%"},
		chart{"Memory % of limit", renderBrailleChart(m.memHistory[c.State.PID], chartW, chartH, 100, ""), 100, "%"})...)

	seg, _ := renderSegmentedMemBar(c.MemAnon, c.MemFile, c.MemKernel, c.MemMax, mixW)
	return append(lines, memoryMix(seg, c.MemAnon, c.MemFile, c.MemKernel, "free")...)
}

// cpuCores is how many cores a container may use: its --cpus limit, else all of them.
func cpuCores(limit float64) float64 {
	all := float64(runtime.NumCPU())
	if limit > 0 && limit < all {
		return limit
	}
	return all
}

// coresText turns a "percent of one core" reading into "3.9 of 4 cores".
func coresText(percent, cores float64) string {
	trim := func(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }
	return trim(math.Min(percent/100, cores)) + " of " + trim(cores) + " cores"
}

// containerMemory is the memory in use by all running containers.
func (m *monModel) containerMemory() (total int64) {
	for _, c := range m.containers {
		total += c.MemCurrent
	}
	return total
}

// cacheLine reports the file cache Linux keeps for the whole user session.
func (m *monModel) cacheLine() string {
	return colored("244", fmt.Sprintf("Session cache %s (reusable: Linux frees it when needed)", formatBytes(m.sessionCache)))
}

// idleResourceLines is shown while no container is running.
func (m *monModel) idleResourceLines(chartW, chartH int) []string {
	peak := 0.0
	for _, v := range m.ctrMemHist {
		peak = math.Max(peak, v)
	}
	ramScale := math.Max(128, peak*1.5)
	lines := []string{
		colored("39", "NO CONTAINERS RUNNING"),
		fmt.Sprintf("CONTAINER MEMORY  %s", formatBytes(m.containerMemory())),
		m.cacheLine(),
		fmt.Sprintf("CPU       %s (your whole session)", coresText(m.hostCPUPct, cpuCores(0))),
		"",
	}
	return append(lines, chartBlock(chartW,
		chart{"CPU % of all cores", renderBrailleChart(m.hostCPUHist, chartW, chartH, 100*cpuCores(0), "42"), 100, "%"},
		chart{"Container MB", renderBrailleChart(m.ctrMemHist, chartW, chartH, ramScale, "45"), ramScale, "M"})...)
}

const axisWidth = 6 // five label columns and the axis line

type chart struct {
	title string
	rows  []string
	max   float64 // value at the top of the y-axis
	unit  string
}

// yAxis labels the top, middle and bottom rows. A label marks its row's upper
// edge, except on the bottom row, which marks zero.
func yAxis(row, height int, max float64, unit string) string {
	label, tick := "", "│"
	switch row {
	case height - 1:
		label, tick = "0"+unit, "┤"
	case 0, height / 2:
		label, tick = fmt.Sprintf("%.0f%s", max*float64(height-row)/float64(height), unit), "┤"
	}
	return colored("244", fmt.Sprintf("%5s%s", label, tick))
}

// chartBlock places two titled charts side by side above a time axis.
func chartBlock(width int, left, right chart) []string {
	pad := func(s string, n int) string {
		s = truncateRunes(s, n)
		return s + strings.Repeat(" ", n-len([]rune(s)))
	}
	full := width + axisWidth
	title := func(c chart) string {
		if t := fmt.Sprintf("%s  (1 col = %.1fs)", c.title, columnSpan.Seconds()); len(t) <= full {
			return pad(t, full)
		}
		return pad(c.title, full)
	}
	lines := []string{title(left) + "  " + title(right)}
	for i := range left.rows {
		lines = append(lines, yAxis(i, len(left.rows), left.max, left.unit)+left.rows[i]+"  "+
			yAxis(i, len(right.rows), right.max, right.unit)+right.rows[i])
	}
	ticks, labels := timeAxis(width)
	corner := strings.Repeat(" ", axisWidth-1) + "└"
	margin := strings.Repeat(" ", axisWidth)
	return append(lines,
		colored("244", corner+ticks+"  "+corner+ticks),
		colored("244", margin+labels+"  "+margin+labels))
}

// columnSpan is the time one chart column covers: two samples, one per tick.
const columnSpan = 2 * monTickInterval

// timeAxis returns the tick line and the "seconds ago" labels under a chart.
func timeAxis(width int) (string, string) {
	parts := 2
	if width >= 28 {
		parts = 4
	}
	ticks := []rune(strings.Repeat("─", width))
	labels := []rune(strings.Repeat(" ", width))
	for i := 0; i <= parts; i++ {
		col := i * (width - 1) / parts
		ticks[col] = '┬'
		text := "now"
		if i < parts {
			text = fmt.Sprintf("-%.0fs", (time.Duration(width-col) * columnSpan).Seconds())
		}
		// Centre the label on its tick without running off either end.
		start := maxInt(0, minInt(width-len(text), col-len(text)/2))
		copy(labels[start:], []rune(text))
	}
	return string(ticks), string(labels)
}

// memoryMix is the composition bar followed by a key for each of its colours.
func memoryMix(bar string, program, cache, kernel int64, free string) []string {
	key := colored("205", "█ program data "+formatBytes(program)) + "  " + colored("45", "▓ file cache "+formatBytes(cache))
	key2 := colored("214", "▒ kernel "+formatBytes(kernel))
	if free != "" {
		key2 += "  " + colored("244", "░ "+free)
	}
	return []string{"Memory is " + bar, "  " + key, "  " + key2}
}
