# Silo CLI Benchmark Report

- **Run ID:** `cli-20261219T162823Z-047215e-98315e`
- **Timestamp (UTC):** `2026-12-19T16:28:23Z`
- **Commit:** `047215ef6d85778c17cfe01c7ee39b131e559eb8` (dirty: `True`)
- **Binary SHA-256:** `385686e6b422726657d40199a39c8a13e1869e7c0e8b0c8f28eb15bc96c0e0fb` (`9707680` bytes, `static`)
- **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=ba55643a62c12ba2c02a1d9cb38fb25c4fa5151c, vcs.time=2026-12-19T09:08:04Z, vcs.modified=true`
- **Go:** `/home/codegrey/silo/silo: go1.27.4`
- **Host:** `6.8.0-149-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73 GiB` RAM
- **Schedule:** seed `20261219`, `5` warmups, `100` interleaved attempts per engine/workload
- **Symmetric limits:** `64 MiB` (`67108864 B`), `50` PIDs, `1.0` CPU (`100000 100000`), network `isolated`

> **Warning:** working tree was dirty (`M scripts/bench.sh, M scripts/bench_headless.sh`).

## 1. Environment, Image Cache & Limit Verification

- **`podman`**: version=`podman version 4.9.3`, alpine=`3.21.10`, storage=`overlay`, cache_hit=`True`, notes=cached (docker.io/library/alpine:3.21)
- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, alpine=`3.19.0`, storage=`overlayfs (kernel)`, cache_hit=`True`, notes=cached

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `podman` | `67108864` | `50` | `100000 100000` | `True` | `True` |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 2. Latency (Valid Successes Only, R7 Interpolation, P99 Suppressed for n < 1000)

| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `cached_cli` | `host_sh_echo` | 100 | 100 | 0 | 0 | 0.00% | 1.29 | 2.35 | 1.79 | 5.41 | null (n<1000) | 10.65 | 1.53 |
| `cached_cli` | `podman_alpine_echo` | 100 | 100 | 0 | 0 | 0.00% | 260.00 | 388.93 | 354.64 | 560.88 | null (n<1000) | 1136.46 | 131.25 |
| `cached_cli` | `silo_alpine_echo` | 100 | 100 | 0 | 0 | 0.00% | 98.74 | 154.87 | 131.99 | 290.07 | null (n<1000) | 344.40 | 56.35 |
| `cached_cli_init` | `silo_alpine_init_echo` | 100 | 100 | 0 | 0 | 0.00% | 104.51 | 153.34 | 133.05 | 248.78 | null (n<1000) | 350.00 | 47.64 |
| `cached_lang` | `silo_node_log` | 10 | 10 | 0 | 0 | 0.00% | 138.98 | 178.95 | 173.10 | 233.76 | null (n<1000) | 240.34 | 34.41 |
| `cached_lang` | `silo_python_print` | 10 | 10 | 0 | 0 | 0.00% | 114.22 | 170.81 | 156.79 | 261.85 | null (n<1000) | 304.99 | 57.93 |

## 3. Single Active Container Memory (Deduplicated PID Tree)

| Runtime | Trial | Verified Live | State Reg (ms) | Workload Ready (ms) | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `anon`/`file`/`kernel` (KiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| `silo` | 1 | `True` | 89.68 | 93.85 | 9.43 | 9.42 | 180.00 | `48.0/0.0/132.0` |
| `podman` | 1 | `True` | n/a | 205.43 | 44.79 | 39.58 | 232.00 | `0.0/0.0/0.0` |
| `silo` | 2 | `True` | 44.85 | 69.12 | 9.19 | 9.18 | 260.00 | `44.0/0.0/140.0` |
| `podman` | 2 | `True` | n/a | 277.24 | 44.81 | 39.60 | 224.00 | `0.0/0.0/0.0` |
| `silo` | 3 | `True` | 47.33 | 51.56 | 9.20 | 9.20 | 452.00 | `48.0/0.0/144.0` |
| `podman` | 3 | `True` | n/a | 202.79 | 44.43 | 39.22 | 224.00 | `48.0/0.0/176.0` |

## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)

| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | State Reg (ms) | All Ready (ms) | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) |
| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |
| 1 | `silo` | 1 | 1 | 1 | 0 | 2721.40 | 0.37 | 43.38 | 73.67 | `True` | 9.11 | 9.10 | 0.85 |
| 1 | `podman` | 1 | 1 | 1 | 0 | 2807.27 | 0.36 | n/a | 179.18 | `True` | 44.32 | 39.09 | 0.22 |
| 1 | `silo` | 2 | 1 | 1 | 0 | 3125.50 | 0.32 | 67.79 | 62.37 | `True` | 9.14 | 9.13 | 0.31 |
| 1 | `podman` | 2 | 1 | 1 | 0 | 2976.62 | 0.34 | n/a | 240.53 | `True` | 45.07 | 39.84 | 0.21 |
| 1 | `silo` | 3 | 1 | 1 | 0 | 2708.66 | 0.37 | 43.93 | 49.09 | `True` | 9.07 | 9.06 | 0.24 |
| 1 | `podman` | 3 | 1 | 1 | 0 | 2878.83 | 0.35 | n/a | 194.37 | `True` | 44.77 | 39.56 | 0.22 |
| 5 | `silo` | 1 | 5 | 5 | 0 | 2928.29 | 1.71 | 318.66 | 317.17 | `True` | 46.77 | 16.36 | 1.07 |
| 5 | `podman` | 1 | 5 | 5 | 0 | 5451.76 | 0.92 | n/a | 1655.24 | `True` | 223.83 | 81.41 | 1.13 |
| 5 | `silo` | 2 | 5 | 5 | 0 | 3048.26 | 1.64 | 293.12 | 423.54 | `True` | 47.16 | 16.60 | 1.06 |
| 5 | `podman` | 2 | 5 | 5 | 0 | 4843.18 | 1.03 | n/a | 1529.21 | `True` | 225.68 | 83.21 | 1.11 |
| 5 | `silo` | 3 | 5 | 5 | 0 | 3024.80 | 1.65 | 255.00 | 297.40 | `True` | 46.75 | 16.39 | 1.11 |
| 5 | `podman` | 3 | 5 | 5 | 0 | 5227.74 | 0.96 | n/a | 1423.13 | `True` | 224.71 | 81.65 | 1.09 |
| 10 | `silo` | 1 | 10 | 10 | 0 | 3264.04 | 3.06 | 561.14 | 601.06 | `True` | 93.14 | 24.56 | 2.04 |
| 10 | `podman` | 1 | 10 | 10 | 0 | 7928.52 | 1.26 | n/a | 3554.31 | `True` | 448.77 | 133.35 | 2.29 |
| 10 | `silo` | 2 | 10 | 10 | 0 | 3355.88 | 2.98 | 734.18 | 768.63 | `True` | 93.27 | 24.61 | 1.76 |
| 10 | `podman` | 2 | 10 | 10 | 0 | 7738.47 | 1.29 | n/a | 3753.31 | `True` | 449.63 | 133.25 | 2.21 |
| 10 | `silo` | 3 | 10 | 10 | 0 | 3267.02 | 3.06 | 650.13 | 639.73 | `True` | 93.70 | 24.93 | 1.73 |
| 10 | `podman` | 3 | 10 | 10 | 0 | 7019.75 | 1.42 | n/a | 3169.16 | `True` | 450.16 | 134.01 | 2.21 |

## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)

```json
{
  "before_recovery": {
    "external_containers": [],
    "silo_pids": [],
    "cgroups": [],
    "silo_state_files": [],
    "silo_instance_dirs": []
  },
  "after_recovery": {
    "external_containers": [],
    "silo_pids": [],
    "cgroups": [],
    "silo_state_files": [],
    "silo_instance_dirs": []
  }
}
```

## 6. Methodology & Disclosure

- Cached-image executions are explicitly separated from cold image provisioning (`BENCH_RUN_COLD=1` uses a fresh isolated `HOME`).
- All sequential workloads are interleaved using a deterministic seeded PRNG (`BENCH_SEED`) after symmetric warmups.
- `P99` is reported as `null (n<1000)` in Markdown and `null` in CSV whenever valid sample count `< 1000`.
- `VmRSS` (counts shared read-only mappings per process), `Pss` (proportional set size from `smaps_rollup`), and cgroup `memory.current` are reported separately with deduplicated PIDs.
- State registration time (`state-*.json` appearing) is measured separately from workload readiness (container emitting its stdout marker).
- Only resources created and tracked by this run (exact container IDs, PIDs, cgroup dirs, isolated `SILO_RUNTIME_DIR`) are inspected and cleaned.
- Re-generate this report offline anytime with: `./scripts/bench.sh --regen docs/benchmarks/m01-v0.4.3-parity/runs/cli-20261219T162823Z-047215e-98315e`.
