#!/usr/bin/env bash
set -euo pipefail

# Silo CLI Benchmark Harness (v2 — audit-hardened, reproducible, offline-regenerable)
# Preserves historical reports under docs/benchmarks/latest.{md,csv}.
# Writes every run to a unique immutable directory under docs/benchmarks/runs/cli-*/.
#
# Usage:
#   ./scripts/bench.sh
#   ./scripts/bench.sh --regen docs/benchmarks/runs/cli-...
#
# Key env overrides:
#   SILO_BIN=./silo                    BENCH_RUNS=100          BENCH_WARMUP=5
#   BENCH_SEED=20261219                BENCH_LANG_RUNS=10      BENCH_RUN_COLD=0
#   BENCH_IDLE_TRIALS=3                BENCH_BURST_TRIALS=3    BENCH_CONCURRENCY_LEVELS=1,5,10
#   BENCH_MEM_MIB=64                   BENCH_PIDS=50           BENCH_CPUS=1
#   BENCH_TIMEOUT_SEC=15               EXPECTED_SILO_SHA256="" BENCH_OUT_DIR=docs/benchmarks

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
REGEN_DIR=""

while [ $# -gt 0 ]; do
  case "$1" in
    --regen)
      [ $# -ge 2 ] || { echo "[ERROR] --regen requires a run directory" >&2; exit 1; }
      REGEN_DIR="$2"
      shift 2
      ;;
    --expected-sha256)
      [ $# -ge 2 ] || { echo "[ERROR] --expected-sha256 requires a hex digest" >&2; exit 1; }
      EXPECTED_SILO_SHA256="$2"
      shift 2
      ;;
    -h|--help)
      echo "Usage: $0 [--regen <run_dir>] [--expected-sha256 <hex>]"
      exit 0
      ;;
    *)
      echo "[ERROR] Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

if [ -z "$REGEN_DIR" ] && [ ! -x "$BIN" ]; then
  echo "[ERROR] Silo binary not found at $BIN. Build it first." >&2
  exit 1
fi

mkdir -p "$OUT_DIR/runs"

python3 - "$REPO_ROOT" "$BIN" "$OUT_DIR" "$REGEN_DIR" <<'PYEOF'
import csv
import datetime
import glob
import hashlib
import json
import math
import os
import platform
import random
import shutil
import statistics
import subprocess
import sys
import tempfile
import threading
import time
import uuid

repo_root, bin_path, out_dir, regen_dir = sys.argv[1:]

RUNS = int(os.environ.get("BENCH_RUNS", "100"))
WARMUP = int(os.environ.get("BENCH_WARMUP", "5"))
SEED = int(os.environ.get("BENCH_SEED", "20261219"))
LANG_RUNS = int(os.environ.get("BENCH_LANG_RUNS", "10"))
RUN_COLD = os.environ.get("BENCH_RUN_COLD", "0") == "1"
IDLE_TRIALS = int(os.environ.get("BENCH_IDLE_TRIALS", "3"))
BURST_TRIALS = int(os.environ.get("BENCH_BURST_TRIALS", "3"))
CONC_LEVELS = [int(x.strip()) for x in os.environ.get("BENCH_CONCURRENCY_LEVELS", "1,5,10").split(",") if x.strip()]
MEM_MIB = int(os.environ.get("BENCH_MEM_MIB", "64"))
MEM_BYTES = MEM_MIB * 1024 * 1024
PIDS_LIMIT = int(os.environ.get("BENCH_PIDS", "50"))
CPUS_LIMIT = float(os.environ.get("BENCH_CPUS", "1"))
CPU_QUOTA_STR = f"{max(1000, int(CPUS_LIMIT * 100000))} 100000"
TIMEOUT_SEC = float(os.environ.get("BENCH_TIMEOUT_SEC", "15"))
EXPECTED_SHA = os.environ.get("EXPECTED_SILO_SHA256", "").strip().lower()
EXT_IMAGE = os.environ.get("EXT_IMAGE", "docker.io/library/alpine:3.21")


def utc_now():
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def run_capture(cmd, env=None, timeout=15):
    try:
        r = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env, timeout=timeout)
        return r.returncode, r.stdout, r.stderr, False
    except subprocess.TimeoutExpired:
        return -1, "", "timeout", True
    except OSError as exc:
        return -1, "", str(exc), False


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def r7_percentile(sorted_vals, p):
    n = len(sorted_vals)
    if n == 0:
        return None
    k = (n - 1) * p
    f = math.floor(k)
    c = min(f + 1, n - 1)
    if f == c:
        return sorted_vals[f]
    return sorted_vals[f] + (sorted_vals[c] - sorted_vals[f]) * (k - f)


def calc_stats(vals):
    if not vals:
        return {
            "n": 0,
            "min_ms": None,
            "mean_ms": None,
            "p50_ms": None,
            "p95_ms": None,
            "p99_ms": None,
            "max_ms": None,
            "stddev_ms": None,
        }
    s = sorted(vals)
    n = len(s)
    mean = sum(s) / n
    sd = math.sqrt(sum((x - mean) ** 2 for x in s) / (n - 1)) if n > 1 else 0.0
    p99 = r7_percentile(s, 0.99) if n >= 1000 else None
    return {
        "n": n,
        "min_ms": round(s[0], 3),
        "mean_ms": round(mean, 3),
        "p50_ms": round(r7_percentile(s, 0.50), 3),
        "p95_ms": round(r7_percentile(s, 0.95), 3),
        "p99_ms": round(p99, 3) if p99 is not None else None,
        "max_ms": round(s[-1], 3),
        "stddev_ms": round(sd, 3),
    }


def fmt_num(v, digits=2):
    if v is None:
        return "null"
    return f"{v:.{digits}f}"


def fmt_md(v, digits=2, suffix=""):
    if v is None:
        return "null"
    return f"{v:.{digits}f}{suffix}"


def read_proc_status_kb(pid, field):
    try:
        with open(f"/proc/{pid}/status", "r") as f:
            prefix = field + ":"
            for line in f:
                if line.startswith(prefix):
                    parts = line.split()
                    if len(parts) >= 2 and parts[1].isdigit():
                        return int(parts[1])
    except OSError:
        return 0
    return 0


