package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// siloBinaryPath locates the compiled silo binary at the repository root
func siloBinaryPath(t *testing.T) string {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	// If running from inside tests/, binary is in ..
	candidate := filepath.Join(wd, "..", "silo")
	if _, err := os.Stat(candidate); err == nil {
		abs, _ := filepath.Abs(candidate)
		return abs
	}

	// If running from repo root
	candidate = filepath.Join(wd, "silo")
	if _, err := os.Stat(candidate); err == nil {
		abs, _ := filepath.Abs(candidate)
		return abs
	}

	t.Fatalf("Could not locate compiled 'silo' binary. Please run 'go build -o silo .' first.")
	return ""
}

// runSilo executes the compiled silo binary with given arguments and captures stdout/stderr
func runSilo(t *testing.T, cwd string, args ...string) (string, string, int) {
	return runSiloWithEnv(t, cwd, nil, args...)
}

// runSiloWithEnv executes silo with additional environment variables injected.
func runSiloWithEnv(t *testing.T, cwd string, extraEnv []string, args ...string) (string, string, int) {
	binary := siloBinaryPath(t)
	cmd := exec.Command(binary, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	return stdout.String(), stderr.String(), exitCode
}

// =========================================================================
// TEST SUITE 1: Namespaces & Core Process Isolation
// =========================================================================

func TestE2E_Namespaces(t *testing.T) {
	t.Run("UTS_Hostname_Isolation", func(t *testing.T) {
		hostHostname, _ := os.Hostname()
		stdout, stderr, code := runSilo(t, "", "run", "/bin/sh", "-c", "hostname")

		if code != 0 {
			t.Fatalf("Container failed with exit code %d. Stderr: %s", code, stderr)
		}
		if !strings.Contains(stdout, "silo-container") {
			t.Errorf("Expected container hostname 'silo-container', got: %s", stdout)
		}

		// Ensure host hostname was not modified
		currentHost, _ := os.Hostname()
		if currentHost != hostHostname {
			t.Errorf("Host hostname was corrupted! Want %s, got %s", hostHostname, currentHost)
		}
	})

	t.Run("PID_1_Process_Isolation", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "/bin/sh", "-c", "echo $$")
		if code != 0 {
			t.Fatalf("Container failed with exit code %d. Stderr: %s", code, stderr)
		}
		trimmed := strings.TrimSpace(stdout)
		if trimmed != "1" {
			t.Errorf("Expected payload to run as PID 1, got PID '%s'", trimmed)
		}
	})

	t.Run("ProcFS_Isolation", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "/bin/sh", "-c", "ls -d /proc/[0-9]*")
		if code != 0 {
			t.Fatalf("Container failed with exit code %d. Stderr: %s", code, stderr)
		}
		// In an isolated PID namespace, only PID 1 (and the transient subshell/ls) should exist
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		if len(lines) > 5 {
			t.Errorf("Leaked host /proc! Container saw %d processes: %v", len(lines), lines)
		}
	})
}

// =========================================================================
// TEST SUITE 2: Cgroups v2 Resource Enforcement & Crash Post-Mortems
// =========================================================================

func TestE2E_Cgroups(t *testing.T) {
	t.Run("Memory_Limit_OOM_Kill_And_Crash_Dump", func(t *testing.T) {
		rtDir := t.TempDir()
		crashDir := filepath.Join(rtDir, "crashes")
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		tempDir := t.TempDir()
		oomScript := filepath.Join(tempDir, "oom.py")
		_ = os.WriteFile(oomScript, []byte("x = bytearray(70 * 1024 * 1024)\n"), 0755)

		_, _, code := runSiloWithEnv(t, "", env, "run", oomScript)
		if code == 0 {
			t.Errorf("Expected OOM failure, but container exited with code 0")
		}

		// Verify structured crash dump was written
		entries, err := os.ReadDir(crashDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("Expected crash dump in %s, but none found", crashDir)
		}

		crashFile := filepath.Join(crashDir, entries[0].Name())
		content, err := os.ReadFile(crashFile)
		if err != nil {
			t.Fatalf("Failed to read crash dump: %v", err)
		}

		var report map[string]interface{}
		if err := json.Unmarshal(content, &report); err != nil {
			t.Fatalf("Invalid JSON crash report: %v", err)
		}

		var oomKills float64
		switch v := report["oom_kills"].(type) {
		case float64:
			oomKills = v
		case int:
			oomKills = float64(v)
		case string:
			fmt.Sscanf(v, "%f", &oomKills)
		}

		if oomKills < 1 {
			t.Errorf("Expected crash report oom_kills >= 1, got %v", report["oom_kills"])
		}
	})

	t.Run("PID_Ceiling_Enforcement", func(t *testing.T) {
		rtDir := t.TempDir()
		crashDir := filepath.Join(rtDir, "crashes")
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		// Spawn 60 concurrent background sleeps to breach default pids.max = 50
		_, _, code := runSiloWithEnv(t, "", env, "run", "--image", "alpine", "/bin/sh", "-c", "i=0; while [ $i -lt 60 ]; do sleep 5 & i=$((i+1)); done; exit 1")
		if code == 0 {
			t.Errorf("Expected fork loop to trigger failure, but exited with 0")
		}
		entries, err := os.ReadDir(crashDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("Expected PID_LIMIT_BREACHED crash dump in %s", crashDir)
		}
	})
}

