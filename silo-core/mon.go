package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	monTickInterval = 250 * time.Millisecond
	maxHistoryPts   = 44
)

type monTickMsg time.Time

type execFinishedMsg struct {
	label string
	err   error
}

type bgDemoStartedMsg struct {
	label string
	err   error
}

type cpuSample struct {
	usageUsec int64
	at        time.Time
}

const (
	focusContainers = iota
	focusFS
	focusCrashes
)

// hostMonSummary caches static host kernel/environment metadata shown in the TUI header.
type hostMonSummary struct {
	Kernel   string
	Mode     string
	Cgroup   string
	Images   int
	ImgBytes int64
	AppArmor string
}

// monModel holds the Bubble Tea v2 state for `silo mon`.
type monModel struct {
	width               int
	height              int
	tickCount           int
	now                 time.Time
	host                hostMonSummary
	containers          []LiveContainerSnapshot
	crashes             []CrashReport
	prevCPU             map[int]cpuSample
	cpuPercent          map[int]float64
	cpuHistory          map[int][]float64
	memHistory          map[int][]float64
	hostPrevCPU         cpuSample
	hostCPUPct          float64
	hostCPUHist         []float64
	hostMemHist         []float64
	hostMemCur          int64
	hostMemAnon         int64
	hostMemFile         int64
	hostMemKernel       int64
	selectedIdx         int
	selectedPID         int // selection follows this PID, not the row number
	seenCrashes         map[string]bool
	alert               CrashReport
	alertExtra          int
	alertUntil          time.Time
	crashIdx            int
	focus               int
	fsRelPath           string
	fsCursor            int
	fsUpperOnly         bool
	fsEntries           []FSEntry
	launchMenu          bool
	confirmKillAll      bool
	confirmClearCrashes bool
	showHelp            bool
	statusMsg           string
	logCache            map[string]logTailCache
}

type logTailCache struct {
	size    int64
	modNano int64
	lines   []string
}

func gatherHostMonSummary() hostMonSummary {
	_, _, rel := parseKernelVersion()
	mode := "Rootless"
	if os.Geteuid() == 0 {
		mode = "Root"
	}

	aa := "Off"
	if val, err := readTrimmedFile("/proc/sys/kernel/apparmor_restrict_unprivileged_userns"); err == nil && val == "1" {
		if cur, err := readTrimmedFile("/proc/self/attr/current"); err == nil {
			aa = cur
		} else {
			aa = "Restricted"
		}
	}

	imagesDir := GetImagesDir()
	imgCount := 0
	if entries, err := os.ReadDir(imagesDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				imgCount++
			}
		}
	}
	imgBytes, _ := getDirSize(imagesDir)

	return hostMonSummary{
		Kernel:   rel,
		Mode:     mode,
		Cgroup:   GetCgroupBaseDir(),
		Images:   imgCount,
		ImgBytes: imgBytes,
		AppArmor: aa,
	}
}

func newMonModel() monModel {
	m := monModel{
		width:       118,
		height:      34,
		now:         time.Now(),
		host:        gatherHostMonSummary(),
		prevCPU:     make(map[int]cpuSample),
		cpuPercent:  make(map[int]float64),
		cpuHistory:  make(map[int][]float64),
		memHistory:  make(map[int][]float64),
		logCache:    make(map[string]logTailCache),
		fsRelPath:   "/",
		fsUpperOnly: false,
		seenCrashes: make(map[string]bool),
	}
	for _, cr := range collectRecentCrashes(0) {
		m.seenCrashes[crashKey(cr)] = true
	}
	m.refreshTelemetry()
	return m
}

func (m *monModel) cachedLogTail(logPath string, maxLines int) []string {
	if logPath == "" {
		return nil
	}
	info, err := os.Stat(logPath)
	if err != nil {
		return nil
	}
	if m.logCache == nil {
		m.logCache = make(map[string]logTailCache)
	}
	if cached, ok := m.logCache[logPath]; ok && cached.size == info.Size() && cached.modNano == info.ModTime().UnixNano() {
		return cached.lines
	}
	lines := readLogTail(logPath, maxLines)
	m.logCache[logPath] = logTailCache{
		size:    info.Size(),
		modNano: info.ModTime().UnixNano(),
		lines:   lines,
	}
	return lines
}

func tickMonCmd() tea.Cmd {
	return tea.Tick(monTickInterval, func(t time.Time) tea.Msg {
		return monTickMsg(t)
	})
}

func (m *monModel) Init() tea.Cmd {
	return tickMonCmd()
}

func appendRing(hist []float64, val float64, capLen int) []float64 {
	hist = append(hist, val)
	if len(hist) > capLen {
		hist = hist[len(hist)-capLen:]
	}
	return hist
}

