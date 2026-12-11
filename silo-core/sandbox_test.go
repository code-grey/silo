package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBuildSeccompFilterValidJumps(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		auditArch, blocked, err := blockedSyscallsForArch(arch)
		if err != nil {
			t.Fatalf("blockedSyscallsForArch(%q) error: %v", arch, err)
		}
		if auditArch == 0 || len(blocked) < 20 {
			t.Fatalf("unexpected seccomp config for %q: arch=%#x len=%d", arch, auditArch, len(blocked))
		}

		filters := buildSeccompFilter(auditArch, blocked)
		wantLen := len(blocked) + 6
		if len(filters) != wantLen {
			t.Fatalf("%s filter len = %d, want %d", arch, len(filters), wantLen)
		}

		denyIdx := len(filters) - 1
		if filters[denyIdx].K != seccompRetErrnoEPERM {
			t.Errorf("%s last instruction K = %#x, want %#x", arch, filters[denyIdx].K, seccompRetErrnoEPERM)
		}
		if filters[denyIdx-1].K != seccompRetAllow {
			t.Errorf("%s allow instruction K = %#x, want %#x", arch, filters[denyIdx-1].K, seccompRetAllow)
		}

		for i := 0; i < len(blocked); i++ {
			idx := 4 + i
			inst := filters[idx]
			target := idx + 1 + int(inst.Jt)
			if target != denyIdx {
				t.Fatalf("%s inst %d jump target = %d, want %d", arch, idx, target, denyIdx)
			}
		}
	}
}

func TestExtractPayloadEnvSanitizesHost(t *testing.T) {
	t.Setenv("HOST_SECRET_KEY", "do-not-leak")
	t.Setenv("SILO_MERGED", "/tmp/secret-path")
	t.Setenv("SILO_PASS_ENV_0", "MY_VAR=hello")
	t.Setenv("SILO_PASS_ENV_1", "SECOND=world")

	env := extractPayloadEnv()
	for _, entry := range env {
		if strings.HasPrefix(entry, "HOST_SECRET_KEY=") || strings.HasPrefix(entry, "SILO_MERGED=") || strings.HasPrefix(entry, "SILO_PASS_ENV_") {
			t.Errorf("leaked internal/host env var into payload: %s", entry)
		}
	}

	for _, want := range []string{"MY_VAR=hello", "SECOND=world", "SILO_CONTAINER=1", "HOME=/root"} {
		if !slices.Contains(env, want) {
			t.Errorf("expected %q in payload env, got %v", want, env)
		}
	}
}

func TestParseRunConfigSandboxFlags(t *testing.T) {
	t.Setenv("HOST_INHERIT_VAR", "passed_value")
	cfg, err := parseRunConfig([]string{
		"--net", "--init", "--no-seccomp",
		"-e", "CUSTOM=42",
		"--env", "HOST_INHERIT_VAR",
		"/bin/sh",
	})
	if err != nil {
		t.Fatalf("parseRunConfig failed: %v", err)
	}
	if !cfg.AllowNet || !cfg.Init || !cfg.NoSeccomp {
		t.Errorf("expected AllowNet, Init, NoSeccomp true; got %+v", cfg)
	}
	if !slices.Contains(cfg.EnvVars, "CUSTOM=42") || !slices.Contains(cfg.EnvVars, "HOST_INHERIT_VAR=passed_value") {
		t.Errorf("unexpected EnvVars: %v", cfg.EnvVars)
	}
}

func TestMergeAndBuildAppArmorProfile(t *testing.T) {
	existing := "# comment\nprofile silo \"/usr/local/bin/silo\" flags=(unconfined) {\n  userns,\n}\n"
	paths := mergeAppArmorExePaths(existing, "/home/dev/silo/silo")
	if len(paths) != 2 || paths[0] != "/usr/local/bin/silo" || paths[1] != "/home/dev/silo/silo" {
		t.Fatalf("unexpected merged AppArmor paths: %v", paths)
	}
	profile := buildAppArmorProfile(paths)
	if !strings.Contains(profile, `profile silo "/usr/local/bin/silo"`) || !strings.Contains(profile, `profile silo-1 "/home/dev/silo/silo"`) {
		t.Errorf("rendered AppArmor profile missing merged stanzas:\n%s", profile)
	}
}

func TestGetRuntimeDirXDGAndEnv(t *testing.T) {
	t.Setenv("SILO_RUNTIME_DIR", "")
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(t.TempDir(), "xdg-run"))
	if os.Geteuid() != 0 {
		got := GetRuntimeDir()
		if !strings.HasSuffix(got, filepath.Join("xdg-run", "silo")) {
			t.Errorf("GetRuntimeDir() = %q, expected suffix xdg-run/silo", got)
		}
	}
	custom := filepath.Join(t.TempDir(), "custom-rt")
	t.Setenv("SILO_RUNTIME_DIR", custom)
	if got := GetRuntimeDir(); got != custom {
		t.Errorf("SILO_RUNTIME_DIR override failed: got %q, want %q", got, custom)
	}
}
