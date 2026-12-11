package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Verified Linux kernel namespace, capability, prctl, and seccomp constants.
const (
	cloneNewCgroup = 0x02000000
	cloneNewIPC    = 0x08000000

	prSetSeccomp         = 22
	seccompModeFilter    = 2
	prCapBsetDrop        = 24
	prSetNoNewPrivs      = 38
	prCapAmbient         = 47
	prCapAmbientClearAll = 4

	linuxCapabilityVersion3 = 0x20080522

	auditArchX86_64  = 0xc000003e // EM_X86_64 (62) | __AUDIT_ARCH_64BIT | __AUDIT_ARCH_LE
	auditArchAArch64 = 0xc00000b7 // EM_AARCH64 (183) | __AUDIT_ARCH_64BIT | __AUDIT_ARCH_LE

	bpfLD  = 0x00
	bpfW   = 0x00
	bpfABS = 0x20
	bpfJMP = 0x05
	bpfJEQ = 0x10
	bpfK   = 0x00
	bpfRET = 0x06

	seccompRetKillProcess = 0x80000000
	seccompRetErrnoEPERM  = 0x00050001
	seccompRetAllow       = 0x7fff0000

	sysMountSetattr   = 442
	mountAttrRDONLY   = 0x00000001
	atRecursive       = 0x8000
	mountAttrSizeVer0 = 32
)

type kernelMountAttr struct {
	attrSet     uint64
	attrClr     uint64
	propagation uint64
	usernsFD    uint64
}

type capUserHeader struct {
	version uint32
	pid     int32
}

type capUserData struct {
	effective   uint32
	permitted   uint32
	inheritable uint32
}

func blockedSyscallsForArch(goarch string) (uint32, []uint32, error) {
	switch goarch {
	case "amd64":
		return auditArchX86_64, []uint32{
			101, // ptrace
			103, // syslog
			155, // pivot_root
			159, // adjtimex
			161, // chroot
			163, // acct
			164, // settimeofday
			165, // mount
			166, // umount2
			167, // swapon
			168, // swapoff
			169, // reboot
			170, // sethostname
			171, // setdomainname
			172, // iopl
			173, // ioperm
			175, // init_module
			176, // delete_module
			179, // quotactl
			227, // clock_settime
			246, // kexec_load
			248, // add_key
			249, // request_key
			250, // keyctl
			272, // unshare
			298, // perf_event_open
			303, // name_to_handle_at
			304, // open_by_handle_at
			305, // clock_adjtime
			308, // setns
			310, // process_vm_readv
			311, // process_vm_writev
			312, // kcmp
			313, // finit_module
			320, // kexec_file_load
			321, // bpf
			323, // userfaultfd
			425, // io_uring_setup
			426, // io_uring_enter
			427, // io_uring_register
			428, // open_tree
			429, // move_mount
			430, // fsopen
			431, // fsconfig
			432, // fsmount
			433, // fspick
			442, // mount_setattr
		}, nil
	case "arm64":
		return auditArchAArch64, []uint32{
			39,  // umount2
			40,  // mount
			41,  // pivot_root
			51,  // chroot
			60,  // quotactl
			89,  // acct
			97,  // unshare
			104, // kexec_load
			105, // init_module
			106, // delete_module
			112, // clock_settime
			116, // syslog
			117, // ptrace
			142, // reboot
			161, // sethostname
			162, // setdomainname
			170, // settimeofday
			171, // adjtimex
			217, // add_key
			218, // request_key
			219, // keyctl
			224, // swapon
			225, // swapoff
			241, // perf_event_open
			264, // name_to_handle_at
			265, // open_by_handle_at
			266, // clock_adjtime
			268, // setns
			270, // process_vm_readv
			271, // process_vm_writev
			272, // kcmp
			273, // finit_module
			280, // bpf
			282, // userfaultfd
			294, // kexec_file_load
			425, // io_uring_setup
			426, // io_uring_enter
			427, // io_uring_register
			428, // open_tree
			429, // move_mount
			430, // fsopen
			431, // fsconfig
			432, // fsmount
			433, // fspick
			442, // mount_setattr
		}, nil
	default:
		return 0, nil, fmt.Errorf("seccomp architecture %q is not supported", goarch)
	}
}

