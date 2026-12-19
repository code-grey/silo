package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{104857600, "100.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tc := range tests {
		got := formatBytes(tc.bytes)
		if got != tc.expected {
			t.Errorf("formatBytes(%d) = %s, want %s", tc.bytes, got, tc.expected)
		}
	}
}

func TestGetDirSize(t *testing.T) {
	tempDir := t.TempDir()
	f1 := filepath.Join(tempDir, "file1.txt")
	f2 := filepath.Join(tempDir, "file2.txt")

	_ = os.WriteFile(f1, []byte("12345"), 0644)   // 5 bytes
	_ = os.WriteFile(f2, []byte("1234567"), 0644) // 7 bytes

	size, err := getDirSize(tempDir)
	if err != nil {
		t.Fatalf("getDirSize failed: %v", err)
	}
	if size != 12 {
		t.Errorf("getDirSize = %d, want 12", size)
	}
}

func TestParseRunConfig(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantImage   string
		wantWorkdir string
		wantVols    int
		wantPayload string
	}{
		{
			name:        "Bare -v shorthand",
			args:        []string{"-v", "python3", "app.py"},
			wantImage:   "",
			wantWorkdir: "/workspace",
			wantVols:    1,
			wantPayload: "python3",
		},
		{
			name:        "Explicit volume with read-only and custom workdir",
			args:        []string{"-v", "/tmp:/data:ro", "-w", "/app", "--image", "debian", "./binary"},
			wantImage:   "debian",
			wantWorkdir: "/app",
			wantVols:    1,
			wantPayload: "./binary",
		},
		{
			name:        "Standard single script execution",
			args:        []string{"./script.py", "arg1", "arg2"},
			wantImage:   "",
			wantWorkdir: "",
			wantVols:    0,
			wantPayload: "./script.py",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parseRunConfig(tc.args)
			if err != nil {
				t.Fatalf("parseRunConfig failed: %v", err)
			}
			if cfg.Image != tc.wantImage {
				t.Errorf("Image = %s, want %s", cfg.Image, tc.wantImage)
			}
			if cfg.Workdir != tc.wantWorkdir {
				t.Errorf("Workdir = %s, want %s", cfg.Workdir, tc.wantWorkdir)
			}
			if len(cfg.Volumes) != tc.wantVols {
				t.Errorf("Volumes count = %d, want %d", len(cfg.Volumes), tc.wantVols)
			}
			if len(cfg.PayloadArgs) == 0 || cfg.PayloadArgs[0] != tc.wantPayload {
				t.Errorf("Payload[0] = %s, want %s", cfg.PayloadArgs[0], tc.wantPayload)
			}
			if tc.wantVols > 0 && strings.Contains(tc.args[0], "-v") {
				if !strings.Contains(cfg.Volumes[0], ":") {
					t.Errorf("Expected formatted volume string, got %s", cfg.Volumes[0])
				}
			}
		})
	}
}