// =========================================================================
// TEST SUITE 3: Pre-Flight & Multi-Language Auto-Wrapping
// =========================================================================

func TestE2E_PreFlight_Languages(t *testing.T) {
	t.Run("Shebangless_Python_Auto_Runner", func(t *testing.T) {
		tempDir := t.TempDir()
		script := filepath.Join(tempDir, "test.py")
		_ = os.WriteFile(script, []byte("import sys\nprint('PYTHON_OK', sys.argv[1])\n"), 0755)

		stdout, stderr, code := runSilo(t, "", "run", script, "arg_test")
		if code != 0 {
			t.Fatalf("Python execution failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "PYTHON_OK arg_test") {
			t.Errorf("Expected 'PYTHON_OK arg_test', got: %s", stdout)
		}
	})

	t.Run("Shebangless_Node_Auto_Runner", func(t *testing.T) {
		tempDir := t.TempDir()
		script := filepath.Join(tempDir, "test.js")
		_ = os.WriteFile(script, []byte("console.log('NODE_OK', process.argv[2]);\n"), 0755)

		stdout, stderr, code := runSilo(t, "", "run", script, "node_arg")
		if code != 0 {
			t.Fatalf("Node execution failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "NODE_OK node_arg") {
			t.Errorf("Expected 'NODE_OK node_arg', got: %s", stdout)
		}
	})

	t.Run("GNU_Bash_Debian_Base_Preservation", func(t *testing.T) {
		tempDir := t.TempDir()
		script := filepath.Join(tempDir, "test.bash")
		_ = os.WriteFile(script, []byte("arr=('BASH' 'OK')\necho \"${arr[@]}\"\n"), 0755)

		stdout, stderr, code := runSilo(t, "", "run", script)
		if code != 0 {
			t.Fatalf("Bash execution failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "BASH OK") {
			t.Errorf("Expected 'BASH OK', got: %s", stdout)
		}
	})

	t.Run("Host_Glibc_ELF_Binary", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "/bin/ls", "-d", "/bin")
		if code != 0 {
			t.Fatalf("Host binary failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "/bin") {
			t.Errorf("Expected '/bin' in output, got: %s", stdout)
		}
	})
}

// =========================================================================
// TEST SUITE 4: Storage, Volume Mounts (-v) & Working Directory (-w)
// =========================================================================

func TestE2E_VolumeMounts(t *testing.T) {
	t.Run("Shorthand_Volume_And_Host_Write_Persistence", func(t *testing.T) {
		projectDir := t.TempDir()

		// Multi-file python project
		helper := filepath.Join(projectDir, "helper.py")
		_ = os.WriteFile(helper, []byte("def val(): return 'MULTIFILE_SUCCESS'\n"), 0644)

		main := filepath.Join(projectDir, "main.py")
		_ = os.WriteFile(main, []byte(`
import helper
import os
print("IMPORT:", helper.val())
print("CWD:", os.getcwd())
with open("output.txt", "w") as f:
    f.write("PERSISTED_DATA")
`), 0755)

		// Run with bare -v shorthand directly from the project directory
		stdout, stderr, code := runSilo(t, projectDir, "run", "-v", "main.py")
		if code != 0 {
			t.Fatalf("Volume execution failed (code %d): %s", code, stderr)
		}

		if !strings.Contains(stdout, "IMPORT: MULTIFILE_SUCCESS") {
			t.Errorf("Multi-file import failed! Stdout: %s", stdout)
		}
		if !strings.Contains(stdout, "CWD: /workspace") {
			t.Errorf("Expected CWD /workspace, got: %s", stdout)
		}

		// Verify host disk persistence
		outFile := filepath.Join(projectDir, "output.txt")
		content, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("File output.txt was not written to host SSD: %v", err)
		}
		if string(content) != "PERSISTED_DATA" {
			t.Errorf("Content mismatch in persisted file: got '%s'", string(content))
		}
	})

	t.Run("ReadOnly_Volume_Mount_Security", func(t *testing.T) {
		tempDir := t.TempDir()
		volSpec := fmt.Sprintf("%s:/data:ro", tempDir)

		stdout, stderr, code := runSilo(t, "", "run", "-v", volSpec, "/bin/sh", "-c", "touch /data/fail.txt")
		if code == 0 {
			t.Errorf("Expected write to :ro volume to fail, but succeeded! Stdout: %s", stdout)
		}
		if !strings.Contains(stderr, "Read-only file system") && !strings.Contains(stdout, "Read-only file system") {
			t.Errorf("Expected 'Read-only file system' error, got stdout: '%s', stderr: '%s'", stdout, stderr)
		}
	})

	t.Run("Host_Script_With_Separate_Volume_And_Unknown_Image_Error", func(t *testing.T) {
		dataDir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dataDir, "msg.txt"), []byte("DATA_VISIBLE"), 0644)

		scriptDir := t.TempDir()
		script := filepath.Join(scriptDir, "build.sh")
		_ = os.WriteFile(script, []byte("echo SCRIPT_OK:$(cat /data/msg.txt)\n"), 0755)

		stdout, stderr, code := runSilo(t, "", "run", "-v", dataDir+":/data:ro", script)
		if code != 0 || !strings.Contains(stdout, "SCRIPT_OK:DATA_VISIBLE") {
			t.Fatalf("Host script with separate -v mount failed (code=%d): stdout=%s stderr=%s", code, stdout, stderr)
		}

		_, badStderr, badCode := runSilo(t, "", "run", "--image", "pyhton", "/bin/sh")
		if badCode == 0 || !strings.Contains(badStderr, "unknown image") {
			t.Errorf("Expected explicit unknown image error, got code=%d stderr=%s", badCode, badStderr)
		}
	})
}

