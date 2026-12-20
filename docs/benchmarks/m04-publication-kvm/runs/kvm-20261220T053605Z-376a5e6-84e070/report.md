# Silo KVM Benchmark Report (Publication Harness)

- **Run ID:** `kvm-20261220T053605Z-376a5e6-84e070`
- **Methodology Validation:** **`FAIL`** (latency=`PASS`, memory=`FAIL`, throughput=`PASS`)
- **Timestamp (UTC):** `2026-12-20T05:36:05Z`
- **Harness Git Revision:** `376a5e6000b966b8eb44f4b56f890b88b9c16ea0` (dirty: `False`)
- **Embedded Binary Revision:** `376a5e6000b966b8eb44f4b56f890b88b9c16ea0` (vcs.modified: `False`)
- **Binary SHA-256:** `c6232dfb9227a8d45449529bef57b68c4f65fab8eaa78b6c08c93d6567843d2a` (`9728160` bytes, `static`)
- **Compiler:** `go1.27.5-X:nodwarf5` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=376a5e6000b966b8eb44f4b56f890b88b9c16ea0, vcs.time=2026-12-20T05:19:29Z, vcs.modified=false`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** `64` MiB (`67108864` B), `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

## 1. Methodology Validation (PASS / FAIL)

| Check | Status | Detail |
| :--- | :--- | :--- |
| `mandatory_evidence_files` | **PASS** | all present |
| `mandatory_metadata_fields` | **PASS** | all populated |
| `clean_committed_build` | **PASS** | harness_dirty=False, embedded_vcs_modified=False |
| `binary_hash_verified` | **PASS** | matches expected SHA-256 |
| `alpine_identity_parity` | **PASS** | QEMU initramfs built directly from Silo's cached Alpine BusyBox & loader |
| `effective_limits_verified` | **PASS** | silo=True |
| `sessions_and_distinct_seeds` | **PASS** | sessions=3, seeds=[20261219, 20262228, 20263237] |
| `warmups_all_passed` | **PASS** | warmup_attempts=45, warmup_failures=0, sessions=['1', '2', '3'] |
| `attempts_non_empty` | **PASS** | attempts=900 |
| `attempts_unique_and_ordered` | **PASS** | dup_attempt_keys=0, dup_orders=0 |
| `equal_principal_sample_counts` | **PASS** | counts_per_session_workload=[100], expected_runs=100 |
| `all_sessions_present_in_attempts` | **PASS** | expected=['1', '2', '3'], found=['1', '2', '3'] |
| `no_invalid_attempt_status` | **PASS** | invalid_statuses=0 |
| `valid_finite_attempt_timings` | **PASS** | bad_timings=0 |
| `schedule_correspondence` | **PASS** | 1:1 match |
| `memory_non_empty_all_sessions` | **PASS** | memory_samples=270, sessions=['1', '2', '3'], schedule=1:1 match |
| `memory_overlap_integrity` | **FAIL** | memory_samples=270, invalid_overlap=9, bad_mem_vals=0 |
| `throughput_non_empty_all_sessions` | **PASS** | throughput_waves=270, jobs=1440, sessions=['1', '2', '3'], schedule=1:1 match |
| `throughput_math_and_timing` | **PASS** | tp_math_errs=0, tp_job_timing_errs=0, dup_tp_jobs=0 |
| `zero_leftovers_after_recovery` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`qemu_kvm_microvm`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`qemu_kvm_q35`**: version=`QEMU emulator version 11.1.3 (qemu-11.1.3-1.fc45)`, transport=`serial-stdio`, storage=`initramfs`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`silo`, transport=`cli`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