// buildSeccompFilter compiles a classic BPF filter that validates CPU architecture
// and denies high-risk host/namespace-escape syscalls with EPERM.
func buildSeccompFilter(auditArch uint32, blocked []uint32) []syscall.SockFilter {
	n := len(blocked)
	filters := make([]syscall.SockFilter, 0, n+6)

	// Load seccomp_data.arch (byte offset 4) and reject foreign/compat ABIs (e.g. int 0x80).
	filters = append(filters,
		syscall.SockFilter{Code: bpfLD | bpfW | bpfABS, K: 4},
		syscall.SockFilter{Code: bpfJMP | bpfJEQ | bpfK, Jt: 1, Jf: 0, K: auditArch},
		syscall.SockFilter{Code: bpfRET | bpfK, K: seccompRetKillProcess},
		syscall.SockFilter{Code: bpfLD | bpfW | bpfABS, K: 0},
	)

	// Compare seccomp_data.nr against each blocked syscall; on match jump to RET ERRNO|EPERM.
	for i, nr := range blocked {
		filters = append(filters, syscall.SockFilter{
			Code: bpfJMP | bpfJEQ | bpfK,
			Jt:   uint8(n - i),
			Jf:   0,
			K:    nr,
		})
	}

	filters = append(filters,
		syscall.SockFilter{Code: bpfRET | bpfK, K: seccompRetAllow},
		syscall.SockFilter{Code: bpfRET | bpfK, K: seccompRetErrnoEPERM},
	)
	return filters
}

func dropCapabilities() error {
	// Clear ambient capabilities first while permitted/inheritable remain intact.
	if _, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prCapAmbient, prCapAmbientClearAll, 0, 0, 0, 0); errno != 0 && errno != syscall.EINVAL {
		return fmt.Errorf("PR_CAP_AMBIENT_CLEAR_ALL failed: %w", errno)
	}

	// Drop all capabilities from the bounding set while CAP_SETPCAP is still held.
	for capNum := uintptr(0); capNum < 64; capNum++ {
		_, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prCapBsetDrop, capNum, 0, 0, 0, 0)
		if errno == syscall.EINVAL {
			break
		}
		if errno != 0 {
			return fmt.Errorf("PR_CAPBSET_DROP(%d) failed: %w", capNum, errno)
		}
	}

	// Clear effective, permitted, and inheritable capability sets via capset(v3).
	hdr := capUserHeader{version: linuxCapabilityVersion3, pid: 0}
	var data [2]capUserData
	if _, _, errno := syscall.Syscall(syscall.SYS_CAPSET, uintptr(unsafe.Pointer(&hdr)), uintptr(unsafe.Pointer(&data[0])), 0); errno != 0 {
		return fmt.Errorf("capset zeroing failed: %w", errno)
	}
	return nil
}

func setNoNewPrivs() error {
	if _, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prSetNoNewPrivs, 1, 0, 0, 0, 0); errno != 0 {
		return fmt.Errorf("PR_SET_NO_NEW_PRIVS failed: %w", errno)
	}
	return nil
}

func installSeccompFilter() error {
	auditArch, blocked, err := blockedSyscallsForArch(runtime.GOARCH)
	if err != nil {
		return err
	}
	filters := buildSeccompFilter(auditArch, blocked)
	prog := syscall.SockFprog{
		Len:    uint16(len(filters)),
		Filter: &filters[0],
	}
	if _, _, errno := syscall.Syscall6(syscall.SYS_PRCTL, prSetSeccomp, seccompModeFilter, uintptr(unsafe.Pointer(&prog)), 0, 0, 0); errno != 0 {
		return fmt.Errorf("PR_SET_SECCOMP failed: %w", errno)
	}
	return nil
}

