# Silo vs. KVM/QEMU Bare-Metal Benchmark Report

- **Run ID:** `kvm-20261219T171247Z-57c220e-bdcdc2`
- **Timestamp (UTC):** `2026-12-19T17:12:47Z`
- **Commit:** `57c220ed3054a3bdeb7ef1e436d8ad22b0a110f1` (dirty: `false`)
- **Binary SHA-256:** `7b908c8e94f144ea92d58f4632174985e5e44581c8dcf69689de937fdfd06c7a` (`9728160` bytes, `static`)
- **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=6234473ba19ec0761edf11670c3e38274043e034, vcs.time=2026-12-19T16:54:17Z, vcs.modified=false`
- **Go:** `/home/codegrey/work/silo/silo: go1.27.5-X:nodwarf5`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22 GiB` RAM, KSM=`0`
- **QEMU:** `QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`
- **Schedule:** seed `20261219`, `5` warmups, `100` interleaved attempts per workload
- **Parity limits:** `64 MiB`, Silo `50` PIDs / `1` CPU (`100000 100000`), QEMU `-smp 1 -m 64M -nic none`, isolated netns

## 1. Disk / Artifact Footprint & Verified Guest Metadata

| Runtime | Binary | Guest Artifact | Total | Alpine Release |
| :--- | ---: | ---: | ---: | :--- |
| `silo` | `9.28 MiB` | `Alpine rootfs (~10 MiB)` | `~19.3 MiB` | `3.21.3` |
| `qemu-kvm` | `26.37 MiB` | `vmlinuz-virt (11.20 MiB) + initrd (0.90 MiB)` | `~38.5 MiB` | `3.21.3` |

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `true` | `true` |