// refreshTelemetry samples active containers, host slice telemetry, history rings, and FS entries.
func (m *monModel) refreshTelemetry() {
	now := time.Now()
	m.now = now
	m.tickCount++
	m.containers = collectLiveContainers()
	m.crashes = collectRecentCrashes(12)

	// Sample delegated host slice telemetry so matrix charts stay alive even when idle.
	hostCgroup := m.host.Cgroup
	if cur, err := readTrimmedFile(filepath.Join(hostCgroup, "memory.current")); err == nil {
		m.hostMemCur, _ = strconv.ParseInt(cur, 10, 64)
	}
	hMemStat := readKeyValueFile(filepath.Join(hostCgroup, "memory.stat"))
	m.hostMemAnon, _ = strconv.ParseInt(hMemStat["anon"], 10, 64)
	m.hostMemFile, _ = strconv.ParseInt(hMemStat["file"], 10, 64)
	m.hostMemKernel, _ = strconv.ParseInt(hMemStat["kernel"], 10, 64)

	hCPUStat := readKeyValueFile(filepath.Join(hostCgroup, "cpu.stat"))
	hUsage, _ := strconv.ParseInt(hCPUStat["usage_usec"], 10, 64)
	if !m.hostPrevCPU.at.IsZero() {
		dt := now.Sub(m.hostPrevCPU.at).Microseconds()
		du := hUsage - m.hostPrevCPU.usageUsec
		if dt > 0 && du >= 0 {
			m.hostCPUPct = math.Min(100.0, (float64(du)/float64(dt))*100.0)
			m.hostCPUHist = appendRing(m.hostCPUHist, m.hostCPUPct, maxHistoryPts)
		}
	}
	m.hostPrevCPU = cpuSample{usageUsec: hUsage, at: now}
	m.hostMemHist = appendRing(m.hostMemHist, float64(m.hostMemCur)/(1024*1024), maxHistoryPts)

	// Sample per-container telemetry and history rings.
	activePIDs := make(map[int]bool, len(m.containers))
	for _, c := range m.containers {
		pid := c.State.PID
		activePIDs[pid] = true

		if prev, ok := m.prevCPU[pid]; ok {
			dtUsec := now.Sub(prev.at).Microseconds()
			du := c.CPUUsageUsec - prev.usageUsec
			if dtUsec > 0 && du >= 0 {
				pct := (float64(du) / float64(dtUsec)) * 100.0
				m.cpuPercent[pid] = pct
				m.cpuHistory[pid] = appendRing(m.cpuHistory[pid], pct, maxHistoryPts)
			}
		}
		m.prevCPU[pid] = cpuSample{usageUsec: c.CPUUsageUsec, at: now}

		memPct := 0.0
		if c.MemMax > 0 {
			memPct = (float64(c.MemCurrent) / float64(c.MemMax)) * 100.0
		}
		m.memHistory[pid] = appendRing(m.memHistory[pid], memPct, maxHistoryPts)
	}

	for pid := range m.prevCPU {
		if !activePIDs[pid] {
			delete(m.prevCPU, pid)
			delete(m.cpuPercent, pid)
			delete(m.cpuHistory, pid)
			delete(m.memHistory, pid)
		}
	}

	m.syncSelection()
	m.noteCrashes(m.crashes)
	if m.crashIdx >= len(m.crashes) {
		m.crashIdx = maxInt(0, len(m.crashes)-1)
	}

	m.refreshFSEntries()
}

// syncSelection keeps the cursor on the same container when the list reorders.
// If that container has exited, the cursor stays on the nearest row.
func (m *monModel) syncSelection() {
	prev := m.selectedPID
	for i, c := range m.containers {
		if c.State.PID == prev {
			m.selectedIdx = i
			return
		}
	}
	m.selectedIdx = maxInt(0, minInt(m.selectedIdx, len(m.containers)-1))
	m.selectedPID = 0
	if len(m.containers) > 0 {
		m.selectedPID = m.containers[m.selectedIdx].State.PID
	}
	if m.selectedPID != prev {
		m.fsRelPath = "/"
		m.fsCursor = 0
	}
}

func crashKey(cr CrashReport) string {
	return fmt.Sprintf("%s|%d|%s", cr.Timestamp, cr.ContainerPID, cr.FailureReason)
}

// noteCrashes raises the alert banner for reports not seen before (newest first).
func (m *monModel) noteCrashes(crashes []CrashReport) {
	fresh := 0
	for _, cr := range crashes {
		key := crashKey(cr)
		if m.seenCrashes[key] {
			continue
		}
		if m.seenCrashes == nil {
			m.seenCrashes = make(map[string]bool)
		}
		m.seenCrashes[key] = true
		if fresh == 0 {
			m.alert = cr
		}
		fresh++
	}
	if fresh > 0 {
		m.alertExtra = fresh - 1
		m.alertUntil = m.now.Add(alertDuration)
	}
}

// crashStyles gives each failure type its own banner title and colours (bright, dim).
var crashStyles = map[string]struct{ title, color, dim string }{
	"OUT_OF_MEMORY_KILL":  {"OOM KILLED", "196", "88"},
	"TIME_LIMIT_EXCEEDED": {"TIME LIMIT EXCEEDED", "208", "130"},
	"PID_LIMIT_BREACHED":  {"PID LIMIT BREACHED", "170", "90"},
	"MANUAL_KILL":         {"KILLED BY USER", "33", "24"},
}

func crashStyle(reason string) (title, color, dim string) {
	if s, ok := crashStyles[reason]; ok {
		return s.title, s.color, s.dim
	}
	return reason, "196", "88"
}

// alertText is the banner headline for the current alert.
func (m *monModel) alertText() string {
	title, _, _ := crashStyle(m.alert.FailureReason)
	text := fmt.Sprintf("!!  %s  ::  PID %d  !!", title, m.alert.ContainerPID)
	if m.alertExtra > 0 {
		text += fmt.Sprintf("  (+%d more)", m.alertExtra)
	}
	return text
}