func TestParseResourceFlags(t *testing.T) {
	t.Run("Memory human suffixes", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{"512k", "524288"},
			{"128m", "134217728"},
			{"1g", "1073741824"},
			{"1.5m", "1572864"},
			{"1048576", "1048576"},
		}
		for _, tc := range cases {
			got, err := parseMemorySize(tc.input)
			if err != nil {
				t.Fatalf("parseMemorySize(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("parseMemorySize(%q) = %s, want %s", tc.input, got, tc.want)
			}
		}

		for _, bad := range []string{"", "0", "-10m", "abc", "12x"} {
			if _, err := parseMemorySize(bad); err == nil {
				t.Errorf("parseMemorySize(%q) expected error, got nil", bad)
			}
		}
	})

	t.Run("CPU max quota formatting", func(t *testing.T) {
		if got := formatCPUMaxQuota(0.5); got != "50000 100000" {
			t.Errorf("formatCPUMaxQuota(0.5) = %s, want 50000 100000", got)
		}
		if got := formatCPUMaxQuota(0.001); got != "1000 100000" {
			t.Errorf("formatCPUMaxQuota(0.001) = %s, want 1000 100000", got)
		}
	})

	t.Run("Full run resource flags", func(t *testing.T) {
		cfg, err := parseRunConfig([]string{"-m", "128m", "--pids=12", "-t", "2s", "--cpus", "0.5", "--allow-root", "./app.py", "--arg"})
		if err != nil {
			t.Fatalf("parseRunConfig failed: %v", err)
		}
		if cfg.MemoryLimit != "134217728" {
			t.Errorf("MemoryLimit = %s, want 134217728", cfg.MemoryLimit)
		}
		if cfg.PIDsLimit != "12" {
			t.Errorf("PIDsLimit = %s, want 12", cfg.PIDsLimit)
		}
		if cfg.Timeout != 2*time.Second {
			t.Errorf("Timeout = %v, want 2s", cfg.Timeout)
		}
		if cfg.CPUs != 0.5 {
			t.Errorf("CPUs = %v, want 0.5", cfg.CPUs)
		}
		if !cfg.AllowRoot {
			t.Errorf("AllowRoot = false, want true")
		}
		if len(cfg.PayloadArgs) != 2 || cfg.PayloadArgs[0] != "./app.py" {
			t.Errorf("PayloadArgs = %v, want [./app.py --arg]", cfg.PayloadArgs)
		}
	})

	t.Run("Invalid flags fail cleanly", func(t *testing.T) {
		for _, args := range [][]string{
			{"-m"},
			{"--pids", "0"},
			{"-t", "invalid"},
			{"--cpus", "-1"},
			{"--unknown-flag", "./app.py"},
		} {
			if _, err := parseRunConfig(args); err == nil {
				t.Errorf("parseRunConfig(%v) expected error, got nil", args)
			}
		}
	})
}

func TestRemoveAllSafeSkipsSymlinks(t *testing.T) {
	base := t.TempDir()
	outsideFile := filepath.Join(base, "host-secret.txt")
	if err := os.WriteFile(outsideFile, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	outsideDir := filepath.Join(base, "host-dir")
	if err := os.MkdirAll(outsideDir, 0755); err != nil {
		t.Fatal(err)
	}

	victim := filepath.Join(base, "rootfs")
	if err := os.MkdirAll(victim, 0755); err != nil {
		t.Fatal(err)
	}
	roFile := filepath.Join(victim, "readonly.txt")
	if err := os.WriteFile(roFile, []byte("ro"), 0444); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(victim, "link-file")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(victim, "link-dir")); err != nil {
		t.Fatal(err)
	}

	if err := removeAllSafe(victim); err != nil {
		t.Fatalf("removeAllSafe failed: %v", err)
	}
	if _, err := os.Stat(victim); !os.IsNotExist(err) {
		t.Fatalf("expected victim directory to be removed")
	}

	fInfo, err := os.Stat(outsideFile)
	if err != nil {
		t.Fatalf("outside file damaged: %v", err)
	}
	if fInfo.Mode().Perm() != 0644 {
		t.Errorf("outside file permissions mutated: got %04o, want 0644", fInfo.Mode().Perm())
	}
	dInfo, err := os.Stat(outsideDir)
	if err != nil {
		t.Fatalf("outside dir damaged: %v", err)
	}
	if dInfo.Mode().Perm() != 0755 {
		t.Errorf("outside dir permissions mutated: got %04o, want 0755", dInfo.Mode().Perm())
	}
}

func TestValidateImageName(t *testing.T) {
	for _, okName := range []string{"alpine", "debian", "python", "ruby"} {
		if err := validateImageName(okName); err != nil {
			t.Errorf("validateImageName(%q) unexpected error: %v", okName, err)
		}
	}
	for _, bad := range []string{"", ".", "..", "../etc", "foo/bar", `foo\bar`, "a..b"} {
		if err := validateImageName(bad); err == nil {
			t.Errorf("validateImageName(%q) expected error, got nil", bad)
		}
	}
}

