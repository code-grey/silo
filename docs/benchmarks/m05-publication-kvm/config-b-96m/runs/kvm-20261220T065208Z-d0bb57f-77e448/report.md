# Silo KVM Benchmark Report (Publication Harness)

- **Run ID:** `kvm-20261220T065208Z-d0bb57f-77e448`
- **Methodology Validation:** **`PASS`** (data_integrity=`PASS`, execution_reliability=`PASS`, latency=`PASS`, memory=`PASS`, throughput=`PASS`)
- **Timestamp (UTC):** `2026-12-20T06:52:08Z`
- **Harness Git Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (dirty: `False`)
- **Embedded Binary Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (vcs.modified: `False`)
- **Binary SHA-256:** `38059460184bd4e688993b9ab224f246e635c6925ab1dd8d106803d667dbd92a` (`9728160` bytes, `static`)
- **Compiler:** `go1.27.5-X:nodwarf5` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd, vcs.time=2026-12-20T06:37:59Z, vcs.modified=false`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** Silo=`64` MiB (`67108864` B), Guest VM=`96` MiB, `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

## 1. Methodology Validation (PASS / FAIL)

| Check | Kind | Status | Detail |
| :--- | :--- | :--- | :--- |
| `mandatory_evidence_files` | `integrity` | **PASS** | all present |
| `mandatory_metadata_fields` | `integrity` | **PASS** | all populated |
| `clean_committed_build` | `integrity` | **PASS** | harness_dirty=False, embedded_vcs_modified=False |
| `binary_hash_verified` | `integrity` | **PASS** | matches expected SHA-256 |
| `alpine_identity_parity` | `integrity` | **PASS** | QEMU initramfs built directly from Silo's cached Alpine BusyBox & loader |
| `effective_limits_verified` | `integrity` | **PASS** | silo=True |
| `sessions_and_distinct_seeds` | `integrity` | **PASS** | sessions=3, seeds=[20261219, 20262228, 20263237] |
| `warmups_all_passed` | `reliability` | **PASS** | warmup_attempts=45, warmup_failures=0, sessions=['1', '2', '3'] |
| `attempts_non_empty` | `integrity` | **PASS** | attempts=900 |
| `attempts_unique_and_ordered` | `integrity` | **PASS** | dup_attempt_keys=0, dup_orders=0 |
| `equal_principal_sample_counts` | `integrity` | **PASS** | counts_per_session_workload=[100], expected_runs=100 |
| `all_sessions_present_in_attempts` | `integrity` | **PASS** | expected=['1', '2', '3'], found=['1', '2', '3'] |
| `no_invalid_attempt_status` | `integrity` | **PASS** | invalid_statuses=0 |
| `valid_finite_attempt_timings` | `integrity` | **PASS** | bad_timings=0 |
| `attempt_zero_failures` | `reliability` | **PASS** | failures=0, timeouts=0 |
| `schedule_correspondence` | `integrity` | **PASS** | 1:1 match |
| `memory_non_empty_all_sessions` | `integrity` | **PASS** | memory_samples=270, sessions=['1', '2', '3'], schedule=1:1 match |
| `memory_null_value_integrity` | `integrity` | **PASS** | memory_samples=270, bad_mem_vals=0 |
| `memory_overlap_integrity` | `reliability` | **PASS** | memory_samples=270, invalid_overlap=0, bad_mem_vals=0 |
| `throughput_non_empty_all_sessions` | `integrity` | **PASS** | throughput_waves=270, jobs=1440, sessions=['1', '2', '3'], schedule=1:1 match |
| `throughput_math_and_timing` | `integrity` | **PASS** | tp_math_errs=0, tp_job_timing_errs=0, dup_tp_jobs=0 |
| `throughput_zero_failures` | `reliability` | **PASS** | job_failures=0, job_timeouts=0 |
| `zero_leftovers_after_recovery` | `reliability` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`qemu_kvm_microvm`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`qemu_kvm_q35`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`silo`, transport=`cli`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

