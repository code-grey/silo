package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

func pivotRoot(newroot string) (err error) {
	if err := syscall.Mount(newroot, newroot, "", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("bind mount failed: %v", err)
	}

	putold := filepath.Join(newroot, ".oldroot")
	if err := os.MkdirAll(putold, 0700); err != nil {
		return fmt.Errorf("mkdir .oldroot failed: %v", err)
	}

	defer func() {
		if err != nil {
			_ = os.Remove(putold)
		}
	}()

	if err = syscall.PivotRoot(newroot, putold); err != nil {
		return fmt.Errorf("pivot_root failed: %v", err)
	}

	if err = syscall.Chdir("/"); err != nil {
		return fmt.Errorf("chdir / failed: %v", err)
	}

	putoldInsideRoot := "/.oldroot"

	if err = syscall.Unmount(putoldInsideRoot, syscall.MNT_DETACH); err != nil {
		return fmt.Errorf("unmount .oldroot failed: %v", err)
	}

	return os.Remove(putoldInsideRoot)
}

// setupDev configures a secure, isolated /dev filesystem in RAM (tmpfs) inside mergedDir prior to pivot_root,
// populated with essential character device nodes (null, zero, full, random, urandom, tty), /dev/shm, and POSIX stream links.
func setupDev(mergedDir string) error {
	Thought("DevFS", "Mounting isolated /dev tmpfs with safe device nodes and /dev/shm inside rootfs...")

	devDir := filepath.Join(mergedDir, "dev")
	if err := os.MkdirAll(devDir, 0755); err != nil {
		return fmt.Errorf("mkdir container /dev failed: %w", err)
	}

	// 1. Mount isolated tmpfs on container /dev with MS_NOSUID
	if err := syscall.Mount("tmpfs", devDir, "tmpfs", syscall.MS_NOSUID|syscall.MS_STRICTATIME, "mode=755"); err != nil {
		return fmt.Errorf("mount /dev tmpfs failed: %w", err)
	}

	// 2. Bind-mount standard character device nodes from host
	safeDevices := []string{
		"/dev/null",
		"/dev/zero",
		"/dev/full",
		"/dev/random",
		"/dev/urandom",
		"/dev/tty",
	}
	for _, dev := range safeDevices {
		target := filepath.Join(devDir, filepath.Base(dev))
		if f, err := os.OpenFile(target, os.O_CREATE|os.O_RDONLY, 0666); err == nil {
			f.Close()
			_ = syscall.Mount(dev, target, "", syscall.MS_BIND|syscall.MS_NOSUID|syscall.MS_NODEV, "")
		}
	}

	// 3. Mount /dev/shm (POSIX shared memory)
	shmDir := filepath.Join(devDir, "shm")
	_ = os.MkdirAll(shmDir, 0777)
	_ = syscall.Mount("tmpfs", shmDir, "tmpfs", syscall.MS_NOSUID|syscall.MS_NODEV, "mode=1777")

	// 4. Create standard POSIX file descriptor symlinks (targets resolve relative to container root)
	_ = os.Symlink("/proc/self/fd", filepath.Join(devDir, "fd"))
	_ = os.Symlink("/proc/self/fd/0", filepath.Join(devDir, "stdin"))
	_ = os.Symlink("/proc/self/fd/1", filepath.Join(devDir, "stdout"))
	_ = os.Symlink("/proc/self/fd/2", filepath.Join(devDir, "stderr"))

	return nil
}

// mountVolumes parses and bind-mounts host volumes into mergedDir prior to pivot_root
func mountVolumes(mergedDir, volumeSpec string) error {
	if volumeSpec == "" {
		return nil
	}

	vols := strings.Split(volumeSpec, ";")
	for _, vol := range vols {
		vol = strings.TrimSpace(vol)
		if vol == "" {
			continue
		}

		parts := strings.Split(vol, ":")
		if len(parts) < 2 {
			continue
		}

		hostPath := parts[0]
		containerPath := parts[1]
		mode := "rw"
		if len(parts) > 3 {
			return fmt.Errorf("invalid volume specification %q", vol)
		}
		if len(parts) == 3 && parts[2] != "" {
			switch parts[2] {
			case "ro", "rw":
				mode = parts[2]
			default:
				return fmt.Errorf("invalid volume mode %q in %q (allowed: ro, rw)", parts[2], vol)
			}
		}

		cleanTarget := strings.TrimLeft(filepath.Clean("/"+containerPath), "/")
		targetPath := filepath.Join(mergedDir, cleanTarget)
		if !isWithinDir(mergedDir, targetPath) {
			return fmt.Errorf("volume mount target escapes rootfs: %s", containerPath)
		}
		if err := ensureSafeArchiveAncestors(mergedDir, targetPath); err != nil {
			return fmt.Errorf("unsafe volume mount target %s: %w", containerPath, err)
		}
		if err := os.MkdirAll(targetPath, 0755); err != nil {
			return fmt.Errorf("failed to create volume mount point %s: %w", targetPath, err)
		}

		// Step 1: Bind mount with MS_NOSUID and MS_NODEV
		if err := syscall.Mount(hostPath, targetPath, "", syscall.MS_BIND|syscall.MS_REC|syscall.MS_NOSUID|syscall.MS_NODEV, ""); err != nil {
			return fmt.Errorf("failed to bind mount %s to %s: %w", hostPath, targetPath, err)
		}

		// Step 2: If read-only, enforce recursive MOUNT_ATTR_RDONLY via mount_setattr (fallback to REMOUNT)
		if mode == "ro" {
			if err := mountSetattrReadOnlyRecursive(targetPath); err != nil {
				if remountErr := syscall.Mount("", targetPath, "", syscall.MS_BIND|syscall.MS_REMOUNT|syscall.MS_RDONLY|syscall.MS_REC|syscall.MS_NOSUID|syscall.MS_NODEV, ""); remountErr != nil {
					return fmt.Errorf("failed to remount %s read-only: %w", targetPath, remountErr)
				}
			}
			Thought("Mount", "Bound host '%s' ➔ container '%s' [read-only]", hostPath, containerPath)
		} else {
			Thought("Mount", "Bound host '%s' ➔ container '%s' [read-write]", hostPath, containerPath)
		}
	}
	return nil
}

