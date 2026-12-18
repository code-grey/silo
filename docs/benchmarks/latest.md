# Silo Benchmark Report

- **Timestamp (UTC):** `2026-12-18T18:28:53Z`
- **Host Kernel:** `6.8.0-149-generic` (`x86_64`)
- **CPU:** `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs)
- **Host RAM:** `7.73 GiB`
- **Binary:** `8.57 MiB` (`static`)
- **Isolation overhead vs `/bin/sh -c true`:** `+96.35 ms` median

## 1. Execution & Boot Latency

| Workload | Runs | Fail | Min (ms) | Median (ms) | P95 (ms) | Max (ms) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `host_sh_exec` | 30 | 0 | 1.24 | 1.70 | 3.40 | 9.49 |
| `silo_alpine_minimal` | 30 | 0 | 80.00 | 98.05 | 139.12 | 153.90 |
| `silo_alpine_init_limits` | 30 | 0 | 86.48 | 124.14 | 189.71 | 196.16 |
| `silo_python_print` | 10 | 0 | 107.55 | 169.45 | 202.86 | 205.70 |
| `silo_node_log` | 10 | 0 | 118.18 | 163.88 | 249.63 | 298.13 |
| `podman_alpine_true` | 20 | 0 | 267.31 | 311.36 | 340.52 | 344.78 |

## 2. Idle Container Memory Footprint (`alpine`, `sleep`)

| Runtime | Cgroup `memory.current` | Cgroup `memory.peak` | `anon` / `file` / `kernel` | Child `VmRSS` | Parent/Monitor `VmRSS` |
| :--- | ---: | ---: | ---: | ---: | ---: |
| `silo` (supervisor `VmHWM=7936 KiB`) | `448.0 KiB` | `2048.0 KiB` | `52.0` / `0.0` / `132.0 KiB` | `880 KiB` | `7936 KiB` |
| `podman` (e.g. `conmon`/shim parent) | `224.0 KiB` | `424.0 KiB` | `52.0` / `0.0` / `176.0 KiB` | `864 KiB` | `2104 KiB` |

_Note: `VmRSS` counts shared read-only libc/binary mappings per process; cgroup `memory.current` reflects kernel-charged memory per container._

## 3. Concurrent Density (10/10 Alpine Containers Running Simultaneously)

| Metric | Value |
| :--- | ---: |
| Total cgroup RAM (`memory.current` sum) | `1.37 MiB` |
| Average cgroup RAM per container | `140.4 KiB` |
| Total child `VmRSS` sum (includes shared RO pages) | `8.01 MiB` |
| Total host supervisor `VmRSS` sum | `79.50 MiB` |
| Pure spawn-to-ready wall time (excludes settle sleep) | `695.1 ms` |

## 4. Head-to-Head Stack & Foreground Comparison

### Binary Stack Footprint on Disk

| Runtime | Binaries | Total Size | Included Binaries |
| :--- | ---: | ---: | :--- |
| `silo` | 1 | `8.57 MiB` | silo |
| `podman` | 8 | `36.50 MiB` | podman (35.6 MiB), conmon (0.1 MiB), crun (0.4 MiB), slirp4netns (0.1 MiB), fuse-overlayfs (0.1 MiB), newuidmap (0.0 MiB), newgidmap (0.0 MiB), pasta (0.2 MiB) |

### Foreground Attached Memory (`run` + `sleep 3`, Full Process Tree `VmRSS`)

| Runtime | Process Tree `VmRSS` | Processes in Tree |
| :--- | ---: | ---: |
| `silo` | `8.62 MiB` (`8824 KiB`) | 2 |
| `podman` | `45.60 MiB` (`46696 KiB`) | 2 |

### 10-Container Concurrent Burst (`true` & `sleep 3`)

| Runtime | 10× `true` Wall Time | 10× `sleep 3` Tree `VmRSS` | 10× `sleep 3` Wall Time |
| :--- | ---: | ---: | ---: |
| `silo` | `1188.1 ms` | `88.37 MiB` | `3597.9 ms` |
| `podman` | `6771.6 ms` | `405.63 MiB` | `7746.4 ms` |

_Scope: Section 4 compares foreground attached execution (`silo run` vs. `podman run --rm`)._

## 5. External Runtime Hooks

- docker: not installed on this host
- podman: benchmarked using `docker.io/library/alpine:3.21` (pre-pulled before timing)
