package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestStatePersistenceAndDeadPruning(t *testing.T) {
	stateDir := GetStateDir()
	_ = os.MkdirAll(stateDir, 0755)

	livePID := os.Getpid()
	deadPID := 99999991

	defer removeContainerState(livePID)
	defer removeContainerState(deadPID)

	saveContainerState(ContainerState{
		PID:              livePID,
		Image:            "alpine",
		Payload:          "/bin/sh",
		Args:             []string{"/bin/sh", "-c", "sleep 1"},
		StartedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		CgroupDir:        GetCgroupBaseDir(),
		MemoryLimitBytes: "52428800",
		PIDsLimit:        "50",
	})
	saveContainerState(ContainerState{
		PID:              deadPID,
		Image:            "alpine",
		Payload:          "/bin/sh",
		Args:             []string{"/bin/sh"},
		StartedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		CgroupDir:        GetCgroupBaseDir(),
		MemoryLimitBytes: "52428800",
		PIDsLimit:        "50",
	})

	snaps := collectLiveContainers()
	foundLive := false
	for _, s := range snaps {
		if s.State.PID == livePID {
			foundLive = true
		}
		if s.State.PID == deadPID {
			t.Errorf("Dead PID %d should have been pruned automatically", deadPID)
		}
	}
	if !foundLive {
		t.Errorf("Expected live PID %d in collectLiveContainers()", livePID)
	}

	ticks := readProcStartTicks(livePID)
	if ticks == "" {
		t.Fatalf("expected non-empty /proc/%d/stat starttime ticks", livePID)
	}
	if !isContainerProcessMatch(ContainerState{PID: livePID, StartTicks: ticks}) {
		t.Errorf("expected isContainerProcessMatch to accept matching StartTicks")
	}
	if isContainerProcessMatch(ContainerState{PID: livePID, StartTicks: "999999999999"}) {
		t.Errorf("expected isContainerProcessMatch to reject reused/mismatched StartTicks")
	}
}

func TestReadLogTail(t *testing.T) {
	tmp := t.TempDir()
	logFile := filepath.Join(tmp, "test.log")
	_ = os.WriteFile(logFile, []byte("line1\nline2\n\x1b[31mline3\x1b[0m\nline4\n"), 0644)

	lines := readLogTail(logFile, 2)
	if len(lines) != 2 || lines[0] != "line3" || lines[1] != "line4" {
		t.Errorf("readLogTail(..., 2) = %v, want [line3 line4]", lines)
	}
}

func TestLockedWriterLogCap(t *testing.T) {
	tmp := t.TempDir()
	logFile := filepath.Join(tmp, "cap.log")
	f, err := os.Create(logFile)
	if err != nil {
		t.Fatal(err)
	}
	lw := &lockedWriter{w: f, maxBytes: 16}
	_, _ = lw.Write([]byte("12345678901234567890"))
	_, _ = lw.Write([]byte("more-ignored-output"))
	_ = f.Close()

	data, _ := os.ReadFile(logFile)
	if !strings.HasPrefix(string(data), "1234567890123456") || !strings.Contains(string(data), "truncated") {
		t.Errorf("unexpected capped log output: %q", string(data))
	}
}

func TestBrailleChartAndSegmentedMemBar(t *testing.T) {
	chart := renderBrailleChart([]float64{10, 40, 80, 100, 50, 20}, 10, 3, 100.0, "39")
	if len(chart) != 3 {
		t.Fatalf("Expected 3 chart lines, got %d", len(chart))
	}
	for i, line := range chart {
		if line == "" {
			t.Errorf("Chart line %d should not be empty", i)
		}
	}

	bar, pct := renderSegmentedMemBar(20*1024*1024, 10*1024*1024, 5*1024*1024, 50*1024*1024, 20)
	if !strings.Contains(bar, "[") || !strings.Contains(pct, "70%") {
		t.Errorf("Unexpected segmented bar/pct: bar=%q pct=%q", bar, pct)
	}
}