- **QEMU artifacts:** kernel=`/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt` (sha256=`65d640f2b04cfe36a714240a966071596b19fa60a0a9652ec76ab3a67993a823`, `11744256` B), initrd_fast_sha256=`d8bf3fee12f04bb1b23852e943d1455fa1ca675f4a2ccbe525579ee70ba4b720`, initrd_barrier_sha256=`720d4c1ff1703eab7723511738d0c0dd3816fe088537957baa5e4415f85aa99f`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, ksm=`0`
- **QEMU q35 argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "q35,accel=kvm", "-m", "96M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init"]`
- **QEMU microvm argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off", "-m", "96M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t"]`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.903 | 2008.093 | 2005.707 | 2032.260 | null (n<1000) | 2072.305 | 11.779 |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2023.633 | 2039.778 | 2037.305 | 2062.875 | null (n<1000) | 2102.665 | 12.459 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1066.277 | 1074.750 | 1074.289 | 1079.690 | null (n<1000) | 1107.740 | 4.853 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1091.932 | 1107.748 | 1107.562 | 1117.165 | null (n<1000) | 1136.881 | 6.083 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.665 | 14.500 | 13.605 | 18.213 | null (n<1000) | 21.247 | 2.171 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.392 | 19.437 | 18.698 | 23.086 | null (n<1000) | 27.646 | 2.262 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.252 | 2009.127 | 2006.525 | 2028.554 | null (n<1000) | 2074.761 | 13.205 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2024.977 | 2041.240 | 2038.910 | 2058.298 | null (n<1000) | 2107.555 | 13.636 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1061.462 | 1075.003 | 1074.159 | 1082.106 | null (n<1000) | 1132.139 | 7.864 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1088.792 | 1107.881 | 1107.262 | 1118.048 | null (n<1000) | 1167.804 | 9.055 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.630 | 14.008 | 13.120 | 17.296 | null (n<1000) | 19.716 | 1.854 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.672 | 18.982 | 18.150 | 22.255 | null (n<1000) | 24.603 | 1.839 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1995.406 | 2009.712 | 2006.063 | 2033.783 | null (n<1000) | 2078.609 | 14.118 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2025.049 | 2040.874 | 2037.751 | 2064.004 | null (n<1000) | 2110.689 | 14.408 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1065.847 | 1074.672 | 1074.261 | 1080.099 | null (n<1000) | 1123.508 | 5.946 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1086.839 | 1107.998 | 1107.949 | 1115.610 | null (n<1000) | 1151.044 | 6.711 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.638 | 13.732 | 13.012 | 17.016 | null (n<1000) | 20.486 | 1.800 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.442 | 18.741 | 18.062 | 21.882 | null (n<1000) | 26.208 | 1.859 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.252 | 2008.978 | 2006.089 | 2032.576 | null (n<1000) | 2078.609 | 13.043 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 2023.633 | 2040.631 | 2037.898 | 2063.986 | null (n<1000) | 2110.689 | 13.494 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1061.462 | 1074.808 | 1074.216 | 1080.817 | null (n<1000) | 1132.139 | 6.325 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1086.839 | 1107.876 | 1107.710 | 1116.795 | null (n<1000) | 1167.804 | 7.371 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 11.630 | 14.080 | 13.142 | 18.028 | null (n<1000) | 21.247 | 1.968 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 16.392 | 19.054 | 18.135 | 22.938 | null (n<1000) | 27.646 | 2.010 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 1 | `silo_alpine` | 10 | `true` | 9.20 | 9.19 | 248.0 | 5.71 | verified |
| `1` | 1 | `silo_alpine` | 3 | `true` | 9.02 | 9.00 | 248.0 | 0.00 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 3 | `true` | 656.48 | 557.00 | null | 542.76 | verified |
| `1` | 10 | `qemu_kvm_q35` | 6 | `true` | 1307.54 | 1096.10 | null | 1053.38 | verified |
| `1` | 5 | `silo_alpine` | 5 | `true` | 45.82 | 15.39 | 3544.0 | 10.34 | verified |
| `1` | 1 | `qemu_kvm_q35` | 8 | `true` | 134.32 | 118.62 | null | 103.36 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 1 | `true` | 131.34 | 115.77 | null | 95.70 | verified |
| `1` | 1 | `silo_alpine` | 8 | `true` | 9.16 | 9.14 | 248.0 | 0.71 | verified |
| `1` | 5 | `qemu_kvm_q35` | 4 | `true` | 665.60 | 565.34 | null | 535.29 | verified |
| `1` | 10 | `qemu_kvm_q35` | 2 | `true` | 1321.17 | 1111.58 | null | 1091.26 | verified |
| `1` | 10 | `silo_alpine` | 9 | `true` | 91.84 | 23.25 | 5624.0 | 10.89 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1313.29 | 1103.43 | null | 1069.01 | verified |
| `1` | 10 | `qemu_kvm_q35` | 3 | `true` | 1327.61 | 1116.58 | null | 1104.63 | verified |
| `1` | 5 | `qemu_kvm_q35` | 7 | `true` | 663.45 | 563.81 | null | 537.36 | verified |
| `1` | 10 | `silo_alpine` | 4 | `true` | 91.81 | 23.17 | 5744.0 | 11.70 | verified |
| `1` | 5 | `qemu_kvm_q35` | 10 | `true` | 664.86 | 565.65 | null | 511.83 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 3 | `true` | 131.37 | 115.86 | null | 98.46 | verified |
| `1` | 1 | `qemu_kvm_q35` | 10 | `true` | 134.01 | 118.48 | null | 113.34 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 6 | `true` | 656.57 | 556.96 | null | 524.29 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 8 | `true` | 656.64 | 557.01 | null | 522.57 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 2 | `true` | 656.26 | 557.06 | null | 532.81 | verified |
| `1` | 10 | `qemu_kvm_q35` | 5 | `true` | 1322.07 | 1110.69 | null | 1092.78 | verified |
| `1` | 10 | `silo_alpine` | 5 | `true` | 92.13 | 23.47 | 5328.0 | 24.16 | verified |
| `1` | 1 | `qemu_kvm_q35` | 4 | `true` | 134.39 | 118.65 | null | 114.86 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1311.30 | 1101.42 | null | 1065.06 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1313.79 | 1103.46 | null | 1051.36 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1310.96 | 1101.38 | null | 1078.12 | verified |
| `1` | 5 | `silo_alpine` | 4 | `true` | 45.44 | 15.06 | 4160.0 | 9.13 | verified |
| `1` | 5 | `silo_alpine` | 9 | `true` | 45.70 | 15.34 | 3120.0 | 0.34 | verified |
| `1` | 1 | `silo_alpine` | 4 | `true` | 9.21 | 9.20 | 256.0 | 0.00 | verified |
| `1` | 5 | `qemu_kvm_q35` | 3 | `true` | 663.55 | 563.75 | null | 541.61 | verified |
| `1` | 5 | `qemu_kvm_q35` | 9 | `true` | 662.89 | 563.17 | null | 555.59 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 7 | `true` | 131.30 | 115.59 | null | 107.20 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1313.64 | 1103.53 | null | 1079.52 | verified |
| `1` | 1 | `silo_alpine` | 7 | `true` | 9.20 | 9.18 | 248.0 | 5.26 | verified |
| `1` | 10 | `qemu_kvm_q35` | 7 | `true` | 1324.05 | 1112.76 | null | 1108.37 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1309.74 | 1099.50 | null | 1105.30 | verified |
| `1` | 5 | `qemu_kvm_q35` | 1 | `true` | 663.29 | 563.64 | null | 555.63 | verified |
| `1` | 5 | `qemu_kvm_q35` | 6 | `true` | 667.34 | 567.19 | null | 547.09 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 9 | `true` | 656.96 | 557.12 | null | 503.18 | verified |
| `1` | 1 | `qemu_kvm_q35` | 5 | `true` | 134.54 | 118.91 | null | 77.96 | verified |
| `1` | 1 | `silo_alpine` | 9 | `true` | 9.15 | 9.13 | 248.0 | 1.54 | verified |
| `1` | 5 | `qemu_kvm_q35` | 8 | `true` | 669.32 | 569.43 | null | 533.90 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 5 | `true` | 656.95 | 557.01 | null | 537.48 | verified |
| `1` | 5 | `silo_alpine` | 6 | `true` | 45.35 | 15.05 | 3260.0 | 11.27 | verified |
| `1` | 10 | `silo_alpine` | 6 | `true` | 92.16 | 23.57 | 5300.0 | 10.12 | verified |
| `1` | 5 | `silo_alpine` | 2 | `true` | 45.74 | 15.47 | 3480.0 | 0.34 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 6 | `true` | 131.27 | 115.59 | null | 97.79 | verified |
| `1` | 1 | `qemu_kvm_q35` | 6 | `true` | 132.38 | 116.66 | null | 103.08 | verified |
| `1` | 1 | `qemu_kvm_q35` | 2 | `true` | 134.14 | 118.60 | null | 113.24 | verified |
| `1` | 5 | `silo_alpine` | 8 | `true` | 45.66 | 15.34 | 3668.0 | 7.92 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1314.19 | 1103.41 | null | 1050.44 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 5 | `true` | 131.20 | 115.71 | null | 85.15 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 4 | `true` | 131.31 | 115.68 | null | 76.44 | verified |
| `1` | 1 | `qemu_kvm_q35` | 3 | `true` | 134.35 | 118.77 | null | 104.61 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 9 | `true` | 131.21 | 115.73 | null | 104.04 | verified |
| `1` | 1 | `silo_alpine` | 6 | `true` | 9.11 | 9.09 | 256.0 | 2.39 | verified |
| `1` | 1 | `qemu_kvm_q35` | 1 | `true` | 134.38 | 118.76 | null | 108.60 | verified |
| `1` | 5 | `qemu_kvm_q35` | 5 | `true` | 665.37 | 565.31 | null | 547.71 | verified |
| `1` | 10 | `qemu_kvm_q35` | 1 | `true` | 1330.55 | 1118.82 | null | 1117.62 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 1 | `true` | 656.41 | 556.95 | null | 519.86 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 2 | `true` | 131.29 | 115.81 | null | 89.48 | verified |
| `1` | 10 | `silo_alpine` | 10 | `true` | 91.47 | 22.77 | 4520.0 | 11.81 | verified |
| `1` | 5 | `silo_alpine` | 7 | `true` | 45.91 | 15.50 | 2104.0 | 0.00 | verified |
| `1` | 1 | `silo_alpine` | 1 | `true` | 9.02 | 9.00 | 512.0 | 0.00 | verified |
| `1` | 10 | `silo_alpine` | 8 | `true` | 91.82 | 23.06 | 5540.0 | 4.57 | verified |
| `1` | 10 | `qemu_kvm_q35` | 10 | `true` | 1324.71 | 1114.22 | null | 1076.11 | verified |
| `1` | 10 | `qemu_kvm_q35` | 4 | `true` | 1326.57 | 1115.98 | null | 1111.53 | verified |
| `1` | 10 | `silo_alpine` | 7 | `true` | 91.10 | 22.57 | 4820.0 | 12.63 | verified |
| `1` | 1 | `silo_alpine` | 2 | `true` | 9.17 | 9.16 | 512.0 | 0.17 | verified |
| `1` | 10 | `silo_alpine` | 3 | `true` | 91.38 | 22.63 | 5432.0 | 8.83 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 4 | `true` | 656.77 | 557.00 | null | 505.48 | verified |
| `1` | 10 | `silo_alpine` | 1 | `true` | 91.35 | 22.88 | 5248.0 | 14.88 | verified |
| `1` | 10 | `silo_alpine` | 2 | `true` | 91.19 | 22.56 | 4720.0 | 3.37 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1312.61 | 1103.34 | null | 1052.25 | verified |
| `1` | 1 | `silo_alpine` | 5 | `true` | 8.98 | 8.96 | 512.0 | 0.88 | verified |
| `1` | 1 | `qemu_kvm_q35` | 7 | `true` | 134.30 | 118.74 | null | 117.12 | verified |
| `1` | 1 | `qemu_kvm_q35` | 9 | `true` | 132.29 | 116.65 | null | 113.58 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 7 | `true` | 656.95 | 557.10 | null | 534.17 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 8 | `true` | 131.20 | 115.65 | null | 98.95 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1311.64 | 1101.43 | null | 1062.72 | verified |
| `1` | 5 | `silo_alpine` | 1 | `true` | 45.82 | 15.19 | 3288.0 | 4.29 | verified |
| `1` | 5 | `silo_alpine` | 3 | `true` | 45.97 | 15.48 | 2640.0 | 0.34 | verified |
| `1` | 10 | `qemu_kvm_q35` | 8 | `true` | 1323.12 | 1112.19 | null | 1091.80 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 10 | `true` | 656.28 | 557.16 | null | 535.59 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 10 | `true` | 131.24 | 115.69 | null | 110.45 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1311.25 | 1101.48 | null | 1077.60 | verified |
| `1` | 10 | `qemu_kvm_q35` | 9 | `true` | 1325.00 | 1114.09 | null | 1065.08 | verified |
| `1` | 5 | `silo_alpine` | 10 | `true` | 45.47 | 15.07 | 2924.0 | 10.28 | verified |
| `1` | 5 | `qemu_kvm_q35` | 2 | `true` | 661.62 | 561.38 | null | 560.97 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1311.53 | 1101.53 | null | 1057.04 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1313.39 | 1103.40 | null | 1093.04 | verified |
| `2` | 10 | `silo_alpine` | 7 | `true` | 91.03 | 22.51 | 5368.0 | 2.61 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1310.95 | 1101.42 | null | 1002.84 | verified |
| `2` | 10 | `qemu_kvm_q35` | 4 | `true` | 1324.83 | 1114.24 | null | 1145.39 | verified |
| `2` | 10 | `silo_alpine` | 8 | `true` | 91.59 | 22.92 | 4816.0 | 18.27 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 2 | `true` | 131.54 | 115.94 | null | 108.84 | verified |
| `2` | 1 | `silo_alpine` | 6 | `true` | 9.13 | 9.12 | 248.0 | 0.25 | verified |
| `2` | 5 | `qemu_kvm_q35` | 4 | `true` | 666.38 | 567.38 | null | 524.70 | verified |
| `2` | 5 | `qemu_kvm_q35` | 10 | `true` | 665.15 | 565.15 | null | 550.70 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 7 | `true` | 656.74 | 557.06 | null | 543.23 | verified |
| `2` | 1 | `silo_alpine` | 10 | `true` | 9.15 | 9.14 | 248.0 | 0.70 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 6 | `true` | 656.76 | 556.77 | null | 532.79 | verified |
| `2` | 10 | `qemu_kvm_q35` | 2 | `true` | 1320.07 | 1109.99 | null | 1053.89 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 4 | `true` | 131.36 | 115.80 | null | 99.44 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1311.32 | 1101.41 | null | 1092.96 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1313.56 | 1103.40 | null | 1055.02 | verified |
| `2` | 1 | `qemu_kvm_q35` | 5 | `true` | 133.98 | 118.45 | null | 134.54 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 4 | `true` | 655.65 | 557.02 | null | 510.93 | verified |
| `2` | 10 | `qemu_kvm_q35` | 10 | `true` | 1322.61 | 1111.97 | null | 1085.84 | verified |
| `2` | 1 | `silo_alpine` | 7 | `true` | 9.03 | 9.01 | 488.0 | 3.02 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1311.63 | 1101.54 | null | 1048.60 | verified |
| `2` | 10 | `silo_alpine` | 2 | `true` | 91.42 | 22.62 | 4940.0 | 19.98 | verified |
| `2` | 10 | `qemu_kvm_q35` | 7 | `true` | 1321.29 | 1110.01 | null | 1078.69 | verified |
| `2` | 5 | `qemu_kvm_q35` | 7 | `true` | 662.30 | 561.65 | null | 533.84 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 10 | `true` | 131.43 | 115.79 | null | 94.91 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 1 | `true` | 131.45 | 115.80 | null | 104.13 | verified |
| `2` | 1 | `qemu_kvm_q35` | 10 | `true` | 134.17 | 118.55 | null | 107.16 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 6 | `true` | 131.37 | 115.80 | null | 109.62 | verified |
| `2` | 1 | `qemu_kvm_q35` | 7 | `true` | 133.97 | 118.46 | null | 102.61 | verified |
| `2` | 1 | `silo_alpine` | 2 | `true` | 9.16 | 9.14 | 256.0 | 1.02 | verified |
| `2` | 1 | `silo_alpine` | 4 | `true` | 9.10 | 9.08 | 248.0 | 0.34 | verified |
| `2` | 10 | `qemu_kvm_q35` | 3 | `true` | 1321.45 | 1110.30 | null | 1091.03 | verified |
| `2` | 5 | `silo_alpine` | 1 | `true` | 45.40 | 14.99 | 3208.0 | 10.45 | verified |
| `2` | 1 | `qemu_kvm_q35` | 8 | `true` | 132.40 | 116.73 | null | 104.99 | verified |
| `2` | 1 | `qemu_kvm_q35` | 1 | `true` | 134.23 | 118.44 | null | 113.28 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 3 | `true` | 655.73 | 556.96 | null | 530.32 | verified |
| `2` | 5 | `qemu_kvm_q35` | 5 | `true` | 663.45 | 563.66 | null | 572.30 | verified |
| `2` | 10 | `qemu_kvm_q35` | 8 | `true` | 1328.36 | 1117.21 | null | 1080.11 | verified |
| `2` | 10 | `qemu_kvm_q35` | 1 | `true` | 1326.40 | 1115.76 | null | 1095.79 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 2 | `true` | 656.98 | 556.89 | null | 524.34 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 3 | `true` | 131.19 | 115.60 | null | 86.93 | verified |
| `2` | 1 | `silo_alpine` | 8 | `true` | 8.94 | 8.93 | 512.0 | 1.18 | verified |
| `2` | 5 | `qemu_kvm_q35` | 3 | `true` | 661.89 | 561.93 | null | 498.14 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 9 | `true` | 656.55 | 557.00 | null | 529.19 | verified |
| `2` | 5 | `qemu_kvm_q35` | 6 | `true` | 664.34 | 563.74 | null | 559.69 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 9 | `true` | 131.43 | 115.73 | null | 91.97 | verified |
| `2` | 1 | `qemu_kvm_q35` | 6 | `true` | 134.22 | 118.45 | null | 92.95 | verified |
| `2` | 5 | `silo_alpine` | 5 | `true` | 46.02 | 15.42 | 2948.0 | 11.18 | verified |
| `2` | 5 | `silo_alpine` | 3 | `true` | 45.88 | 15.43 | 3344.0 | 1.34 | verified |
| `2` | 5 | `qemu_kvm_q35` | 9 | `true` | 661.76 | 561.51 | null | 517.89 | verified |
| `2` | 5 | `qemu_kvm_q35` | 8 | `true` | 660.69 | 560.99 | null | 555.97 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1310.59 | 1101.26 | null | 1061.78 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 1 | `true` | 656.77 | 557.04 | null | 555.64 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 7 | `true` | 131.35 | 115.79 | null | 84.93 | verified |
| `2` | 5 | `silo_alpine` | 6 | `true` | 45.88 | 15.24 | 2888.0 | 5.67 | verified |
| `2` | 5 | `silo_alpine` | 7 | `true` | 46.14 | 15.72 | 3436.0 | 2.52 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 5 | `true` | 655.18 | 556.81 | null | 512.25 | verified |
| `2` | 10 | `silo_alpine` | 9 | `true` | 91.06 | 22.64 | 4944.0 | 10.29 | verified |
| `2` | 10 | `silo_alpine` | 3 | `true` | 90.82 | 22.29 | 4856.0 | 7.10 | verified |
| `2` | 1 | `qemu_kvm_q35` | 3 | `true` | 132.33 | 116.73 | null | 93.85 | verified |
| `2` | 10 | `silo_alpine` | 6 | `true` | 91.07 | 22.37 | 4588.0 | 5.16 | verified |
| `2` | 10 | `qemu_kvm_q35` | 5 | `true` | 1331.76 | 1120.04 | null | 1096.05 | verified |
| `2` | 5 | `silo_alpine` | 4 | `true` | 45.30 | 15.01 | 3708.0 | 6.45 | verified |
| `2` | 1 | `qemu_kvm_q35` | 4 | `true` | 134.34 | 118.78 | null | 90.38 | verified |
| `2` | 1 | `qemu_kvm_q35` | 9 | `true` | 134.37 | 118.59 | null | 108.14 | verified |
| `2` | 10 | `qemu_kvm_q35` | 6 | `true` | 1324.78 | 1114.06 | null | 1077.33 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 8 | `true` | 656.55 | 557.04 | null | 528.78 | verified |
| `2` | 10 | `qemu_kvm_q35` | 9 | `true` | 1322.85 | 1112.33 | null | 1108.56 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1313.05 | 1103.52 | null | 1071.62 | verified |
| `2` | 1 | `silo_alpine` | 1 | `true` | 9.11 | 9.09 | 256.0 | 0.17 | verified |
| `2` | 1 | `silo_alpine` | 5 | `true` | 9.07 | 9.05 | 364.0 | 0.00 | verified |
| `2` | 5 | `silo_alpine` | 8 | `true` | 45.23 | 14.88 | 4348.0 | 3.05 | verified |
| `2` | 10 | `silo_alpine` | 4 | `true` | 91.28 | 22.71 | 5208.0 | 10.20 | verified |
| `2` | 10 | `silo_alpine` | 5 | `true` | 90.41 | 21.87 | 5292.0 | 1.85 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 10 | `true` | 656.54 | 557.02 | null | 501.59 | verified |
| `2` | 1 | `qemu_kvm_q35` | 2 | `true` | 134.07 | 118.43 | null | 110.03 | verified |
| `2` | 5 | `qemu_kvm_q35` | 1 | `true` | 665.33 | 565.40 | null | 555.30 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1313.84 | 1103.48 | null | 1093.39 | verified |
| `2` | 10 | `silo_alpine` | 10 | `true` | 91.33 | 22.74 | 5200.0 | 12.24 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1311.43 | 1101.46 | null | 1062.95 | verified |
| `2` | 1 | `silo_alpine` | 9 | `true` | 9.07 | 9.06 | 256.0 | 2.89 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 5 | `true` | 131.34 | 115.60 | null | 107.73 | verified |
| `2` | 5 | `qemu_kvm_q35` | 2 | `true` | 664.05 | 563.50 | null | 559.06 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 8 | `true` | 131.25 | 115.65 | null | 126.98 | verified |
| `2` | 5 | `silo_alpine` | 2 | `true` | 45.68 | 15.27 | 3120.0 | 5.28 | verified |
| `2` | 5 | `silo_alpine` | 10 | `true` | 45.32 | 14.98 | 3088.0 | 0.35 | verified |
| `2` | 5 | `silo_alpine` | 9 | `true` | 45.82 | 15.28 | 2684.0 | 0.00 | verified |
| `2` | 1 | `silo_alpine` | 3 | `true` | 9.04 | 9.03 | 256.0 | 0.00 | verified |
| `2` | 10 | `silo_alpine` | 1 | `true` | 90.98 | 22.49 | 5484.0 | 4.46 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 3 | `true` | 656.91 | 557.01 | null | 495.21 | verified |
| `3` | 5 | `qemu_kvm_q35` | 7 | `true` | 665.59 | 565.52 | null | 559.54 | verified |
| `3` | 5 | `qemu_kvm_q35` | 1 | `true` | 663.48 | 563.44 | null | 553.33 | verified |
| `3` | 1 | `silo_alpine` | 2 | `true` | 9.06 | 9.04 | 256.0 | -5.51 | verified |
| `3` | 5 | `silo_alpine` | 6 | `true` | 45.38 | 14.91 | 3868.0 | 5.70 | verified |
| `3` | 5 | `silo_alpine` | 10 | `true` | 45.59 | 15.12 | 3956.0 | 3.66 | verified |
| `3` | 1 | `silo_alpine` | 8 | `true` | 9.02 | 9.00 | 504.0 | 0.00 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 7 | `true` | 131.45 | 115.86 | null | 101.35 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 7 | `true` | 656.82 | 557.09 | null | 521.02 | verified |
| `3` | 1 | `qemu_kvm_q35` | 10 | `true` | 132.01 | 116.27 | null | 112.02 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1313.14 | 1103.39 | null | 1067.62 | verified |
| `3` | 10 | `qemu_kvm_q35` | 9 | `true` | 1324.91 | 1114.08 | null | 1095.03 | verified |
| `3` | 5 | `qemu_kvm_q35` | 10 | `true` | 661.53 | 561.54 | null | 538.71 | verified |
| `3` | 1 | `silo_alpine` | 4 | `true` | 9.08 | 9.07 | 232.0 | 2.52 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1313.37 | 1103.45 | null | 1068.88 | verified |
| `3` | 10 | `silo_alpine` | 5 | `true` | 91.03 | 22.29 | 5632.0 | 17.20 | verified |
| `3` | 1 | `qemu_kvm_q35` | 3 | `true` | 133.96 | 118.44 | null | 107.80 | verified |
| `3` | 10 | `silo_alpine` | 6 | `true` | 91.66 | 23.05 | 5680.0 | 4.93 | verified |
| `3` | 10 | `qemu_kvm_q35` | 10 | `true` | 1321.82 | 1111.15 | null | 1070.26 | verified |
| `3` | 10 | `qemu_kvm_q35` | 1 | `true` | 1327.47 | 1116.50 | null | 1066.91 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1309.59 | 1099.45 | null | 1071.00 | verified |
| `3` | 1 | `qemu_kvm_q35` | 5 | `true` | 134.42 | 118.63 | null | 94.28 | verified |
| `3` | 5 | `qemu_kvm_q35` | 5 | `true` | 664.63 | 565.40 | null | 510.57 | verified |
| `3` | 10 | `silo_alpine` | 1 | `true` | 91.71 | 23.01 | 5392.0 | 8.27 | verified |
| `3` | 10 | `qemu_kvm_q35` | 6 | `true` | 1327.45 | 1116.43 | null | 1085.87 | verified |
| `3` | 5 | `silo_alpine` | 1 | `true` | 46.01 | 15.37 | 2128.0 | 2.89 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 10 | `true` | 656.67 | 556.96 | null | 490.76 | verified |
| `3` | 10 | `qemu_kvm_q35` | 2 | `true` | 1324.31 | 1114.09 | null | 1091.98 | verified |
| `3` | 5 | `silo_alpine` | 4 | `true` | 45.41 | 14.98 | 2864.0 | 5.79 | verified |
| `3` | 10 | `silo_alpine` | 7 | `true` | 91.30 | 22.75 | 4656.0 | 10.82 | verified |
| `3` | 5 | `silo_alpine` | 3 | `true` | 45.20 | 14.88 | 3272.0 | 0.00 | verified |
| `3` | 1 | `qemu_kvm_q35` | 8 | `true` | 134.20 | 118.53 | null | 100.30 | verified |
| `3` | 1 | `silo_alpine` | 7 | `true` | 9.16 | 9.14 | 216.0 | 0.01 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1311.02 | 1101.36 | null | 1064.26 | verified |
| `3` | 1 | `silo_alpine` | 3 | `true` | 9.07 | 9.05 | 236.0 | -1.35 | verified |
| `3` | 1 | `silo_alpine` | 6 | `true` | 9.04 | 9.03 | 248.0 | 0.19 | verified |
| `3` | 1 | `silo_alpine` | 9 | `true` | 9.04 | 9.03 | 248.0 | 2.02 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 8 | `true` | 656.44 | 557.06 | null | 542.18 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1309.52 | 1099.31 | null | 1048.36 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1313.09 | 1103.44 | null | 1058.95 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 4 | `true` | 657.10 | 556.74 | null | 547.08 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 9 | `true` | 656.30 | 557.03 | null | 518.43 | verified |
| `3` | 10 | `silo_alpine` | 9 | `true` | 91.84 | 23.21 | 4824.0 | 12.90 | verified |
| `3` | 10 | `silo_alpine` | 3 | `true` | 91.22 | 22.63 | 4760.0 | 4.47 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 1 | `true` | 656.63 | 557.04 | null | 527.59 | verified |
| `3` | 1 | `qemu_kvm_q35` | 1 | `true` | 131.87 | 116.35 | null | 99.72 | verified |
| `3` | 1 | `silo_alpine` | 5 | `true` | 9.08 | 9.06 | 512.0 | 4.05 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1311.02 | 1101.33 | null | 1087.05 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1311.29 | 1101.40 | null | 1088.78 | verified |
| `3` | 10 | `silo_alpine` | 10 | `true` | 91.53 | 22.96 | 5244.0 | 10.55 | verified |
| `3` | 5 | `qemu_kvm_q35` | 9 | `true` | 663.53 | 563.84 | null | 520.84 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 8 | `true` | 131.55 | 115.91 | null | 114.81 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 9 | `true` | 131.45 | 115.89 | null | 113.10 | verified |
| `3` | 10 | `silo_alpine` | 2 | `true` | 91.66 | 23.04 | 5016.0 | 9.79 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 5 | `true` | 131.39 | 115.84 | null | 106.48 | verified |
| `3` | 10 | `qemu_kvm_q35` | 5 | `true` | 1326.60 | 1116.02 | null | 1102.24 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 1 | `true` | 131.55 | 115.86 | null | 109.88 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1311.14 | 1101.44 | null | 1076.41 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 3 | `true` | 131.34 | 115.77 | null | 109.32 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 5 | `true` | 655.43 | 556.91 | null | 545.79 | verified |
| `3` | 5 | `silo_alpine` | 2 | `true` | 45.63 | 15.27 | 3892.0 | -4.00 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 2 | `true` | 656.57 | 556.80 | null | 484.94 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 6 | `true` | 656.55 | 556.88 | null | 546.17 | verified |
| `3` | 5 | `qemu_kvm_q35` | 3 | `true` | 663.18 | 563.25 | null | 569.79 | verified |
| `3` | 5 | `silo_alpine` | 5 | `true` | 45.52 | 15.08 | 3320.0 | 9.45 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 6 | `true` | 131.38 | 115.77 | null | 105.75 | verified |
| `3` | 10 | `silo_alpine` | 8 | `true` | 91.59 | 22.78 | 5424.0 | 6.04 | verified |
| `3` | 10 | `qemu_kvm_q35` | 4 | `true` | 1323.15 | 1112.21 | null | 1101.23 | verified |
| `3` | 1 | `silo_alpine` | 10 | `true` | 9.23 | 9.21 | 248.0 | 3.58 | verified |
| `3` | 1 | `qemu_kvm_q35` | 2 | `true` | 134.64 | 119.03 | null | 107.11 | verified |
| `3` | 1 | `qemu_kvm_q35` | 4 | `true` | 132.10 | 116.49 | null | 99.89 | verified |
| `3` | 10 | `silo_alpine` | 4 | `true` | 91.18 | 22.59 | 4800.0 | 10.89 | verified |
| `3` | 5 | `qemu_kvm_q35` | 6 | `true` | 661.42 | 561.13 | null | 535.30 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 10 | `true` | 131.36 | 115.60 | null | 98.30 | verified |
| `3` | 10 | `qemu_kvm_q35` | 7 | `true` | 1318.56 | 1108.37 | null | 1121.36 | verified |
| `3` | 5 | `silo_alpine` | 7 | `true` | 45.92 | 15.34 | 3508.0 | 10.31 | verified |
| `3` | 1 | `qemu_kvm_q35` | 9 | `true` | 134.30 | 118.66 | null | 98.62 | verified |
| `3` | 5 | `silo_alpine` | 9 | `true` | 46.11 | 15.78 | 3652.0 | 4.65 | verified |
| `3` | 10 | `qemu_kvm_q35` | 3 | `true` | 1325.09 | 1114.01 | null | 1094.07 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 2 | `true` | 131.28 | 115.69 | null | 115.27 | verified |
| `3` | 10 | `qemu_kvm_q35` | 8 | `true` | 1325.11 | 1114.62 | null | 1093.29 | verified |
| `3` | 5 | `qemu_kvm_q35` | 2 | `true` | 663.42 | 563.31 | null | 553.12 | verified |
| `3` | 5 | `qemu_kvm_q35` | 8 | `true` | 670.05 | 569.53 | null | 515.38 | verified |
| `3` | 1 | `qemu_kvm_q35` | 7 | `true` | 133.88 | 118.38 | null | 130.41 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1313.21 | 1103.41 | null | 1075.53 | verified |
| `3` | 5 | `qemu_kvm_q35` | 4 | `true` | 663.98 | 563.78 | null | 530.25 | verified |
| `3` | 1 | `silo_alpine` | 1 | `true` | 9.21 | 9.20 | 484.0 | 0.53 | verified |
| `3` | 5 | `silo_alpine` | 8 | `true` | 45.94 | 15.58 | 3004.0 | 7.45 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 4 | `true` | 131.45 | 115.64 | null | 96.11 | verified |
| `3` | 1 | `qemu_kvm_q35` | 6 | `true` | 134.20 | 118.43 | null | 104.89 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1107.63 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3249.99 | 3.08 |
| `1` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1111.58 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1798.27 | 2.78 |
| `1` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 66.07 | 75.67 |
| `1` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5960.99 | 1.68 |
| `1` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1842.57 | 2.71 |
| `1` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 95.34 | 104.89 |
| `1` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 46.26 | 108.09 |
| `1` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1096.21 | 0.91 |
| `1` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1834.10 | 2.73 |
| `1` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5923.91 | 1.69 |
| `1` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3137.54 | 1.59 |
| `1` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 91.11 | 109.75 |
| `1` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3055.28 | 1.64 |
| `1` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 22.07 | 45.31 |
| `1` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3108.67 | 1.61 |
| `1` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2036.70 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1788.33 | 2.80 |
| `1` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1138.01 | 0.88 |
| `1` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 91.00 | 109.89 |
| `1` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1814.51 | 2.76 |
| `1` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2042.69 | 0.49 |
| `1` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 42.36 | 118.03 |
| `1` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3053.47 | 1.64 |
| `1` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3057.68 | 1.64 |
| `1` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3034.60 | 1.65 |
| `1` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 44.78 | 111.64 |
| `1` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 17.87 | 55.97 |
| `1` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 87.68 | 114.06 |
| `1` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5951.50 | 1.68 |
| `1` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2043.54 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2031.88 | 0.49 |
| `1` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3306.74 | 3.02 |
| `1` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 99.30 | 50.35 |
| `1` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3092.02 | 1.62 |
| `1` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5919.90 | 1.69 |
| `1` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 90.41 | 110.61 |
| `1` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3217.42 | 3.11 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2043.60 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1799.38 | 2.78 |
| `1` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5954.37 | 1.68 |
| `1` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 18.48 | 54.11 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2043.83 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1100.86 | 0.91 |
| `1` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1849.45 | 2.70 |
| `1` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 36.15 | 27.66 |
| `1` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 133.06 | 75.15 |
| `1` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 18.33 | 54.55 |
| `1` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 42.60 | 117.36 |
| `1` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 17.71 | 56.46 |
| `1` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3119.49 | 1.60 |
| `1` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2036.61 | 0.49 |
| `1` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 21.88 | 45.70 |
| `1` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 41.59 | 120.22 |
| `1` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5942.39 | 1.68 |
| `1` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1821.69 | 2.75 |
| `1` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 63.12 | 79.21 |
| `1` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 95.10 | 105.16 |
| `1` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3025.13 | 1.65 |
| `1` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3283.42 | 3.05 |
| `1` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2057.54 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2039.80 | 0.49 |
| `1` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 91.64 | 109.12 |
| `1` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 45.25 | 110.51 |
| `1` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5921.84 | 1.69 |
| `1` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 43.76 | 114.25 |
| `1` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 19.35 | 51.68 |
| `1` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1975.56 | 2.53 |
| `1` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1111.01 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3238.02 | 3.09 |
| `1` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3143.42 | 1.59 |
| `1` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1790.25 | 2.79 |
| `1` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1105.96 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3253.39 | 3.07 |
| `1` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1128.00 | 0.89 |
| `1` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2048.81 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1108.04 | 0.90 |
| `1` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 20.97 | 47.69 |
| `1` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5961.91 | 1.68 |
| `1` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 90.44 | 110.57 |
| `1` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1106.86 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3314.03 | 3.02 |
| `1` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 95.09 | 105.16 |
| `1` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5912.15 | 1.69 |
| `1` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 18.85 | 53.04 |
| `1` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3239.44 | 3.09 |
| `1` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3306.11 | 3.02 |
| `1` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5981.92 | 1.67 |
| `1` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3255.61 | 3.07 |
| `2` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 46.74 | 106.97 |
| `2` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 47.24 | 105.84 |
| `2` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 94.45 | 105.88 |
| `2` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1782.40 | 2.81 |
| `2` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1787.93 | 2.80 |
| `2` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1122.45 | 0.89 |
| `2` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2037.96 | 0.49 |
| `2` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 42.18 | 118.55 |
| `2` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 89.90 | 111.24 |
| `2` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 91.08 | 109.79 |
| `2` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5906.76 | 1.69 |
| `2` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1825.46 | 2.74 |
| `2` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3243.78 | 3.08 |
| `2` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3212.75 | 3.11 |
| `2` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 18.75 | 53.35 |
| `2` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 17.81 | 56.15 |
| `2` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 18.78 | 53.24 |
| `2` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 87.92 | 113.74 |
| `2` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 88.49 | 113.01 |
| `2` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3255.17 | 3.07 |
| `2` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 45.42 | 110.08 |
| `2` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2036.88 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2027.74 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1785.97 | 2.80 |
| `2` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 88.38 | 113.14 |
| `2` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3239.07 | 3.09 |
| `2` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 22.26 | 44.91 |
| `2` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2043.10 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5944.03 | 1.68 |
| `2` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1098.61 | 0.91 |
| `2` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 18.24 | 54.82 |
| `2` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2040.36 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5972.19 | 1.67 |
| `2` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3013.56 | 1.66 |
| `2` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 19.08 | 52.42 |
| `2` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5909.60 | 1.69 |
| `2` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1105.54 | 0.91 |
| `2` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3251.31 | 3.08 |
| `2` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1103.19 | 0.91 |
| `2` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3069.13 | 1.63 |
| `2` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2105.68 | 0.47 |
| `2` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 44.61 | 112.08 |
| `2` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 19.52 | 51.24 |
| `2` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5923.62 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5918.69 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5920.44 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3096.68 | 1.61 |
| `2` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3128.85 | 1.60 |
| `2` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5925.83 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3077.65 | 1.62 |
| `2` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 88.36 | 113.18 |
| `2` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 20.95 | 47.72 |
| `2` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3037.77 | 1.65 |
| `2` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3232.70 | 3.09 |
| `2` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1782.84 | 2.81 |
| `2` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1109.57 | 0.90 |
| `2` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 92.69 | 107.89 |
| `2` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1113.68 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3289.23 | 3.04 |
| `2` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3121.54 | 1.60 |
| `2` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 44.43 | 112.54 |
| `2` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1800.81 | 2.78 |
| `2` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1829.91 | 2.73 |
| `2` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5906.00 | 1.69 |
| `2` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 19.37 | 51.62 |
| `2` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1818.90 | 2.75 |
| `2` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 48.18 | 103.78 |
| `2` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1104.16 | 0.91 |
| `2` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2041.91 | 0.49 |
| `2` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1113.79 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3267.99 | 3.06 |
| `2` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3108.65 | 1.61 |
| `2` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2033.78 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1901.07 | 2.63 |
| `2` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 45.15 | 110.74 |
| `2` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1880.28 | 2.66 |
| `2` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3091.81 | 1.62 |
| `2` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3128.88 | 1.60 |
| `2` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 20.02 | 49.96 |
| `2` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1111.34 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3245.18 | 3.08 |
| `2` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 52.20 | 95.80 |
| `2` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3301.07 | 3.03 |
| `2` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2042.37 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2035.75 | 0.49 |
| `2` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 44.87 | 111.44 |
| `2` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 90.97 | 109.93 |
| `2` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5918.35 | 1.69 |
| `2` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1100.33 | 0.91 |
| `2` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 87.75 | 113.95 |
| `3` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2038.00 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5909.02 | 1.69 |
| `3` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5915.64 | 1.69 |
| `3` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1116.58 | 0.90 |
| `3` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 19.36 | 51.64 |
| `3` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1107.48 | 0.90 |
| `3` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2024.94 | 0.49 |
| `3` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 19.07 | 52.44 |
| `3` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3053.76 | 1.64 |
| `3` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1793.85 | 2.79 |
| `3` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 45.64 | 109.55 |
| `3` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2044.59 | 0.49 |
| `3` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3038.09 | 1.65 |
| `3` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 44.40 | 112.61 |
| `3` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 44.78 | 111.65 |
| `3` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1098.84 | 0.91 |
| `3` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3100.00 | 1.61 |
| `3` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3119.77 | 1.60 |
| `3` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2069.62 | 0.48 |
| `3` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 21.35 | 46.83 |
| `3` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1816.01 | 2.75 |
| `3` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3304.22 | 3.03 |
| `3` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1811.06 | 2.76 |
| `3` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 139.14 | 71.87 |
| `3` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1829.60 | 2.73 |
| `3` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 35.40 | 28.25 |
| `3` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5968.65 | 1.68 |
| `3` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1803.66 | 2.77 |
| `3` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1124.28 | 0.89 |
| `3` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 88.65 | 112.80 |
| `3` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 18.17 | 55.03 |
| `3` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 17.88 | 55.93 |
| `3` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5984.71 | 1.67 |
| `3` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5913.79 | 1.69 |
| `3` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3260.39 | 3.07 |
| `3` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 126.36 | 79.14 |
| `3` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 18.60 | 53.76 |
| `3` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3188.48 | 1.57 |
| `3` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5906.77 | 1.69 |
| `3` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 88.21 | 113.36 |
| `3` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2106.44 | 0.47 |
| `3` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1103.79 | 0.91 |
| `3` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1783.40 | 2.80 |
| `3` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5945.23 | 1.68 |
| `3` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 87.92 | 113.74 |
| `3` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3011.12 | 1.66 |
| `3` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 41.68 | 119.95 |
| `3` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1101.70 | 0.91 |
| `3` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1109.88 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1798.35 | 2.78 |
| `3` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 82.08 | 60.92 |
| `3` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5946.80 | 1.68 |
| `3` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 90.11 | 110.98 |
| `3` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1109.77 | 0.90 |
| `3` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5913.15 | 1.69 |
| `3` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 19.71 | 50.74 |
| `3` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 43.47 | 115.02 |
| `3` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3272.43 | 3.06 |
| `3` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3294.04 | 3.04 |
| `3` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 69.95 | 71.48 |
| `3` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3068.06 | 1.63 |
| `3` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2032.63 | 0.49 |
| `3` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 88.15 | 113.44 |
| `3` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1097.30 | 0.91 |
| `3` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3268.99 | 3.06 |
| `3` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2023.50 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5923.21 | 1.69 |
| `3` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3020.41 | 1.66 |
| `3` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3255.75 | 3.07 |
| `3` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 89.82 | 111.34 |
| `3` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 19.55 | 51.15 |
| `3` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3220.82 | 3.10 |
| `3` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2032.41 | 0.49 |
| `3` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2037.99 | 0.49 |
| `3` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 19.05 | 52.49 |
| `3` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1865.01 | 2.68 |
| `3` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 110.51 | 90.49 |
| `3` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1807.43 | 2.77 |
| `3` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3283.42 | 3.05 |
| `3` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2045.59 | 0.49 |
| `3` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1878.98 | 2.66 |
| `3` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3078.75 | 1.62 |
| `3` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 45.53 | 109.80 |
| `3` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3288.82 | 3.04 |
| `3` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 88.71 | 56.36 |
| `3` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1113.10 | 0.90 |
| `3` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 92.35 | 108.28 |
| `3` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 44.14 | 113.27 |
| `3` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3275.34 | 3.05 |
| `3` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3165.01 | 1.58 |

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
- **Memory barrier differences:** CLI and KVM suites synchronize concurrent memory waves with stdin-pipe readiness/release acknowledgements (`BENCH_READY` / `BENCH_RELEASED`). HTTP run APIs lack bidirectional stdin streaming, so the API suite verifies in-guest readiness (`BENCH_READY` marker file in Silo `upper_dir`, demuxed `BENCH_READY` stdout in Podman logs) and releases all held workloads simultaneously via each engine's HTTP kill endpoint.
- **KVM serial diagnostics:** QEMU runs with `-chardev stdio,id=ser0,signal=off` and `loglevel=3 panic=-1` so normal boots remain quiet while kernel errors, oopses, and panics are preserved in per-failure diagnostic logs.
- **Offline regeneration:** `python3 scripts/bench_driver.py regen /home/codegrey/work/silo/docs/benchmarks/m05-publication-kvm/config-b-96m/runs/kvm-20261220T065208Z-d0bb57f-77e448 --strict`