def read_smaps_pss_kb(pid):
    try:
        with open(f"/proc/{pid}/smaps_rollup", "r") as f:
            for line in f:
                if line.startswith("Pss:"):
                    parts = line.split()
                    if len(parts) >= 2 and parts[1].isdigit():
                        return int(parts[1])
    except OSError:
        return 0
    return 0


def read_int(path):
    try:
        with open(path, "r") as f:
            return int(f.read().strip())
    except (OSError, ValueError):
        return 0


def read_str(path):
    try:
        with open(path, "r") as f:
            return f.read().strip()
    except OSError:
        return ""


def read_kv(path):
    out = {}
    try:
        with open(path, "r") as f:
            for line in f:
                parts = line.strip().split()
                if len(parts) == 2:
                    try:
                        out[parts[0]] = int(parts[1])
                    except ValueError:
                        pass
    except OSError:
        pass
    return out


def read_cgroup_dir(pid):
    try:
        with open(f"/proc/{pid}/cgroup", "r") as f:
            for line in f:
                if line.startswith("0::"):
                    rel = line.strip().split("::", 1)[1].lstrip("/")
                    p = os.path.join("/sys/fs/cgroup", rel)
                    if os.path.isdir(p):
                        return p
    except OSError:
        pass
    return ""


def read_netns(pid):
    try:
        return os.readlink(f"/proc/{pid}/ns/net")
    except OSError:
        return ""


def pid_alive(pid):
    if not pid or pid <= 0:
        return False
    try:
        os.kill(pid, 0)
        return True
    except ProcessLookupError:
        return False
    except PermissionError:
        return True


def collect_tree_mem_kb(root_pids):
    """Deduplicated VmRSS and PSS across root_pids and all descendants."""
    seen = set()
    queue = [p for p in root_pids if p and p > 0]
    total_rss = 0
    total_pss = 0
    while queue:
        p = queue.pop()
        if p in seen:
            continue
        seen.add(p)
        total_rss += read_proc_status_kb(p, "VmRSS")
        total_pss += read_smaps_pss_kb(p)
        try:
            for tid in os.listdir(f"/proc/{p}/task"):
                with open(f"/proc/{p}/task/{tid}/children") as cf:
                    for tok in cf.read().split():
                        if tok.isdigit():
                            cp = int(tok)
                            if cp not in seen:
                                queue.append(cp)
        except OSError:
            pass
    return total_rss, total_pss, sorted(seen)


def collect_build_metadata():
    rc, full_sha, _, _ = run_capture(["git", "-C", repo_root, "rev-parse", "HEAD"])
    full_sha = full_sha.strip() if rc == 0 else "unknown"
    rc, porc, _, _ = run_capture(["git", "-C", repo_root, "status", "--porcelain", "--untracked-files=no"])
    dirty_files = [ln.strip() for ln in porc.splitlines() if ln.strip()] if rc == 0 else []
    git_dirty = len(dirty_files) > 0

    rc, govm, _, _ = run_capture(["go", "version", "-m", bin_path])
    build_flags = []
    go_ver = "unknown"
    if rc == 0:
        lines = govm.splitlines()
        if lines:
            go_ver = lines[0].strip()
        for ln in lines:
            s = ln.strip()
            if s.startswith("build\t"):
                build_flags.append(s.split("\t", 1)[1])

    rc, file_out, _, _ = run_capture(["file", bin_path])
    bin_type = "static" if (rc == 0 and "statically linked" in file_out) else "dynamic"

    cpu_model = "unknown"
    try:
        with open("/proc/cpuinfo") as f:
            for ln in f:
                if ln.startswith("model name"):
                    cpu_model = ln.split(":", 1)[1].strip()
                    break
    except OSError:
        pass
    mem_total_gib = 0.0
    try:
        with open("/proc/meminfo") as f:
            for ln in f:
                if ln.startswith("MemTotal:"):
                    mem_total_gib = int(ln.split()[1]) / (1024 * 1024)
                    break
    except OSError:
        pass

    bin_sha = sha256_file(bin_path)
    cross_check = {"expected_sha256": EXPECTED_SHA or None, "api_latest_sha256": None, "mismatch": False, "note": ""}
    if EXPECTED_SHA and bin_sha != EXPECTED_SHA:
        cross_check["mismatch"] = True
        cross_check["note"] = f"Expected SHA-256 {EXPECTED_SHA[:16]}... != binary {bin_sha[:16]}..."
    api_runs = sorted(glob.glob(os.path.join(out_dir, "runs", "api-*", "metadata.json")))
    if api_runs:
        try:
            with open(api_runs[-1]) as f:
                am = json.load(f)
            asha = am.get("binary_sha256")
            cross_check["api_latest_sha256"] = asha
            if asha and asha != bin_sha:
                cross_check["mismatch"] = True
                cross_check["note"] = (cross_check["note"] + "; " if cross_check["note"] else "") + (
                    f"Latest API run ({os.path.basename(os.path.dirname(api_runs[-1]))}) used SHA-256 {asha[:16]}..."
                )
        except (OSError, json.JSONDecodeError):
            pass

    return {
        "suite": "cli",
        "timestamp_utc": utc_now(),
        "git_commit_full": full_sha,
        "git_commit_short": full_sha[:7] if full_sha != "unknown" else "unknown",
        "git_dirty": git_dirty,
        "git_dirty_files": dirty_files,
        "binary_path": os.path.realpath(bin_path),
        "binary_size_bytes": os.path.getsize(bin_path),
        "binary_sha256": bin_sha,
        "binary_link_type": bin_type,
        "go_version": go_ver,
        "build_flags": build_flags,
        "kernel": platform.release(),
        "arch": platform.machine(),
        "cpu_count": os.cpu_count() or 0,
        "cpu_model": cpu_model,
        "mem_total_gib": round(mem_total_gib, 2),
        "seed": SEED,
        "warmup": WARMUP,
        "runs": RUNS,
        "lang_runs": LANG_RUNS,
        "run_cold": RUN_COLD,
        "idle_trials": IDLE_TRIALS,
        "burst_trials": BURST_TRIALS,
        "concurrency_levels": CONC_LEVELS,
        "limits": {
            "memory_mib": MEM_MIB,
            "memory_bytes": MEM_BYTES,
            "pids": PIDS_LIMIT,
            "cpus": CPUS_LIMIT,
            "cpu_max": CPU_QUOTA_STR,
            "network": "isolated",
            "timeout_sec": TIMEOUT_SEC,
        },
        "cross_suite_sha_check": cross_check,
    }


