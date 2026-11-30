package main

import (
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

	_ = os.WriteFile(f1, []byte("12345"), 0644)  // 5 bytes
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
		cfg, err := parseRunConfig([]string{"-m", "128m", "--pids=12", "-t", "2s", "--cpus", "0.5", "./app.py", "--arg"})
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