// refreshFSEntries populates the interactive FS Explorer from the selected container or image cache.
func (m *monModel) refreshFSEntries() {
	if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
		c := m.containers[m.selectedIdx]
		mergedRoot := fmt.Sprintf("/proc/%d/root", c.State.PID)
		m.fsEntries = listContainerFS(c.State.UpperDir, mergedRoot, m.fsRelPath, m.fsUpperOnly)
	} else {
		m.fsEntries = listContainerFS("", GetImagesDir(), m.fsRelPath, false)
	}
	if m.fsCursor >= len(m.fsEntries) {
		m.fsCursor = maxInt(0, len(m.fsEntries)-1)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func setFreezeState(c LiveContainerSnapshot, freeze bool) error {
	val := "0"
	if freeze {
		val = "1"
	}
	return os.WriteFile(filepath.Join(c.State.CgroupDir, "cgroup.freeze"), []byte(val), 0644)
}

func killCgroupContainer(c LiveContainerSnapshot) error {
	// Read usage first: the supervisor removes the cgroup once the container dies.
	peak := readPeakMemory(c.State.CgroupDir)
	usage, throttledNr, throttledUsec := readCPUStatMetrics(c.State.CgroupDir)
	if err := os.WriteFile(filepath.Join(c.State.CgroupDir, "cgroup.kill"), []byte("1"), 0644); err != nil {
		return err
	}
	// The kill succeeded; failing to record it is not a kill failure.
	_, _ = writeCrashReport(CrashReport{
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
		ContainerPID:     c.State.PID,
		FailureReason:    "MANUAL_KILL",
		MemoryLimitBytes: c.State.MemoryLimitBytes,
		PeakMemoryBytes:  peak,
		CPUUsageUsec:     usage,
		CPUThrottledNr:   throttledNr,
		CPUThrottledUsec: throttledUsec,
		LogPath:          c.State.LogPath,
	})
	return nil
}

const alertDuration = 3 * time.Second

// backgroundDemos are launch-menu entries 2-4; entry 5 starts all of them.
var backgroundDemos = []struct {
	label string
	args  []string
}{
	{"CPU Throttle Demo (--cpus 0.25)", []string{
		"run", "--image", "alpine", "--cpus", "0.25", "-t", "12s",
		"/bin/sh", "-c", "echo 'Starting CPU loop (quota 0.25 cores)...'; i=0; while [ $i -lt 50000 ]; do i=$((i+1)); if [ $((i % 10000)) -eq 0 ]; then echo \"tick $i\"; fi; done; echo 'CPU loop done'"}},
	{"OOM Ramp Demo (-m 20m)", []string{
		"run", "-m", "20m", "--image", "python",
		"/bin/sh", "-c", "python3 -c 'import time; print(\"Allocating slowly toward 20MB cap...\"); a=[]; [ (a.append(bytearray(2*1024*1024)), print(f\"Allocated {(i+1)*2}MB\", flush=True), time.sleep(0.4)) for i in range(15) ]'"}},
	{"Timeout Demo (-t 3s)", []string{
		"run", "--image", "alpine", "-t", "3s",
		"/bin/sh", "-c", "i=1; while true; do echo \"heartbeat $i\"; i=$((i+1)); sleep 0.5; done"}},
}

func spawnBackgroundDemo(label string, siloArgs ...string) tea.Cmd {
	return func() tea.Msg {
		exe := resolveSiloExecutable()
		cmd := exec.Command(exe, siloArgs...)
		cmd.Env = append(os.Environ(), "SILO_TEE_LOG=1")
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return bgDemoStartedMsg{label: label, err: err}
		}
		go func() {
			_ = cmd.Wait()
		}()
		return bgDemoStartedMsg{label: label}
	}
}

func (m *monModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case monTickMsg:
		m.refreshTelemetry()
		return m, tickMonCmd()

	case execFinishedMsg:
		m.refreshTelemetry()
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("%s exited: %v", msg.label, msg.err)
		} else {
			m.statusMsg = fmt.Sprintf("%s exited cleanly", msg.label)
		}
		return m, nil

	case bgDemoStartedMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Failed to start %s: %v", msg.label, msg.err)
		} else {
			m.statusMsg = fmt.Sprintf("Launched %s in background", msg.label)
		}
		m.refreshTelemetry()
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()

		if m.confirmKillAll {
			switch key {
			case "y", "Y":
				killed := 0
				for _, c := range m.containers {
					if err := killCgroupContainer(c); err == nil {
						killed++
					}
				}
				m.statusMsg = fmt.Sprintf("Killed %d container(s)", killed)
				return m, tea.Quit
			default:
				m.confirmKillAll = false
				m.statusMsg = "Kill-all quit cancelled"
				return m, nil
			}
		}

		if m.confirmClearCrashes {
			switch key {
			case "y", "Y", "c":
				m.confirmClearCrashes = false
				crashesDir := filepath.Join(GetRuntimeDir(), "crashes")
				_ = removeAllSafe(crashesDir)
				_ = os.MkdirAll(crashesDir, 0700)
				m.refreshTelemetry()
				m.statusMsg = "Cleared historical crash dumps"
				return m, nil
			default:
				m.confirmClearCrashes = false
				m.statusMsg = "Clear crash dumps cancelled"
				return m, nil
			}
		}

		if m.launchMenu {
			switch key {
			case "esc", "q", "n":
				m.launchMenu = false
				return m, nil
			case "1":
				m.launchMenu = false
				exe := resolveSiloExecutable()
				c := exec.Command(exe, "run", "--image", "alpine", "/bin/sh")
				return m, tea.ExecProcess(c, func(err error) tea.Msg {
					return execFinishedMsg{label: "Interactive shell", err: err}
				})
			case "2", "3", "4":
				m.launchMenu = false
				d := backgroundDemos[key[0]-'2']
				return m, spawnBackgroundDemo(d.label, d.args...)
			case "5":
				m.launchMenu = false
				cmds := make([]tea.Cmd, len(backgroundDemos))
				for i, d := range backgroundDemos {
					cmds[i] = spawnBackgroundDemo(d.label, d.args...)
				}
				return m, tea.Batch(cmds...)
			}
			return m, nil
		}

		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "Q":
			if len(m.containers) == 0 {
				return m, tea.Quit
			}
			m.confirmKillAll = true
			return m, nil
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "tab":
			m.focus = (m.focus + 1) % 3
			return m, nil
		case "f":
			m.focus = focusFS
			m.refreshFSEntries()
			return m, nil
		case "u":
			m.fsUpperOnly = !m.fsUpperOnly
			m.fsRelPath = "/"
			m.fsCursor = 0
			m.refreshFSEntries()
			modeName := "Merged FS"
			if m.fsUpperOnly {
				modeName = "OverlayFS UpperDiff Only"
			}
			m.statusMsg = "FS Explorer mode: " + modeName
			return m, nil
		case "enter", "l", "right":
			if m.focus == focusFS && len(m.fsEntries) > 0 && m.fsCursor < len(m.fsEntries) {
				ent := m.fsEntries[m.fsCursor]
				if ent.IsDir {
					m.fsRelPath = ent.RelPath
					m.fsCursor = 0
					m.refreshFSEntries()
				}
			}
			return m, nil
		case "backspace", "h", "left":
			if m.focus == focusFS && m.fsRelPath != "/" {
				parent := filepath.ToSlash(filepath.Dir(m.fsRelPath))
				if parent == "." || parent == "" {
					parent = "/"
				}
				m.fsRelPath = parent
				m.fsCursor = 0
				m.refreshFSEntries()
			}
			return m, nil
		case "n":
			m.launchMenu = true
			return m, nil
		case "j", "down":
			switch m.focus {
			case focusContainers:
				if len(m.containers) > 0 {
					m.selectedIdx = minInt(m.selectedIdx+1, len(m.containers)-1)
					m.selectedPID = m.containers[m.selectedIdx].State.PID
					m.fsRelPath = "/"
					m.fsCursor = 0
					m.refreshFSEntries()
				}
			case focusFS:
				if len(m.fsEntries) > 0 {
					m.fsCursor = minInt(m.fsCursor+1, len(m.fsEntries)-1)
				}
			case focusCrashes:
				if len(m.crashes) > 0 {
					m.crashIdx = minInt(m.crashIdx+1, len(m.crashes)-1)
				}
			}
			return m, nil
		case "k", "up":
			switch m.focus {
			case focusContainers:
				if len(m.containers) > 0 {
					m.selectedIdx = maxInt(0, m.selectedIdx-1)
					m.selectedPID = m.containers[m.selectedIdx].State.PID
					m.fsRelPath = "/"
					m.fsCursor = 0
					m.refreshFSEntries()
				}
			case focusFS:
				if len(m.fsEntries) > 0 {
					m.fsCursor = maxInt(0, m.fsCursor-1)
				}
			case focusCrashes:
				if len(m.crashes) > 0 {
					m.crashIdx = maxInt(0, m.crashIdx-1)
				}
			}
			return m, nil
		case "p":
			if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
				c := m.containers[m.selectedIdx]
				if err := setFreezeState(c, true); err != nil {
					m.statusMsg = fmt.Sprintf("Freeze failed: %v", err)
				} else {
					m.statusMsg = fmt.Sprintf("FROZEN PID %d (cgroup.freeze=1)", c.State.PID)
					m.refreshTelemetry()
				}
			}
			return m, nil
		case "r":
			if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
				c := m.containers[m.selectedIdx]
				if err := setFreezeState(c, false); err != nil {
					m.statusMsg = fmt.Sprintf("Resume failed: %v", err)
				} else {
					m.statusMsg = fmt.Sprintf("RESUMED PID %d (cgroup.freeze=0)", c.State.PID)
					m.refreshTelemetry()
				}
			}
			return m, nil
		case "x", "K":
			if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
				c := m.containers[m.selectedIdx]
				if err := killCgroupContainer(c); err != nil {
					m.statusMsg = fmt.Sprintf("Kill failed: %v", err)
				} else {
					m.statusMsg = fmt.Sprintf("Terminated PID %d via cgroup.kill", c.State.PID)
					m.refreshTelemetry()
				}
			}
			return m, nil
		case "c":
			if len(m.crashes) == 0 {
				m.statusMsg = "No historical crash dumps to clear"
				return m, nil
			}
			m.confirmClearCrashes = true
			return m, nil
		}
	}
	return m, nil
}