def write_report_from_run_dir(run_dir):
    with open(os.path.join(run_dir, "metadata.json")) as f:
        meta = json.load(f)
    attempts = []
    with open(os.path.join(run_dir, "attempts.csv"), newline="") as f:
        for row in csv.DictReader(f):
            attempts.append(row)
    memory_rows = []
    mem_path = os.path.join(run_dir, "memory.csv")
    if os.path.exists(mem_path):
        with open(mem_path, newline="") as f:
            for row in csv.DictReader(f):
                memory_rows.append(row)
    burst_rows = []
    burst_path = os.path.join(run_dir, "bursts.csv")
    if os.path.exists(burst_path):
        with open(burst_path, newline="") as f:
            for row in csv.DictReader(f):
                burst_rows.append(row)
    leftovers = {}
    lo_path = os.path.join(run_dir, "leftovers.json")
    if os.path.exists(lo_path):
        with open(lo_path) as f:
            leftovers = json.load(f)

    # Group sequential attempts by (phase_group, workload)
    groups = {}
    for row in attempts:
        key = (row["phase_group"], row["workload"])
        groups.setdefault(key, []).append(row)

    summary_rows = []
    for (grp, wl), rows in sorted(groups.items()):
        total = len(rows)
        ok_rows = [r for r in rows if r["status"] == "ok"]
        timeouts = sum(1 for r in rows if r["status"] == "timeout")
        fails = total - len(ok_rows)
        valid_ms = [float(r["total_ms"]) for r in ok_rows if r["total_ms"] != ""]
        st = calc_stats(valid_ms)
        summary_rows.append({
            "phase_group": grp,
            "workload": wl,
            "attempts": total,
            "valid_ok": len(ok_rows),
            "failures": fails,
            "timeouts": timeouts,
            "failure_rate_pct": round((fails / total) * 100.0, 2) if total else None,
            **st,
        })

    sum_path = os.path.join(run_dir, "summary.csv")
    sum_fields = ["phase_group", "workload", "attempts", "valid_ok", "failures", "timeouts", "failure_rate_pct",
                  "min_ms", "mean_ms", "p50_ms", "p95_ms", "p99_ms", "max_ms", "stddev_ms"]
    with open(sum_path, "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=sum_fields, extrasaction="ignore")
        w.writeheader()
        for r in summary_rows:
            w.writerow({k: ("null" if v is None else v) for k, v in r.items()})

    xchk = meta.get("cross_suite_sha_check", {})
    md = [
        "# Silo CLI Benchmark Report",
        "",
        f"- **Run ID:** `{os.path.basename(run_dir)}`",
        f"- **Timestamp (UTC):** `{meta['timestamp_utc']}`",
        f"- **Commit:** `{meta['git_commit_full']}` (dirty: `{meta['git_dirty']}`)",
        f"- **Binary SHA-256:** `{meta['binary_sha256']}` (`{meta['binary_size_bytes']}` bytes, `{meta['binary_link_type']}`)",
        f"- **Build flags:** `{', '.join(meta.get('build_flags', [])) or 'unknown'}`",
        f"- **Go:** `{meta.get('go_version', 'unknown')}`",
        f"- **Host:** `{meta['kernel']}` (`{meta['arch']}`), `{meta['cpu_model']}` ({meta['cpu_count']} vCPUs), `{meta['mem_total_gib']} GiB` RAM",
        f"- **Schedule:** seed `{meta['seed']}`, `{meta['warmup']}` warmups, `{meta['runs']}` interleaved attempts per engine/workload",
        f"- **Symmetric limits:** `{meta['limits']['memory_mib']} MiB` (`{meta['limits']['memory_bytes']} B`), `{meta['limits']['pids']}` PIDs, `{meta['limits']['cpus']}` CPU (`{meta['limits']['cpu_max']}`), network `{meta['limits']['network']}`",
        "",
    ]
    if meta.get("git_dirty"):
        md.extend([f"> **Warning:** working tree was dirty (`{', '.join(meta.get('git_dirty_files', []))}`).", ""])
    if xchk.get("mismatch"):
        md.extend([f"> **Warning (binary mismatch):** {xchk.get('note', '')}", ""])

    md.extend(["## 1. Environment, Image Cache & Limit Verification", ""])
    for name, info in sorted(meta.get("engines", {}).items()):
        md.append(f"- **`{name}`**: version=`{info.get('version', 'unknown')}`, alpine=`{info.get('alpine_release', 'unknown')}`, storage=`{info.get('storage_driver', 'n/a')}`, cache_hit=`{info.get('cache_verified')}`, notes={info.get('note', 'ok')}")
    md.append("")
    if meta.get("limit_checks"):
        md.extend(["| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |", "| :--- | :--- | :--- | :--- | :--- | :--- |"])
        for eng, chk in sorted(meta["limit_checks"].items()):
            md.append(f"| `{eng}` | `{chk.get('memory_max')}` | `{chk.get('pids_max')}` | `{chk.get('cpu_max')}` | `{chk.get('netns_isolated')}` | `{chk.get('ok')}` |")
        md.append("")

    md.extend([
        "## 2. Latency (Valid Successes Only, R7 Interpolation, P99 Suppressed for n < 1000)",
        "",
        "| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |",
        "| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
    ])
    for r in summary_rows:
        p99_str = f"null (n<{1000})" if (r["p99_ms"] is None and r["valid_ok"] > 0 and r["valid_ok"] < 1000) else fmt_md(r["p99_ms"])
        md.append(
            f"| `{r['phase_group']}` | `{r['workload']}` | {r['attempts']} | {r['valid_ok']} | {r['failures']} | {r['timeouts']} | "
            f"{fmt_md(r['failure_rate_pct'], 2, '%')} | {fmt_md(r['min_ms'])} | {fmt_md(r['mean_ms'])} | "
            f"{fmt_md(r['p50_ms'])} | {fmt_md(r['p95_ms'])} | {p99_str} | {fmt_md(r['max_ms'])} | {fmt_md(r['stddev_ms'])} |"
        )
    md.append("")

    if memory_rows:
        md.extend([
            "## 3. Single Active Container Memory (Deduplicated PID Tree)",
            "",
            "| Runtime | Trial | Verified Live | State Reg (ms) | Workload Ready (ms) | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup `memory.current` (KiB) | `anon`/`file`/`kernel` (KiB) |",
            "| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | :--- |",
        ])
        for m in memory_rows:
            def fopt(k):
                return "n/a" if m.get(k, "") in ("", "null", "None") else f"{float(m[k]):.2f}"
            md.append(
                f"| `{m['runtime']}` | {m['trial']} | `{m['verified_live']}` | {fopt('state_registration_ms')} | "
                f"{fopt('workload_readiness_ms')} | {fopt('tree_rss_mib')} | {fopt('tree_pss_mib')} | "
                f"{fopt('cgroup_current_kib')} | `{m.get('anon_kib','null')}/{m.get('file_kib','null')}/{m.get('kernel_kib','null')}` |"
            )
        md.append("")

    if burst_rows:
        md.extend([
            "## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)",
            "",
            "| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | State Reg (ms) | All Ready (ms) | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (MiB) |",
            "| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |",
        ])
        for b in burst_rows:
            def fopt(k):
                return "n/a" if b.get(k, "") in ("", "null", "None") else f"{float(b[k]):.2f}"
            md.append(
                f"| {b['concurrency']} | `{b['runtime']}` | {b['trial']} | {b['attempts']} | {b['successes']} | {b['failures']} | "
                f"{fopt('elapsed_ms')} | {fopt('jobs_per_sec')} | {fopt('state_registration_ms')} | {fopt('workload_readiness_ms')} | "
                f"`{b['verified_overlap']}` | {fopt('tree_rss_mib')} | {fopt('tree_pss_mib')} | {fopt('cgroup_sum_mib')} |"
            )
        md.append("")

    md.extend([
        "## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)",
        "",
        "```json",
        json.dumps(leftovers, indent=2),
        "```",
        "",
        "## 6. Methodology & Disclosure",
        "",
        "- Cached-image executions are explicitly separated from cold image provisioning (`BENCH_RUN_COLD=1` uses a fresh isolated `HOME`).",
        "- All sequential workloads are interleaved using a deterministic seeded PRNG (`BENCH_SEED`) after symmetric warmups.",
        "- `P99` is reported as `null (n<1000)` in Markdown and `null` in CSV whenever valid sample count `< 1000`.",
        "- `VmRSS` (counts shared read-only mappings per process), `Pss` (proportional set size from `smaps_rollup`), and cgroup `memory.current` are reported separately with deduplicated PIDs.",
        "- State registration time (`state-*.json` appearing) is measured separately from workload readiness (container emitting its stdout marker).",
        "- Only resources created and tracked by this run (exact container IDs, PIDs, cgroup dirs, isolated `SILO_RUNTIME_DIR`) are inspected and cleaned.",
        "- Re-generate this report offline anytime with: `./scripts/bench.sh --regen " + run_dir + "`.",
        "",
    ])

    with open(os.path.join(run_dir, "report.md"), "w") as f:
        f.write("\n".join(md))


if regen_dir:
    write_report_from_run_dir(regen_dir)
    print(f"Regenerated {regen_dir}/report.md and summary.csv offline.")
    sys.exit(0)

meta = collect_build_metadata()
run_id = f"cli-{datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%SZ')}-{meta['git_commit_short']}-{uuid.uuid4().hex[:6]}"
run_dir = os.path.join(out_dir, "runs", run_id)
os.makedirs(run_dir, exist_ok=True)

tmp_rt = tempfile.mkdtemp(prefix="silo-cli-bench-")
silo_env = os.environ.copy()
silo_env["SILO_RUNTIME_DIR"] = tmp_rt
host_netns = read_netns(os.getpid())

tracked_podman_ids = []
tracked_silo_pids = []
tracked_cgroups = []

engines = {}
limit_checks = {}

# Verify Silo image cache hit + Alpine version
rc, img_out, _, _ = run_capture([bin_path, "images"], env=silo_env)
silo_cache_ok = (rc == 0) and any(ln.startswith("alpine ") and "Valid" in ln for ln in img_out.splitlines())
rc, ver_out, _, _ = run_capture([bin_path, "version"], env=silo_env)
silo_ver = ver_out.splitlines()[0].strip() if rc == 0 and ver_out.splitlines() else "unknown"
rc, alp_out, _, _ = run_capture([bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "/bin/sh", "-c", "cat /etc/alpine-release"], env=silo_env)
silo_alpine = alp_out.strip() if rc == 0 else "unknown"
engines["silo"] = {"version": silo_ver, "alpine_release": silo_alpine, "storage_driver": "overlayfs (kernel)", "cache_verified": silo_cache_ok, "note": "cached" if silo_cache_ok else "missing alpine cache"}

# Verify Podman / Docker availability, pre-pulled cache, version, storage driver, Alpine version
ext_tools = []
for tool in ("podman", "docker"):
    if not shutil.which(tool):
        continue
    rc, tv, _, _ = run_capture([tool, "--version"])
    tver = tv.strip() if rc == 0 else "unknown"
    rc, drv, _, _ = run_capture([tool, "info", "--format", "{{.Store.GraphDriverName}}"])
    tdrv = drv.strip() if rc == 0 else "unknown"
    rc, _, _, _ = run_capture([tool, "image", "exists", EXT_IMAGE])
    cached = (rc == 0)
    if not cached:
        engines[tool] = {"version": tver, "alpine_release": "unknown", "storage_driver": tdrv, "cache_verified": False, "note": f"{EXT_IMAGE} not pre-pulled; skipped"}
        continue
    rc, alp, _, _ = run_capture([tool, "run", "--rm", "--network=none", f"--memory={MEM_MIB}m", f"--pids-limit={PIDS_LIMIT}", f"--cpus={CPUS_LIMIT}", EXT_IMAGE, "/bin/sh", "-c", "cat /etc/alpine-release"])
    talp = alp.strip() if rc == 0 else "unknown"
    engines[tool] = {"version": tver, "alpine_release": talp, "storage_driver": tdrv, "cache_verified": True, "note": f"cached ({EXT_IMAGE})"}
    ext_tools.append(tool)

meta["engines"] = engines


def verify_silo_limits():
    p = subprocess.Popen(
        [bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "-t", "10s", "/bin/sh", "-c", "echo READY; sleep 2"],
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, env=silo_env,
    )
    tracked_silo_pids.append(p.pid)
    chk = {"memory_max": None, "pids_max": None, "cpu_max": None, "netns_isolated": None, "ok": False}
    state_dir = os.path.join(tmp_rt, "state")
    deadline = time.monotonic() + 8.0
    while time.monotonic() < deadline:
        if os.path.isdir(state_dir):
            files = [f for f in os.listdir(state_dir) if f.endswith(".json")]
            if files:
                try:
                    with open(os.path.join(state_dir, files[0])) as f:
                        st = json.load(f)
                    cg = st.get("cgroup_dir", "")
                    cpid = st.get("pid", 0)
                    if cg:
                        tracked_cgroups.append(cg)
                    chk["memory_max"] = read_str(os.path.join(cg, "memory.max"))
                    chk["pids_max"] = read_str(os.path.join(cg, "pids.max"))
                    chk["cpu_max"] = read_str(os.path.join(cg, "cpu.max"))
                    chk["netns_isolated"] = (read_netns(cpid) not in ("", host_netns))
                    chk["ok"] = (
                        chk["memory_max"] == str(MEM_BYTES)
                        and chk["pids_max"] == str(PIDS_LIMIT)
                        and chk["cpu_max"] == CPU_QUOTA_STR
                        and chk["netns_isolated"] is True
                    )
                    break
                except (OSError, json.JSONDecodeError):
                    pass
        time.sleep(0.03)
    try:
        p.wait(timeout=12)
    except subprocess.TimeoutExpired:
        p.kill()
        p.wait()
    return chk


def verify_ext_limits(tool):
    cname = f"silo-cli-chk-{uuid.uuid4().hex[:8]}"
    chk = {"memory_max": None, "pids_max": None, "cpu_max": None, "netns_isolated": None, "ok": False}
    rc, cid, _, _ = run_capture([
        tool, "run", "-d", "--name", cname, "--network=none",
        f"--memory={MEM_MIB}m", f"--pids-limit={PIDS_LIMIT}", f"--cpus={CPUS_LIMIT}",
        EXT_IMAGE, "/bin/sh", "-c", "sleep 4",
    ])
    if rc != 0 or not cid.strip():
        return chk
    cid = cid.strip()
    tracked_podman_ids.append((tool, cid))
    try:
        time.sleep(0.4)
        rc, pid_s, _, _ = run_capture([tool, "inspect", "-f", "{{.State.Pid}}", cid])
        cpid = int(pid_s.strip()) if rc == 0 and pid_s.strip().isdigit() else 0
        cg = read_cgroup_dir(cpid) if cpid else ""
        if cg:
            tracked_cgroups.append(cg)
        chk["memory_max"] = read_str(os.path.join(cg, "memory.max"))
        chk["pids_max"] = read_str(os.path.join(cg, "pids.max"))
        chk["cpu_max"] = read_str(os.path.join(cg, "cpu.max"))
        chk["netns_isolated"] = (read_netns(cpid) not in ("", host_netns))
        chk["ok"] = (
            chk["memory_max"] == str(MEM_BYTES)
            and chk["pids_max"] == str(PIDS_LIMIT)
            and chk["cpu_max"] == CPU_QUOTA_STR
            and chk["netns_isolated"] is True
        )
    finally:
        run_capture([tool, "rm", "-f", cid])
    return chk


print("[1/5] Verifying effective resource limits & Alpine versions...")
limit_checks["silo"] = verify_silo_limits()
for tool in ext_tools:
    limit_checks[tool] = verify_ext_limits(tool)
meta["limit_checks"] = limit_checks

# Build workload definitions (symmetric limits)
workloads = [
    ("cached_cli", "host_sh_echo", ["/bin/sh", "-c", "echo BENCH_OK"], None, "BENCH_OK", RUNS),
    (
        "cached_cli", "silo_alpine_echo",
        [bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "-t", f"{int(TIMEOUT_SEC)}s", "/bin/sh", "-c", "echo BENCH_OK"],
        silo_env, "BENCH_OK", RUNS,
    ),
    (
        "cached_cli_init", "silo_alpine_init_echo",
        [bin_path, "run", "--init", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "-t", f"{int(TIMEOUT_SEC)}s", "/bin/sh", "-c", "echo BENCH_OK"],
        silo_env, "BENCH_OK", RUNS,
    ),
]
for tool in ext_tools:
    workloads.append((
        "cached_cli", f"{tool}_alpine_echo",
        [tool, "run", "--rm", "--network=none", f"--memory={MEM_MIB}m", f"--pids-limit={PIDS_LIMIT}", f"--cpus={CPUS_LIMIT}", EXT_IMAGE, "/bin/sh", "-c", "echo BENCH_OK"],
        None, "BENCH_OK", RUNS,
    ))

# Optional cached language runs (clearly labeled cached_lang)
real_home = os.path.expanduser("~")
if os.path.isdir(os.path.join(real_home, ".silo/images/python/rootfs")):
    workloads.append((
        "cached_lang", "silo_python_print",
        [bin_path, "run", "--image", "python", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "python3", "-c", "print('BENCH_OK')"],
        silo_env, "BENCH_OK", LANG_RUNS,
    ))
if os.path.isdir(os.path.join(real_home, ".silo/images/node/rootfs")):
    workloads.append((
        "cached_lang", "silo_node_log",
        [bin_path, "run", "--image", "node", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "node", "-e", "console.log('BENCH_OK')"],
        silo_env, "BENCH_OK", LANG_RUNS,
    ))

attempts_rows = []

print(f"[2/5] Running warmups ({WARMUP}) and seeded interleaved trials (seed={SEED})...")
for grp, wl, cmd, env, expect, _count in workloads:
    for _ in range(WARMUP):
        run_capture(cmd, env=env, timeout=TIMEOUT_SEC)

schedule = []
wl_map = {}
for idx, item in enumerate(workloads):
    grp, wl, cmd, env, expect, count = item
    wl_map[wl] = item
    for a in range(1, count + 1):
        schedule.append((wl, a))

rng = random.Random(SEED)
rng.shuffle(schedule)

for order_idx, (wl, attempt_no) in enumerate(schedule, 1):
    grp, _, cmd, env, expect, _ = wl_map[wl]
    t0 = time.monotonic_ns()
    rc, out, err, timed_out = run_capture(cmd, env=env, timeout=TIMEOUT_SEC)
    t1 = time.monotonic_ns()
    total_ms = (t1 - t0) / 1e6
    out_clean = out.strip()
    if timed_out:
        status, reason = "timeout", "timeout"
    elif rc != 0:
        status, reason = "fail", f"exit_{rc}"
    elif expect is not None and out_clean != expect:
        status, reason = "fail", f"bad_output:{out_clean[:40]}"
    else:
        status, reason = "ok", ""
    attempts_rows.append({
        "order": order_idx,
        "phase_group": grp,
        "workload": wl,
        "attempt": attempt_no,
        "status": status,
        "exit_code": rc,
        "total_ms": f"{total_ms:.3f}",
        "reason": reason,
    })

# Optional cold image provisioning trial (fresh isolated HOME, never mixed with cached trials)
if RUN_COLD:
    print("  Running isolated cold provisioning trial (BENCH_RUN_COLD=1)...")
    cold_home = tempfile.mkdtemp(prefix="silo-cold-home-")
    cold_rt = tempfile.mkdtemp(prefix="silo-cold-rt-")
    try:
        cold_env = os.environ.copy()
        cold_env["HOME"] = cold_home
        cold_env["SILO_RUNTIME_DIR"] = cold_rt
        cold_env.pop("SUDO_USER", None)
        t0 = time.monotonic_ns()
        rc, out, err, timed_out = run_capture(
            [bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "/bin/sh", "-c", "echo BENCH_OK"],
            env=cold_env, timeout=90,
        )
        t1 = time.monotonic_ns()
        status = "timeout" if timed_out else ("ok" if rc == 0 and out.strip() == "BENCH_OK" else "fail")
        attempts_rows.append({
            "order": len(attempts_rows) + 1,
            "phase_group": "cold_provision",
            "workload": "silo_alpine_cold_pull",
            "attempt": 1,
            "status": status,
            "exit_code": rc,
            "total_ms": f"{(t1 - t0) / 1e6:.3f}",
            "reason": "" if status == "ok" else (err.strip()[:60] or f"exit_{rc}"),
        })
    finally:
        shutil.rmtree(cold_home, ignore_errors=True)
        shutil.rmtree(cold_rt, ignore_errors=True)


def run_marker_proc(cmd, env, marker):
    t0 = time.monotonic_ns()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, env=env, bufsize=1)
    ready_ns = [None]
    out_lines = []

    def reader():
        for ln in p.stdout:
            out_lines.append(ln)
            if ready_ns[0] is None and marker in ln:
                ready_ns[0] = time.monotonic_ns()
    th = threading.Thread(target=reader, daemon=True)
    th.start()
    return p, t0, ready_ns, th


