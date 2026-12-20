# Silo KVM Benchmark Report (Publication Harness)

- **Run ID:** `kvm-20261220T064037Z-d0bb57f-5d19f1`
- **Methodology Validation:** **`FAIL`** (data_integrity=`FAIL`, execution_reliability=`FAIL`, latency=`FAIL`, memory=`FAIL`, throughput=`FAIL`)
- **Timestamp (UTC):** `2026-12-20T06:40:37Z`
- **Harness Git Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (dirty: `False`)
- **Embedded Binary Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (vcs.modified: `False`)
- **Binary SHA-256:** `38059460184bd4e688993b9ab224f246e635c6925ab1dd8d106803d667dbd92a` (`9728160` bytes, `static`)
- **Compiler:** `go1.27.5-X:nodwarf5` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd, vcs.time=2026-12-20T06:37:59Z, vcs.modified=false`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** Silo=`64` MiB (`67108864` B), Guest VM=`64` MiB, `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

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
| `warmups_all_passed` | `reliability` | **FAIL** | warmup_attempts=24, warmup_failures=1, sessions=['1', '2'] |
| `attempts_non_empty` | `integrity` | **PASS** | attempts=300 |
| `attempts_unique_and_ordered` | `integrity` | **PASS** | dup_attempt_keys=0, dup_orders=0 |
| `equal_principal_sample_counts` | `integrity` | **PASS** | counts_per_session_workload=[100], expected_runs=100 |
| `all_sessions_present_in_attempts` | `integrity` | **FAIL** | expected=['1', '2', '3'], found=['1'] |
| `no_invalid_attempt_status` | `integrity` | **PASS** | invalid_statuses=0 |
| `valid_finite_attempt_timings` | `integrity` | **PASS** | bad_timings=0 |
| `attempt_zero_failures` | `reliability` | **PASS** | failures=0, timeouts=0 |
| `schedule_correspondence` | `integrity` | **FAIL** | missing=['session-2.json', 'session-3.json'], mismatch=[] |
| `memory_non_empty_all_sessions` | `integrity` | **FAIL** | memory_samples=90, sessions=['1'], schedule=missing=['session-2.json', 'session-3.json'], mismatch=[] |
| `memory_null_value_integrity` | `integrity` | **PASS** | memory_samples=90, bad_mem_vals=0 |
| `memory_overlap_integrity` | `reliability` | **FAIL** | memory_samples=90, invalid_overlap=8, bad_mem_vals=0 |
| `throughput_non_empty_all_sessions` | `integrity` | **FAIL** | throughput_waves=90, jobs=480, sessions=['1'], schedule=missing=['session-2.json', 'session-3.json'], mismatch=[] |
| `throughput_math_and_timing` | `integrity` | **PASS** | tp_math_errs=0, tp_job_timing_errs=0, dup_tp_jobs=0 |
| `throughput_zero_failures` | `reliability` | **FAIL** | job_failures=5, job_timeouts=0 |
| `zero_leftovers_after_recovery` | `reliability` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`qemu_kvm_microvm`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`qemu_kvm_q35`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`silo`, transport=`cli`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