// renderProgressBar builds a clean block progress gauge of fixed barWidth cells.
func renderProgressBar(ratio float64, barWidth int, fillColor string) string {
	if barWidth < 4 {
		barWidth = 4
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio*float64(barWidth) + 0.5)
	if filled > barWidth {
		filled = barWidth
	}
	empty := barWidth - filled

	fillStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(fillColor))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	return "[" + fillStyle.Render(strings.Repeat("█", filled)) + emptyStyle.Render(strings.Repeat("░", empty)) + "]"
}

// renderBrailleChart renders a btop-style 2x4 Unicode Braille area matrix chart over width x height cells.
func renderBrailleChart(samples []float64, width, height int, maxVal float64, color string) []string {
	if width < 4 {
		width = 4
	}
	if height < 2 {
		height = 2
	}
	if maxVal <= 0 {
		maxVal = 100.0
	}

	cols := width * 2
	dotsH := height * 4
	series := make([]int, cols)
	if len(samples) > 0 {
		start := 0
		if len(samples) > cols {
			start = len(samples) - cols
		}
		offset := cols - (len(samples) - start)
		for i := start; i < len(samples); i++ {
			v := samples[i] / maxVal
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			dots := int(math.Round(v * float64(dotsH)))
			if samples[i] > 0 && dots == 0 {
				dots = 1
			}
			series[offset+(i-start)] = dots
		}
	}

	leftBits := [4]rune{0x01, 0x02, 0x04, 0x40}
	rightBits := [4]rune{0x08, 0x10, 0x20, 0x80}
	st := lipgloss.NewStyle().Foreground(lipgloss.Color(color))

	lines := make([]string, height)
	for r := 0; r < height; r++ {
		var rowRunes strings.Builder
		for c := 0; c < width; c++ {
			lDots := series[c*2]
			rDots := series[c*2+1]
			var mask rune
			for subY := 0; subY < 4; subY++ {
				dotRowFromBottom := (height-1-r)*4 + (3 - subY)
				if lDots > dotRowFromBottom {
					mask |= leftBits[subY]
				}
				if rDots > dotRowFromBottom {
					mask |= rightBits[subY]
				}
			}
			rowRunes.WriteRune(0x2800 + mask)
		}
		lines[r] = st.Render(rowRunes.String())
	}
	return lines
}