print(f"[3/5] Measuring single active container memory & readiness ({IDLE_TRIALS} trials each)...")
memory_rows = []
for trial in range(1, IDLE_TRIALS + 1):
    # Silo
    state_dir = os.path.join(tmp_rt, "state")
    p, t0, ready_ns, th = run_marker_proc(
        [bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "-t", "12s", "/bin/sh", "-c", "echo SILO_READY; sleep 3"],
        silo_env, "SILO_READY",
    )
    tracked_silo_pids.append(p.pid)
    state_reg_ms = None
    cpid = 0
    cg = ""
    deadline = time.monotonic() + 8.0
    while time.monotonic() < deadline:
        if state_reg_ms is None and os.path.isdir(state_dir):
            files = [f for f in os.listdir(state_dir) if f.endswith(".json")]
            if files:
                try:
                    with open(os.path.join(state_dir, files[0])) as f:
                        st = json.load(f)
                    state_reg_ms = (time.monotonic_ns() - t0) / 1e6
                    cpid = st.get("pid", 0)
                    cg = st.get("cgroup_dir", "")
                    if cg:
                        tracked_cgroups.append(cg)
                except (OSError, json.JSONDecodeError):
                    pass
        if ready_ns[0] is not None and state_reg_ms is not None:
            break
        time.sleep(0.02)
    ready_ms = ((ready_ns[0] - t0) / 1e6) if ready_ns[0] is not None else None
    time.sleep(0.6)
    alive = pid_alive(p.pid) and (cpid > 0 and pid_alive(cpid))
    rss_kb, pss_kb, _ = collect_tree_mem_kb([p.pid, cpid])
    cg_cur = read_int(os.path.join(cg, "memory.current")) if cg else 0
    mstat = read_kv(os.path.join(cg, "memory.stat")) if cg else {}
    memory_rows.append({
        "runtime": "silo", "trial": trial, "verified_live": alive,
        "state_registration_ms": f"{state_reg_ms:.2f}" if state_reg_ms is not None else "null",
        "workload_readiness_ms": f"{ready_ms:.2f}" if ready_ms is not None else "null",
        "tree_rss_mib": f"{rss_kb / 1024:.2f}", "tree_pss_mib": f"{pss_kb / 1024:.2f}",
        "cgroup_current_kib": f"{cg_cur / 1024:.1f}",
        "anon_kib": f"{mstat.get('anon', 0) / 1024:.1f}",
        "file_kib": f"{mstat.get('file', 0) / 1024:.1f}",
        "kernel_kib": f"{mstat.get('kernel', 0) / 1024:.1f}",
    })
    p.wait(timeout=15)
    th.join(timeout=2)

    for tool in ext_tools:
        cname = f"silo-cli-mem-{trial}-{uuid.uuid4().hex[:6]}"
        p, t0, ready_ns, th = run_marker_proc(
            [tool, "run", "--rm", "--name", cname, "--network=none", f"--memory={MEM_MIB}m", f"--pids-limit={PIDS_LIMIT}", f"--cpus={CPUS_LIMIT}", EXT_IMAGE, "/bin/sh", "-c", "echo EXT_READY; sleep 3"],
            None, "EXT_READY",
        )
        deadline = time.monotonic() + 8.0
        while time.monotonic() < deadline and ready_ns[0] is None:
            time.sleep(0.02)
        ready_ms = ((ready_ns[0] - t0) / 1e6) if ready_ns[0] is not None else None
        time.sleep(0.6)
        rc, cid_s, _, _ = run_capture([tool, "inspect", "-f", "{{.Id}}|{{.State.Pid}}", cname])
        cpid, cg = 0, ""
        if rc == 0 and "|" in cid_s:
            cid_part, pid_part = cid_s.strip().split("|", 1)
            if cid_part:
                tracked_podman_ids.append((tool, cid_part))
            if pid_part.isdigit():
                cpid = int(pid_part)
                cg = read_cgroup_dir(cpid)
                if cg:
                    tracked_cgroups.append(cg)
        alive = pid_alive(p.pid) and (cpid > 0 and pid_alive(cpid))
        roots = [p.pid]
        if cpid > 0:
            roots.append(cpid)
            ppid = read_proc_status_kb(cpid, "PPid")
            if ppid > 1:
                roots.append(ppid)
        rss_kb, pss_kb, _ = collect_tree_mem_kb(roots)
        cg_cur = read_int(os.path.join(cg, "memory.current")) if cg else 0
        mstat = read_kv(os.path.join(cg, "memory.stat")) if cg else {}
        memory_rows.append({
            "runtime": tool, "trial": trial, "verified_live": alive,
            "state_registration_ms": "null",
            "workload_readiness_ms": f"{ready_ms:.2f}" if ready_ms is not None else "null",
            "tree_rss_mib": f"{rss_kb / 1024:.2f}", "tree_pss_mib": f"{pss_kb / 1024:.2f}",
            "cgroup_current_kib": f"{cg_cur / 1024:.1f}",
            "anon_kib": f"{mstat.get('anon', 0) / 1024:.1f}",
            "file_kib": f"{mstat.get('file', 0) / 1024:.1f}",
            "kernel_kib": f"{mstat.get('kernel', 0) / 1024:.1f}",
        })
        p.wait(timeout=20)
        th.join(timeout=2)

