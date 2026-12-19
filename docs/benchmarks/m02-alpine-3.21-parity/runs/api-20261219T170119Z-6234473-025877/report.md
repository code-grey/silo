# Silo vs. Podman Headless / API Benchmark Report

- **Run ID:** `api-20261219T170119Z-6234473-025877`
- **Timestamp (UTC):** `2026-12-19T17:01:19Z`
- **Commit:** `6234473ba19ec0761edf11670c3e38274043e034` (dirty: `false`)
- **Binary SHA-256:** `385686e6b422726657d40199a39c8a13e1869e7c0e8b0c8f28eb15bc96c0e0fb` (`9707680` bytes, `static`)
- **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=ba55643a62c12ba2c02a1d9cb38fb25c4fa5151c, vcs.time=2026-12-19T09:08:04Z, vcs.modified=true`
- **Go:** `/home/codegrey/silo/silo: go1.27.4`
- **Host:** `6.8.0-149-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73 GiB` RAM
- **Schedule:** seed `20261219`, `5` warmups, `100` interleaved attempts per engine/workload
- **Symmetric limits:** `64 MiB`, `50` PIDs, `1` CPU (`100000 100000`), isolated/private netns

## 1. Environment, Idle Servers & Limit Verification

- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, alpine=`3.21.3`, storage=`overlayfs (kernel)`, cache_hit=`true`, idle_rss_kib=`9668`, idle_pss_kib=`4977`, note=cached
- **`podman`**: version=`podman version 4.9.3`, alpine=`3.21.10`, storage=`overlay`, cache_hit=`true`, idle_rss_kib=`40868`, idle_pss_kib=`37526`, note=cached (docker.io/library/alpine:3.21)

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `silo` | `67108864` | `50` | `100000 100000` | `true` | `true` |
| `podman` | `67108864` | `50` | `100000 100000` | `true` | `true` |

## 2. Sequential API & Detached CLI Latency (Valid Successes Only, R7, P99 Suppressed for n < 1000)

| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `api_command_parity` | `podman_api_cmd_echo` | 100 | 100 | 0 | 0 | 0.00% | 536.860 | 642.048 | 609.507 | 826.705 | null (n<1000) | 1069.422 | 93.398 |
| `api_command_parity` | `silo_api_cmd_echo` | 100 | 100 | 0 | 0 | 0.00% | 97.140 | 157.296 | 150.077 | 233.900 | null (n<1000) | 338.988 | 43.938 |
| `api_silo_code_mode` | `silo_api_code_echo` | 100 | 100 | 0 | 0 | 0.00% | 102.376 | 151.245 | 144.266 | 211.782 | null (n<1000) | 292.838 | 38.195 |
| `cli_detached_ref` | `podman_detach_cli_echo` | 100 | 100 | 0 | 0 | 0.00% | 605.855 | 828.772 | 806.066 | 1078.896 | null (n<1000) | 1385.349 | 142.721 |

### Phase Breakdown (Median of Valid Successes, ms)

| Workload | build | create | start | wait | logs | validate | delete | total |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `podman_api_cmd_echo` | 9.261 | 52.474 | 140.640 | 314.427 | 29.359 | 12.407 | 48.456 | 609.507 |
| `silo_api_cmd_echo` | 9.343 | n/a | n/a | 113.893 | n/a | 21.950 | n/a | 150.077 |
| `silo_api_code_echo` | 9.592 | n/a | n/a | 110.784 | n/a | 21.232 | n/a | 144.266 |
| `podman_detach_cli_echo` | 0.000 | 218.726 | n/a | 334.030 | 97.823 | 6.482 | 118.237 | 806.066 |

## 3. Single Active Container Memory (Deduplicated PID Tree)

| Runtime | Trial | Verified Live | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `anon`/`file`/`kernel` (KiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | :--- |
| `silo_serve` | 1 | `true` | 24.21 | 14.89 | 184.0 | `52.0/0.0/132.0` |
| `podman_service` | 1 | `true` | 62.70 | 54.03 | 220.0 | `0.0/0.0/0.0` |
| `silo_serve` | 2 | `true` | 24.26 | 14.94 | 124.0 | `48.0/0.0/80.0` |
| `podman_service` | 2 | `true` | 62.87 | 54.11 | 220.0 | `52.0/0.0/168.0` |
| `silo_serve` | 3 | `true` | 24.17 | 14.85 | 124.0 | `0.0/0.0/0.0` |
| `podman_service` | 3 | `true` | 62.82 | 54.02 | 228.0 | `52.0/0.0/176.0` |

## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)

| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) |
| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |
| 1 | `silo_serve` | 1 | 1 | 1 | 0 | 2867.008 | 0.35 | `true` | 24.41 | 15.09 | 0.14 |
| 1 | `podman_service` | 1 | 1 | 1 | 0 | 3250.833 | 0.31 | `true` | 62.69 | 53.60 | 0.22 |
| 1 | `silo_serve` | 2 | 1 | 1 | 0 | 2720.659 | 0.37 | `true` | 24.20 | 14.88 | 0.13 |
| 1 | `podman_service` | 2 | 1 | 1 | 0 | 3111.504 | 0.32 | `true` | 62.55 | 53.58 | 0.22 |
| 1 | `silo_serve` | 3 | 1 | 1 | 0 | 2706.805 | 0.37 | `true` | 24.31 | 14.99 | 0.17 |
| 1 | `podman_service` | 3 | 1 | 1 | 0 | 3398.032 | 0.29 | `true` | 62.68 | 53.62 | 0.22 |
| 5 | `silo_serve` | 1 | 5 | 5 | 0 | 3010.324 | 1.66 | `true` | 62.26 | 23.16 | 0.67 |
| 5 | `podman_service` | 1 | 5 | 5 | 0 | 5385.212 | 0.93 | `true` | 90.75 | 57.82 | 1.12 |
| 5 | `silo_serve` | 2 | 5 | 5 | 0 | 3214.806 | 1.56 | `true` | 62.68 | 23.55 | 0.82 |
| 5 | `podman_service` | 2 | 5 | 5 | 0 | 11010.282 | 0.45 | `false` | 217.05 | 75.78 | 1.12 |
| 5 | `silo_serve` | 3 | 5 | 5 | 0 | 3430.559 | 1.46 | `true` | 63.28 | 23.94 | 0.78 |
| 5 | `podman_service` | 3 | 5 | 5 | 0 | 6950.019 | 0.72 | `true` | 93.17 | 60.10 | 1.13 |
| 10 | `silo_serve` | 1 | 10 | 10 | 0 | 4003.093 | 2.50 | `true` | 110.08 | 32.19 | 1.39 |
| 10 | `podman_service` | 1 | 10 | 10 | 0 | 13017.705 | 0.77 | `false` | 62.59 | 58.18 | 1.34 |
| 10 | `silo_serve` | 2 | 10 | 10 | 0 | 4097.765 | 2.44 | `true` | 110.41 | 32.79 | 1.54 |
| 10 | `podman_service` | 2 | 10 | 10 | 0 | 10557.365 | 0.95 | `false` | 62.09 | 57.67 | 2.26 |
| 10 | `silo_serve` | 3 | 10 | 10 | 0 | 3574.349 | 2.80 | `true` | 110.72 | 33.09 | 1.57 |
| 10 | `podman_service` | 3 | 10 | 10 | 0 | 9869.330 | 1.01 | `false` | 63.78 | 59.36 | 2.23 |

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
- Re-generate offline anytime with: `./scripts/bench_headless.sh --regen docs/benchmarks/m02-alpine-3.21-parity/runs/api-20261219T170119Z-6234473-025877`.