// applySandboxLockdown drops all capabilities, disables privilege escalation, and attaches seccomp-bpf.
func applySandboxLockdown(noSeccomp bool) error {
	if err := dropCapabilities(); err != nil {
		return err
	}
	if err := setNoNewPrivs(); err != nil {
		return err
	}
	if !noSeccomp {
		if err := installSeccompFilter(); err != nil {
			return err
		}
	}
	return nil
}

// mountSetattrReadOnlyRecursive atomically applies recursive MOUNT_ATTR_RDONLY across a bind-mount subtree.
func mountSetattrReadOnlyRecursive(targetPath string) error {
	pathPtr, err := syscall.BytePtrFromString(targetPath)
	if err != nil {
		return err
	}
	attr := kernelMountAttr{
		attrSet: mountAttrRDONLY,
	}
	atFdcwd := ^uintptr(99) // AT_FDCWD (-100)
	if _, _, errno := syscall.Syscall6(
		sysMountSetattr,
		atFdcwd,
		uintptr(unsafe.Pointer(pathPtr)),
		atRecursive,
		uintptr(unsafe.Pointer(&attr)),
		mountAttrSizeVer0,
		0,
	); errno != 0 {
		return errno
	}
	return nil
}

// maskProcSensitivePaths performs best-effort masking of sensitive /proc paths inside the container.
func maskProcSensitivePaths(mergedDir string) {
	nullPath := filepath.Join(mergedDir, "dev", "null")
	if _, err := os.Stat(nullPath); err == nil {
		for _, rel := range []string{"kcore", "sysrq-trigger", "keys", "timer_list", "sched_debug"} {
			target := filepath.Join(mergedDir, "proc", rel)
			if _, err := os.Stat(target); err == nil {
				_ = syscall.Mount(nullPath, target, "", syscall.MS_BIND|syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC|syscall.MS_RDONLY, "")
			}
		}
	}
	for _, relDir := range []string{"acpi", "scsi", "asound", "irq", "bus"} {
		targetDir := filepath.Join(mergedDir, "proc", relDir)
		if info, err := os.Stat(targetDir); err == nil && info.IsDir() {
			_ = syscall.Mount("tmpfs", targetDir, "tmpfs", syscall.MS_RDONLY|syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, "size=4k")
		}
	}
	procSys := filepath.Join(mergedDir, "proc", "sys")
	if _, err := os.Stat(procSys); err == nil {
		if err := syscall.Mount(procSys, procSys, "", syscall.MS_BIND, ""); err == nil {
			_ = syscall.Mount("", procSys, "", syscall.MS_BIND|syscall.MS_REMOUNT|syscall.MS_RDONLY|syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, "")
		}
	}
}

// mountSysFS mounts a read-only /sys filesystem inside containers with an isolated network namespace.
func mountSysFS(mergedDir string) {
	sysDir := filepath.Join(mergedDir, "sys")
	_ = os.MkdirAll(sysDir, 0555)
	_ = syscall.Mount("sysfs", sysDir, "sysfs", syscall.MS_RDONLY|syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, "")
}

// setupContainerDNS bind-mounts the host resolver configuration read-only when --net is enabled.
func setupContainerDNS(mergedDir string) {
	var srcPath string
	for _, candidate := range []string{"/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			srcPath = candidate
			break
		}
	}
	if srcPath == "" {
		return
	}
	etcDir := filepath.Join(mergedDir, "etc")
	_ = os.MkdirAll(etcDir, 0755)
	dstPath := filepath.Join(etcDir, "resolv.conf")
	if linfo, err := os.Lstat(dstPath); err == nil && linfo.Mode()&os.ModeSymlink != 0 {
		_ = os.Remove(dstPath)
	}
	if _, err := os.Stat(dstPath); os.IsNotExist(err) {
		_ = os.WriteFile(dstPath, nil, 0644)
	}
	_ = syscall.Mount(srcPath, dstPath, "", syscall.MS_BIND|syscall.MS_RDONLY|syscall.MS_NOSUID|syscall.MS_NODEV|syscall.MS_NOEXEC, "")
}