print(f"[4/5] Measuring concurrency bursts ({CONC_LEVELS}, {BURST_TRIALS} trials each)...")
burst_rows = []
for conc in CONC_LEVELS:
    for trial in range(1, BURST_TRIALS + 1):
        # Silo burst (verified overlap)
        state_dir = os.path.join(tmp_rt, "state")
        procs = []
        threads = []
        ready_list = []
        t0 = time.monotonic_ns()
        for _ in range(conc):
            p, _, rns, th = run_marker_proc(
                [bin_path, "run", "--image", "alpine", "-m", f"{MEM_MIB}m", "--pids", str(PIDS_LIMIT), "--cpus", str(CPUS_LIMIT), "-t", "20s", "/bin/sh", "-c", "echo SILO_READY; sleep 2.5"],
                silo_env, "SILO_READY",
            )
            tracked_silo_pids.append(p.pid)
            procs.append(p)
            threads.append(th)
            ready_list.append(rns)
        state_reg_ms = None
        deadline = time.monotonic() + 12.0
        while time.monotonic() < deadline:
            if state_reg_ms is None and os.path.isdir(state_dir):
                files = [f for f in os.listdir(state_dir) if f.endswith(".json")]
                if len(files) >= conc:
                    state_reg_ms = (time.monotonic_ns() - t0) / 1e6
            if all(r[0] is not None for r in ready_list):
                break
            time.sleep(0.02)
        all_ready_ms = ((max(r[0] for r in ready_list) - t0) / 1e6) if all(r[0] is not None for r in ready_list) else None
        live_before = sum(1 for p in procs if pid_alive(p.pid))
        roots = [p.pid for p in procs]
        cg_sum = 0
        if os.path.isdir(state_dir):
            for fn in os.listdir(state_dir):
                if fn.endswith(".json"):
                    try:
                        with open(os.path.join(state_dir, fn)) as f:
                            st = json.load(f)
                        if st.get("pid"):
                            roots.append(st["pid"])
                        if st.get("cgroup_dir"):
                            tracked_cgroups.append(st["cgroup_dir"])
                            cg_sum += read_int(os.path.join(st["cgroup_dir"], "memory.current"))
                    except (OSError, json.JSONDecodeError):
                        pass
        rss_kb, pss_kb, _ = collect_tree_mem_kb(roots)
        live_after = sum(1 for p in procs if pid_alive(p.pid))
        verified_overlap = (live_before == conc and live_after == conc and all(r[0] is not None for r in ready_list))
        ok_cnt = 0
        for p, rns, th in zip(procs, ready_list, threads):
            try:
                rc = p.wait(timeout=30)
            except subprocess.TimeoutExpired:
                p.kill()
                rc = -1
                p.wait()
            th.join(timeout=2)
            if rc == 0 and rns[0] is not None:
                ok_cnt += 1
        elapsed_s = (time.monotonic_ns() - t0) / 1e9
        burst_rows.append({
            "concurrency": conc, "runtime": "silo", "trial": trial,
            "attempts": conc, "successes": ok_cnt, "failures": conc - ok_cnt,
            "elapsed_ms": f"{elapsed_s * 1000:.2f}",
            "jobs_per_sec": f"{ok_cnt / elapsed_s:.2f}" if elapsed_s > 0 else "null",
            "state_registration_ms": f"{state_reg_ms:.2f}" if state_reg_ms is not None else "null",
            "workload_readiness_ms": f"{all_ready_ms:.2f}" if all_ready_ms is not None else "null",
            "verified_overlap": verified_overlap,
            "tree_rss_mib": f"{rss_kb / 1024:.2f}",
            "tree_pss_mib": f"{pss_kb / 1024:.2f}",
            "cgroup_sum_mib": f"{cg_sum / (1024 * 1024):.2f}",
        })

        for tool in ext_tools:
            procs, threads, ready_list, cnames = [], [], [], []
            t0 = time.monotonic_ns()
            for j in range(conc):
                cn = f"silo-cli-b-{conc}-{trial}-{j}-{uuid.uuid4().hex[:6]}"
                cnames.append(cn)
                p, _, rns, th = run_marker_proc(
                    [tool, "run", "--rm", "--name", cn, "--network=none", f"--memory={MEM_MIB}m", f"--pids-limit={PIDS_LIMIT}", f"--cpus={CPUS_LIMIT}", EXT_IMAGE, "/bin/sh", "-c", "echo EXT_READY; sleep 2.5"],
                    None, "EXT_READY",
                )
                procs.append(p)
                threads.append(th)
                ready_list.append(rns)
            deadline = time.monotonic() + 20.0
            while time.monotonic() < deadline and not all(r[0] is not None for r in ready_list):
                time.sleep(0.03)
            all_ready_ms = ((max(r[0] for r in ready_list) - t0) / 1e6) if all(r[0] is not None for r in ready_list) else None
            live_before = sum(1 for p in procs if pid_alive(p.pid))
            roots = [p.pid for p in procs]
            cg_sum = 0
            for cn in cnames:
                rc, info_s, _, _ = run_capture([tool, "inspect", "-f", "{{.Id}}|{{.State.Pid}}", cn], timeout=5)
                if rc == 0 and "|" in info_s:
                    cid_p, pid_p = info_s.strip().split("|", 1)
                    if cid_p:
                        tracked_podman_ids.append((tool, cid_p))
                    if pid_p.isdigit():
                        cpid = int(pid_p)
                        roots.append(cpid)
                        pp = read_proc_status_kb(cpid, "PPid")
                        if pp > 1:
                            roots.append(pp)
                        cg = read_cgroup_dir(cpid)
                        if cg:
                            tracked_cgroups.append(cg)
                            cg_sum += read_int(os.path.join(cg, "memory.current"))
            rss_kb, pss_kb, _ = collect_tree_mem_kb(roots)
            live_after = sum(1 for p in procs if pid_alive(p.pid))
            verified_overlap = (live_before == conc and live_after == conc and all(r[0] is not None for r in ready_list))
            ok_cnt = 0
            for p, rns, th in zip(procs, ready_list, threads):
                try:
                    rc = p.wait(timeout=45)
                except subprocess.TimeoutExpired:
                    p.kill()
                    rc = -1
                    p.wait()
                th.join(timeout=2)
                if rc == 0 and rns[0] is not None:
                    ok_cnt += 1
            elapsed_s = (time.monotonic_ns() - t0) / 1e9
            burst_rows.append({
                "concurrency": conc, "runtime": tool, "trial": trial,
                "attempts": conc, "successes": ok_cnt, "failures": conc - ok_cnt,
                "elapsed_ms": f"{elapsed_s * 1000:.2f}",
                "jobs_per_sec": f"{ok_cnt / elapsed_s:.2f}" if elapsed_s > 0 else "null",
                "state_registration_ms": "null",
                "workload_readiness_ms": f"{all_ready_ms:.2f}" if all_ready_ms is not None else "null",
                "verified_overlap": verified_overlap,
                "tree_rss_mib": f"{rss_kb / 1024:.2f}",
                "tree_pss_mib": f"{pss_kb / 1024:.2f}",
                "cgroup_sum_mib": f"{cg_sum / (1024 * 1024):.2f}",
            })