func TestListContainerFSAndLayerTags(t *testing.T) {
	tmp := t.TempDir()
	upper := filepath.Join(tmp, "upper")
	merged := filepath.Join(tmp, "merged")
	_ = os.MkdirAll(filepath.Join(upper, "app"), 0755)
	_ = os.MkdirAll(filepath.Join(merged, "app"), 0755)
	_ = os.MkdirAll(filepath.Join(merged, "bin"), 0755)
	_ = os.WriteFile(filepath.Join(upper, "app", "out.txt"), []byte("hello"), 0644)
	_ = os.WriteFile(filepath.Join(merged, "app", "out.txt"), []byte("hello"), 0644)
	_ = os.WriteFile(filepath.Join(merged, "app", ".wh.old.txt"), nil, 0644)

	rootEntries := listContainerFS(upper, merged, "/", false)
	if len(rootEntries) != 2 {
		t.Fatalf("Expected 2 root entries, got %d", len(rootEntries))
	}

	appEntries := listContainerFS(upper, merged, "/app", false)
	foundUpper := false
	foundWhite := false
	for _, e := range appEntries {
		if e.Name == "out.txt" && e.LayerTag == "UPPER" {
			foundUpper = true
		}
		if e.Name == ".wh.old.txt" && e.LayerTag == "WHITE" {
			foundWhite = true
		}
	}
	if !foundUpper || !foundWhite {
		t.Errorf("Expected UPPER and WHITE tags in appEntries, got: %+v", appEntries)
	}

	outside := t.TempDir()
	_ = os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("host"), 0644)
	_ = os.Symlink(outside, filepath.Join(merged, "escape-link"))
	rootWithLink := listContainerFS(upper, merged, "/", false)
	for _, e := range rootWithLink {
		if e.Name == "escape-link" && (e.IsDir || e.LayerTag != "LINK") {
			t.Errorf("expected symlink entry to be non-traversable LINK, got: %+v", e)
		}
	}
	if escaped := listContainerFS(upper, merged, "/escape-link", false); len(escaped) != 0 {
		t.Errorf("expected symlink traversal into host dir to return empty, got: %+v", escaped)
	}
}

func TestMonModelLifecycleAndView(t *testing.T) {
	m := newMonModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	mm := updated.(*monModel)

	v := mm.View()
	if !v.AltScreen {
		t.Errorf("Expected View.AltScreen = true")
	}
	if !strings.Contains(v.Content, "SILO://MON") || !strings.Contains(v.Content, "CONTAINERS") {
		t.Errorf("Expected rendered view to include SILO://MON header and CONTAINERS, got:\n%s", v.Content)
	}

	// Every tab must fit the terminal, with and without the sidebar, when lists are long.
	mm.containers, mm.crashes = nil, nil
	for i := 1; i <= 12; i++ {
		mm.containers = append(mm.containers, LiveContainerSnapshot{State: ContainerState{
			PID: 1000000 + i, Image: "alpine", Args: []string{"/bin/sh", "-c", strings.Repeat("echo long ", 40)},
		}})
		mm.crashes = append(mm.crashes, CrashReport{ContainerPID: i, FailureReason: "TIME_LIMIT_EXCEEDED"})
	}
	mm.selectedIdx, mm.crashIdx = 11, 11
	for _, size := range [][2]int{{80, 24}, {120, 36}, {220, 60}} {
		mm.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for tab := 0; tab < tabCount; tab++ {
			for _, hidden := range []bool{false, true} {
				mm.focus, mm.sidebarHidden = tab, hidden
				content := mm.View().Content
				if w, h := lipgloss.Width(content), lipgloss.Height(content); w > size[0] || h > size[1] {
					t.Errorf("tab %d sidebarHidden=%v renders %dx%d in a %dx%d terminal", tab, hidden, w, h, size[0], size[1])
				}
			}
		}
	}
	mm.focus, mm.sidebarHidden = focusContainers, false

	// Navbar: Esc focuses it, arrows switch tabs, Enter returns to the content.
	mm.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	mm.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	mm.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if mm.focus != focusResources || mm.navFocused {
		t.Errorf("navbar navigation: focus=%d navFocused=%v", mm.focus, mm.navFocused)
	}

	// Verify FS focus and upperdiff toggle
	_, _ = mm.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	if mm.focus != focusFS {
		t.Errorf("Expected 'f' key to focus FS EXPLORER")
	}
	_, _ = mm.Update(tea.KeyPressMsg{Code: 'u', Text: "u"})
	if !mm.fsUpperOnly {
		t.Errorf("Expected 'u' key to toggle fsUpperOnly")
	}

	// Verify launch menu toggle via 'n' and cancel via 'esc'
	_, _ = mm.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if !mm.launchMenu {
		t.Errorf("Expected 'n' key to open launchMenu")
	}
	vLaunch := mm.View()
	if !strings.Contains(vLaunch.Content, "LAUNCH DEMO") {
		t.Errorf("Expected LAUNCH DEMO footer when launchMenu=true")
	}
	_, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if mm.launchMenu {
		t.Errorf("Expected Esc to close launchMenu")
	}

	// Verify 'q' returns tea.Quit command
	_, cmd := mm.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Errorf("Expected 'q' key to return non-nil tea.Quit cmd")
	}
}