// =========================================================================
// TEST SUITE 5: Virtual /dev Filesystem Health
// =========================================================================

func TestE2E_VirtualDevFS(t *testing.T) {
	t.Run("DevNull_Urandom_Shm_Available", func(t *testing.T) {
		cmdStr := "echo 'hello' > /dev/null && head -c 16 /dev/urandom | wc -c && df -h /dev/shm"
		stdout, stderr, code := runSilo(t, "", "run", "/bin/sh", "-c", cmdStr)
		if code != 0 {
			t.Fatalf("/dev verification failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "16") {
			t.Errorf("Expected 16 bytes read from /dev/urandom, got: %s", stdout)
		}
		if !strings.Contains(stdout, "tmpfs") && !strings.Contains(stdout, "shm") {
			t.Errorf("Expected /dev/shm tmpfs mount, got: %s", stdout)
		}
	})
}

// =========================================================================
// TEST SUITE 6: CLI Commands (version, images, purge)
// =========================================================================

func TestE2E_CLI_Commands(t *testing.T) {
	t.Run("Version_Command", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "version")
		if code != 0 {
			t.Fatalf("Version failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "v0.4.2") && !strings.Contains(stdout, "Silo Container Runtime") {
			t.Errorf("Unexpected version output: %s", stdout)
		}
	})

	t.Run("Images_Command", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "images")
		if code != 0 {
			t.Fatalf("Images failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "IMAGE") || !strings.Contains(stdout, "STATUS") {
			t.Errorf("Expected images table headers, got: %s", stdout)
		}
	})

	t.Run("Wrench_Check_Command", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "wrench", "check")
		if code != 0 {
			t.Fatalf("Wrench check failed (code %d).\nStdout: %s\nStderr: %s", code, stdout, stderr)
		}
		for _, expected := range []string{"Kernel / OverlayFS", "UserNS Probe", "Cgroups v2", "Storage Ownership"} {
			if !strings.Contains(stdout, expected) {
				t.Errorf("Expected wrench output to contain %q, got:\n%s", expected, stdout)
			}
		}
	})

	t.Run("Standard_Shell_Fast_Path_And_Image_Hint", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "/bin/sh", "-c", "cat /etc/os-release")
		if code != 0 {
			t.Fatalf("Shell fast-path failed (code %d): %s", code, stderr)
		}
		if !strings.Contains(stdout, "Alpine Linux") {
			t.Errorf("Expected /bin/sh fast-path to boot Alpine Linux, got: %s", stdout)
		}

		_, hintStderr, hintCode := runSilo(t, "", "run", "alpine", "/bin/sh")
		if hintCode == 0 {
			t.Fatalf("Expected missing binary 'alpine' to fail cleanly")
		}
		if !strings.Contains(hintStderr, "--image alpine /bin/sh") {
			t.Errorf("Expected explicit --image hint in stderr, got: %s", hintStderr)
		}
	})

	t.Run("Mon_Help_And_NonTTY_Guard", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "mon", "--help")
		if code != 0 || !strings.Contains(stdout, "Usage: silo mon") {
			t.Fatalf("silo mon --help failed (code %d): stdout=%s stderr=%s", code, stdout, stderr)
		}

		// Without a TTY, silo mon must exit immediately with a clear error instead of hanging
		_, nonTTYStderr, nonTTYCode := runSilo(t, "", "mon")
		if nonTTYCode == 0 || !strings.Contains(nonTTYStderr, "requires an interactive terminal") {
			t.Errorf("Expected silo mon non-TTY guard failure, got code=%d stderr=%s", nonTTYCode, nonTTYStderr)
		}
	})

	t.Run("Wrench_Detects_Unprofiled_Binary", func(t *testing.T) {
		if data, err := os.ReadFile("/proc/sys/kernel/apparmor_restrict_unprivileged_userns"); err != nil || strings.TrimSpace(string(data)) != "1" {
			t.Skip("Host does not restrict unprivileged userns via AppArmor")
		}

		// Copy silo binary to a temporary path outside /etc/apparmor.d/silo and ensure wrench catches it
		srcBytes, err := os.ReadFile(siloBinaryPath(t))
		if err != nil {
			t.Fatalf("Failed reading silo binary: %v", err)
		}
		unprofiled := filepath.Join(t.TempDir(), "silo-unprofiled")
		if err := os.WriteFile(unprofiled, srcBytes, 0755); err != nil {
			t.Fatalf("Failed writing unprofiled binary: %v", err)
		}

		cmd := exec.Command(unprofiled, "wrench", "check")
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err == nil {
			t.Fatalf("Expected unprofiled binary wrench check to FAIL, but it exited 0!\nOutput:\n%s", out.String())
		}
		if !strings.Contains(out.String(), "AppArmor Policy") || !strings.Contains(out.String(), "[✗]") {
			t.Errorf("Expected [✗] failure for AppArmor Policy in wrench output, got:\n%s", out.String())
		}
	})

	t.Run("PS_Command", func(t *testing.T) {
		rtDir := t.TempDir()
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		emptyOut, emptyErr, emptyCode := runSiloWithEnv(t, "", env, "ps")
		if emptyCode != 0 || !strings.Contains(emptyOut, "No running Silo containers.") {
			t.Fatalf("Expected empty silo ps output (code=%d): stdout=%s stderr=%s", emptyCode, emptyOut, emptyErr)
		}

		cmd := exec.Command(siloBinaryPath(t), "run", "--image", "alpine", "-t", "5s", "/bin/sh", "-c", "sleep 3")
		cmd.Env = append(os.Environ(), env...)
		if err := cmd.Start(); err != nil {
			t.Fatalf("Failed starting container for silo ps test: %v", err)
		}
		defer func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}()

		var psOut, qOut string
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			out, _, code := runSiloWithEnv(t, "", env, "ps")
			if code == 0 && strings.Contains(out, "alpine") && strings.Contains(out, "RUNNING") {
				psOut = out
				qOut, _, _ = runSiloWithEnv(t, "", env, "ps", "-q")
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if psOut == "" {
			t.Fatalf("Expected silo ps to show live alpine container before timeout")
		}
		if strings.TrimSpace(qOut) == "" {
			t.Errorf("Expected silo ps -q to print live container PID")
		}
	})

	t.Run("Serve_API_And_Run", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("Failed to pick ephemeral port: %v", err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()

		rtDir := t.TempDir()
		cmd := exec.Command(siloBinaryPath(t), "serve", "--addr", addr, "--token", "e2e-tok", "--max-concurrent", "2")
		cmd.Env = append(os.Environ(), "SILO_RUNTIME_DIR="+rtDir)
		if err := cmd.Start(); err != nil {
			t.Fatalf("Failed to start silo serve: %v", err)
		}
		defer func() {
			_ = cmd.Process.Signal(os.Interrupt)
			_ = cmd.Wait()
		}()

		client := &http.Client{Timeout: 10 * time.Second}
		baseURL := "http://" + addr
		ready := false
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			if resp, err := client.Get(baseURL + "/api/health"); err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					ready = true
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !ready {
			t.Fatalf("silo serve did not become healthy at %s", baseURL)
		}

		// POST /api/run without token must fail with 401
		reqNoAuth, _ := http.NewRequest("POST", baseURL+"/api/run", strings.NewReader(`{"image":"alpine","command":["/bin/sh","-c","echo hi"]}`))
		respNoAuth, err := client.Do(reqNoAuth)
		if err != nil {
			t.Fatalf("unauth POST /api/run error: %v", err)
		}
		_ = respNoAuth.Body.Close()
		if respNoAuth.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 without token, got %d", respNoAuth.StatusCode)
		}

		// POST /api/run with token runs isolated container and returns stdout
		body := `{"image":"alpine","command":["/bin/sh","-c","echo SERVE_OK"],"memory":"32m","timeout":"5s"}`
		req, _ := http.NewRequest("POST", baseURL+"/api/run", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer e2e-tok")
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("POST /api/run error: %v", err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST /api/run failed (HTTP %d): %s", resp.StatusCode, string(raw))
		}
		var result map[string]any
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatalf("invalid /api/run JSON: %v (%s)", err, string(raw))
		}
		if result["exit_code"] != float64(0) || !strings.Contains(fmt.Sprint(result["stdout"]), "SERVE_OK") {
			t.Errorf("unexpected /api/run result: %s", string(raw))
		}

		// Verify SSE /api/stream delivers an event frame
		sseReq, _ := http.NewRequest("GET", baseURL+"/api/stream?token=e2e-tok", nil)
		sseResp, err := client.Do(sseReq)
		if err != nil {
			t.Fatalf("GET /api/stream error: %v", err)
		}
		defer sseResp.Body.Close()
		buf := make([]byte, 512)
		n, _ := sseResp.Body.Read(buf)
		if !strings.Contains(string(buf[:n]), "data: {") {
			t.Errorf("expected SSE data frame, got: %q", string(buf[:n]))
		}
	})
}

