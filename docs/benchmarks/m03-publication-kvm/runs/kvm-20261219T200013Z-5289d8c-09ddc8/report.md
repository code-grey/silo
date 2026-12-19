# Silo KVM Benchmark Report (Publication Harness)

- **Run ID:** `kvm-20261219T200013Z-5289d8c-09ddc8`
- **Methodology Validation:** **`FAIL`**
- **Timestamp (UTC):** `2026-12-19T20:00:13Z`
- **Harness Git Revision:** `5289d8c07c94a2f24d3fb7330e267be62f11a607` (dirty: `False`)
- **Embedded Binary Revision:** `5289d8c07c94a2f24d3fb7330e267be62f11a607` (vcs.modified: `False`)
- **Binary SHA-256:** `82e4c79e8932f8be768dd8b648f56ceb899eb3fd04235a86835f5308d032ecb1` (`9728160` bytes, `static`)
- **Compiler:** `go1.27.5-X:nodwarf5` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=5289d8c07c94a2f24d3fb7330e267be62f11a607, vcs.time=2026-12-19T19:44:30Z, vcs.modified=false`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** `64` MiB (`67108864` B), `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

## 1. Methodology Validation (PASS / FAIL)

| Check | Status | Detail |
| :--- | :--- | :--- |
| `clean_committed_build` | **PASS** | harness_dirty=False, embedded_vcs_modified=False |
| `binary_hash_verified` | **PASS** | matches expected SHA-256 |
| `alpine_identity_parity` | **PASS** | QEMU initramfs built directly from Silo's cached Alpine BusyBox & loader |
| `effective_limits_verified` | **PASS** | silo=True |
| `warmups_all_passed` | **PASS** | warmup_attempts=45, warmup_failures=0 |
| `equal_principal_sample_counts` | **PASS** | counts_per_session_workload=[100] |
| `no_invalid_attempt_status` | **PASS** | invalid_statuses=0 |
| `memory_overlap_integrity` | **FAIL** | memory_samples=270, invalid_overlap=13 |
| `zero_leftovers_after_recovery` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`qemu_kvm_microvm`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`qemu_kvm_q35`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`silo`, transport=`cli`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

