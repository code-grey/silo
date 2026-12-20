# Silo KVM Benchmark Report (Publication Harness)

- **Run ID:** `kvm-20261220T072625Z-d0bb57f-e43783`
- **Methodology Validation:** **`PASS`** (data_integrity=`PASS`, execution_reliability=`PASS`, latency=`PASS`, memory=`PASS`, throughput=`PASS`)
- **Timestamp (UTC):** `2026-12-20T07:26:25Z`
- **Harness Git Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (dirty: `False`)
- **Embedded Binary Revision:** `d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd` (vcs.modified: `False`)
- **Binary SHA-256:** `38059460184bd4e688993b9ab224f246e635c6925ab1dd8d106803d667dbd92a` (`9728160` bytes, `static`)
- **Compiler:** `go1.27.5-X:nodwarf5` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOEXPERIMENT=nodwarf5, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=d0bb57f60ec1d65c0e2e2841eb094f0edb2a0ccd, vcs.time=2026-12-20T06:37:59Z, vcs.modified=false`
- **Host:** `7.3.9-300.fc45.x86_64` (`x86_64`), `Intel(R) Pentium(R) CPU 4405U @ 2.10GHz` (4 vCPUs), `7.22` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** Silo=`64` MiB (`67108864` B), Guest VM=`128` MiB, `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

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
- **QEMU q35 argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "q35,accel=kvm", "-m", "128M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init"]`
- **QEMU microvm argv:** `["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off", "-m", "128M", "-smp", "1", "-nodefaults", "-no-user-config", "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot", "-kernel", "/home/codegrey/.cache/silo-kvm-bench/vmlinuz-virt", "-initrd", "/home/codegrey/.cache/silo-kvm-bench/bench-initrd-fast.cpio.gz", "-nic", "none", "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t"]`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1996.747 | 2008.140 | 2005.643 | 2031.482 | null (n<1000) | 2078.211 | 10.430 |
| `session` | `1` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2024.880 | 2039.154 | 2036.860 | 2062.972 | null (n<1000) | 2106.884 | 10.909 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1066.689 | 1076.065 | 1074.213 | 1093.443 | null (n<1000) | 1117.863 | 8.450 |
| `session` | `1` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1086.761 | 1108.411 | 1107.697 | 1125.932 | null (n<1000) | 1152.950 | 9.880 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.775 | 13.790 | 13.054 | 17.109 | null (n<1000) | 25.686 | 2.169 |
| `session` | `1` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.572 | 18.716 | 17.933 | 21.998 | null (n<1000) | 33.577 | 2.368 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1997.301 | 2008.527 | 2005.998 | 2033.408 | null (n<1000) | 2075.143 | 11.561 |
| `session` | `2` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2025.410 | 2040.595 | 2037.737 | 2063.153 | null (n<1000) | 2104.617 | 11.862 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1068.054 | 1075.199 | 1074.402 | 1080.975 | null (n<1000) | 1097.080 | 3.910 |
| `session` | `2` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1093.801 | 1107.979 | 1107.662 | 1115.687 | null (n<1000) | 1129.817 | 5.578 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.598 | 14.001 | 13.096 | 17.248 | null (n<1000) | 29.832 | 2.403 |
| `session` | `2` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.371 | 19.106 | 18.152 | 22.540 | null (n<1000) | 39.322 | 2.740 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.783 | 2010.350 | 2006.659 | 2030.503 | null (n<1000) | 2078.408 | 13.298 |
| `session` | `3` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 2026.670 | 2042.106 | 2038.976 | 2062.190 | null (n<1000) | 2118.774 | 14.245 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1064.645 | 1077.412 | 1076.130 | 1086.558 | null (n<1000) | 1160.871 | 11.179 |
| `session` | `3` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1086.742 | 1109.609 | 1108.720 | 1118.336 | null (n<1000) | 1193.666 | 11.557 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 11.545 | 13.923 | 13.197 | 17.196 | null (n<1000) | 20.462 | 1.865 |
| `session` | `3` | `cached_exec` | `silo_alpine` | `full_exit` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 16.227 | 18.960 | 18.308 | 22.225 | null (n<1000) | 29.320 | 2.137 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1994.783 | 2009.006 | 2006.164 | 2032.752 | null (n<1000) | 2078.408 | 11.822 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_microvm` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 2024.880 | 2040.618 | 2037.673 | 2063.062 | null (n<1000) | 2118.774 | 12.435 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1064.645 | 1076.225 | 1074.872 | 1085.108 | null (n<1000) | 1160.871 | 8.421 |
| `aggregate` | `all` | `cached_exec` | `qemu_kvm_q35` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1086.742 | 1108.666 | 1107.909 | 1117.824 | null (n<1000) | 1193.666 | 9.345 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `boot_to_ready` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 11.545 | 13.905 | 13.087 | 17.248 | null (n<1000) | 29.832 | 2.151 |
| `aggregate` | `all` | `cached_exec` | `silo_alpine` | `full_exit` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 16.227 | 18.927 | 18.081 | 22.540 | null (n<1000) | 39.322 | 2.425 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 1 | `silo_alpine` | 10 | `true` | 9.08 | 9.07 | 248.0 | 0.53 | verified |
| `1` | 1 | `silo_alpine` | 3 | `true` | 9.10 | 9.09 | 768.0 | 0.53 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 3 | `true` | 721.00 | 621.05 | null | 596.08 | verified |
| `1` | 10 | `qemu_kvm_q35` | 6 | `true` | 1451.93 | 1241.10 | null | 1220.03 | verified |
| `1` | 5 | `silo_alpine` | 5 | `true` | 45.91 | 15.50 | 2244.0 | 6.59 | verified |
| `1` | 1 | `qemu_kvm_q35` | 8 | `true` | 146.23 | 130.44 | null | 121.90 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 1 | `true` | 145.24 | 129.64 | null | 115.66 | verified |
| `1` | 1 | `silo_alpine` | 8 | `true` | 9.05 | 9.04 | 256.0 | 3.74 | verified |
| `1` | 5 | `qemu_kvm_q35` | 4 | `true` | 727.08 | 627.49 | null | 627.55 | verified |
| `1` | 10 | `qemu_kvm_q35` | 2 | `true` | 1448.63 | 1238.06 | null | 1187.34 | verified |
| `1` | 10 | `silo_alpine` | 9 | `true` | 91.24 | 22.73 | 5304.0 | 21.40 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1447.79 | 1237.47 | null | 1196.84 | verified |
| `1` | 10 | `qemu_kvm_q35` | 3 | `true` | 1451.06 | 1240.37 | null | 1206.68 | verified |
| `1` | 5 | `qemu_kvm_q35` | 7 | `true` | 721.41 | 621.55 | null | 598.99 | verified |
| `1` | 10 | `silo_alpine` | 4 | `true` | 92.23 | 23.72 | 4116.0 | 19.32 | verified |
| `1` | 5 | `qemu_kvm_q35` | 10 | `true` | 724.32 | 624.92 | null | 597.85 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 3 | `true` | 143.39 | 127.85 | null | 99.79 | verified |
| `1` | 1 | `qemu_kvm_q35` | 10 | `true` | 145.98 | 130.48 | null | 128.22 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 6 | `true` | 722.43 | 623.01 | null | 574.86 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 8 | `true` | 722.48 | 623.01 | null | 601.02 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 2 | `true` | 726.57 | 627.13 | null | 617.31 | verified |
| `1` | 10 | `qemu_kvm_q35` | 5 | `true` | 1455.35 | 1244.11 | null | 1232.98 | verified |
| `1` | 10 | `silo_alpine` | 5 | `true` | 91.70 | 22.91 | 5296.0 | 8.83 | verified |
| `1` | 1 | `qemu_kvm_q35` | 4 | `true` | 143.92 | 128.43 | null | 110.06 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1437.27 | 1227.52 | null | 1192.45 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1443.62 | 1233.62 | null | 1226.03 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1443.25 | 1233.48 | null | 1198.86 | verified |
| `1` | 5 | `silo_alpine` | 4 | `true` | 45.92 | 15.21 | 3224.0 | 4.66 | verified |
| `1` | 5 | `silo_alpine` | 9 | `true` | 45.33 | 14.97 | 3596.0 | 1.70 | verified |
| `1` | 1 | `silo_alpine` | 4 | `true` | 9.11 | 9.10 | 760.0 | 0.00 | verified |
| `1` | 5 | `qemu_kvm_q35` | 3 | `true` | 729.61 | 629.84 | null | 605.64 | verified |
| `1` | 5 | `qemu_kvm_q35` | 9 | `true` | 725.29 | 625.40 | null | 613.25 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 7 | `true` | 145.16 | 129.65 | null | 128.95 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1445.66 | 1235.61 | null | 1222.95 | verified |
| `1` | 1 | `silo_alpine` | 7 | `true` | 9.18 | 9.17 | 512.0 | 0.17 | verified |
| `1` | 10 | `qemu_kvm_q35` | 7 | `true` | 1450.93 | 1240.63 | null | 1209.11 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1443.71 | 1233.48 | null | 1196.43 | verified |
| `1` | 5 | `qemu_kvm_q35` | 1 | `true` | 729.43 | 629.58 | null | 596.36 | verified |
| `1` | 5 | `qemu_kvm_q35` | 6 | `true` | 726.00 | 625.85 | null | 595.95 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 9 | `true` | 723.48 | 624.90 | null | 614.11 | verified |
| `1` | 1 | `qemu_kvm_q35` | 5 | `true` | 146.34 | 130.68 | null | 109.07 | verified |
| `1` | 1 | `silo_alpine` | 9 | `true` | 9.08 | 9.07 | 252.0 | 1.33 | verified |
| `1` | 5 | `qemu_kvm_q35` | 8 | `true` | 726.09 | 625.75 | null | 605.94 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 5 | `true` | 722.64 | 623.12 | null | 603.44 | verified |
| `1` | 5 | `silo_alpine` | 6 | `true` | 46.01 | 15.59 | 2996.0 | 1.93 | verified |
| `1` | 10 | `silo_alpine` | 6 | `true` | 90.77 | 22.14 | 4836.0 | 3.32 | verified |
| `1` | 5 | `silo_alpine` | 2 | `true` | 45.85 | 15.26 | 2944.0 | 0.56 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 6 | `true` | 145.43 | 129.79 | null | 89.36 | verified |
| `1` | 1 | `qemu_kvm_q35` | 6 | `true` | 144.33 | 128.61 | null | 95.79 | verified |
| `1` | 1 | `qemu_kvm_q35` | 2 | `true` | 144.42 | 128.73 | null | 144.42 | verified |
| `1` | 5 | `silo_alpine` | 8 | `true` | 45.93 | 15.53 | 3616.0 | 2.54 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1443.97 | 1233.61 | null | 1208.55 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 5 | `true` | 145.26 | 129.57 | null | 137.64 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 4 | `true` | 143.28 | 127.65 | null | 105.87 | verified |
| `1` | 1 | `qemu_kvm_q35` | 3 | `true` | 144.22 | 128.57 | null | 137.77 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 9 | `true` | 143.50 | 127.93 | null | 80.41 | verified |
| `1` | 1 | `silo_alpine` | 6 | `true` | 9.05 | 9.04 | 512.0 | 0.71 | verified |
| `1` | 1 | `qemu_kvm_q35` | 1 | `true` | 144.57 | 128.91 | null | 121.15 | verified |
| `1` | 5 | `qemu_kvm_q35` | 5 | `true` | 727.03 | 627.24 | null | 600.02 | verified |
| `1` | 10 | `qemu_kvm_q35` | 1 | `true` | 1454.77 | 1243.98 | null | 1242.82 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 1 | `true` | 721.96 | 623.06 | null | 586.35 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 2 | `true` | 145.20 | 129.72 | null | 120.86 | verified |
| `1` | 10 | `silo_alpine` | 10 | `true` | 91.44 | 22.80 | 5144.0 | 10.37 | verified |
| `1` | 5 | `silo_alpine` | 7 | `true` | 45.70 | 15.33 | 2692.0 | 0.18 | verified |
| `1` | 1 | `silo_alpine` | 1 | `true` | 9.05 | 9.04 | 248.0 | 0.00 | verified |
| `1` | 10 | `silo_alpine` | 8 | `true` | 91.95 | 23.02 | 5368.0 | 4.93 | verified |
| `1` | 10 | `qemu_kvm_q35` | 10 | `true` | 1453.16 | 1242.56 | null | 1201.92 | verified |
| `1` | 10 | `qemu_kvm_q35` | 4 | `true` | 1455.64 | 1244.23 | null | 1230.03 | verified |
| `1` | 10 | `silo_alpine` | 7 | `true` | 91.15 | 22.50 | 5188.0 | 14.88 | verified |
| `1` | 1 | `silo_alpine` | 2 | `true` | 9.04 | 9.02 | 256.0 | 0.00 | verified |
| `1` | 10 | `silo_alpine` | 3 | `true` | 91.21 | 22.39 | 5548.0 | 1.95 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 4 | `true` | 722.86 | 623.19 | null | 543.70 | verified |
| `1` | 10 | `silo_alpine` | 1 | `true` | 91.71 | 22.91 | 4256.0 | 4.11 | verified |
| `1` | 10 | `silo_alpine` | 2 | `true` | 92.11 | 23.33 | 5600.0 | 1.52 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1439.74 | 1229.60 | null | 1153.78 | verified |
| `1` | 1 | `silo_alpine` | 5 | `true` | 8.96 | 8.95 | 352.0 | -0.14 | verified |
| `1` | 1 | `qemu_kvm_q35` | 7 | `true` | 146.42 | 130.68 | null | 104.96 | verified |
| `1` | 1 | `qemu_kvm_q35` | 9 | `true` | 144.68 | 128.91 | null | 99.80 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 7 | `true` | 722.99 | 623.11 | null | 570.33 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 8 | `true` | 145.23 | 129.59 | null | 110.30 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1436.19 | 1227.44 | null | 1198.66 | verified |
| `1` | 5 | `silo_alpine` | 1 | `true` | 45.51 | 15.03 | 3624.0 | 8.82 | verified |
| `1` | 5 | `silo_alpine` | 3 | `true` | 45.64 | 15.16 | 2656.0 | 4.09 | verified |
| `1` | 10 | `qemu_kvm_q35` | 8 | `true` | 1448.35 | 1236.66 | null | 1221.27 | verified |
| `1` | 5 | `qemu_kvm_microvm` | 10 | `true` | 719.63 | 621.00 | null | 626.64 | verified |
| `1` | 1 | `qemu_kvm_microvm` | 10 | `true` | 145.39 | 129.83 | null | 126.36 | verified |
| `1` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1437.57 | 1227.54 | null | 1150.84 | verified |
| `1` | 10 | `qemu_kvm_q35` | 9 | `true` | 1455.30 | 1244.08 | null | 1208.11 | verified |
| `1` | 5 | `silo_alpine` | 10 | `true` | 45.49 | 15.09 | 3284.0 | 9.00 | verified |
| `1` | 5 | `qemu_kvm_q35` | 2 | `true` | 727.58 | 627.85 | null | 607.17 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1440.95 | 1231.52 | null | 1198.68 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1441.59 | 1231.58 | null | 1191.77 | verified |
| `2` | 10 | `silo_alpine` | 7 | `true` | 91.07 | 22.33 | 4968.0 | 16.96 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1446.06 | 1235.70 | null | 1192.73 | verified |
| `2` | 10 | `qemu_kvm_q35` | 4 | `true` | 1452.98 | 1242.17 | null | 1217.09 | verified |
| `2` | 10 | `silo_alpine` | 8 | `true` | 91.70 | 23.04 | 5300.0 | 17.92 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 2 | `true` | 143.28 | 127.75 | null | 97.23 | verified |
| `2` | 1 | `silo_alpine` | 6 | `true` | 9.17 | 9.15 | 236.0 | 1.32 | verified |
| `2` | 5 | `qemu_kvm_q35` | 4 | `true` | 727.34 | 627.50 | null | 613.34 | verified |
| `2` | 5 | `qemu_kvm_q35` | 10 | `true` | 726.53 | 627.43 | null | 611.53 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 7 | `true` | 724.76 | 625.07 | null | 593.75 | verified |
| `2` | 1 | `silo_alpine` | 10 | `true` | 8.95 | 8.94 | 248.0 | 1.30 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 6 | `true` | 720.75 | 621.02 | null | 603.00 | verified |
| `2` | 10 | `qemu_kvm_q35` | 2 | `true` | 1453.45 | 1242.70 | null | 1246.66 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 4 | `true` | 143.44 | 127.80 | null | 114.02 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1437.52 | 1227.47 | null | 1204.39 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1445.55 | 1235.66 | null | 1220.85 | verified |
| `2` | 1 | `qemu_kvm_q35` | 5 | `true` | 144.11 | 128.50 | null | 119.15 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 4 | `true` | 722.46 | 622.97 | null | 564.64 | verified |
| `2` | 10 | `qemu_kvm_q35` | 10 | `true` | 1452.94 | 1242.27 | null | 1237.29 | verified |
| `2` | 1 | `silo_alpine` | 7 | `true` | 9.06 | 9.04 | 508.0 | 2.72 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1433.13 | 1223.52 | null | 1180.67 | verified |
| `2` | 10 | `silo_alpine` | 2 | `true` | 91.56 | 23.04 | 4468.0 | 22.95 | verified |
| `2` | 10 | `qemu_kvm_q35` | 7 | `true` | 1451.12 | 1240.69 | null | 1214.25 | verified |
| `2` | 5 | `qemu_kvm_q35` | 7 | `true` | 723.18 | 623.40 | null | 621.99 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 10 | `true` | 145.45 | 129.86 | null | 129.26 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 1 | `true` | 143.49 | 127.83 | null | 127.14 | verified |
| `2` | 1 | `qemu_kvm_q35` | 10 | `true` | 146.39 | 130.71 | null | 123.71 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 6 | `true` | 143.34 | 127.82 | null | 99.80 | verified |
| `2` | 1 | `qemu_kvm_q35` | 7 | `true` | 144.18 | 128.56 | null | 116.17 | verified |
| `2` | 1 | `silo_alpine` | 2 | `true` | 9.08 | 9.07 | 248.0 | 0.69 | verified |
| `2` | 1 | `silo_alpine` | 4 | `true` | 9.15 | 9.13 | 256.0 | 0.17 | verified |
| `2` | 10 | `qemu_kvm_q35` | 3 | `true` | 1450.59 | 1240.06 | null | 1225.34 | verified |
| `2` | 5 | `silo_alpine` | 1 | `true` | 45.48 | 15.00 | 3720.0 | 1.03 | verified |
| `2` | 1 | `qemu_kvm_q35` | 8 | `true` | 146.54 | 130.95 | null | 120.43 | verified |
| `2` | 1 | `qemu_kvm_q35` | 1 | `true` | 145.94 | 130.45 | null | 129.27 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 3 | `true` | 724.76 | 625.09 | null | 577.52 | verified |
| `2` | 5 | `qemu_kvm_q35` | 5 | `true` | 728.95 | 629.30 | null | 607.88 | verified |
| `2` | 10 | `qemu_kvm_q35` | 8 | `true` | 1451.12 | 1240.42 | null | 1235.54 | verified |
| `2` | 10 | `qemu_kvm_q35` | 1 | `true` | 1448.75 | 1238.01 | null | 1205.84 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 2 | `true` | 720.54 | 620.94 | null | 576.18 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 3 | `true` | 145.31 | 129.58 | null | 123.98 | verified |
| `2` | 1 | `silo_alpine` | 8 | `true` | 8.95 | 8.94 | 252.0 | 0.88 | verified |
| `2` | 5 | `qemu_kvm_q35` | 3 | `true` | 727.29 | 627.44 | null | 607.39 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 9 | `true` | 722.65 | 623.05 | null | 631.44 | verified |
| `2` | 5 | `qemu_kvm_q35` | 6 | `true` | 723.30 | 623.91 | null | 560.53 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 9 | `true` | 143.27 | 127.75 | null | 119.48 | verified |
| `2` | 1 | `qemu_kvm_q35` | 6 | `true` | 146.41 | 130.73 | null | 131.61 | verified |
| `2` | 5 | `silo_alpine` | 5 | `true` | 45.63 | 15.29 | 3476.0 | 6.82 | verified |
| `2` | 5 | `silo_alpine` | 3 | `true` | 46.17 | 15.63 | 3420.0 | 1.85 | verified |
| `2` | 5 | `qemu_kvm_q35` | 9 | `true` | 727.36 | 627.28 | null | 605.93 | verified |
| `2` | 5 | `qemu_kvm_q35` | 8 | `true` | 725.51 | 625.33 | null | 634.80 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1439.39 | 1229.61 | null | 1239.89 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 1 | `true` | 724.82 | 625.01 | null | 608.03 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 7 | `true` | 145.34 | 129.79 | null | 120.29 | verified |
| `2` | 5 | `silo_alpine` | 6 | `true` | 45.98 | 15.32 | 3856.0 | 6.34 | verified |
| `2` | 5 | `silo_alpine` | 7 | `true` | 46.23 | 15.67 | 3068.0 | 1.35 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 5 | `true` | 723.78 | 625.17 | null | 590.66 | verified |
| `2` | 10 | `silo_alpine` | 9 | `true` | 91.48 | 22.67 | 4192.0 | 15.75 | verified |
| `2` | 10 | `silo_alpine` | 3 | `true` | 91.23 | 22.77 | 5248.0 | 3.01 | verified |
| `2` | 1 | `qemu_kvm_q35` | 3 | `true` | 146.49 | 130.67 | null | 115.75 | verified |
| `2` | 10 | `silo_alpine` | 6 | `true` | 91.46 | 22.83 | 4720.0 | 18.00 | verified |
| `2` | 10 | `qemu_kvm_q35` | 5 | `true` | 1451.08 | 1239.72 | null | 1212.17 | verified |
| `2` | 5 | `silo_alpine` | 4 | `true` | 45.49 | 15.20 | 2308.0 | 10.98 | verified |
| `2` | 1 | `qemu_kvm_q35` | 4 | `true` | 144.21 | 128.61 | null | 121.34 | verified |
| `2` | 1 | `qemu_kvm_q35` | 9 | `true` | 146.14 | 130.45 | null | 118.71 | verified |
| `2` | 10 | `qemu_kvm_q35` | 6 | `true` | 1451.21 | 1240.92 | null | 1200.83 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 8 | `true` | 722.53 | 623.17 | null | 576.02 | verified |
| `2` | 10 | `qemu_kvm_q35` | 9 | `true` | 1449.18 | 1238.37 | null | 1219.08 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1441.42 | 1231.55 | null | 1189.79 | verified |
| `2` | 1 | `silo_alpine` | 1 | `true` | 8.97 | 8.96 | 248.0 | 2.56 | verified |
| `2` | 1 | `silo_alpine` | 5 | `true` | 9.09 | 9.08 | 232.0 | 0.00 | verified |
| `2` | 5 | `silo_alpine` | 8 | `true` | 45.64 | 15.34 | 3536.0 | 2.71 | verified |
| `2` | 10 | `silo_alpine` | 4 | `true` | 91.11 | 22.54 | 5140.0 | 4.60 | verified |
| `2` | 10 | `silo_alpine` | 5 | `true` | 91.02 | 22.45 | 5020.0 | 0.41 | verified |
| `2` | 5 | `qemu_kvm_microvm` | 10 | `true` | 722.62 | 623.10 | null | 557.51 | verified |
| `2` | 1 | `qemu_kvm_q35` | 2 | `true` | 146.46 | 130.73 | null | 115.35 | verified |
| `2` | 5 | `qemu_kvm_q35` | 1 | `true` | 725.31 | 625.18 | null | 593.05 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1441.73 | 1231.66 | null | 1244.07 | verified |
| `2` | 10 | `silo_alpine` | 10 | `true` | 92.03 | 23.28 | 5600.0 | 29.09 | verified |
| `2` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1441.59 | 1231.62 | null | 1193.84 | verified |
| `2` | 1 | `silo_alpine` | 9 | `true` | 8.98 | 8.97 | 248.0 | 2.67 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 5 | `true` | 143.36 | 127.80 | null | 119.46 | verified |
| `2` | 5 | `qemu_kvm_q35` | 2 | `true` | 727.41 | 627.62 | null | 595.20 | verified |
| `2` | 1 | `qemu_kvm_microvm` | 8 | `true` | 145.41 | 129.90 | null | 131.51 | verified |
| `2` | 5 | `silo_alpine` | 2 | `true` | 45.88 | 15.48 | 3100.0 | 6.66 | verified |
| `2` | 5 | `silo_alpine` | 10 | `true` | 46.00 | 15.53 | 3300.0 | 1.01 | verified |
| `2` | 5 | `silo_alpine` | 9 | `true` | 45.72 | 15.39 | 2784.0 | 0.67 | verified |
| `2` | 1 | `silo_alpine` | 3 | `true` | 9.06 | 9.04 | 256.0 | 0.11 | verified |
| `2` | 10 | `silo_alpine` | 1 | `true` | 91.20 | 22.39 | 5192.0 | 8.97 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 3 | `true` | 722.30 | 623.07 | null | 609.66 | verified |
| `3` | 5 | `qemu_kvm_q35` | 7 | `true` | 723.45 | 623.36 | null | 572.07 | verified |
| `3` | 5 | `qemu_kvm_q35` | 1 | `true` | 727.84 | 627.82 | null | 583.22 | verified |
| `3` | 1 | `silo_alpine` | 2 | `true` | 9.11 | 9.09 | 512.0 | 1.21 | verified |
| `3` | 5 | `silo_alpine` | 6 | `true` | 45.98 | 15.52 | 2936.0 | 4.75 | verified |
| `3` | 5 | `silo_alpine` | 10 | `true` | 45.39 | 14.98 | 3420.0 | 0.53 | verified |
| `3` | 1 | `silo_alpine` | 8 | `true` | 8.88 | 8.87 | 256.0 | 0.00 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 7 | `true` | 143.48 | 127.87 | null | 126.74 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 7 | `true` | 724.38 | 624.93 | null | 596.09 | verified |
| `3` | 1 | `qemu_kvm_q35` | 10 | `true` | 144.17 | 128.58 | null | 127.60 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 4 | `true` | 1442.08 | 1231.51 | null | 1200.11 | verified |
| `3` | 10 | `qemu_kvm_q35` | 9 | `true` | 1449.03 | 1238.79 | null | 1229.03 | verified |
| `3` | 5 | `qemu_kvm_q35` | 10 | `true` | 725.40 | 625.35 | null | 635.17 | verified |
| `3` | 1 | `silo_alpine` | 4 | `true` | 9.06 | 9.04 | 512.0 | 6.24 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 7 | `true` | 1437.06 | 1227.63 | null | 1170.54 | verified |
| `3` | 10 | `silo_alpine` | 5 | `true` | 91.93 | 23.51 | 5220.0 | 16.55 | verified |
| `3` | 1 | `qemu_kvm_q35` | 3 | `true` | 144.14 | 128.62 | null | 105.92 | verified |
| `3` | 10 | `silo_alpine` | 6 | `true` | 92.05 | 23.11 | 4924.0 | 13.67 | verified |
| `3` | 10 | `qemu_kvm_q35` | 10 | `true` | 1455.64 | 1244.61 | null | 1199.02 | verified |
| `3` | 10 | `qemu_kvm_q35` | 1 | `true` | 1448.32 | 1237.85 | null | 1224.68 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 2 | `true` | 1441.41 | 1231.64 | null | 1196.51 | verified |
| `3` | 1 | `qemu_kvm_q35` | 5 | `true` | 144.50 | 128.82 | null | 125.42 | verified |
| `3` | 5 | `qemu_kvm_q35` | 5 | `true` | 726.38 | 625.97 | null | 607.13 | verified |
| `3` | 10 | `silo_alpine` | 1 | `true` | 91.78 | 23.13 | 5040.0 | 4.18 | verified |
| `3` | 10 | `qemu_kvm_q35` | 6 | `true` | 1446.93 | 1236.52 | null | 1200.14 | verified |
| `3` | 5 | `silo_alpine` | 1 | `true` | 45.36 | 15.03 | 3440.0 | 6.85 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 10 | `true` | 720.29 | 621.00 | null | 561.23 | verified |
| `3` | 10 | `qemu_kvm_q35` | 2 | `true` | 1450.52 | 1239.99 | null | 1222.77 | verified |
| `3` | 5 | `silo_alpine` | 4 | `true` | 45.58 | 15.08 | 2308.0 | 11.64 | verified |
| `3` | 10 | `silo_alpine` | 7 | `true` | 90.91 | 22.51 | 4672.0 | 7.93 | verified |
| `3` | 5 | `silo_alpine` | 3 | `true` | 45.78 | 15.43 | 3728.0 | -3.23 | verified |
| `3` | 1 | `qemu_kvm_q35` | 8 | `true` | 146.29 | 130.66 | null | 111.08 | verified |
| `3` | 1 | `silo_alpine` | 7 | `true` | 9.04 | 9.03 | 248.0 | 0.23 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 10 | `true` | 1447.51 | 1237.55 | null | 1198.30 | verified |
| `3` | 1 | `silo_alpine` | 3 | `true` | 9.26 | 9.25 | 492.0 | 0.05 | verified |
| `3` | 1 | `silo_alpine` | 6 | `true` | 9.18 | 9.16 | 248.0 | 0.10 | verified |
| `3` | 1 | `silo_alpine` | 9 | `true` | 8.96 | 8.95 | 476.0 | 0.00 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 8 | `true` | 720.45 | 621.08 | null | 546.21 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 8 | `true` | 1443.60 | 1233.64 | null | 1207.94 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 9 | `true` | 1449.64 | 1239.48 | null | 1227.56 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 4 | `true` | 721.07 | 621.26 | null | 582.30 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 9 | `true` | 720.56 | 620.85 | null | 580.81 | verified |
| `3` | 10 | `silo_alpine` | 9 | `true` | 91.20 | 22.69 | 4368.0 | 22.62 | verified |
| `3` | 10 | `silo_alpine` | 3 | `true` | 91.20 | 22.68 | 4468.0 | 4.08 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 1 | `true` | 718.93 | 619.06 | null | 576.52 | verified |
| `3` | 1 | `qemu_kvm_q35` | 1 | `true` | 146.21 | 130.59 | null | 126.00 | verified |
| `3` | 1 | `silo_alpine` | 5 | `true` | 9.08 | 9.07 | 512.0 | 1.02 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 1 | `true` | 1448.17 | 1237.56 | null | 1228.31 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 5 | `true` | 1437.77 | 1227.46 | null | 1197.41 | verified |
| `3` | 10 | `silo_alpine` | 10 | `true` | 92.46 | 23.90 | 5936.0 | 10.36 | verified |
| `3` | 5 | `qemu_kvm_q35` | 9 | `true` | 729.55 | 629.37 | null | 568.76 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 8 | `true` | 145.36 | 129.87 | null | 127.85 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 9 | `true` | 145.59 | 129.89 | null | 120.11 | verified |
| `3` | 10 | `silo_alpine` | 2 | `true` | 90.90 | 22.35 | 4020.0 | 10.53 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 5 | `true` | 145.30 | 129.62 | null | 107.82 | verified |
| `3` | 10 | `qemu_kvm_q35` | 5 | `true` | 1457.58 | 1246.73 | null | 1221.44 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 1 | `true` | 145.38 | 129.81 | null | 120.20 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 3 | `true` | 1438.02 | 1227.70 | null | 1224.72 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 3 | `true` | 143.48 | 127.81 | null | 92.47 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 5 | `true` | 724.79 | 625.22 | null | 585.01 | verified |
| `3` | 5 | `silo_alpine` | 2 | `true` | 45.11 | 14.84 | 2900.0 | 6.82 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 2 | `true` | 719.97 | 621.12 | null | 583.46 | verified |
| `3` | 5 | `qemu_kvm_microvm` | 6 | `true` | 724.69 | 625.18 | null | 581.75 | verified |
| `3` | 5 | `qemu_kvm_q35` | 3 | `true` | 729.52 | 629.52 | null | 613.97 | verified |
| `3` | 5 | `silo_alpine` | 5 | `true` | 45.91 | 15.44 | 3568.0 | 8.98 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 6 | `true` | 145.34 | 129.73 | null | 127.75 | verified |
| `3` | 10 | `silo_alpine` | 8 | `true` | 91.20 | 22.62 | 4372.0 | 6.76 | verified |
| `3` | 10 | `qemu_kvm_q35` | 4 | `true` | 1451.38 | 1240.28 | null | 1217.46 | verified |
| `3` | 1 | `silo_alpine` | 10 | `true` | 9.05 | 9.03 | 512.0 | 2.04 | verified |
| `3` | 1 | `qemu_kvm_q35` | 2 | `true` | 144.21 | 128.53 | null | 128.82 | verified |
| `3` | 1 | `qemu_kvm_q35` | 4 | `true` | 146.30 | 130.62 | null | 119.30 | verified |
| `3` | 10 | `silo_alpine` | 4 | `true` | 91.39 | 22.61 | 6084.0 | 10.84 | verified |
| `3` | 5 | `qemu_kvm_q35` | 6 | `true` | 725.26 | 625.65 | null | 584.45 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 10 | `true` | 145.41 | 129.81 | null | 101.98 | verified |
| `3` | 10 | `qemu_kvm_q35` | 7 | `true` | 1449.93 | 1238.90 | null | 1232.93 | verified |
| `3` | 5 | `silo_alpine` | 7 | `true` | 45.69 | 15.41 | 3736.0 | 1.38 | verified |
| `3` | 1 | `qemu_kvm_q35` | 9 | `true` | 144.08 | 128.57 | null | 97.62 | verified |
| `3` | 5 | `silo_alpine` | 9 | `true` | 45.74 | 15.33 | 3144.0 | 5.05 | verified |
| `3` | 10 | `qemu_kvm_q35` | 3 | `true` | 1450.89 | 1240.16 | null | 1208.53 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 2 | `true` | 145.39 | 129.79 | null | 111.74 | verified |
| `3` | 10 | `qemu_kvm_q35` | 8 | `true` | 1451.86 | 1240.96 | null | 1212.99 | verified |
| `3` | 5 | `qemu_kvm_q35` | 2 | `true` | 728.12 | 628.10 | null | 601.35 | verified |
| `3` | 5 | `qemu_kvm_q35` | 8 | `true` | 726.07 | 625.58 | null | 558.39 | verified |
| `3` | 1 | `qemu_kvm_q35` | 7 | `true` | 146.08 | 130.58 | null | 105.59 | verified |
| `3` | 10 | `qemu_kvm_microvm` | 6 | `true` | 1437.35 | 1227.48 | null | 1161.77 | verified |
| `3` | 5 | `qemu_kvm_q35` | 4 | `true` | 723.51 | 623.48 | null | 606.65 | verified |
| `3` | 1 | `silo_alpine` | 1 | `true` | 9.10 | 9.09 | 228.0 | 2.38 | verified |
| `3` | 5 | `silo_alpine` | 8 | `true` | 46.20 | 15.85 | 2824.0 | 3.37 | verified |
| `3` | 1 | `qemu_kvm_microvm` | 4 | `true` | 143.57 | 127.91 | null | 111.03 | verified |
| `3` | 1 | `qemu_kvm_q35` | 6 | `true` | 144.36 | 128.70 | null | 125.55 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1113.13 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3312.09 | 3.02 |
| `1` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1120.29 | 0.89 |
| `1` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1827.27 | 2.74 |
| `1` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 86.09 | 58.08 |
| `1` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5917.94 | 1.69 |
| `1` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1850.06 | 2.70 |
| `1` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 138.81 | 72.04 |
| `1` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 43.48 | 114.98 |
| `1` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1104.11 | 0.91 |
| `1` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1811.06 | 2.76 |
| `1` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5933.97 | 1.69 |
| `1` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3096.71 | 1.61 |
| `1` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 87.21 | 114.66 |
| `1` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3041.84 | 1.64 |
| `1` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 19.14 | 52.25 |
| `1` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3027.36 | 1.65 |
| `1` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2021.84 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1869.14 | 2.67 |
| `1` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1117.34 | 0.90 |
| `1` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 91.15 | 109.71 |
| `1` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1806.59 | 2.77 |
| `1` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2046.57 | 0.49 |
| `1` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 43.14 | 115.90 |
| `1` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3213.32 | 1.56 |
| `1` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3114.85 | 1.60 |
| `1` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3034.70 | 1.65 |
| `1` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 43.82 | 114.11 |
| `1` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 18.99 | 52.65 |
| `1` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 91.23 | 109.62 |
| `1` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5920.24 | 1.69 |
| `1` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2034.43 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2035.74 | 0.49 |
| `1` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3207.96 | 3.12 |
| `1` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 44.24 | 113.02 |
| `1` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3052.16 | 1.64 |
| `1` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5930.86 | 1.69 |
| `1` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 88.42 | 113.10 |
| `1` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3273.39 | 3.06 |
| `1` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2051.90 | 0.49 |
| `1` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1773.04 | 2.82 |
| `1` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5930.73 | 1.69 |
| `1` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 18.78 | 53.26 |
| `1` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2026.59 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1110.89 | 0.90 |
| `1` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1837.78 | 2.72 |
| `1` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 35.51 | 28.16 |
| `1` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 135.57 | 73.76 |
| `1` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 18.30 | 54.66 |
| `1` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 45.90 | 108.93 |
| `1` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 17.59 | 56.85 |
| `1` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3031.94 | 1.65 |
| `1` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2032.59 | 0.49 |
| `1` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 17.48 | 57.21 |
| `1` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 41.69 | 119.92 |
| `1` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5898.27 | 1.70 |
| `1` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1818.58 | 2.75 |
| `1` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 46.03 | 108.62 |
| `1` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 88.86 | 112.54 |
| `1` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3104.84 | 1.61 |
| `1` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3237.95 | 3.09 |
| `1` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2043.36 | 0.49 |
| `1` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2063.93 | 0.48 |
| `1` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 87.83 | 113.86 |
| `1` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 44.76 | 111.70 |
| `1` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5926.66 | 1.69 |
| `1` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 44.40 | 112.61 |
| `1` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 18.92 | 52.84 |
| `1` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1793.89 | 2.79 |
| `1` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1125.12 | 0.89 |
| `1` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3241.20 | 3.08 |
| `1` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3031.27 | 1.65 |
| `1` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1837.38 | 2.72 |
| `1` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1117.68 | 0.90 |
| `1` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3276.98 | 3.05 |
| `1` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1129.28 | 0.89 |
| `1` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2034.72 | 0.49 |
| `1` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1108.91 | 0.90 |
| `1` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 23.22 | 43.06 |
| `1` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5910.91 | 1.69 |
| `1` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 93.12 | 107.39 |
| `1` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1092.95 | 0.92 |
| `1` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3223.93 | 3.10 |
| `1` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 86.68 | 115.37 |
| `1` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5963.41 | 1.68 |
| `1` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 17.74 | 56.36 |
| `1` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3276.68 | 3.05 |
| `1` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3263.96 | 3.06 |
| `1` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5906.48 | 1.69 |
| `1` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3260.57 | 3.07 |
| `2` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 44.70 | 111.85 |
| `2` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 42.30 | 118.20 |
| `2` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 92.25 | 108.40 |
| `2` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1849.10 | 2.70 |
| `2` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1860.89 | 2.69 |
| `2` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1116.57 | 0.90 |
| `2` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2035.89 | 0.49 |
| `2` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 42.35 | 118.06 |
| `2` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 90.87 | 110.04 |
| `2` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 89.40 | 111.86 |
| `2` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5915.22 | 1.69 |
| `2` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1815.28 | 2.75 |
| `2` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3359.43 | 2.98 |
| `2` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3298.47 | 3.03 |
| `2` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 21.45 | 46.62 |
| `2` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 22.11 | 45.23 |
| `2` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 36.88 | 27.11 |
| `2` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 130.30 | 76.75 |
| `2` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 92.87 | 107.68 |
| `2` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3234.17 | 3.09 |
| `2` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 42.77 | 116.91 |
| `2` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2037.64 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2046.93 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1828.44 | 2.73 |
| `2` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 135.69 | 73.70 |
| `2` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3223.78 | 3.10 |
| `2` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 19.09 | 52.39 |
| `2` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2042.47 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5939.85 | 1.68 |
| `2` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1132.17 | 0.88 |
| `2` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 18.04 | 55.45 |
| `2` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2040.60 | 0.49 |
| `2` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5910.11 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3000.79 | 1.67 |
| `2` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 17.69 | 56.52 |
| `2` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5913.16 | 1.69 |
| `2` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1111.23 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3242.25 | 3.08 |
| `2` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1114.27 | 0.90 |
| `2` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3018.09 | 1.66 |
| `2` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2043.63 | 0.49 |
| `2` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 43.08 | 116.07 |
| `2` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 19.86 | 50.36 |
| `2` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 5918.66 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5910.00 | 1.69 |
| `2` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5962.37 | 1.68 |
| `2` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3064.49 | 1.63 |
| `2` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3032.97 | 1.65 |
| `2` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5922.83 | 1.69 |
| `2` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3107.39 | 1.61 |
| `2` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 94.59 | 105.71 |
| `2` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 18.08 | 55.31 |
| `2` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3062.82 | 1.63 |
| `2` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3276.55 | 3.05 |
| `2` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1834.67 | 2.73 |
| `2` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1110.57 | 0.90 |
| `2` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 88.14 | 113.45 |
| `2` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1110.20 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3232.98 | 3.09 |
| `2` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3087.67 | 1.62 |
| `2` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 43.38 | 115.26 |
| `2` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1819.56 | 2.75 |
| `2` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1842.14 | 2.71 |
| `2` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5989.96 | 1.67 |
| `2` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 18.66 | 53.59 |
| `2` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1803.19 | 2.77 |
| `2` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 79.70 | 62.74 |
| `2` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1110.96 | 0.90 |
| `2` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2035.99 | 0.49 |
| `2` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1110.70 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3254.09 | 3.07 |
| `2` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3172.72 | 1.58 |
| `2` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2035.65 | 0.49 |
| `2` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1857.87 | 2.69 |
| `2` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 45.06 | 110.96 |
| `2` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1796.96 | 2.78 |
| `2` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3183.08 | 1.57 |
| `2` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3069.97 | 1.63 |
| `2` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 22.03 | 45.40 |
| `2` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1117.36 | 0.90 |
| `2` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3231.03 | 3.10 |
| `2` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 41.79 | 119.64 |
| `2` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3258.52 | 3.07 |
| `2` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2035.63 | 0.49 |
| `2` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2036.67 | 0.49 |
| `2` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 47.00 | 106.38 |
| `2` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 87.89 | 113.78 |
| `2` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5944.22 | 1.68 |
| `2` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1127.46 | 0.89 |
| `2` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 95.08 | 105.17 |
| `3` | 1 | `qemu_kvm_microvm` | 2 | 1 | 1 | 0 | 0 | 2040.99 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 7 | 10 | 10 | 0 | 0 | 5957.12 | 1.68 |
| `3` | 10 | `qemu_kvm_microvm` | 4 | 10 | 10 | 0 | 0 | 5905.59 | 1.69 |
| `3` | 1 | `qemu_kvm_q35` | 7 | 1 | 1 | 0 | 0 | 1114.72 | 0.90 |
| `3` | 1 | `silo_alpine` | 4 | 1 | 1 | 0 | 0 | 21.06 | 47.48 |
| `3` | 1 | `qemu_kvm_q35` | 1 | 1 | 1 | 0 | 0 | 1118.53 | 0.89 |
| `3` | 1 | `qemu_kvm_microvm` | 7 | 1 | 1 | 0 | 0 | 2040.82 | 0.49 |
| `3` | 1 | `silo_alpine` | 9 | 1 | 1 | 0 | 0 | 18.43 | 54.25 |
| `3` | 5 | `qemu_kvm_microvm` | 9 | 5 | 5 | 0 | 0 | 3128.63 | 1.60 |
| `3` | 5 | `qemu_kvm_q35` | 6 | 5 | 5 | 0 | 0 | 1795.69 | 2.78 |
| `3` | 5 | `silo_alpine` | 2 | 5 | 5 | 0 | 0 | 49.98 | 100.04 |
| `3` | 1 | `qemu_kvm_microvm` | 5 | 1 | 1 | 0 | 0 | 2042.29 | 0.49 |
| `3` | 5 | `qemu_kvm_microvm` | 4 | 5 | 5 | 0 | 0 | 3010.12 | 1.66 |
| `3` | 5 | `silo_alpine` | 9 | 5 | 5 | 0 | 0 | 43.04 | 116.17 |
| `3` | 5 | `silo_alpine` | 10 | 5 | 5 | 0 | 0 | 53.31 | 93.79 |
| `3` | 1 | `qemu_kvm_q35` | 8 | 1 | 1 | 0 | 0 | 1131.61 | 0.88 |
| `3` | 5 | `qemu_kvm_microvm` | 10 | 5 | 5 | 0 | 0 | 3061.14 | 1.63 |
| `3` | 5 | `qemu_kvm_microvm` | 8 | 5 | 5 | 0 | 0 | 3018.66 | 1.66 |
| `3` | 1 | `qemu_kvm_microvm` | 8 | 1 | 1 | 0 | 0 | 2046.71 | 0.49 |
| `3` | 1 | `silo_alpine` | 8 | 1 | 1 | 0 | 0 | 17.45 | 57.31 |
| `3` | 5 | `qemu_kvm_q35` | 4 | 5 | 5 | 0 | 0 | 1892.75 | 2.64 |
| `3` | 10 | `qemu_kvm_q35` | 5 | 10 | 10 | 0 | 0 | 3253.50 | 3.07 |
| `3` | 5 | `qemu_kvm_q35` | 3 | 5 | 5 | 0 | 0 | 1800.08 | 2.78 |
| `3` | 10 | `silo_alpine` | 10 | 10 | 10 | 0 | 0 | 118.07 | 84.70 |
| `3` | 5 | `qemu_kvm_q35` | 7 | 5 | 5 | 0 | 0 | 1807.31 | 2.77 |
| `3` | 1 | `silo_alpine` | 10 | 1 | 1 | 0 | 0 | 39.18 | 25.52 |
| `3` | 10 | `qemu_kvm_microvm` | 10 | 10 | 10 | 0 | 0 | 6007.33 | 1.67 |
| `3` | 5 | `qemu_kvm_q35` | 5 | 5 | 5 | 0 | 0 | 1807.82 | 2.77 |
| `3` | 1 | `qemu_kvm_q35` | 10 | 1 | 1 | 0 | 0 | 1119.24 | 0.89 |
| `3` | 10 | `silo_alpine` | 7 | 10 | 10 | 0 | 0 | 91.09 | 109.78 |
| `3` | 1 | `silo_alpine` | 5 | 1 | 1 | 0 | 0 | 18.23 | 54.85 |
| `3` | 1 | `silo_alpine` | 7 | 1 | 1 | 0 | 0 | 18.39 | 54.38 |
| `3` | 10 | `qemu_kvm_microvm` | 3 | 10 | 10 | 0 | 0 | 5927.47 | 1.69 |
| `3` | 10 | `qemu_kvm_microvm` | 8 | 10 | 10 | 0 | 0 | 5916.81 | 1.69 |
| `3` | 10 | `qemu_kvm_q35` | 7 | 10 | 10 | 0 | 0 | 3222.62 | 3.10 |
| `3` | 10 | `silo_alpine` | 6 | 10 | 10 | 0 | 0 | 87.85 | 113.83 |
| `3` | 1 | `silo_alpine` | 6 | 1 | 1 | 0 | 0 | 18.34 | 54.53 |
| `3` | 5 | `qemu_kvm_microvm` | 1 | 5 | 5 | 0 | 0 | 3081.03 | 1.62 |
| `3` | 10 | `qemu_kvm_microvm` | 1 | 10 | 10 | 0 | 0 | 5946.78 | 1.68 |
| `3` | 10 | `silo_alpine` | 1 | 10 | 10 | 0 | 0 | 90.01 | 111.10 |
| `3` | 1 | `qemu_kvm_microvm` | 3 | 1 | 1 | 0 | 0 | 2031.91 | 0.49 |
| `3` | 1 | `qemu_kvm_q35` | 3 | 1 | 1 | 0 | 0 | 1105.95 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 9 | 5 | 5 | 0 | 0 | 1814.10 | 2.76 |
| `3` | 10 | `qemu_kvm_microvm` | 2 | 10 | 10 | 0 | 0 | 5946.47 | 1.68 |
| `3` | 10 | `silo_alpine` | 3 | 10 | 10 | 0 | 0 | 89.95 | 111.17 |
| `3` | 5 | `qemu_kvm_microvm` | 3 | 5 | 5 | 0 | 0 | 3065.08 | 1.63 |
| `3` | 5 | `silo_alpine` | 3 | 5 | 5 | 0 | 0 | 42.33 | 118.12 |
| `3` | 1 | `qemu_kvm_q35` | 9 | 1 | 1 | 0 | 0 | 1116.03 | 0.90 |
| `3` | 1 | `qemu_kvm_q35` | 6 | 1 | 1 | 0 | 0 | 1109.04 | 0.90 |
| `3` | 5 | `qemu_kvm_q35` | 2 | 5 | 5 | 0 | 0 | 1810.47 | 2.76 |
| `3` | 5 | `silo_alpine` | 7 | 5 | 5 | 0 | 0 | 80.54 | 62.08 |
| `3` | 10 | `qemu_kvm_microvm` | 9 | 10 | 10 | 0 | 0 | 5907.35 | 1.69 |
| `3` | 10 | `silo_alpine` | 8 | 10 | 10 | 0 | 0 | 89.89 | 111.25 |
| `3` | 1 | `qemu_kvm_q35` | 2 | 1 | 1 | 0 | 0 | 1105.16 | 0.91 |
| `3` | 10 | `qemu_kvm_microvm` | 5 | 10 | 10 | 0 | 0 | 5919.07 | 1.69 |
| `3` | 1 | `silo_alpine` | 2 | 1 | 1 | 0 | 0 | 17.90 | 55.87 |
| `3` | 5 | `silo_alpine` | 4 | 5 | 5 | 0 | 0 | 44.92 | 111.31 |
| `3` | 10 | `qemu_kvm_q35` | 10 | 10 | 10 | 0 | 0 | 3269.30 | 3.06 |
| `3` | 10 | `qemu_kvm_q35` | 8 | 10 | 10 | 0 | 0 | 3264.38 | 3.06 |
| `3` | 5 | `silo_alpine` | 8 | 5 | 5 | 0 | 0 | 96.47 | 51.83 |
| `3` | 5 | `qemu_kvm_microvm` | 2 | 5 | 5 | 0 | 0 | 3177.04 | 1.57 |
| `3` | 1 | `qemu_kvm_microvm` | 4 | 1 | 1 | 0 | 0 | 2035.76 | 0.49 |
| `3` | 10 | `silo_alpine` | 5 | 10 | 10 | 0 | 0 | 86.16 | 116.07 |
| `3` | 1 | `qemu_kvm_q35` | 4 | 1 | 1 | 0 | 0 | 1103.74 | 0.91 |
| `3` | 10 | `qemu_kvm_q35` | 1 | 10 | 10 | 0 | 0 | 3287.22 | 3.04 |
| `3` | 1 | `qemu_kvm_microvm` | 6 | 1 | 1 | 0 | 0 | 2034.30 | 0.49 |
| `3` | 10 | `qemu_kvm_microvm` | 6 | 10 | 10 | 0 | 0 | 5914.10 | 1.69 |
| `3` | 5 | `qemu_kvm_microvm` | 7 | 5 | 5 | 0 | 0 | 3081.61 | 1.62 |
| `3` | 10 | `qemu_kvm_q35` | 2 | 10 | 10 | 0 | 0 | 3315.01 | 3.02 |
| `3` | 10 | `silo_alpine` | 2 | 10 | 10 | 0 | 0 | 114.73 | 87.16 |
| `3` | 1 | `silo_alpine` | 1 | 1 | 1 | 0 | 0 | 19.28 | 51.87 |
| `3` | 10 | `qemu_kvm_q35` | 4 | 10 | 10 | 0 | 0 | 3222.42 | 3.10 |
| `3` | 1 | `qemu_kvm_microvm` | 1 | 1 | 1 | 0 | 0 | 2038.66 | 0.49 |
| `3` | 1 | `qemu_kvm_microvm` | 9 | 1 | 1 | 0 | 0 | 2039.86 | 0.49 |
| `3` | 1 | `silo_alpine` | 3 | 1 | 1 | 0 | 0 | 18.41 | 54.31 |
| `3` | 5 | `qemu_kvm_q35` | 10 | 5 | 5 | 0 | 0 | 1820.04 | 2.75 |
| `3` | 10 | `silo_alpine` | 4 | 10 | 10 | 0 | 0 | 139.57 | 71.65 |
| `3` | 5 | `qemu_kvm_q35` | 8 | 5 | 5 | 0 | 0 | 1803.48 | 2.77 |
| `3` | 10 | `qemu_kvm_q35` | 9 | 10 | 10 | 0 | 0 | 3310.89 | 3.02 |
| `3` | 1 | `qemu_kvm_microvm` | 10 | 1 | 1 | 0 | 0 | 2072.64 | 0.48 |
| `3` | 5 | `qemu_kvm_q35` | 1 | 5 | 5 | 0 | 0 | 1799.24 | 2.78 |
| `3` | 5 | `qemu_kvm_microvm` | 5 | 5 | 5 | 0 | 0 | 3092.13 | 1.62 |
| `3` | 5 | `silo_alpine` | 1 | 5 | 5 | 0 | 0 | 42.48 | 117.69 |
| `3` | 10 | `qemu_kvm_q35` | 3 | 10 | 10 | 0 | 0 | 3306.19 | 3.02 |
| `3` | 5 | `silo_alpine` | 5 | 5 | 5 | 0 | 0 | 52.11 | 95.96 |
| `3` | 1 | `qemu_kvm_q35` | 5 | 1 | 1 | 0 | 0 | 1119.98 | 0.89 |
| `3` | 10 | `silo_alpine` | 9 | 10 | 10 | 0 | 0 | 89.09 | 112.25 |
| `3` | 5 | `silo_alpine` | 6 | 5 | 5 | 0 | 0 | 42.26 | 118.32 |
| `3` | 10 | `qemu_kvm_q35` | 6 | 10 | 10 | 0 | 0 | 3245.05 | 3.08 |
| `3` | 5 | `qemu_kvm_microvm` | 6 | 5 | 5 | 0 | 0 | 3094.45 | 1.62 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen /home/codegrey/work/silo/docs/benchmarks/m05-publication-kvm/config-c-128m/runs/kvm-20261220T072625Z-d0bb57f-e43783 --strict`