# Targeted leftover inspection & recovery (ONLY tracked resources)
time.sleep(0.3)
def inspect_leftovers():
    uniq_ext = sorted(set(tracked_podman_ids))
    ext_alive = []
    for tool, cid in uniq_ext:
        rc, _, _, _ = run_capture([tool, "container", "exists", cid])
        if rc == 0:
            ext_alive.append(f"{tool}:{cid[:12]}")
    silo_alive = [p for p in sorted(set(tracked_silo_pids)) if pid_alive(p)]
    cg_alive = [c for c in sorted(set(tracked_cgroups)) if os.path.isdir(c)]
    state_left = []
    st_dir = os.path.join(tmp_rt, "state")
    if os.path.isdir(st_dir):
        state_left = sorted(os.listdir(st_dir))
    inst_left = []
    in_dir = os.path.join(tmp_rt, "instances")
    if os.path.isdir(in_dir):
        inst_left = sorted(os.listdir(in_dir))
    return {
        "external_containers": ext_alive,
        "silo_pids": silo_alive,
        "cgroups": cg_alive,
        "silo_state_files": state_left,
        "silo_instance_dirs": inst_left,
    }

before_rec = inspect_leftovers()
for tool, cid in sorted(set(tracked_podman_ids)):
    rc, _, _, _ = run_capture([tool, "container", "exists", cid])
    if rc == 0:
        run_capture([tool, "rm", "-f", cid])