// =========================================================================
// TEST SUITE 7: Configurable Resource Flags (-m, --pids, -t, --cpus)
// =========================================================================

func TestE2E_ResourceFlags(t *testing.T) {
	t.Run("Custom_Memory_Limit_Enforcement", func(t *testing.T) {
		rtDir := t.TempDir()
		crashDir := filepath.Join(rtDir, "crashes")
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		tempDir := t.TempDir()
		allocScript := filepath.Join(tempDir, "alloc35m.py")
		_ = os.WriteFile(allocScript, []byte("x = bytearray(35 * 1024 * 1024)\nprint('ALLOC_OK')\n"), 0755)

		// Under 20m limit, 35MB allocation must be OOM-killed with memory_limit_bytes = 20971520
		_, stderr, code := runSiloWithEnv(t, "", env, "run", "-m", "20m", allocScript)
		if code == 0 {
			t.Fatalf("Expected -m 20m OOM kill for 35MB allocation, but exited 0. Stderr: %s", stderr)
		}

		entries, err := os.ReadDir(crashDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("Expected TLE/OOM crash dump in %s, none found", crashDir)
		}
		content, err := os.ReadFile(filepath.Join(crashDir, entries[0].Name()))
		if err != nil {
			t.Fatalf("Failed reading crash dump: %v", err)
		}
		var report map[string]interface{}
		if err := json.Unmarshal(content, &report); err != nil {
			t.Fatalf("Invalid crash JSON: %v", err)
		}
		if report["memory_limit_bytes"] != "20971520" {
			t.Errorf("Expected memory_limit_bytes=20971520, got %v", report["memory_limit_bytes"])
		}
		if report["failure_reason"] != "OUT_OF_MEMORY_KILL" {
			t.Errorf("Expected OUT_OF_MEMORY_KILL, got %v", report["failure_reason"])
		}

		// Under 80m limit, the exact same 35MB script must succeed
		stdout, stderr, code := runSilo(t, "", "run", "--memory=80m", allocScript)
		if code != 0 || !strings.Contains(stdout, "ALLOC_OK") {
			t.Fatalf("Expected --memory=80m to allow 35MB allocation (code=%d). Stdout: %s\nStderr: %s", code, stdout, stderr)
		}
	})

	t.Run("Timeout_TLE_Enforcement_And_Crash_Dump", func(t *testing.T) {
		rtDir := t.TempDir()
		crashDir := filepath.Join(rtDir, "crashes")
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		stdout, stderr, code := runSiloWithEnv(t, "", env, "run", "--image", "alpine", "-t", "500ms", "/bin/sh", "-c", "while true; do :; done")
		if code != 124 {
			t.Fatalf("Expected exit code 124 on timeout, got %d. Stdout: %s\nStderr: %s", code, stdout, stderr)
		}

		entries, err := os.ReadDir(crashDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("Expected TIME_LIMIT_EXCEEDED crash dump in %s", crashDir)
		}
		content, err := os.ReadFile(filepath.Join(crashDir, entries[0].Name()))
		if err != nil {
			t.Fatalf("Failed reading TLE crash dump: %v", err)
		}
		var report map[string]interface{}
		if err := json.Unmarshal(content, &report); err != nil {
			t.Fatalf("Invalid TLE crash JSON: %v", err)
		}
		if report["failure_reason"] != "TIME_LIMIT_EXCEEDED" {
			t.Errorf("Expected TIME_LIMIT_EXCEEDED, got %v", report["failure_reason"])
		}
	})

	t.Run("Custom_PID_Limit_Enforcement", func(t *testing.T) {
		rtDir := t.TempDir()
		crashDir := filepath.Join(rtDir, "crashes")
		env := []string{"SILO_RUNTIME_DIR=" + rtDir}

		_, stderr, code := runSiloWithEnv(t, "", env, "run", "--image", "alpine", "--pids", "4", "/bin/sh", "-c", "i=0; while [ $i -lt 10 ]; do sleep 0.5 & i=$((i+1)); done; wait")
		if code == 0 {
			t.Fatalf("Expected fork bomb under --pids 4 to fail, exited 0. Stderr: %s", stderr)
		}
		entries, err := os.ReadDir(crashDir)
		if err != nil || len(entries) == 0 {
			t.Fatalf("Expected PID_LIMIT_BREACHED crash dump in %s, none found. Stderr: %s", crashDir, stderr)
		}
		content, err := os.ReadFile(filepath.Join(crashDir, entries[0].Name()))
		if err != nil {
			t.Fatalf("Failed reading PID crash dump: %v", err)
		}
		var report map[string]interface{}
		if err := json.Unmarshal(content, &report); err != nil {
			t.Fatalf("Invalid PID crash JSON: %v", err)
		}
		if report["failure_reason"] != "PID_LIMIT_BREACHED" {
			t.Errorf("Expected PID_LIMIT_BREACHED, got %v", report["failure_reason"])
		}
		if report["pids_limit"] != "4" {
			t.Errorf("Expected pids_limit=4, got %v", report["pids_limit"])
		}
	})

	t.Run("CPU_Quota_Enforcement_And_Telemetry", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "--image", "alpine", "--cpus", "0.25", "/bin/sh", "-c", "i=0; while [ $i -lt 2000 ]; do i=$((i+1)); done; echo CPU_OK")
		if code != 0 {
			t.Fatalf("Expected --cpus 0.25 command to succeed (code %d). Stderr: %s", code, stderr)
		}
		if !strings.Contains(stdout, "CPU_OK") {
			t.Errorf("Expected CPU_OK in stdout, got: %s", stdout)
		}
		if !strings.Contains(stderr, "CPU telemetry") {
			t.Errorf("Expected CPU telemetry in stderr, got: %s", stderr)
		}
		if !strings.Contains(stderr, "Silo: Summary | exit=0 |") {
			t.Errorf("Expected compact CLI summary in stderr, got: %s", stderr)
		}
	})

	t.Run("CLI_Resource_Summary_No_CPULimit_And_ShortLived", func(t *testing.T) {
		// Short-lived program with NO --cpus flag: stdout must be untouched and stderr must carry summary.
		stdout, stderr, code := runSilo(t, "", "run", "--image", "alpine", "/bin/sh", "-c", "printf 'SHORT_OK\\n'")
		if code != 0 {
			t.Fatalf("Expected short-lived command to succeed (code %d). Stderr: %s", code, stderr)
		}
		if stdout != "SHORT_OK\n" {
			t.Errorf("Expected clean stdout 'SHORT_OK\\n', got %q", stdout)
		}
		for _, want := range []string{"Silo: Summary |", "exit=0", "elapsed=", "mem_peak=", "cpu=", "throttled="} {
			if !strings.Contains(stderr, want) {
				t.Errorf("Expected %q in stderr summary, got:\n%s", want, stderr)
			}
		}

		// Ultra short-lived /bin/true produces empty stdout and valid summary on stderr.
		trueOut, trueErr, trueCode := runSilo(t, "", "run", "--image", "alpine", "/bin/true")
		if trueCode != 0 {
			t.Fatalf("Expected /bin/true to succeed (code %d). Stderr: %s", trueCode, trueErr)
		}
		if trueOut != "" {
			t.Errorf("Expected empty stdout for /bin/true, got %q", trueOut)
		}
		if !strings.Contains(trueErr, "Silo: Summary | exit=0 |") {
			t.Errorf("Expected CLI summary for /bin/true on stderr, got:\n%s", trueErr)
		}
	})

	t.Run("API_Resource_Summary_And_Concurrent_Isolation", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("Failed to pick ephemeral port: %v", err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()

		rtDir := t.TempDir()
		cmd := exec.Command(siloBinaryPath(t), "serve", "--addr", addr, "--max-concurrent", "4")
		cmd.Env = append(os.Environ(), "SILO_RUNTIME_DIR="+rtDir)
		if err := cmd.Start(); err != nil {
			t.Fatalf("Failed to start silo serve: %v", err)
		}
		defer func() {
			_ = cmd.Process.Signal(os.Interrupt)
			_ = cmd.Wait()
		}()

		client := &http.Client{Timeout: 15 * time.Second}
		baseURL := "http://" + addr
		ready := false
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			if resp, err := client.Get(baseURL + "/api/health"); err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					ready = true
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !ready {
			t.Fatalf("silo serve did not become healthy at %s", baseURL)
		}

		type jobSpec struct {
			marker string
			cmd    string
			cpus   float64
		}
		jobs := []jobSpec{
			{marker: "CONC_FAST_0", cmd: "echo CONC_FAST_0", cpus: 0},
			{marker: "CONC_SLOW_1", cmd: "sleep 0.25; echo CONC_SLOW_1", cpus: 0},
			{marker: "CONC_CPU_2", cmd: "i=0; while [ $i -lt 3000 ]; do i=$((i+1)); done; echo CONC_CPU_2", cpus: 0.25},
			{marker: "CONC_FAST_3", cmd: "sleep 0.1; echo CONC_FAST_3", cpus: 0.5},
		}

		type jobResult struct {
			spec jobSpec
			code int
			body string
			err  error
		}
		resCh := make(chan jobResult, len(jobs))
		for _, j := range jobs {
			go func(spec jobSpec) {
				payload, _ := json.Marshal(map[string]any{
					"image":   "alpine",
					"command": []string{"/bin/sh", "-c", spec.cmd},
					"memory":  "32m",
					"cpus":    spec.cpus,
					"timeout": "5s",
				})
				resp, err := client.Post(baseURL+"/api/run", "application/json", bytes.NewReader(payload))
				if err != nil {
					resCh <- jobResult{spec: spec, err: err}
					return
				}
				defer resp.Body.Close()
				raw, _ := io.ReadAll(resp.Body)
				resCh <- jobResult{spec: spec, code: resp.StatusCode, body: string(raw)}
			}(j)
		}

		requiredKeys := []string{
			"exit_code", "elapsed_ms", "memory_peak_bytes",
			"cpu_usage_usec", "cpu_user_usec", "cpu_system_usec",
			"cpu_throttled_nr", "cpu_throttled_usec",
		}
		var slowElapsed float64
		var fastElapsed float64
		for i := 0; i < len(jobs); i++ {
			jr := <-resCh
			if jr.err != nil {
				t.Fatalf("concurrent job %s failed: %v", jr.spec.marker, jr.err)
			}
			if jr.code != http.StatusOK {
				t.Fatalf("concurrent job %s HTTP %d: %s", jr.spec.marker, jr.code, jr.body)
			}
			var parsed map[string]any
			if err := json.Unmarshal([]byte(jr.body), &parsed); err != nil {
				t.Fatalf("job %s invalid JSON: %v (%s)", jr.spec.marker, err, jr.body)
			}
			stdout := strings.TrimSpace(fmt.Sprint(parsed["stdout"]))
			if stdout != jr.spec.marker {
				t.Errorf("job %s stdout mismatch (possible cross-run mixing!): got %q", jr.spec.marker, stdout)
			}
			resObj, ok := parsed["resources"].(map[string]any)
			if !ok || resObj == nil {
				t.Fatalf("job %s missing structured resources object: %s", jr.spec.marker, jr.body)
			}
			for _, k := range requiredKeys {
				if _, exists := resObj[k]; !exists {
					t.Errorf("job %s resources missing key %q: %s", jr.spec.marker, k, jr.body)
				}
			}
			if resObj["exit_code"] != float64(0) {
				t.Errorf("job %s expected resources.exit_code=0, got %v", jr.spec.marker, resObj["exit_code"])
			}
			elapsed, ok := resObj["elapsed_ms"].(float64)
			if !ok || elapsed < 0 {
				t.Errorf("job %s invalid elapsed_ms: %v", jr.spec.marker, resObj["elapsed_ms"])
			}
			if jr.spec.marker == "CONC_SLOW_1" {
				slowElapsed = elapsed
			}
			if jr.spec.marker == "CONC_FAST_0" {
				fastElapsed = elapsed
			}
		}
		if slowElapsed < 200 {
			t.Errorf("expected CONC_SLOW_1 elapsed_ms >= 200, got %.2f", slowElapsed)
		}
		if fastElapsed >= slowElapsed {
			t.Errorf("expected CONC_FAST_0 (%.2f ms) < CONC_SLOW_1 (%.2f ms) — results may have mixed!", fastElapsed, slowElapsed)
		}
	})
}