- **QEMU artifacts:** kernel=`/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt` (sha256=`65d640f2b04cfe36a714240a966071596b19fa60a0a9652ec76ab3a67993a823`, `11744256` B), initrd_fast_sha256=`d8bf3fee12f04bb1b23852e943d1455fa1ca675f4a2ccbe525579ee70ba4b720`, initrd_barrier_sha256=`720d4c1ff1703eab7723511738d0c0dd3816fe088537957baa5e4415f85aa99f`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, ksm=`0`
- **QEMU q35 argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "q35,accel=kvm", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init"]`
- **QEMU microvm argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t"]`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.043 | 2005.999 | 2004.400 | 2016.179 | null (n<1000) | 2078.569 | 9.732 |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2023.826 | 2037.308 | 2035.980 | 2049.035 | null (n<1000) | 2107.722 | 9.907 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1065.697 | 1079.520 | 1076.196 | 1087.651 | null (n<1000) | 1170.300 | 15.810 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1090.743 | 1111.405 | 1108.766 | 1121.193 | null (n<1000) | 1204.619 | 16.480 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.547 | 13.694 | 13.064 | 16.904 | null (n<1000) | 19.212 | 1.671 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.095 | 18.634 | 17.984 | 21.693 | null (n<1000) | 26.880 | 1.832 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.043 | 2005.999 | 2004.400 | 2016.179 | null (n<1000) | 2078.569 | 9.732 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2023.826 | 2037.308 | 2035.980 | 2049.035 | null (n<1000) | 2107.722 | 9.907 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1065.697 | 1079.520 | 1076.196 | 1087.651 | null (n<1000) | 1170.300 | 15.810 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1090.743 | 1111.405 | 1108.766 | 1121.193 | null (n<1000) | 1204.619 | 16.480 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.547 | 13.694 | 13.064 | 16.904 | null (n<1000) | 19.212 | 1.671 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.095 | 18.634 | 17.984 | 21.693 | null (n<1000) | 26.880 | 1.832 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 1 | `silo_alpine` | 10 | `true` | 9.00 | 8.98 | 236.0 | 0.91 | verified |
| `1` | 1 | `silo_alpine` | 3 | `true` | 9.11 | 9.10 | 240.0 | 2.02 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.75 | 457.08 | null | 435.46 | verified |
| `1` | 10 | `qemu_kvm_q35` | 6 | `true` | 1123.68 | 912.94 | null | 945.12 | verified |
| `1` | 5 | `silo_alpine` | 5 | `true` | 45.92 | 15.44 | 2984.0 | 5.26 | verified |
| `1` | 1 | `qemu_kvm_q35` | 8 | `true` | 111.99 | 96.35 | null | 69.06 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.31 | 95.76 | null | 79.89 | verified |
| `1` | 1 | `silo_alpine` | 8 | `true` | 8.99 | 8.97 | 248.0 | 0.60 | verified |
| `1` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.20 | 461.45 | null | 446.54 | verified |
| `1` | 10 | `qemu_kvm_q35` | 2 | `true` | 1123.09 | 912.34 | null | 895.29 | verified |
| `1` | 10 | `silo_alpine` | 9 | `true` | 90.82 | 22.18 | 4940.0 | 6.95 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.04 | 903.41 | null | 849.22 | verified |
| `1` | 10 | `qemu_kvm_q35` | 3 | `true` | 1123.13 | 912.10 | null | 931.91 | verified |
| `1` | 5 | `qemu_kvm_q35` | 7 | `false` | null | null | null | null | guest_memory_panic;ready_count=4!=expected=5;failed_jobs=1 |
| `1` | 10 | `silo_alpine` | 4 | `true` | 92.20 | 23.64 | 4528.0 | 7.04 | verified |
| `1` | 5 | `qemu_kvm_q35` | 10 | `true` | 561.73 | 461.68 | null | 371.06 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.53 | 95.80 | null | 91.23 | verified |
| `1` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.36 | 96.68 | null | 77.36 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 6 | `true` | 556.49 | 456.75 | null | 441.77 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 8 | `true` | 555.67 | 456.84 | null | 373.80 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 2 | `true` | 555.97 | 456.74 | null | 409.75 | verified |
| `1` | 10 | `qemu_kvm_q35` | 5 | `false` | null | null | null | null | guest_memory_panic;ready_count=8!=expected=10;failed_jobs=2 |
| `1` | 10 | `silo_alpine` | 5 | `true` | 92.02 | 23.33 | 4980.0 | 6.82 | verified |
| `1` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.26 | 96.65 | null | 59.41 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.67 | 903.52 | null | 866.40 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1112.43 | 903.37 | null | 898.79 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.32 | 903.49 | null | 864.91 | verified |
| `1` | 5 | `silo_alpine` | 4 | `true` | 45.98 | 15.49 | 2504.0 | 8.16 | verified |
| `1` | 5 | `silo_alpine` | 9 | `true` | 45.31 | 15.01 | 2460.0 | 2.35 | verified |
| `1` | 1 | `silo_alpine` | 4 | `true` | 8.95 | 8.94 | 512.0 | 0.00 | verified |
| `1` | 5 | `qemu_kvm_q35` | 3 | `false` | null | null | null | null | guest_memory_panic;ready_count=4!=expected=5;failed_jobs=1 |
| `1` | 5 | `qemu_kvm_q35` | 9 | `false` | null | null | null | null | guest_memory_panic;ready_count=4!=expected=5;failed_jobs=1 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.35 | 95.71 | null | 75.54 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.41 | 903.48 | null | 876.14 | verified |
| `1` | 1 | `silo_alpine` | 7 | `true` | 9.02 | 9.00 | 256.0 | 1.52 | verified |
| `1` | 10 | `qemu_kvm_q35` | 7 | `true` | 1123.20 | 912.55 | null | 934.18 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1113.13 | 903.30 | null | 879.19 | verified |
| `1` | 5 | `qemu_kvm_q35` | 1 | `false` | null | null | null | null | guest_memory_panic;ready_count=4!=expected=5;failed_jobs=1 |
| `1` | 5 | `qemu_kvm_q35` | 6 | `true` | 561.95 | 461.65 | null | 446.71 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.57 | 457.02 | null | 433.27 | verified |
| `1` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.31 | 96.62 | null | 77.87 | verified |
| `1` | 1 | `silo_alpine` | 9 | `true` | 8.93 | 8.91 | 504.0 | -0.36 | verified |
| `1` | 5 | `qemu_kvm_q35` | 8 | `true` | 561.55 | 461.57 | null | 443.30 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.57 | 456.68 | null | 431.97 | verified |
| `1` | 5 | `silo_alpine` | 6 | `true` | 45.92 | 15.36 | 3564.0 | 7.19 | verified |
| `1` | 10 | `silo_alpine` | 6 | `true` | 91.35 | 22.64 | 5024.0 | 5.81 | verified |
| `1` | 5 | `silo_alpine` | 2 | `true` | 45.80 | 15.31 | 3896.0 | 0.00 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.51 | 95.76 | null | 61.88 | verified |
| `1` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.33 | 96.67 | null | 79.54 | verified |
| `1` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.49 | 96.83 | null | 98.76 | verified |
| `1` | 5 | `silo_alpine` | 8 | `true` | 45.45 | 15.16 | 2308.0 | 3.48 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1113.49 | 903.46 | null | 881.09 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.26 | 95.67 | null | 85.32 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.45 | 95.67 | null | 88.36 | verified |
| `1` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.53 | 96.76 | null | 77.78 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.18 | 95.56 | null | 72.13 | verified |
| `1` | 1 | `silo_alpine` | 6 | `true` | 9.30 | 9.29 | 512.0 | 0.54 | verified |
| `1` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.48 | 96.77 | null | 87.05 | verified |
| `1` | 5 | `qemu_kvm_q35` | 5 | `false` | null | null | null | null | guest_memory_panic;ready_count=4!=expected=5;failed_jobs=1 |
| `1` | 10 | `qemu_kvm_q35` | 1 | `true` | 1123.12 | 912.27 | null | 916.39 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.36 | 457.03 | null | 431.80 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.27 | 95.69 | null | 74.11 | verified |
| `1` | 10 | `silo_alpine` | 10 | `true` | 92.16 | 23.62 | 5384.0 | 10.59 | verified |
| `1` | 5 | `silo_alpine` | 7 | `true` | 45.91 | 15.45 | 3932.0 | 0.00 | verified |
| `1` | 1 | `silo_alpine` | 1 | `true` | 9.35 | 9.33 | 256.0 | 0.06 | verified |
| `1` | 10 | `silo_alpine` | 8 | `true` | 91.25 | 22.45 | 5264.0 | 5.07 | verified |
| `1` | 10 | `qemu_kvm_q35` | 10 | `false` | null | null | null | null | guest_memory_panic;ready_count=8!=expected=10;failed_jobs=2 |
| `1` | 10 | `qemu_kvm_q35` | 4 | `true` | 1122.86 | 911.71 | null | 890.05 | verified |
| `1` | 10 | `silo_alpine` | 7 | `true` | 90.80 | 22.48 | 5488.0 | 14.41 | verified |
| `1` | 1 | `silo_alpine` | 2 | `true` | 9.03 | 9.01 | 248.0 | 0.00 | verified |
| `1` | 10 | `silo_alpine` | 3 | `true` | 91.82 | 23.17 | 5428.0 | 8.43 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.73 | 457.04 | null | 405.12 | verified |
| `1` | 10 | `silo_alpine` | 1 | `true` | 91.38 | 22.93 | 4932.0 | 8.63 | verified |
| `1` | 10 | `silo_alpine` | 2 | `true` | 91.38 | 22.72 | 4916.0 | 1.35 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.11 | 903.49 | null | 845.46 | verified |
| `1` | 1 | `silo_alpine` | 5 | `true` | 9.22 | 9.21 | 512.0 | 2.02 | verified |
| `1` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.14 | 96.61 | null | 83.84 | verified |
| `1` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.09 | 96.55 | null | 93.83 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 7 | `true` | 557.00 | 456.88 | null | 410.05 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.23 | 95.71 | null | 88.22 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1113.59 | 903.42 | null | 856.58 | verified |
| `1` | 5 | `silo_alpine` | 1 | `true` | 45.93 | 15.52 | 2396.0 | 1.57 | verified |
| `1` | 5 | `silo_alpine` | 3 | `true` | 45.65 | 15.16 | 4088.0 | 2.19 | verified |
| `1` | 10 | `qemu_kvm_q35` | 8 | `true` | 1123.61 | 912.16 | null | 892.80 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 10 | `true` | 555.57 | 456.64 | null | 447.71 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.48 | 95.62 | null | 87.57 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.25 | 903.43 | null | 879.51 | verified |
| `1` | 10 | `qemu_kvm_q35` | 9 | `false` | null | null | null | null | guest_memory_panic;ready_count=9!=expected=10;failed_jobs=1 |
| `1` | 5 | `silo_alpine` | 10 | `true` | 46.28 | 15.69 | 3212.0 | 11.36 | verified |
| `1` | 5 | `qemu_kvm_q35` | 2 | `true` | 561.43 | 461.29 | null | 434.32 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1141.65 | 0.88 |
| `1` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3217.90 | 3.11 |
| `1` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1110.61 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1854.15 | 2.70 |
| `1` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 41.96 | 119.15 |
| `1` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5929.28 | 1.69 |
| `1` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1820.98 | 2.75 |
| `1` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 126.28 | 79.19 |
| `1` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 42.70 | 117.09 |
| `1` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1107.23 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 1 | 5 | 4 | 1 | 0 | 1874.19 | 2.13 |
| `1` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5903.52 | 1.69 |
| `1` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3137.77 | 1.59 |
| `1` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 89.25 | 112.05 |
| `1` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3203.20 | 1.56 |
| `1` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 18.89 | 52.94 |
| `1` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3109.51 | 1.61 |
| `1` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2040.85 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1787.81 | 2.80 |
| `1` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1145.40 | 0.87 |
| `1` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 87.42 | 114.38 |
| `1` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1796.13 | 2.78 |
| `1` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2053.56 | 0.49 |
| `1` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 45.00 | 111.11 |
| `1` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3058.84 | 1.64 |
| `1` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3082.66 | 1.62 |
| `1` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3074.82 | 1.63 |
| `1` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 43.21 | 115.72 |
| `1` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 17.78 | 56.25 |
| `1` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 90.11 | 110.98 |
| `1` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5900.99 | 1.70 |
| `1` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2036.57 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2036.85 | 0.49 |
| `1` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3272.07 | 3.06 |
| `1` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 61.41 | 81.42 |
| `1` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3046.57 | 1.64 |
| `1` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5927.69 | 1.69 |
| `1` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 87.76 | 113.95 |
| `1` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3206.24 | 3.12 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2042.43 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1804.41 | 2.77 |
| `1` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5989.14 | 1.67 |
| `1` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 18.87 | 53.01 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2033.55 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1105.94 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 6 | 5 | 4 | 1 | 0 | 1880.04 | 2.13 |
| `1` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 17.62 | 56.76 |
| `1` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 88.39 | 113.14 |
| `1` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 18.75 | 53.32 |
| `1` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 43.62 | 114.64 |
| `1` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 18.51 | 54.02 |
| `1` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3027.49 | 1.65 |
| `1` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2049.64 | 0.49 |
| `1` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 17.50 | 57.15 |
| `1` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 44.42 | 112.57 |
| `1` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5901.92 | 1.69 |
| `1` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1791.65 | 2.79 |
| `1` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 80.74 | 61.93 |
| `1` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 90.26 | 110.79 |
| `1` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3109.54 | 1.61 |
| `1` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3237.83 | 3.09 |
| `1` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2046.36 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2034.85 | 0.49 |
| `1` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 90.87 | 110.05 |
| `1` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 45.11 | 110.84 |
| `1` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5944.08 | 1.68 |
| `1` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 42.87 | 116.64 |
| `1` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 19.02 | 52.58 |
| `1` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1793.87 | 2.79 |
| `1` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1135.99 | 0.88 |
| `1` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3219.82 | 3.11 |
| `1` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3084.90 | 1.62 |
| `1` | 5 | `qemu_kvm_q35` | 9 | 5 | 4 | 1 | 0 | 1877.83 | 2.13 |
| `1` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1111.07 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3257.97 | 3.07 |
| `1` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1108.66 | 0.90 |
| `1` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2034.69 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1152.98 | 0.87 |
| `1` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 18.25 | 54.80 |
| `1` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5886.62 | 1.70 |
| `1` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 88.47 | 113.03 |
| `1` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1109.42 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 9 | 10 | 9 | 1 | 0 | 3273.67 | 2.75 |
| `1` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 136.65 | 73.18 |
| `1` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5921.32 | 1.69 |
| `1` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 21.74 | 46.00 |
| `1` | 10 | `qemu_kvm_q35` | 5 | 10 | 9 | 1 | 0 | 3260.16 | 2.76 |
| `1` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3321.76 | 3.01 |
| `1` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5889.36 | 1.70 |
| `1` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3224.68 | 3.10 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen /home/codegrey/work/silo/docs/benchmarks/m05-publication-kvm/config-a-64m/runs/kvm-20261220T064037Z-d0bb57f-5d19f1 --strict`