- **QEMU artifacts:** kernel=`/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt` (sha256=`65d640f2b04cfe36a714240a966071596b19fa60a0a9652ec76ab3a67993a823`, `11744256` B), initrd_fast_sha256=`61eae0e237ddeb15868a7dd66be866a9d2bd6928387e9574ee4979b88cbcdf33`, initrd_sleep_sha256=`None`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, ksm=`0`
- **QEMU q35 argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "q35,accel=kvm", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-serial", "stdio", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init"]`
- **QEMU microvm argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-serial", "stdio", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init reboot=t"]`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1991.006 | 2005.555 | 2004.175 | 2013.806 | null (n<1000) | 2072.593 | 10.233 |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2018.992 | 2035.605 | 2034.389 | 2043.438 | null (n<1000) | 2101.879 | 10.860 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1062.991 | 1079.159 | 1076.846 | 1091.178 | null (n<1000) | 1165.616 | 13.672 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1083.688 | 1109.335 | 1107.727 | 1121.298 | null (n<1000) | 1193.005 | 13.861 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 29.619 | 34.520 | 33.692 | 40.425 | null (n<1000) | 56.138 | 3.650 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 35.537 | 39.691 | 38.661 | 45.410 | null (n<1000) | 61.006 | 3.815 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1993.296 | 2004.151 | 2003.557 | 2014.681 | null (n<1000) | 2033.700 | 6.709 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2020.977 | 2034.489 | 2033.769 | 2049.111 | null (n<1000) | 2062.818 | 7.771 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1067.937 | 1077.829 | 1076.042 | 1087.005 | null (n<1000) | 1126.881 | 7.756 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1094.127 | 1107.856 | 1106.805 | 1116.643 | null (n<1000) | 1155.076 | 7.908 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 30.706 | 35.092 | 33.822 | 42.591 | null (n<1000) | 63.286 | 5.084 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 35.447 | 40.265 | 39.126 | 49.338 | null (n<1000) | 69.643 | 5.185 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.616 | 2006.154 | 2004.469 | 2016.615 | null (n<1000) | 2076.121 | 9.471 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2021.582 | 2036.314 | 2034.736 | 2048.610 | null (n<1000) | 2108.122 | 10.245 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1064.584 | 1076.474 | 1076.091 | 1086.409 | null (n<1000) | 1119.247 | 6.530 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 99 | 1 | 0 | 0 | 1.00% | 0.00% | 1088.259 | 1106.646 | 1106.121 | 1117.733 | null (n<1000) | 1151.889 | 8.066 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 28.185 | 34.638 | 33.724 | 40.057 | null (n<1000) | 53.369 | 4.210 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 32.938 | 39.875 | 39.099 | 45.455 | null (n<1000) | 59.990 | 4.414 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1991.006 | 2005.287 | 2004.073 | 2016.457 | null (n<1000) | 2076.121 | 8.943 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 2018.992 | 2035.469 | 2034.405 | 2049.002 | null (n<1000) | 2108.122 | 9.714 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 300 | 297 | 3 | 0 | 0 | 1.00% | 0.00% | 1062.991 | 1077.821 | 1076.504 | 1087.204 | null (n<1000) | 1165.616 | 9.855 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 300 | 297 | 3 | 0 | 0 | 1.00% | 0.00% | 1083.688 | 1107.945 | 1106.807 | 1118.208 | null (n<1000) | 1193.005 | 10.347 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 28.185 | 34.750 | 33.724 | 42.119 | null (n<1000) | 63.286 | 4.347 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 32.938 | 39.944 | 38.917 | 47.441 | null (n<1000) | 69.643 | 4.498 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 1 | `silo_alpine` | 10 | `true` | 9.17 | 9.15 | 948.0 | 1.54 | verified |
| `1` | 1 | `silo_alpine` | 3 | `true` | 9.06 | 9.04 | 600.0 | 0.80 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.59 | 456.98 | null | 452.14 | verified |
| `1` | 10 | `qemu_kvm_q35` | 6 | `true` | 1122.76 | 912.38 | null | 834.29 | verified |
| `1` | 5 | `silo_alpine` | 5 | `true` | 45.45 | 15.39 | 2592.0 | 14.11 | verified |
| `1` | 1 | `qemu_kvm_q35` | 8 | `true` | 112.46 | 96.81 | null | 99.49 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.29 | 95.76 | null | 87.69 | verified |
| `1` | 1 | `silo_alpine` | 8 | `true` | 9.18 | 9.16 | 560.0 | 2.86 | verified |
| `1` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.38 | 461.49 | null | 469.42 | verified |
| `1` | 10 | `qemu_kvm_q35` | 2 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `1` | 10 | `silo_alpine` | 9 | `true` | 91.22 | 22.87 | 2928.0 | 13.57 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.11 | 903.18 | null | 872.21 | verified |
| `1` | 10 | `qemu_kvm_q35` | 3 | `false` | null | null | null | null | ready_count=8!=expected=10 |
| `1` | 5 | `qemu_kvm_q35` | 7 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `1` | 10 | `silo_alpine` | 4 | `true` | 91.24 | 22.85 | 3224.0 | 17.02 | verified |
| `1` | 5 | `qemu_kvm_q35` | 10 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.16 | 95.67 | null | 86.50 | verified |
| `1` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.08 | 96.43 | null | 94.39 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 6 | `true` | 556.61 | 457.05 | null | 423.35 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 8 | `true` | 556.37 | 456.93 | null | 417.15 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 2 | `true` | 555.38 | 456.93 | null | 406.95 | verified |
| `1` | 10 | `qemu_kvm_q35` | 5 | `true` | 1123.70 | 912.53 | null | 931.28 | verified |
| `1` | 10 | `silo_alpine` | 5 | `true` | 91.68 | 23.38 | 2924.0 | 12.16 | verified |
| `1` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.21 | 96.55 | null | 71.89 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.17 | 903.33 | null | 869.62 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1112.97 | 903.21 | null | 864.32 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.13 | 903.20 | null | 899.88 | verified |
| `1` | 5 | `silo_alpine` | 4 | `true` | 45.46 | 15.13 | 2932.0 | 6.19 | verified |
| `1` | 5 | `silo_alpine` | 9 | `true` | 45.45 | 15.18 | 2072.0 | -0.14 | verified |
| `1` | 1 | `silo_alpine` | 4 | `true` | 9.10 | 9.08 | 572.0 | 0.07 | verified |
| `1` | 5 | `qemu_kvm_q35` | 3 | `true` | 561.50 | 461.66 | null | 431.36 | verified |
| `1` | 5 | `qemu_kvm_q35` | 9 | `true` | 561.62 | 461.63 | null | 432.94 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.22 | 95.68 | null | 75.96 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.03 | 903.28 | null | 890.68 | verified |
| `1` | 1 | `silo_alpine` | 7 | `true` | 9.01 | 9.00 | 748.0 | 0.69 | verified |
| `1` | 10 | `qemu_kvm_q35` | 7 | `true` | 1122.86 | 912.44 | null | 906.21 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1113.63 | 903.15 | null | 892.58 | verified |
| `1` | 5 | `qemu_kvm_q35` | 1 | `true` | 561.35 | 461.22 | null | 435.70 | verified |
| `1` | 5 | `qemu_kvm_q35` | 6 | `true` | 561.07 | 461.14 | null | 435.95 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.90 | 457.17 | null | 410.77 | verified |
| `1` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.26 | 96.63 | null | 97.23 | verified |
| `1` | 1 | `silo_alpine` | 9 | `true` | 9.09 | 9.07 | 828.0 | 0.96 | verified |
| `1` | 5 | `qemu_kvm_q35` | 8 | `true` | 560.48 | 461.19 | null | 447.23 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.61 | 456.96 | null | 441.12 | verified |
| `1` | 5 | `silo_alpine` | 6 | `true` | 45.54 | 15.21 | 2556.0 | 7.85 | verified |
| `1` | 10 | `silo_alpine` | 6 | `true` | 91.57 | 23.14 | 3132.0 | 13.22 | verified |
| `1` | 5 | `silo_alpine` | 2 | `true` | 45.81 | 15.35 | 2560.0 | 4.31 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.36 | 95.67 | null | 81.56 | verified |
| `1` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.38 | 96.67 | null | 89.13 | verified |
| `1` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.05 | 96.41 | null | 83.88 | verified |
| `1` | 5 | `silo_alpine` | 8 | `true` | 45.46 | 15.04 | 2924.0 | 3.19 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1112.83 | 903.16 | null | 884.01 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.19 | 95.73 | null | 92.37 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.46 | 95.76 | null | 82.29 | verified |
| `1` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.12 | 96.37 | null | 75.04 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.19 | 95.58 | null | 91.30 | verified |
| `1` | 1 | `silo_alpine` | 6 | `true` | 9.05 | 9.03 | 256.0 | 0.52 | verified |
| `1` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.33 | 96.64 | null | 81.39 | verified |
| `1` | 5 | `qemu_kvm_q35` | 5 | `true` | 560.94 | 461.04 | null | 449.46 | verified |
| `1` | 10 | `qemu_kvm_q35` | 1 | `true` | 1122.76 | 912.13 | null | 879.75 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.48 | 456.86 | null | 421.40 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.37 | 95.77 | null | 69.45 | verified |
| `1` | 10 | `silo_alpine` | 10 | `true` | 91.48 | 23.02 | 4532.0 | 22.36 | verified |
| `1` | 5 | `silo_alpine` | 7 | `true` | 45.70 | 15.52 | 2788.0 | 0.25 | verified |
| `1` | 1 | `silo_alpine` | 1 | `true` | 9.09 | 9.08 | 632.0 | 0.10 | verified |
| `1` | 10 | `silo_alpine` | 8 | `true` | 91.89 | 23.55 | 2520.0 | 5.54 | verified |
| `1` | 10 | `qemu_kvm_q35` | 10 | `true` | 1122.55 | 912.11 | null | 892.30 | verified |
| `1` | 10 | `qemu_kvm_q35` | 4 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `1` | 10 | `silo_alpine` | 7 | `true` | 91.47 | 23.00 | 3284.0 | 30.95 | verified |
| `1` | 1 | `silo_alpine` | 2 | `true` | 9.14 | 9.12 | 832.0 | 2.02 | verified |
| `1` | 10 | `silo_alpine` | 3 | `true` | 91.28 | 22.70 | 2332.0 | 8.07 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.60 | 457.01 | null | 417.18 | verified |
| `1` | 10 | `silo_alpine` | 1 | `true` | 91.28 | 22.91 | 2728.0 | 1.75 | verified |
| `1` | 10 | `silo_alpine` | 2 | `true` | 91.98 | 23.38 | 3356.0 | 1.84 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.76 | 903.28 | null | 838.23 | verified |
| `1` | 1 | `silo_alpine` | 5 | `true` | 9.12 | 9.10 | 600.0 | 1.53 | verified |
| `1` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.20 | 96.58 | null | 87.62 | verified |
| `1` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.44 | 96.62 | null | 84.20 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.18 | 457.00 | null | 425.04 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.25 | 95.70 | null | 60.46 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1112.33 | 903.19 | null | 888.30 | verified |
| `1` | 5 | `silo_alpine` | 1 | `true` | 45.40 | 15.11 | 3092.0 | 5.93 | verified |
| `1` | 5 | `silo_alpine` | 3 | `true` | 45.04 | 14.71 | 2184.0 | -1.50 | verified |
| `1` | 10 | `qemu_kvm_q35` | 8 | `true` | 1123.16 | 912.15 | null | 919.25 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 10 | `true` | 556.66 | 456.90 | null | 413.39 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.40 | 95.89 | null | 63.24 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.76 | 903.23 | null | 903.57 | verified |
| `1` | 10 | `qemu_kvm_q35` | 9 | `true` | 1123.37 | 911.76 | null | 922.22 | verified |
| `1` | 5 | `silo_alpine` | 10 | `true` | 45.65 | 15.35 | 1812.0 | 11.75 | verified |
| `1` | 5 | `qemu_kvm_q35` | 2 | `false` | null | null | null | null | ready_count=3!=expected=5 |
| `2` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1112.90 | 903.18 | null | 877.79 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1112.84 | 903.31 | null | 890.89 | verified |
| `2` | 10 | `silo_alpine` | 7 | `true` | 92.09 | 23.82 | 3344.0 | 9.09 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.75 | 903.23 | null | 863.50 | verified |
| `2` | 10 | `qemu_kvm_q35` | 4 | `true` | 1122.06 | 911.61 | null | 844.94 | verified |
| `2` | 10 | `silo_alpine` | 8 | `true` | 91.52 | 23.51 | 2892.0 | 18.81 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.26 | 95.66 | null | 87.58 | verified |
| `2` | 1 | `silo_alpine` | 6 | `true` | 8.94 | 8.93 | 916.0 | 0.53 | verified |
| `2` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.35 | 461.69 | null | 447.34 | verified |
| `2` | 5 | `qemu_kvm_q35` | 10 | `true` | 561.59 | 461.57 | null | 423.75 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.47 | 456.89 | null | 427.50 | verified |
| `2` | 1 | `silo_alpine` | 10 | `true` | 9.10 | 9.08 | 684.0 | 0.93 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 6 | `true` | 556.48 | 456.90 | null | 431.45 | verified |
| `2` | 10 | `qemu_kvm_q35` | 2 | `true` | 1122.18 | 912.35 | null | 875.45 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.21 | 95.62 | null | 86.66 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.28 | 903.29 | null | 908.16 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1112.75 | 903.21 | null | 882.55 | verified |
| `2` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.23 | 96.59 | null | 91.32 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.48 | 456.79 | null | 445.23 | verified |
| `2` | 10 | `qemu_kvm_q35` | 10 | `true` | 1121.48 | 912.28 | null | 918.83 | verified |
| `2` | 1 | `silo_alpine` | 7 | `true` | 9.07 | 9.05 | 584.0 | 0.09 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.10 | 903.17 | null | 857.96 | verified |
| `2` | 10 | `silo_alpine` | 2 | `true` | 91.01 | 22.64 | 3400.0 | 24.64 | verified |
| `2` | 10 | `qemu_kvm_q35` | 7 | `true` | 1123.19 | 912.18 | null | 875.53 | verified |
| `2` | 5 | `qemu_kvm_q35` | 7 | `true` | 561.93 | 461.64 | null | 458.89 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.16 | 95.71 | null | 92.89 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.30 | 95.75 | null | 82.07 | verified |
| `2` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.56 | 96.88 | null | 100.78 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.02 | 95.64 | null | 86.16 | verified |
| `2` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.11 | 96.39 | null | 93.67 | verified |
| `2` | 1 | `silo_alpine` | 2 | `true` | 9.17 | 9.16 | 792.0 | 0.78 | verified |
| `2` | 1 | `silo_alpine` | 4 | `true` | 9.05 | 9.03 | 600.0 | 0.07 | verified |
| `2` | 10 | `qemu_kvm_q35` | 3 | `true` | 1123.10 | 912.43 | null | 871.99 | verified |
| `2` | 5 | `silo_alpine` | 1 | `true` | 45.58 | 15.12 | 2840.0 | 13.02 | verified |
| `2` | 1 | `qemu_kvm_q35` | 8 | `true` | 112.27 | 96.69 | null | 95.70 | verified |
| `2` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.46 | 96.87 | null | 46.52 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 3 | `true` | 555.95 | 456.84 | null | 421.32 | verified |
| `2` | 5 | `qemu_kvm_q35` | 5 | `true` | 562.00 | 461.58 | null | 449.41 | verified |
| `2` | 10 | `qemu_kvm_q35` | 8 | `true` | 1122.50 | 912.02 | null | 906.58 | verified |
| `2` | 10 | `qemu_kvm_q35` | 1 | `true` | 1123.66 | 912.16 | null | 924.36 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 2 | `true` | 556.83 | 457.08 | null | 436.48 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.42 | 95.82 | null | 79.73 | verified |
| `2` | 1 | `silo_alpine` | 8 | `true` | 9.14 | 9.13 | 324.0 | 1.31 | verified |
| `2` | 5 | `qemu_kvm_q35` | 3 | `true` | 562.02 | 461.74 | null | 448.92 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.50 | 457.05 | null | 399.59 | verified |
| `2` | 5 | `qemu_kvm_q35` | 6 | `true` | 561.23 | 461.56 | null | 428.38 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.32 | 95.73 | null | 88.87 | verified |
| `2` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.08 | 96.51 | null | 79.67 | verified |
| `2` | 5 | `silo_alpine` | 5 | `true` | 45.36 | 15.09 | 2388.0 | 4.57 | verified |
| `2` | 5 | `silo_alpine` | 3 | `true` | 45.59 | 15.31 | 2880.0 | 0.11 | verified |
| `2` | 5 | `qemu_kvm_q35` | 9 | `true` | 561.36 | 461.72 | null | 439.48 | verified |
| `2` | 5 | `qemu_kvm_q35` | 8 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `2` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1113.23 | 903.31 | null | 909.59 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.72 | 457.10 | null | 449.99 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.30 | 95.76 | null | 75.94 | verified |
| `2` | 5 | `silo_alpine` | 6 | `true` | 45.28 | 15.10 | 2984.0 | 5.53 | verified |
| `2` | 5 | `silo_alpine` | 7 | `true` | 45.00 | 14.72 | 3152.0 | 5.81 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.55 | 457.02 | null | 419.29 | verified |
| `2` | 10 | `silo_alpine` | 9 | `true` | 91.52 | 23.03 | 2364.0 | 11.14 | verified |
| `2` | 10 | `silo_alpine` | 3 | `true` | 91.05 | 22.49 | 3936.0 | -17.57 | verified |
| `2` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.23 | 96.70 | null | 77.40 | verified |
| `2` | 10 | `silo_alpine` | 6 | `true` | 91.23 | 22.77 | 3200.0 | 11.70 | verified |
| `2` | 10 | `qemu_kvm_q35` | 5 | `true` | 1122.35 | 911.67 | null | 866.96 | verified |
| `2` | 5 | `silo_alpine` | 4 | `true` | 44.90 | 14.67 | 2256.0 | 5.05 | verified |
| `2` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.06 | 96.31 | null | 87.84 | verified |
| `2` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.32 | 96.75 | null | 80.79 | verified |
| `2` | 10 | `qemu_kvm_q35` | 6 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `2` | 5 | `qemu_kvm_microvm` | 8 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `2` | 10 | `qemu_kvm_q35` | 9 | `true` | 1122.88 | 912.14 | null | 914.96 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1112.59 | 903.24 | null | 874.24 | verified |
| `2` | 1 | `silo_alpine` | 1 | `true` | 9.16 | 9.14 | 848.0 | 1.84 | verified |
| `2` | 1 | `silo_alpine` | 5 | `true` | 9.12 | 9.11 | 672.0 | 1.26 | verified |
| `2` | 5 | `silo_alpine` | 8 | `true` | 45.43 | 15.16 | 2992.0 | 7.14 | verified |
| `2` | 10 | `silo_alpine` | 4 | `true` | 91.52 | 23.04 | 3156.0 | 8.89 | verified |
| `2` | 10 | `silo_alpine` | 5 | `true` | 91.40 | 23.04 | 2876.0 | 1.60 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 10 | `true` | 556.20 | 456.97 | null | 417.79 | verified |
| `2` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.16 | 96.65 | null | 96.40 | verified |
| `2` | 5 | `qemu_kvm_q35` | 1 | `true` | 560.70 | 461.48 | null | 429.62 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1112.86 | 903.12 | null | 879.95 | verified |
| `2` | 10 | `silo_alpine` | 10 | `true` | 91.15 | 22.61 | 3228.0 | 17.70 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.08 | 903.29 | null | 869.15 | verified |
| `2` | 1 | `silo_alpine` | 9 | `true` | 9.12 | 9.11 | 1100.0 | 3.42 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.16 | 95.64 | null | 83.08 | verified |
| `2` | 5 | `qemu_kvm_q35` | 2 | `true` | 560.79 | 461.49 | null | 404.65 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.38 | 95.76 | null | 87.85 | verified |
| `2` | 5 | `silo_alpine` | 2 | `true` | 45.37 | 15.19 | 1616.0 | 4.42 | verified |
| `2` | 5 | `silo_alpine` | 10 | `true` | 45.00 | 14.54 | 1916.0 | 0.93 | verified |
| `2` | 5 | `silo_alpine` | 9 | `true` | 45.24 | 14.97 | 2192.0 | 2.64 | verified |
| `2` | 1 | `silo_alpine` | 3 | `true` | 9.13 | 9.11 | 832.0 | 0.00 | verified |
| `2` | 10 | `silo_alpine` | 1 | `true` | 91.52 | 22.91 | 2816.0 | 4.71 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.76 | 457.10 | null | 422.32 | verified |
| `3` | 5 | `qemu_kvm_q35` | 7 | `true` | 561.44 | 461.49 | null | 423.92 | verified |
| `3` | 5 | `qemu_kvm_q35` | 1 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 1 | `silo_alpine` | 2 | `true` | 9.00 | 8.98 | 684.0 | 3.55 | verified |
| `3` | 5 | `silo_alpine` | 6 | `true` | 45.40 | 15.38 | 3036.0 | 11.99 | verified |
| `3` | 5 | `silo_alpine` | 10 | `true` | 45.44 | 15.09 | 3272.0 | 4.75 | verified |
| `3` | 1 | `silo_alpine` | 8 | `true` | 9.09 | 9.07 | 1292.0 | 0.00 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.40 | 95.63 | null | 85.73 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.36 | 456.97 | null | 461.07 | verified |
| `3` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.28 | 96.66 | null | 80.25 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.18 | 903.25 | null | 851.12 | verified |
| `3` | 10 | `qemu_kvm_q35` | 9 | `true` | 1122.46 | 911.69 | null | 900.79 | verified |
| `3` | 5 | `qemu_kvm_q35` | 10 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 1 | `silo_alpine` | 4 | `true` | 9.00 | 8.98 | 944.0 | 3.79 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.45 | 903.28 | null | 889.17 | verified |
| `3` | 10 | `silo_alpine` | 5 | `true` | 90.79 | 22.29 | 2124.0 | 5.08 | verified |
| `3` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.31 | 96.73 | null | 87.44 | verified |
| `3` | 10 | `silo_alpine` | 6 | `true` | 90.79 | 22.53 | 2456.0 | 3.36 | verified |
| `3` | 10 | `qemu_kvm_q35` | 10 | `true` | 1122.78 | 912.13 | null | 858.24 | verified |
| `3` | 10 | `qemu_kvm_q35` | 1 | `true` | 1123.35 | 911.65 | null | 928.94 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1112.97 | 903.17 | null | 878.54 | verified |
| `3` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.44 | 96.62 | null | 86.75 | verified |
| `3` | 5 | `qemu_kvm_q35` | 5 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 10 | `silo_alpine` | 1 | `true` | 91.74 | 23.24 | 3136.0 | 19.95 | verified |
| `3` | 10 | `qemu_kvm_q35` | 6 | `true` | 1122.63 | 912.31 | null | 899.08 | verified |
| `3` | 5 | `silo_alpine` | 1 | `true` | 45.28 | 14.92 | 2080.0 | 11.09 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 10 | `true` | 555.96 | 456.92 | null | 405.77 | verified |
| `3` | 10 | `qemu_kvm_q35` | 2 | `true` | 1122.05 | 911.96 | null | 900.73 | verified |
| `3` | 5 | `silo_alpine` | 4 | `true` | 45.26 | 14.94 | 2136.0 | 10.23 | verified |
| `3` | 10 | `silo_alpine` | 7 | `true` | 90.08 | 21.89 | 2804.0 | 6.27 | verified |
| `3` | 5 | `silo_alpine` | 3 | `true` | 45.39 | 15.21 | 3316.0 | 0.34 | verified |
| `3` | 1 | `qemu_kvm_q35` | 8 | `true` | 112.24 | 96.59 | null | 81.50 | verified |
| `3` | 1 | `silo_alpine` | 7 | `true` | 9.03 | 9.02 | 740.0 | 0.70 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.39 | 903.36 | null | 853.10 | verified |
| `3` | 1 | `silo_alpine` | 3 | `true` | 9.04 | 9.02 | 1004.0 | 1.86 | verified |
| `3` | 1 | `silo_alpine` | 6 | `true` | 8.96 | 8.95 | 1068.0 | 0.67 | verified |
| `3` | 1 | `silo_alpine` | 9 | `true` | 8.98 | 8.96 | 820.0 | 0.01 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 8 | `true` | 556.54 | 457.01 | null | 408.55 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.11 | 903.22 | null | 853.90 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.14 | 903.35 | null | 883.10 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.70 | 457.04 | null | 420.25 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.70 | 457.06 | null | 401.17 | verified |
| `3` | 10 | `silo_alpine` | 9 | `true` | 91.28 | 22.94 | 3876.0 | 20.27 | verified |
| `3` | 10 | `silo_alpine` | 3 | `true` | 91.61 | 23.04 | 3884.0 | 3.63 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.88 | 457.07 | null | 423.67 | verified |
| `3` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.26 | 96.72 | null | 79.33 | verified |
| `3` | 1 | `silo_alpine` | 5 | `true` | 9.19 | 9.17 | 248.0 | 2.16 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1112.77 | 903.23 | null | 869.29 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1113.30 | 903.37 | null | 902.59 | verified |
| `3` | 10 | `silo_alpine` | 10 | `true` | 91.64 | 22.97 | 2544.0 | 10.38 | verified |
| `3` | 5 | `qemu_kvm_q35` | 9 | `true` | 561.23 | 461.12 | null | 430.94 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.30 | 95.76 | null | 73.87 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.26 | 95.59 | null | 81.71 | verified |
| `3` | 10 | `silo_alpine` | 2 | `true` | 91.53 | 23.20 | 3336.0 | 14.00 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.33 | 95.59 | null | 81.68 | verified |
| `3` | 10 | `qemu_kvm_q35` | 5 | `true` | 1122.17 | 911.59 | null | 864.20 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.34 | 95.60 | null | 85.46 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.04 | 903.23 | null | 864.82 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.31 | 95.64 | null | 73.07 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.72 | 457.12 | null | 445.54 | verified |
| `3` | 5 | `silo_alpine` | 2 | `true` | 44.87 | 14.69 | 1660.0 | 9.46 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 2 | `true` | 556.59 | 457.01 | null | 415.39 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 6 | `true` | 556.24 | 456.97 | null | 398.86 | verified |
| `3` | 5 | `qemu_kvm_q35` | 3 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 5 | `silo_alpine` | 5 | `true` | 45.28 | 15.07 | 3764.0 | 15.14 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.40 | 95.75 | null | 83.83 | verified |
| `3` | 10 | `silo_alpine` | 8 | `true` | 91.32 | 23.29 | 3184.0 | 9.16 | verified |
| `3` | 10 | `qemu_kvm_q35` | 4 | `true` | 1122.30 | 911.94 | null | 875.97 | verified |
| `3` | 1 | `silo_alpine` | 10 | `true` | 9.07 | 9.06 | 632.0 | 0.07 | verified |
| `3` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.02 | 96.64 | null | 84.82 | verified |
| `3` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.29 | 96.65 | null | 62.05 | verified |
| `3` | 10 | `silo_alpine` | 4 | `true` | 91.28 | 22.95 | 2888.0 | 11.30 | verified |
| `3` | 5 | `qemu_kvm_q35` | 6 | `true` | 560.90 | 461.01 | null | 410.22 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.32 | 95.76 | null | 60.98 | verified |
| `3` | 10 | `qemu_kvm_q35` | 7 | `true` | 1122.93 | 911.98 | null | 853.11 | verified |
| `3` | 5 | `silo_alpine` | 7 | `true` | 45.46 | 15.05 | 3016.0 | 18.89 | verified |
| `3` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.26 | 96.51 | null | 100.75 | verified |
| `3` | 5 | `silo_alpine` | 9 | `true` | 45.27 | 14.88 | 2560.0 | 5.21 | verified |
| `3` | 10 | `qemu_kvm_q35` | 3 | `true` | 1122.62 | 912.29 | null | 879.12 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.37 | 95.76 | null | 99.47 | verified |
| `3` | 10 | `qemu_kvm_q35` | 8 | `true` | 1122.22 | 911.85 | null | 887.29 | verified |
| `3` | 5 | `qemu_kvm_q35` | 2 | `true` | 561.48 | 461.60 | null | 441.77 | verified |
| `3` | 5 | `qemu_kvm_q35` | 8 | `true` | 559.79 | 460.88 | null | 455.95 | verified |
| `3` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.17 | 96.58 | null | 79.02 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1113.55 | 903.27 | null | 868.43 | verified |
| `3` | 5 | `qemu_kvm_q35` | 4 | `true` | 560.75 | 461.10 | null | 421.38 | verified |
| `3` | 1 | `silo_alpine` | 1 | `true` | 9.08 | 9.06 | 812.0 | 4.62 | verified |
| `3` | 5 | `silo_alpine` | 8 | `true` | 45.40 | 15.09 | 1568.0 | 8.29 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.43 | 95.80 | null | 86.66 | verified |
| `3` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.31 | 96.69 | null | 100.63 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1112.75 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3290.36 | 3.04 |
| `1` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1138.78 | 0.88 |
| `1` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1803.11 | 2.77 |
| `1` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 113.05 | 44.23 |
| `1` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5942.43 | 1.68 |
| `1` | 5 | `qemu_kvm_q35` | 4 | 5 | 4 | 1 | 0 | 1814.25 | 2.21 |
| `1` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 299.34 | 33.41 |
| `1` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 112.96 | 44.26 |
| `1` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1108.14 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1851.32 | 2.70 |
| `1` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5901.57 | 1.69 |
| `1` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3059.55 | 1.63 |
| `1` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 232.07 | 43.09 |
| `1` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3111.11 | 1.61 |
| `1` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 38.67 | 25.86 |
| `1` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3127.18 | 1.60 |
| `1` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2031.67 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1797.32 | 2.78 |
| `1` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1132.10 | 0.88 |
| `1` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 242.97 | 41.16 |
| `1` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1777.63 | 2.81 |
| `1` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2034.59 | 0.49 |
| `1` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 111.23 | 44.95 |
| `1` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3015.41 | 1.66 |
| `1` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3030.89 | 1.65 |
| `1` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3087.77 | 1.62 |
| `1` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 113.41 | 44.09 |
| `1` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 38.79 | 25.78 |
| `1` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 227.74 | 43.91 |
| `1` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5891.97 | 1.70 |
| `1` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2037.46 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2036.84 | 0.49 |
| `1` | 10 | `qemu_kvm_q35` | 3 | 10 | 9 | 1 | 0 | 3232.24 | 2.78 |
| `1` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 170.29 | 29.36 |
| `1` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3036.84 | 1.65 |
| `1` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5923.82 | 1.69 |
| `1` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 236.59 | 42.27 |
| `1` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3258.48 | 3.07 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2041.54 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1830.30 | 2.73 |
| `1` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5929.21 | 1.69 |
| `1` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 43.63 | 22.92 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2040.83 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1098.76 | 0.91 |
| `1` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1784.25 | 2.80 |
| `1` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 39.31 | 25.44 |
| `1` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 241.77 | 41.36 |
| `1` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 46.99 | 21.28 |
| `1` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 153.81 | 32.51 |
| `1` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 44.16 | 22.64 |
| `1` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3086.65 | 1.62 |
| `1` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2031.41 | 0.49 |
| `1` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 36.40 | 27.48 |
| `1` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 110.68 | 45.18 |
| `1` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5883.47 | 1.70 |
| `1` | 5 | `qemu_kvm_q35` | 3 | 5 | 4 | 1 | 0 | 1769.14 | 2.26 |
| `1` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 173.80 | 28.77 |
| `1` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 238.91 | 41.86 |
| `1` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3078.72 | 1.62 |
| `1` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3202.79 | 3.12 |
| `1` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2034.60 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2102.89 | 0.48 |
| `1` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 241.91 | 41.34 |
| `1` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 108.45 | 46.10 |
| `1` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5897.61 | 1.70 |
| `1` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 109.65 | 45.60 |
| `1` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 41.22 | 24.26 |
| `1` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1822.82 | 2.74 |
| `1` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1119.12 | 0.89 |
| `1` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3237.73 | 3.09 |
| `1` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3124.94 | 1.60 |
| `1` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1779.03 | 2.81 |
| `1` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1131.07 | 0.88 |
| `1` | 10 | `qemu_kvm_q35` | 7 | 10 | 8 | 2 | 0 | 3297.22 | 2.43 |
| `1` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1129.12 | 0.89 |
| `1` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2040.00 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1107.79 | 0.90 |
| `1` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 39.25 | 25.48 |
| `1` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5882.68 | 1.70 |
| `1` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 314.98 | 31.75 |
| `1` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1104.00 | 0.91 |
| `1` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3269.30 | 3.06 |
| `1` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 269.85 | 37.06 |
| `1` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5925.63 | 1.69 |
| `1` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 39.01 | 25.63 |
| `1` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3307.28 | 3.02 |
| `1` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3254.76 | 3.07 |
| `1` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5908.18 | 1.69 |
| `1` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3221.05 | 3.10 |
| `2` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 115.83 | 43.17 |
| `2` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 114.65 | 43.61 |
| `2` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 237.69 | 42.07 |
| `2` | 5 | `qemu_kvm_q35` | 7 | 5 | 4 | 1 | 0 | 1797.67 | 2.23 |
| `2` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1809.92 | 2.76 |
| `2` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1116.27 | 0.90 |
| `2` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2044.91 | 0.49 |
| `2` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 115.37 | 43.34 |
| `2` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 270.00 | 37.04 |
| `2` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 232.89 | 42.94 |
| `2` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5892.36 | 1.70 |
| `2` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1827.84 | 2.73 |
| `2` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3274.76 | 3.05 |
| `2` | 10 | `qemu_kvm_q35` | 9 | 10 | 9 | 1 | 0 | 3272.86 | 2.75 |
| `2` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 80.47 | 12.43 |
| `2` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 75.86 | 13.18 |
| `2` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 71.88 | 13.91 |
| `2` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 266.02 | 37.59 |
| `2` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 245.23 | 40.78 |
| `2` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3209.50 | 3.12 |
| `2` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 116.32 | 42.98 |
| `2` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2037.90 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2067.98 | 0.48 |
| `2` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1786.32 | 2.80 |
| `2` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 265.17 | 37.71 |
| `2` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3249.17 | 3.08 |
| `2` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 72.02 | 13.89 |
| `2` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2047.10 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5952.15 | 1.68 |
| `2` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1101.52 | 0.91 |
| `2` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 38.79 | 25.78 |
| `2` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2029.00 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 6004.24 | 1.67 |
| `2` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3106.51 | 1.61 |
| `2` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 37.70 | 26.53 |
| `2` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5892.90 | 1.70 |
| `2` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1113.57 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3204.25 | 3.12 |
| `2` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1102.56 | 0.91 |
| `2` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3087.98 | 1.62 |
| `2` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2032.54 | 0.49 |
| `2` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 113.67 | 43.98 |
| `2` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 36.29 | 27.55 |
| `2` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5915.61 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5909.98 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5903.54 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3018.82 | 1.66 |
| `2` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3011.06 | 1.66 |
| `2` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5920.40 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3032.54 | 1.65 |
| `2` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 245.06 | 40.81 |
| `2` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 41.27 | 24.23 |
| `2` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3035.91 | 1.65 |
| `2` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3228.62 | 3.10 |
| `2` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1793.90 | 2.79 |
| `2` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1120.25 | 0.89 |
| `2` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 243.01 | 41.15 |
| `2` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1114.47 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3215.96 | 3.11 |
| `2` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3095.79 | 1.61 |
| `2` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 108.52 | 46.07 |
| `2` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1789.08 | 2.79 |
| `2` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1821.72 | 2.75 |
| `2` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5899.48 | 1.70 |
| `2` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 38.06 | 26.27 |
| `2` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1809.08 | 2.76 |
| `2` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 166.36 | 30.05 |
| `2` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1104.12 | 0.91 |
| `2` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2028.01 | 0.49 |
| `2` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1110.84 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3239.14 | 3.09 |
| `2` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3126.65 | 1.60 |
| `2` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2034.68 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1817.44 | 2.75 |
| `2` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 139.43 | 35.86 |
| `2` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1783.97 | 2.80 |
| `2` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3092.27 | 1.62 |
| `2` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3043.70 | 1.64 |
| `2` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 36.91 | 27.09 |
| `2` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1103.87 | 0.91 |
| `2` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3235.77 | 3.09 |
| `2` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 125.38 | 39.88 |
| `2` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3267.82 | 3.06 |
| `2` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2062.57 | 0.48 |
| `2` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2036.91 | 0.49 |
| `2` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 110.70 | 45.17 |
| `2` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 237.59 | 42.09 |
| `2` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5891.90 | 1.70 |
| `2` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1101.51 | 0.91 |
| `2` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 234.76 | 42.60 |
| `3` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2037.71 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5911.10 | 1.69 |
| `3` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5919.57 | 1.69 |
| `3` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1103.55 | 0.91 |
| `3` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 35.34 | 28.30 |
| `3` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1114.43 | 0.90 |
| `3` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2023.95 | 0.49 |
| `3` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 36.71 | 27.24 |
| `3` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3097.16 | 1.61 |
| `3` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1854.80 | 2.70 |
| `3` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 117.58 | 42.53 |
| `3` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2035.75 | 0.49 |
| `3` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3097.99 | 1.61 |
| `3` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 112.70 | 44.37 |
| `3` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 110.97 | 45.06 |
| `3` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1099.41 | 0.91 |
| `3` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3145.13 | 1.59 |
| `3` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3080.75 | 1.62 |
| `3` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2038.63 | 0.49 |
| `3` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 37.71 | 26.52 |
| `3` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1908.02 | 2.62 |
| `3` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3276.32 | 3.05 |
| `3` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1858.87 | 2.69 |
| `3` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 243.12 | 41.13 |
| `3` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1809.92 | 2.76 |
| `3` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 80.82 | 12.37 |
| `3` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5923.84 | 1.69 |
| `3` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1788.19 | 2.80 |
| `3` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1149.97 | 0.87 |
| `3` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 240.94 | 41.50 |
| `3` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 38.77 | 25.79 |
| `3` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 42.58 | 23.49 |
| `3` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5912.81 | 1.69 |
| `3` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5882.67 | 1.70 |
| `3` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3220.74 | 3.10 |
| `3` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 239.67 | 41.72 |
| `3` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 43.59 | 22.94 |
| `3` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3027.86 | 1.65 |
| `3` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5917.17 | 1.69 |
| `3` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 240.53 | 41.58 |
| `3` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2035.92 | 0.49 |
| `3` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1106.90 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1803.46 | 2.77 |
| `3` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5953.11 | 1.68 |
| `3` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 240.97 | 41.50 |
| `3` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3027.17 | 1.65 |
| `3` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 114.24 | 43.77 |
| `3` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1104.15 | 0.91 |
| `3` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1113.06 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1801.38 | 2.78 |
| `3` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 144.27 | 34.66 |
| `3` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 6019.67 | 1.66 |
| `3` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 240.61 | 41.56 |
| `3` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1110.47 | 0.90 |
| `3` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5897.57 | 1.70 |
| `3` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 39.86 | 25.09 |
| `3` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 111.01 | 45.04 |
| `3` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3243.39 | 3.08 |
| `3` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3219.78 | 3.11 |
| `3` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 108.73 | 45.98 |
| `3` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3133.42 | 1.60 |
| `3` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2045.83 | 0.49 |
| `3` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 234.49 | 42.65 |
| `3` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1109.62 | 0.90 |
| `3` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3200.20 | 3.12 |
| `3` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2031.56 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5907.95 | 1.69 |
| `3` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3061.82 | 1.63 |
| `3` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3270.01 | 3.06 |
| `3` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 263.80 | 37.91 |
| `3` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 40.14 | 24.91 |
| `3` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3505.38 | 2.85 |
| `3` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2074.60 | 0.48 |
| `3` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2042.99 | 0.49 |
| `3` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 40.29 | 24.82 |
| `3` | 5 | `qemu_kvm_q35` | 10 | 5 | 4 | 1 | 0 | 1858.48 | 2.15 |
| `3` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 242.18 | 41.29 |
| `3` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1836.40 | 2.72 |
| `3` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3295.29 | 3.04 |
| `3` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2073.71 | 0.48 |
| `3` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1777.22 | 2.81 |
| `3` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3053.45 | 1.64 |
| `3` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 114.16 | 43.80 |
| `3` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3277.54 | 3.05 |
| `3` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 130.78 | 38.23 |
| `3` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1153.16 | 0.87 |
| `3` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 227.14 | 44.03 |
| `3` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 115.85 | 43.16 |
| `3` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3313.86 | 3.02 |
| `3` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3153.74 | 1.58 |