after_rec = inspect_leftovers()
shutil.rmtree(tmp_rt, ignore_errors=True)

leftovers = {"before_recovery": before_rec, "after_recovery": after_rec}

print(f"[5/5] Writing raw evidence & report to {run_dir} ...")
with open(os.path.join(run_dir, "metadata.json"), "w") as f:
    json.dump(meta, f, indent=2)
with open(os.path.join(run_dir, "attempts.csv"), "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["order", "phase_group", "workload", "attempt", "status", "exit_code", "total_ms", "reason"])
    w.writeheader()
    w.writerows(attempts_rows)
with open(os.path.join(run_dir, "memory.csv"), "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["runtime", "trial", "verified_live", "state_registration_ms", "workload_readiness_ms",
                                      "tree_rss_mib", "tree_pss_mib", "cgroup_current_kib", "anon_kib", "file_kib", "kernel_kib"])
    w.writeheader()
    w.writerows(memory_rows)
with open(os.path.join(run_dir, "bursts.csv"), "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["concurrency", "runtime", "trial", "attempts", "successes", "failures", "elapsed_ms",
                                      "jobs_per_sec", "state_registration_ms", "workload_readiness_ms", "verified_overlap",
                                      "tree_rss_mib", "tree_pss_mib", "cgroup_sum_mib"])
    w.writeheader()
    w.writerows(burst_rows)
with open(os.path.join(run_dir, "leftovers.json"), "w") as f:
    json.dump(leftovers, f, indent=2)

write_report_from_run_dir(run_dir)
print(f"Done! Run directory: {run_dir}")
if meta["cross_suite_sha_check"]["mismatch"]:
    print(f"[WARN] Binary SHA-256 mismatch: {meta['cross_suite_sha_check']['note']}", file=sys.stderr)
PYEOF