func TestExtractTarSecureBlocksEscapeAndExtractsValid(t *testing.T) {
	buildTarGz := func(entries []struct {
		name     string
		typeflag byte
		body     string
		linkname string
		mode     int64
	}) *bytes.Reader {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, e := range entries {
			mode := e.mode
			if mode == 0 {
				mode = 0644
			}
			_ = tw.WriteHeader(&tar.Header{
				Name:     e.name,
				Typeflag: e.typeflag,
				Size:     int64(len(e.body)),
				Linkname: e.linkname,
				Mode:     mode,
			})
			if e.typeflag == tar.TypeReg && len(e.body) > 0 {
				_, _ = tw.Write([]byte(e.body))
			}
		}
		_ = tw.Close()
		_ = gz.Close()
		return bytes.NewReader(buf.Bytes())
	}

	t.Run("Rejects symlink escape write", func(t *testing.T) {
		outside := t.TempDir()
		gz, err := gzip.NewReader(buildTarGz([]struct {
			name     string
			typeflag byte
			body     string
			linkname string
			mode     int64
		}{
			{name: "evil", typeflag: tar.TypeSymlink, linkname: outside},
			{name: "evil/pwned", typeflag: tar.TypeReg, body: "owned"},
		}))
		if err != nil {
			t.Fatal(err)
		}
		defer gz.Close()

		target := filepath.Join(t.TempDir(), "rootfs")
		if err := extractTarGzSecure(gz, target); err == nil {
			t.Fatalf("expected symlink escape tarball to fail")
		}
		if _, err := os.Stat(filepath.Join(outside, "pwned")); !os.IsNotExist(err) {
			t.Fatalf("symlink escape wrote file outside targetDir!")
		}
	})

	t.Run("Extracts valid minirootfs atomically", func(t *testing.T) {
		gz, err := gzip.NewReader(buildTarGz([]struct {
			name     string
			typeflag byte
			body     string
			linkname string
			mode     int64
		}{
			{name: "bin", typeflag: tar.TypeDir, mode: 0755},
			{name: "bin/busybox", typeflag: tar.TypeReg, body: "elf", mode: 0755},
			{name: "bin/sh", typeflag: tar.TypeSymlink, linkname: "busybox"},
		}))
		if err != nil {
			t.Fatal(err)
		}
		defer gz.Close()

		target := filepath.Join(t.TempDir(), "rootfs")
		if err := extractTarGzSecure(gz, target); err != nil {
			t.Fatalf("expected valid tarball extraction to succeed: %v", err)
		}
		if !isRootfsValid(target) {
			t.Fatalf("expected extracted rootfs to pass isRootfsValid")
		}
	})
	t.Run("Resolves_absolute_shell_symlink_inside_rootfs", func(t *testing.T) {
		root := t.TempDir()
		binDir := filepath.Join(root, "bin")
		if err := os.MkdirAll(binDir, 0755); err != nil {
			t.Fatal(err)
		}
		// Name does not exist on the host, simulating Fedora lacking /bin/busybox.
		if err := os.WriteFile(filepath.Join(binDir, "silo-fake-busybox"), []byte("elf"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("/bin/silo-fake-busybox", filepath.Join(binDir, "sh")); err != nil {
			t.Fatal(err)
		}
		if !isRootfsValid(root) {
			t.Fatalf("expected rootfs with absolute symlink to in-rootfs shell to pass isRootfsValid")
		}

		// Dangling absolute symlink inside rootfs must still fail.
		badRoot := t.TempDir()
		badBin := filepath.Join(badRoot, "bin")
		_ = os.MkdirAll(badBin, 0755)
		_ = os.Symlink("/bin/sh", filepath.Join(badBin, "sh"))
		if isRootfsValid(badRoot) {
			t.Fatalf("expected self-referential /bin/sh symlink to fail isRootfsValid")
		}
	})
}

func TestPurgeInactiveDirEntriesSkipsActive(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "inst-active")
	stale := filepath.Join(dir, "inst-stale")
	_ = os.MkdirAll(active, 0755)
	_ = os.MkdirAll(stale, 0755)
	_ = os.WriteFile(filepath.Join(stale, "data"), []byte("12345"), 0644)

	reclaimed, skipped, err := purgeInactiveDirEntries(dir, map[string]bool{filepath.Clean(active): true})
	if err != nil {
		t.Fatalf("purgeInactiveDirEntries error: %v", err)
	}
	if skipped != 1 || reclaimed < 5 {
		t.Errorf("unexpected counts: reclaimed=%d skipped=%d", reclaimed, skipped)
	}
	if _, err := os.Stat(active); err != nil {
		t.Errorf("active directory should be preserved: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale directory should be deleted")
	}
}

func TestVolumeParsingAndHostPayloadMapping(t *testing.T) {
	dir := t.TempDir()
	cfg, err := parseRunConfig([]string{"-v", dir, "/bin/sh"})
	if err != nil {
		t.Fatalf("parseRunConfig(-v dir /bin/sh) error: %v", err)
	}
	if len(cfg.Volumes) != 1 || !strings.HasPrefix(cfg.Volumes[0], dir+":/workspace:") {
		t.Errorf("expected directory argument to be consumed as /workspace volume, got %v", cfg.Volumes)
	}
	if len(cfg.PayloadArgs) != 1 || cfg.PayloadArgs[0] != "/bin/sh" {
		t.Errorf("PayloadArgs = %v, want [/bin/sh]", cfg.PayloadArgs)
	}

	scriptInVol := filepath.Join(dir, "build.sh")
	_ = os.WriteFile(scriptInVol, []byte("#!/bin/sh\necho ok\n"), 0755)
	mapped, ok := mapHostPayloadToVolume(scriptInVol, cfg.Volumes)
	if !ok || mapped != "/workspace/build.sh" {
		t.Errorf("mapHostPayloadToVolume = (%q, %v), want (/workspace/build.sh, true)", mapped, ok)
	}
}

func TestCrashReportRetentionAndOrdering(t *testing.T) {
	rt := t.TempDir()
	t.Setenv("SILO_RUNTIME_DIR", rt)
	crashesDir := filepath.Join(rt, "crashes")
	if err := os.MkdirAll(crashesDir, 0700); err != nil {
		t.Fatal(err)
	}

	// Seed maxCrashReports older synthetic reports with valid unix timestamps.
	baseTS := int64(1700000000)
	for i := 0; i < maxCrashReports; i++ {
		ts := baseTS + int64(i)
		name := fmt.Sprintf("crash-%d-%d.json", ts, i+1)
		body := fmt.Sprintf(`{"timestamp":%q,"container_pid":%d,"failure_reason":"OUT_OF_MEMORY_KILL"}`,
			time.Unix(ts, 0).UTC().Format(time.RFC3339), i+1)
		if err := os.WriteFile(filepath.Join(crashesDir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}

	newPath, err := writeCrashReport(CrashReport{
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		ContainerPID:  99999,
		FailureReason: "MANUAL_KILL",
	})
	if err != nil {
		t.Fatalf("writeCrashReport failed: %v", err)
	}
	info, err := os.Stat(newPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("crash report perm = %o, want 0600", perm)
	}

	entries, err := os.ReadDir(crashesDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != maxCrashReports {
		t.Fatalf("retained crash reports = %d, want %d", len(entries), maxCrashReports)
	}
	if _, err := os.Stat(filepath.Join(crashesDir, fmt.Sprintf("crash-%d-1.json", baseTS))); !os.IsNotExist(err) {
		t.Errorf("oldest crash report should have been pruned")
	}

	recent := collectRecentCrashes(3)
	if len(recent) != 3 || recent[0].ContainerPID != 99999 {
		t.Fatalf("collectRecentCrashes(3) returned len=%d newestPID=%d, want len=3 newestPID=99999",
			len(recent), func() int {
				if len(recent) == 0 {
					return 0
				}
				return recent[0].ContainerPID
			}())
	}
}

func TestPruneOldLogsSkipsActive(t *testing.T) {
	rt := t.TempDir()
	t.Setenv("SILO_RUNTIME_DIR", rt)
	logsDir := GetLogsDir()
	if err := os.MkdirAll(logsDir, 0700); err != nil {
		t.Fatal(err)
	}

	activeLog := filepath.Join(logsDir, "inst-active.log")
	_ = os.WriteFile(activeLog, []byte("live"), 0600)
	oldTime := time.Now().Add(-10 * time.Minute)
	_ = os.Chtimes(activeLog, oldTime, oldTime)

	// Register current test PID as live container so collectLiveContainers keeps activeLog.
	saveContainerState(ContainerState{
		PID:        os.Getpid(),
		StartTicks: readProcStartTicks(os.Getpid()),
		Image:      "alpine",
		Payload:    "/bin/sh",
		StartedAt:  time.Now().UTC().Format(time.RFC3339Nano),
		LogPath:    activeLog,
	})
	defer removeContainerState(os.Getpid())

	for i := 0; i < 4; i++ {
		p := filepath.Join(logsDir, fmt.Sprintf("inst-%d.log", i))
		_ = os.WriteFile(p, []byte("done"), 0600)
		ts := time.Now().Add(-time.Duration(4-i) * time.Minute)
		_ = os.Chtimes(p, ts, ts)
	}

	pruneOldLogs(logsDir, 2)

	if _, err := os.Stat(activeLog); err != nil {
		t.Errorf("active log should never be pruned: %v", err)
	}
	for _, old := range []string{"inst-0.log", "inst-1.log"} {
		if _, err := os.Stat(filepath.Join(logsDir, old)); !os.IsNotExist(err) {
			t.Errorf("old inactive log %s should be pruned", old)
		}
	}
	for _, keep := range []string{"inst-2.log", "inst-3.log"} {
		if _, err := os.Stat(filepath.Join(logsDir, keep)); err != nil {
			t.Errorf("recent inactive log %s should be kept: %v", keep, err)
		}
	}
}

func TestShellSingleQuote(t *testing.T) {
	in := "/tmp/a'b $(id) `x`"
	got := shellSingleQuote(in)
	want := `'/tmp/a'"'"'b $(id) ` + "`x`'"
	if got != want {
		t.Errorf("shellSingleQuote(%q) = %q, want %q", in, got, want)
	}
}

func TestInjectPayloadRejectsEscapingBinSymlink(t *testing.T) {
	tmp := t.TempDir()
	lower := filepath.Join(tmp, "lower")
	upper := filepath.Join(tmp, "upper")
	_ = os.MkdirAll(lower, 0755)
	_ = os.MkdirAll(upper, 0755)
	if err := os.Symlink("../../escaped", filepath.Join(lower, "bin")); err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(tmp, "hello.sh")
	_ = os.WriteFile(payload, []byte("#!/bin/sh\necho hi\n"), 0755)

	ov := &OverlayFS{LowerDir: lower, UpperDir: upper}
	if _, err := ov.InjectPayload(payload); err == nil {
		t.Fatalf("expected InjectPayload to reject escaping lowerdir/bin symlink")
	}
}

func TestInvalidVolumeModeRejected(t *testing.T) {
	if _, err := parseRunConfig([]string{"-v", "/tmp:/data:r0", "/bin/sh"}); err == nil {
		t.Fatalf("expected invalid volume mode :r0 to be rejected")
	}
	if _, err := parseRunConfig([]string{"--volume=/tmp:/data:rw:extra", "/bin/sh"}); err == nil {
		t.Fatalf("expected malformed 4-part volume spec to be rejected")
	}
	cfg, err := parseRunConfig([]string{"-v", "/tmp:/data:ro", "/bin/sh"})
	if err != nil {
		t.Fatalf("expected :ro volume mode to succeed: %v", err)
	}
	if len(cfg.Volumes) != 1 || !strings.HasSuffix(cfg.Volumes[0], ":ro") {
		t.Errorf("unexpected parsed volume: %v", cfg.Volumes)
	}
}

func TestSwapDirectoryAtomicPreservesTargetOnFailure(t *testing.T) {
	parent := t.TempDir()
	target := filepath.Join(parent, "rootfs")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(marker, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	// Non-existent stagingDir forces second rename to fail; backup must be restored.
	missingStaging := filepath.Join(parent, "does-not-exist")
	if err := swapDirectoryAtomic(missingStaging, target); err == nil {
		t.Fatalf("expected swapDirectoryAtomic to fail for missing staging dir")
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != "original" {
		t.Fatalf("previous rootfs was not restored cleanly: err=%v data=%q", err, string(data))
	}

	// Valid stagingDir replaces target and cleans backup.
	staging := filepath.Join(parent, "staging")
	_ = os.MkdirAll(staging, 0755)
	_ = os.WriteFile(filepath.Join(staging, "keep.txt"), []byte("updated"), 0644)
	if err := swapDirectoryAtomic(staging, target); err != nil {
		t.Fatalf("swapDirectoryAtomic valid swap failed: %v", err)
	}
	data, err = os.ReadFile(marker)
	if err != nil || string(data) != "updated" {
		t.Fatalf("expected updated content, got err=%v data=%q", err, string(data))
	}
}