## 6. Tracked Resource Leftovers (Before / After Targeted Recovery)

```json
{
  "before_recovery": {
    "external_containers": [],
    "tracked_pids": [],
    "cgroups": [],
    "silo_state_files": [],
    "silo_instance_dirs": [],
    "cleanup_errors": []
  },
  "after_recovery": {
    "external_containers": [],
    "tracked_pids": [],
    "cgroups": [],
    "silo_state_files": [],
    "silo_instance_dirs": [],
    "cleanup_errors": []
  }
}
```

## 7. Methodology & Limitations

- **Clock & driver:** Single persistent Python driver using `time.monotonic_ns()` (no per-attempt external timing forks).
- **Failures & exclusions:** Every attempt, failure, timeout, and exclusion is preserved in `attempts.csv`; failed measured attempts are never retried or discarded.
- **Unavailable values:** Reported as `null`, never fabricated zeros.
- **Tail statistics:** R-7 linear interpolation; `P99` is suppressed (`null (n<1000)`) below 1,000 valid samples.
- **Security boundary differences:** Silo shares the host Linux kernel (namespaces, OverlayFS, cgroups v2, cap drop, `no_new_privs`, seccomp-bpf). Podman provides a full OCI engine (`conmon` + `crun`/registries/Compose). KVM/QEMU enforces hardware virtualization with a separate guest kernel.
- **Offline regeneration:** `python3 scripts/bench_driver.py regen docs/benchmarks/m03-publication-kvm/runs/kvm-20261219T200013Z-5289d8c-09ddc8`
