# Silo vs. Podman Headless / API Benchmark Report

- **Timestamp (UTC):** `2026-12-19T07:21:59Z`
- **Commit:** `7d4efed (dirty)`
- **Go:** `go version go1.27.4 linux/amd64`
- **Podman:** `podman version 4.9.3`
- **Host Kernel:** `6.8.0-149-generic` (`x86_64`)
- **CPU:** `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs)
- **Host RAM:** `7.73 GiB`
- **Silo Binary:** `9.21 MiB` (`static`)
- **Image Parity:** Silo `alpine` (Alpine 3.21.3 minirootfs) vs. Podman `docker.io/library/alpine:3.21` (pre-pulled before timing)
- **Symmetric Limits:** `64 MiB` memory, `50` PIDs, private/isolated network namespace

## 1. Idle Headless Server Memory Footprint

Measured 0.5s after each service began accepting requests, with **zero** containers running.

| Service | Transport | Idle `VmRSS` | Idle `VmHWM` |
| :--- | :--- | ---: | ---: |
| `silo serve --max-concurrent 16` | TCP loopback (`127.0.0.1:18089`) | `8948 KiB` (`8.74 MiB`) | `8948 KiB` |
| `podman system service --time=0` | Unix socket | `40688 KiB` (`39.73 MiB`) | `40688 KiB` |

## 2. Sequential End-to-End API Latency (`20` runs, `2` warmup)

| Workload | Fail | Min (ms) | Mean (ms) | Median / P50 (ms) | P95 (ms) | P99 (ms) | Max (ms) | StdDev (ms) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `silo_api_alpine_true` (1 HTTP call) | 0 | 69.53 | 191.18 | 89.28 | 705.33 | 727.60 | 733.17 | 219.88 |
| `silo_api_alpine_echo` (1 HTTP call + stdout) | 0 | 69.56 | 187.19 | 90.66 | 757.25 | 890.46 | 923.76 | 250.04 |
| `podman_api_alpine_true` (4 HTTP calls) | 0 | 460.71 | 1182.61 | 1513.63 | 1740.78 | 2133.40 | 2231.56 | 577.90 |
| `podman_api_alpine_echo_logs` (5 HTTP calls + logs) | 0 | 476.08 | 671.80 | 518.83 | 1532.15 | 1593.95 | 1609.40 | 350.42 |
| `podman_detach_cli_true` (`run -d` + `wait` + `rm`) | 0 | 480.50 | 1109.37 | 792.73 | 1931.40 | 2049.88 | 2079.50 | 613.81 |

### Podman REST API Phase Breakdown (Median of `20` runs, `true`)

| Phase | HTTP Call | Median (ms) |
| :--- | :--- | ---: |
| Create | `POST /libpod/containers/create` | 39.67 |
| Start | `POST /libpod/containers/{id}/start` | 108.78 |
| Wait | `POST /libpod/containers/{id}/wait` | 301.81 |
| Delete | `DELETE /libpod/containers/{id}?force=true` | 44.70 |

## 3. Single Active Container Memory (Median of `3` trials, `sleep`)

| Runtime | Cgroup `memory.current` | Child `VmRSS` | Full Host Tree `VmRSS` (incl. server) |
| :--- | ---: | ---: | ---: |
| `silo serve` | `276.0 KiB` | `816.00 KiB` | `23208.00 KiB` (`22.66 MiB`) |
| `podman system service` | `220.0 KiB` | `900.00 KiB` | `62040.00 KiB` (`60.59 MiB`) |

_Note: Podman full-tree `VmRSS` explicitly sums `podman system service` + every container's `conmon` parent + every container PID (deduplicated) so detached `conmon` processes are not undercounted._

## 4. Concurrent HTTP Burst (`10x` parallel, median of `3` trials)

| Runtime | `10x true` Wall (ms) | Throughput (req/s) | Burst Failures | `10x sleep 3` Wall (ms) | Total Host `VmRSS` (Server + All Containers) |
| :--- | ---: | ---: | ---: | ---: | ---: |
| `silo serve` | 1400.49 | 7.14 | 0 | 3610.09 | `112.89 MiB` (`115604.00 KiB`) |
| `podman system service` | 6677.91 | 1.50 | 0 | 7883.10 | `125.73 MiB` (`128752.00 KiB`) |

## 5. Post-Burst Cleanup Verification

| Check | Leftover Count |
| :--- | ---: |
| Silo state JSON files (`/tmp/silo-headless-bench-ntureY/silo-rt/state`) | 0 |
| Silo overlay instance dirs (`/tmp/silo-headless-bench-ntureY/silo-rt/instances`) | 0 |
| Podman benchmark containers (`silo-hbench-*`) | 0 |

## 6. Methodology, Fairness & Known Limitations

- **Structural API difference:** `silo serve` exposes a single-call ephemeral endpoint (`POST /api/run`) that creates, executes, captures stdout/stderr, and cleans up in 1 HTTP round-trip. Podman's libpod REST API has no single-call `run`, requiring 4 sequential HTTP calls (5 when fetching `/logs`). Both total latency and per-phase Podman latency are reported above.
- **Transport difference:** `silo serve` listens on TCP loopback (`127.0.0.1`); `podman system service` listens on a Unix domain socket. TCP adds a small loopback framing overhead compared to Unix sockets.
- **Security posture parity:** Both runtimes were configured with isolated/private network namespaces, `64 MiB` memory limits, and `50` PID limits. Silo additionally enables its built-in capability drop, `no_new_privs`, and seccomp-bpf denylist by default; Podman applies its default OCI seccomp/capability profile.
- **Scope & feature differences:** Podman is a full OCI-compliant container engine (registries, volumes, pods, Compose, multi-arch image management, systemd integration, CNI/netavark, `conmon` ~2 MiB detached monitor). Silo is a minimal single-binary sandbox focused on fast ephemeral code execution.
- **Hardware / virtualization caveat:** Measured inside a Linux VM without `/dev/kvm`, so KVM/microVM comparisons (e.g., QEMU/Firecracker) are intentionally excluded rather than inflating results with software emulation.
- **Docker:** Not installed on this host, so not benchmarked here.
- **Single-image scope:** Only Alpine `3.21` is compared head-to-head because `docker.io/library/python` / `node` are not pre-pulled in Podman on this host.