// renderSegmentedMemBar draws a proportional multi-segment memory composition bar + ASCII donut ring.
func renderSegmentedMemBar(anon, file, kernel, totalCap int64, width int) (string, string) {
	if width < 8 {
		width = 8
	}
	if totalCap <= 0 {
		totalCap = maxInt64(1, anon+file+kernel)
	}
	used := anon + file + kernel
	usedPct := int(math.Round(math.Min(100.0, float64(used)/float64(totalCap)*100.0)))

	segCells := func(v int64) int {
		if v <= 0 || totalCap <= 0 {
			return 0
		}
		n := int(math.Round(float64(v) / float64(totalCap) * float64(width)))
		if n == 0 && v > 0 {
			n = 1
		}
		return n
	}

	nAnon := segCells(anon)
	nFile := segCells(file)
	nKern := segCells(kernel)
	sum := nAnon + nFile + nKern
	for sum > width {
		if nFile >= nAnon && nFile > 0 {
			nFile--
		} else if nAnon > 0 {
			nAnon--
		} else if nKern > 0 {
			nKern--
		}
		sum = nAnon + nFile + nKern
	}
	nFree := maxInt(0, width-sum)

	sAnon := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render(strings.Repeat("█", nAnon))
	sFile := lipgloss.NewStyle().Foreground(lipgloss.Color("45")).Render(strings.Repeat("▓", nFile))
	sKern := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render(strings.Repeat("▒", nKern))
	sFree := lipgloss.NewStyle().Foreground(lipgloss.Color("238")).Render(strings.Repeat("░", nFree))

	ringColor := ratioColor(float64(usedPct) / 100.0)
	ringSt := lipgloss.NewStyle().Foreground(lipgloss.Color(ringColor)).Bold(true)
	donut := ringSt.Render(fmt.Sprintf("(%3d%%)", usedPct))
	return "[" + sAnon + sFile + sKern + sFree + "]", donut
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func truncateRunes(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}

func ratioColor(ratio float64) string {
	if ratio >= 0.85 {
		return "196"
	}
	if ratio >= 0.60 {
		return "214"
	}
	return "42"
}

// siloBotMood computes a quirky Watch Dogs 2 / Wrench-inspired status face and quip.
func (m *monModel) siloBotMood() (string, string, string) {
	spinners := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spin := spinners[m.tickCount%len(spinners)]

	if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
		c := m.containers[m.selectedIdx]
		if c.Frozen {
			return "[❄_❄]", "FROZEN :: cgroup.freeze=1", "39"
		}
		memRatio := 0.0
		if c.MemMax > 0 {
			memRatio = float64(c.MemCurrent) / float64(c.MemMax)
		}
		if memRatio >= 0.80 || c.CPUThrottled > 20 {
			return "[°Д°]", spin + " PRESSURE :: limits biting", "214"
		}
		return "[◉_◉]", spin + " ISOLATING :: namespaces locked", "42"
	}
	if len(m.crashes) > 0 {
		latest := m.crashes[0]
		return "[x_x]", "LAST CRASH :: " + latest.FailureReason, "196"
	}
	return "[─‿─]", spin + " IDLE :: kernel nominal", "86"
}