- **QEMU artifacts:** kernel=`/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt` (sha256=`65d640f2b04cfe36a714240a966071596b19fa60a0a9652ec76ab3a67993a823`, `11744256` B), initrd_fast_sha256=`70a9c7628d8c0929208acebc1fe454c9220e15ace07f4af38476dbd4b1e7819f`, initrd_barrier_sha256=`68f56f96fc6aa8a7d963227d31e3cd5d34c0b51b041e5f2d73ddb726e4b0507c`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, ksm=`0`
- **QEMU q35 argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "q35,accel=kvm", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init"]`
- **QEMU microvm argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off", "-m", "64M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t"]`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.333 | 2006.039 | 2004.054 | 2029.814 | null (n<1000) | 2043.333 | 8.210 |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2021.581 | 2037.362 | 2036.041 | 2060.383 | null (n<1000) | 2075.864 | 8.990 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1065.639 | 1078.119 | 1076.398 | 1083.873 | null (n<1000) | 1163.296 | 11.461 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1091.613 | 1110.335 | 1108.906 | 1119.626 | null (n<1000) | 1199.820 | 12.611 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 30.139 | 34.632 | 33.847 | 39.549 | null (n<1000) | 70.305 | 4.654 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 35.302 | 39.814 | 38.873 | 44.660 | null (n<1000) | 76.075 | 4.791 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.631 | 2008.334 | 2004.834 | 2032.030 | null (n<1000) | 2076.323 | 14.253 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2025.838 | 2040.185 | 2036.555 | 2063.665 | null (n<1000) | 2107.852 | 14.590 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 98 | 2 | 0 | 0 | 2.00% | 0.00% | 1064.348 | 1077.477 | 1076.593 | 1093.366 | null (n<1000) | 1117.416 | 6.532 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 98 | 2 | 0 | 0 | 2.00% | 0.00% | 1087.623 | 1109.050 | 1108.513 | 1120.991 | null (n<1000) | 1149.275 | 7.641 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 30.119 | 34.867 | 34.108 | 40.011 | null (n<1000) | 62.199 | 4.072 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 35.053 | 40.082 | 39.199 | 45.202 | null (n<1000) | 67.937 | 4.180 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.387 | 2005.590 | 2004.424 | 2016.484 | null (n<1000) | 2073.935 | 8.900 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2020.941 | 2037.383 | 2036.059 | 2047.831 | null (n<1000) | 2104.434 | 9.215 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 96 | 4 | 0 | 0 | 4.00% | 0.00% | 1066.433 | 1078.291 | 1076.716 | 1089.898 | null (n<1000) | 1134.372 | 9.530 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 96 | 4 | 0 | 0 | 4.00% | 0.00% | 1085.908 | 1110.631 | 1109.445 | 1124.472 | null (n<1000) | 1164.666 | 10.292 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 30.317 | 34.358 | 33.953 | 39.407 | null (n<1000) | 42.899 | 2.532 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 35.178 | 39.468 | 38.988 | 44.353 | null (n<1000) | 47.666 | 2.583 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.333 | 2006.654 | 2004.436 | 2027.598 | null (n<1000) | 2076.323 | 10.828 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 2020.941 | 2038.310 | 2036.236 | 2058.945 | null (n<1000) | 2107.852 | 11.275 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 300 | 294 | 6 | 0 | 0 | 2.00% | 0.00% | 1064.348 | 1077.961 | 1076.573 | 1089.388 | null (n<1000) | 1163.296 | 9.385 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 300 | 294 | 6 | 0 | 0 | 2.00% | 0.00% | 1085.908 | 1110.003 | 1108.890 | 1122.628 | null (n<1000) | 1199.820 | 10.386 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 30.119 | 34.619 | 33.968 | 39.658 | null (n<1000) | 70.305 | 3.851 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 35.053 | 39.788 | 39.067 | 44.776 | null (n<1000) | 76.075 | 3.957 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 1 | `silo_alpine` | 10 | `true` | 9.16 | 9.14 | 1096.0 | 2.24 | verified |
| `1` | 1 | `silo_alpine` | 3 | `true` | 9.22 | 9.21 | 800.0 | 0.02 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.41 | 457.13 | null | 418.64 | verified |
| `1` | 10 | `qemu_kvm_q35` | 6 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `1` | 5 | `silo_alpine` | 5 | `true` | 44.92 | 14.59 | 2492.0 | 11.70 | verified |
| `1` | 1 | `qemu_kvm_q35` | 8 | `true` | 112.24 | 96.51 | null | 99.74 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.20 | 95.59 | null | 79.58 | verified |
| `1` | 1 | `silo_alpine` | 8 | `true` | 9.01 | 8.99 | 696.0 | 2.60 | verified |
| `1` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.01 | 461.25 | null | 441.69 | verified |
| `1` | 10 | `qemu_kvm_q35` | 2 | `true` | 1122.28 | 911.93 | null | 923.70 | verified |
| `1` | 10 | `silo_alpine` | 9 | `true` | 91.26 | 22.58 | 2748.0 | 25.29 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.16 | 903.44 | null | 837.59 | verified |
| `1` | 10 | `qemu_kvm_q35` | 3 | `true` | 1123.65 | 912.64 | null | 923.65 | verified |
| `1` | 5 | `qemu_kvm_q35` | 7 | `true` | 560.16 | 461.38 | null | 436.43 | verified |
| `1` | 10 | `silo_alpine` | 4 | `true` | 91.88 | 23.26 | 3288.0 | 10.70 | verified |
| `1` | 5 | `qemu_kvm_q35` | 10 | `true` | 560.77 | 461.18 | null | 413.95 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.22 | 95.65 | null | 90.56 | verified |
| `1` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.15 | 96.52 | null | 80.73 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 6 | `true` | 557.08 | 457.32 | null | 407.18 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 8 | `true` | 555.09 | 456.80 | null | 391.34 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 2 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `1` | 10 | `qemu_kvm_q35` | 5 | `true` | 1123.75 | 912.49 | null | 884.77 | verified |
| `1` | 10 | `silo_alpine` | 5 | `true` | 90.91 | 22.49 | 2124.0 | 21.34 | verified |
| `1` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.28 | 96.57 | null | 91.17 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.54 | 903.54 | null | 857.39 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1113.18 | 903.45 | null | 860.29 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.22 | 903.47 | null | 884.34 | verified |
| `1` | 5 | `silo_alpine` | 4 | `true` | 45.81 | 15.54 | 3496.0 | 7.23 | verified |
| `1` | 5 | `silo_alpine` | 9 | `true` | 45.20 | 14.80 | 2580.0 | 0.48 | verified |
| `1` | 1 | `silo_alpine` | 4 | `true` | 9.04 | 9.03 | 716.0 | 0.01 | verified |
| `1` | 5 | `qemu_kvm_q35` | 3 | `true` | 561.40 | 461.64 | null | 432.97 | verified |
| `1` | 5 | `qemu_kvm_q35` | 9 | `true` | 561.00 | 461.37 | null | 443.39 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.07 | 95.64 | null | 74.68 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.09 | 903.40 | null | 881.78 | verified |
| `1` | 1 | `silo_alpine` | 7 | `true` | 9.28 | 9.26 | 780.0 | 1.02 | verified |
| `1` | 10 | `qemu_kvm_q35` | 7 | `true` | 1123.56 | 912.45 | null | 933.74 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1112.97 | 903.45 | null | 811.38 | verified |
| `1` | 5 | `qemu_kvm_q35` | 1 | `true` | 562.01 | 461.68 | null | 410.14 | verified |
| `1` | 5 | `qemu_kvm_q35` | 6 | `true` | 560.50 | 461.44 | null | 452.35 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 9 | `true` | 555.72 | 456.95 | null | 440.18 | verified |
| `1` | 1 | `qemu_kvm_q35` | 5 | `true` | 111.91 | 96.49 | null | 79.75 | verified |
| `1` | 1 | `silo_alpine` | 9 | `true` | 9.25 | 9.24 | 576.0 | 0.24 | verified |
| `1` | 5 | `qemu_kvm_q35` | 8 | `true` | 561.45 | 461.38 | null | 424.44 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.36 | 456.83 | null | 439.18 | verified |
| `1` | 5 | `silo_alpine` | 6 | `true` | 45.30 | 14.84 | 2560.0 | 17.27 | verified |
| `1` | 10 | `silo_alpine` | 6 | `true` | 91.21 | 22.54 | 3004.0 | 12.30 | verified |
| `1` | 5 | `silo_alpine` | 2 | `true` | 45.85 | 15.37 | 2036.0 | 0.22 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.32 | 95.68 | null | 85.42 | verified |
| `1` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.18 | 96.61 | null | 82.04 | verified |
| `1` | 1 | `qemu_kvm_q35` | 2 | `true` | 111.89 | 96.38 | null | 75.61 | verified |
| `1` | 5 | `silo_alpine` | 8 | `true` | 45.19 | 14.70 | 2440.0 | 7.17 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1113.66 | 903.62 | null | 876.82 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.48 | 95.61 | null | 85.04 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.54 | 95.88 | null | 82.51 | verified |
| `1` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.25 | 96.63 | null | 105.44 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.20 | 95.64 | null | 85.50 | verified |
| `1` | 1 | `silo_alpine` | 6 | `true` | 9.11 | 9.09 | 1024.0 | 1.11 | verified |
| `1` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.10 | 96.65 | null | 95.38 | verified |
| `1` | 5 | `qemu_kvm_q35` | 5 | `true` | 562.05 | 461.80 | null | 420.28 | verified |
| `1` | 10 | `qemu_kvm_q35` | 1 | `true` | 1123.49 | 912.47 | null | 892.05 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.94 | 457.03 | null | 442.24 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.01 | 95.65 | null | 64.88 | verified |
| `1` | 10 | `silo_alpine` | 10 | `true` | 92.27 | 23.65 | 3756.0 | 15.81 | verified |
| `1` | 5 | `silo_alpine` | 7 | `true` | 45.37 | 14.82 | 2120.0 | 0.42 | verified |
| `1` | 1 | `silo_alpine` | 1 | `true` | 9.19 | 9.17 | 968.0 | -2.29 | verified |
| `1` | 10 | `silo_alpine` | 8 | `true` | 91.57 | 22.81 | 2816.0 | 9.95 | verified |
| `1` | 10 | `qemu_kvm_q35` | 10 | `true` | 1123.73 | 912.16 | null | 876.86 | verified |
| `1` | 10 | `qemu_kvm_q35` | 4 | `true` | 1122.43 | 911.96 | null | 899.62 | verified |
| `1` | 10 | `silo_alpine` | 7 | `true` | 90.79 | 22.63 | 3140.0 | 28.48 | verified |
| `1` | 1 | `silo_alpine` | 2 | `true` | 9.16 | 9.14 | 816.0 | 0.00 | verified |
| `1` | 10 | `silo_alpine` | 3 | `true` | 91.17 | 22.56 | 2752.0 | 1.25 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.65 | 457.04 | null | 398.25 | verified |
| `1` | 10 | `silo_alpine` | 1 | `true` | 91.54 | 23.09 | 2424.0 | 13.98 | verified |
| `1` | 10 | `silo_alpine` | 2 | `true` | 91.32 | 22.59 | 3208.0 | 4.50 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.12 | 903.65 | null | 854.52 | verified |
| `1` | 1 | `silo_alpine` | 5 | `true` | 8.95 | 8.94 | 596.0 | 2.12 | verified |
| `1` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.12 | 96.50 | null | 86.22 | verified |
| `1` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.45 | 96.64 | null | 91.64 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.90 | 457.14 | null | 425.21 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.38 | 95.69 | null | 85.30 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1113.75 | 903.63 | null | 883.34 | verified |
| `1` | 5 | `silo_alpine` | 1 | `true` | 45.99 | 15.44 | 3116.0 | 6.04 | verified |
| `1` | 5 | `silo_alpine` | 3 | `true` | 45.54 | 15.23 | 3012.0 | 0.39 | verified |
| `1` | 10 | `qemu_kvm_q35` | 8 | `true` | 1123.07 | 912.26 | null | 911.46 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 10 | `true` | 557.00 | 457.13 | null | 420.45 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.33 | 95.78 | null | 74.54 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.55 | 903.47 | null | 890.16 | verified |
| `1` | 10 | `qemu_kvm_q35` | 9 | `true` | 1122.91 | 912.20 | null | 881.69 | verified |
| `1` | 5 | `silo_alpine` | 10 | `true` | 45.93 | 15.41 | 2312.0 | 16.24 | verified |
| `1` | 5 | `qemu_kvm_q35` | 2 | `true` | 560.57 | 461.70 | null | 446.68 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.76 | 903.44 | null | 867.33 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1113.22 | 903.61 | null | 871.63 | verified |
| `2` | 10 | `silo_alpine` | 7 | `true` | 91.42 | 22.82 | 2496.0 | 16.43 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.41 | 903.56 | null | 867.38 | verified |
| `2` | 10 | `qemu_kvm_q35` | 4 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `2` | 10 | `silo_alpine` | 8 | `true` | 92.18 | 23.68 | 2916.0 | 27.80 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.42 | 95.83 | null | 90.78 | verified |
| `2` | 1 | `silo_alpine` | 6 | `true` | 9.16 | 9.14 | 696.0 | 0.00 | verified |
| `2` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.95 | 461.86 | null | 418.96 | verified |
| `2` | 5 | `qemu_kvm_q35` | 10 | `true` | 560.41 | 461.36 | null | 410.45 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.77 | 457.21 | null | 459.09 | verified |
| `2` | 1 | `silo_alpine` | 10 | `true` | 9.25 | 9.23 | 1028.0 | 0.71 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 6 | `true` | 557.00 | 457.13 | null | 400.91 | verified |
| `2` | 10 | `qemu_kvm_q35` | 2 | `true` | 1122.85 | 912.05 | null | 887.13 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.49 | 95.87 | null | 65.70 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.23 | 903.53 | null | 854.70 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.58 | 903.56 | null | 888.43 | verified |
| `2` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.27 | 96.46 | null | 74.41 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 4 | `true` | 556.33 | 457.16 | null | 437.76 | verified |
| `2` | 10 | `qemu_kvm_q35` | 10 | `true` | 1123.66 | 912.44 | null | 909.72 | verified |
| `2` | 1 | `silo_alpine` | 7 | `true` | 9.21 | 9.20 | 724.0 | 0.49 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1112.98 | 903.50 | null | 848.53 | verified |
| `2` | 10 | `silo_alpine` | 2 | `true` | 91.29 | 22.92 | 3944.0 | 17.07 | verified |
| `2` | 10 | `qemu_kvm_q35` | 7 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `2` | 5 | `qemu_kvm_q35` | 7 | `true` | 561.86 | 461.99 | null | 433.76 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.42 | 95.89 | null | 70.08 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.47 | 95.82 | null | 80.14 | verified |
| `2` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.40 | 96.75 | null | 87.29 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.32 | 95.67 | null | 75.73 | verified |
| `2` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.43 | 96.81 | null | 87.29 | verified |
| `2` | 1 | `silo_alpine` | 2 | `true` | 9.12 | 9.11 | 620.0 | -0.34 | verified |
| `2` | 1 | `silo_alpine` | 4 | `true` | 9.21 | 9.19 | 740.0 | 0.36 | verified |
| `2` | 10 | `qemu_kvm_q35` | 3 | `true` | 1123.48 | 912.48 | null | 919.64 | verified |
| `2` | 5 | `silo_alpine` | 1 | `true` | 45.86 | 15.38 | 2704.0 | 3.64 | verified |
| `2` | 1 | `qemu_kvm_q35` | 8 | `true` | 111.97 | 96.51 | null | 81.36 | verified |
| `2` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.21 | 96.63 | null | 85.64 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.61 | 457.19 | null | 425.59 | verified |
| `2` | 5 | `qemu_kvm_q35` | 5 | `true` | 559.82 | 461.50 | null | 472.10 | verified |
| `2` | 10 | `qemu_kvm_q35` | 8 | `true` | 1123.09 | 912.46 | null | 892.19 | verified |
| `2` | 10 | `qemu_kvm_q35` | 1 | `true` | 1122.55 | 912.10 | null | 865.50 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 2 | `true` | 556.98 | 457.28 | null | 456.72 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.18 | 95.72 | null | 83.10 | verified |
| `2` | 1 | `silo_alpine` | 8 | `true` | 9.07 | 9.05 | 980.0 | 0.75 | verified |
| `2` | 5 | `qemu_kvm_q35` | 3 | `true` | 562.05 | 461.79 | null | 428.98 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.62 | 457.08 | null | 428.00 | verified |
| `2` | 5 | `qemu_kvm_q35` | 6 | `true` | 560.30 | 461.31 | null | 444.61 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.32 | 95.72 | null | 92.88 | verified |
| `2` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.46 | 96.79 | null | 93.28 | verified |
| `2` | 5 | `silo_alpine` | 5 | `true` | 45.52 | 15.06 | 2272.0 | 2.47 | verified |
| `2` | 5 | `silo_alpine` | 3 | `true` | 45.31 | 15.07 | 2064.0 | 0.29 | verified |
| `2` | 5 | `qemu_kvm_q35` | 9 | `true` | 561.27 | 461.18 | null | 431.55 | verified |
| `2` | 5 | `qemu_kvm_q35` | 8 | `true` | 559.72 | 461.04 | null | 458.96 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1113.86 | 903.57 | null | 879.75 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 1 | `true` | 556.66 | 457.12 | null | 431.61 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.34 | 95.81 | null | 76.32 | verified |
| `2` | 5 | `silo_alpine` | 6 | `true` | 45.31 | 15.08 | 2000.0 | 5.06 | verified |
| `2` | 5 | `silo_alpine` | 7 | `true` | 45.41 | 14.97 | 2756.0 | 1.05 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.71 | 457.22 | null | 419.70 | verified |
| `2` | 10 | `silo_alpine` | 9 | `true` | 91.14 | 22.64 | 3984.0 | 10.40 | verified |
| `2` | 10 | `silo_alpine` | 3 | `true` | 91.55 | 22.99 | 3884.0 | 0.25 | verified |
| `2` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.36 | 96.67 | null | 86.57 | verified |
| `2` | 10 | `silo_alpine` | 6 | `true` | 91.33 | 22.68 | 3188.0 | 5.80 | verified |
| `2` | 10 | `qemu_kvm_q35` | 5 | `true` | 1122.70 | 912.11 | null | 882.98 | verified |
| `2` | 5 | `silo_alpine` | 4 | `true` | 45.72 | 15.23 | 2000.0 | 7.93 | verified |
| `2` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.26 | 96.71 | null | 90.82 | verified |
| `2` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.24 | 96.75 | null | 89.34 | verified |
| `2` | 10 | `qemu_kvm_q35` | 6 | `true` | 1123.42 | 912.57 | null | 893.82 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 8 | `true` | 556.56 | 457.10 | null | 432.90 | verified |
| `2` | 10 | `qemu_kvm_q35` | 9 | `true` | 1122.66 | 912.28 | null | 865.13 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1113.45 | 903.57 | null | 877.56 | verified |
| `2` | 1 | `silo_alpine` | 1 | `true` | 9.22 | 9.21 | 740.0 | 0.09 | verified |
| `2` | 1 | `silo_alpine` | 5 | `true` | 8.91 | 8.90 | 704.0 | 0.17 | verified |
| `2` | 5 | `silo_alpine` | 8 | `true` | 45.56 | 15.19 | 2804.0 | 6.37 | verified |
| `2` | 10 | `silo_alpine` | 4 | `true` | 91.62 | 22.94 | 3328.0 | 6.70 | verified |
| `2` | 10 | `silo_alpine` | 5 | `true` | 90.83 | 22.20 | 3568.0 | 0.93 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 10 | `true` | 555.91 | 457.09 | null | 428.54 | verified |
| `2` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.25 | 96.67 | null | 81.38 | verified |
| `2` | 5 | `qemu_kvm_q35` | 1 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `2` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1113.75 | 903.46 | null | 889.19 | verified |
| `2` | 10 | `silo_alpine` | 10 | `true` | 92.04 | 23.27 | 3760.0 | 9.55 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.48 | 903.67 | null | 861.54 | verified |
| `2` | 1 | `silo_alpine` | 9 | `true` | 9.21 | 9.20 | 628.0 | -1.05 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.45 | 95.88 | null | 91.58 | verified |
| `2` | 5 | `qemu_kvm_q35` | 2 | `true` | 561.64 | 461.59 | null | 467.68 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.25 | 95.74 | null | 80.02 | verified |
| `2` | 5 | `silo_alpine` | 2 | `true` | 45.54 | 15.21 | 2320.0 | 7.38 | verified |
| `2` | 5 | `silo_alpine` | 10 | `true` | 45.86 | 15.50 | 2196.0 | 3.05 | verified |
| `2` | 5 | `silo_alpine` | 9 | `true` | 45.45 | 15.04 | 1768.0 | 1.42 | verified |
| `2` | 1 | `silo_alpine` | 3 | `true` | 9.09 | 9.08 | 812.0 | 0.00 | verified |
| `2` | 10 | `silo_alpine` | 1 | `true` | 91.82 | 23.09 | 4200.0 | 6.81 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 3 | `true` | 556.52 | 457.10 | null | 399.89 | verified |
| `3` | 5 | `qemu_kvm_q35` | 7 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 5 | `qemu_kvm_q35` | 1 | `true` | 561.66 | 461.71 | null | 443.23 | verified |
| `3` | 1 | `silo_alpine` | 2 | `true` | 8.96 | 8.95 | 236.0 | 1.82 | verified |
| `3` | 5 | `silo_alpine` | 6 | `true` | 45.13 | 14.71 | 2796.0 | 4.57 | verified |
| `3` | 5 | `silo_alpine` | 10 | `true` | 45.88 | 15.53 | 2024.0 | 1.67 | verified |
| `3` | 1 | `silo_alpine` | 8 | `true` | 9.08 | 9.06 | 972.0 | 0.10 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 7 | `true` | 111.39 | 95.69 | null | 89.32 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 7 | `true` | 556.50 | 457.12 | null | 429.84 | verified |
| `3` | 1 | `qemu_kvm_q35` | 10 | `true` | 112.15 | 96.39 | null | 83.52 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1113.79 | 903.70 | null | 871.42 | verified |
| `3` | 10 | `qemu_kvm_q35` | 9 | `true` | 1122.83 | 912.35 | null | 918.60 | verified |
| `3` | 5 | `qemu_kvm_q35` | 10 | `true` | 561.74 | 461.65 | null | 419.22 | verified |
| `3` | 1 | `silo_alpine` | 4 | `true` | 9.26 | 9.25 | 628.0 | 1.01 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1113.15 | 903.50 | null | 847.53 | verified |
| `3` | 10 | `silo_alpine` | 5 | `true` | 91.84 | 23.29 | 3548.0 | 19.68 | verified |
| `3` | 1 | `qemu_kvm_q35` | 3 | `true` | 112.11 | 96.42 | null | 77.54 | verified |
| `3` | 10 | `silo_alpine` | 6 | `true` | 91.93 | 23.32 | 3260.0 | 9.16 | verified |
| `3` | 10 | `qemu_kvm_q35` | 10 | `true` | 1122.75 | 911.67 | null | 898.81 | verified |
| `3` | 10 | `qemu_kvm_q35` | 1 | `true` | 1124.02 | 912.59 | null | 882.98 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1113.11 | 903.66 | null | 842.20 | verified |
| `3` | 1 | `qemu_kvm_q35` | 5 | `true` | 112.25 | 96.73 | null | 80.17 | verified |
| `3` | 5 | `qemu_kvm_q35` | 5 | `true` | 561.27 | 461.50 | null | 443.79 | verified |
| `3` | 10 | `silo_alpine` | 1 | `true` | 91.88 | 23.12 | 3356.0 | 18.64 | verified |
| `3` | 10 | `qemu_kvm_q35` | 6 | `true` | 1122.77 | 912.72 | null | 904.44 | verified |
| `3` | 5 | `silo_alpine` | 1 | `true` | 45.45 | 14.94 | 2560.0 | 7.91 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 10 | `true` | 557.00 | 457.08 | null | 404.37 | verified |
| `3` | 10 | `qemu_kvm_q35` | 2 | `true` | 1122.87 | 911.98 | null | 856.66 | verified |
| `3` | 5 | `silo_alpine` | 4 | `true` | 45.98 | 15.56 | 1572.0 | 5.36 | verified |
| `3` | 10 | `silo_alpine` | 7 | `true` | 91.30 | 22.76 | 3272.0 | 7.56 | verified |
| `3` | 5 | `silo_alpine` | 3 | `true` | 45.23 | 14.82 | 1756.0 | 0.77 | verified |
| `3` | 1 | `qemu_kvm_q35` | 8 | `true` | 112.11 | 96.51 | null | 61.02 | verified |
| `3` | 1 | `silo_alpine` | 7 | `true` | 9.12 | 9.11 | 788.0 | 0.00 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1113.63 | 903.67 | null | 878.36 | verified |
| `3` | 1 | `silo_alpine` | 3 | `true` | 9.18 | 9.16 | 664.0 | 0.94 | verified |
| `3` | 1 | `silo_alpine` | 6 | `true` | 9.12 | 9.11 | 844.0 | 0.09 | verified |
| `3` | 1 | `silo_alpine` | 9 | `true` | 9.09 | 9.07 | 760.0 | -0.07 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 8 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1113.67 | 903.58 | null | 868.24 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1113.66 | 903.58 | null | 896.97 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 4 | `true` | 557.08 | 457.16 | null | 412.02 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 9 | `true` | 556.35 | 456.78 | null | 454.39 | verified |
| `3` | 10 | `silo_alpine` | 9 | `true` | 92.02 | 23.21 | 3072.0 | 23.39 | verified |
| `3` | 10 | `silo_alpine` | 3 | `true` | 91.53 | 23.17 | 3528.0 | -7.24 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 1 | `true` | 555.59 | 457.13 | null | 412.59 | verified |
| `3` | 1 | `qemu_kvm_q35` | 1 | `true` | 112.47 | 96.77 | null | 79.52 | verified |
| `3` | 1 | `silo_alpine` | 5 | `true` | 9.07 | 9.05 | 812.0 | 0.67 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1113.45 | 903.46 | null | 871.05 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1113.73 | 903.56 | null | 871.10 | verified |
| `3` | 10 | `silo_alpine` | 10 | `true` | 91.11 | 22.42 | 3328.0 | 24.20 | verified |
| `3` | 5 | `qemu_kvm_q35` | 9 | `true` | 560.93 | 461.60 | null | 438.54 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 8 | `true` | 111.24 | 95.70 | null | 92.06 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 9 | `true` | 111.51 | 95.89 | null | 77.98 | verified |
| `3` | 10 | `silo_alpine` | 2 | `true` | 91.32 | 22.76 | 3200.0 | 9.75 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 5 | `true` | 111.26 | 95.64 | null | 81.62 | verified |
| `3` | 10 | `qemu_kvm_q35` | 5 | `true` | 1123.12 | 912.47 | null | 895.52 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 1 | `true` | 111.54 | 95.90 | null | 79.48 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1113.35 | 903.66 | null | 893.63 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 3 | `true` | 111.36 | 95.83 | null | 93.85 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 5 | `true` | 556.52 | 457.10 | null | 404.28 | verified |
| `3` | 5 | `silo_alpine` | 2 | `true` | 45.85 | 15.30 | 2204.0 | 3.25 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 2 | `true` | 556.62 | 457.18 | null | 416.39 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 6 | `false` | null | null | null | null | ready_count=4!=expected=5 |
| `3` | 5 | `qemu_kvm_q35` | 3 | `true` | 561.01 | 461.13 | null | 382.65 | verified |
| `3` | 5 | `silo_alpine` | 5 | `true` | 45.70 | 15.31 | 2616.0 | 9.63 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 6 | `true` | 111.30 | 95.69 | null | 88.00 | verified |
| `3` | 10 | `silo_alpine` | 8 | `true` | 91.27 | 22.82 | 3424.0 | 16.43 | verified |
| `3` | 10 | `qemu_kvm_q35` | 4 | `true` | 1122.44 | 911.97 | null | 917.79 | verified |
| `3` | 1 | `silo_alpine` | 10 | `true` | 9.23 | 9.22 | 720.0 | 2.76 | verified |
| `3` | 1 | `qemu_kvm_q35` | 2 | `true` | 112.46 | 96.86 | null | 92.37 | verified |
| `3` | 1 | `qemu_kvm_q35` | 4 | `true` | 112.30 | 96.65 | null | 90.91 | verified |
| `3` | 10 | `silo_alpine` | 4 | `true` | 91.43 | 22.58 | 3740.0 | 6.06 | verified |
| `3` | 5 | `qemu_kvm_q35` | 6 | `true` | 561.16 | 461.45 | null | 421.13 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 10 | `true` | 111.36 | 95.63 | null | 87.96 | verified |
| `3` | 10 | `qemu_kvm_q35` | 7 | `true` | 1123.43 | 913.01 | null | 913.95 | verified |
| `3` | 5 | `silo_alpine` | 7 | `true` | 45.66 | 15.23 | 2128.0 | 5.16 | verified |
| `3` | 1 | `qemu_kvm_q35` | 9 | `true` | 112.46 | 96.79 | null | 82.46 | verified |
| `3` | 5 | `silo_alpine` | 9 | `true` | 45.68 | 15.34 | 2792.0 | 5.04 | verified |
| `3` | 10 | `qemu_kvm_q35` | 3 | `false` | null | null | null | null | ready_count=9!=expected=10 |
| `3` | 1 | `qemu_kvm_microvm` | 2 | `true` | 111.38 | 95.88 | null | 82.27 | verified |
| `3` | 10 | `qemu_kvm_q35` | 8 | `true` | 1123.41 | 912.23 | null | 914.84 | verified |
| `3` | 5 | `qemu_kvm_q35` | 2 | `true` | 560.52 | 461.09 | null | 420.70 | verified |
| `3` | 5 | `qemu_kvm_q35` | 8 | `true` | 561.84 | 461.60 | null | 427.07 | verified |
| `3` | 1 | `qemu_kvm_q35` | 7 | `true` | 112.26 | 96.52 | null | 109.04 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1113.70 | 903.57 | null | 874.60 | verified |
| `3` | 5 | `qemu_kvm_q35` | 4 | `true` | 561.19 | 461.62 | null | 439.82 | verified |
| `3` | 1 | `silo_alpine` | 1 | `true` | 9.25 | 9.23 | 496.0 | 1.62 | verified |
| `3` | 5 | `silo_alpine` | 8 | `true` | 45.14 | 14.70 | 3120.0 | 5.06 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 4 | `true` | 111.38 | 95.62 | null | 82.10 | verified |
| `3` | 1 | `qemu_kvm_q35` | 6 | `true` | 112.42 | 96.80 | null | 92.14 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1110.43 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3245.56 | 3.08 |
| `1` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1128.84 | 0.89 |
| `1` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1815.41 | 2.75 |
| `1` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 159.27 | 31.39 |
| `1` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5900.78 | 1.70 |
| `1` | 5 | `qemu_kvm_q35` | 4 | 5 | 4 | 1 | 0 | 1847.61 | 2.17 |
| `1` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 241.68 | 41.38 |
| `1` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 110.49 | 45.25 |
| `1` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1117.10 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1817.50 | 2.75 |
| `1` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5932.09 | 1.69 |
| `1` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3013.75 | 1.66 |
| `1` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 234.81 | 42.59 |
| `1` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3049.05 | 1.64 |
| `1` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 50.37 | 19.85 |
| `1` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3115.25 | 1.60 |
| `1` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2028.64 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1804.97 | 2.77 |
| `1` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1149.65 | 0.87 |
| `1` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 237.84 | 42.05 |
| `1` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1830.91 | 2.73 |
| `1` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2037.59 | 0.49 |
| `1` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 115.56 | 43.27 |
| `1` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3047.79 | 1.64 |
| `1` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3035.73 | 1.65 |
| `1` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3021.74 | 1.66 |
| `1` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 110.23 | 45.36 |
| `1` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 41.81 | 23.92 |
| `1` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 228.25 | 43.81 |
| `1` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5904.53 | 1.69 |
| `1` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2025.39 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2045.79 | 0.49 |
| `1` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3211.07 | 3.11 |
| `1` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 107.55 | 46.49 |
| `1` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3038.84 | 1.65 |
| `1` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5917.80 | 1.69 |
| `1` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 241.83 | 41.35 |
| `1` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3235.27 | 3.09 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2032.65 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1845.22 | 2.71 |
| `1` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5951.22 | 1.68 |
| `1` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 37.90 | 26.39 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2032.62 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1113.84 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 6 | 5 | 4 | 1 | 0 | 1839.46 | 2.17 |
| `1` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 79.66 | 12.55 |
| `1` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 277.83 | 35.99 |
| `1` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 39.09 | 25.59 |
| `1` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 108.89 | 45.92 |
| `1` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 38.84 | 25.75 |
| `1` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3003.49 | 1.67 |
| `1` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2046.47 | 0.49 |
| `1` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 37.55 | 26.63 |
| `1` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 110.42 | 45.28 |
| `1` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5877.94 | 1.70 |
| `1` | 5 | `qemu_kvm_q35` | 3 | 5 | 4 | 1 | 0 | 1855.73 | 2.15 |
| `1` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 143.74 | 34.78 |
| `1` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 239.53 | 41.75 |
| `1` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3054.21 | 1.64 |
| `1` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3225.83 | 3.10 |
| `1` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2029.49 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2030.76 | 0.49 |
| `1` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 237.02 | 42.19 |
| `1` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 108.60 | 46.04 |
| `1` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5889.42 | 1.70 |
| `1` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 109.95 | 45.47 |
| `1` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 37.90 | 26.38 |
| `1` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1854.29 | 2.70 |
| `1` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1115.27 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3259.12 | 3.07 |
| `1` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3047.47 | 1.64 |
| `1` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1805.89 | 2.77 |
| `1` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1144.91 | 0.87 |
| `1` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3241.23 | 3.08 |
| `1` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1135.17 | 0.88 |
| `1` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2034.98 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1110.78 | 0.90 |
| `1` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 39.09 | 25.58 |
| `1` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5898.89 | 1.70 |
| `1` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 308.24 | 32.44 |
| `1` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1101.69 | 0.91 |
| `1` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3270.05 | 3.06 |
| `1` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 242.31 | 41.27 |
| `1` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5908.05 | 1.69 |
| `1` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 49.20 | 20.33 |
| `1` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3247.91 | 3.08 |
| `1` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3199.46 | 3.13 |
| `1` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5886.04 | 1.70 |
| `1` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3266.07 | 3.06 |
| `2` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 110.88 | 45.09 |
| `2` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 114.03 | 43.85 |
| `2` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 238.66 | 41.90 |
| `2` | 5 | `qemu_kvm_q35` | 7 | 5 | 4 | 1 | 0 | 1857.43 | 2.15 |
| `2` | 5 | `qemu_kvm_q35` | 10 | 5 | 4 | 1 | 0 | 1898.24 | 2.11 |
| `2` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1136.23 | 0.88 |
| `2` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2036.93 | 0.49 |
| `2` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 113.18 | 44.18 |
| `2` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 238.15 | 41.99 |
| `2` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 233.89 | 42.76 |
| `2` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5913.93 | 1.69 |
| `2` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1828.71 | 2.73 |
| `2` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3255.35 | 3.07 |
| `2` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3262.89 | 3.06 |
| `2` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 44.99 | 22.23 |
| `2` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 41.39 | 24.16 |
| `2` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 41.62 | 24.03 |
| `2` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 247.20 | 40.45 |
| `2` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 238.77 | 41.88 |
| `2` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3286.86 | 3.04 |
| `2` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 112.81 | 44.32 |
| `2` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2043.14 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2029.95 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1796.96 | 2.78 |
| `2` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 247.51 | 40.40 |
| `2` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3228.62 | 3.10 |
| `2` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 53.80 | 18.59 |
| `2` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2056.51 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5876.05 | 1.70 |
| `2` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1103.49 | 0.91 |
| `2` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 38.82 | 25.76 |
| `2` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2039.84 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5889.29 | 1.70 |
| `2` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3050.51 | 1.64 |
| `2` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 35.27 | 28.36 |
| `2` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5878.49 | 1.70 |
| `2` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1101.62 | 0.91 |
| `2` | 10 | `qemu_kvm_q35` | 4 | 10 | 9 | 1 | 0 | 3246.85 | 2.77 |
| `2` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1110.64 | 0.90 |
| `2` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3051.93 | 1.64 |
| `2` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2035.74 | 0.49 |
| `2` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 112.97 | 44.26 |
| `2` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 39.80 | 25.13 |
| `2` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5897.73 | 1.70 |
| `2` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5899.87 | 1.70 |
| `2` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5882.82 | 1.70 |
| `2` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3030.65 | 1.65 |
| `2` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3075.81 | 1.63 |
| `2` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5876.56 | 1.70 |
| `2` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 2999.80 | 1.67 |
| `2` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 231.84 | 43.13 |
| `2` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 37.07 | 26.98 |
| `2` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3066.04 | 1.63 |
| `2` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3244.87 | 3.08 |
| `2` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1804.11 | 2.77 |
| `2` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1127.89 | 0.89 |
| `2` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 235.98 | 42.38 |
| `2` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1110.12 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3263.19 | 3.06 |
| `2` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3069.40 | 1.63 |
| `2` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 109.92 | 45.49 |
| `2` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1819.38 | 2.75 |
| `2` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1880.78 | 2.66 |
| `2` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5915.28 | 1.69 |
| `2` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 41.27 | 24.23 |
| `2` | 5 | `qemu_kvm_q35` | 2 | 5 | 4 | 1 | 0 | 1824.58 | 2.19 |
| `2` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 182.29 | 27.43 |
| `2` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1106.53 | 0.90 |
| `2` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2090.02 | 0.48 |
| `2` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1093.76 | 0.91 |
| `2` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3211.25 | 3.11 |
| `2` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3077.55 | 1.62 |
| `2` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2035.77 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1818.34 | 2.75 |
| `2` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 120.13 | 41.62 |
| `2` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1873.70 | 2.67 |
| `2` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3106.83 | 1.61 |
| `2` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3022.72 | 1.65 |
| `2` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 38.69 | 25.84 |
| `2` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1107.88 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3237.17 | 3.09 |
| `2` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 111.28 | 44.93 |
| `2` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3218.85 | 3.11 |
| `2` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2023.57 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2027.96 | 0.49 |
| `2` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 122.29 | 40.89 |
| `2` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 242.14 | 41.30 |
| `2` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5893.73 | 1.70 |
| `2` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1112.35 | 0.90 |
| `2` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 238.19 | 41.98 |
| `3` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2044.06 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5893.02 | 1.70 |
| `3` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5924.68 | 1.69 |
| `3` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1105.56 | 0.91 |
| `3` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 40.23 | 24.86 |
| `3` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1111.42 | 0.90 |
| `3` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2041.90 | 0.49 |
| `3` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 41.15 | 24.30 |
| `3` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 2993.36 | 1.67 |
| `3` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1777.93 | 2.81 |
| `3` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 113.89 | 43.90 |
| `3` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2034.28 | 0.49 |
| `3` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3052.11 | 1.64 |
| `3` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 115.07 | 43.45 |
| `3` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 113.89 | 43.90 |
| `3` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1114.95 | 0.90 |
| `3` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3146.99 | 1.59 |
| `3` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3075.86 | 1.63 |
| `3` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2034.57 | 0.49 |
| `3` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 36.96 | 27.06 |
| `3` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1833.03 | 2.73 |
| `3` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3232.57 | 3.09 |
| `3` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1796.17 | 2.78 |
| `3` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 283.21 | 35.31 |
| `3` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1810.99 | 2.76 |
| `3` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 77.50 | 12.90 |
| `3` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5890.90 | 1.70 |
| `3` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1856.95 | 2.69 |
| `3` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1127.84 | 0.89 |
| `3` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 245.03 | 40.81 |
| `3` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 40.30 | 24.81 |
| `3` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 43.22 | 23.14 |
| `3` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5893.38 | 1.70 |
| `3` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5909.70 | 1.69 |
| `3` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3263.88 | 3.06 |
| `3` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 272.33 | 36.72 |
| `3` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 38.37 | 26.06 |
| `3` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3298.79 | 1.52 |
| `3` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5957.88 | 1.68 |
| `3` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 236.76 | 42.24 |
| `3` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2030.98 | 0.49 |
| `3` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1112.91 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1824.45 | 2.74 |
| `3` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5959.09 | 1.68 |
| `3` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 233.69 | 42.79 |
| `3` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3016.25 | 1.66 |
| `3` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 108.28 | 46.18 |
| `3` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1112.08 | 0.90 |
| `3` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1104.96 | 0.91 |
| `3` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1870.15 | 2.67 |
| `3` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 109.33 | 45.73 |
| `3` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5946.14 | 1.68 |
| `3` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 232.46 | 43.02 |
| `3` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1107.14 | 0.90 |
| `3` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5917.08 | 1.69 |
| `3` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 37.13 | 26.93 |
| `3` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 114.62 | 43.62 |
| `3` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3301.91 | 3.03 |
| `3` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3276.64 | 3.05 |
| `3` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 112.88 | 44.30 |
| `3` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3227.23 | 1.55 |
| `3` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2036.65 | 0.49 |
| `3` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 242.20 | 41.29 |
| `3` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1107.97 | 0.90 |
| `3` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3224.13 | 3.10 |
| `3` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2032.64 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5905.10 | 1.69 |
| `3` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3063.54 | 1.63 |
| `3` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3206.72 | 3.12 |
| `3` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 237.71 | 42.07 |
| `3` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 42.02 | 23.80 |
| `3` | 10 | `qemu_kvm_q35` | 4 | 10 | 9 | 1 | 0 | 3237.31 | 2.78 |
| `3` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2042.23 | 0.49 |
| `3` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2029.68 | 0.49 |
| `3` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 39.77 | 25.15 |
| `3` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1803.52 | 2.77 |
| `3` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 259.71 | 38.50 |
| `3` | 5 | `qemu_kvm_q35` | 8 | 5 | 4 | 1 | 0 | 1742.19 | 2.30 |
| `3` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3247.97 | 3.08 |
| `3` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2042.08 | 0.49 |
| `3` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1819.65 | 2.75 |
| `3` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3094.11 | 1.62 |
| `3` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 174.54 | 28.65 |
| `3` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3241.83 | 3.08 |
| `3` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 112.88 | 44.29 |
| `3` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1107.98 | 0.90 |
| `3` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 234.27 | 42.69 |
| `3` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 115.85 | 43.16 |
| `3` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3263.32 | 3.06 |
| `3` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3063.26 | 1.63 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen docs/benchmarks/m04-publication-kvm/runs/kvm-20261220T053605Z-376a5e6-84e070 --strict`