// =========================================================================
// TEST SUITE 8: Sandbox Hardening (Net, IPC, Clean Env, Caps, Seccomp, Init)
// =========================================================================

func TestE2E_SandboxHardening(t *testing.T) {
	t.Run("Network_IPC_Cgroup_NS_And_Clean_Env", func(t *testing.T) {
		hostNetNS, _ := os.Readlink("/proc/self/ns/net")
		hostIPCNS, _ := os.Readlink("/proc/self/ns/ipc")

		env := []string{"HOST_SECRET_TOKEN=super_secret_should_not_leak"}
		cmdStr := "echo NET=$(readlink /proc/self/ns/net); echo IPC=$(readlink /proc/self/ns/ipc); echo CGROUP=$(cat /proc/self/cgroup); echo TCPLINES=$(wc -l < /proc/net/tcp); env"
		stdout, stderr, code := runSiloWithEnv(t, "", env, "run", "--image", "alpine", "-e", "EXPLICIT_VAR=allowed_ok", "/bin/sh", "-c", cmdStr)
		if code != 0 {
			t.Fatalf("Sandbox inspection failed (code %d): %s", code, stderr)
		}
		if hostNetNS != "" && strings.Contains(stdout, "NET="+hostNetNS) {
			t.Errorf("Container shared host network namespace %s!", hostNetNS)
		}
		if hostIPCNS != "" && strings.Contains(stdout, "IPC="+hostIPCNS) {
			t.Errorf("Container shared host IPC namespace %s!", hostIPCNS)
		}
		if !strings.Contains(stdout, "TCPLINES=1") {
			t.Errorf("Expected isolated empty /proc/net/tcp (header line only), got:\n%s", stdout)
		}
		if strings.Contains(stdout, "HOST_SECRET_TOKEN") || strings.Contains(stdout, "SILO_INSTANCE=") {
			t.Errorf("Host or internal SILO_* env leaked into container:\n%s", stdout)
		}
		if !strings.Contains(stdout, "EXPLICIT_VAR=allowed_ok") {
			t.Errorf("Explicit -e var missing from container env:\n%s", stdout)
		}
	})

	t.Run("Capabilities_Dropped_NoNewPrivs_And_Seccomp_Enforced", func(t *testing.T) {
		cmdStr := "grep -E '^(CapEff|CapBnd|NoNewPrivs|Seccomp):' /proc/self/status; mount -t tmpfs none /tmp 2>&1 || echo MOUNT_BLOCKED; unshare -m true 2>&1 || echo UNSHARE_BLOCKED"
		stdout, stderr, code := runSilo(t, "", "run", "--image", "alpine", "/bin/sh", "-c", cmdStr)
		if code != 0 {
			t.Fatalf("Lockdown verification failed (code %d): stdout=%s stderr=%s", code, stdout, stderr)
		}
		for _, expected := range []string{
			"CapEff:\t0000000000000000",
			"CapBnd:\t0000000000000000",
			"NoNewPrivs:\t1",
			"Seccomp:\t2",
			"MOUNT_BLOCKED",
			"UNSHARE_BLOCKED",
		} {
			if !strings.Contains(stdout, expected) {
				t.Errorf("Expected %q in container status output, got:\n%s", expected, stdout)
			}
		}
		if !strings.Contains(stdout, "Operation not permitted") && !strings.Contains(stdout, "permission denied") {
			t.Errorf("Expected mount/unshare inside seccomp sandbox to fail with EPERM, got:\n%s", stdout)
		}
	})

	t.Run("Init_Mode_Signal_Forwarding_And_Exit_Status", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "--image", "alpine", "--init", "/bin/sh", "-c", "kill -TERM $$; echo SURVIVED")
		if code != 143 {
			t.Errorf("Expected --init signal termination exit code 143 (128+15), got %d (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if strings.Contains(stdout, "SURVIVED") {
			t.Errorf("Process survived SIGTERM under --init mode!")
		}
	})

	t.Run("SysFS_Mounted_RO_And_Net_DNS_OptIn", func(t *testing.T) {
		stdout, stderr, code := runSilo(t, "", "run", "--image", "alpine", "/bin/sh", "-c", "ls /sys >/dev/null && grep -E ' /sys ' /proc/mounts")
		if code != 0 || !strings.Contains(stdout, "sysfs ro,") {
			t.Errorf("Expected read-only /sys sysfs mount inside isolated container (code=%d): stdout=%s stderr=%s", code, stdout, stderr)
		}

		netOut, netErr, netCode := runSilo(t, "", "run", "--net", "--image", "alpine", "/bin/sh", "-c", "test -s /etc/resolv.conf && echo DNS_OK")
		if netCode != 0 || !strings.Contains(netOut, "DNS_OK") {
			t.Errorf("Expected --net to mount non-empty /etc/resolv.conf (code=%d): stdout=%s stderr=%s", netCode, netOut, netErr)
		}
	})
}
