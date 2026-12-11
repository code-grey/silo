package main

import (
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
