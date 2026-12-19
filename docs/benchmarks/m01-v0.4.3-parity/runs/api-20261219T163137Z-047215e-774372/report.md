# Silo vs. Podman Headless / API Benchmark Report

- **Run ID:** `api-20261219T163137Z-047215e-774372`
- **Timestamp (UTC):** `2026-12-19T16:31:37Z`
- **Commit:** `047215ef6d85778c17cfe01c7ee39b131e559eb8` (dirty: `true`)
- **Binary SHA-256:** `385686e6b422726657d40199a39c8a13e1869e7c0e8b0c8f28eb15bc96c0e0fb` (`9707680` bytes, `static`)
- **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=ba55643a62c12ba2c02a1d9cb38fb25c4fa5151c, vcs.time=2026-12-19T09:08:04Z, vcs.modified=true`
- **Go:** `/home/codegrey/silo/silo: go1.27.4`
- **Host:** `6.8.0-149-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73 GiB` RAM
- **Schedule:** seed `20261219`, `5` warmups, `100` interleaved attempts per engine/workload
- **Symmetric limits:** `64 MiB`, `50` PIDs, `1` CPU (`100000 100000`), isolated/private netns

> **Warning:** working tree was dirty.

## 1. Environment, Idle Servers & Limit Verification

- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, alpine=`3.19.0`, storage=`overlayfs (kernel)`, cache_hit=`true`, idle_rss_kib=`9788`, idle_pss_kib=`9784`, note=cached
- **`podman`**: version=`podman version 4.9.3`, alpine=`3.21.10`, storage=`overlay`, cache_hit=`true`, idle_rss_kib=`40396`, idle_pss_kib=`37068`, note=cached (docker.io/library/alpine:3.21)

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `true` | `true` |
| `podman` | `67108864` | `50` | `100000 100000` | `true` | `true` |

## 2. Sequential API & Detached CLI Latency (Valid Successes Only, R7, P99 Suppressed for n < 1000)

| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `api_command_parity` | `podman_api_cmd_echo` | 100 | 100 | 0 | 0 | 0.00% | 519.665 | 613.608 | 595.262 | 749.861 | null (n<1000) | 896.306 | 70.756 |
| `api_command_parity` | `silo_api_cmd_echo` | 100 | 100 | 0 | 0 | 0.00% | 96.450 | 143.752 | 140.844 | 199.574 | null (n<1000) | 229.094 | 32.913 |
| `api_silo_code_mode` | `silo_api_code_echo` | 100 | 100 | 0 | 0 | 0.00% | 94.462 | 147.799 | 148.117 | 191.769 | null (n<1000) | 317.523 | 34.092 |
| `cli_detached_ref` | `podman_detach_cli_echo` | 100 | 100 | 0 | 0 | 0.00% | 576.010 | 749.092 | 726.019 | 979.303 | null (n<1000) | 1064.408 | 108.477 |

### Phase Breakdown (Median of Valid Successes, ms)

| Workload | build | create | start | wait | logs | validate | delete | total |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `podman_api_cmd_echo` | 9.287 | 47.903 | 125.584 | 312.822 | 29.328 | 12.022 | 46.460 | 595.262 |
| `silo_api_cmd_echo` | 9.221 | n/a | n/a | 107.464 | n/a | 20.491 | n/a | 140.844 |
| `silo_api_code_echo` | 9.314 | n/a | n/a | 114.809 | n/a | 20.752 | n/a | 148.117 |
| `podman_detach_cli_echo` | 0.000 | 213.693 | n/a | 294.067 | 89.334 | 6.073 | 110.859 | 726.019 |

## 3. Single Active Container Memory (Deduplicated PID Tree)

| Runtime | Trial | Verified Live | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `anon`/`file`/`kernel` (KiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | :--- |
| `silo_serve` | 1 | `true` | 24.14 | 17.26 | 128.0 | `0.0/0.0/0.0` |
| `podman_service` | 1 | `true` | 61.15 | 52.44 | 216.0 | `0.0/0.0/0.0` |
| `silo_serve` | 2 | `true` | 23.93 | 17.05 | 124.0 | `48.0/0.0/76.0` |
| `podman_service` | 2 | `true` | 61.11 | 52.40 | 220.0 | `0.0/0.0/0.0` |
| `silo_serve` | 3 | `true` | 23.91 | 17.04 | 128.0 | `0.0/0.0/0.0` |
| `podman_service` | 3 | `true` | 61.05 | 52.37 | 228.0 | `0.0/0.0/0.0` |

## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)

| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) |
| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |
| 1 | `silo_serve` | 1 | 1 | 1 | 0 | 2965.796 | 0.34 | `true` | 23.93 | 17.05 | 0.13 |
| 1 | `podman_service` | 1 | 1 | 1 | 0 | 3255.368 | 0.31 | `true` | 61.46 | 52.43 | 0.23 |
| 1 | `silo_serve` | 2 | 1 | 1 | 0 | 2696.430 | 0.37 | `true` | 24.14 | 17.27 | 0.28 |
| 1 | `podman_service` | 2 | 1 | 1 | 0 | 3270.919 | 0.31 | `true` | 61.44 | 52.43 | 0.23 |
| 1 | `silo_serve` | 3 | 1 | 1 | 0 | 2670.044 | 0.37 | `true` | 23.94 | 17.07 | 0.28 |
| 1 | `podman_service` | 3 | 1 | 1 | 0 | 3422.349 | 0.29 | `true` | 61.55 | 52.61 | 0.22 |
| 5 | `silo_serve` | 1 | 5 | 5 | 0 | 2987.528 | 1.67 | `true` | 61.76 | 24.53 | 0.77 |
| 5 | `podman_service` | 1 | 5 | 5 | 0 | 4797.783 | 1.04 | `true` | 89.91 | 56.96 | 1.11 |
| 5 | `silo_serve` | 2 | 5 | 5 | 0 | 3116.605 | 1.60 | `true` | 61.95 | 24.59 | 0.76 |
| 5 | `podman_service` | 2 | 5 | 5 | 0 | 5230.103 | 0.96 | `true` | 90.98 | 58.02 | 1.14 |
| 5 | `silo_serve` | 3 | 5 | 5 | 0 | 6788.668 | 0.74 | `true` | 61.45 | 24.13 | 0.67 |
| 5 | `podman_service` | 3 | 5 | 5 | 0 | 16024.957 | 0.31 | `false` | 58.10 | 53.71 | 1.12 |
| 10 | `silo_serve` | 1 | 10 | 10 | 0 | 3643.513 | 2.74 | `true` | 109.36 | 33.72 | 1.61 |
| 10 | `podman_service` | 1 | 10 | 10 | 0 | 12024.460 | 0.83 | `false` | 60.42 | 56.03 | 2.25 |
| 10 | `silo_serve` | 2 | 10 | 10 | 0 | 3563.847 | 2.81 | `true` | 109.53 | 33.86 | 1.44 |
| 10 | `podman_service` | 2 | 10 | 10 | 0 | 13708.326 | 0.73 | `false` | 102.04 | 61.66 | 2.25 |
| 10 | `silo_serve` | 3 | 10 | 10 | 0 | 3823.593 | 2.62 | `true` | 109.66 | 34.08 | 1.38 |
| 10 | `podman_service` | 3 | 10 | 10 | 0 | 11726.523 | 0.85 | `false` | 61.45 | 57.06 | 0.00 |

## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)

```json
{"before_recovery":{"external_containers":[],"silo_pids":[],"cgroups":[],"silo_state_files":[],"silo_instance_dirs":[]},"after_recovery":{"external_containers":[],"silo_pids":[],"cgroups":[],"silo_state_files":[],"silo_instance_dirs":[]}}
```

## 6. Methodology & Disclosure

- Head-to-head API latency uses Silo's `command` array (identical to Podman's `command` array); Silo's `code` submission endpoint is benchmarked separately (`silo_api_code_echo`).
- Every attempt is timed with `CLOCK_MONOTONIC` from before request JSON construction through exact `BENCH_OK` output verification (with Podman 8-byte stream demuxing) and normal container cleanup.
- Sequential workloads are interleaved with a deterministic seeded PRNG (`HEADLESS_SEED`) after symmetric warmups.
- `P99` is reported as `null (n<1000)` in Markdown and `null` in CSV below 1,000 valid samples; missing data is reported as `null`.
- `VmRSS`, `Pss` (`smaps_rollup`), and cgroup `memory.current` are reported separately with deduplicated PIDs during verified overlap.
- Only exact tracked container IDs, host PIDs, cgroup dirs, and this run's isolated `SILO_RUNTIME_DIR` are inspected and cleaned.
- Re-generate offline anytime with: `./scripts/bench_headless.sh --regen docs/benchmarks/m01-v0.4.3-parity/runs/api-20261219T163137Z-047215e-774372`.
