# Silo CLI Benchmark Report (Publication Harness)

- **Run ID:** `cli-20261219T195133Z-5289d8c-83fae9`
- **Methodology Validation:** **`PASS`**
- **Timestamp (UTC):** `2026-12-19T19:51:33Z`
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

- **`podman`**: version=`podman version 4.9.3`, transport=`cli`, storage=`overlay`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`
- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, transport=`cli`, storage=`overlayfs (kernel)`, alpine=`3.21.3`, busybox_sha256=`7da62d35e17190bb032a55c5e0390e0d832cb2f3f7fc5c4e83ae48fff471f2d6`, loader_sha256=`a3f9d4664f494ffd08fec303e9ad8e20561befe4f307343a00638f8e741d51b1`, cache_verified=`True`

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `podman` | `67108864` | `50` | `100000 100000` | `True` | `True` |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)

| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `session` | `1` | `cached_cli` | `host_sh_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1.314 | 1.755 | 1.656 | 2.605 | null (n<1000) | 4.012 | 0.439 |
| `session` | `1` | `cached_cli` | `podman_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 217.559 | 290.690 | 283.508 | 362.794 | null (n<1000) | 430.508 | 40.601 |
| `session` | `1` | `cached_cli` | `silo_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 82.377 | 120.359 | 108.300 | 179.854 | null (n<1000) | 351.655 | 40.471 |
| `session` | `1` | `cached_cli_init` | `silo_alpine_init_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 78.440 | 118.757 | 109.149 | 174.731 | null (n<1000) | 217.865 | 27.802 |
| `session` | `2` | `cached_cli` | `host_sh_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1.237 | 1.680 | 1.605 | 2.282 | null (n<1000) | 3.616 | 0.343 |
| `session` | `2` | `cached_cli` | `podman_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 216.128 | 296.170 | 291.156 | 371.909 | null (n<1000) | 487.277 | 44.757 |
| `session` | `2` | `cached_cli` | `silo_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 100.541 | 145.053 | 129.653 | 216.620 | null (n<1000) | 237.906 | 35.936 |
| `session` | `2` | `cached_cli_init` | `silo_alpine_init_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 104.391 | 149.386 | 137.154 | 214.321 | null (n<1000) | 293.655 | 38.374 |
| `session` | `3` | `cached_cli` | `host_sh_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 1.296 | 1.767 | 1.599 | 2.714 | null (n<1000) | 7.389 | 0.749 |
| `session` | `3` | `cached_cli` | `podman_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 218.004 | 283.338 | 272.509 | 342.106 | null (n<1000) | 534.332 | 46.503 |
| `session` | `3` | `cached_cli` | `silo_alpine_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 104.977 | 154.122 | 131.684 | 231.431 | null (n<1000) | 375.954 | 50.426 |
| `session` | `3` | `cached_cli_init` | `silo_alpine_init_echo` | `total_ms` | 100 | 100 | 0 | 0 | 0 | 0.00% | 0.00% | 110.234 | 155.949 | 137.504 | 232.735 | null (n<1000) | 317.058 | 42.236 |
| `aggregate` | `all` | `cached_cli` | `host_sh_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 1.237 | 1.734 | 1.620 | 2.448 | null (n<1000) | 7.389 | 0.538 |
| `aggregate` | `all` | `cached_cli` | `podman_alpine_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 216.128 | 290.066 | 281.010 | 371.796 | null (n<1000) | 534.332 | 44.191 |
| `aggregate` | `all` | `cached_cli` | `silo_alpine_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 82.377 | 139.844 | 124.639 | 222.162 | null (n<1000) | 375.954 | 44.900 |
| `aggregate` | `all` | `cached_cli_init` | `silo_alpine_init_echo` | `total_ms` | 300 | 300 | 0 | 0 | 0 | 0.00% | 0.00% | 78.440 | 141.364 | 128.814 | 216.292 | null (n<1000) | 317.058 | 39.972 |

## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)

| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |
| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |
| `1` | 5 | `silo` | 6 | `true` | 47.17 | 16.27 | 964.0 | -4.88 | verified |
| `1` | 1 | `podman` | 6 | `true` | 44.79 | 39.73 | 240.0 | 12.36 | verified |
| `1` | 5 | `podman` | 1 | `true` | 223.21 | 80.90 | 1172.0 | 40.78 | verified |
| `1` | 1 | `podman` | 8 | `true` | 44.04 | 38.95 | 224.0 | 4.72 | verified |
| `1` | 5 | `podman` | 4 | `true` | 224.48 | 81.56 | 1152.0 | 37.31 | verified |
| `1` | 10 | `silo` | 2 | `true` | 95.41 | 24.95 | 2052.0 | 16.53 | verified |
| `1` | 5 | `silo` | 10 | `true` | 47.41 | 16.27 | 1124.0 | 6.09 | verified |
| `1` | 5 | `podman` | 9 | `true` | 223.59 | 81.43 | 1168.0 | 29.44 | verified |
| `1` | 1 | `podman` | 10 | `true` | 44.18 | 39.23 | 424.0 | -1.15 | verified |
| `1` | 1 | `podman` | 1 | `true` | 44.50 | 39.45 | 228.0 | 11.96 | verified |
| `1` | 5 | `silo` | 4 | `true` | 47.60 | 16.53 | 1316.0 | -6.27 | verified |
| `1` | 10 | `podman` | 8 | `true` | 449.45 | 133.86 | 2348.0 | 130.20 | verified |
| `1` | 1 | `podman` | 5 | `true` | 43.88 | 38.82 | 232.0 | -0.39 | verified |
| `1` | 1 | `silo` | 10 | `true` | 9.36 | 9.36 | 464.0 | 0.53 | verified |
| `1` | 5 | `silo` | 7 | `true` | 48.22 | 16.90 | 1164.0 | 3.57 | verified |
| `1` | 10 | `silo` | 7 | `true` | 94.75 | 24.54 | 2028.0 | 10.86 | verified |
| `1` | 5 | `podman` | 8 | `true` | 223.71 | 81.57 | 1172.0 | 66.62 | verified |
| `1` | 10 | `podman` | 4 | `true` | 448.68 | 133.52 | 2296.0 | 118.78 | verified |
| `1` | 1 | `podman` | 2 | `true` | 44.34 | 39.29 | 224.0 | -2.02 | verified |
| `1` | 5 | `podman` | 2 | `true` | 224.64 | 82.42 | 1164.0 | 44.03 | verified |
| `1` | 10 | `silo` | 10 | `true` | 95.00 | 24.68 | 1524.0 | 0.32 | verified |
| `1` | 5 | `podman` | 3 | `true` | 222.91 | 81.88 | 1164.0 | 39.80 | verified |
| `1` | 1 | `podman` | 4 | `true` | 44.57 | 39.53 | 232.0 | 14.17 | verified |
| `1` | 10 | `silo` | 8 | `true` | 93.95 | 23.80 | 1872.0 | -17.18 | verified |
| `1` | 5 | `silo` | 3 | `true` | 47.17 | 16.11 | 1308.0 | 7.50 | verified |
| `1` | 1 | `silo` | 5 | `true` | 9.30 | 9.30 | 1196.0 | -10.31 | verified |
| `1` | 10 | `silo` | 3 | `true` | 95.38 | 25.33 | 2288.0 | 9.39 | verified |
| `1` | 1 | `silo` | 2 | `true` | 9.35 | 9.34 | 276.0 | -0.72 | verified |
| `1` | 5 | `podman` | 7 | `true` | 224.29 | 82.42 | 1148.0 | 37.54 | verified |
| `1` | 1 | `silo` | 3 | `true` | 9.43 | 9.42 | 412.0 | 0.44 | verified |
| `1` | 10 | `podman` | 7 | `true` | 448.04 | 132.49 | 2344.0 | 132.17 | verified |
| `1` | 5 | `silo` | 9 | `true` | 47.54 | 16.33 | 1132.0 | 0.68 | verified |
| `1` | 1 | `silo` | 4 | `true` | 9.33 | 9.32 | 444.0 | 1.57 | verified |
| `1` | 10 | `silo` | 6 | `true` | 95.34 | 25.07 | 2272.0 | 9.38 | verified |
| `1` | 5 | `silo` | 2 | `true` | 47.14 | 15.97 | 1612.0 | 4.67 | verified |
| `1` | 10 | `podman` | 10 | `true` | 449.03 | 133.64 | 2336.0 | 160.90 | verified |
| `1` | 1 | `podman` | 9 | `true` | 44.38 | 39.30 | 232.0 | 7.40 | verified |
| `1` | 10 | `podman` | 9 | `true` | 447.16 | 133.73 | 2320.0 | 118.60 | verified |
| `1` | 1 | `podman` | 7 | `true` | 44.77 | 39.70 | 228.0 | 23.01 | verified |
| `1` | 10 | `podman` | 5 | `true` | 446.33 | 131.53 | 2320.0 | 103.80 | verified |
| `1` | 10 | `silo` | 9 | `true` | 95.26 | 24.95 | 2068.0 | 21.90 | verified |
| `1` | 5 | `silo` | 1 | `true` | 47.24 | 16.05 | 1256.0 | -10.56 | verified |
| `1` | 10 | `silo` | 4 | `true` | 94.66 | 24.47 | 2252.0 | 6.72 | verified |
| `1` | 10 | `podman` | 1 | `true` | 448.49 | 134.07 | 2304.0 | 120.05 | verified |
| `1` | 10 | `silo` | 5 | `true` | 95.50 | 25.39 | 2180.0 | 6.64 | verified |
| `1` | 5 | `silo` | 8 | `true` | 47.34 | 16.15 | 1260.0 | 9.00 | verified |
| `1` | 5 | `silo` | 5 | `true` | 47.37 | 16.13 | 1068.0 | 4.82 | verified |
| `1` | 1 | `silo` | 6 | `true` | 9.41 | 9.40 | 480.0 | 1.09 | verified |
| `1` | 10 | `silo` | 1 | `true` | 94.66 | 24.37 | 2076.0 | 14.02 | verified |
| `1` | 10 | `podman` | 2 | `true` | 447.75 | 132.92 | 2320.0 | 137.04 | verified |
| `1` | 1 | `silo` | 8 | `true` | 9.32 | 9.32 | 700.0 | 0.14 | verified |
| `1` | 1 | `podman` | 3 | `true` | 44.46 | 39.36 | 236.0 | 15.21 | verified |
| `1` | 10 | `podman` | 3 | `true` | 449.80 | 134.69 | 2336.0 | 116.83 | verified |
| `1` | 1 | `silo` | 7 | `true` | 9.47 | 9.46 | 408.0 | 4.36 | verified |
| `1` | 1 | `silo` | 1 | `true` | 9.50 | 9.50 | 624.0 | 0.74 | verified |
| `1` | 5 | `podman` | 6 | `true` | 223.25 | 80.94 | 1152.0 | 50.96 | verified |
| `1` | 5 | `podman` | 5 | `true` | 223.93 | 81.89 | 1148.0 | 42.84 | verified |
| `1` | 10 | `podman` | 6 | `true` | 449.81 | 133.15 | 2312.0 | 109.39 | verified |
| `1` | 1 | `silo` | 9 | `true` | 9.36 | 9.36 | 440.0 | -15.45 | verified |
| `1` | 5 | `podman` | 10 | `true` | 224.35 | 82.43 | 1160.0 | 59.83 | verified |
| `2` | 5 | `silo` | 9 | `true` | 47.80 | 16.47 | 1312.0 | -3.49 | verified |
| `2` | 10 | `silo` | 4 | `true` | 95.77 | 25.67 | 2040.0 | 12.83 | verified |
| `2` | 1 | `silo` | 1 | `true` | 9.41 | 9.40 | 500.0 | -0.25 | verified |
| `2` | 1 | `silo` | 4 | `true` | 9.26 | 9.25 | 304.0 | 0.25 | verified |
| `2` | 1 | `podman` | 3 | `true` | 44.20 | 39.12 | 228.0 | 13.31 | verified |
| `2` | 10 | `podman` | 10 | `true` | 447.91 | 135.02 | 2316.0 | 109.50 | verified |
| `2` | 5 | `podman` | 6 | `true` | 223.88 | 82.65 | 1368.0 | 78.49 | verified |
| `2` | 10 | `silo` | 6 | `true` | 94.91 | 24.74 | 1928.0 | 12.82 | verified |
| `2` | 10 | `podman` | 4 | `true` | 448.77 | 133.46 | 2344.0 | 154.04 | verified |
| `2` | 5 | `podman` | 3 | `true` | 224.35 | 82.41 | 1364.0 | 28.76 | verified |
| `2` | 10 | `podman` | 1 | `true` | 449.84 | 134.93 | 2316.0 | 100.12 | verified |
| `2` | 5 | `silo` | 10 | `true` | 47.47 | 16.38 | 1004.0 | 1.29 | verified |
| `2` | 10 | `podman` | 2 | `true` | 448.36 | 133.14 | 2332.0 | 118.34 | verified |
| `2` | 5 | `podman` | 1 | `true` | 223.78 | 82.12 | 1148.0 | 83.31 | verified |
| `2` | 1 | `podman` | 8 | `true` | 44.66 | 39.69 | 228.0 | 4.85 | verified |
| `2` | 1 | `silo` | 5 | `true` | 9.14 | 9.14 | 436.0 | 2.67 | verified |
| `2` | 5 | `podman` | 10 | `true` | 224.72 | 82.39 | 1148.0 | 58.34 | verified |
| `2` | 5 | `podman` | 5 | `true` | 224.21 | 81.88 | 1168.0 | 20.69 | verified |
| `2` | 10 | `silo` | 5 | `true` | 96.01 | 25.85 | 2408.0 | -0.17 | verified |
| `2` | 10 | `silo` | 9 | `true` | 95.14 | 25.12 | 1864.0 | 9.40 | verified |
| `2` | 5 | `silo` | 5 | `true` | 47.77 | 16.69 | 1520.0 | 5.16 | verified |
| `2` | 5 | `podman` | 2 | `true` | 223.64 | 81.74 | 1152.0 | 49.49 | verified |
| `2` | 5 | `silo` | 3 | `true` | 47.82 | 16.63 | 1316.0 | 14.25 | verified |
| `2` | 1 | `silo` | 9 | `true` | 9.36 | 9.35 | 888.0 | -0.89 | verified |
| `2` | 10 | `silo` | 10 | `true` | 96.00 | 25.66 | 2104.0 | 8.36 | verified |
| `2` | 1 | `silo` | 7 | `true` | 9.34 | 9.34 | 936.0 | 0.12 | verified |
| `2` | 10 | `podman` | 5 | `true` | 448.70 | 133.04 | 2320.0 | 119.41 | verified |
| `2` | 1 | `podman` | 6 | `true` | 44.07 | 39.11 | 232.0 | 5.88 | verified |
| `2` | 5 | `silo` | 4 | `true` | 46.96 | 15.93 | 1436.0 | 14.38 | verified |
| `2` | 10 | `silo` | 1 | `true` | 93.30 | 23.64 | 1648.0 | 19.73 | verified |
| `2` | 10 | `silo` | 7 | `true` | 94.32 | 24.06 | 2184.0 | 11.56 | verified |
| `2` | 1 | `silo` | 3 | `true` | 9.48 | 9.48 | 436.0 | -22.71 | verified |
| `2` | 10 | `silo` | 3 | `true` | 94.21 | 24.22 | 2152.0 | 30.45 | verified |
| `2` | 10 | `podman` | 3 | `true` | 449.36 | 135.14 | 2320.0 | 129.98 | verified |
| `2` | 1 | `silo` | 10 | `true` | 9.40 | 9.39 | 956.0 | -13.90 | verified |
| `2` | 1 | `podman` | 1 | `true` | 44.49 | 39.42 | 236.0 | 10.77 | verified |
| `2` | 10 | `podman` | 6 | `true` | 449.63 | 133.93 | 2312.0 | 124.71 | verified |
| `2` | 5 | `podman` | 9 | `true` | 224.77 | 82.07 | 1160.0 | 61.93 | verified |
| `2` | 5 | `silo` | 8 | `true` | 46.98 | 15.95 | 1324.0 | 6.88 | verified |
| `2` | 1 | `podman` | 4 | `true` | 44.17 | 39.14 | 228.0 | 17.25 | verified |
| `2` | 5 | `silo` | 2 | `true` | 46.79 | 15.62 | 1380.0 | -0.35 | verified |
| `2` | 10 | `podman` | 8 | `true` | 448.74 | 134.07 | 2324.0 | 143.45 | verified |
| `2` | 5 | `silo` | 1 | `true` | 47.70 | 16.51 | 1784.0 | 8.41 | verified |
| `2` | 5 | `silo` | 7 | `true` | 47.38 | 16.26 | 1268.0 | -7.02 | verified |
| `2` | 5 | `silo` | 6 | `true` | 46.88 | 15.68 | 940.0 | 5.91 | verified |
| `2` | 1 | `silo` | 2 | `true` | 9.34 | 9.33 | 440.0 | 0.24 | verified |
| `2` | 1 | `silo` | 6 | `true` | 9.42 | 9.41 | 468.0 | -0.87 | verified |
| `2` | 5 | `podman` | 7 | `true` | 223.25 | 81.51 | 1132.0 | 62.99 | verified |
| `2` | 1 | `podman` | 10 | `true` | 44.86 | 39.75 | 232.0 | -7.92 | verified |
| `2` | 5 | `podman` | 8 | `true` | 223.85 | 82.30 | 1148.0 | 49.91 | verified |
| `2` | 1 | `podman` | 2 | `true` | 44.94 | 39.91 | 224.0 | 1.76 | verified |
| `2` | 1 | `podman` | 5 | `true` | 44.89 | 39.87 | 232.0 | 4.71 | verified |
| `2` | 1 | `podman` | 7 | `true` | 44.57 | 39.52 | 420.0 | -23.72 | verified |
| `2` | 10 | `podman` | 7 | `true` | 450.46 | 133.85 | 2332.0 | 136.21 | verified |
| `2` | 10 | `silo` | 2 | `true` | 95.24 | 24.92 | 2332.0 | 22.63 | verified |
| `2` | 1 | `silo` | 8 | `true` | 9.40 | 9.39 | 304.0 | 1.83 | verified |
| `2` | 5 | `podman` | 4 | `true` | 223.68 | 80.86 | 1144.0 | 50.71 | verified |
| `2` | 1 | `podman` | 9 | `true` | 44.59 | 39.51 | 236.0 | -6.73 | verified |
| `2` | 10 | `silo` | 8 | `true` | 95.57 | 25.30 | 1952.0 | 3.78 | verified |
| `2` | 10 | `podman` | 9 | `true` | 449.60 | 134.14 | 2328.0 | 142.27 | verified |
| `3` | 10 | `podman` | 4 | `true` | 449.71 | 134.95 | 2320.0 | 136.69 | verified |
| `3` | 10 | `podman` | 7 | `true` | 447.71 | 132.61 | 2336.0 | 115.50 | verified |
| `3` | 10 | `silo` | 6 | `true` | 95.36 | 25.08 | 1908.0 | 16.22 | verified |
| `3` | 1 | `silo` | 6 | `true` | 9.41 | 9.40 | 484.0 | -1.07 | verified |
| `3` | 5 | `podman` | 6 | `true` | 224.77 | 82.91 | 1160.0 | 48.97 | verified |
| `3` | 1 | `podman` | 3 | `true` | 44.75 | 39.65 | 236.0 | -6.99 | verified |
| `3` | 5 | `silo` | 2 | `true` | 47.80 | 16.55 | 1232.0 | 3.79 | verified |
| `3` | 10 | `silo` | 4 | `true` | 95.16 | 24.80 | 2020.0 | 10.67 | verified |
| `3` | 1 | `silo` | 5 | `true` | 9.43 | 9.43 | 284.0 | -8.80 | verified |
| `3` | 5 | `silo` | 3 | `true` | 46.80 | 15.75 | 996.0 | 5.54 | verified |
| `3` | 5 | `podman` | 4 | `true` | 224.38 | 81.78 | 1176.0 | 47.75 | verified |
| `3` | 1 | `silo` | 10 | `true` | 9.43 | 9.43 | 380.0 | -7.59 | verified |
| `3` | 1 | `podman` | 7 | `true` | 44.14 | 39.10 | 228.0 | 13.25 | verified |
| `3` | 10 | `podman` | 9 | `true` | 448.34 | 133.79 | 2312.0 | 91.80 | verified |
| `3` | 1 | `silo` | 9 | `true` | 9.40 | 9.39 | 884.0 | -9.36 | verified |
| `3` | 5 | `podman` | 9 | `true` | 223.57 | 81.40 | 1164.0 | 38.97 | verified |
| `3` | 5 | `silo` | 6 | `true` | 47.22 | 16.25 | 1300.0 | 11.88 | verified |
| `3` | 1 | `podman` | 2 | `true` | 44.69 | 39.61 | 236.0 | -3.99 | verified |
| `3` | 5 | `podman` | 1 | `true` | 224.82 | 82.83 | 1168.0 | 49.18 | verified |
| `3` | 10 | `silo` | 5 | `true` | 95.32 | 24.98 | 2144.0 | 4.90 | verified |
| `3` | 10 | `silo` | 10 | `true` | 94.71 | 24.73 | 1844.0 | 7.51 | verified |
| `3` | 10 | `podman` | 8 | `true` | 449.20 | 134.94 | 2308.0 | 162.73 | verified |
| `3` | 1 | `podman` | 10 | `true` | 44.32 | 39.40 | 236.0 | -7.95 | verified |
| `3` | 1 | `podman` | 9 | `true` | 44.64 | 39.58 | 232.0 | 18.69 | verified |
| `3` | 1 | `silo` | 4 | `true` | 9.32 | 9.32 | 480.0 | 0.45 | verified |
| `3` | 5 | `podman` | 3 | `true` | 223.75 | 81.99 | 1168.0 | 46.30 | verified |
| `3` | 10 | `silo` | 7 | `true` | 95.28 | 24.97 | 2296.0 | 10.42 | verified |
| `3` | 10 | `silo` | 3 | `true` | 95.05 | 24.88 | 2204.0 | -10.16 | verified |
| `3` | 5 | `silo` | 9 | `true` | 47.64 | 16.54 | 1340.0 | 6.85 | verified |
| `3` | 5 | `silo` | 10 | `true` | 46.59 | 15.46 | 1320.0 | 5.36 | verified |
| `3` | 10 | `silo` | 1 | `true` | 94.64 | 24.43 | 1836.0 | 16.53 | verified |
| `3` | 1 | `silo` | 1 | `true` | 9.54 | 9.54 | 476.0 | -3.92 | verified |
| `3` | 10 | `podman` | 6 | `true` | 446.08 | 131.29 | 2312.0 | 115.04 | verified |
| `3` | 1 | `podman` | 1 | `true` | 44.05 | 39.01 | 432.0 | 7.93 | verified |
| `3` | 5 | `podman` | 10 | `true` | 223.21 | 81.64 | 1168.0 | 51.73 | verified |
| `3` | 10 | `podman` | 10 | `true` | 448.86 | 134.33 | 2328.0 | 111.71 | verified |
| `3` | 5 | `silo` | 5 | `true` | 47.52 | 16.39 | 1452.0 | 6.86 | verified |
| `3` | 5 | `podman` | 2 | `true` | 222.90 | 81.00 | 1152.0 | 31.96 | verified |
| `3` | 5 | `silo` | 4 | `true` | 47.81 | 16.75 | 892.0 | 6.22 | verified |
| `3` | 1 | `podman` | 5 | `true` | 44.62 | 39.59 | 244.0 | -23.48 | verified |
| `3` | 5 | `silo` | 1 | `true` | 47.11 | 15.89 | 1232.0 | -1.27 | verified |
| `3` | 10 | `podman` | 1 | `true` | 446.46 | 132.38 | 2328.0 | 113.45 | verified |
| `3` | 1 | `podman` | 6 | `true` | 44.72 | 39.66 | 232.0 | -5.89 | verified |
| `3` | 10 | `silo` | 2 | `true` | 95.57 | 25.56 | 2000.0 | 4.08 | verified |
| `3` | 5 | `podman` | 7 | `true` | 224.15 | 82.35 | 1160.0 | 48.48 | verified |
| `3` | 10 | `silo` | 9 | `true` | 94.41 | 24.30 | 1560.0 | -0.47 | verified |
| `3` | 1 | `silo` | 8 | `true` | 9.33 | 9.32 | 284.0 | 0.23 | verified |
| `3` | 5 | `podman` | 5 | `true` | 223.93 | 81.67 | 1156.0 | 61.49 | verified |
| `3` | 1 | `podman` | 8 | `true` | 44.20 | 39.19 | 228.0 | -15.53 | verified |
| `3` | 5 | `podman` | 8 | `true` | 224.17 | 82.04 | 1164.0 | 25.97 | verified |
| `3` | 5 | `silo` | 8 | `true` | 46.52 | 15.40 | 1304.0 | -3.66 | verified |
| `3` | 1 | `silo` | 3 | `true` | 9.36 | 9.35 | 564.0 | 0.75 | verified |
| `3` | 5 | `silo` | 7 | `true` | 47.63 | 16.47 | 1360.0 | 2.54 | verified |
| `3` | 1 | `podman` | 4 | `true` | 44.45 | 39.38 | 424.0 | 17.70 | verified |
| `3` | 10 | `podman` | 2 | `true` | 449.83 | 135.07 | 2312.0 | 96.50 | verified |
| `3` | 10 | `silo` | 8 | `true` | 93.79 | 23.51 | 1768.0 | 18.21 | verified |
| `3` | 10 | `podman` | 3 | `true` | 448.45 | 132.96 | 2304.0 | 115.01 | verified |
| `3` | 1 | `silo` | 7 | `true` | 9.45 | 9.44 | 624.0 | -9.02 | verified |
| `3` | 10 | `podman` | 5 | `true` | 450.67 | 134.27 | 2324.0 | 108.39 | verified |
| `3` | 1 | `silo` | 2 | `true` | 9.36 | 9.35 | 688.0 | -13.52 | verified |

## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)

| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `1` | 1 | `podman` | 7 | 1 | 1 | 0 | 0 | 234.83 | 4.26 |
| `1` | 1 | `silo` | 6 | 1 | 1 | 0 | 0 | 230.15 | 4.34 |
| `1` | 10 | `podman` | 1 | 10 | 10 | 0 | 0 | 3774.15 | 2.65 |
| `1` | 1 | `silo` | 7 | 1 | 1 | 0 | 0 | 231.94 | 4.31 |
| `1` | 10 | `silo` | 4 | 10 | 10 | 0 | 0 | 743.23 | 13.46 |
| `1` | 5 | `silo` | 10 | 5 | 5 | 0 | 0 | 396.17 | 12.62 |
| `1` | 5 | `silo` | 8 | 5 | 5 | 0 | 0 | 521.73 | 9.58 |
| `1` | 10 | `podman` | 7 | 10 | 10 | 0 | 0 | 5176.62 | 1.93 |
| `1` | 5 | `silo` | 4 | 5 | 5 | 0 | 0 | 621.29 | 8.05 |
| `1` | 5 | `silo` | 7 | 5 | 5 | 0 | 0 | 249.44 | 20.05 |
| `1` | 10 | `podman` | 3 | 10 | 10 | 0 | 0 | 4674.32 | 2.14 |
| `1` | 10 | `silo` | 5 | 10 | 10 | 0 | 0 | 882.03 | 11.34 |
| `1` | 10 | `silo` | 2 | 10 | 10 | 0 | 0 | 763.21 | 13.10 |
| `1` | 10 | `silo` | 10 | 10 | 10 | 0 | 0 | 755.83 | 13.23 |
| `1` | 10 | `silo` | 1 | 10 | 10 | 0 | 0 | 804.56 | 12.43 |
| `1` | 5 | `silo` | 5 | 5 | 5 | 0 | 0 | 418.25 | 11.96 |
| `1` | 1 | `silo` | 2 | 1 | 1 | 0 | 0 | 126.89 | 7.88 |
| `1` | 1 | `silo` | 3 | 1 | 1 | 0 | 0 | 127.83 | 7.82 |
| `1` | 5 | `podman` | 6 | 5 | 5 | 0 | 0 | 2486.99 | 2.01 |
| `1` | 10 | `podman` | 10 | 10 | 10 | 0 | 0 | 5307.84 | 1.88 |
| `1` | 5 | `podman` | 1 | 5 | 5 | 0 | 0 | 2058.16 | 2.43 |
| `1` | 10 | `podman` | 9 | 10 | 10 | 0 | 0 | 4830.00 | 2.07 |
| `1` | 5 | `podman` | 3 | 5 | 5 | 0 | 0 | 2929.91 | 1.71 |
| `1` | 5 | `podman` | 4 | 5 | 5 | 0 | 0 | 3381.34 | 1.48 |
| `1` | 10 | `podman` | 5 | 10 | 10 | 0 | 0 | 5526.41 | 1.81 |
| `1` | 1 | `silo` | 8 | 1 | 1 | 0 | 0 | 341.87 | 2.92 |
| `1` | 5 | `silo` | 1 | 5 | 5 | 0 | 0 | 420.74 | 11.88 |
| `1` | 1 | `podman` | 4 | 1 | 1 | 0 | 0 | 288.78 | 3.46 |
| `1` | 5 | `silo` | 2 | 5 | 5 | 0 | 0 | 533.78 | 9.37 |
| `1` | 1 | `podman` | 2 | 1 | 1 | 0 | 0 | 276.26 | 3.62 |
| `1` | 10 | `silo` | 8 | 10 | 10 | 0 | 0 | 965.40 | 10.36 |
| `1` | 1 | `silo` | 10 | 1 | 1 | 0 | 0 | 107.05 | 9.34 |
| `1` | 5 | `podman` | 8 | 5 | 5 | 0 | 0 | 1818.37 | 2.75 |
| `1` | 5 | `podman` | 5 | 5 | 5 | 0 | 0 | 1860.17 | 2.69 |
| `1` | 1 | `podman` | 3 | 1 | 1 | 0 | 0 | 290.00 | 3.45 |
| `1` | 10 | `podman` | 6 | 10 | 10 | 0 | 0 | 4199.03 | 2.38 |
| `1` | 1 | `podman` | 8 | 1 | 1 | 0 | 0 | 271.61 | 3.68 |
| `1` | 10 | `silo` | 7 | 10 | 10 | 0 | 0 | 1117.04 | 8.95 |
| `1` | 10 | `silo` | 6 | 10 | 10 | 0 | 0 | 889.99 | 11.24 |
| `1` | 10 | `podman` | 2 | 10 | 10 | 0 | 0 | 4719.05 | 2.12 |
| `1` | 5 | `podman` | 2 | 5 | 5 | 0 | 0 | 2055.71 | 2.43 |
| `1` | 1 | `silo` | 4 | 1 | 1 | 0 | 0 | 293.11 | 3.41 |
| `1` | 1 | `silo` | 5 | 1 | 1 | 0 | 0 | 103.74 | 9.64 |
| `1` | 1 | `silo` | 1 | 1 | 1 | 0 | 0 | 109.89 | 9.10 |
| `1` | 5 | `podman` | 7 | 5 | 5 | 0 | 0 | 2084.50 | 2.40 |
| `1` | 10 | `podman` | 4 | 10 | 10 | 0 | 0 | 4925.54 | 2.03 |
| `1` | 5 | `silo` | 6 | 5 | 5 | 0 | 0 | 734.15 | 6.81 |
| `1` | 1 | `podman` | 6 | 1 | 1 | 0 | 0 | 305.99 | 3.27 |
| `1` | 10 | `podman` | 8 | 10 | 10 | 0 | 0 | 3898.16 | 2.56 |
| `1` | 5 | `silo` | 9 | 5 | 5 | 0 | 0 | 580.72 | 8.61 |
| `1` | 1 | `podman` | 1 | 1 | 1 | 0 | 0 | 316.02 | 3.16 |
| `1` | 5 | `podman` | 10 | 5 | 5 | 0 | 0 | 2010.55 | 2.49 |
| `1` | 10 | `silo` | 3 | 10 | 10 | 0 | 0 | 760.21 | 13.15 |
| `1` | 1 | `silo` | 9 | 1 | 1 | 0 | 0 | 112.48 | 8.89 |
| `1` | 10 | `silo` | 9 | 10 | 10 | 0 | 0 | 639.93 | 15.63 |
| `1` | 1 | `podman` | 5 | 1 | 1 | 0 | 0 | 288.46 | 3.47 |
| `1` | 5 | `silo` | 3 | 5 | 5 | 0 | 0 | 445.36 | 11.23 |
| `1` | 5 | `podman` | 9 | 5 | 5 | 0 | 0 | 1999.07 | 2.50 |
| `1` | 1 | `podman` | 9 | 1 | 1 | 0 | 0 | 237.77 | 4.21 |
| `1` | 1 | `podman` | 10 | 1 | 1 | 0 | 0 | 343.14 | 2.91 |
| `2` | 5 | `podman` | 7 | 5 | 5 | 0 | 0 | 2258.63 | 2.21 |
| `2` | 10 | `podman` | 9 | 10 | 10 | 0 | 0 | 4253.52 | 2.35 |
| `2` | 10 | `silo` | 2 | 10 | 10 | 0 | 0 | 1038.55 | 9.63 |
| `2` | 1 | `silo` | 4 | 1 | 1 | 0 | 0 | 119.92 | 8.34 |
| `2` | 1 | `podman` | 8 | 1 | 1 | 0 | 0 | 289.14 | 3.46 |
| `2` | 5 | `silo` | 4 | 5 | 5 | 0 | 0 | 682.50 | 7.33 |
| `2` | 1 | `podman` | 4 | 1 | 1 | 0 | 0 | 338.26 | 2.96 |
| `2` | 1 | `silo` | 2 | 1 | 1 | 0 | 0 | 194.05 | 5.15 |
| `2` | 5 | `podman` | 9 | 5 | 5 | 0 | 0 | 2463.82 | 2.03 |
| `2` | 5 | `silo` | 8 | 5 | 5 | 0 | 0 | 592.05 | 8.45 |
| `2` | 1 | `podman` | 3 | 1 | 1 | 0 | 0 | 508.35 | 1.97 |
| `2` | 5 | `silo` | 10 | 5 | 5 | 0 | 0 | 535.94 | 9.33 |
| `2` | 10 | `podman` | 4 | 10 | 10 | 0 | 0 | 4315.57 | 2.32 |
| `2` | 1 | `podman` | 5 | 1 | 1 | 0 | 0 | 330.11 | 3.03 |
| `2` | 10 | `silo` | 6 | 10 | 10 | 0 | 0 | 1060.28 | 9.43 |
| `2` | 10 | `silo` | 5 | 10 | 10 | 0 | 0 | 785.19 | 12.74 |
| `2` | 5 | `podman` | 4 | 5 | 5 | 0 | 0 | 1875.54 | 2.67 |
| `2` | 10 | `podman` | 2 | 10 | 10 | 0 | 0 | 4581.22 | 2.18 |
| `2` | 10 | `silo` | 8 | 10 | 10 | 0 | 0 | 870.81 | 11.48 |
| `2` | 5 | `podman` | 10 | 5 | 5 | 0 | 0 | 1776.93 | 2.81 |
| `2` | 1 | `silo` | 7 | 1 | 1 | 0 | 0 | 298.32 | 3.35 |
| `2` | 1 | `silo` | 9 | 1 | 1 | 0 | 0 | 144.41 | 6.92 |
| `2` | 5 | `silo` | 1 | 5 | 5 | 0 | 0 | 673.71 | 7.42 |
| `2` | 5 | `silo` | 6 | 5 | 5 | 0 | 0 | 641.47 | 7.79 |
| `2` | 1 | `silo` | 8 | 1 | 1 | 0 | 0 | 117.06 | 8.54 |
| `2` | 10 | `silo` | 4 | 10 | 10 | 0 | 0 | 893.04 | 11.20 |
| `2` | 5 | `silo` | 5 | 5 | 5 | 0 | 0 | 574.82 | 8.70 |
| `2` | 1 | `silo` | 6 | 1 | 1 | 0 | 0 | 141.27 | 7.08 |
| `2` | 1 | `silo` | 3 | 1 | 1 | 0 | 0 | 151.54 | 6.60 |
| `2` | 10 | `silo` | 1 | 10 | 10 | 0 | 0 | 883.62 | 11.32 |
| `2` | 10 | `podman` | 6 | 10 | 10 | 0 | 0 | 4885.77 | 2.05 |
| `2` | 5 | `podman` | 2 | 5 | 5 | 0 | 0 | 1955.16 | 2.56 |
| `2` | 1 | `podman` | 7 | 1 | 1 | 0 | 0 | 246.46 | 4.06 |
| `2` | 1 | `silo` | 10 | 1 | 1 | 0 | 0 | 391.57 | 2.55 |
| `2` | 10 | `silo` | 9 | 10 | 10 | 0 | 0 | 770.21 | 12.98 |
| `2` | 10 | `podman` | 7 | 10 | 10 | 0 | 0 | 4003.45 | 2.50 |
| `2` | 5 | `silo` | 7 | 5 | 5 | 0 | 0 | 571.25 | 8.75 |
| `2` | 5 | `podman` | 8 | 5 | 5 | 0 | 0 | 1961.82 | 2.55 |
| `2` | 10 | `silo` | 10 | 10 | 10 | 0 | 0 | 789.36 | 12.67 |
| `2` | 1 | `podman` | 1 | 1 | 1 | 0 | 0 | 257.05 | 3.89 |
| `2` | 10 | `podman` | 10 | 10 | 10 | 0 | 0 | 4488.75 | 2.23 |
| `2` | 5 | `silo` | 9 | 5 | 5 | 0 | 0 | 562.49 | 8.89 |
| `2` | 10 | `podman` | 1 | 10 | 10 | 0 | 0 | 3685.47 | 2.71 |
| `2` | 1 | `podman` | 6 | 1 | 1 | 0 | 0 | 222.76 | 4.49 |
| `2` | 5 | `podman` | 3 | 5 | 5 | 0 | 0 | 2263.99 | 2.21 |
| `2` | 1 | `silo` | 1 | 1 | 1 | 0 | 0 | 370.44 | 2.70 |
| `2` | 1 | `silo` | 5 | 1 | 1 | 0 | 0 | 124.91 | 8.01 |
| `2` | 1 | `podman` | 9 | 1 | 1 | 0 | 0 | 324.83 | 3.08 |
| `2` | 5 | `podman` | 1 | 5 | 5 | 0 | 0 | 2847.67 | 1.76 |
| `2` | 10 | `silo` | 3 | 10 | 10 | 0 | 0 | 830.26 | 12.04 |
| `2` | 1 | `podman` | 2 | 1 | 1 | 0 | 0 | 232.86 | 4.29 |
| `2` | 5 | `silo` | 3 | 5 | 5 | 0 | 0 | 604.41 | 8.27 |
| `2` | 5 | `podman` | 6 | 5 | 5 | 0 | 0 | 2030.82 | 2.46 |
| `2` | 10 | `podman` | 8 | 10 | 10 | 0 | 0 | 4194.31 | 2.38 |
| `2` | 10 | `podman` | 5 | 10 | 10 | 0 | 0 | 5060.91 | 1.98 |
| `2` | 10 | `podman` | 3 | 10 | 10 | 0 | 0 | 4529.95 | 2.21 |
| `2` | 10 | `silo` | 7 | 10 | 10 | 0 | 0 | 1017.32 | 9.83 |
| `2` | 1 | `podman` | 10 | 1 | 1 | 0 | 0 | 279.63 | 3.58 |
| `2` | 5 | `podman` | 5 | 5 | 5 | 0 | 0 | 2152.86 | 2.32 |
| `2` | 5 | `silo` | 2 | 5 | 5 | 0 | 0 | 647.48 | 7.72 |
| `3` | 1 | `silo` | 8 | 1 | 1 | 0 | 0 | 118.76 | 8.42 |
| `3` | 5 | `silo` | 2 | 5 | 5 | 0 | 0 | 395.98 | 12.63 |
| `3` | 10 | `podman` | 10 | 10 | 10 | 0 | 0 | 4603.68 | 2.17 |
| `3` | 1 | `podman` | 3 | 1 | 1 | 0 | 0 | 269.75 | 3.71 |
| `3` | 5 | `podman` | 4 | 5 | 5 | 0 | 0 | 2483.24 | 2.01 |
| `3` | 10 | `silo` | 2 | 10 | 10 | 0 | 0 | 935.06 | 10.70 |
| `3` | 10 | `silo` | 1 | 10 | 10 | 0 | 0 | 673.33 | 14.85 |
| `3` | 5 | `silo` | 8 | 5 | 5 | 0 | 0 | 452.86 | 11.04 |
| `3` | 10 | `podman` | 4 | 10 | 10 | 0 | 0 | 4597.01 | 2.17 |
| `3` | 5 | `podman` | 3 | 5 | 5 | 0 | 0 | 2263.26 | 2.21 |
| `3` | 5 | `silo` | 5 | 5 | 5 | 0 | 0 | 643.58 | 7.77 |
| `3` | 5 | `silo` | 4 | 5 | 5 | 0 | 0 | 383.89 | 13.03 |
| `3` | 10 | `podman` | 1 | 10 | 10 | 0 | 0 | 4199.86 | 2.38 |
| `3` | 1 | `silo` | 3 | 1 | 1 | 0 | 0 | 387.09 | 2.58 |
| `3` | 10 | `silo` | 4 | 10 | 10 | 0 | 0 | 833.63 | 12.00 |
| `3` | 1 | `podman` | 10 | 1 | 1 | 0 | 0 | 255.99 | 3.91 |
| `3` | 10 | `silo` | 8 | 10 | 10 | 0 | 0 | 926.95 | 10.79 |
| `3` | 5 | `podman` | 5 | 5 | 5 | 0 | 0 | 1722.45 | 2.90 |
| `3` | 10 | `podman` | 5 | 10 | 10 | 0 | 0 | 4172.19 | 2.40 |
| `3` | 1 | `podman` | 2 | 1 | 1 | 0 | 0 | 301.10 | 3.32 |
| `3` | 5 | `podman` | 6 | 5 | 5 | 0 | 0 | 2072.38 | 2.41 |
| `3` | 10 | `podman` | 8 | 10 | 10 | 0 | 0 | 4000.95 | 2.50 |
| `3` | 5 | `podman` | 10 | 5 | 5 | 0 | 0 | 1861.79 | 2.69 |
| `3` | 5 | `silo` | 1 | 5 | 5 | 0 | 0 | 915.47 | 5.46 |
| `3` | 1 | `podman` | 6 | 1 | 1 | 0 | 0 | 233.82 | 4.28 |
| `3` | 10 | `silo` | 6 | 10 | 10 | 0 | 0 | 704.23 | 14.20 |
| `3` | 10 | `podman` | 7 | 10 | 10 | 0 | 0 | 4653.57 | 2.15 |
| `3` | 10 | `podman` | 9 | 10 | 10 | 0 | 0 | 4606.28 | 2.17 |
| `3` | 1 | `podman` | 7 | 1 | 1 | 0 | 0 | 274.19 | 3.65 |
| `3` | 1 | `silo` | 2 | 1 | 1 | 0 | 0 | 524.79 | 1.91 |
| `3` | 10 | `silo` | 3 | 10 | 10 | 0 | 0 | 853.65 | 11.71 |
| `3` | 10 | `podman` | 3 | 10 | 10 | 0 | 0 | 3860.36 | 2.59 |
| `3` | 1 | `podman` | 8 | 1 | 1 | 0 | 0 | 280.09 | 3.57 |
| `3` | 5 | `silo` | 9 | 5 | 5 | 0 | 0 | 652.68 | 7.66 |
| `3` | 1 | `podman` | 1 | 1 | 1 | 0 | 0 | 251.42 | 3.98 |
| `3` | 10 | `silo` | 7 | 10 | 10 | 0 | 0 | 745.71 | 13.41 |
| `3` | 10 | `silo` | 5 | 10 | 10 | 0 | 0 | 917.49 | 10.90 |
| `3` | 1 | `podman` | 5 | 1 | 1 | 0 | 0 | 294.12 | 3.40 |
| `3` | 5 | `silo` | 7 | 5 | 5 | 0 | 0 | 515.77 | 9.69 |
| `3` | 1 | `silo` | 5 | 1 | 1 | 0 | 0 | 117.03 | 8.54 |
| `3` | 5 | `podman` | 2 | 5 | 5 | 0 | 0 | 2831.43 | 1.77 |
| `3` | 1 | `silo` | 10 | 1 | 1 | 0 | 0 | 271.87 | 3.68 |
| `3` | 1 | `podman` | 9 | 1 | 1 | 0 | 0 | 261.46 | 3.83 |
| `3` | 1 | `silo` | 4 | 1 | 1 | 0 | 0 | 199.86 | 5.00 |
| `3` | 1 | `silo` | 1 | 1 | 1 | 0 | 0 | 130.47 | 7.67 |
| `3` | 5 | `podman` | 9 | 5 | 5 | 0 | 0 | 2834.29 | 1.76 |
| `3` | 5 | `silo` | 10 | 5 | 5 | 0 | 0 | 821.17 | 6.09 |
| `3` | 1 | `silo` | 9 | 1 | 1 | 0 | 0 | 110.31 | 9.06 |
| `3` | 1 | `silo` | 7 | 1 | 1 | 0 | 0 | 121.31 | 8.24 |
| `3` | 5 | `podman` | 8 | 5 | 5 | 0 | 0 | 2222.83 | 2.25 |
| `3` | 5 | `podman` | 1 | 5 | 5 | 0 | 0 | 1955.76 | 2.56 |
| `3` | 10 | `silo` | 9 | 10 | 10 | 0 | 0 | 918.35 | 10.89 |
| `3` | 10 | `podman` | 6 | 10 | 10 | 0 | 0 | 4703.41 | 2.13 |
| `3` | 1 | `podman` | 4 | 1 | 1 | 0 | 0 | 237.64 | 4.21 |
| `3` | 10 | `podman` | 2 | 10 | 10 | 0 | 0 | 3809.20 | 2.62 |
| `3` | 5 | `silo` | 6 | 5 | 5 | 0 | 0 | 610.10 | 8.20 |
| `3` | 1 | `silo` | 6 | 1 | 1 | 0 | 0 | 117.09 | 8.54 |
| `3` | 10 | `silo` | 10 | 10 | 10 | 0 | 0 | 968.22 | 10.33 |
| `3` | 5 | `podman` | 7 | 5 | 5 | 0 | 0 | 3375.31 | 1.48 |
| `3` | 5 | `silo` | 3 | 5 | 5 | 0 | 0 | 840.92 | 5.95 |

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
- **Offline regeneration:** `python3 scripts/bench_driver.py regen docs/benchmarks/m03-publication/runs/cli-20261219T195133Z-5289d8c-83fae9`