func child() {
	Thought("MountNamespace", "Isolated mount namespace active. Setting MS_PRIVATE propagation on host root.")
	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		Thought("MountNamespace", "Notice: MS_PRIVATE on root returned: %v (continuing)", err)
	}

	Thought("UTSNamespace", "Setting isolated container hostname to 'silo-container'.")
	if err := syscall.Sethostname([]byte("silo-container")); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: setting hostname failed: %v\n", err)
	}

	mergedDir := os.Getenv("SILO_MERGED")
	if mergedDir == "" {
		fmt.Fprintln(os.Stderr, "Silo Child Error: SILO_MERGED not set")
		os.Exit(1)
	}
	overlay := &OverlayFS{
		InstanceDir: os.Getenv("SILO_INSTANCE"),
		LowerDir:    os.Getenv("SILO_LOWER"),
		UpperDir:    os.Getenv("SILO_UPPER"),
		WorkDir:     os.Getenv("SILO_WORK"),
		MergedDir:   mergedDir,
	}
	Thought("OverlayFS", "Stacking lowerdir (read-only) + upperdir (ephemeral) onto %s", overlay.MergedDir)
	if err := overlay.Mount(); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Child Error: OverlayFS mount failed: %v\n", err)
		os.Exit(1)
	}

	// Mount any requested host volumes into mergedDir before pivot_root
	if volSpec := os.Getenv("SILO_VOLUMES"); volSpec != "" {
		if err := mountVolumes(mergedDir, volSpec); err != nil {
			fmt.Fprintf(os.Stderr, "Silo Child Error: Volume mount failed: %v\n", err)
			os.Exit(1)
		}
	}

	// Setup /dev virtual filesystem with safe device nodes & /dev/shm before pivot_root
	if err := setupDev(mergedDir); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Child Error: setup /dev failed: %v\n", err)
		os.Exit(1)
	}

	// Setup /proc filesystem inside rootfs before pivot_root
	procDir := filepath.Join(mergedDir, "proc")
	_ = os.MkdirAll(procDir, 0755)
	Thought("ProcFS", "Mounting fresh /proc virtual filesystem inside rootfs before pivot_root...")
	if err := syscall.Mount("proc", procDir, "proc", syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, ""); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Child Error: mount proc failed: %v\n", err)
		os.Exit(1)
	}
	maskProcSensitivePaths(mergedDir)
	mountSysFS(mergedDir)
	if os.Getenv("SILO_NET") == "1" {
		setupContainerDNS(mergedDir)
	}

	Thought("pivot_root", "Swapping container root to %s and detaching old root.", mergedDir)
	if err := pivotRoot(mergedDir); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Child Error: PivotRoot failed: %v (Ensure target rootfs exists at %s)\n", err, mergedDir)
		os.Exit(1)
	}

	// Switch to requested working directory if provided
	if workdir := os.Getenv("SILO_WORKDIR"); workdir != "" {
		Thought("Workdir", "Switching working directory to '%s'", workdir)
		if err := syscall.Chdir(workdir); err != nil {
			fmt.Fprintf(os.Stderr, "Silo Error: failed to enter working directory %q: %v\n", workdir, err)
			os.Exit(1)
		}
	}

	path, err := exec.LookPath(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding binary: %v\n", err)
		if _, isCatalogImage := ImageCatalog[os.Args[2]]; isCatalogImage {
			rest := strings.Join(os.Args[3:], " ")
			if rest == "" {
				rest = "/bin/sh"
			}
			fmt.Fprintf(os.Stderr, "Hint: '%s' is a Silo image name, not an executable. Did you mean: silo run --image %s %s\n",
				os.Args[2], os.Args[2], rest)
		}
		os.Exit(1)
	}

	noSeccomp := os.Getenv("SILO_NO_SECCOMP") == "1"
	useInit := os.Getenv("SILO_INIT") == "1"
	payloadEnv := extractPayloadEnv()

	// Handshake with host supervisor so final pids.max clamps right before lockdown & execve.
	if os.Getenv("SILO_SYNC") == "1" {
		readyFD := os.NewFile(3, "silo-ready")
		goFD := os.NewFile(4, "silo-go")
		_, _ = readyFD.Write([]byte{1})
		_ = readyFD.Close()
		buf := make([]byte, 1)
		n, err := goFD.Read(buf)
		_ = goFD.Close()
		if err != nil || n != 1 || buf[0] != 1 {
			fmt.Fprintln(os.Stderr, "Silo Child Error: Host aborted pre-exec cgroup handshake; refusing unguarded exec")
			os.Exit(1)
		}
		_ = os.Unsetenv("SILO_SYNC")
	}

	// Unshare cgroup namespace AFTER host moved this PID into silo-<pid> so /proc/self/cgroup virtualizes cleanly.
	if err := syscall.Unshare(cloneNewCgroup); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: CLONE_NEWCGROUP unshare failed: %v\n", err)
	}

	// Drop capabilities, set PR_SET_NO_NEW_PRIVS, and install seccomp-bpf filter.
	if err := applySandboxLockdown(noSeccomp); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Child Error: sandbox lockdown failed: %v\n", err)
		os.Exit(1)
	}
	if noSeccomp {
		Thought("Sandbox", "Dropped all capabilities + set PR_SET_NO_NEW_PRIVS (seccomp-bpf disabled via --no-seccomp).")
	} else {
		Thought("Sandbox", "Dropped all capabilities + set PR_SET_NO_NEW_PRIVS + installed seccomp-bpf syscall filter.")
	}

	if useInit {
		Thought("Exec", "Starting container PID 1 reaper and spawning '%s' as child PID...", path)
		os.Exit(runContainerInit(path, os.Args[2:], payloadEnv))
	}

	Thought("Exec", "Invoking syscall.Exec(%s) — Go runtime replaced, payload is PID 1!", path)
	if err := syscall.Exec(path, os.Args[2:], payloadEnv); err != nil {
		fmt.Fprintf(os.Stderr, "Error running syscall.Exec - %s\n", err)
		os.Exit(1)
	}
}