## 2. Cached Exec Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Group | Workload | Metric | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0.00% | 2007.095 | 2017.947 | 2016.177 | 2033.610 | null (n<1000) | 2084.554 | 9.556 |
| `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0.00% | 2036.686 | 2049.861 | 2047.872 | 2064.276 | null (n<1000) | 2111.816 | 9.911 |
| `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 98 | 2 | 0 | 2.00% | 1078.581 | 1092.464 | 1091.524 | 1098.764 | null (n<1000) | 1126.713 | 5.791 |
| `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 98 | 2 | 0 | 2.00% | 1107.260 | 1117.037 | 1116.182 | 1125.096 | null (n<1000) | 1149.256 | 6.256 |
| `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0.00% | 40.327 | 43.873 | 43.492 | 48.576 | null (n<1000) | 50.135 | 2.262 |
| `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0.00% | 47.943 | 51.598 | 51.218 | 56.421 | null (n<1000) | 57.670 | 2.261 |

## 3. Single Active Instance Memory (Deduplicated PID Tree, Verified Ready & Live)

| Runtime | Trial | Verified Live | State Reg (ms) | Workload Ready (ms) | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `MemAvailable` Drop (MiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `silo_alpine` | 1 | `true` | 72.920 | 95.921 | 8.96 | 8.94 | 332.0 | 0.11 |
| `qemu_kvm_q35` | 1 | `true` | null | 1121.772 | 112.35 | 96.67 | null | 83.33 |
| `qemu_kvm_microvm` | 1 | `true` | null | 2118.616 | 111.23 | 95.63 | null | 89.51 |
| `silo_alpine` | 2 | `true` | 72.077 | 94.682 | 8.94 | 8.93 | 328.0 | 2.03 |
| `qemu_kvm_q35` | 2 | `true` | null | 1131.982 | 112.32 | 96.65 | null | 86.85 |
| `qemu_kvm_microvm` | 2 | `true` | null | 2047.686 | 111.38 | 95.80 | null | 84.75 |
| `silo_alpine` | 3 | `true` | 43.992 | 66.881 | 9.03 | 9.02 | 412.0 | 0.64 |
| `qemu_kvm_q35` | 3 | `true` | null | 1132.548 | 112.18 | 96.45 | null | 89.54 |
| `qemu_kvm_microvm` | 3 | `true` | null | 2045.412 | 111.27 | 95.76 | null | 81.64 |

## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)

| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | State Reg (ms) | All Ready (ms) | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) | `MemAvailable` Drop (MiB) |
| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: | ---: |
| 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 4059.015 | 0.25 | 54.702 | 67.943 | `true` | 9.08 | 9.07 | 0.36 | 0.12 |
| 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 5130.587 | 0.19 | null | 1107.961 | `true` | 112.16 | 96.51 | null | 92.99 |
| 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 6129.434 | 0.16 | null | 2121.803 | `true` | 111.38 | 95.76 | null | 98.70 |
| 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 4063.897 | 0.25 | 55.770 | 68.879 | `true` | 9.09 | 9.07 | 0.47 | 2.28 |
| 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 5146.025 | 0.19 | null | 1138.217 | `true` | 112.20 | 96.58 | null | 96.46 |
| 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 6063.325 | 0.16 | null | 2053.018 | `true` | 111.27 | 95.74 | null | 82.50 |
| 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 4059.796 | 0.25 | 54.677 | 67.633 | `true` | 9.00 | 8.98 | 0.45 | 0.04 |
| 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 5134.464 | 0.19 | null | 1115.235 | `true` | 112.21 | 96.54 | null | 101.00 |
| 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 6067.204 | 0.16 | null | 2054.748 | `true` | 111.13 | 95.66 | null | 94.78 |
| 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 4142.188 | 1.21 | 144.276 | 166.206 | `true` | 45.58 | 15.41 | 2.10 | 5.29 |
| 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 5998.280 | 0.83 | null | 1989.859 | `true` | 561.64 | 461.81 | null | 468.41 |
| 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 7249.517 | 0.69 | null | 3241.665 | `true` | 556.89 | 456.96 | null | 467.95 |
| 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 4145.993 | 1.21 | 129.467 | 151.501 | `true` | 44.84 | 14.61 | 1.95 | 11.49 |
| 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 5916.434 | 0.85 | null | 1906.628 | `true` | 561.41 | 461.82 | null | 455.81 |
| 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 7212.037 | 0.69 | null | 3182.449 | `true` | 556.61 | 457.14 | null | 418.50 |
| 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 4146.325 | 1.21 | 149.956 | 172.114 | `true` | 45.52 | 15.24 | 2.26 | 7.30 |
| 5 | `qemu_kvm_q35` | 3 | 5 | 4 | 1 | 12936.956 | 0.31 | null | null | `false` | 0.00 | 0.00 | null | 11.17 |
| 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 7255.594 | 0.69 | null | 3206.173 | `true` | 556.68 | 457.07 | null | 439.96 |
| 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 4284.236 | 2.33 | 286.512 | 319.535 | `true` | 90.42 | 22.31 | 3.58 | 13.70 |
| 10 | `qemu_kvm_q35` | 1 | 10 | 9 | 1 | 16313.676 | 0.55 | null | null | `false` | 0.00 | 0.00 | null | -25.26 |
| 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 10497.017 | 0.95 | null | 6428.698 | `true` | 1113.85 | 903.13 | null | 856.86 |
| 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 4281.684 | 2.34 | 276.748 | 310.168 | `true` | 90.80 | 22.73 | 2.96 | 8.78 |
| 10 | `qemu_kvm_q35` | 2 | 10 | 9 | 1 | 16115.221 | 0.56 | null | null | `false` | 0.00 | 0.00 | null | 5.12 |
| 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 10430.379 | 0.96 | null | 6368.718 | `true` | 1113.09 | 903.24 | null | 847.81 |
| 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 4331.952 | 2.31 | 306.572 | 339.530 | `true` | 90.79 | 22.72 | 1.71 | 9.35 |
| 10 | `qemu_kvm_q35` | 3 | 10 | 8 | 2 | 16130.627 | 0.50 | null | null | `false` | 0.00 | 0.00 | null | 9.98 |
| 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 10428.267 | 0.96 | null | 6401.395 | `true` | 1112.89 | 903.24 | null | 855.04 |

## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)

```json
{"before_recovery":{"tracked_pids":[],"cgroups":[],"silo_state_files":[],"silo_instance_dirs":[]},"after_recovery":{"tracked_pids":[],"cgroups":[],"silo_state_files":[],"silo_instance_dirs":[]}}
```

## 6. Methodology, Fairness & Structural Differences

- **Direct argv execution (bugfix vs v1):** QEMU arguments are passed via Bash arrays, preserving  as a single argv element.
- **Hardware virtualization parity:** QEMU runs with `-enable-kvm -cpu host -nodefaults -no-user-config -nic none -no-reboot` and direct kernel+initramfs boot (no BIOS/GRUB/disk/DHCP/cloud-init delay).
- **Security boundary difference:** KVM/QEMU enforces hardware virtualization with a separate guest Linux kernel (stronger against kernel exploits). Silo shares the host kernel via namespaces, OverlayFS, cgroups v2, dropped capabilities, `no_new_privs`, and seccomp-bpf.
- **Cached vs cold provisioning:** Cached exec trials verify the pre-cached Alpine rootfs/kernel; optional `KVM_RUN_COLD=1` measures cold Silo image pull in a fresh isolated `HOME`.
- **Strict validation:** Every trial requires emitting `BENCH_READY` and exiting `0`; failure stderr is preserved inside `attempts.csv`. Memory is sampled only after verifying readiness and liveness.
- **Statistical transparency:** `CLOCK_MONOTONIC` timing, R7 interpolation, `P99` reported as `null (n<1000)` when valid samples < 1000, and no missing entries hidden with dashes.
- **Re-generate offline:** `./scripts/bench_kvm.sh --regen docs/benchmarks/m02-fedora-baremetal/runs/kvm-20261219T171247Z-57c220e-bdcdc2`.
