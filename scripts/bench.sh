#!/usr/bin/env bash
set -euo pipefail

# Silo Boot-Time & Memory Footprint Benchmark Harness
# Produces reproducible Markdown and CSV reports under docs/benchmarks/.

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
RUNS="${BENCH_RUNS:-30}"
LANG_RUNS="${BENCH_LANG_RUNS:-10}"
DENSITY_N="${BENCH_DENSITY:-10}"

if [ ! -x "$BIN" ]; then
    echo "[ERROR] Silo binary not found at $BIN. Run ./scripts/test.sh first." >&2
    exit 1
fi

mkdir -p "$OUT_DIR"

python3 - "$BIN" "$OUT_DIR" "$RUNS" "$LANG_RUNS" "$DENSITY_N" <<'PYEOF'
import csv
import datetime
import json
import os
import platform
import shutil
import statistics
import subprocess
import sys
import tempfile
import time

bin_path, out_dir, runs_s, lang_runs_s, density_s = sys.argv[1:]
runs = int(runs_s)
lang_runs = int(lang_runs_s)
density = int(density_s)

def percentile(values, p):
    if not values:
        return 0.0
    s = sorted(values)
    k = (len(s) - 1) * p
    f = int(k)
    c = min(f + 1, len(s) - 1)
    if f == c:
        return s[f]
    return s[f] + (s[c] - s[f]) * (k - f)

