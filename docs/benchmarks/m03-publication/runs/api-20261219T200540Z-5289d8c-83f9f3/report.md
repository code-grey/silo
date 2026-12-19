# Silo API Benchmark Report (Publication Harness)

- **Run ID:** `api-20261219T200540Z-5289d8c-83f9f3`
- **Methodology Validation:** **`PASS`**
- **Timestamp (UTC):** `2026-12-19T20:05:40Z`
- **Harness Git Revision:** `5289d8c07c94a2f24d3fb7330e267be62f11a607` (dirty: `False`)
- **Embedded Binary Revision:** `5289d8c07c94a2f24d3fb7330e267be62f11a607` (vcs.modified: `False`)
- **Binary SHA-256:** `b564c1a14cc09282db9ecab8db7d9d7b5168dcd13cf5f5fcaf61546431ae45df` (`9707680` bytes, `static`)
- **Compiler:** `go1.27.4` | **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=5289d8c07c94a2f24d3fb7330e267be62f11a607, vcs.time=2026-12-19T19:44:30Z, vcs.modified=false`
- **Host:** `6.8.0-155-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73` GiB RAM
- **Mode:** strict=`True`, sessions=`3`, seeds=`[20261219, 20262228, 20263237]`, warmups=`5`, runs/session=`100`
- **Limits:** `64` MiB (`67108864` B), `50` PIDs, `1.0` CPU (`100000 100000`), network=`isolated`

## 1. Methodology Validation (PASS / FAIL)

| Check | Status | Detail |
| :--- | :--- | :--- |
| `clean_committed_build` | **PASS** | harness_dirty=False, embedded_vcs_modified=False |
| `binary_hash_verified` | **PASS** | matches expected SHA-256 |
| `alpine_identity_parity` | **PASS** | release, busybox, and musl loader match |
| `effective_limits_verified` | **PASS** | podman=True, silo=True |
| `warmups_all_passed` | **PASS** | warmup_attempts=60, warmup_failures=0 |
| `equal_principal_sample_counts` | **PASS** | counts_per_session_workload=[100] |
| `no_invalid_attempt_status` | **PASS** | invalid_statuses=0 |
| `memory_overlap_integrity` | **PASS** | memory_samples=180, invalid_overlap=0 |
| `zero_leftovers_after_recovery` | **PASS** | after_recovery_leftovers=0, cleanup_errors=0 |

## 2. Engines, Pinned Image Identity & Effective Limits

- **`podman`**: version=`podman version 4.9.3`, transport=`unix:///tmp/silo-api-pub-xdgzvckz/podman.sock`, storage=`overlay`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, transport=`tcp://127.0.0.1:18089`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `podman` | `67108864` | `50` | `100000 100000` | `True` | `True` |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 398.985 | 459.937 | 454.832 | 516.208 | null (n<1000) | 550.457 | 33.141 |
| `session` | `1` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 54.453 | 101.520 | 97.333 | 157.447 | null (n<1000) | 253.845 | 33.133 |
| `session` | `1` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 55.518 | 101.451 | 101.838 | 147.612 | null (n<1000) | 173.169 | 29.056 |
| `session` | `1` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 572.785 | 699.860 | 687.014 | 827.027 | null (n<1000) | 956.587 | 72.536 |
| `session` | `2` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 407.883 | 471.675 | 465.749 | 534.329 | null (n<1000) | 688.763 | 42.915 |
| `session` | `2` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 60.881 | 102.493 | 98.780 | 147.086 | null (n<1000) | 248.104 | 31.448 |
| `session` | `2` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 60.398 | 103.083 | 102.350 | 147.014 | null (n<1000) | 175.807 | 27.532 |
| `session` | `2` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 580.629 | 698.095 | 679.357 | 842.481 | null (n<1000) | 1048.625 | 81.705 |
| `session` | `3` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 398.376 | 464.006 | 462.259 | 529.904 | null (n<1000) | 560.638 | 35.700 |
| `session` | `3` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 59.293 | 99.828 | 94.184 | 147.318 | null (n<1000) | 163.415 | 26.953 |
| `session` | `3` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 55.000 | 103.022 | 101.918 | 143.608 | null (n<1000) | 254.165 | 30.490 |
| `session` | `3` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 579.112 | 684.108 | 666.926 | 848.510 | null (n<1000) | 1006.286 | 78.496 |
| `aggregate` | `all` | `api_command_parity` | `podman_api_cmd_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 398.376 | 465.206 | 461.714 | 527.358 | null (n<1000) | 688.763 | 37.672 |
| `aggregate` | `all` | `api_command_parity` | `silo_api_cmd_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 54.453 | 101.280 | 97.394 | 147.919 | null (n<1000) | 253.845 | 30.540 |
| `aggregate` | `all` | `api_silo_code_mode` | `silo_api_code_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 55.000 | 102.519 | 102.037 | 146.962 | null (n<1000) | 254.165 | 28.963 |
| `aggregate` | `all` | `cli_detached_ref` | `podman_detach_cli_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 572.785 | 694.021 | 676.930 | 844.135 | null (n<1000) | 1048.625 | 77.733 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 5 | `silo_serve` | 6 | `true` | 76.40 | 27.44 | 2296.0 | 6.57 | verified |
| `1` | 1 | `podman_service` | 6 | `true` | 62.25 | 53.44 | 224.0 | -7.15 | verified |
| `1` | 5 | `podman_service` | 1 | `true` | 88.99 | 57.57 | 1088.0 | 19.83 | verified |
| `1` | 1 | `podman_service` | 8 | `true` | 62.80 | 53.92 | 220.0 | 6.43 | verified |
| `1` | 5 | `podman_service` | 4 | `true` | 89.74 | 58.25 | 1108.0 | -4.98 | verified |
| `1` | 10 | `silo_serve` | 2 | `true` | 125.68 | 34.64 | 1040.0 | 25.49 | verified |
| `1` | 5 | `silo_serve` | 10 | `true` | 67.51 | 25.10 | 600.0 | 4.19 | verified |
| `1` | 5 | `podman_service` | 9 | `true` | 90.44 | 59.21 | 1100.0 | -0.39 | verified |
| `1` | 1 | `podman_service` | 10 | `true` | 64.76 | 55.93 | 216.0 | 11.49 | verified |
| `1` | 1 | `podman_service` | 1 | `true` | 64.71 | 55.93 | 220.0 | 9.87 | verified |
| `1` | 5 | `silo_serve` | 4 | `true` | 74.07 | 26.97 | 516.0 | 10.86 | verified |
| `1` | 10 | `podman_service` | 8 | `true` | 124.55 | 64.69 | 2216.0 | 35.66 | verified |
| `1` | 1 | `podman_service` | 5 | `true` | 65.72 | 56.91 | 248.0 | 6.52 | verified |
| `1` | 1 | `silo_serve` | 10 | `true` | 24.41 | 17.53 | 180.0 | 2.18 | verified |
| `1` | 5 | `silo_serve` | 7 | `true` | 61.53 | 24.62 | 904.0 | 2.79 | verified |
| `1` | 10 | `silo_serve` | 7 | `true` | 121.80 | 35.69 | 1084.0 | 17.53 | verified |
| `1` | 5 | `podman_service` | 8 | `true` | 91.75 | 60.75 | 1108.0 | 5.30 | verified |
| `1` | 10 | `podman_service` | 4 | `true` | 125.71 | 65.63 | 2216.0 | 42.04 | verified |
| `1` | 1 | `podman_service` | 2 | `true` | 67.53 | 58.70 | 428.0 | 0.82 | verified |
| `1` | 5 | `podman_service` | 2 | `true` | 93.11 | 61.97 | 1104.0 | 12.35 | verified |
| `1` | 10 | `silo_serve` | 10 | `true` | 128.16 | 36.71 | 1148.0 | 15.62 | verified |
| `1` | 5 | `podman_service` | 3 | `true` | 93.41 | 62.17 | 1116.0 | 3.50 | verified |
| `1` | 1 | `podman_service` | 4 | `true` | 67.45 | 58.66 | 220.0 | 1.14 | verified |
| `1` | 10 | `silo_serve` | 8 | `true` | 109.70 | 33.13 | 1724.0 | 19.92 | verified |
| `1` | 5 | `silo_serve` | 3 | `true` | 62.77 | 24.81 | 780.0 | 4.64 | verified |
| `1` | 1 | `silo_serve` | 5 | `true` | 25.02 | 18.14 | 140.0 | -0.18 | verified |
| `1` | 10 | `silo_serve` | 3 | `true` | 121.86 | 35.49 | 1588.0 | 16.99 | verified |
| `1` | 1 | `silo_serve` | 2 | `true` | 24.75 | 17.87 | 476.0 | 2.32 | verified |
| `1` | 5 | `podman_service` | 7 | `true` | 92.78 | 61.32 | 1092.0 | 12.57 | verified |
| `1` | 1 | `silo_serve` | 3 | `true` | 24.84 | 17.97 | 180.0 | 3.94 | verified |
| `1` | 10 | `podman_service` | 7 | `true` | 125.76 | 66.06 | 2212.0 | 24.08 | verified |
| `1` | 5 | `silo_serve` | 9 | `true` | 86.07 | 28.72 | 180.0 | 12.73 | verified |
| `1` | 1 | `silo_serve` | 4 | `true` | 25.08 | 18.21 | 176.0 | 2.25 | verified |
| `1` | 10 | `silo_serve` | 6 | `true` | 127.51 | 36.87 | 1248.0 | 13.51 | verified |
| `1` | 5 | `silo_serve` | 2 | `true` | 85.62 | 29.66 | 376.0 | 10.96 | verified |
| `1` | 10 | `podman_service` | 10 | `true` | 126.50 | 66.85 | 2220.0 | 19.35 | verified |
| `1` | 1 | `podman_service` | 9 | `true` | 68.12 | 59.27 | 220.0 | -5.07 | verified |
| `1` | 10 | `podman_service` | 9 | `true` | 127.11 | 67.01 | 2216.0 | 29.02 | verified |
| `1` | 1 | `podman_service` | 7 | `true` | 68.21 | 59.47 | 424.0 | 17.74 | verified |
| `1` | 10 | `podman_service` | 5 | `true` | 127.11 | 67.43 | 2220.0 | 30.05 | verified |
| `1` | 10 | `silo_serve` | 9 | `true` | 122.48 | 36.43 | 2088.0 | 12.96 | verified |
| `1` | 5 | `silo_serve` | 1 | `true` | 73.08 | 27.07 | 1348.0 | 1.08 | verified |
| `1` | 10 | `silo_serve` | 4 | `true` | 121.19 | 35.11 | 1080.0 | 17.47 | verified |
| `1` | 10 | `podman_service` | 1 | `true` | 127.43 | 67.97 | 2204.0 | 30.74 | verified |
| `1` | 10 | `silo_serve` | 5 | `true` | 109.21 | 32.42 | 1832.0 | 8.60 | verified |
| `1` | 5 | `silo_serve` | 8 | `true` | 73.63 | 27.28 | 1220.0 | 3.83 | verified |
| `1` | 5 | `silo_serve` | 5 | `true` | 86.44 | 28.90 | 596.0 | 7.62 | verified |
| `1` | 1 | `silo_serve` | 6 | `true` | 24.77 | 17.89 | 172.0 | -0.06 | verified |
| `1` | 10 | `silo_serve` | 1 | `true` | 109.11 | 32.52 | 2116.0 | 15.92 | verified |
| `1` | 10 | `podman_service` | 2 | `true` | 127.19 | 67.28 | 2240.0 | 13.13 | verified |
| `1` | 1 | `silo_serve` | 8 | `true` | 24.96 | 18.08 | 140.0 | 4.21 | verified |
| `1` | 1 | `podman_service` | 3 | `true` | 69.00 | 60.15 | 224.0 | 2.77 | verified |
| `1` | 10 | `podman_service` | 3 | `true` | 128.25 | 68.33 | 2224.0 | 32.84 | verified |
| `1` | 1 | `silo_serve` | 7 | `true` | 24.49 | 17.61 | 128.0 | 0.41 | verified |
| `1` | 1 | `silo_serve` | 1 | `true` | 24.45 | 17.57 | 128.0 | 0.25 | verified |
| `1` | 5 | `podman_service` | 6 | `true` | 95.57 | 64.31 | 1112.0 | -3.61 | verified |
| `1` | 5 | `podman_service` | 5 | `true` | 95.05 | 63.95 | 1096.0 | 12.36 | verified |
| `1` | 10 | `podman_service` | 6 | `true` | 128.20 | 68.73 | 2216.0 | 23.23 | verified |
| `1` | 1 | `silo_serve` | 9 | `true` | 24.38 | 17.51 | 176.0 | 1.00 | verified |
| `1` | 5 | `podman_service` | 10 | `true` | 95.13 | 64.01 | 1100.0 | -21.83 | verified |
| `2` | 5 | `silo_serve` | 9 | `true` | 67.89 | 25.60 | 1552.0 | 10.98 | verified |
| `2` | 10 | `silo_serve` | 4 | `true` | 110.69 | 34.02 | 1904.0 | 13.09 | verified |
| `2` | 1 | `silo_serve` | 1 | `true` | 31.89 | 19.20 | 256.0 | -0.34 | verified |
| `2` | 1 | `silo_serve` | 4 | `true` | 31.73 | 19.05 | 0.0 | 1.23 | verified |
| `2` | 1 | `podman_service` | 3 | `true` | 69.39 | 60.51 | 228.0 | -1.86 | verified |
| `2` | 10 | `podman_service` | 10 | `true` | 129.38 | 69.39 | 2236.0 | 11.76 | verified |
| `2` | 5 | `podman_service` | 6 | `true` | 96.93 | 65.54 | 1124.0 | 15.30 | verified |
| `2` | 10 | `silo_serve` | 6 | `true` | 129.61 | 37.73 | 1060.0 | 15.11 | verified |
| `2` | 10 | `podman_service` | 4 | `true` | 129.86 | 69.57 | 2224.0 | 6.93 | verified |
| `2` | 5 | `podman_service` | 3 | `true` | 96.44 | 65.44 | 1116.0 | 6.13 | verified |
| `2` | 10 | `podman_service` | 1 | `true` | 128.91 | 69.43 | 2200.0 | 16.69 | verified |
| `2` | 5 | `silo_serve` | 10 | `true` | 63.18 | 25.33 | 860.0 | 8.11 | verified |
| `2` | 10 | `podman_service` | 2 | `true` | 129.29 | 69.88 | 2196.0 | 40.56 | verified |
| `2` | 5 | `podman_service` | 1 | `true` | 96.08 | 64.70 | 1096.0 | 8.63 | verified |
| `2` | 1 | `podman_service` | 8 | `true` | 69.97 | 61.14 | 216.0 | 8.87 | verified |
| `2` | 1 | `silo_serve` | 5 | `true` | 25.41 | 18.54 | 180.0 | 0.48 | verified |
| `2` | 5 | `podman_service` | 10 | `true` | 96.58 | 65.25 | 1092.0 | 13.49 | verified |
| `2` | 5 | `podman_service` | 5 | `true` | 96.30 | 65.00 | 1112.0 | 18.53 | verified |
| `2` | 10 | `silo_serve` | 5 | `true` | 110.72 | 34.11 | 1520.0 | 23.35 | verified |
| `2` | 10 | `silo_serve` | 9 | `true` | 111.00 | 34.24 | 1868.0 | 2.87 | verified |
| `2` | 5 | `silo_serve` | 5 | `true` | 69.34 | 27.16 | 2152.0 | 6.38 | verified |
| `2` | 5 | `podman_service` | 2 | `true` | 95.63 | 64.41 | 1104.0 | 8.56 | verified |
| `2` | 5 | `silo_serve` | 3 | `true` | 69.35 | 26.47 | 932.0 | 8.89 | verified |
| `2` | 1 | `silo_serve` | 9 | `true` | 24.92 | 18.04 | 184.0 | 1.05 | verified |
| `2` | 10 | `silo_serve` | 10 | `true` | 122.71 | 36.80 | 3152.0 | 11.04 | verified |
| `2` | 1 | `silo_serve` | 7 | `true` | 25.06 | 18.18 | 180.0 | 0.39 | verified |
| `2` | 10 | `podman_service` | 5 | `true` | 128.95 | 69.33 | 2236.0 | 49.87 | verified |
| `2` | 1 | `podman_service` | 6 | `true` | 70.59 | 61.79 | 312.0 | 8.50 | verified |
| `2` | 5 | `silo_serve` | 4 | `true` | 69.46 | 26.90 | 768.0 | 9.17 | verified |
| `2` | 10 | `silo_serve` | 1 | `true` | 130.54 | 38.58 | 2064.0 | 9.92 | verified |
| `2` | 10 | `silo_serve` | 7 | `true` | 129.32 | 38.39 | 1464.0 | 18.38 | verified |
| `2` | 1 | `silo_serve` | 3 | `true` | 25.56 | 18.69 | 144.0 | -1.69 | verified |
| `2` | 10 | `silo_serve` | 3 | `true` | 110.67 | 34.10 | 1704.0 | 22.07 | verified |
| `2` | 10 | `podman_service` | 3 | `true` | 129.48 | 69.76 | 2208.0 | 15.79 | verified |
| `2` | 1 | `silo_serve` | 10 | `true` | 25.22 | 18.34 | 180.0 | 0.01 | verified |
| `2` | 1 | `podman_service` | 1 | `true` | 71.00 | 62.25 | 220.0 | 8.50 | verified |
| `2` | 10 | `podman_service` | 6 | `true` | 129.08 | 69.76 | 2208.0 | 39.83 | verified |
| `2` | 5 | `podman_service` | 9 | `true` | 97.18 | 65.99 | 1116.0 | 6.00 | verified |
| `2` | 5 | `silo_serve` | 8 | `true` | 85.75 | 28.73 | 456.0 | 2.59 | verified |
| `2` | 1 | `podman_service` | 4 | `true` | 71.17 | 62.36 | 224.0 | -4.71 | verified |
| `2` | 5 | `silo_serve` | 2 | `true` | 63.77 | 25.56 | 928.0 | 4.89 | verified |
| `2` | 10 | `podman_service` | 8 | `true` | 128.67 | 69.18 | 2204.0 | 17.19 | verified |
| `2` | 5 | `silo_serve` | 1 | `true` | 75.34 | 27.99 | 792.0 | 4.39 | verified |
| `2` | 5 | `silo_serve` | 7 | `true` | 81.08 | 28.47 | 544.0 | 3.33 | verified |
| `2` | 5 | `silo_serve` | 6 | `true` | 80.02 | 27.94 | 260.0 | 6.48 | verified |
| `2` | 1 | `silo_serve` | 2 | `true` | 24.32 | 17.45 | 132.0 | 0.74 | verified |
| `2` | 1 | `silo_serve` | 6 | `true` | 24.59 | 17.71 | 128.0 | 0.22 | verified |
| `2` | 5 | `podman_service` | 7 | `true` | 96.71 | 65.42 | 1116.0 | 4.91 | verified |
| `2` | 1 | `podman_service` | 10 | `true` | 70.40 | 61.57 | 228.0 | 3.23 | verified |
| `2` | 5 | `podman_service` | 8 | `true` | 96.29 | 65.10 | 1116.0 | 0.96 | verified |
| `2` | 1 | `podman_service` | 2 | `true` | 70.29 | 61.45 | 216.0 | -9.29 | verified |
| `2` | 1 | `podman_service` | 5 | `true` | 69.62 | 60.82 | 216.0 | 0.09 | verified |
| `2` | 1 | `podman_service` | 7 | `true` | 69.80 | 60.93 | 256.0 | 8.41 | verified |
| `2` | 10 | `podman_service` | 7 | `true` | 129.83 | 70.09 | 2252.0 | 52.21 | verified |
| `2` | 10 | `silo_serve` | 2 | `true` | 127.23 | 36.46 | 940.0 | 21.85 | verified |
| `2` | 1 | `silo_serve` | 8 | `true` | 24.85 | 17.98 | 356.0 | 1.11 | verified |
| `2` | 5 | `podman_service` | 4 | `true` | 96.86 | 65.44 | 1108.0 | 7.23 | verified |
| `2` | 1 | `podman_service` | 9 | `true` | 70.57 | 61.78 | 268.0 | 2.30 | verified |
| `2` | 10 | `silo_serve` | 8 | `true` | 109.13 | 32.73 | 1416.0 | 20.69 | verified |
| `2` | 10 | `podman_service` | 9 | `true` | 129.20 | 69.29 | 2224.0 | 24.34 | verified |
| `3` | 10 | `podman_service` | 4 | `true` | 130.77 | 70.93 | 2220.0 | 24.36 | verified |
| `3` | 10 | `podman_service` | 7 | `true` | 130.82 | 71.24 | 2236.0 | 17.44 | verified |
| `3` | 10 | `silo_serve` | 6 | `true` | 111.72 | 35.02 | 1760.0 | 23.86 | verified |
| `3` | 1 | `silo_serve` | 6 | `true` | 25.18 | 18.30 | 220.0 | -0.19 | verified |
| `3` | 5 | `podman_service` | 6 | `true` | 97.73 | 66.38 | 1100.0 | 4.24 | verified |
| `3` | 1 | `podman_service` | 3 | `true` | 71.54 | 62.63 | 276.0 | 8.61 | verified |
| `3` | 5 | `silo_serve` | 2 | `true` | 81.21 | 28.61 | 932.0 | 5.16 | verified |
| `3` | 10 | `silo_serve` | 4 | `true` | 128.56 | 37.60 | 2212.0 | 23.87 | verified |
| `3` | 1 | `silo_serve` | 5 | `true` | 24.92 | 18.17 | 344.0 | 0.04 | verified |
| `3` | 5 | `silo_serve` | 3 | `true` | 80.56 | 28.08 | 1056.0 | 8.61 | verified |
| `3` | 5 | `podman_service` | 4 | `true` | 97.43 | 66.02 | 1092.0 | 9.90 | verified |
| `3` | 1 | `silo_serve` | 10 | `true` | 25.41 | 18.54 | 196.0 | 2.00 | verified |
| `3` | 1 | `podman_service` | 7 | `true` | 71.19 | 62.40 | 232.0 | 4.81 | verified |
| `3` | 10 | `podman_service` | 9 | `true` | 130.33 | 70.76 | 2224.0 | 55.78 | verified |
| `3` | 1 | `silo_serve` | 9 | `true` | 25.41 | 18.54 | 184.0 | 3.98 | verified |
| `3` | 5 | `podman_service` | 9 | `true` | 97.33 | 66.13 | 1104.0 | 9.35 | verified |
| `3` | 5 | `silo_serve` | 6 | `true` | 76.54 | 27.46 | 760.0 | 8.98 | verified |
| `3` | 1 | `podman_service` | 2 | `true` | 71.23 | 62.43 | 220.0 | -5.10 | verified |
| `3` | 5 | `podman_service` | 1 | `true` | 97.07 | 66.05 | 1108.0 | 21.29 | verified |
| `3` | 10 | `silo_serve` | 5 | `true` | 122.63 | 36.45 | 2648.0 | 22.23 | verified |
| `3` | 10 | `silo_serve` | 10 | `true` | 110.32 | 33.70 | 1456.0 | 14.37 | verified |
| `3` | 10 | `podman_service` | 8 | `true` | 130.09 | 70.56 | 2212.0 | 31.41 | verified |
| `3` | 1 | `podman_service` | 10 | `true` | 72.04 | 63.21 | 224.0 | -5.16 | verified |
| `3` | 1 | `podman_service` | 9 | `true` | 72.32 | 63.50 | 224.0 | 1.96 | verified |
| `3` | 1 | `silo_serve` | 4 | `true` | 25.60 | 18.73 | 132.0 | 0.71 | verified |
| `3` | 5 | `podman_service` | 3 | `true` | 97.76 | 66.49 | 1088.0 | -10.16 | verified |
| `3` | 10 | `silo_serve` | 7 | `true` | 122.77 | 36.62 | 1560.0 | 20.23 | verified |
| `3` | 10 | `silo_serve` | 3 | `true` | 118.25 | 36.85 | 1548.0 | 17.48 | verified |
| `3` | 5 | `silo_serve` | 9 | `true` | 62.88 | 25.20 | 760.0 | 8.84 | verified |
| `3` | 5 | `silo_serve` | 10 | `true` | 81.30 | 28.91 | 2256.0 | 4.01 | verified |
| `3` | 10 | `silo_serve` | 1 | `true` | 122.08 | 37.66 | 2168.0 | 19.17 | verified |
| `3` | 1 | `silo_serve` | 1 | `true` | 25.16 | 18.23 | 224.0 | -1.59 | verified |
| `3` | 10 | `podman_service` | 6 | `true` | 130.46 | 70.41 | 2188.0 | 24.80 | verified |
| `3` | 1 | `podman_service` | 1 | `true` | 71.34 | 62.55 | 232.0 | 3.86 | verified |
| `3` | 5 | `podman_service` | 10 | `true` | 97.43 | 66.21 | 1116.0 | -1.19 | verified |
| `3` | 10 | `podman_service` | 10 | `true` | 130.24 | 70.62 | 2208.0 | 36.16 | verified |
| `3` | 5 | `silo_serve` | 5 | `true` | 62.91 | 24.95 | 924.0 | 7.70 | verified |
| `3` | 5 | `podman_service` | 2 | `true` | 97.78 | 66.56 | 1100.0 | -14.68 | verified |
| `3` | 5 | `silo_serve` | 4 | `true` | 69.30 | 27.38 | 752.0 | 18.09 | verified |
| `3` | 1 | `podman_service` | 5 | `true` | 71.53 | 62.71 | 228.0 | 0.34 | verified |
| `3` | 5 | `silo_serve` | 1 | `true` | 80.20 | 28.07 | 492.0 | 15.58 | verified |
| `3` | 10 | `podman_service` | 1 | `true` | 131.41 | 71.31 | 2208.0 | 27.39 | verified |
| `3` | 1 | `podman_service` | 6 | `true` | 72.42 | 63.53 | 224.0 | -2.40 | verified |
| `3` | 10 | `silo_serve` | 2 | `true` | 128.20 | 37.61 | 1872.0 | 20.31 | verified |
| `3` | 5 | `podman_service` | 7 | `true` | 97.10 | 65.66 | 1100.0 | -5.47 | verified |
| `3` | 10 | `silo_serve` | 9 | `true` | 128.90 | 38.15 | 1592.0 | 14.64 | verified |
| `3` | 1 | `silo_serve` | 8 | `true` | 25.44 | 18.56 | 128.0 | -2.76 | verified |
| `3` | 5 | `podman_service` | 5 | `true` | 96.98 | 65.80 | 1116.0 | -4.55 | verified |
| `3` | 1 | `podman_service` | 8 | `true` | 70.68 | 61.82 | 400.0 | 0.86 | verified |
| `3` | 5 | `podman_service` | 8 | `true` | 96.96 | 65.78 | 1096.0 | 7.14 | verified |
| `3` | 5 | `silo_serve` | 8 | `true` | 71.41 | 27.34 | 1900.0 | 10.61 | verified |
| `3` | 1 | `silo_serve` | 3 | `true` | 25.17 | 18.29 | 144.0 | 2.43 | verified |
| `3` | 5 | `silo_serve` | 7 | `true` | 69.20 | 26.35 | 924.0 | 8.34 | verified |
| `3` | 1 | `podman_service` | 4 | `true` | 70.96 | 62.13 | 228.0 | 2.93 | verified |
| `3` | 10 | `podman_service` | 2 | `true` | 129.35 | 69.80 | 2196.0 | 20.64 | verified |
| `3` | 10 | `silo_serve` | 8 | `true` | 111.34 | 34.52 | 1668.0 | 24.16 | verified |
| `3` | 10 | `podman_service` | 3 | `true` | 130.29 | 70.66 | 2216.0 | 11.77 | verified |
| `3` | 1 | `silo_serve` | 7 | `true` | 31.97 | 20.24 | 0.0 | 1.23 | verified |
| `3` | 10 | `podman_service` | 5 | `true` | 130.54 | 70.79 | 2224.0 | 23.93 | verified |
| `3` | 1 | `silo_serve` | 2 | `true` | 25.14 | 18.27 | 172.0 | -1.27 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 429.69 | 2.33 |
| `1` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 115.17 | 8.68 |
| `1` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 4778.17 | 2.09 |
| `1` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 120.35 | 8.31 |
| `1` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 584.48 | 17.11 |
| `1` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 522.61 | 9.57 |
| `1` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 455.12 | 10.99 |
| `1` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 6184.44 | 1.62 |
| `1` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 573.01 | 8.73 |
| `1` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 416.07 | 12.02 |
| `1` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 4799.94 | 2.08 |
| `1` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 519.26 | 19.26 |
| `1` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 601.19 | 16.63 |
| `1` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 624.47 | 16.01 |
| `1` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 939.91 | 10.64 |
| `1` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 788.10 | 6.34 |
| `1` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 92.87 | 10.77 |
| `1` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 101.42 | 9.86 |
| `1` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 2584.40 | 1.94 |
| `1` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 5648.65 | 1.77 |
| `1` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 2432.44 | 2.06 |
| `1` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 5269.16 | 1.90 |
| `1` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2159.18 | 2.32 |
| `1` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 2016.06 | 2.48 |
| `1` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 4319.55 | 2.31 |
| `1` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 119.63 | 8.36 |
| `1` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 445.40 | 11.23 |
| `1` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 435.93 | 2.29 |
| `1` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 355.31 | 14.07 |
| `1` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 470.49 | 2.12 |
| `1` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 722.40 | 13.84 |
| `1` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 64.62 | 15.48 |
| `1` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 1988.34 | 2.52 |
| `1` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 1910.94 | 2.62 |
| `1` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 442.20 | 2.26 |
| `1` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 4088.41 | 2.45 |
| `1` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 536.06 | 1.86 |
| `1` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 653.82 | 15.29 |
| `1` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 777.75 | 12.86 |
| `1` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 5072.83 | 1.97 |
| `1` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 2047.96 | 2.44 |
| `1` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 102.83 | 9.72 |
| `1` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 73.58 | 13.59 |
| `1` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 57.97 | 17.25 |
| `1` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 1747.33 | 2.86 |
| `1` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 4049.62 | 2.47 |
| `1` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 339.04 | 14.75 |
| `1` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 441.57 | 2.27 |
| `1` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 4957.43 | 2.02 |
| `1` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 414.86 | 12.05 |
| `1` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 490.98 | 2.04 |
| `1` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 1769.65 | 2.83 |
| `1` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 752.04 | 13.30 |
| `1` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 93.72 | 10.67 |
| `1` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 706.24 | 14.16 |
| `1` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 510.41 | 1.96 |
| `1` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 428.86 | 11.66 |
| `1` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 1921.59 | 2.60 |
| `1` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 444.85 | 2.25 |
| `1` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 506.97 | 1.97 |
| `2` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 2514.37 | 1.99 |
| `2` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 4429.04 | 2.26 |
| `2` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 672.36 | 14.87 |
| `2` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 65.16 | 15.35 |
| `2` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 499.63 | 2.00 |
| `2` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 348.15 | 14.36 |
| `2` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 472.87 | 2.12 |
| `2` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 107.95 | 9.26 |
| `2` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 2089.07 | 2.39 |
| `2` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 585.92 | 8.53 |
| `2` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 471.32 | 2.12 |
| `2` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 400.45 | 12.49 |
| `2` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 3864.79 | 2.59 |
| `2` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 446.40 | 2.24 |
| `2` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 588.94 | 16.98 |
| `2` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 663.61 | 15.07 |
| `2` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 2212.52 | 2.26 |
| `2` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 3854.39 | 2.59 |
| `2` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 763.25 | 13.10 |
| `2` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 1925.67 | 2.60 |
| `2` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 121.02 | 8.26 |
| `2` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 83.19 | 12.02 |
| `2` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 299.28 | 16.71 |
| `2` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 403.08 | 12.40 |
| `2` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 70.78 | 14.13 |
| `2` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 538.18 | 18.58 |
| `2` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 383.36 | 13.04 |
| `2` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 90.18 | 11.09 |
| `2` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 89.90 | 11.12 |
| `2` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 575.15 | 17.39 |
| `2` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 4078.91 | 2.45 |
| `2` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 1829.52 | 2.73 |
| `2` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 443.69 | 2.25 |
| `2` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 120.30 | 8.31 |
| `2` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 716.24 | 13.96 |
| `2` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 4690.13 | 2.13 |
| `2` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 455.90 | 10.97 |
| `2` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 2157.30 | 2.32 |
| `2` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 757.21 | 13.21 |
| `2` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 440.07 | 2.27 |
| `2` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 3467.47 | 2.88 |
| `2` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 397.74 | 12.57 |
| `2` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 3910.44 | 2.56 |
| `2` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 420.84 | 2.38 |
| `2` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2239.96 | 2.23 |
| `2` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 135.13 | 7.40 |
| `2` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 63.11 | 15.85 |
| `2` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 484.95 | 2.06 |
| `2` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 2345.52 | 2.13 |
| `2` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 741.62 | 13.48 |
| `2` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 515.73 | 1.94 |
| `2` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 484.61 | 10.32 |
| `2` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 2803.21 | 1.78 |
| `2` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 5265.12 | 1.90 |
| `2` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 4802.81 | 2.08 |
| `2` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 4557.26 | 2.19 |
| `2` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 673.75 | 14.84 |
| `2` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 493.95 | 2.02 |
| `2` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 2042.64 | 2.45 |
| `2` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 196.57 | 25.44 |
| `3` | 1 | `silo_serve` | 8 | 1 | 1 | 0 | 0 | 67.76 | 14.76 |
| `3` | 5 | `silo_serve` | 2 | 5 | 5 | 0 | 0 | 354.93 | 14.09 |
| `3` | 10 | `podman_service` | 10 | 10 | 10 | 0 | 0 | 4911.94 | 2.04 |
| `3` | 1 | `podman_service` | 3 | 1 | 1 | 0 | 0 | 425.66 | 2.35 |
| `3` | 5 | `podman_service` | 4 | 5 | 5 | 0 | 0 | 2099.96 | 2.38 |
| `3` | 10 | `silo_serve` | 2 | 10 | 10 | 0 | 0 | 623.46 | 16.04 |
| `3` | 10 | `silo_serve` | 1 | 10 | 10 | 0 | 0 | 628.39 | 15.91 |
| `3` | 5 | `silo_serve` | 8 | 5 | 5 | 0 | 0 | 334.25 | 14.96 |
| `3` | 10 | `podman_service` | 4 | 10 | 10 | 0 | 0 | 4191.57 | 2.39 |
| `3` | 5 | `podman_service` | 3 | 5 | 5 | 0 | 0 | 2499.99 | 2.00 |
| `3` | 5 | `silo_serve` | 5 | 5 | 5 | 0 | 0 | 413.25 | 12.10 |
| `3` | 5 | `silo_serve` | 4 | 5 | 5 | 0 | 0 | 373.71 | 13.38 |
| `3` | 10 | `podman_service` | 1 | 10 | 10 | 0 | 0 | 4049.84 | 2.47 |
| `3` | 1 | `silo_serve` | 3 | 1 | 1 | 0 | 0 | 112.14 | 8.92 |
| `3` | 10 | `silo_serve` | 4 | 10 | 10 | 0 | 0 | 715.93 | 13.97 |
| `3` | 1 | `podman_service` | 10 | 1 | 1 | 0 | 0 | 481.09 | 2.08 |
| `3` | 10 | `silo_serve` | 8 | 10 | 10 | 0 | 0 | 621.57 | 16.09 |
| `3` | 5 | `podman_service` | 5 | 5 | 5 | 0 | 0 | 1962.35 | 2.55 |
| `3` | 10 | `podman_service` | 5 | 10 | 10 | 0 | 0 | 4706.08 | 2.12 |
| `3` | 1 | `podman_service` | 2 | 1 | 1 | 0 | 0 | 421.88 | 2.37 |
| `3` | 5 | `podman_service` | 6 | 5 | 5 | 0 | 0 | 2069.25 | 2.42 |
| `3` | 10 | `podman_service` | 8 | 10 | 10 | 0 | 0 | 3974.26 | 2.52 |
| `3` | 5 | `podman_service` | 10 | 5 | 5 | 0 | 0 | 2281.37 | 2.19 |
| `3` | 5 | `silo_serve` | 1 | 5 | 5 | 0 | 0 | 268.04 | 18.65 |
| `3` | 1 | `podman_service` | 6 | 1 | 1 | 0 | 0 | 437.76 | 2.28 |
| `3` | 10 | `silo_serve` | 6 | 10 | 10 | 0 | 0 | 790.86 | 12.64 |
| `3` | 10 | `podman_service` | 7 | 10 | 10 | 0 | 0 | 5117.69 | 1.95 |
| `3` | 10 | `podman_service` | 9 | 10 | 10 | 0 | 0 | 4194.44 | 2.38 |
| `3` | 1 | `podman_service` | 7 | 1 | 1 | 0 | 0 | 454.95 | 2.20 |
| `3` | 1 | `silo_serve` | 2 | 1 | 1 | 0 | 0 | 122.02 | 8.20 |
| `3` | 10 | `silo_serve` | 3 | 10 | 10 | 0 | 0 | 909.79 | 10.99 |
| `3` | 10 | `podman_service` | 3 | 10 | 10 | 0 | 0 | 6079.76 | 1.65 |
| `3` | 1 | `podman_service` | 8 | 1 | 1 | 0 | 0 | 514.94 | 1.94 |
| `3` | 5 | `silo_serve` | 9 | 5 | 5 | 0 | 0 | 552.09 | 9.06 |
| `3` | 1 | `podman_service` | 1 | 1 | 1 | 0 | 0 | 467.96 | 2.14 |
| `3` | 10 | `silo_serve` | 7 | 10 | 10 | 0 | 0 | 735.31 | 13.60 |
| `3` | 10 | `silo_serve` | 5 | 10 | 10 | 0 | 0 | 682.54 | 14.65 |
| `3` | 1 | `podman_service` | 5 | 1 | 1 | 0 | 0 | 467.38 | 2.14 |
| `3` | 5 | `silo_serve` | 7 | 5 | 5 | 0 | 0 | 343.95 | 14.54 |
| `3` | 1 | `silo_serve` | 5 | 1 | 1 | 0 | 0 | 61.78 | 16.19 |
| `3` | 5 | `podman_service` | 2 | 5 | 5 | 0 | 0 | 2244.37 | 2.23 |
| `3` | 1 | `silo_serve` | 10 | 1 | 1 | 0 | 0 | 145.65 | 6.87 |
| `3` | 1 | `podman_service` | 9 | 1 | 1 | 0 | 0 | 456.47 | 2.19 |
| `3` | 1 | `silo_serve` | 4 | 1 | 1 | 0 | 0 | 109.30 | 9.15 |
| `3` | 1 | `silo_serve` | 1 | 1 | 1 | 0 | 0 | 76.18 | 13.13 |
| `3` | 5 | `podman_service` | 9 | 5 | 5 | 0 | 0 | 2431.28 | 2.06 |
| `3` | 5 | `silo_serve` | 10 | 5 | 5 | 0 | 0 | 381.08 | 13.12 |
| `3` | 1 | `silo_serve` | 9 | 1 | 1 | 0 | 0 | 114.09 | 8.77 |
| `3` | 1 | `silo_serve` | 7 | 1 | 1 | 0 | 0 | 71.21 | 14.04 |
| `3` | 5 | `podman_service` | 8 | 5 | 5 | 0 | 0 | 2163.09 | 2.31 |
| `3` | 5 | `podman_service` | 1 | 5 | 5 | 0 | 0 | 2059.87 | 2.43 |
| `3` | 10 | `silo_serve` | 9 | 10 | 10 | 0 | 0 | 787.32 | 12.70 |
| `3` | 10 | `podman_service` | 6 | 10 | 10 | 0 | 0 | 4253.71 | 2.35 |
| `3` | 1 | `podman_service` | 4 | 1 | 1 | 0 | 0 | 484.46 | 2.06 |
| `3` | 10 | `podman_service` | 2 | 10 | 10 | 0 | 0 | 4856.73 | 2.06 |
| `3` | 5 | `silo_serve` | 6 | 5 | 5 | 0 | 0 | 409.55 | 12.21 |
| `3` | 1 | `silo_serve` | 6 | 1 | 1 | 0 | 0 | 83.94 | 11.91 |
| `3` | 10 | `silo_serve` | 10 | 10 | 10 | 0 | 0 | 678.31 | 14.74 |
| `3` | 5 | `podman_service` | 7 | 5 | 5 | 0 | 0 | 1979.70 | 2.53 |
| `3` | 5 | `silo_serve` | 3 | 5 | 5 | 0 | 0 | 384.42 | 13.01 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen docs/benchmarks/m03-publication/runs/api-20261219T200540Z-5289d8c-83f9f3`