// extractPayloadEnv constructs a sanitized container environment without host secrets or SILO_* internal vars.
func extractPayloadEnv() []string {
	envMap := map[string]string{
		"PATH":           "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME":           "/root",
		"TERM":           "xterm-256color",
		"LANG":           "C.UTF-8",
		"SILO_CONTAINER": "1",
	}

	type passEntry struct {
		idx int
		k   string
		v   string
	}
	var extras []passEntry
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "SILO_PASS_ENV_") {
			continue
		}
		rest := strings.TrimPrefix(entry, "SILO_PASS_ENV_")
		idxStr, kv, ok := strings.Cut(rest, "=")
		if !ok {
			continue
		}
		idx, err := strconv.Atoi(idxStr)
		if err != nil {
			continue
		}
		k, v, hasEq := strings.Cut(kv, "=")
		if hasEq && k != "" {
			extras = append(extras, passEntry{idx: idx, k: k, v: v})
		}
	}
	sort.Slice(extras, func(i, j int) bool { return extras[i].idx < extras[j].idx })
	for _, e := range extras {
		envMap[e.k] = e.v
	}

	keys := make([]string, 0, len(envMap))
	for k := range envMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+envMap[k])
	}
	return out
}

// runContainerInit runs as container PID 1 to forward signals and reap orphaned zombies cleanly.
func runContainerInit(path string, args []string, env []string) int {
	cmd := exec.Command(path, args[1:]...)
	cmd.Path = path
	cmd.Args = args
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Silo Init Error: failed to start %s: %v\n", path, err)
		return 1
	}

	childPID := cmd.Process.Pid
	sigChan := make(chan os.Signal, 8)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(sigChan)

	stopFwd := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-sigChan:
				if sysSig, ok := sig.(syscall.Signal); ok {
					_ = syscall.Kill(childPID, sysSig)
				}
			case <-stopFwd:
				return
			}
		}
	}()

	exitCode := 0
	for {
		var ws syscall.WaitStatus
		wpid, err := syscall.Wait4(-1, &ws, 0, nil)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			break
		}
		if wpid == childPID {
			if ws.Signaled() {
				exitCode = 128 + int(ws.Signal())
			} else {
				exitCode = ws.ExitStatus()
			}
			break
		}
	}
	close(stopFwd)
	return exitCode
}