def bench_cmd(label, cmd, n, env=None, warmup=1):
    for _ in range(warmup):
        subprocess.run(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
    samples = []
    failures = 0
    for _ in range(n):
        t0 = time.perf_counter_ns()
        r = subprocess.run(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
        t1 = time.perf_counter_ns()
        if r.returncode != 0:
            failures += 1
        samples.append((t1 - t0) / 1e6)
    return {
        "label": label,
        "runs": n,
        "failures": failures,
        "min_ms": min(samples),
        "median_ms": statistics.median(samples),
        "p95_ms": percentile(samples, 0.95),
        "max_ms": max(samples),
    }

def read_status_kb(pid, field):
    try:
        with open(f"/proc/{pid}/status", "r") as f:
            for line in f:
                if line.startswith(field + ":"):
                    parts = line.split()
                    if len(parts) >= 2:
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

def measure_idle_silo(rt_dir):
    env = os.environ.copy()
    env["SILO_RUNTIME_DIR"] = rt_dir
    proc = subprocess.Popen(
        [bin_path, "run", "--image", "alpine", "-t", "10s", "/bin/sh", "-c", "sleep 4"],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
        env=env,
    )
    state_dir = os.path.join(rt_dir, "state")
    snap = None
    deadline = time.time() + 5.0
    while time.time() < deadline:
        if os.path.isdir(state_dir):
            files = [f for f in os.listdir(state_dir) if f.endswith(".json")]
            if files:
                with open(os.path.join(state_dir, files[0])) as fh:
                    st = json.load(fh)
                time.sleep(0.8)
                cg = st.get("cgroup_dir", "")
                mstat = read_kv(os.path.join(cg, "memory.stat"))
                snap = {
                    "host_pid": st.get("pid"),
                    "supervisor_vmrss_kb": read_status_kb(proc.pid, "VmRSS"),
                    "supervisor_vmhwm_kb": read_status_kb(proc.pid, "VmHWM"),
                    "child_vmrss_kb": read_status_kb(st.get("pid", 0), "VmRSS"),
                    "cgroup_current_bytes": read_int(os.path.join(cg, "memory.current")),
                    "cgroup_peak_bytes": read_int(os.path.join(cg, "memory.peak")),
                    "anon_bytes": mstat.get("anon", 0),
                    "file_bytes": mstat.get("file", 0),
                    "kernel_bytes": mstat.get("kernel", 0),
                }
                break
        time.sleep(0.05)
    proc.wait(timeout=12)
    return snap

def measure_density(rt_dir, count):
    env = os.environ.copy()
    env["SILO_RUNTIME_DIR"] = rt_dir
    t0 = time.perf_counter_ns()
    procs = [
        subprocess.Popen(
            [bin_path, "run", "--image", "alpine", "-t", "15s", "/bin/sh", "-c", "sleep 4"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            env=env,
        )
        for _ in range(count)
    ]
    state_dir = os.path.join(rt_dir, "state")
    deadline = time.time() + 10.0
    total_cg_bytes = 0
    total_rss_kb = 0
    total_sup_rss_kb = 0
    observed = 0
    boot_wall_ms = 0.0
    while time.time() < deadline:
        if os.path.isdir(state_dir):
            files = [f for f in os.listdir(state_dir) if f.endswith(".json")]
            if len(files) >= count:
                boot_wall_ms = (time.perf_counter_ns() - t0) / 1e6
                time.sleep(0.6)
                for fn in files:
                    try:
                        with open(os.path.join(state_dir, fn)) as fh:
                            st = json.load(fh)
                        cg = st.get("cgroup_dir", "")
                        total_cg_bytes += read_int(os.path.join(cg, "memory.current"))
                        total_rss_kb += read_status_kb(st.get("pid", 0), "VmRSS")
                        observed += 1
                    except OSError:
                        pass
                for p in procs:
                    total_sup_rss_kb += read_status_kb(p.pid, "VmRSS")
                break
        time.sleep(0.05)
    if boot_wall_ms == 0.0:
        boot_wall_ms = (time.perf_counter_ns() - t0) / 1e6
    for p in procs:
        p.wait(timeout=20)
    return {
        "count": count,
        "observed": observed,
        "total_cgroup_mb": total_cg_bytes / (1024 * 1024),
        "avg_cgroup_kb": (total_cg_bytes / 1024 / observed) if observed else 0,
        "total_child_rss_mb": total_rss_kb / 1024,
        "total_supervisor_rss_mb": total_sup_rss_kb / 1024,
        "wall_spawn_ms": boot_wall_ms,
    }

def read_cgroup_path(pid):
    try:
        with open(f"/proc/{pid}/cgroup", "r") as f:
            for line in f:
                if line.startswith("0::"):
                    rel = line.strip().split("::", 1)[1].lstrip("/")
                    return os.path.join("/sys/fs/cgroup", rel)
    except OSError:
        return ""
    return ""

def read_ppid(pid):
    try:
        with open(f"/proc/{pid}/status", "r") as f:
            for line in f:
                if line.startswith("PPid:"):
                    return int(line.split()[1])
    except (OSError, ValueError):
        return 0
    return 0

def measure_idle_external(tool, image_ref):
    cname = f"silo-bench-idle-{os.getpid()}"
    subprocess.run([tool, "rm", "-f", cname], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    r = subprocess.run(
        [tool, "run", "-d", "--name", cname, image_ref, "/bin/sh", "-c", "sleep 6"],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    if r.returncode != 0:
        return None
    try:
        time.sleep(0.8)
        insp = subprocess.run(
            [tool, "inspect", "-f", "{{.State.Pid}}", cname],
            capture_output=True,
            text=True,
        )
        cpid = int(insp.stdout.strip()) if insp.returncode == 0 and insp.stdout.strip().isdigit() else 0
        cg = read_cgroup_path(cpid) if cpid else ""
        mstat = read_kv(os.path.join(cg, "memory.stat")) if cg else {}
        ppid = read_ppid(cpid) if cpid else 0
        return {
            "tool": tool,
            "pid": cpid,
            "parent_pid": ppid,
            "parent_vmrss_kb": read_status_kb(ppid, "VmRSS") if ppid else 0,
            "child_vmrss_kb": read_status_kb(cpid, "VmRSS") if cpid else 0,
            "cgroup_current_bytes": read_int(os.path.join(cg, "memory.current")) if cg else 0,
            "cgroup_peak_bytes": read_int(os.path.join(cg, "memory.peak")) if cg else 0,
            "anon_bytes": mstat.get("anon", 0),
            "file_bytes": mstat.get("file", 0),
            "kernel_bytes": mstat.get("kernel", 0),
        }
    finally:
        subprocess.run([tool, "rm", "-f", cname], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

def proc_tree_rss_kb(root_pid):
    seen = set()
    q = [root_pid]
    total = 0
    while q:
        p = q.pop()
        if p in seen:
            continue
        seen.add(p)
        total += read_status_kb(p, "VmRSS")
        try:
            for tid in os.listdir(f"/proc/{p}/task"):
                with open(f"/proc/{p}/task/{tid}/children") as cf:
                    for tok in cf.read().split():
                        if tok.isdigit():
                            q.append(int(tok))
        except OSError:
            pass
    return total, len(seen)

def measure_fg_memory(label, cmd, env=None):
    p = subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env)
    time.sleep(1.2)
    tree_kb, nprocs = proc_tree_rss_kb(p.pid)
    p.wait(timeout=15)
    return {"label": label, "tree_rss_kb": tree_kb, "nprocs": nprocs}

def measure_burst(label, cmd, count, env=None):
    t0 = time.perf_counter_ns()
    procs = [subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env) for _ in range(count)]
    for p in procs:
        p.wait(timeout=60)
    return {"label": label, "count": count, "total_wall_ms": (time.perf_counter_ns() - t0) / 1e6}

def measure_burst_sleep(label, cmd, count, env=None):
    t0 = time.perf_counter_ns()
    procs = [subprocess.Popen(cmd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=env) for _ in range(count)]
    time.sleep(1.5)
    tree_kb = sum(proc_tree_rss_kb(p.pid)[0] for p in procs)
    for p in procs:
        p.wait(timeout=60)
    return {"label": label, "count": count, "tree_rss_mb": tree_kb / 1024, "total_wall_ms": (time.perf_counter_ns() - t0) / 1e6}

def measure_stack_disk():
    silo_mb = os.path.getsize(bin_path) / (1024 * 1024)
    rows = [{"runtime": "silo", "binaries": 1, "total_mb": silo_mb, "detail": os.path.basename(bin_path)}]
    ext_specs = [
        ("podman", ["podman", "conmon", "crun", "runc", "slirp4netns", "fuse-overlayfs", "newuidmap", "newgidmap", "pasta"]),
        ("docker", ["docker", "dockerd", "containerd", "containerd-shim-runc-v2", "runc"]),
    ]
    for name, bins in ext_specs:
        if not shutil.which(name):
            continue
        tot = 0
        parts = []
        for b in bins:
            p = shutil.which(b)
            if p and os.path.exists(p):
                sz = os.path.getsize(os.path.realpath(p))
                tot += sz
                parts.append(f"{b} ({sz / (1024 * 1024):.1f} MiB)")
        rows.append({"runtime": name, "binaries": len(parts), "total_mb": tot / (1024 * 1024), "detail": ", ".join(parts)})
    return rows

def host_info():
    cpu_model = "unknown"
    try:
        with open("/proc/cpuinfo") as f:
            for line in f:
                if line.startswith("model name"):
                    cpu_model = line.split(":", 1)[1].strip()
                    break
    except OSError:
        pass
    mem_total_gb = 0.0
    try:
        with open("/proc/meminfo") as f:
            for line in f:
                if line.startswith("MemTotal:"):
                    mem_total_gb = int(line.split()[1]) / (1024 * 1024)
                    break
    except OSError:
        pass
    file_out = subprocess.check_output(["file", bin_path], text=True).strip()
    bin_bytes = os.path.getsize(bin_path)
    return {
        "timestamp_utc": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "kernel": platform.release(),
        "arch": platform.machine(),
        "cpu_count": os.cpu_count() or 0,
        "cpu_model": cpu_model,
        "mem_total_gb": mem_total_gb,
        "binary_mb": bin_bytes / (1024 * 1024),
        "binary_type": "static" if "statically linked" in file_out else "dynamic",
    }

info = host_info()
with tempfile.TemporaryDirectory(prefix="silo-bench-") as tmp_rt:
    env = os.environ.copy()
    env["SILO_RUNTIME_DIR"] = tmp_rt

    print("Running boot-time benchmarks...")
    results = [
        bench_cmd("host_sh_exec", ["/bin/sh", "-c", "true"], runs),
        bench_cmd("silo_alpine_minimal", [bin_path, "run", "--image", "alpine", "/bin/sh", "-c", "true"], runs, env=env),
        bench_cmd(
            "silo_alpine_init_limits",
            [bin_path, "run", "--init", "--image", "alpine", "-m", "50m", "--cpus", "1", "--pids", "50", "/bin/sh", "-c", "true"],
            runs,
            env=env,
        ),
    ]

    # Language runtime cold-exec checks (only if cached locally)
    home = os.path.expanduser("~")
    if os.path.isdir(os.path.join(home, ".silo/images/python/rootfs")):
        results.append(bench_cmd("silo_python_print", [bin_path, "run", "--image", "python", "python3", "-c", "print('ok')"], lang_runs, env=env))
    if os.path.isdir(os.path.join(home, ".silo/images/node/rootfs")):
        results.append(bench_cmd("silo_node_log", [bin_path, "run", "--image", "node", "node", "-e", "console.log('ok')"], lang_runs, env=env))

    ext_notes = []
    ext_idle = []
    fg_mem = []
    burst_true = []
    burst_sleep = []
    ext_image = "docker.io/library/alpine:3.21"
    stack_rows = measure_stack_disk()

    print("Measuring foreground attached memory & bursts for silo...")
    fg_mem.append(measure_fg_memory("silo", [bin_path, "run", "--image", "alpine", "/bin/sh", "-c", "sleep 3"], env=env))
    burst_true.append(measure_burst("silo", [bin_path, "run", "--image", "alpine", "/bin/sh", "-c", "true"], density, env=env))
    burst_sleep.append(measure_burst_sleep("silo", [bin_path, "run", "--image", "alpine", "/bin/sh", "-c", "sleep 3"], density, env=env))

    for tool in ("docker", "podman"):
        if shutil.which(tool):
            if subprocess.run([tool, "image", "exists", ext_image], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode != 0:
                print(f"Pulling {ext_image} via {tool} before timing...")
                pull_r = subprocess.run([tool, "pull", ext_image], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                if pull_r.returncode != 0:
                    ext_notes.append(f"{tool}: detected, failed to pull `{ext_image}`")
                    continue
            ext_notes.append(f"{tool}: benchmarked using `{ext_image}` (pre-pulled before timing)")
            results.append(bench_cmd(f"{tool}_alpine_true", [tool, "run", "--rm", ext_image, "/bin/sh", "-c", "true"], min(runs, 20)))
            print(f"Measuring idle memory, foreground memory & bursts for {tool}...")
            e_snap = measure_idle_external(tool, ext_image)
            if e_snap:
                ext_idle.append(e_snap)
            fg_mem.append(measure_fg_memory(tool, [tool, "run", "--rm", ext_image, "/bin/sh", "-c", "sleep 3"]))
            burst_true.append(measure_burst(tool, [tool, "run", "--rm", ext_image, "/bin/sh", "-c", "true"], density))
            burst_sleep.append(measure_burst_sleep(tool, [tool, "run", "--rm", ext_image, "/bin/sh", "-c", "sleep 3"], density))
        else:
            ext_notes.append(f"{tool}: not installed on this host")

    print("Measuring idle memory footprint...")
    idle = measure_idle_silo(os.path.join(tmp_rt, "idle"))

    print(f"Measuring {density}-container concurrent density...")
    dens = measure_density(os.path.join(tmp_rt, "density"), density)

base_med = results[0]["median_ms"]
silo_med = results[1]["median_ms"]
overhead_ms = silo_med - base_med

csv_path = os.path.join(out_dir, "latest.csv")
with open(csv_path, "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["label", "runs", "failures", "min_ms", "median_ms", "p95_ms", "max_ms"])
    w.writeheader()
    for row in results:
        w.writerow({k: (f"{v:.2f}" if isinstance(v, float) else v) for k, v in row.items()})

md_lines = [
    "# Silo Benchmark Report",
    "",
    f"- **Timestamp (UTC):** `{info['timestamp_utc']}`",
    f"- **Host Kernel:** `{info['kernel']}` (`{info['arch']}`)",
    f"- **CPU:** `{info['cpu_model']}` ({info['cpu_count']} vCPUs)",
    f"- **Host RAM:** `{info['mem_total_gb']:.2f} GiB`",
    f"- **Binary:** `{info['binary_mb']:.2f} MiB` (`{info['binary_type']}`)",
    f"- **Isolation overhead vs `/bin/sh -c true`:** `+{overhead_ms:.2f} ms` median",
    "",
    "## 1. Execution & Boot Latency",
    "",
    "| Workload | Runs | Fail | Min (ms) | Median (ms) | P95 (ms) | Max (ms) |",
    "| :--- | ---: | ---: | ---: | ---: | ---: | ---: |",
]
for r in results:
    md_lines.append(
        f"| `{r['label']}` | {r['runs']} | {r['failures']} | {r['min_ms']:.2f} | {r['median_ms']:.2f} | {r['p95_ms']:.2f} | {r['max_ms']:.2f} |"
    )

md_lines.extend(["", "## 2. Idle Container Memory Footprint (`alpine`, `sleep`)", ""])
if idle:
    md_lines.extend([
        "| Runtime | Cgroup `memory.current` | Cgroup `memory.peak` | `anon` / `file` / `kernel` | Child `VmRSS` | Parent/Monitor `VmRSS` |",
        "| :--- | ---: | ---: | ---: | ---: | ---: |",
        f"| `silo` (supervisor `VmHWM={idle['supervisor_vmhwm_kb']:.0f} KiB`) | `{idle['cgroup_current_bytes']/1024:.1f} KiB` | `{idle['cgroup_peak_bytes']/1024:.1f} KiB` | `{idle['anon_bytes']/1024:.1f}` / `{idle['file_bytes']/1024:.1f}` / `{idle['kernel_bytes']/1024:.1f} KiB` | `{idle['child_vmrss_kb']:.0f} KiB` | `{idle['supervisor_vmrss_kb']:.0f} KiB` |",
    ])
    for es in ext_idle:
        md_lines.append(
            f"| `{es['tool']}` (e.g. `conmon`/shim parent) | `{es['cgroup_current_bytes']/1024:.1f} KiB` | `{es['cgroup_peak_bytes']/1024:.1f} KiB` | `{es['anon_bytes']/1024:.1f}` / `{es['file_bytes']/1024:.1f}` / `{es['kernel_bytes']/1024:.1f} KiB` | `{es['child_vmrss_kb']:.0f} KiB` | `{es['parent_vmrss_kb']:.0f} KiB` |"
        )
    md_lines.extend([
        "",
        "_Note: `VmRSS` counts shared read-only libc/binary mappings per process; cgroup `memory.current` reflects kernel-charged memory per container._",
    ])
else:
    md_lines.append("_Failed to capture idle container snapshot._")

md_lines.extend([
    "",
    f"## 3. Concurrent Density ({dens['observed']}/{dens['count']} Alpine Containers Running Simultaneously)",
    "",
    "| Metric | Value |",
    "| :--- | ---: |",
    f"| Total cgroup RAM (`memory.current` sum) | `{dens['total_cgroup_mb']:.2f} MiB` |",
    f"| Average cgroup RAM per container | `{dens['avg_cgroup_kb']:.1f} KiB` |",
    f"| Total child `VmRSS` sum (includes shared RO pages) | `{dens['total_child_rss_mb']:.2f} MiB` |",
    f"| Total host supervisor `VmRSS` sum | `{dens['total_supervisor_rss_mb']:.2f} MiB` |",
    f"| Pure spawn-to-ready wall time (excludes settle sleep) | `{dens['wall_spawn_ms']:.1f} ms` |",
    "",
    "## 4. Head-to-Head Stack & Foreground Comparison",
    "",
    "### Binary Stack Footprint on Disk",
    "",
    "| Runtime | Binaries | Total Size | Included Binaries |",
    "| :--- | ---: | ---: | :--- |",
] + [
    f"| `{sr['runtime']}` | {sr['binaries']} | `{sr['total_mb']:.2f} MiB` | {sr['detail']} |"
    for sr in stack_rows
] + [
    "",
    "### Foreground Attached Memory (`run` + `sleep 3`, Full Process Tree `VmRSS`)",
    "",
    "| Runtime | Process Tree `VmRSS` | Processes in Tree |",
    "| :--- | ---: | ---: |",
] + [
    f"| `{fm['label']}` | `{fm['tree_rss_kb'] / 1024:.2f} MiB` (`{fm['tree_rss_kb']} KiB`) | {fm['nprocs']} |"
    for fm in fg_mem
] + [
    "",
    f"### {density}-Container Concurrent Burst (`true` & `sleep 3`)",
    "",
    "| Runtime | 10× `true` Wall Time | 10× `sleep 3` Tree `VmRSS` | 10× `sleep 3` Wall Time |",
    "| :--- | ---: | ---: | ---: |",
] + [
    f"| `{bt['label']}` | `{bt['total_wall_ms']:.1f} ms` | `{bs['tree_rss_mb']:.2f} MiB` | `{bs['total_wall_ms']:.1f} ms` |"
    for bt, bs in zip(burst_true, burst_sleep)
] + [
    "",
    "_Scope: Section 4 compares foreground attached execution (`silo run` vs. `podman run --rm`)._",
    "",
    "## 5. External Runtime Hooks",
    "",
])
for note in ext_notes:
    md_lines.append(f"- {note}")

md_path = os.path.join(out_dir, "latest.md")
with open(md_path, "w") as f:
    f.write("\n".join(md_lines) + "\n")

print(f"Wrote {md_path} and {csv_path}")
print("\n".join(md_lines))
PYEOF
