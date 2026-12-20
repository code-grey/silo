# Silo API Benchmark Report (Publication Harness)

- **Run ID:** `api-20261220T053444Z-376a5e6-780e0d`
- **Methodology Validation:** **`PASS`** (latency=`PASS`, memory=`PASS`, throughput=`PASS`)
- **Timestamp (UTC):** `2026-12-20T05:34:44Z`
- **Harness Git Revision:** `376a5e6000b966b8eb44f4b56f890b88b9c16ea0` (dirty: `False`)
- **Embedded Binary Revision:** `376a5e6000b966b8eb44f4b56f890b88b9c16ea0` (vcs.modified: `False`)
- **Binary SHA-256:** `d04feeeef00a90cce4ea2eebf9342ce42f7eea24c9a6e6fa7e89f97b5ebed01b` (`9707680` bytes, `static`)
- **Compiler:** `go1.27.4` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=376a5e6000b966b8eb44f4b56f890b88b9c16ea0, vcs.time=2026-12-20T05:19:29Z, vcs.modified=false`
- **Host:** `6.8.0-155-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** `64` MiB (`67108864` B), `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

## 1. Methodology Validation (PASS / FAIL)

| Check | Status | Detail |
| :--- | :--- | :--- |
| `mandatory_evidence_files` | **PASS** | all present |
| `mandatory_metadata_fields` | **PASS** | all populated |
| `clean_committed_build` | **PASS** | harness_dirty=False, embedded_vcs_modified=False |
| `binary_hash_verified` | **PASS** | matches expected SHA-256 |
| `alpine_identity_parity` | **PASS** | release, busybox, and musl loader match |
| `effective_limits_verified` | **PASS** | podman=True, silo=True |
| `sessions_and_distinct_seeds` | **PASS** | sessions=3, seeds=[20261219, 20262228, 20263237] |
| `warmups_all_passed` | **PASS** | warmup_attempts=60, warmup_failures=0, sessions=['1', '2', '3'] |
| `attempts_non_empty` | **PASS** | attempts=1200 |
| `attempts_unique_and_ordered` | **PASS** | dup_attempt_keys=0, dup_orders=0 |
| `equal_principal_sample_counts` | **PASS** | counts_per_session_workload=[100], expected_runs=100 |
| `all_sessions_present_in_attempts` | **PASS** | expected=['1', '2', '3'], found=['1', '2', '3'] |
| `no_invalid_attempt_status` | **PASS** | invalid_statuses=0 |
| `valid_finite_attempt_timings` | **PASS** | bad_timings=0 |
| `schedule_correspondence` | **PASS** | 1:1 match |
| `memory_non_empty_all_sessions` | **PASS** | memory_samples=180, sessions=['1', '2', '3'], schedule=1:1 match |
| `memory_overlap_integrity` | **PASS** | memory_samples=180, invalid_overlap=0, bad_mem_vals=0 |
| `throughput_non_empty_all_sessions` | **PASS** | throughput_waves=180, jobs=960, sessions=['1', '2', '3'], schedule=1:1 match |
| `throughput_math_and_timing` | **PASS** | tp_math_errs=0, tp_job_timing_errs=0, dup_tp_jobs=0 |
| `zero_leftovers_after_recovery` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`podman`**: version=`podman version 4.9.3`, transport=`unix:///tmp/silo-api-pub-uk1niyor/podman.sock`, storage=`overlay`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, transport=`tcp://127.0.0.1:18089`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `podman` | `67108864` | `50` | `100000 100000` | `True` | `True` |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 404.116 | 455.874 | 445.464 | 545.607 | null (n<1000) | 732.969 | 49.090 |
| `session` | `1` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 48.635 | 79.508 | 78.645 | 104.667 | null (n<1000) | 137.239 | 17.898 |
| `session` | `1` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 51.410 | 82.613 | 81.480 | 114.973 | null (n<1000) | 208.345 | 21.593 |
| `session` | `1` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 487.193 | 628.620 | 597.687 | 779.266 | null (n<1000) | 1505.455 | 156.092 |
| `session` | `2` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 401.047 | 445.320 | 441.762 | 491.065 | null (n<1000) | 643.875 | 31.287 |
| `session` | `2` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 55.124 | 93.729 | 91.800 | 132.768 | null (n<1000) | 144.873 | 24.523 |
| `session` | `2` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 53.062 | 94.592 | 99.124 | 128.746 | null (n<1000) | 148.223 | 24.650 |
| `session` | `2` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 542.543 | 648.618 | 641.928 | 750.555 | null (n<1000) | 944.544 | 66.034 |
| `session` | `3` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 403.383 | 487.713 | 461.663 | 619.325 | null (n<1000) | 848.065 | 76.516 |
| `session` | `3` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 62.532 | 113.025 | 108.379 | 171.782 | null (n<1000) | 309.261 | 40.936 |
| `session` | `3` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 56.090 | 106.508 | 102.097 | 157.173 | null (n<1000) | 228.659 | 36.414 |
| `session` | `3` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 539.301 | 767.252 | 728.255 | 1110.011 | null (n<1000) | 1354.266 | 158.175 |
| `aggregate` | `all` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 401.047 | 462.969 | 447.540 | 597.924 | null (n<1000) | 848.065 | 58.192 |
| `aggregate` | `all` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 48.635 | 95.421 | 87.773 | 151.719 | null (n<1000) | 309.261 | 32.393 |
| `aggregate` | `all` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 51.410 | 94.571 | 88.501 | 143.915 | null (n<1000) | 228.659 | 29.834 |
| `aggregate` | `all` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 487.193 | 681.497 | 644.327 | 957.524 | null (n<1000) | 1505.455 | 146.803 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 5 | `silo_serve` | 6 | `true` | 61.95 | 24.36 | 968.0 | 8.91 | verified |
| `1` | 1 | `podman_service` | 6 | `true` | 62.10 | 53.63 | 240.0 | -6.77 | verified |
| `1` | 5 | `podman_service` | 1 | `true` | 90.45 | 58.39 | 1232.0 | 4.25 | verified |
| `1` | 1 | `podman_service` | 8 | `true` | 63.20 | 54.79 | 232.0 | 9.88 | verified |
| `1` | 5 | `podman_service` | 4 | `true` | 91.35 | 59.23 | 1172.0 | 5.52 | verified |
| `1` | 10 | `silo_serve` | 2 | `true` | 110.83 | 34.13 | 1600.0 | 18.25 | verified |
| `1` | 5 | `silo_serve` | 10 | `true` | 63.59 | 25.83 | 880.0 | -6.76 | verified |
| `1` | 5 | `podman_service` | 9 | `true` | 91.82 | 59.78 | 1172.0 | 21.99 | verified |
| `1` | 1 | `podman_service` | 10 | `true` | 64.65 | 56.22 | 232.0 | -11.11 | verified |
| `1` | 1 | `podman_service` | 1 | `true` | 64.28 | 55.73 | 224.0 | 10.14 | verified |
| `1` | 5 | `silo_serve` | 4 | `true` | 63.12 | 25.03 | 832.0 | 11.08 | verified |
| `1` | 10 | `podman_service` | 8 | `true` | 128.30 | 65.72 | 2424.0 | 33.43 | verified |
| `1` | 1 | `podman_service` | 5 | `true` | 67.15 | 58.64 | 232.0 | 1.53 | verified |
| `1` | 1 | `silo_serve` | 10 | `true` | 24.98 | 18.11 | 192.0 | 1.92 | verified |
| `1` | 5 | `silo_serve` | 7 | `true` | 62.94 | 25.24 | 944.0 | 3.00 | verified |
| `1` | 10 | `silo_serve` | 7 | `true` | 110.23 | 33.86 | 1572.0 | 9.16 | verified |
| `1` | 5 | `podman_service` | 8 | `true` | 93.58 | 61.66 | 1168.0 | -3.37 | verified |
| `1` | 10 | `podman_service` | 4 | `true` | 128.83 | 66.66 | 2332.0 | 49.00 | verified |
| `1` | 1 | `podman_service` | 2 | `true` | 68.17 | 59.73 | 232.0 | 1.13 | verified |
| `1` | 5 | `podman_service` | 2 | `true` | 95.04 | 62.77 | 1156.0 | -16.16 | verified |
| `1` | 10 | `silo_serve` | 10 | `true` | 110.95 | 34.36 | 1644.0 | 13.52 | verified |
| `1` | 5 | `podman_service` | 3 | `true` | 94.82 | 62.61 | 1176.0 | -8.02 | verified |
| `1` | 1 | `podman_service` | 4 | `true` | 67.04 | 58.69 | 236.0 | -5.51 | verified |
| `1` | 10 | `silo_serve` | 8 | `true` | 110.33 | 33.89 | 1868.0 | 11.09 | verified |
| `1` | 5 | `silo_serve` | 3 | `true` | 63.51 | 25.84 | 1052.0 | 11.16 | verified |
| `1` | 1 | `silo_serve` | 5 | `true` | 25.59 | 18.71 | 164.0 | -6.71 | verified |
| `1` | 10 | `silo_serve` | 3 | `true` | 111.12 | 34.54 | 1828.0 | 13.00 | verified |
| `1` | 1 | `silo_serve` | 2 | `true` | 26.23 | 19.35 | 184.0 | -4.26 | verified |
| `1` | 5 | `podman_service` | 7 | `true` | 94.92 | 62.55 | 1172.0 | 12.58 | verified |
| `1` | 1 | `silo_serve` | 3 | `true` | 26.11 | 19.23 | 156.0 | 1.95 | verified |
| `1` | 10 | `podman_service` | 7 | `true` | 129.77 | 67.21 | 2312.0 | 20.09 | verified |
| `1` | 5 | `silo_serve` | 9 | `true` | 62.60 | 24.90 | 984.0 | 7.92 | verified |
| `1` | 1 | `silo_serve` | 4 | `true` | 25.00 | 18.06 | 136.0 | 2.01 | verified |
| `1` | 10 | `silo_serve` | 6 | `true` | 110.75 | 34.12 | 1716.0 | 13.77 | verified |
| `1` | 5 | `silo_serve` | 2 | `true` | 63.05 | 25.12 | 932.0 | 4.58 | verified |
| `1` | 10 | `podman_service` | 10 | `true` | 130.72 | 68.44 | 2320.0 | 24.71 | verified |
| `1` | 1 | `podman_service` | 9 | `true` | 69.09 | 60.61 | 316.0 | -3.09 | verified |
| `1` | 10 | `podman_service` | 9 | `true` | 131.92 | 69.06 | 2356.0 | 16.77 | verified |
| `1` | 1 | `podman_service` | 7 | `true` | 69.61 | 61.21 | 312.0 | 8.56 | verified |
| `1` | 10 | `podman_service` | 5 | `true` | 131.37 | 68.75 | 2336.0 | 19.03 | verified |
| `1` | 10 | `silo_serve` | 9 | `true` | 112.85 | 35.89 | 1836.0 | 12.55 | verified |
| `1` | 5 | `silo_serve` | 1 | `true` | 64.11 | 26.22 | 912.0 | 4.51 | verified |
| `1` | 10 | `silo_serve` | 4 | `true` | 109.85 | 33.52 | 1400.0 | 10.24 | verified |
| `1` | 10 | `podman_service` | 1 | `true` | 131.70 | 69.20 | 2316.0 | 41.07 | verified |
| `1` | 10 | `silo_serve` | 5 | `true` | 111.50 | 34.57 | 1700.0 | 12.26 | verified |
| `1` | 5 | `silo_serve` | 8 | `true` | 64.20 | 26.31 | 916.0 | 13.16 | verified |
| `1` | 5 | `silo_serve` | 5 | `true` | 63.69 | 25.84 | 976.0 | 5.23 | verified |
| `1` | 1 | `silo_serve` | 6 | `true` | 25.53 | 18.66 | 224.0 | -9.50 | verified |
| `1` | 10 | `silo_serve` | 1 | `true` | 110.42 | 33.65 | 1568.0 | 15.55 | verified |
| `1` | 10 | `podman_service` | 2 | `true` | 131.66 | 69.21 | 2352.0 | 43.33 | verified |
| `1` | 1 | `silo_serve` | 8 | `true` | 25.98 | 19.11 | 152.0 | 0.96 | verified |
| `1` | 1 | `podman_service` | 3 | `true` | 69.87 | 61.42 | 228.0 | 2.44 | verified |
| `1` | 10 | `podman_service` | 3 | `true` | 132.05 | 69.59 | 2340.0 | 12.12 | verified |
| `1` | 1 | `silo_serve` | 7 | `true` | 26.00 | 19.12 | 156.0 | 3.41 | verified |
| `1` | 1 | `silo_serve` | 1 | `true` | 26.24 | 19.36 | 148.0 | 0.96 | verified |
| `1` | 5 | `podman_service` | 6 | `true` | 97.02 | 65.04 | 1164.0 | 35.84 | verified |
| `1` | 5 | `podman_service` | 5 | `true` | 97.37 | 65.35 | 1156.0 | 3.34 | verified |
| `1` | 10 | `podman_service` | 6 | `true` | 131.42 | 68.70 | 2344.0 | -6.36 | verified |
| `1` | 1 | `silo_serve` | 9 | `true` | 26.12 | 19.25 | 144.0 | 2.95 | verified |
| `1` | 5 | `podman_service` | 10 | `true` | 96.10 | 63.90 | 1176.0 | 23.63 | verified |
| `2` | 5 | `silo_serve` | 9 | `true` | 63.14 | 25.33 | 908.0 | 5.43 | verified |
| `2` | 10 | `silo_serve` | 4 | `true` | 110.62 | 34.20 | 1668.0 | 8.03 | verified |
| `2` | 1 | `silo_serve` | 1 | `true` | 27.02 | 20.15 | 200.0 | 0.02 | verified |
| `2` | 1 | `silo_serve` | 4 | `true` | 27.09 | 20.21 | 164.0 | 0.10 | verified |
| `2` | 1 | `podman_service` | 3 | `true` | 68.05 | 59.61 | 236.0 | 0.73 | verified |
| `2` | 10 | `podman_service` | 10 | `true` | 130.88 | 68.47 | 2360.0 | 35.57 | verified |
| `2` | 5 | `podman_service` | 6 | `true` | 96.22 | 63.77 | 1172.0 | 0.38 | verified |
| `2` | 10 | `silo_serve` | 6 | `true` | 110.91 | 34.32 | 1908.0 | 17.64 | verified |
| `2` | 10 | `podman_service` | 4 | `true` | 131.00 | 68.25 | 2324.0 | 17.95 | verified |
| `2` | 5 | `podman_service` | 3 | `true` | 97.68 | 65.54 | 1172.0 | 7.46 | verified |
| `2` | 10 | `podman_service` | 1 | `true` | 131.99 | 69.57 | 2368.0 | 18.99 | verified |
| `2` | 5 | `silo_serve` | 10 | `true` | 64.03 | 26.13 | 1164.0 | 2.54 | verified |
| `2` | 10 | `podman_service` | 2 | `true` | 132.78 | 70.18 | 2332.0 | 3.58 | verified |
| `2` | 5 | `podman_service` | 1 | `true` | 97.18 | 64.87 | 1164.0 | 9.09 | verified |
| `2` | 1 | `podman_service` | 8 | `true` | 69.61 | 61.17 | 236.0 | 8.13 | verified |
| `2` | 1 | `silo_serve` | 5 | `true` | 26.13 | 19.26 | 172.0 | -7.41 | verified |
| `2` | 5 | `podman_service` | 10 | `true` | 96.80 | 64.63 | 1168.0 | -13.76 | verified |
| `2` | 5 | `podman_service` | 5 | `true` | 96.95 | 64.83 | 1180.0 | 3.65 | verified |
| `2` | 10 | `silo_serve` | 5 | `true` | 110.47 | 33.79 | 1568.0 | 18.77 | verified |
| `2` | 10 | `silo_serve` | 9 | `true` | 111.37 | 34.52 | 1652.0 | 8.04 | verified |
| `2` | 5 | `silo_serve` | 5 | `true` | 63.85 | 25.99 | 980.0 | 9.97 | verified |
| `2` | 5 | `podman_service` | 2 | `true` | 97.13 | 64.65 | 1156.0 | -1.67 | verified |
| `2` | 5 | `silo_serve` | 3 | `true` | 63.81 | 26.12 | 896.0 | 5.07 | verified |
| `2` | 1 | `silo_serve` | 9 | `true` | 26.43 | 19.55 | 188.0 | 1.52 | verified |
| `2` | 10 | `silo_serve` | 10 | `true` | 110.35 | 33.80 | 1600.0 | 13.57 | verified |
| `2` | 1 | `silo_serve` | 7 | `true` | 26.44 | 19.56 | 232.0 | -0.07 | verified |
| `2` | 10 | `podman_service` | 5 | `true` | 131.32 | 68.70 | 2320.0 | 6.25 | verified |
| `2` | 1 | `podman_service` | 6 | `true` | 68.88 | 60.45 | 236.0 | 3.98 | verified |
| `2` | 5 | `silo_serve` | 4 | `true` | 64.29 | 26.40 | 740.0 | 6.32 | verified |
| `2` | 10 | `silo_serve` | 1 | `true` | 112.71 | 35.76 | 1812.0 | 7.18 | verified |
| `2` | 10 | `silo_serve` | 7 | `true` | 111.70 | 34.97 | 1536.0 | 2.43 | verified |
| `2` | 1 | `silo_serve` | 3 | `true` | 26.24 | 19.36 | 156.0 | 0.68 | verified |
| `2` | 10 | `silo_serve` | 3 | `true` | 111.89 | 35.26 | 1816.0 | 10.66 | verified |
| `2` | 10 | `podman_service` | 3 | `true` | 132.00 | 69.68 | 2316.0 | 16.01 | verified |
| `2` | 1 | `silo_serve` | 10 | `true` | 26.54 | 19.67 | 368.0 | 1.20 | verified |
| `2` | 1 | `podman_service` | 1 | `true` | 70.11 | 61.62 | 240.0 | 9.13 | verified |
| `2` | 10 | `podman_service` | 6 | `true` | 132.06 | 69.66 | 2320.0 | 35.30 | verified |
| `2` | 5 | `podman_service` | 9 | `true` | 97.50 | 65.27 | 1172.0 | -8.11 | verified |
| `2` | 5 | `silo_serve` | 8 | `true` | 64.27 | 26.50 | 992.0 | 7.45 | verified |
| `2` | 1 | `podman_service` | 4 | `true` | 70.08 | 61.66 | 236.0 | 0.30 | verified |
| `2` | 5 | `silo_serve` | 2 | `true` | 63.51 | 25.61 | 1476.0 | -1.34 | verified |
| `2` | 10 | `podman_service` | 8 | `true` | 132.27 | 69.71 | 2352.0 | 2.09 | verified |
| `2` | 5 | `silo_serve` | 1 | `true` | 63.58 | 25.67 | 792.0 | 3.15 | verified |
| `2` | 5 | `silo_serve` | 7 | `true` | 64.79 | 26.61 | 836.0 | 5.07 | verified |
| `2` | 5 | `silo_serve` | 6 | `true` | 63.54 | 25.86 | 824.0 | 3.80 | verified |
| `2` | 1 | `silo_serve` | 2 | `true` | 25.98 | 19.11 | 148.0 | 0.47 | verified |
| `2` | 1 | `silo_serve` | 6 | `true` | 26.16 | 19.29 | 148.0 | 0.74 | verified |
| `2` | 5 | `podman_service` | 7 | `true` | 96.93 | 64.76 | 1180.0 | 13.69 | verified |
| `2` | 1 | `podman_service` | 10 | `true` | 69.00 | 60.55 | 232.0 | 8.94 | verified |
| `2` | 5 | `podman_service` | 8 | `true` | 96.57 | 64.37 | 1184.0 | 24.27 | verified |
| `2` | 1 | `podman_service` | 2 | `true` | 68.78 | 60.39 | 236.0 | -8.32 | verified |
| `2` | 1 | `podman_service` | 5 | `true` | 69.03 | 60.52 | 272.0 | 8.37 | verified |
| `2` | 1 | `podman_service` | 7 | `true` | 68.78 | 60.38 | 232.0 | 3.03 | verified |
| `2` | 10 | `podman_service` | 7 | `true` | 132.15 | 69.73 | 2360.0 | 45.99 | verified |
| `2` | 10 | `silo_serve` | 2 | `true` | 112.11 | 35.06 | 1528.0 | 13.80 | verified |
| `2` | 1 | `silo_serve` | 8 | `true` | 26.19 | 19.32 | 224.0 | -2.70 | verified |
| `2` | 5 | `podman_service` | 4 | `true` | 97.85 | 65.56 | 1172.0 | 1.92 | verified |
| `2` | 1 | `podman_service` | 9 | `true` | 70.24 | 61.73 | 244.0 | -9.18 | verified |
| `2` | 10 | `silo_serve` | 8 | `true` | 112.06 | 35.45 | 1528.0 | 18.06 | verified |
| `2` | 10 | `podman_service` | 9 | `true` | 131.25 | 68.63 | 2344.0 | 3.20 | verified |
| `3` | 10 | `podman_service` | 4 | `true` | 131.99 | 69.39 | 2316.0 | 20.85 | verified |
| `3` | 10 | `podman_service` | 7 | `true` | 132.59 | 69.93 | 2348.0 | 15.11 | verified |
| `3` | 10 | `silo_serve` | 6 | `true` | 110.93 | 34.30 | 1468.0 | 23.40 | verified |
| `3` | 1 | `silo_serve` | 6 | `true` | 26.70 | 19.83 | 144.0 | 0.09 | verified |
| `3` | 5 | `podman_service` | 6 | `true` | 98.19 | 65.85 | 1176.0 | 12.76 | verified |
| `3` | 1 | `podman_service` | 3 | `true` | 70.61 | 62.16 | 228.0 | 9.71 | verified |
| `3` | 5 | `silo_serve` | 2 | `true` | 63.85 | 25.96 | 976.0 | 6.05 | verified |
| `3` | 10 | `silo_serve` | 4 | `true` | 110.93 | 34.44 | 1552.0 | 11.28 | verified |
| `3` | 1 | `silo_serve` | 5 | `true` | 26.45 | 19.57 | 152.0 | -7.54 | verified |
| `3` | 5 | `silo_serve` | 3 | `true` | 64.90 | 26.89 | 952.0 | 0.45 | verified |
| `3` | 5 | `podman_service` | 4 | `true` | 97.65 | 65.59 | 1164.0 | -0.73 | verified |
| `3` | 1 | `silo_serve` | 10 | `true` | 26.16 | 19.29 | 152.0 | 0.31 | verified |
| `3` | 1 | `podman_service` | 7 | `true` | 70.29 | 61.93 | 240.0 | -9.28 | verified |
| `3` | 10 | `podman_service` | 9 | `true` | 133.31 | 71.05 | 2340.0 | 37.78 | verified |
| `3` | 1 | `silo_serve` | 9 | `true` | 25.58 | 18.71 | 188.0 | 0.29 | verified |
| `3` | 5 | `podman_service` | 9 | `true` | 99.32 | 67.22 | 1180.0 | 16.13 | verified |
| `3` | 5 | `silo_serve` | 6 | `true` | 63.28 | 25.55 | 968.0 | 8.20 | verified |
| `3` | 1 | `podman_service` | 2 | `true` | 71.23 | 62.80 | 236.0 | 2.64 | verified |
| `3` | 5 | `podman_service` | 1 | `true` | 98.54 | 66.51 | 1156.0 | 17.13 | verified |
| `3` | 10 | `silo_serve` | 5 | `true` | 111.40 | 34.89 | 1556.0 | 21.63 | verified |
| `3` | 10 | `silo_serve` | 10 | `true` | 110.23 | 33.85 | 1876.0 | 15.25 | verified |
| `3` | 10 | `podman_service` | 8 | `true` | 134.39 | 71.90 | 2324.0 | 20.32 | verified |
| `3` | 1 | `podman_service` | 10 | `true` | 72.70 | 64.31 | 228.0 | 0.26 | verified |
| `3` | 1 | `podman_service` | 9 | `true` | 72.82 | 64.39 | 244.0 | 4.46 | verified |
| `3` | 1 | `silo_serve` | 4 | `true` | 26.72 | 19.84 | 356.0 | 0.47 | verified |
| `3` | 5 | `podman_service` | 3 | `true` | 99.71 | 67.52 | 1168.0 | -0.93 | verified |
| `3` | 10 | `silo_serve` | 7 | `true` | 111.42 | 34.92 | 1560.0 | 24.13 | verified |
| `3` | 10 | `silo_serve` | 3 | `true` | 111.42 | 34.77 | 1676.0 | 10.59 | verified |
| `3` | 5 | `silo_serve` | 9 | `true` | 64.85 | 26.81 | 1388.0 | 0.43 | verified |
| `3` | 5 | `silo_serve` | 10 | `true` | 64.26 | 26.48 | 864.0 | -1.40 | verified |
| `3` | 10 | `silo_serve` | 1 | `true` | 111.07 | 34.56 | 1504.0 | 7.68 | verified |
| `3` | 1 | `silo_serve` | 1 | `true` | 26.27 | 19.39 | 144.0 | 3.77 | verified |
| `3` | 10 | `podman_service` | 6 | `true` | 133.71 | 71.34 | 2332.0 | -9.86 | verified |
| `3` | 1 | `podman_service` | 1 | `true` | 72.87 | 64.42 | 232.0 | 3.73 | verified |
| `3` | 5 | `podman_service` | 10 | `true` | 99.04 | 66.77 | 1160.0 | 23.87 | verified |
| `3` | 10 | `podman_service` | 10 | `true` | 134.07 | 71.44 | 2324.0 | 19.98 | verified |
| `3` | 5 | `silo_serve` | 5 | `true` | 63.47 | 25.83 | 756.0 | 12.91 | verified |
| `3` | 5 | `podman_service` | 2 | `true` | 98.07 | 66.15 | 1164.0 | -20.68 | verified |
| `3` | 5 | `silo_serve` | 4 | `true` | 63.51 | 25.79 | 760.0 | 5.59 | verified |
| `3` | 1 | `podman_service` | 5 | `true` | 70.82 | 62.36 | 228.0 | 3.61 | verified |
| `3` | 5 | `silo_serve` | 1 | `true` | 63.35 | 25.50 | 980.0 | 1.70 | verified |
| `3` | 10 | `podman_service` | 1 | `true` | 133.52 | 71.28 | 2340.0 | 8.61 | verified |
| `3` | 1 | `podman_service` | 6 | `true` | 72.54 | 64.02 | 232.0 | 2.35 | verified |
| `3` | 10 | `silo_serve` | 2 | `true` | 111.59 | 34.91 | 1804.0 | 23.71 | verified |
| `3` | 5 | `podman_service` | 7 | `true` | 99.86 | 67.67 | 1180.0 | 10.12 | verified |
| `3` | 10 | `silo_serve` | 9 | `true` | 112.50 | 35.98 | 1636.0 | 20.20 | verified |
| `3` | 1 | `silo_serve` | 8 | `true` | 26.95 | 20.07 | 184.0 | -1.96 | verified |
| `3` | 5 | `podman_service` | 5 | `true` | 99.55 | 67.51 | 1176.0 | 26.62 | verified |
| `3` | 1 | `podman_service` | 8 | `true` | 72.27 | 63.75 | 228.0 | 2.01 | verified |
| `3` | 5 | `podman_service` | 8 | `true` | 98.89 | 66.83 | 1160.0 | 20.18 | verified |
| `3` | 5 | `silo_serve` | 8 | `true` | 65.41 | 27.43 | 744.0 | 7.59 | verified |
| `3` | 1 | `silo_serve` | 3 | `true` | 26.36 | 19.49 | 144.0 | -0.12 | verified |
| `3` | 5 | `silo_serve` | 7 | `true` | 63.84 | 26.26 | 1248.0 | 2.16 | verified |
| `3` | 1 | `podman_service` | 4 | `true` | 71.44 | 62.90 | 228.0 | -7.36 | verified |
| `3` | 10 | `podman_service` | 2 | `true` | 133.20 | 70.73 | 2344.0 | 23.55 | verified |
| `3` | 10 | `silo_serve` | 8 | `true` | 111.25 | 34.54 | 1792.0 | 26.61 | verified |
| `3` | 10 | `podman_service` | 3 | `true` | 133.60 | 71.37 | 2368.0 | 25.19 | verified |
| `3` | 1 | `silo_serve` | 7 | `true` | 26.25 | 19.38 | 184.0 | 5.36 | verified |
| `3` | 10 | `podman_service` | 5 | `true` | 134.73 | 72.23 | 2344.0 | 17.51 | verified |
| `3` | 1 | `silo_serve` | 2 | `true` | 26.46 | 19.59 | 184.0 | 0.76 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 412.62 | 2.42 |
| `1` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 92.31 | 10.83 |
| `1` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 3880.70 | 2.58 |
| `1` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 98.84 | 10.12 |
| `1` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 732.35 | 13.65 |
| `1` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 361.14 | 13.85 |
| `1` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 180.73 | 27.67 |
| `1` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 3513.91 | 2.85 |
| `1` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 354.94 | 14.09 |
| `1` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 365.93 | 13.66 |
| `1` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 4041.36 | 2.47 |
| `1` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 844.30 | 11.84 |
| `1` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 753.06 | 13.28 |
| `1` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 915.08 | 10.93 |
| `1` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 939.56 | 10.64 |
| `1` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 499.55 | 10.01 |
| `1` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 68.03 | 14.70 |
| `1` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 76.53 | 13.07 |
| `1` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 1581.46 | 3.16 |
| `1` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 3743.86 | 2.67 |
| `1` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 1854.99 | 2.69 |
| `1` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 3411.28 | 2.93 |
| `1` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2306.02 | 2.17 |
| `1` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 1471.34 | 3.40 |
| `1` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 3215.04 | 3.11 |
| `1` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 108.32 | 9.23 |
| `1` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 229.49 | 21.79 |
| `1` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 526.98 | 1.90 |
| `1` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 412.10 | 12.13 |
| `1` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 465.02 | 2.15 |
| `1` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 744.42 | 13.43 |
| `1` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 76.85 | 13.01 |
| `1` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 2113.62 | 2.37 |
| `1` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 2549.69 | 1.96 |
| `1` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 444.26 | 2.25 |
| `1` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 3966.76 | 2.52 |
| `1` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 412.63 | 2.42 |
| `1` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 491.11 | 20.36 |
| `1` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 894.69 | 11.18 |
| `1` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 4084.65 | 2.45 |
| `1` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 1582.19 | 3.16 |
| `1` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 116.74 | 8.57 |
| `1` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 65.55 | 15.26 |
| `1` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 60.52 | 16.52 |
| `1` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 1611.07 | 3.10 |
| `1` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 3587.97 | 2.79 |
| `1` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 271.58 | 18.41 |
| `1` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 471.45 | 2.12 |
| `1` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 3671.61 | 2.72 |
| `1` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 430.24 | 11.62 |
| `1` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 430.33 | 2.32 |
| `1` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 1757.00 | 2.85 |
| `1` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 788.34 | 12.69 |
| `1` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 51.45 | 19.44 |
| `1` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 638.84 | 15.65 |
| `1` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 446.80 | 2.24 |
| `1` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 264.67 | 18.89 |
| `1` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 1643.97 | 3.04 |
| `1` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 431.13 | 2.32 |
| `1` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 426.23 | 2.35 |
| `2` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 2162.21 | 2.31 |
| `2` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 3986.38 | 2.51 |
| `2` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 769.43 | 13.00 |
| `2` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 76.73 | 13.03 |
| `2` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 506.16 | 1.98 |
| `2` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 426.14 | 11.73 |
| `2` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 444.46 | 2.25 |
| `2` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 119.56 | 8.36 |
| `2` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 1976.19 | 2.53 |
| `2` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 424.77 | 11.77 |
| `2` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 460.66 | 2.17 |
| `2` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 358.01 | 13.97 |
| `2` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 5235.20 | 1.91 |
| `2` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 466.15 | 2.15 |
| `2` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 979.73 | 10.21 |
| `2` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 862.79 | 11.59 |
| `2` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 2487.94 | 2.01 |
| `2` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 4654.56 | 2.15 |
| `2` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 837.03 | 11.95 |
| `2` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 1782.00 | 2.81 |
| `2` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 117.05 | 8.54 |
| `2` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 63.59 | 15.72 |
| `2` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 377.50 | 13.24 |
| `2` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 410.64 | 12.18 |
| `2` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 78.87 | 12.68 |
| `2` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 891.41 | 11.22 |
| `2` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 458.51 | 10.90 |
| `2` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 104.76 | 9.54 |
| `2` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 64.57 | 15.49 |
| `2` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 769.17 | 13.00 |
| `2` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 4189.24 | 2.39 |
| `2` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 2584.97 | 1.93 |
| `2` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 536.20 | 1.86 |
| `2` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 160.85 | 6.22 |
| `2` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 1057.23 | 9.46 |
| `2` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 5140.92 | 1.95 |
| `2` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 579.11 | 8.63 |
| `2` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 2249.75 | 2.22 |
| `2` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 674.70 | 14.82 |
| `2` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 447.42 | 2.23 |
| `2` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 4154.15 | 2.41 |
| `2` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 438.35 | 11.41 |
| `2` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 4008.98 | 2.49 |
| `2` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 485.32 | 2.06 |
| `2` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2021.84 | 2.47 |
| `2` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 126.12 | 7.93 |
| `2` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 61.56 | 16.24 |
| `2` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 463.41 | 2.16 |
| `2` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 1911.04 | 2.62 |
| `2` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 960.70 | 10.41 |
| `2` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 474.49 | 2.11 |
| `2` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 457.47 | 10.93 |
| `2` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 1801.62 | 2.77 |
| `2` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 3651.88 | 2.74 |
| `2` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 4173.84 | 2.40 |
| `2` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 3886.11 | 2.57 |
| `2` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 697.09 | 14.35 |
| `2` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 450.52 | 2.22 |
| `2` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 1821.14 | 2.75 |
| `2` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 501.89 | 9.96 |
| `3` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 288.94 | 3.46 |
| `3` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 412.42 | 12.12 |
| `3` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 4055.38 | 2.47 |
| `3` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 433.40 | 2.31 |
| `3` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 1939.74 | 2.58 |
| `3` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 616.38 | 16.22 |
| `3` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 740.62 | 13.50 |
| `3` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 271.15 | 18.44 |
| `3` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 4262.50 | 2.35 |
| `3` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2541.11 | 1.97 |
| `3` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 514.69 | 9.71 |
| `3` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 486.45 | 10.28 |
| `3` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 4923.16 | 2.03 |
| `3` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 119.42 | 8.37 |
| `3` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 857.66 | 11.66 |
| `3` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 426.92 | 2.34 |
| `3` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 684.53 | 14.61 |
| `3` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 1809.18 | 2.76 |
| `3` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 4006.93 | 2.50 |
| `3` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 411.36 | 2.43 |
| `3` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 1892.48 | 2.64 |
| `3` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 3852.94 | 2.60 |
| `3` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 1717.38 | 2.91 |
| `3` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 467.40 | 10.70 |
| `3` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 465.61 | 2.15 |
| `3` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 841.48 | 11.88 |
| `3` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 4107.31 | 2.44 |
| `3` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 3532.33 | 2.83 |
| `3` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 417.14 | 2.40 |
| `3` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 104.71 | 9.55 |
| `3` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 734.65 | 13.61 |
| `3` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 4018.20 | 2.49 |
| `3` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 423.57 | 2.36 |
| `3` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 300.09 | 16.66 |
| `3` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 436.74 | 2.29 |
| `3` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 682.55 | 14.65 |
| `3` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 713.64 | 14.01 |
| `3` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 443.19 | 2.26 |
| `3` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 263.15 | 19.00 |
| `3` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 76.60 | 13.05 |
| `3` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 1667.10 | 3.00 |
| `3` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 120.23 | 8.32 |
| `3` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 454.72 | 2.20 |
| `3` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 107.17 | 9.33 |
| `3` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 64.67 | 15.46 |
| `3` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 1815.46 | 2.75 |
| `3` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 440.57 | 11.35 |
| `3` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 72.20 | 13.85 |
| `3` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 70.94 | 14.10 |
| `3` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 1920.40 | 2.60 |
| `3` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 1775.47 | 2.82 |
| `3` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 711.83 | 14.05 |
| `3` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 4318.29 | 2.32 |
| `3` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 395.62 | 2.53 |
| `3` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 5264.62 | 1.90 |
| `3` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 487.85 | 10.25 |
| `3` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 93.25 | 10.72 |
| `3` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 876.18 | 11.41 |
| `3` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 2496.02 | 2.00 |
| `3` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 488.03 | 10.24 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen docs/benchmarks/m04-publication/runs/api-20261220T053444Z-376a5e6-780e0d --strict`
