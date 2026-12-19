# Silo CLI Benchmark Report

- **Run ID:** `cli-20261219T165752Z-6234473-78728a`
- **Timestamp (UTC):** `2026-12-19T16:57:52Z`
- **Commit:** `6234473ba19ec0761edf11670c3e38274043e034` (dirty: `False`)
- **Binary SHA-256:** `385686e6b422726657d40199a39c8a13e1869e7c0e8b0c8f28eb15bc96c0e0fb` (`9707680` bytes, `static`)
- **Build flags:** `-buildmode=exe, -compiler=gc, -ldflags="-s -w", DefaultGODEBUG=tracebacklabels=0,x509sslcertoverrideplatform=0, CGO_ENABLED=0, GOARCH=amd64, GOOS=linux, GOAMD64=v1, vcs=git, vcs.revision=ba55643a62c12ba2c02a1d9cb38fb25c4fa5151c, vcs.time=2026-12-19T09:08:04Z, vcs.modified=true`
- **Go:** `/home/codegrey/silo/silo: go1.27.4`
- **Host:** `6.8.0-149-generic` (`x86_64`), `13th Gen Intel(R) Core(TM) i7-13700H` (12 vCPUs), `7.73 GiB` RAM
- **Schedule:** seed `20261219`, `5` warmups, `100` interleaved attempts per engine/workload
- **Symmetric limits:** `64 MiB` (`67108864 B`), `50` PIDs, `1.0` CPU (`100000 100000`), network `isolated`

## 1. Environment, Image Cache & Limit Verification

- **`podman`**: version=`podman version 4.9.3`, alpine=`3.21.10`, storage=`overlay`, cache_hit=`True`, notes=cached (docker.io/library/alpine:3.21)
- **`silo`**: version=`Silo Container Runtime v0.4.3 (linux/amd64)`, alpine=`3.21.3`, storage=`overlayfs (kernel)`, cache_hit=`True`, notes=cached

| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `podman` | `67108864` | `50` | `100000 100000` | `True` | `True` |
| `silo` | `67108864` | `50` | `100000 100000` | `True` | `True` |

## 2. Latency (Valid Successes Only, R7 Interpolation, P99 Suppressed for n < 1000)

| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `cached_cli` | `host_sh_echo` | 100 | 100 | 0 | 0 | 0.00% | 1.44 | 2.12 | 1.81 | 4.28 | null (n<1000) | 10.08 | 1.09 |
| `cached_cli` | `podman_alpine_echo` | 100 | 100 | 0 | 0 | 0.00% | 273.03 | 385.43 | 359.89 | 583.42 | null (n<1000) | 1123.92 | 105.23 |
| `cached_cli` | `silo_alpine_echo` | 100 | 100 | 0 | 0 | 0.00% | 106.42 | 162.77 | 146.44 | 259.05 | null (n<1000) | 327.61 | 47.16 |
| `cached_cli_init` | `silo_alpine_init_echo` | 100 | 100 | 0 | 0 | 0.00% | 113.01 | 172.17 | 151.48 | 269.05 | null (n<1000) | 364.26 | 51.25 |
| `cached_lang` | `silo_node_log` | 10 | 10 | 0 | 0 | 0.00% | 148.29 | 166.05 | 159.01 | 207.54 | null (n<1000) | 236.17 | 25.86 |
| `cached_lang` | `silo_python_print` | 10 | 10 | 0 | 0 | 0.00% | 118.65 | 190.50 | 188.63 | 282.18 | null (n<1000) | 300.51 | 65.20 |

## 3. Single Active Container Memory (Deduplicated PID Tree)

| Runtime | Trial | Verified Live | State Reg (ms) | Workload Ready (ms) | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `anon`/`file`/`kernel` (KiB) |
| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| `silo` | 1 | `True` | 45.69 | 51.58 | 9.28 | 4.36 | 444.00 | `48.0/0.0/140.0` |
| `podman` | 1 | `True` | n/a | 200.87 | 44.73 | 39.49 | 224.00 | `0.0/0.0/0.0` |
| `silo` | 2 | `True` | 47.04 | 42.60 | 9.29 | 4.39 | 296.00 | `48.0/0.0/140.0` |
| `podman` | 2 | `True` | n/a | 1064.68 | 44.26 | 39.09 | 216.00 | `0.0/0.0/0.0` |
| `silo` | 3 | `True` | 106.33 | 97.27 | 9.23 | 4.35 | 136.00 | `48.0/0.0/88.0` |
| `podman` | 3 | `True` | n/a | 240.13 | 44.68 | 39.51 | 228.00 | `0.0/0.0/0.0` |

## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)

| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | State Reg (ms) | All Ready (ms) | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) |
| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |
| 1 | `silo` | 1 | 1 | 1 | 0 | 2741.94 | 0.36 | 94.42 | 102.14 | `True` | 9.25 | 4.34 | 0.54 |
| 1 | `podman` | 1 | 1 | 1 | 0 | 2846.12 | 0.35 | n/a | 198.43 | `True` | 45.37 | 40.14 | 0.22 |
| 1 | `silo` | 2 | 1 | 1 | 0 | 2712.07 | 0.37 | 41.99 | 36.53 | `True` | 9.30 | 4.34 | 0.60 |
| 1 | `podman` | 2 | 1 | 1 | 0 | 3025.46 | 0.33 | n/a | 276.66 | `True` | 44.40 | 39.17 | 0.22 |
| 1 | `silo` | 3 | 1 | 1 | 0 | 2739.42 | 0.37 | 63.57 | 61.33 | `True` | 9.29 | 4.36 | 0.48 |
| 1 | `podman` | 3 | 1 | 1 | 0 | 3122.86 | 0.32 | n/a | 395.32 | `True` | 44.65 | 39.42 | 0.23 |
| 5 | `silo` | 1 | 5 | 5 | 0 | 2875.96 | 1.74 | 223.04 | 217.13 | `True` | 46.83 | 13.78 | 0.94 |
| 5 | `podman` | 1 | 5 | 5 | 0 | 5786.94 | 0.86 | n/a | 2256.65 | `True` | 224.36 | 81.67 | 1.18 |
| 5 | `silo` | 2 | 5 | 5 | 0 | 3030.40 | 1.65 | 425.18 | 407.50 | `True` | 47.21 | 14.17 | 1.27 |
| 5 | `podman` | 2 | 5 | 5 | 0 | 6265.05 | 0.80 | n/a | 2460.54 | `True` | 223.81 | 80.36 | 1.10 |
| 5 | `silo` | 3 | 5 | 5 | 0 | 3362.87 | 1.49 | 744.13 | 749.20 | `True` | 47.73 | 14.46 | 0.89 |
| 5 | `podman` | 3 | 5 | 5 | 0 | 5906.27 | 0.85 | n/a | 2377.80 | `True` | 225.07 | 81.85 | 1.09 |
| 10 | `silo` | 1 | 10 | 10 | 0 | 3352.13 | 2.98 | 674.31 | 764.03 | `True` | 94.70 | 23.75 | 2.16 |
| 10 | `podman` | 1 | 10 | 10 | 0 | 8241.53 | 1.21 | n/a | 3626.27 | `True` | 448.18 | 132.17 | 2.23 |
| 10 | `silo` | 2 | 10 | 10 | 0 | 3484.92 | 2.87 | 734.72 | 797.27 | `True` | 94.74 | 23.57 | 1.68 |
| 10 | `podman` | 2 | 10 | 10 | 0 | 9891.65 | 1.01 | n/a | 4874.06 | `True` | 209.24 | 78.98 | 1.55 |
| 10 | `silo` | 3 | 10 | 10 | 0 | 3140.33 | 3.18 | 548.69 | 541.57 | `True` | 94.69 | 23.41 | 1.84 |
| 10 | `podman` | 3 | 10 | 10 | 0 | 8077.79 | 1.24 | n/a | 3767.86 | `True` | 448.23 | 132.33 | 2.20 |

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
- Re-generate this report offline anytime with: `./scripts/bench.sh --regen docs/benchmarks/m02-alpine-3.21-parity/runs/cli-20261219T165752Z-6234473-78728a`.