func (m *monModel) View() tea.View {
	w := maxInt(m.width, 76)

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	mutedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	accentStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true)
	warnStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	dangerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	okStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	anonStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	cacheStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("45"))

	paneBorder := func(active bool) lipgloss.Style {
		borderColor := "239"
		if active {
			borderColor = "51"
		}
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(borderColor)).
			Padding(0, 1)
	}

	// 1. Header Bar with Silo Bot Mood & Datetime
	face, quip, moodColor := m.siloBotMood()
	moodSt := lipgloss.NewStyle().Foreground(lipgloss.Color(moodColor)).Bold(true)
	headerLeft := titleStyle.Render(fmt.Sprintf(" SILO://MON %s ", Version)) +
		moodSt.Render(face+" "+quip) +
		mutedStyle.Render(fmt.Sprintf(" | Linux %s | %s", m.host.Kernel, m.host.Mode))
	clockStr := accentStyle.Render(m.now.Format("2006-01-02 15:04:05 MST "))
	padGap := maxInt(1, w-lipgloss.Width(headerLeft)-lipgloss.Width(clockStr)-2)
	headerLine := lipgloss.NewStyle().MaxWidth(w - 4).Render(headerLeft + strings.Repeat(" ", padGap) + clockStr)
	headerColor, alertColor := "39", "196"
	alerting := m.now.Before(m.alertUntil)
	if alerting {
		_, bright, dim := crashStyle(m.alert.FailureReason)
		alertColor = bright
		if m.tickCount%2 == 1 {
			alertColor = dim
		}
		headerColor = alertColor
		headerLine = lipgloss.NewStyle().
			Width(w - 4).Align(lipgloss.Center).Bold(true).
			Foreground(lipgloss.Color("231")).Background(lipgloss.Color(alertColor)).
			Render(truncateRunes(m.alertText(), w-4))
	}
	headerBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(headerColor)).
		Width(w - 2).
		Render(headerLine)

	// Asymmetric column split (37% / 63% top, 54% / 46% mid)
	wide := w >= 96
	topLeftW, topRightW := w-2, w-2
	midLeftW, midRightW := w-2, w-2
	if wide {
		usable := w - 4
		topLeftW = (usable * 37) / 100
		topRightW = usable - topLeftW
		midLeftW = (usable * 54) / 100
		midRightW = usable - midLeftW
	}

	// 2. Top-Left (37%): Active Containers + Quirky Host Card
	var listLines []string
	focusTag := ""
	if m.focus == focusContainers {
		focusTag = okStyle.Render(" [FOCUSED]")
	}
	listLines = append(listLines, accentStyle.Render(fmt.Sprintf("CONTAINERS (%d)", len(m.containers)))+focusTag)
	if len(m.containers) == 0 {
		listLines = append(listLines,
			mutedStyle.Render("  No active containers."),
			mutedStyle.Render("  [n] Launch stress demo / shell"),
			mutedStyle.Render("  Or run './silo run ...'"),
			"",
			mutedStyle.Render(fmt.Sprintf("  Images Cached : %d (%s)", m.host.Images, formatBytes(m.host.ImgBytes))),
			mutedStyle.Render("  AppArmor      : "+truncateRunes(m.host.AppArmor, maxInt(8, topLeftW-20))),
		)
	} else {
		first := maxInt(0, m.selectedIdx-4)
		for i := first; i < minInt(len(m.containers), first+5); i++ {
			c := m.containers[i]
			cursor := "  "
			if i == m.selectedIdx {
				cursor = accentStyle.Render("▶ ")
			}
			stBadge := okStyle.Render("RUN ")
			if c.Frozen {
				stBadge = warnStyle.Render("PAUS")
			}
			pct := m.cpuPercent[c.State.PID]
			cmdShort := truncateRunes(strings.Join(c.State.Args, " "), maxInt(6, topLeftW-31))
			row := fmt.Sprintf("%s#%-5d %-6s %s %4.0f%% %s",
				cursor, c.State.PID, truncateRunes(c.State.Image, 6), stBadge, pct, cmdShort)
			listLines = append(listLines, lipgloss.NewStyle().MaxWidth(topLeftW-4).Render(row))
		}
		if len(m.containers) < 4 {
			c := m.containers[m.selectedIdx]
			listLines = append(listLines,
				"",
				mutedStyle.Render(fmt.Sprintf("  Uptime: %s  |  Images: %d (%s)",
					c.Uptime.Truncate(100*time.Millisecond), m.host.Images, formatBytes(m.host.ImgBytes))),
			)
		}
	}
	containersPane := paneBorder(m.focus == focusContainers).
		Width(topLeftW).Height(10).
		Render(strings.Join(listLines, "\n"))

	// 3. Top-Right (63%): Resource Progress Bars + Braille Matrix Charts + Segmented Memory Bar
	var gaugeLines []string
	chartW := maxInt(14, minInt(22, (topRightW-16)/2))
	barW := maxInt(10, minInt(24, topRightW-38))

	if len(m.containers) > 0 && m.selectedIdx < len(m.containers) {
		c := m.containers[m.selectedIdx]
		memRatio := 0.0
		if c.MemMax > 0 {
			memRatio = float64(c.MemCurrent) / float64(c.MemMax)
		}
		pidsRatio := 0.0
		if c.PIDsMax > 0 {
			pidsRatio = float64(c.PIDsCurrent) / float64(c.PIDsMax)
		}
		cpuPct := m.cpuPercent[c.State.PID]
		cpuScale := 100.0
		if c.State.CPUsLimit > 0 {
			cpuScale = c.State.CPUsLimit * 100.0
		}
		cpuRatio := cpuPct / cpuScale

		gaugeLines = append(gaugeLines,
			accentStyle.Render(fmt.Sprintf("TELEMETRY :: PID %d (%s)", c.State.PID, c.State.Image)),
			fmt.Sprintf("RAM  %s %s/%s (Peak %s)", renderProgressBar(memRatio, barW, ratioColor(memRatio)),
				formatBytes(c.MemCurrent), formatBytes(c.MemMax), formatBytes(c.MemPeak)),
			fmt.Sprintf("CPU  %s %5.1f%% | Thr %dx | PIDs %s %d/%s",
				renderProgressBar(cpuRatio, maxInt(8, barW/2), ratioColor(cpuRatio)), cpuPct, c.CPUThrottled,
				renderProgressBar(pidsRatio, 6, ratioColor(pidsRatio)), c.PIDsCurrent, c.State.PIDsLimit),
		)

		cpuChart := renderBrailleChart(m.cpuHistory[c.State.PID], chartW, 3, cpuScale, "39")
		memChart := renderBrailleChart(m.memHistory[c.State.PID], chartW, 3, 100.0, "205")
		gaugeLines = append(gaugeLines,
			mutedStyle.Render(fmt.Sprintf("CPU Matrix (%s)%sRAM Matrix (%s)",
				strings.Repeat("─", maxInt(2, chartW-12)), "  ", strings.Repeat("─", maxInt(2, chartW-12)))),
		)
		for i := 0; i < 3; i++ {
			gaugeLines = append(gaugeLines, cpuChart[i]+"  "+memChart[i])
		}

		segBar, donut := renderSegmentedMemBar(c.MemAnon, c.MemFile, c.MemKernel, c.MemMax, maxInt(12, topRightW-46))
		gaugeLines = append(gaugeLines,
			fmt.Sprintf("MEM MIX %s %s  %s %s %s",
				segBar, donut,
				anonStyle.Render("■Anon:"+formatBytes(c.MemAnon)),
				cacheStyle.Render("▓Cache:"+formatBytes(c.MemFile)),
				warnStyle.Render("▒Kern:"+formatBytes(c.MemKernel))),
		)
	} else {
		// Idle host cgroup slice telemetry so charts remain vibrant and responsive!
		gaugeLines = append(gaugeLines,
			accentStyle.Render("HOST CGROUP SLICE TELEMETRY (IDLE MONITOR)"),
			mutedStyle.Render(fmt.Sprintf("Slice RAM: %s  |  CPU: %5.1f%%  |  Cached Images: %d (%s)",
				formatBytes(m.hostMemCur), m.hostCPUPct, m.host.Images, formatBytes(m.host.ImgBytes))),
		)
		cpuChart := renderBrailleChart(m.hostCPUHist, chartW, 3, 100.0, "42")
		memChart := renderBrailleChart(m.hostMemHist, chartW, 3, math.Max(128.0, float64(m.hostMemCur)/(1024*1024)*1.5), "45")
		gaugeLines = append(gaugeLines,
			mutedStyle.Render(fmt.Sprintf("Host CPU%% Matrix%sHost RAM Matrix", strings.Repeat(" ", maxInt(2, chartW-14)))),
		)
		for i := 0; i < 3; i++ {
			gaugeLines = append(gaugeLines, cpuChart[i]+"  "+memChart[i])
		}
		segBar, donut := renderSegmentedMemBar(m.hostMemAnon, m.hostMemFile, m.hostMemKernel, maxInt64(m.hostMemCur*2, 1), maxInt(12, topRightW-46))
		gaugeLines = append(gaugeLines,
			fmt.Sprintf("SLICE %s %s  %s %s %s",
				segBar, donut,
				anonStyle.Render("■Anon:"+formatBytes(m.hostMemAnon)),
				cacheStyle.Render("▓Cache:"+formatBytes(m.hostMemFile)),
				warnStyle.Render("▒Kern:"+formatBytes(m.hostMemKernel))),
		)
	}
	for idx := range gaugeLines {
		gaugeLines[idx] = lipgloss.NewStyle().MaxWidth(topRightW - 4).Render(gaugeLines[idx])
	}
	gaugesPane := paneBorder(false).
		Width(topRightW).Height(10).
		Render(strings.Join(gaugeLines, "\n"))

	// 4. Mid-Left (54%): Interactive OverlayFS / Rootfs Folder Explorer [f]
	var fsLines []string
	fsFocusTag := ""
	if m.focus == focusFS {
		fsFocusTag = okStyle.Render(" [FOCUSED]")
	}
	fsModeTag := cacheStyle.Render("MERGED")
	if m.fsUpperOnly {
		fsModeTag = okStyle.Render("UPPERDIFF")
	}
	if len(m.containers) == 0 {
		fsModeTag = mutedStyle.Render("IMAGES CACHE")
	}
	fsHeader := accentStyle.Render("FS EXPLORER ") + fsModeTag + fsFocusTag + mutedStyle.Render("  [f] focus [u] diff [Enter/h] nav")
	fsLines = append(fsLines,
		lipgloss.NewStyle().MaxWidth(midLeftW-4).Render(fsHeader),
		mutedStyle.Render(truncateRunes("  Path: "+m.fsRelPath, midLeftW-4)),
	)
	if len(m.fsEntries) == 0 {
		fsLines = append(fsLines, mutedStyle.Render("  (empty directory / no upper-layer modifications yet)"))
	} else {
		maxRows := 6
		startIdx := 0
		if m.fsCursor >= maxRows {
			startIdx = m.fsCursor - maxRows + 1
		}
		endIdx := minInt(len(m.fsEntries), startIdx+maxRows)
		for i := startIdx; i < endIdx; i++ {
			ent := m.fsEntries[i]
			cur := "  "
			if i == m.fsCursor {
				cur = accentStyle.Render("▶ ")
			}
			tagStyled := mutedStyle.Render("[LOW]")
			switch ent.LayerTag {
			case "UPPER":
				tagStyled = okStyle.Render("[UP+]")
			case "WHITE":
				tagStyled = dangerStyle.Render("[WHT]")
			case "CACHE":
				tagStyled = cacheStyle.Render("[IMG]")
			}
			icon := "  "
			nameDisplay := ent.Name
			if ent.IsDir {
				icon = "📁"
				nameDisplay += "/"
			} else {
				icon = "📄"
			}
			row := fmt.Sprintf("%s%s %s %-*s %8s",
				cur, tagStyled, icon, maxInt(10, midLeftW-28),
				truncateRunes(nameDisplay, maxInt(10, midLeftW-28)), formatBytes(ent.Size))
			fsLines = append(fsLines, lipgloss.NewStyle().MaxWidth(midLeftW-4).Render(row))
		}
	}
	fsPane := paneBorder(m.focus == focusFS).
		Width(midLeftW).Height(10).
		Render(strings.Join(fsLines, "\n"))

	// 5. Mid-Right (46%): Kernel Namespaces & Live Output Tail
	var rightMidLines []string
	if len(m.containers) > 0 && m.selectedIdx < len(m.containers) && m.focus != focusCrashes {
		c := m.containers[m.selectedIdx]
		rightMidLines = append(rightMidLines,
			accentStyle.Render("NAMESPACES & LIVE STREAM"),
			truncateRunes(fmt.Sprintf("  pid=%s  uts=%s  net=%s", c.Namespaces["pid"], c.Namespaces["uts"], c.Namespaces["net"]), midRightW-4),
			truncateRunes(fmt.Sprintf("  mnt=%s  ipc=%s  usr=%s", c.Namespaces["mnt"], c.Namespaces["ipc"], c.Namespaces["user"]), midRightW-4),
			mutedStyle.Render("  ── stdout/stderr tail ──"),
		)
		tail := m.cachedLogTail(c.State.LogPath, 4)
		if c.State.LogPath == "" {
			rightMidLines = append(rightMidLines, mutedStyle.Render("  (interactive TTY — output on host terminal)"))
		} else if len(tail) == 0 {
			rightMidLines = append(rightMidLines, mutedStyle.Render("  (waiting for output...)"))
		} else {
			for _, ln := range tail {
				rightMidLines = append(rightMidLines, "  "+truncateRunes(ln, midRightW-6))
			}
		}
	} else {
		rightMidLines = append(rightMidLines, accentStyle.Render("CRASH / EVENT LOG TAIL"))
		if len(m.crashes) > 0 && m.crashIdx < len(m.crashes) {
			cr := m.crashes[m.crashIdx]
			rightMidLines = append(rightMidLines,
				warnStyle.Render(fmt.Sprintf("  PID %d :: %s", cr.ContainerPID, cr.FailureReason)),
				mutedStyle.Render(fmt.Sprintf("  Peak %s / Limit %s | CPU %.1fms",
					formatBytes(parseInt64Safe(cr.PeakMemoryBytes)), formatBytes(parseInt64Safe(cr.MemoryLimitBytes)), float64(cr.CPUUsageUsec)/1000.0)),
			)
			tail := m.cachedLogTail(cr.LogPath, 4)
			for _, ln := range tail {
				rightMidLines = append(rightMidLines, "  "+truncateRunes(ln, midRightW-6))
			}
		} else {
			rightMidLines = append(rightMidLines,
				mutedStyle.Render("  cgroup: "+truncateRunes(m.host.Cgroup, midRightW-12)),
				mutedStyle.Render("  runtime: "+truncateRunes(GetRuntimeDir(), midRightW-13)),
				mutedStyle.Render("  No active crash logs to tail."),
			)
		}
	}
	rightMidPane := paneBorder(false).
		Width(midRightW).Height(10).
		Render(strings.Join(rightMidLines, "\n"))

	// 6. Bottom Pane: Catastrophe & Crash Feed
	var crashLines []string
	crashFocusTag := ""
	if m.focus == focusCrashes {
		crashFocusTag = okStyle.Render(" [FOCUSED]")
	}
	counts := make(map[string]int)
	for _, cr := range m.crashes {
		counts[cr.FailureReason]++
	}
	tally := ""
	for _, k := range []struct{ reason, label string }{
		{"OUT_OF_MEMORY_KILL", "OOM"}, {"TIME_LIMIT_EXCEEDED", "TLE"},
		{"PID_LIMIT_BREACHED", "PID"}, {"MANUAL_KILL", "MANUAL"},
	} {
		if n := counts[k.reason]; n > 0 {
			_, color, _ := crashStyle(k.reason)
			tally += "  " + lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(color)).Render(fmt.Sprintf("%s %d", k.label, n))
		}
	}
	title := accentStyle.Render(fmt.Sprintf("CATASTROPHE FEED (%d)", len(m.crashes))) +
		crashFocusTag + tally + mutedStyle.Render("  [Tab] cycle focus  [c] clear")
	crashLines = append(crashLines, lipgloss.NewStyle().MaxWidth(w-6).Render(title))
	if len(m.crashes) == 0 {
		crashLines = append(crashLines, mutedStyle.Render("  Clean slate — zero OOM, TLE, or PID limit violations recorded."))
	} else {
		first := maxInt(0, m.crashIdx-2)
		for i := first; i < minInt(len(m.crashes), first+3); i++ {
			cr := m.crashes[i]
			cursor := "  "
			if m.focus == focusCrashes && i == m.crashIdx {
				cursor = accentStyle.Render("▶ ")
			}
			_, reasonColor, _ := crashStyle(cr.FailureReason)
			reasonStyled := dangerStyle.Foreground(lipgloss.Color(reasonColor)).Render(fmt.Sprintf("%-20s", cr.FailureReason))
			line := fmt.Sprintf("%s%s  PID %-6d  %s  Peak %s/%s  CPU %.1fms",
				cursor, truncateRunes(cr.Timestamp, 19), cr.ContainerPID, reasonStyled,
				formatBytes(parseInt64Safe(cr.PeakMemoryBytes)), formatBytes(parseInt64Safe(cr.MemoryLimitBytes)), float64(cr.CPUUsageUsec)/1000.0)
			crashLines = append(crashLines, lipgloss.NewStyle().MaxWidth(w-6).Render(line))
		}
	}
	crashStyle := paneBorder(m.focus == focusCrashes)
	if alerting {
		crashStyle = crashStyle.BorderForeground(lipgloss.Color(alertColor))
	}
	crashPane := crashStyle.
		Width(w - 2).Height(6).
		Render(strings.Join(crashLines, "\n"))

	// Compose Asymmetric Bento Grid
	var body string
	if wide {
		topRow := lipgloss.JoinHorizontal(lipgloss.Top, containersPane, gaugesPane)
		midRow := lipgloss.JoinHorizontal(lipgloss.Top, fsPane, rightMidPane)
		body = lipgloss.JoinVertical(lipgloss.Left, topRow, midRow, crashPane)
	} else {
		body = lipgloss.JoinVertical(lipgloss.Left, containersPane, gaugesPane, fsPane, rightMidPane, crashPane)
	}

	// 7. Contextual Footer
	var footerContent string
	switch {
	case m.confirmKillAll:
		footerContent = dangerStyle.Render(" KILL ALL ACTIVE SILO CONTAINERS AND EXIT? Press [y] to confirm, any other key to cancel.")
	case m.confirmClearCrashes:
		footerContent = warnStyle.Render(" CLEAR ALL HISTORICAL CRASH DUMPS? Press [y/c] to confirm, any other key to cancel.")
	case m.launchMenu:
		footerContent = accentStyle.Render(" LAUNCH DEMO: ") +
			"[1] Shell  [2] CPU (--cpus 0.25)  [3] OOM (-m 20m)  [4] Timeout (-t 3s)  [5] CHAOS (2+3+4)  [Esc] Cancel"
	case m.showHelp:
		footerContent = accentStyle.Render(" KEYS: ") +
			"[Tab] Focus  [f] FS  [u] UpperDiff  [Enter/h] Dir  [p/r] Freeze/Resume  [x] Kill  [n] Demo  [c] Clear  [q] Quit  [Q] Kill All"
	default:
		keys := "[Tab] Focus  [f] FS  [u] Diff  [p/r] Freeze  [x] Kill  [n] Demo  [?] Help  [q] Quit  [Q] KillAll"
		if m.statusMsg != "" {
			footerContent = warnStyle.Render(" "+m.statusMsg) + mutedStyle.Render(" | "+keys)
		} else {
			footerContent = mutedStyle.Render(" " + keys)
		}
	}
	footerBar := lipgloss.NewStyle().Width(w - 2).MaxWidth(w - 2).Render(footerContent)

	fullUI := lipgloss.JoinVertical(lipgloss.Left, headerBox, body, footerBar)
	v := tea.NewView(fullUI)
	v.AltScreen = true
	v.WindowTitle = "Silo Monitor (" + Version + ")"
	return v
}

func parseInt64Safe(s string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return v
}

// runMon launches the interactive Bubble Tea v2 terminal monitor.
func runMon(args []string) int {
	for _, arg := range args {
		switch arg {
		case "-h", "--help", "help":
			fmt.Println("Usage: silo mon")
			fmt.Println("Launch the interactive live terminal dashboard for Silo containers.")
			return 0
		default:
			fmt.Fprintf(os.Stderr, "Unknown mon argument: %s\n", arg)
			return 1
		}
	}

	if !isInteractiveTTY() {
		fmt.Fprintln(os.Stderr, "Silo Error: 'silo mon' requires an interactive terminal (TTY).")
		return 1
	}

	m := newMonModel()
	p := tea.NewProgram(&m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Monitor error: %v\n", err)
		return 1
	}
	return 0
}
