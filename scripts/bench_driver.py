#!/usr/bin/env python3
"""Persistent, strict benchmark driver for Silo CLI, Headless API, and KVM/QEMU suites."""

from __future__ import annotations

import argparse
import csv
import gzip
import hashlib
import http.client
import io
import json
import os
import random
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
import urllib.parse
import urllib.request
import uuid
from typing import Any

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
REPO_ROOT = os.path.dirname(SCRIPT_DIR)
if SCRIPT_DIR not in sys.path:
    sys.path.insert(0, SCRIPT_DIR)

import benchlib as bl


# ── Helpers ──────────────────────────────────────────────────────────────────

class IncrementalCSV:
    def __init__(self, path: str, fieldnames: list[str]) -> None:
        self.path = path
        self.fieldnames = fieldnames
        os.makedirs(os.path.dirname(path), exist_ok=True)
        self._f = open(path, "w", newline="")
        self._w = csv.DictWriter(self._f, fieldnames=fieldnames)
        self._w.writeheader()
        self._f.flush()
        self._lock = threading.Lock()

    def write(self, row: dict[str, Any]) -> None:
        with self._lock:
            self._w.writerow({k: bl.fmt_csv(row.get(k)) for k in self.fieldnames})
            self._f.flush()

    def close(self) -> None:
        with self._lock:
            self._f.close()


class ResourceTracker:
    """Thread-safe tracker of exact resources created by this benchmark run."""

    def __init__(self, silo_rt: str) -> None:
        self.silo_rt = silo_rt
        self._lock = threading.Lock()
        self.containers: set[tuple[str, str]] = set()  # (tool, container_id)
        self.pids: dict[int, str | None] = {}          # pid -> start_ticks
        self.cgroups: set[str] = set()

    def add_container(self, tool: str, cid: str) -> None:
        if cid:
            with self._lock:
                self.containers.add((tool, cid))

    def add_pid(self, pid: int, start_ticks: str | None = None) -> None:
        if pid and pid > 0:
            with self._lock:
                if start_ticks is None and pid not in self.pids:
                    start_ticks = bl.read_proc_start_ticks(pid)
                self.pids[pid] = start_ticks or self.pids.get(pid)

    def add_cgroup(self, cg_dir: str | None) -> None:
        if cg_dir:
            with self._lock:
                self.cgroups.add(cg_dir)

    def snapshot(self) -> dict[str, Any]:
        with self._lock:
            containers = sorted(self.containers)
            pids = dict(self.pids)
            cgroups = sorted(self.cgroups)
        alive_ext: list[str] = []
        for tool, cid in containers:
            rc, _, _, _ = bl.run_cmd([tool, "container", "exists", cid], timeout=5)
            if rc == 0:
                alive_ext.append(f"{tool}:{cid[:12]}")
        alive_pids = [
            str(pid) for pid, ticks in sorted(pids.items())
            if bl.pid_alive_with_ticks(pid, ticks)
        ]
        alive_cgs = [cg for cg in cgroups if os.path.isdir(cg)]
        st_dir = os.path.join(self.silo_rt, "state")
        in_dir = os.path.join(self.silo_rt, "instances")
        st_left = sorted(os.listdir(st_dir)) if os.path.isdir(st_dir) else []
        in_left = sorted(os.listdir(in_dir)) if os.path.isdir(in_dir) else []
        return {
            "external_containers": alive_ext,
            "tracked_pids": alive_pids,
            "cgroups": alive_cgs,
            "silo_state_files": st_left,
            "silo_instance_dirs": in_left,
            "cleanup_errors": [],
        }

    def recover(self) -> tuple[dict[str, Any], dict[str, Any]]:
        before = self.snapshot()
        errors: list[str] = []
        with self._lock:
            containers = sorted(self.containers)
            pids = dict(self.pids)
        for tool, cid in containers:
            rc, _, _, _ = bl.run_cmd([tool, "container", "exists", cid], timeout=5)
            if rc == 0:
                rm_rc, _, rm_err, rm_to = bl.run_cmd([tool, "rm", "-f", cid], timeout=10)
                if rm_to or rm_rc != 0:
                    errors.append(f"{tool} rm -f {cid[:12]} failed (rc={rm_rc}, to={rm_to}): {rm_err.decode(errors='replace').strip()[:80]}")
        for pid, ticks in sorted(pids.items()):
            if bl.pid_alive_with_ticks(pid, ticks):
                try:
                    os.kill(pid, 15)
                except OSError:
                    pass
                deadline = time.monotonic() + 2.0
                while time.monotonic() < deadline and bl.pid_alive_with_ticks(pid, ticks):
                    time.sleep(0.05)
                if bl.pid_alive_with_ticks(pid, ticks):
                    try:
                        os.kill(pid, 9)
                    except OSError as exc:
                        errors.append(f"kill -9 {pid} failed: {exc}")
        after = self.snapshot()
        after["cleanup_errors"] = errors
        return before, after


def save_diag(run_dir: str, name: str, content: str | bytes) -> str:
    ddir = os.path.join(run_dir, "diagnostics")
    os.makedirs(ddir, exist_ok=True)
    safe = "".join(c if (c.isalnum() or c in "-_.") else "_" for c in name)
    path = os.path.join(ddir, safe)
    if isinstance(content, bytes):
        with open(path, "wb") as f:
            f.write(content)
    else:
        with open(path, "w") as f:
            f.write(content)
    return os.path.relpath(path, run_dir)


def probe_alpine_identity(cmd_prefix: list[str], env: dict[str, str] | None = None) -> dict[str, Any]:
    """Query exact Alpine release, BusyBox SHA-256, and musl loader SHA-256 inside container."""
    script = (
        "cat /etc/alpine-release 2>/dev/null || echo unknown; "
        "sha256sum /bin/busybox 2>/dev/null | awk '{print $1}' || echo unknown; "
        "sha256sum /lib/ld-musl-*.so.* 2>/dev/null | head -n1 | awk '{print $1}' || echo unknown"
    )
    rc, out, err, to = bl.run_cmd(cmd_prefix + ["/bin/sh", "-c", script], env=env, timeout=20)
    if to or rc != 0:
        return {
            "alpine_release": "unknown",
            "busybox_sha256": "unknown",
            "loader_sha256": "unknown",
            "error": err.decode(errors="replace").strip()[:120] or f"rc={rc},to={to}",
        }
    lines = [ln.strip() for ln in out.decode(errors="replace").splitlines() if ln.strip()]
    return {
        "alpine_release": lines[0] if len(lines) > 0 else "unknown",
        "busybox_sha256": lines[1] if len(lines) > 1 else "unknown",
        "loader_sha256": lines[2] if len(lines) > 2 else "unknown",
    }


def make_run_dir(out_dir: str, suite: str, git_short: str) -> str:
    rid = f"{suite}-{bl.utc_stamp()}-{git_short}-{uuid.uuid4().hex[:6]}"
    rdir = os.path.join(out_dir, "runs", rid)
    os.makedirs(rdir, exist_ok=True)
    os.makedirs(os.path.join(rdir, "schedules"), exist_ok=True)
    os.makedirs(os.path.join(rdir, "diagnostics"), exist_ok=True)
    return rdir


def common_strict_prechecks(args: argparse.Namespace, meta: dict[str, Any]) -> None:
    if args.strict and not args.allow_dirty:
        if meta["harness_dirty"]:
            raise bl.BenchmarkError(f"strict mode: dirty working tree ({meta['harness_dirty_files']})")
        if meta["embedded_vcs_modified"] is not False:
            raise bl.BenchmarkError(
                f"strict mode: binary vcs.modified={meta['embedded_vcs_modified']} (rebuild from a clean commit)"
            )
    ok_hash, hash_detail = bl.check_binary_hash(meta["binary_sha256"], args.expected_sha256)
    meta["hash_check"] = {"ok": ok_hash, "expected": args.expected_sha256, "detail": hash_detail}
    if args.strict and not ok_hash:
        raise bl.BenchmarkError(f"strict mode: {hash_detail}")


def verify_limits_dict(cg_dir: str | None, cpid: int, host_netns: str | None, args: argparse.Namespace) -> dict[str, Any]:
    metrics = bl.read_cgroup_metrics(cg_dir)
    cnetns = bl.read_netns(cpid) if cpid > 0 else None
    net_iso = (cnetns is not None and host_netns is not None and cnetns != host_netns)
    expected_bytes = str(args.mem_mib * 1024 * 1024)
    expected_pids = str(args.pids)
    expected_cpu = f"{max(1000, int(args.cpus * 100000))} 100000"
    ok = (
        metrics["memory_max"] == expected_bytes
        and metrics["pids_max"] == expected_pids
        and metrics["cpu_max"] == expected_cpu
        and net_iso
    )
    return {
        "memory_max": metrics["memory_max"],
        "pids_max": metrics["pids_max"],
        "cpu_max": metrics["cpu_max"],
        "netns_isolated": net_iso,
        "ok": ok,
    }


def make_silo_env(rt_dir: str, home_override: str | None = None) -> dict[str, str]:
    env = os.environ.copy()
    env["SILO_RUNTIME_DIR"] = rt_dir
    if home_override is not None:
        env["HOME"] = home_override
        env.pop("SUDO_USER", None)
    return env


def inspect_ext_container(tool: str, cid_or_name: str) -> tuple[str, int, str | None]:
    """Engine-specific inspection for Docker or Podman returning (full_id, pid, cgroup_dir)."""
    if tool == "docker":
        fmt = "{{.Id}}|{{.State.Pid}}|{{.State.Running}}"
    else:
        fmt = "{{.Id}}|{{.State.Pid}}|{{.State.Running}}"
    rc, out, _, to = bl.run_cmd([tool, "inspect", "-f", fmt, cid_or_name], timeout=8)
    if to or rc != 0:
        return "", 0, None
    parts = out.decode(errors="replace").strip().split("|")
    if len(parts) < 3:
        return "", 0, None
    cid = parts[0].strip()
    pid = int(parts[1]) if parts[1].strip().isdigit() else 0
    cg = bl.read_cgroup_dir_for_pid(pid) if pid > 0 else None
    return cid, pid, cg


def wait_for_silo_state(rt_dir: str, expected_min: int, timeout_s: float = 10.0) -> list[dict[str, Any]]:
    state_dir = os.path.join(rt_dir, "state")
    deadline = time.monotonic() + timeout_s
    while time.monotonic() < deadline:
        found: list[dict[str, Any]] = []
        if os.path.isdir(state_dir):
            for fn in sorted(os.listdir(state_dir)):
                if fn.startswith("state-") and fn.endswith(".json"):
                    try:
                        with open(os.path.join(state_dir, fn), "r") as f:
                            found.append(json.load(f))
                    except (OSError, json.JSONDecodeError):
                        pass
        if len(found) >= expected_min:
            return found
        time.sleep(0.02)
    return []


# ── Readiness-Barrier Process Helper ─────────────────────────────────────────

class BarrierJob:
    """Runs a container or VM with stdin-pipe readiness/release acknowledgements.

    Guest emits exact READY_MARKER, waits for newline on stdin, then optionally emits
    RELEASED_MARKER before exiting. Wakes immediately on premature EOF/exit.
    """

    def __init__(self, cmd: list[str], env: dict[str, str] | None, marker: str = bl.READY_MARKER, released_marker: str | None = None) -> None:
        self.cmd = cmd
        self.env = env
        self.marker = marker
        self.released_marker = released_marker
        self.proc: subprocess.Popen[bytes] | None = None
        self.start_ns = 0
        self.ready_ns: int | None = None
        self.released_ns: int | None = None
        self.exit_ns: int | None = None
        self.exit_code: int | None = None
        self.timed_out = False
        self.comm_error: str | None = None
        self.stdout_buf = bytearray()
        self.stderr_buf = bytearray()
        self._ready_ev = threading.Event()
        self._released_ev = threading.Event()
        self._done_ev = threading.Event()
        self._t_out: threading.Thread | None = None
        self._t_err: threading.Thread | None = None

    def start(self) -> None:
        self.start_ns = time.monotonic_ns()
        self.proc = subprocess.Popen(
            self.cmd,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=self.env,
            bufsize=0,
        )

        def _read_out() -> None:
            assert self.proc and self.proc.stdout
            pending = bytearray()
            try:
                while True:
                    chunk = self.proc.stdout.read(4096)
                    if not chunk:
                        break
                    self.stdout_buf.extend(chunk)
                    pending.extend(chunk)
                    while b"\n" in pending:
                        ln, _, rest = pending.partition(b"\n")
                        pending = bytearray(rest)
                        txt = ln.decode("utf-8", errors="replace").rstrip("\r")
                        if self.ready_ns is None and txt == self.marker:
                            self.ready_ns = time.monotonic_ns()
                            self._ready_ev.set()
                        elif self.released_marker and self.released_ns is None and txt == self.released_marker:
                            self.released_ns = time.monotonic_ns()
                            self._released_ev.set()
                if pending:
                    txt = pending.decode("utf-8", errors="replace").rstrip("\r")
                    if self.ready_ns is None and txt == self.marker:
                        self.ready_ns = time.monotonic_ns()
                        self._ready_ev.set()
                    elif self.released_marker and self.released_ns is None and txt == self.released_marker:
                        self.released_ns = time.monotonic_ns()
                        self._released_ev.set()
            finally:
                self._done_ev.set()
                self._ready_ev.set()

        def _read_err() -> None:
            assert self.proc and self.proc.stderr
            while True:
                chunk = self.proc.stderr.read(4096)
                if not chunk:
                    break
                self.stderr_buf.extend(chunk)

        self._t_out = threading.Thread(target=_read_out, daemon=True)
        self._t_err = threading.Thread(target=_read_err, daemon=True)
        self._t_out.start()
        self._t_err.start()

    def wait_ready(self, timeout_s: float) -> bool:
        self._ready_ev.wait(timeout_s)
        return self.ready_ns is not None

    def release(self) -> bool:
        if self.proc and self.proc.stdin and not self.proc.stdin.closed:
            try:
                self.proc.stdin.write(b"go\n")
                self.proc.stdin.flush()
                if self.released_marker is None:
                    self.proc.stdin.close()
                return True
            except OSError as exc:
                self.comm_error = f"barrier_release_error:{exc}"
                return False
        return False

    def finish(self, timeout_s: float) -> bool:
        if not self.proc:
            return False
        try:
            self.exit_code = self.proc.wait(timeout=timeout_s)
            self.exit_ns = time.monotonic_ns()
        except subprocess.TimeoutExpired:
            self.timed_out = True
            self.proc.kill()
            self.exit_code = self.proc.wait(timeout=5)
            self.exit_ns = time.monotonic_ns()
        if self.proc.stdin and not self.proc.stdin.closed:
            try:
                self.proc.stdin.close()
            except OSError:
                pass
        if self._t_out:
            self._t_out.join(timeout=5)
        if self._t_err:
            self._t_err.join(timeout=5)
        for pipe in (self.proc.stdout, self.proc.stderr):
            if pipe and not pipe.closed:
                try:
                    pipe.close()
                except OSError:
                    pass
        return (not self.timed_out) and self.exit_code == 0 and self.ready_ns is not None and self.comm_error is None


# ── Suite 1: CLI (bench.sh) ──────────────────────────────────────────────────

def run_cli_suite(args: argparse.Namespace) -> int:
    meta = bl.collect_build_and_host_metadata(REPO_ROOT, args.bin)
    meta["suite"] = "cli"
    meta["timestamp_utc"] = bl.utc_now()
    meta["strict"] = args.strict
    meta["sessions"] = args.sessions
    meta["warmup"] = args.warmup
    meta["runs_per_session"] = args.runs
    meta["mem_reps"] = args.mem_reps
    meta["throughput_reps"] = args.throughput_reps
    meta["concurrency_levels"] = list(args.concurrency)
    seeds = [args.seed_base + s * 1009 for s in range(args.sessions)]
    meta["seeds"] = seeds
    meta["limits"] = {
        "memory_mib": args.mem_mib,
        "memory_bytes": args.mem_mib * 1024 * 1024,
        "pids": args.pids,
        "cpus": args.cpus,
        "cpu_max": f"{max(1000, int(args.cpus * 100000))} 100000",
        "network": "isolated",
        "timeout_sec": args.timeout,
    }
    meta["summary_metrics"] = [("total_ms", "total_ms")]
    common_strict_prechecks(args, meta)

    run_dir = make_run_dir(args.out_dir, "cli", meta["harness_git_short"])
    tmp_rt = tempfile.mkdtemp(prefix="silo-cli-pub-")
    silo_env = make_silo_env(tmp_rt)
    tracker = ResourceTracker(tmp_rt)
    host_netns = bl.read_netns(os.getpid())

    req_engines = [e.strip() for e in args.engines.split(",") if e.strip()]
    engines_meta: dict[str, Any] = {}
    limit_checks: dict[str, Any] = {}
    ext_engines: list[str] = []

    try:
        # Silo version + image identity
        rc, v_b, _, _ = bl.run_cmd([args.bin, "version"], env=silo_env)
        silo_ver = v_b.decode(errors="replace").splitlines()[0].strip() if rc == 0 and v_b else "unknown"
        rc, i_b, _, _ = bl.run_cmd([args.bin, "images"], env=silo_env)
        silo_cached = rc == 0 and any(ln.startswith("alpine ") and "Valid" in ln for ln in i_b.decode(errors="replace").splitlines())
        if args.strict and not silo_cached:
            raise bl.BenchmarkError("strict mode: Silo alpine image not cached")
        silo_id = probe_alpine_identity(
            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids), "--cpus", str(args.cpus)],
            env=silo_env,
        )
        engines_meta["silo"] = {
            "version": silo_ver, "transport": "cli", "storage_driver": "overlayfs (kernel)",
            "cache_verified": silo_cached, **silo_id,
        }

        for tool in req_engines:
            if tool == "silo":
                continue
            if not shutil.which(tool):
                if args.strict and not args.allow_missing_engines:
                    raise bl.BenchmarkError(f"strict mode: required engine '{tool}' not found")
                engines_meta[tool] = {"version": "missing", "cache_verified": False}
                continue
            rc, tv_b, _, _ = bl.run_cmd([tool, "--version"])
            tver = tv_b.decode(errors="replace").strip() if rc == 0 else "unknown"
            rc, drv_b, _, _ = bl.run_cmd([tool, "info", "--format", "{{.Store.GraphDriverName}}"])
            tdrv = drv_b.decode(errors="replace").strip() if rc == 0 else "unknown"
            rc, _, _, _ = bl.run_cmd([tool, "image", "exists", args.ext_image])
            cached = rc == 0
            if not cached:
                if args.strict and not args.allow_missing_engines:
                    raise bl.BenchmarkError(f"strict mode: {tool} image {args.ext_image} not pre-pulled")
                engines_meta[tool] = {"version": tver, "storage_driver": tdrv, "cache_verified": False}
                continue
            tid = probe_alpine_identity([
                tool, "run", "--rm", "--network=none",
                f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                args.ext_image,
            ])
            engines_meta[tool] = {
                "version": tver, "transport": "cli", "storage_driver": tdrv,
                "cache_verified": True, **tid,
            }
            ext_engines.append(tool)

        meta["engines"] = engines_meta
        ap_ok, ap_detail = bl.check_alpine_identity(engines_meta)
        meta["alpine_parity_check"] = {"ok": ap_ok, "detail": ap_detail}
        if args.strict and not args.allow_image_mismatch and not ap_ok:
            raise bl.BenchmarkError(f"strict mode: alpine image mismatch: {ap_detail}")

        # Effective limit verification AFTER workload readiness
        sjob = BarrierJob(
            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
             "--cpus", str(args.cpus), "-t", "15s", "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _"],
            silo_env,
        )
        sjob.start()
        assert sjob.proc is not None
        tracker.add_pid(sjob.proc.pid)
        ready_ok = sjob.wait_ready(10)
        states = wait_for_silo_state(tmp_rt, 1, 5)
        if ready_ok and states:
            st0 = states[0]
            cpid = int(st0.get("pid") or 0)
            cg = st0.get("cgroup_dir")
            tracker.add_pid(cpid)
            tracker.add_cgroup(cg)
            limit_checks["silo"] = verify_limits_dict(cg, cpid, host_netns, args)
        else:
            limit_checks["silo"] = {"ok": False, "memory_max": None, "pids_max": None, "cpu_max": None, "netns_isolated": False}
        sjob.release()
        sjob.finish(10)

        for tool in ext_engines:
            cname = f"silo-lim-{uuid.uuid4().hex[:8]}"
            ejob = BarrierJob(
                [tool, "run", "-i", "--rm", "--name", cname, "--network=none",
                 f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                 args.ext_image, "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _"],
                None,
            )
            ejob.start()
            assert ejob.proc is not None
            tracker.add_pid(ejob.proc.pid)
            if ejob.wait_ready(12):
                cid, cpid, cg = inspect_ext_container(tool, cname)
                tracker.add_container(tool, cid)
                tracker.add_pid(cpid)
                tracker.add_cgroup(cg)
                limit_checks[tool] = verify_limits_dict(cg, cpid, host_netns, args)
            else:
                limit_checks[tool] = {"ok": False, "memory_max": None, "pids_max": None, "cpu_max": None, "netns_isolated": False}
            ejob.release()
            ejob.finish(15)

        meta["limit_checks"] = limit_checks
        if args.strict and not all(v.get("ok") for v in limit_checks.values()):
            raise bl.BenchmarkError(f"strict mode: limit verification failed: {limit_checks}")

        # Open incremental CSVs
        wu_csv = IncrementalCSV(os.path.join(run_dir, "warmups.csv"), ["session", "workload", "warmup_idx", "status", "exit_code", "total_ms", "reason"])
        att_csv = IncrementalCSV(os.path.join(run_dir, "attempts.csv"), ["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "total_ms", "reason", "diag"])
        mem_csv = IncrementalCSV(os.path.join(run_dir, "memory.csv"), ["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "note"])
        tp_csv = IncrementalCSV(os.path.join(run_dir, "throughput.csv"), ["session", "concurrency", "runtime", "rep", "attempts", "successes", "failures", "timeouts", "elapsed_ms", "jobs_per_sec"])
        tp_jobs_csv = IncrementalCSV(os.path.join(run_dir, "throughput_jobs.csv"), ["session", "concurrency", "runtime", "rep", "job_idx", "status", "exit_code", "start_ns", "end_ns", "elapsed_ms", "reason"])

        def make_workloads(tag: str) -> list[tuple[str, str, bool, list[str], dict[str, str] | None, str, int]]:
            wls = [
                ("cached_cli", "host_sh_echo", False, ["/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"], None, bl.OUTPUT_MARKER, args.runs),
                (
                    "cached_cli", "silo_alpine_echo", True,
                    [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                     "--cpus", str(args.cpus), "-t", f"{int(args.timeout)}s", "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"],
                    silo_env, bl.OUTPUT_MARKER, args.runs,
                ),
                (
                    "cached_cli_init", "silo_alpine_init_echo", False,
                    [args.bin, "run", "--init", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                     "--cpus", str(args.cpus), "-t", f"{int(args.timeout)}s", "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"],
                    silo_env, bl.OUTPUT_MARKER, args.runs,
                ),
            ]
            for tool in ext_engines:
                wls.append((
                    "cached_cli", f"{tool}_alpine_echo", True,
                    [tool, "run", "--rm", "--network=none",
                     f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                     args.ext_image, "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"],
                    None, bl.OUTPUT_MARKER, args.runs,
                ))
            return wls

        def exec_validated(cmd: list[str], env: dict[str, str] | None, expect: str, diag_name: str, track_cname: tuple[str, str] | None = None) -> tuple[str, int, float, str, str]:
            t0 = time.monotonic_ns()
            rc, out, err, to = bl.run_cmd(cmd, env=env, timeout=args.timeout)
            t1 = time.monotonic_ns()
            ms = (t1 - t0) / 1e6
            diag_rel = ""
            if to:
                if track_cname:
                    tool, cname = track_cname
                    cid, _, _ = inspect_ext_container(tool, cname)
                    if cid:
                        tracker.add_container(tool, cid)
                        bl.run_cmd([tool, "rm", "-f", cid], timeout=10)
                diag_rel = save_diag(run_dir, diag_name, err + b"\n---STDOUT---\n" + out)
                return "timeout", rc, ms, "timeout", diag_rel
            if rc != 0:
                diag_rel = save_diag(run_dir, diag_name, err + b"\n---STDOUT---\n" + out)
                return "fail", rc, ms, f"exit_{rc}", diag_rel
            ok, reason = bl.validate_exact_output(out.decode("utf-8", errors="replace"), expect)
            if not ok:
                diag_rel = save_diag(run_dir, diag_name, out + b"\n---STDERR---\n" + err)
                return "fail", rc, ms, reason, diag_rel
            return "ok", rc, ms, "", ""

        for s_idx, seed in enumerate(seeds, 1):
            print(f"[CLI] Session {s_idx}/{args.sessions} (seed={seed})...")
            rng = random.Random(seed)
            wls = make_workloads(f"s{s_idx}")
            wl_map = {w[1]: w for w in wls}

            # Verified warmups
            for grp, wl, is_p, cmd, env, exp, _cnt in wls:
                for wi in range(1, args.warmup + 1):
                    st, rc, ms, rsn, _ = exec_validated(cmd, env, exp, f"wu-s{s_idx}-{wl}-{wi}.log")
                    wu_csv.write({"session": s_idx, "workload": wl, "warmup_idx": wi, "status": st, "exit_code": rc, "total_ms": round(ms, 3), "reason": rsn})
                    if args.strict and st != "ok":
                        raise bl.BenchmarkError(f"strict mode: warmup failed ({wl} #{wi}: {rsn})")

            # Seeded interleaved sequential attempts
            schedule: list[tuple[str, int]] = []
            for _g, wl, _p, _c, _e, _x, cnt in wls:
                for a in range(1, cnt + 1):
                    schedule.append((wl, a))
            rng.shuffle(schedule)

            # Randomized wave ordering for memory & throughput
            mem_waves = [(c, rt, rep) for c in args.concurrency for rt in (["silo"] + ext_engines) for rep in range(1, args.mem_reps + 1)]
            tp_waves = [(c, rt, rep) for c in args.concurrency for rt in (["silo"] + ext_engines) for rep in range(1, args.throughput_reps + 1)]
            rng.shuffle(mem_waves)
            rng.shuffle(tp_waves)
            with open(os.path.join(run_dir, "schedules", f"session-{s_idx}.json"), "w") as sf:
                json.dump({"session": s_idx, "seed": seed, "sequential": schedule, "memory_waves": mem_waves, "throughput_waves": tp_waves}, sf)

            for order_i, (wl, att_no) in enumerate(schedule, 1):
                grp, _, is_p, cmd, env, exp, _ = wl_map[wl]
                track_c = None
                if grp == "cached_cli" and wl.endswith("_alpine_echo") and not wl.startswith("silo"):
                    tool = wl.split("_", 1)[0]
                    cname = f"silo-b-{s_idx}-{order_i}-{uuid.uuid4().hex[:6]}"
                    cmd = cmd[:2] + ["--name", cname] + cmd[2:]
                    track_c = (tool, cname)
                st, rc, ms, rsn, diag_rel = exec_validated(cmd, env, exp, f"att-s{s_idx}-{wl}-{att_no}.log", track_cname=track_c)
                att_csv.write({
                    "session": s_idx, "order": order_i, "phase_group": grp, "workload": wl,
                    "is_principal": is_p, "attempt": att_no, "status": st, "exit_code": rc,
                    "total_ms": round(ms, 3), "reason": rsn, "diag": diag_rel,
                })

            # Synchronized concurrent memory (readiness + release barrier)
            for conc, rt, rep in mem_waves:
                before_av = bl.read_memavail_kb()
                jobs: list[BarrierJob] = []
                cnames: list[str] = []
                for j in range(conc):
                    if rt == "silo":
                        jb = BarrierJob(
                            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                             "--cpus", str(args.cpus), "-t", "30s", "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _"],
                            silo_env,
                        )
                    else:
                        cn = f"silo-m-{s_idx}-{conc}-{rep}-{j}-{uuid.uuid4().hex[:6]}"
                        cnames.append(cn)
                        jb = BarrierJob(
                            [rt, "run", "-i", "--rm", "--name", cn, "--network=none",
                             f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                             args.ext_image, "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _"],
                            None,
                        )
                    jb.start()
                    assert jb.proc is not None
                    tracker.add_pid(jb.proc.pid)
                    jobs.append(jb)

                ready_cnt = sum(1 for jb in jobs if jb.wait_ready(20))
                roots: list[int] = [jb.proc.pid for jb in jobs if jb.proc]
                pid_ticks: list[tuple[int, str | None]] = [(p, bl.read_proc_start_ticks(p)) for p in roots]
                cg_sum_bytes = 0
                cg_seen = False
                if rt == "silo":
                    sts = wait_for_silo_state(tmp_rt, conc, 5)
                    for st_obj in sts:
                        cpid = int(st_obj.get("pid") or 0)
                        cg = st_obj.get("cgroup_dir")
                        if cpid > 0:
                            roots.append(cpid)
                            tracker.add_pid(cpid)
                        if cg:
                            tracker.add_cgroup(cg)
                            m = bl.read_cgroup_metrics(cg)
                            if m["memory_current_bytes"] is not None:
                                cg_sum_bytes += int(m["memory_current_bytes"])
                                cg_seen = True
                else:
                    for cn in cnames:
                        cid, cpid, cg = inspect_ext_container(rt, cn)
                        tracker.add_container(rt, cid)
                        if cpid > 0:
                            roots.append(cpid)
                            tracker.add_pid(cpid)
                            pp = bl.read_proc_status_int(cpid, "PPid")
                            if pp and pp > 1:
                                roots.append(pp)
                        if cg:
                            tracker.add_cgroup(cg)
                            m = bl.read_cgroup_metrics(cg)
                            if m["memory_current_bytes"] is not None:
                                cg_sum_bytes += int(m["memory_current_bytes"])
                                cg_seen = True

                live_before = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                rss_kb, pss_kb, _, tree_complete, tree_note = bl.collect_tree_mem_kb(roots)
                after_av = bl.read_memavail_kb()
                live_after = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                ov_ok, ov_note = bl.verify_overlap(conc, ready_cnt, live_before, live_after)
                if ov_ok and not tree_complete:
                    ov_ok = False
                    ov_note = f"incomplete_tree:{tree_note}"

                for jb in jobs:
                    jb.release()
                failed_after_release = 0
                for jb in jobs:
                    if not jb.finish(20):
                        failed_after_release += 1
                if ov_ok and failed_after_release > 0:
                    ov_ok = False
                    ov_note = f"post_release_failures={failed_after_release}"

                drop_mib = ((before_av - after_av) / 1024.0) if (before_av is not None and after_av is not None) else None
                mem_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "verified_overlap": ov_ok,
                    "tree_rss_mib": round(rss_kb / 1024.0, 2) if (ov_ok and rss_kb is not None) else None,
                    "tree_pss_mib": round(pss_kb / 1024.0, 2) if (ov_ok and pss_kb is not None) else None,
                    "cgroup_sum_kib": round(cg_sum_bytes / 1024.0, 1) if (ov_ok and cg_seen) else None,
                    "memavail_drop_mib": round(drop_mib, 2) if (ov_ok and drop_mib is not None) else None,
                    "note": ov_note,
                })

            # Pure throughput bursts (ZERO sleeps, ZERO monitoring overhead during execution)
            for conc, rt, rep in tp_waves:
                results: list[dict[str, Any]] = [{} for _ in range(conc)]
                def _worker(idx: int) -> None:
                    if rt == "silo":
                        cmd = [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                               "--cpus", str(args.cpus), "-t", f"{int(args.timeout)}s", "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"]
                        env = silo_env
                    else:
                        cn = f"silo-tp-{s_idx}-{conc}-{rep}-{idx}-{uuid.uuid4().hex[:6]}"
                        cmd = [rt, "run", "--rm", "--name", cn, "--network=none",
                               f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                               args.ext_image, "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"]
                        env = None
                    st_ns = time.monotonic_ns()
                    rc, out, _err, to = bl.run_cmd(cmd, env=env, timeout=args.timeout)
                    en_ns = time.monotonic_ns()
                    if to:
                        st, rsn = "timeout", "timeout"
                    elif rc != 0:
                        st, rsn = "fail", f"exit_{rc}"
                    else:
                        ok, rsn = bl.validate_exact_output(out.decode("utf-8", errors="replace"), bl.OUTPUT_MARKER)
                        st = "ok" if ok else "fail"
                    results[idx] = {
                        "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                        "job_idx": idx, "status": st, "exit_code": rc,
                        "start_ns": st_ns, "end_ns": en_ns, "elapsed_ms": round((en_ns - st_ns) / 1e6, 3), "reason": rsn,
                    }

                t0 = time.monotonic_ns()
                threads = [threading.Thread(target=_worker, args=(i,)) for i in range(conc)]
                for th in threads:
                    th.start()
                for th in threads:
                    th.join()
                t1 = time.monotonic_ns()
                el_s = (t1 - t0) / 1e9
                ok_c = sum(1 for r in results if r["status"] == "ok")
                to_c = sum(1 for r in results if r["status"] == "timeout")
                fa_c = conc - ok_c - to_c
                for r in results:
                    tp_jobs_csv.write(r)
                tp_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "attempts": conc, "successes": ok_c, "failures": fa_c, "timeouts": to_c,
                    "elapsed_ms": round(el_s * 1000.0, 3),
                    "jobs_per_sec": round(ok_c / el_s, 3) if el_s > 0 else None,
                })

        # Optional cold CLI provisioning (fresh isolated HOME)
        if args.run_cold:
            cold_home = tempfile.mkdtemp(prefix="silo-cold-home-")
            cold_rt = tempfile.mkdtemp(prefix="silo-cold-rt-")
            try:
                cenv = make_silo_env(cold_rt, home_override=cold_home)
                st, rc, ms, rsn, diag_rel = exec_validated(
                    [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                     "--cpus", str(args.cpus), "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"],
                    cenv, bl.OUTPUT_MARKER, "cold-cli-provision.log",
                )
                att_csv.write({
                    "session": 0, "order": 1, "phase_group": "cold_cli_provision", "workload": "silo_alpine_cold_cli_pull",
                    "is_principal": False, "attempt": 1, "status": st, "exit_code": rc,
                    "total_ms": round(ms, 3), "reason": rsn, "diag": diag_rel,
                })
            finally:
                shutil.rmtree(cold_home, ignore_errors=True)
                shutil.rmtree(cold_rt, ignore_errors=True)

        wu_csv.close(); att_csv.close(); mem_csv.close(); tp_csv.close(); tp_jobs_csv.close()
        open_csvs = []
    finally:
        for _cf in open_csvs:
            try:
                _cf.close()
            except OSError:
                pass
        before_lo, after_lo = tracker.recover()
        with open(os.path.join(run_dir, "leftovers.json"), "w") as lf:
            json.dump({"before_recovery": before_lo, "after_recovery": after_lo}, lf, indent=2)
        with open(os.path.join(run_dir, "metadata.json"), "w") as mf:
            json.dump(meta, mf, indent=2)
        shutil.rmtree(tmp_rt, ignore_errors=True)
        # Always write report/validation even if preflight or warmup aborted early
        try:
            bl.write_report_from_run_dir(run_dir)
        except Exception:
            pass

    validation = bl.write_report_from_run_dir(run_dir)
    print(f"[CLI] Done: {run_dir} (validation={validation['overall']})")
    return 0 if (not args.strict or validation["overall"] == "PASS") else 1


# ── Suite 2: Headless API (bench_headless.sh) ────────────────────────────────

def _http_req(conn_factory, method: str, path: str, body: bytes | None = None, headers: dict[str, str] | None = None) -> tuple[int, bytes]:
    conn = conn_factory()
    try:
        conn.request(method, path, body=body, headers=headers or {})
        resp = conn.getresponse()
        data = resp.read()
        return resp.status, data
    finally:
        conn.close()


def run_api_suite(args: argparse.Namespace) -> int:
    meta = bl.collect_build_and_host_metadata(REPO_ROOT, args.bin)
    meta["suite"] = "api"
    meta["timestamp_utc"] = bl.utc_now()
    meta["strict"] = args.strict
    meta["sessions"] = args.sessions
    meta["warmup"] = args.warmup
    meta["runs_per_session"] = args.runs
    meta["mem_reps"] = args.mem_reps
    meta["throughput_reps"] = args.throughput_reps
    meta["concurrency_levels"] = list(args.concurrency)
    seeds = [args.seed_base + s * 1009 for s in range(args.sessions)]
    meta["seeds"] = seeds
    meta["limits"] = {
        "memory_mib": args.mem_mib,
        "memory_bytes": args.mem_mib * 1024 * 1024,
        "pids": args.pids,
        "cpus": args.cpus,
        "cpu_max": f"{max(1000, int(args.cpus * 100000))} 100000",
        "network": "isolated",
        "timeout_sec": args.timeout,
    }
    meta["summary_metrics"] = [("total_ms", "total_ms")]
    common_strict_prechecks(args, meta)

    run_dir = make_run_dir(args.out_dir, "api", meta["harness_git_short"])
    tmp_rt = tempfile.mkdtemp(prefix="silo-api-pub-")
    silo_env = make_silo_env(tmp_rt)
    podman_sock = os.path.join(tmp_rt, "podman.sock")
    tracker = ResourceTracker(tmp_rt)
    host_netns = bl.read_netns(os.getpid())
    silo_port = args.port
    silo_proc = None
    podman_proc = None
    silo_log = None
    pod_log = None
    has_podman = False

    def silo_conn() -> http.client.HTTPConnection:
        return http.client.HTTPConnection("127.0.0.1", silo_port, timeout=args.timeout + 10)

    def podman_conn() -> bl.UnixHTTPConnection:
        return bl.UnixHTTPConnection(podman_sock, timeout=args.timeout + 10)

    try:
        engines_meta: dict[str, Any] = {}
        rc, v_b, _, _ = bl.run_cmd([args.bin, "version"], env=silo_env)
        silo_ver = v_b.decode(errors="replace").splitlines()[0].strip() if rc == 0 and v_b else "unknown"
        rc, i_b, _, _ = bl.run_cmd([args.bin, "images"], env=silo_env)
        silo_cached = rc == 0 and any(ln.startswith("alpine ") and "Valid" in ln for ln in i_b.decode(errors="replace").splitlines())
        if args.strict and not silo_cached:
            raise bl.BenchmarkError("strict mode: Silo alpine image not cached")
        silo_id = probe_alpine_identity(
            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids), "--cpus", str(args.cpus)],
            env=silo_env,
        )
        engines_meta["silo"] = {
            "version": silo_ver, "transport": f"tcp://127.0.0.1:{silo_port}",
            "storage_driver": "overlayfs (kernel)", "cache_verified": silo_cached, **silo_id,
        }

        if shutil.which("podman"):
            rc, pv_b, _, _ = bl.run_cmd(["podman", "--version"])
            pver = pv_b.decode(errors="replace").strip() if rc == 0 else "unknown"
            rc, drv_b, _, _ = bl.run_cmd(["podman", "info", "--format", "{{.Store.GraphDriverName}}"])
            pdrv = drv_b.decode(errors="replace").strip() if rc == 0 else "unknown"
            rc, _, _, _ = bl.run_cmd(["podman", "image", "exists", args.ext_image])
            pcached = rc == 0
            if pcached:
                has_podman = True
                pid_info = probe_alpine_identity([
                    "podman", "run", "--rm", "--network=none",
                    f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                    args.ext_image,
                ])
                engines_meta["podman"] = {
                    "version": pver, "transport": "unix://" + podman_sock,
                    "storage_driver": pdrv, "cache_verified": True, **pid_info,
                }
            elif args.strict and not args.allow_missing_engines:
                raise bl.BenchmarkError(f"strict mode: Podman image {args.ext_image} not pre-pulled")
        elif args.strict and not args.allow_missing_engines:
            raise bl.BenchmarkError("strict mode: required engine 'podman' not found")

        meta["engines"] = engines_meta
        ap_ok, ap_detail = bl.check_alpine_identity(engines_meta)
        meta["alpine_parity_check"] = {"ok": ap_ok, "detail": ap_detail}
        if args.strict and not args.allow_image_mismatch and not ap_ok:
            raise bl.BenchmarkError(f"strict mode: alpine image mismatch: {ap_detail}")

        # Start headless servers
        silo_log = open(os.path.join(run_dir, "diagnostics", "silo-serve.log"), "w")
        silo_proc = subprocess.Popen(
            [args.bin, "serve", "--addr", f"127.0.0.1:{silo_port}", "--max-concurrent", "16",
             "--default-memory", f"{args.mem_mib}m", "--default-timeout", f"{int(args.timeout)}s"],
            env=silo_env, stdout=silo_log, stderr=silo_log,
        )
        tracker.add_pid(silo_proc.pid)
        for _ in range(80):
            try:
                st_c, _ = _http_req(silo_conn, "GET", "/api/health")
                if st_c == 200:
                    break
            except OSError:
                time.sleep(0.05)
        else:
            raise bl.BenchmarkError("silo serve failed to become healthy")

        if has_podman:
            pod_log = open(os.path.join(run_dir, "diagnostics", "podman-service.log"), "w")
            podman_proc = subprocess.Popen(
                ["podman", "system", "service", "--time=0", f"unix://{podman_sock}"],
                stdout=pod_log, stderr=pod_log,
            )
            tracker.add_pid(podman_proc.pid)
            for _ in range(80):
                if os.path.exists(podman_sock):
                    try:
                        st_c, _ = _http_req(podman_conn, "GET", "/v4.0.0/libpod/_ping")
                        if st_c == 200:
                            break
                    except OSError:
                        pass
                time.sleep(0.05)
            else:
                raise bl.BenchmarkError("podman system service failed to start")

        def silo_call(mode: str, body_cmd: str, expect: str | None) -> dict[str, Any]:
            t0 = time.monotonic_ns()
            req_obj: dict[str, Any] = {
                "image": "alpine", "memory": f"{args.mem_mib}m",
                "pids": str(args.pids), "cpus": args.cpus, "timeout": f"{int(args.timeout)}s",
            }
            if mode == "command":
                req_obj["command"] = ["/bin/sh", "-c", body_cmd]
            else:
                req_obj["code"] = body_cmd
            payload = json.dumps(req_obj).encode("utf-8")
            t1 = time.monotonic_ns()
            try:
                hc, raw = _http_req(silo_conn, "POST", "/api/run", body=payload, headers={"Content-Type": "application/json"})
            except TimeoutError:
                t2 = time.monotonic_ns()
                return {"status": "timeout", "exit_code": -1, "reason": "http_timeout", "build_ms": (t1 - t0) / 1e6, "http_ms": (t2 - t1) / 1e6, "validate_ms": None, "total_ms": (t2 - t0) / 1e6}
            except OSError as exc:
                t2 = time.monotonic_ns()
                return {"status": "fail", "exit_code": -1, "reason": f"http_err:{exc}", "build_ms": (t1 - t0) / 1e6, "http_ms": (t2 - t1) / 1e6, "validate_ms": None, "total_ms": (t2 - t0) / 1e6}
            t2 = time.monotonic_ns()
            st, ex, rsn, _ = bl.validate_silo_api_response(hc, raw, expect)
            t3 = time.monotonic_ns()
            return {"status": st, "exit_code": ex, "reason": rsn, "build_ms": (t1 - t0) / 1e6, "create_ms": None, "start_ms": None, "wait_ms": (t2 - t1) / 1e6, "logs_ms": None, "validate_ms": (t3 - t2) / 1e6, "delete_ms": None, "total_ms": (t3 - t0) / 1e6}

        def podman_call(body_cmd: str, expect: str | None, cname: str, on_cid=None) -> dict[str, Any]:
            t0 = time.monotonic_ns()
            deadline_ns = t0 + int(args.timeout * 1e9)
            payload = json.dumps({
                "name": cname, "image": args.ext_image,
                "command": ["/bin/sh", "-c", body_cmd],
                "netns": {"nsmode": "private"},
                "resource_limits": {
                    "memory": {"limit": args.mem_mib * 1024 * 1024},
                    "pids": {"limit": args.pids},
                    "cpu": {"quota": max(1000, int(args.cpus * 100000)), "period": 100000},
                },
            }).encode("utf-8")
            t1 = time.monotonic_ns()
            c_st, c_raw = 0, b""
            s_st = w_st = l_st = d_st = None
            w_raw = l_raw = None
            cid = ""
            t2 = t3 = t4 = t5 = t6 = t7 = t1

            def _rem_conn() -> bl.UnixHTTPConnection:
                rem = (deadline_ns - time.monotonic_ns()) / 1e9
                if rem <= 0:
                    raise TimeoutError("total_deadline_exceeded")
                return bl.UnixHTTPConnection(podman_sock, timeout=max(0.5, rem))

            try:
                c_st, c_raw = _http_req(_rem_conn, "POST", "/v4.0.0/libpod/containers/create", body=payload, headers={"Content-Type": "application/json"})
                t2 = time.monotonic_ns()
                if c_st in (200, 201):
                    cobj = bl.parse_strict_json(c_raw)
                    cid = str(cobj.get("Id") or "").strip()
                    if cid:
                        tracker.add_container("podman", cid)
                        if on_cid is not None:
                            on_cid(cid)
                        s_st, _ = _http_req(_rem_conn, "POST", f"/v4.0.0/libpod/containers/{cid}/start")
                        t3 = time.monotonic_ns()
                        if s_st == 204:
                            w_st, w_raw = _http_req(_rem_conn, "POST", f"/v4.0.0/libpod/containers/{cid}/wait")
                            t4 = time.monotonic_ns()
                            if expect is not None:
                                l_st, l_raw = _http_req(_rem_conn, "GET", f"/v4.0.0/libpod/containers/{cid}/logs?stdout=true&stderr=true")
                            t5 = time.monotonic_ns()
                        else:
                            t4 = t5 = t3
            except (TimeoutError, OSError, bl.ResponseFormatError) as exc:
                if cid:
                    try:
                        _http_req(podman_conn, "DELETE", f"/v4.0.0/libpod/containers/{cid}?force=true")
                    except OSError:
                        pass
                t_end = time.monotonic_ns()
                return {"status": "timeout" if isinstance(exc, TimeoutError) else "fail", "exit_code": -1, "cid": cid, "reason": str(exc)[:80],
                        "build_ms": (t1 - t0) / 1e6, "create_ms": (t2 - t1) / 1e6, "start_ms": None, "wait_ms": None, "logs_ms": None, "validate_ms": None, "delete_ms": None, "total_ms": (t_end - t0) / 1e6}
            if cid:
                try:
                    d_st, _ = _http_req(_rem_conn, "DELETE", f"/v4.0.0/libpod/containers/{cid}?force=true")
                except (TimeoutError, OSError):
                    d_st = 0
            t6 = time.monotonic_ns()
            st, ex, rsn, _ = bl.validate_podman_api_result(c_st, c_raw, s_st, w_st, w_raw, l_st, l_raw, d_st, expect)
            t7 = time.monotonic_ns()
            return {
                "status": st, "exit_code": ex, "cid": cid, "reason": rsn,
                "build_ms": (t1 - t0) / 1e6, "create_ms": (t2 - t1) / 1e6,
                "start_ms": (t3 - t2) / 1e6 if s_st is not None else None,
                "wait_ms": (t4 - t3) / 1e6 if w_st is not None else None,
                "logs_ms": (t5 - t4) / 1e6 if l_st is not None else None,
                "validate_ms": (t7 - t6) / 1e6,
                "delete_ms": (t6 - t5) / 1e6 if d_st is not None else None,
                "total_ms": (t7 - t0) / 1e6,
            }

        def podman_detach_cli(expect: str, cname: str) -> dict[str, Any]:
            t0 = time.monotonic_ns()
            rc, cid_b, err, to = bl.run_cmd([
                "podman", "run", "-d", "--name", cname, "--network=none",
                f"--memory={args.mem_mib}m", f"--pids-limit={args.pids}", f"--cpus={args.cpus}",
                args.ext_image, "/bin/sh", "-c", f"echo {expect}",
            ], timeout=args.timeout)
            t1 = time.monotonic_ns()
            if to or rc != 0 or not cid_b.strip():
                return {"status": "timeout" if to else "fail", "exit_code": rc, "reason": f"run_rc_{rc}", "total_ms": (t1 - t0) / 1e6}
            cid = cid_b.decode().strip()
            tracker.add_container("podman", cid)
            w_rc, w_b, _, w_to = bl.run_cmd(["podman", "wait", cid], timeout=args.timeout)
            t2 = time.monotonic_ns()
            l_rc, l_b, _, _ = bl.run_cmd(["podman", "logs", cid], timeout=10)
            t3 = time.monotonic_ns()
            d_rc, _, _, _ = bl.run_cmd(["podman", "rm", "-f", cid], timeout=10)
            t4 = time.monotonic_ns()
            if w_to:
                return {"status": "timeout", "exit_code": -1, "reason": "wait_timeout", "total_ms": (t4 - t0) / 1e6}
            w_txt = w_b.decode(errors="replace").strip()
            if w_rc != 0 or w_txt != "0":
                return {"status": "fail", "exit_code": int(w_txt) if w_txt.isdigit() else -1, "reason": f"wait_{w_txt}", "total_ms": (t4 - t0) / 1e6}
            if l_rc != 0:
                return {"status": "fail", "exit_code": 0, "reason": "logs_failed", "total_ms": (t4 - t0) / 1e6}
            ok, rsn = bl.validate_exact_output(l_b.decode("utf-8", errors="replace"), expect)
            if not ok:
                return {"status": "fail", "exit_code": 0, "reason": rsn, "total_ms": (t4 - t0) / 1e6}
            if d_rc != 0:
                return {"status": "fail", "exit_code": 0, "reason": f"rm_rc_{d_rc}", "total_ms": (t4 - t0) / 1e6}
            return {"status": "ok", "exit_code": 0, "reason": "", "build_ms": 0.0, "create_ms": (t1 - t0) / 1e6, "start_ms": None, "wait_ms": (t2 - t1) / 1e6, "logs_ms": (t3 - t2) / 1e6, "validate_ms": 0.0, "delete_ms": (t4 - t3) / 1e6, "total_ms": (t4 - t0) / 1e6}

        # Effective limit checks
        limit_checks: dict[str, Any] = {}
        def _silo_lim_hold() -> None:
            silo_call("command", "sleep 2", None)
        lt = threading.Thread(target=_silo_lim_hold)
        lt.start()
        sts = wait_for_silo_state(tmp_rt, 1, 8)
        if sts:
            cpid = int(sts[0].get("pid") or 0)
            cg = sts[0].get("cgroup_dir")
            tracker.add_pid(cpid)
            tracker.add_cgroup(cg)
            limit_checks["silo"] = verify_limits_dict(cg, cpid, host_netns, args)
        else:
            limit_checks["silo"] = {"ok": False}
        lt.join(timeout=12)

        if has_podman:
            cname = f"silo-api-lim-{uuid.uuid4().hex[:8]}"
            p_raw = json.dumps({
                "name": cname, "image": args.ext_image, "command": ["/bin/sh", "-c", "sleep 3"],
                "netns": {"nsmode": "private"},
                "resource_limits": {"memory": {"limit": args.mem_mib * 1024 * 1024}, "pids": {"limit": args.pids}, "cpu": {"quota": max(1000, int(args.cpus * 100000)), "period": 100000}},
            }).encode("utf-8")
            cst, craw = _http_req(podman_conn, "POST", "/v4.0.0/libpod/containers/create", body=p_raw, headers={"Content-Type": "application/json"})
            cid = str(bl.parse_strict_json(craw).get("Id") or "") if cst in (200, 201) else ""
            if cid:
                tracker.add_container("podman", cid)
                _http_req(podman_conn, "POST", f"/v4.0.0/libpod/containers/{cid}/start")
                time.sleep(0.4)
                _, pcpid, pcg = inspect_ext_container("podman", cid)
                tracker.add_pid(pcpid)
                tracker.add_cgroup(pcg)
                limit_checks["podman"] = verify_limits_dict(pcg, pcpid, host_netns, args)
                _http_req(podman_conn, "DELETE", f"/v4.0.0/libpod/containers/{cid}?force=true")
            else:
                limit_checks["podman"] = {"ok": False}

        meta["limit_checks"] = limit_checks
        if args.strict and not all(v.get("ok") for v in limit_checks.values()):
            raise bl.BenchmarkError(f"strict mode: API limit verification failed: {limit_checks}")

        wu_csv = IncrementalCSV(os.path.join(run_dir, "warmups.csv"), ["session", "workload", "warmup_idx", "status", "exit_code", "total_ms", "reason"])
        att_csv = IncrementalCSV(os.path.join(run_dir, "attempts.csv"), ["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "build_ms", "create_ms", "start_ms", "wait_ms", "logs_ms", "validate_ms", "delete_ms", "total_ms", "reason"])
        mem_csv = IncrementalCSV(os.path.join(run_dir, "memory.csv"), ["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "note"])
        tp_csv = IncrementalCSV(os.path.join(run_dir, "throughput.csv"), ["session", "concurrency", "runtime", "rep", "attempts", "successes", "failures", "timeouts", "elapsed_ms", "jobs_per_sec"])
        tp_jobs_csv = IncrementalCSV(os.path.join(run_dir, "throughput_jobs.csv"), ["session", "concurrency", "runtime", "rep", "job_idx", "status", "exit_code", "start_ns", "end_ns", "elapsed_ms", "reason"])

        wls = [
            ("api_command_parity", "silo_api_cmd_echo", True),
            ("api_silo_code_mode", "silo_api_code_echo", False),
        ]
        if has_podman:
            wls.append(("api_command_parity", "podman_api_cmd_echo", True))
            wls.append(("cli_detached_ref", "podman_detach_cli_echo", False))

        for s_idx, seed in enumerate(seeds, 1):
            print(f"[API] Session {s_idx}/{args.sessions} (seed={seed})...")
            rng = random.Random(seed)
            for _g, wl, _p in wls:
                for wi in range(1, args.warmup + 1):
                    if wl == "silo_api_cmd_echo":
                        res = silo_call("command", f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER)
                    elif wl == "silo_api_code_echo":
                        res = silo_call("code", f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER)
                    elif wl == "podman_api_cmd_echo":
                        res = podman_call(f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER, f"silo-awu-{s_idx}-{wi}-{uuid.uuid4().hex[:6]}")
                    else:
                        res = podman_detach_cli(bl.OUTPUT_MARKER, f"silo-dwu-{s_idx}-{wi}-{uuid.uuid4().hex[:6]}")
                    wu_csv.write({"session": s_idx, "workload": wl, "warmup_idx": wi, "status": res["status"], "exit_code": res["exit_code"], "total_ms": round(res["total_ms"], 3), "reason": res["reason"]})
                    if args.strict and res["status"] != "ok":
                        raise bl.BenchmarkError(f"strict mode: API warmup failed ({wl} #{wi}: {res['reason']})")

            schedule = [(wl, a) for _g, wl, _p in wls for a in range(1, args.runs + 1)]
            rng.shuffle(schedule)
            rts = ["silo_serve"] + (["podman_service"] if has_podman else [])
            mem_waves = [(c, rt, rep) for c in args.concurrency for rt in rts for rep in range(1, args.mem_reps + 1)]
            tp_waves = [(c, rt, rep) for c in args.concurrency for rt in rts for rep in range(1, args.throughput_reps + 1)]
            rng.shuffle(mem_waves)
            rng.shuffle(tp_waves)
            with open(os.path.join(run_dir, "schedules", f"session-{s_idx}.json"), "w") as sf:
                json.dump({"session": s_idx, "seed": seed, "sequential": schedule, "memory_waves": mem_waves, "throughput_waves": tp_waves}, sf)

            wl_meta = {wl: (g, p) for g, wl, p in wls}
            for order_i, (wl, att_no) in enumerate(schedule, 1):
                grp, is_p = wl_meta[wl]
                if wl == "silo_api_cmd_echo":
                    res = silo_call("command", f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER)
                elif wl == "silo_api_code_echo":
                    res = silo_call("code", f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER)
                elif wl == "podman_api_cmd_echo":
                    res = podman_call(f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER, f"silo-ar-{s_idx}-{order_i}-{uuid.uuid4().hex[:6]}")
                else:
                    res = podman_detach_cli(bl.OUTPUT_MARKER, f"silo-dr-{s_idx}-{order_i}-{uuid.uuid4().hex[:6]}")
                row = {"session": s_idx, "order": order_i, "phase_group": grp, "workload": wl, "is_principal": is_p, "attempt": att_no, **res}
                for k in ("build_ms", "create_ms", "start_ms", "wait_ms", "logs_ms", "validate_ms", "delete_ms", "total_ms"):
                    if row.get(k) is not None:
                        row[k] = round(row[k], 3)
                att_csv.write(row)

            # Concurrent memory waves (actual in-guest readiness check + explicit kill release barrier)
            for conc, rt, rep in mem_waves:
                before_av = bl.read_memavail_kb()
                wave_cids: dict[int, str] = {}
                wave_res: list[dict[str, Any]] = [{} for _ in range(conc)]
                wave_lock = threading.Lock()
                hold_cmd = f"echo {bl.READY_MARKER} > /tmp/.silo_bench_ready && echo {bl.READY_MARKER}; exec sleep 60"
                def _mem_job(idx: int) -> None:
                    if rt == "silo_serve":
                        wave_res[idx] = silo_call("command", hold_cmd, None)
                    else:
                        def _rec(cid_val: str) -> None:
                            with wave_lock:
                                wave_cids[idx] = cid_val
                        wave_res[idx] = podman_call(hold_cmd, None, f"silo-am-{s_idx}-{conc}-{rep}-{idx}-{uuid.uuid4().hex[:6]}", on_cid=_rec)
                threads = [threading.Thread(target=_mem_job, args=(j,)) for j in range(conc)]
                for th in threads:
                    th.start()

                roots: list[int] = [silo_proc.pid] if rt == "silo_serve" else ([podman_proc.pid] if podman_proc else [])
                cg_sum_bytes = 0
                cg_seen = False
                ready_cnt = 0
                pid_ticks: list[tuple[int, str | None]] = []
                release_targets: list[str] = []
                if rt == "silo_serve":
                    deadline = time.monotonic() + 15.0
                    ready_pids: dict[int, dict[str, Any]] = {}
                    while time.monotonic() < deadline:
                        try:
                            hc, raw_cs = _http_req(silo_conn, "GET", "/api/containers")
                            if hc == 200:
                                cs = json.loads(raw_cs.decode("utf-8"))
                                for cobj in cs:
                                    st_info = cobj.get("State") or cobj
                                    cpid = int(st_info.get("pid") or 0)
                                    upper_dir = str(st_info.get("upper_dir") or "")
                                    if cpid > 0 and upper_dir:
                                        mpath = os.path.join(upper_dir, "tmp", ".silo_bench_ready")
                                        mtxt = bl.read_str_or_none(mpath)
                                        if mtxt is not None and bl.validate_exact_line(mtxt, bl.READY_MARKER)[0]:
                                            ready_pids[cpid] = st_info
                        except (OSError, json.JSONDecodeError):
                            pass
                        if len(ready_pids) >= conc:
                            break
                        time.sleep(0.04)
                    ready_cnt = len(ready_pids)
                    for cpid, st_obj in ready_pids.items():
                        release_targets.append(str(cpid))
                        cg = st_obj.get("cgroup_dir")
                        roots.append(cpid)
                        pid_ticks.append((cpid, bl.read_proc_start_ticks(cpid)))
                        tracker.add_pid(cpid)
                        if cg:
                            tracker.add_cgroup(cg)
                            m = bl.read_cgroup_metrics(cg)
                            if m["memory_current_bytes"] is not None:
                                cg_sum_bytes += int(m["memory_current_bytes"])
                                cg_seen = True
                else:
                    deadline = time.monotonic() + 18.0
                    live_cids: dict[str, tuple[int, str | None]] = {}
                    while time.monotonic() < deadline:
                        with wave_lock:
                            snap_items = list(wave_cids.values())
                        for cid in snap_items:
                            if cid in live_cids:
                                continue
                            try:
                                lhc, lraw = _http_req(podman_conn, "GET", f"/v4.0.0/libpod/containers/{cid}/logs?stdout=true&stderr=true")
                                if lhc == 200:
                                    sout, _ = bl.demux_podman_stream(lraw)
                                    if bl.validate_exact_line(sout.decode("utf-8", errors="replace"), bl.READY_MARKER)[0]:
                                        _, cpid, cg = inspect_ext_container("podman", cid)
                                        if cpid > 0:
                                            live_cids[cid] = (cpid, cg)
                            except (OSError, bl.StreamFormatError):
                                pass
                        if len(live_cids) >= conc:
                            break
                        time.sleep(0.05)
                    for cid, (cpid, cg) in live_cids.items():
                        release_targets.append(cid)
                        roots.append(cpid)
                        pid_ticks.append((cpid, bl.read_proc_start_ticks(cpid)))
                        tracker.add_pid(cpid)
                        pp = bl.read_proc_status_int(cpid, "PPid")
                        if pp and pp > 1:
                            roots.append(pp)
                        if cg:
                            tracker.add_cgroup(cg)
                            m = bl.read_cgroup_metrics(cg)
                            if m["memory_current_bytes"] is not None:
                                cg_sum_bytes += int(m["memory_current_bytes"])
                                cg_seen = True
                    ready_cnt = len(live_cids)

                live_before = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                rss_kb, pss_kb, _, tree_complete, tree_note = bl.collect_tree_mem_kb(roots)
                after_av = bl.read_memavail_kb()
                live_after = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                ov_ok, ov_note = bl.verify_overlap(conc, ready_cnt, live_before, live_after)
                if ov_ok and not tree_complete:
                    ov_ok = False
                    ov_note = f"incomplete_tree:{tree_note}"

                # Explicit release barrier (terminate all held workloads simultaneously)
                release_errs = 0
                for tgt in release_targets:
                    try:
                        if rt == "silo_serve":
                            r_hc, _ = _http_req(silo_conn, "POST", f"/api/containers/{tgt}/kill")
                        else:
                            r_hc, _ = _http_req(podman_conn, "POST", f"/v4.0.0/libpod/containers/{tgt}/kill?signal=KILL")
                        if r_hc not in (200, 204):
                            release_errs += 1
                    except OSError:
                        release_errs += 1
                for th in threads:
                    th.join(timeout=25)
                stuck_threads = sum(1 for th in threads if th.is_alive())
                if ov_ok and (release_errs > 0 or stuck_threads > 0):
                    ov_ok = False
                    ov_note = f"release_errs={release_errs},stuck_threads={stuck_threads}"
                drop_mib = ((before_av - after_av) / 1024.0) if (before_av is not None and after_av is not None) else None
                mem_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "verified_overlap": ov_ok,
                    "tree_rss_mib": round(rss_kb / 1024.0, 2) if (ov_ok and rss_kb is not None) else None,
                    "tree_pss_mib": round(pss_kb / 1024.0, 2) if (ov_ok and pss_kb is not None) else None,
                    "cgroup_sum_kib": round(cg_sum_bytes / 1024.0, 1) if (ov_ok and cg_seen) else None,
                    "memavail_drop_mib": round(drop_mib, 2) if (ov_ok and drop_mib is not None) else None,
                    "note": ov_note,
                })

            # Pure throughput bursts (ZERO sleeps, ZERO monitoring overhead)
            for conc, rt, rep in tp_waves:
                results: list[dict[str, Any]] = [{} for _ in range(conc)]
                def _tp_job(idx: int) -> None:
                    st_ns = time.monotonic_ns()
                    if rt == "silo_serve":
                        r = silo_call("command", f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER)
                    else:
                        r = podman_call(f"echo {bl.OUTPUT_MARKER}", bl.OUTPUT_MARKER, f"silo-atp-{s_idx}-{conc}-{rep}-{idx}-{uuid.uuid4().hex[:6]}")
                    en_ns = time.monotonic_ns()
                    results[idx] = {
                        "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                        "job_idx": idx, "status": r["status"], "exit_code": r["exit_code"],
                        "start_ns": st_ns, "end_ns": en_ns, "elapsed_ms": round((en_ns - st_ns) / 1e6, 3), "reason": r["reason"],
                    }
                t0 = time.monotonic_ns()
                threads = [threading.Thread(target=_tp_job, args=(i,)) for i in range(conc)]
                for th in threads:
                    th.start()
                for th in threads:
                    th.join()
                t1 = time.monotonic_ns()
                el_s = (t1 - t0) / 1e9
                ok_c = sum(1 for r in results if r["status"] == "ok")
                to_c = sum(1 for r in results if r["status"] == "timeout")
                fa_c = conc - ok_c - to_c
                for r in results:
                    tp_jobs_csv.write(r)
                tp_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "attempts": conc, "successes": ok_c, "failures": fa_c, "timeouts": to_c,
                    "elapsed_ms": round(el_s * 1000.0, 3),
                    "jobs_per_sec": round(ok_c / el_s, 3) if el_s > 0 else None,
                })

        if args.run_cold:
            cold_home = tempfile.mkdtemp(prefix="silo-api-cold-home-")
            cold_rt = tempfile.mkdtemp(prefix="silo-api-cold-rt-")
            try:
                t0 = time.monotonic_ns()
                rc, out, _, to = bl.run_cmd(
                    [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                     "--cpus", str(args.cpus), "/bin/sh", "-c", f"echo {bl.OUTPUT_MARKER}"],
                    env=make_silo_env(cold_rt, home_override=cold_home), timeout=90,
                )
                t1 = time.monotonic_ns()
                st = "timeout" if to else ("ok" if rc == 0 and bl.validate_exact_output(out.decode(errors="replace"), bl.OUTPUT_MARKER)[0] else "fail")
                att_csv.write({
                    "session": 0, "order": 1, "phase_group": "cold_cli_provision", "workload": "silo_alpine_cold_cli_pull",
                    "is_principal": False, "attempt": 1, "status": st, "exit_code": rc,
                    "total_ms": round((t1 - t0) / 1e6, 3), "reason": "" if st == "ok" else f"rc_{rc}",
                })
            finally:
                shutil.rmtree(cold_home, ignore_errors=True)
                shutil.rmtree(cold_rt, ignore_errors=True)

        wu_csv.close(); att_csv.close(); mem_csv.close(); tp_csv.close(); tp_jobs_csv.close()
    finally:
        for p in (silo_proc, podman_proc):
            if p and p.poll() is None:
                p.terminate()
                try:
                    p.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    p.kill()
                    p.wait(timeout=5)
        for fh in (silo_log, pod_log):
            if fh is not None:
                try:
                    fh.close()
                except OSError:
                    pass
        before_lo, after_lo = tracker.recover()
        with open(os.path.join(run_dir, "leftovers.json"), "w") as lf:
            json.dump({"before_recovery": before_lo, "after_recovery": after_lo}, lf, indent=2)
        with open(os.path.join(run_dir, "metadata.json"), "w") as mf:
            json.dump(meta, mf, indent=2)
        shutil.rmtree(tmp_rt, ignore_errors=True)

    validation = bl.write_report_from_run_dir(run_dir)
    print(f"[API] Done: {run_dir} (validation={validation['overall']})")
    return 0 if (not args.strict or validation["overall"] == "PASS") else 1


# ── Suite 3: KVM/QEMU (bench_kvm.sh) ─────────────────────────────────────────

def build_qemu_argv(machine: str, kernel: str, initrd: str, mem_mib: int) -> list[str]:
    if machine == "microvm":
        return [
            "qemu-system-x86_64", "-enable-kvm", "-cpu", "host",
            "-machine", "microvm,accel=kvm,pit=off,pic=off,rtc=off",
            "-m", f"{mem_mib}M", "-smp", "1", "-nodefaults", "-no-user-config",
            "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot",
            "-kernel", kernel, "-initrd", initrd, "-nic", "none",
            "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t",
        ]
    return [
        "qemu-system-x86_64", "-enable-kvm", "-cpu", "host",
        "-machine", "q35,accel=kvm",
        "-m", f"{mem_mib}M", "-smp", "1", "-nodefaults", "-no-user-config",
        "-display", "none", "-chardev", "stdio,id=ser0,signal=off", "-serial", "chardev:ser0", "-no-reboot",
        "-kernel", kernel, "-initrd", initrd, "-nic", "none",
        "-append", "console=ttyS0 loglevel=3 panic=-1 rdinit=/init",
    ]


def build_tiny_initrd(alpine_rootfs: str, out_path: str, hold_on_stdin: bool) -> str:
    """Build gzipped newc cpio initramfs using Silo's pinned Alpine BusyBox."""
    stage = tempfile.mkdtemp(prefix="silo-initrd-")
    try:
        for sub in ("bin", "dev", "proc", "sys", "etc", "lib"):
            os.makedirs(os.path.join(stage, sub), exist_ok=True)
        bb_src = os.path.join(alpine_rootfs, "bin", "busybox")
        if not os.path.isfile(bb_src):
            raise bl.BenchmarkError(f"missing Alpine busybox at {bb_src}")
        shutil.copy2(bb_src, os.path.join(stage, "bin", "busybox"))
        rel_src = os.path.join(alpine_rootfs, "etc", "alpine-release")
        if os.path.isfile(rel_src):
            shutil.copy2(rel_src, os.path.join(stage, "etc", "alpine-release"))
        lib_src = os.path.join(alpine_rootfs, "lib")
        if os.path.isdir(lib_src):
            for fn in os.listdir(lib_src):
                if fn.startswith("ld-musl-"):
                    shutil.copy2(os.path.join(lib_src, fn), os.path.join(stage, "lib", fn))
        for app in ("sh", "echo", "sleep", "poweroff", "mount", "cat"):
            os.symlink("/bin/busybox", os.path.join(stage, "bin", app))
        init_lines = [
            "#!/bin/sh",
            "mount -t proc proc /proc 2>/dev/null || true",
            "mount -t sysfs sysfs /sys 2>/dev/null || true",
            "mount -t devtmpfs devtmpfs /dev 2>/dev/null || true",
            f"echo {bl.READY_MARKER}",
        ]
        if hold_on_stdin:
            init_lines.append("read _")
            init_lines.append("echo BENCH_RELEASED")
        init_lines.append("poweroff -f")
        init_path = os.path.join(stage, "init")
        with open(init_path, "w") as f:
            f.write("\n".join(init_lines) + "\n")
        os.chmod(init_path, 0o755)

        p_find = subprocess.Popen(["find", ".", "-print0"], cwd=stage, stdout=subprocess.PIPE)
        p_cpio = subprocess.Popen(["cpio", "--null", "-o", "--format=newc"], cwd=stage, stdin=p_find.stdout, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
        assert p_find.stdout is not None and p_cpio.stdout is not None
        p_find.stdout.close()
        tmp_out = out_path + ".tmp"
        with gzip.open(tmp_out, "wb", compresslevel=1) as gz:
            shutil.copyfileobj(p_cpio.stdout, gz)
        p_find.wait(timeout=10)
        p_cpio.wait(timeout=10)
        os.replace(tmp_out, out_path)
        return bl.sha256_file(bb_src)
    finally:
        shutil.rmtree(stage, ignore_errors=True)


def effective_guest_mem_mib(args: argparse.Namespace) -> int:
    """Return decoupled QEMU guest RAM MiB (defaults to Silo --mem-mib when omitted)."""
    g = getattr(args, "guest_mem_mib", None)
    return int(g) if g is not None else int(args.mem_mib)


def prepare_kvm_artifacts(
    cache_dir: str,
    kernel_arg: str | None = None,
    manifest_path: str | None = None,
) -> dict[str, Any]:
    """Download/locate Alpine virt kernel and build shared fast & barrier initrds once."""
    os.makedirs(cache_dir, exist_ok=True)
    alpine_rootfs = os.path.join(os.path.expanduser("~"), ".silo", "images", "alpine", "rootfs")
    bb_src = os.path.join(alpine_rootfs, "bin", "busybox")
    if not os.path.isfile(bb_src):
        raise bl.BenchmarkError(f"missing cached Silo Alpine rootfs at {alpine_rootfs} (run a Silo alpine container once to populate cache)")
    rel_src = os.path.join(alpine_rootfs, "etc", "alpine-release")
    alpine_release = bl.read_str_or_none(rel_src) or "unknown"
    loader_sha = "unknown"
    lib_dir = os.path.join(alpine_rootfs, "lib")
    if os.path.isdir(lib_dir):
        for fn in sorted(os.listdir(lib_dir)):
            if fn.startswith("ld-musl-"):
                loader_sha = bl.sha256_file(os.path.join(lib_dir, fn))
                break

    kernel_path = kernel_arg or os.path.join(cache_dir, "vmlinuz-virt")
    if not os.path.isfile(kernel_path):
        url = "https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/x86_64/netboot/vmlinuz-virt"
        urllib.request.urlretrieve(url, kernel_path + ".tmp")
        os.replace(kernel_path + ".tmp", kernel_path)
    initrd_fast = os.path.join(cache_dir, "bench-initrd-fast.cpio.gz")
    initrd_barrier = os.path.join(cache_dir, "bench-initrd-barrier.cpio.gz")
    bb_sha = build_tiny_initrd(alpine_rootfs, initrd_fast, hold_on_stdin=False)
    build_tiny_initrd(alpine_rootfs, initrd_barrier, hold_on_stdin=True)
    manifest = {
        "created_utc": bl.utc_now(),
        "cache_dir": cache_dir,
        "kernel_path": kernel_path,
        "kernel_bytes": os.path.getsize(kernel_path),
        "kernel_sha256": bl.sha256_file(kernel_path),
        "initrd_fast_path": initrd_fast,
        "initrd_fast_sha256": bl.sha256_file(initrd_fast),
        "initrd_barrier_path": initrd_barrier,
        "initrd_barrier_sha256": bl.sha256_file(initrd_barrier),
        "busybox_sha256": bb_sha,
        "loader_sha256": loader_sha,
        "alpine_release": alpine_release,
    }
    if manifest_path:
        os.makedirs(os.path.dirname(os.path.abspath(manifest_path)), exist_ok=True)
        with open(manifest_path, "w") as mf:
            json.dump(manifest, mf, indent=2)
    return manifest


def verify_kvm_artifact_hashes(
    actual: dict[str, Any],
    expected: dict[str, str | None],
) -> tuple[bool, str]:
    """Verify kernel, initramfs, and BusyBox SHA-256 hashes match expected manifest values."""
    mismatches: list[str] = []
    for key, exp in expected.items():
        if not exp:
            continue
        act = str(actual.get(key) or "").strip().lower()
        if act != exp.strip().lower():
            mismatches.append(f"{key}: expected {exp.strip().lower()}, got {act}")
    if mismatches:
        return False, "; ".join(mismatches)
    return True, "all expected artifact hashes match"


def run_kvm_suite(args: argparse.Namespace) -> int:
    if not os.path.exists("/dev/kvm") or not os.access("/dev/kvm", os.R_OK | os.W_OK):
        raise bl.BenchmarkError("/dev/kvm is missing or not read/writable")
    if not shutil.which("qemu-system-x86_64"):
        raise bl.BenchmarkError("qemu-system-x86_64 not found")

    guest_mem_mib = effective_guest_mem_mib(args)
    meta = bl.collect_build_and_host_metadata(REPO_ROOT, args.bin)
    meta["suite"] = "kvm"
    meta["timestamp_utc"] = bl.utc_now()
    meta["strict"] = args.strict
    if getattr(args, "config_id", None):
        meta["config_id"] = args.config_id
        meta["primary_candidate"] = bool(getattr(args, "primary_candidate", False))
    meta["sessions"] = args.sessions
    meta["warmup"] = args.warmup
    meta["runs_per_session"] = args.runs
    meta["mem_reps"] = args.mem_reps
    meta["throughput_reps"] = args.throughput_reps
    meta["concurrency_levels"] = list(args.concurrency)
    seeds = [args.seed_base + s * 1009 for s in range(args.sessions)]
    meta["seeds"] = seeds
    meta["limits"] = {
        "memory_mib": args.mem_mib,
        "memory_bytes": args.mem_mib * 1024 * 1024,
        "guest_memory_mib": guest_mem_mib,
        "guest_memory_bytes": guest_mem_mib * 1024 * 1024,
        "pids": args.pids,
        "cpus": args.cpus,
        "cpu_max": f"{max(1000, int(args.cpus * 100000))} 100000",
        "network": "isolated",
        "timeout_sec": args.timeout,
    }
    meta["summary_metrics"] = [("boot_to_ready", "boot_to_ready_ms"), ("full_exit", "full_exit_ms")]
    common_strict_prechecks(args, meta)

    run_dir = make_run_dir(args.out_dir, "kvm", meta["harness_git_short"])
    tmp_rt = tempfile.mkdtemp(prefix="silo-kvm-pub-")
    silo_env = make_silo_env(tmp_rt)
    tracker = ResourceTracker(tmp_rt)
    host_netns = bl.read_netns(os.getpid())
    os.makedirs(args.cache_dir, exist_ok=True)
    open_csvs: list[IncrementalCSV] = []

    try:
        alpine_rootfs = os.path.join(os.path.expanduser("~"), ".silo", "images", "alpine", "rootfs")
        silo_id = probe_alpine_identity(
            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids), "--cpus", str(args.cpus)],
            env=silo_env,
        )
        kernel_path = args.kernel or os.path.join(args.cache_dir, "vmlinuz-virt")
        initrd_fast = os.path.join(args.cache_dir, "bench-initrd-fast.cpio.gz")
        initrd_barrier = os.path.join(args.cache_dir, "bench-initrd-barrier.cpio.gz")
        if getattr(args, "skip_build_artifacts", False):
            for req_p in (kernel_path, initrd_fast, initrd_barrier):
                if not os.path.isfile(req_p):
                    raise bl.BenchmarkError(f"--skip-build-artifacts set, but missing {req_p}")
            bb_sha = bl.sha256_file(os.path.join(alpine_rootfs, "bin", "busybox"))
        else:
            if not os.path.isfile(kernel_path):
                url = "https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/x86_64/netboot/vmlinuz-virt"
                urllib.request.urlretrieve(url, kernel_path + ".tmp")
                os.replace(kernel_path + ".tmp", kernel_path)
            bb_sha = build_tiny_initrd(alpine_rootfs, initrd_fast, hold_on_stdin=False)
            build_tiny_initrd(alpine_rootfs, initrd_barrier, hold_on_stdin=True)

        actual_art_hashes = {
            "kernel_sha256": bl.sha256_file(kernel_path),
            "initrd_fast_sha256": bl.sha256_file(initrd_fast),
            "initrd_barrier_sha256": bl.sha256_file(initrd_barrier),
            "busybox_sha256": bb_sha,
        }
        exp_art_hashes = {
            "kernel_sha256": getattr(args, "expected_kernel_sha256", None),
            "initrd_fast_sha256": getattr(args, "expected_initrd_fast_sha256", None),
            "initrd_barrier_sha256": getattr(args, "expected_initrd_barrier_sha256", None),
            "busybox_sha256": getattr(args, "expected_busybox_sha256", None),
        }
        ah_ok, ah_detail = verify_kvm_artifact_hashes(actual_art_hashes, exp_art_hashes)
        if args.strict and not ah_ok:
            raise bl.BenchmarkError(f"strict mode: KVM artifact hash mismatch: {ah_detail}")

        q35_argv = build_qemu_argv("q35", kernel_path, initrd_fast, guest_mem_mib)
        mvm_argv = build_qemu_argv("microvm", kernel_path, initrd_fast, guest_mem_mib)
        rc, qver_b, _, _ = bl.run_cmd(["qemu-system-x86_64", "--version"])
        qver = qver_b.decode(errors="replace").splitlines()[0].strip() if rc == 0 and qver_b else "unknown"
        has_microvm = bl.run_cmd(["qemu-system-x86_64", "-machine", "microvm,help"])[0] == 0

        ksm = bl.read_str_or_none("/sys/kernel/mm/ksm/run")
        meta["qemu_artifacts"] = {
            "qemu_version": qver,
            "kernel_path": kernel_path,
            "kernel_bytes": os.path.getsize(kernel_path),
            "kernel_sha256": actual_art_hashes["kernel_sha256"],
            "initrd_fast_sha256": actual_art_hashes["initrd_fast_sha256"],
            "initrd_barrier_sha256": actual_art_hashes["initrd_barrier_sha256"],
            "busybox_sha256": bb_sha,
            "artifact_hash_check": {"ok": ah_ok, "detail": ah_detail},
            "ksm_run": ksm,
            "guest_mem_mib": guest_mem_mib,
            "q35_argv": q35_argv,
            "microvm_argv": mvm_argv if has_microvm else None,
        }
        meta["engines"] = {
            "silo": {"version": "silo", "transport": "cli", "storage_driver": "overlayfs (kernel)", "cache_verified": True, **silo_id},
            "qemu_kvm_q35": {"version": qver, "transport": "serial-stdio", "storage_driver": "initramfs", "cache_verified": True, "alpine_release": silo_id["alpine_release"], "busybox_sha256": bb_sha, "loader_sha256": silo_id["loader_sha256"]},
        }
        if has_microvm:
            meta["engines"]["qemu_kvm_microvm"] = {"version": qver, "transport": "serial-stdio", "storage_driver": "initramfs", "cache_verified": True, "alpine_release": silo_id["alpine_release"], "busybox_sha256": bb_sha, "loader_sha256": silo_id["loader_sha256"]}
        meta["alpine_parity_check"] = {"ok": True, "detail": "QEMU initramfs built directly from Silo's cached Alpine BusyBox & loader"}

        # Preflight self-test (fails loudly with full serial output & panic classification!)
        for label, argv in [("q35", q35_argv)] + ([("microvm", mvm_argv)] if has_microvm else []):
            prc, pout, perr, pto = bl.run_cmd(argv, timeout=20, stdin_data=b"")
            pklass = bl.classify_kvm_failure(prc, pto, pout, perr, None, bl.READY_MARKER)
            if pklass != "ok":
                diag_body = (
                    f"CLASS={pklass}\nEXIT_CODE={prc}\nTIMED_OUT={pto}\nSECONDARY_ERROR=None\n"
                    f"GUEST_MEM_MIB={guest_mem_mib}\nARGV={json.dumps(argv)}\n---STDOUT---\n"
                ).encode("utf-8") + pout + b"\n---STDERR---\n" + perr
                save_diag(run_dir, f"preflight-{label}.log", diag_body)
                if label == "q35" or args.strict:
                    raise bl.BenchmarkError(f"QEMU {label} preflight failed (class={pklass}, rc={prc}, to={pto})")
                has_microvm = False

        # Verify Silo effective limits
        sjob = BarrierJob(
            [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
             "--cpus", str(args.cpus), "-t", "15s", "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _"],
            silo_env,
        )
        sjob.start()
        assert sjob.proc is not None
        tracker.add_pid(sjob.proc.pid)
        limit_checks: dict[str, Any] = {}
        if sjob.wait_ready(10):
            sts = wait_for_silo_state(tmp_rt, 1, 5)
            if sts:
                cpid = int(sts[0].get("pid") or 0)
                cg = sts[0].get("cgroup_dir")
                tracker.add_pid(cpid)
                tracker.add_cgroup(cg)
                limit_checks["silo"] = verify_limits_dict(cg, cpid, host_netns, args)
        sjob.release()
        sjob.finish(10)
        meta["limit_checks"] = limit_checks
        if args.strict and not limit_checks.get("silo", {}).get("ok"):
            raise bl.BenchmarkError(f"strict mode: Silo limit check failed: {limit_checks}")

        wu_csv = IncrementalCSV(os.path.join(run_dir, "warmups.csv"), ["session", "workload", "warmup_idx", "status", "exit_code", "boot_to_ready_ms", "full_exit_ms", "reason"])
        att_csv = IncrementalCSV(os.path.join(run_dir, "attempts.csv"), ["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "boot_to_ready_ms", "full_exit_ms", "reason", "diag"])
        mem_csv = IncrementalCSV(os.path.join(run_dir, "memory.csv"), ["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "failure_class", "note"])
        tp_csv = IncrementalCSV(os.path.join(run_dir, "throughput.csv"), ["session", "concurrency", "runtime", "rep", "attempts", "successes", "failures", "timeouts", "elapsed_ms", "jobs_per_sec"])
        tp_jobs_csv = IncrementalCSV(os.path.join(run_dir, "throughput_jobs.csv"), ["session", "concurrency", "runtime", "rep", "job_idx", "status", "exit_code", "start_ns", "end_ns", "elapsed_ms", "boot_to_ready_ms", "process_exit_ms", "reason"])
        open_csvs = [wu_csv, att_csv, mem_csv, tp_csv, tp_jobs_csv]

        def run_one_exec(cmd: list[str], env: dict[str, str] | None, diag_name: str, save_fail_diag: bool = True) -> tuple[str, int, float | None, float, str, str]:
            jb = BarrierJob(cmd, env, marker=bl.READY_MARKER)
            jb.start()
            assert jb.proc is not None
            tracker.add_pid(jb.proc.pid)
            ok = jb.finish(args.timeout)
            stdout_b = bytes(jb.stdout_buf)
            stderr_b = bytes(jb.stderr_buf)
            br_ms = ((jb.ready_ns - jb.start_ns) / 1e6) if jb.ready_ns is not None else None
            fe_ms = ((jb.exit_ns - jb.start_ns) / 1e6) if jb.exit_ns is not None else 0.0
            klass = bl.classify_kvm_failure(jb.exit_code, jb.timed_out, stdout_b, stderr_b, jb.comm_error, bl.READY_MARKER)
            if (not ok) or klass != "ok":
                if klass == "ok":
                    klass = "nonzero_exit"
                diag_rel = ""
                if save_fail_diag:
                    diag_body = (
                        f"CLASS={klass}\nEXIT_CODE={jb.exit_code}\nTIMED_OUT={jb.timed_out}\n"
                        f"SECONDARY_ERROR={jb.comm_error}\nBOOT_TO_READY_MS={br_ms}\nFULL_EXIT_MS={fe_ms:.3f}\n"
                        f"GUEST_MEM_MIB={guest_mem_mib}\nARGV={json.dumps(cmd)}\n---STDOUT---\n"
                    ).encode("utf-8") + stdout_b + b"\n---STDERR---\n" + stderr_b
                    diag_rel = save_diag(run_dir, diag_name, diag_body)
                status = "timeout" if klass == "timeout" else "fail"
                return status, (jb.exit_code if jb.exit_code is not None else -1), br_ms, fe_ms, klass, diag_rel
            return "ok", 0, br_ms, fe_ms, "", ""

        wls: list[tuple[str, list[str], dict[str, str] | None]] = [
            ("silo_alpine", [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids), "--cpus", str(args.cpus), "/bin/sh", "-c", f"echo {bl.READY_MARKER}"], silo_env),
            ("qemu_kvm_q35", q35_argv, None),
        ]
        if has_microvm:
            wls.append(("qemu_kvm_microvm", mvm_argv, None))
        wl_map = {n: (c, e) for n, c, e in wls}

        for s_idx, seed in enumerate(seeds, 1):
            print(f"[KVM] [{meta.get('config_id', f'guest-{guest_mem_mib}m')}] Session {s_idx}/{args.sessions} (seed={seed})...", flush=True)
            rng = random.Random(seed)
            for wl, cmd, env in wls:
                for wi in range(1, args.warmup + 1):
                    st, rc, br, fe, rsn, _ = run_one_exec(cmd, env, f"wu-s{s_idx}-{wl}-{wi}.log")
                    wu_csv.write({"session": s_idx, "workload": wl, "warmup_idx": wi, "status": st, "exit_code": rc, "boot_to_ready_ms": round(br, 3) if br is not None else None, "full_exit_ms": round(fe, 3), "reason": rsn})
                    if args.strict and st != "ok":
                        raise bl.BenchmarkError(f"strict mode: KVM warmup failed ({wl} #{wi}: {rsn})")

            schedule = [(wl, a) for wl, _, _ in wls for a in range(1, args.runs + 1)]
            rng.shuffle(schedule)
            rts = [n for n, _, _ in wls]
            mem_waves = [(c, rt, rep) for c in args.concurrency for rt in rts for rep in range(1, args.mem_reps + 1)]
            tp_waves = [(c, rt, rep) for c in args.concurrency for rt in rts for rep in range(1, args.throughput_reps + 1)]
            rng.shuffle(mem_waves)
            rng.shuffle(tp_waves)
            with open(os.path.join(run_dir, "schedules", f"session-{s_idx}.json"), "w") as sf:
                json.dump({"session": s_idx, "seed": seed, "sequential": schedule, "memory_waves": mem_waves, "throughput_waves": tp_waves}, sf)

            for order_i, (wl, att_no) in enumerate(schedule, 1):
                cmd, env = wl_map[wl]
                st, rc, br, fe, rsn, diag_rel = run_one_exec(cmd, env, f"att-s{s_idx}-{wl}-{att_no}.log")
                att_csv.write({
                    "session": s_idx, "order": order_i, "phase_group": "cached_exec", "workload": wl,
                    "is_principal": True, "attempt": att_no, "status": st, "exit_code": rc,
                    "boot_to_ready_ms": round(br, 3) if br is not None else None, "full_exit_ms": round(fe, 3),
                    "reason": rsn, "diag": diag_rel,
                })

            # Synchronized concurrent memory (strict BENCH_READY + BENCH_RELEASED + timestamp order!)
            for conc, rt, rep in mem_waves:
                before_av = bl.read_memavail_kb()
                jobs: list[BarrierJob] = []
                for _j in range(conc):
                    if rt == "silo_alpine":
                        cmd = [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                               "--cpus", str(args.cpus), "-t", "30s", "/bin/sh", "-c", f"echo {bl.READY_MARKER}; read _; echo BENCH_RELEASED"]
                        env = silo_env
                    elif rt == "qemu_kvm_q35":
                        cmd, env = build_qemu_argv("q35", kernel_path, initrd_barrier, guest_mem_mib), None
                    else:
                        cmd, env = build_qemu_argv("microvm", kernel_path, initrd_barrier, guest_mem_mib), None
                    jb = BarrierJob(cmd, env, marker=bl.READY_MARKER, released_marker="BENCH_RELEASED")
                    jb.start()
                    assert jb.proc is not None
                    tracker.add_pid(jb.proc.pid)
                    jobs.append(jb)

                ready_cnt = sum(
                    1 for jb in jobs
                    if jb.wait_ready(25) and jb.ready_ns is not None and not bl.has_guest_panic(bytes(jb.stdout_buf), bytes(jb.stderr_buf))
                )
                roots = [jb.proc.pid for jb in jobs if jb.proc]
                pid_ticks = [(p, bl.read_proc_start_ticks(p)) for p in roots]
                cg_sum_bytes = 0
                cg_seen = False
                if rt == "silo_alpine":
                    for st_obj in wait_for_silo_state(tmp_rt, conc, 5):
                        cpid = int(st_obj.get("pid") or 0)
                        cg = st_obj.get("cgroup_dir")
                        if cpid > 0:
                            roots.append(cpid)
                            tracker.add_pid(cpid)
                        if cg:
                            tracker.add_cgroup(cg)
                            m = bl.read_cgroup_metrics(cg)
                            if m["memory_current_bytes"] is not None:
                                cg_sum_bytes += int(m["memory_current_bytes"])
                                cg_seen = True
                live_before = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                rss_kb, pss_kb, _, tree_complete, tree_note = bl.collect_tree_mem_kb(roots)
                after_av = bl.read_memavail_kb()
                live_after = sum(1 for p, t in pid_ticks if bl.pid_alive_with_ticks(p, t))
                ov_ok, ov_note = bl.verify_overlap(conc, ready_cnt, live_before, live_after)
                if ov_ok and not tree_complete:
                    ov_ok = False
                    ov_note = f"incomplete_tree:{tree_note}"

                release_oks = [jb.release() for jb in jobs]
                failed_after_release = 0
                wave_classes: list[str] = []
                for j_idx, jb in enumerate(jobs):
                    ok_fin = jb.finish(20)
                    stdout_b = bytes(jb.stdout_buf)
                    stderr_b = bytes(jb.stderr_buf)
                    ts_order_ok = (
                        jb.ready_ns is not None
                        and jb.released_ns is not None
                        and jb.exit_ns is not None
                        and (jb.start_ns <= jb.ready_ns <= jb.released_ns <= jb.exit_ns)
                    )
                    klass = bl.classify_kvm_failure(
                        jb.exit_code, jb.timed_out, stdout_b, stderr_b, jb.comm_error,
                        bl.READY_MARKER, released_marker="BENCH_RELEASED", released_ns=jb.released_ns,
                    )
                    if (not ok_fin) or (not release_oks[j_idx]) or (not ts_order_ok) or klass != "ok":
                        if klass == "ok":
                            klass = "bad_timestamp_order" if not ts_order_ok else ("comm_failure" if not release_oks[j_idx] else "nonzero_exit")
                        failed_after_release += 1
                        wave_classes.append(klass)
                        save_diag(
                            run_dir, f"mem-s{s_idx}-{rt}-c{conc}-r{rep}-j{j_idx}.log",
                            (
                                f"CLASS={klass}\nEXIT_CODE={jb.exit_code}\nTIMED_OUT={jb.timed_out}\n"
                                f"SECONDARY_ERROR={jb.comm_error}\nRELEASE_CALL_OK={release_oks[j_idx]}\n"
                                f"RELEASED={jb.released_ns is not None}\nTS_ORDER_OK={ts_order_ok}\n"
                                f"GUEST_MEM_MIB={guest_mem_mib}\nARGV={json.dumps(jb.cmd)}\n---STDOUT---\n"
                            ).encode("utf-8") + stdout_b + b"\n---STDERR---\n" + stderr_b,
                        )
                fail_cls = ""
                if failed_after_release > 0:
                    ov_ok = False
                    # Prefer panic class over secondary errors when summarizing the wave
                    for pref in ("guest_memory_panic", "boot_failure", "insufficient_resources", "timeout"):
                        if pref in wave_classes:
                            fail_cls = pref
                            break
                    if not fail_cls:
                        fail_cls = wave_classes[0]
                    ov_note = f"{fail_cls};failed_jobs={failed_after_release}" if ov_note == "verified" else f"{fail_cls};{ov_note};failed_jobs={failed_after_release}"
                elif not ov_ok:
                    fail_cls = "incomplete_tree" if not tree_complete else "overlap_failed"
                drop_mib = ((before_av - after_av) / 1024.0) if (before_av is not None and after_av is not None) else None
                mem_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "verified_overlap": ov_ok,
                    "tree_rss_mib": round(rss_kb / 1024.0, 2) if (ov_ok and rss_kb is not None) else None,
                    "tree_pss_mib": round(pss_kb / 1024.0, 2) if (ov_ok and pss_kb is not None) else None,
                    "cgroup_sum_kib": round(cg_sum_bytes / 1024.0, 1) if (ov_ok and cg_seen) else None,
                    "memavail_drop_mib": round(drop_mib, 2) if (ov_ok and drop_mib is not None) else None,
                    "failure_class": fail_cls,
                    "note": ov_note,
                })

            # Pure throughput bursts (ZERO sleeps, ZERO monitoring overhead, exact elapsed_ms)
            for conc, rt, rep in tp_waves:
                results: list[dict[str, Any]] = [{} for _ in range(conc)]
                fail_diags: list[tuple[str, bytes]] = []
                diag_lock = threading.Lock()
                def _kvm_tp(idx: int) -> None:
                    cmd, env = wl_map[rt]
                    st_ns = time.monotonic_ns()
                    jb = BarrierJob(cmd, env, marker=bl.READY_MARKER)
                    jb.start()
                    assert jb.proc is not None
                    tracker.add_pid(jb.proc.pid)
                    ok = jb.finish(args.timeout)
                    en_ns = time.monotonic_ns()
                    stdout_b = bytes(jb.stdout_buf)
                    stderr_b = bytes(jb.stderr_buf)
                    br_ms = ((jb.ready_ns - jb.start_ns) / 1e6) if jb.ready_ns is not None else None
                    pe_ms = ((jb.exit_ns - jb.start_ns) / 1e6) if jb.exit_ns is not None else None
                    klass = bl.classify_kvm_failure(jb.exit_code, jb.timed_out, stdout_b, stderr_b, jb.comm_error, bl.READY_MARKER)
                    if (not ok) or klass != "ok":
                        if klass == "ok":
                            klass = "nonzero_exit"
                        status = "timeout" if klass == "timeout" else "fail"
                        with diag_lock:
                            fail_diags.append((
                                f"tp-s{s_idx}-{rt}-{conc}-{rep}-{idx}.log",
                                (
                                    f"CLASS={klass}\nEXIT_CODE={jb.exit_code}\nTIMED_OUT={jb.timed_out}\n"
                                    f"SECONDARY_ERROR={jb.comm_error}\nGUEST_MEM_MIB={guest_mem_mib}\n"
                                    f"ARGV={json.dumps(cmd)}\n---STDOUT---\n"
                                ).encode("utf-8") + stdout_b + b"\n---STDERR---\n" + stderr_b,
                            ))
                    else:
                        status, klass = "ok", ""
                    results[idx] = {
                        "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                        "job_idx": idx, "status": status, "exit_code": jb.exit_code if jb.exit_code is not None else -1,
                        "start_ns": st_ns, "end_ns": en_ns,
                        "elapsed_ms": round((en_ns - st_ns) / 1e6, 3),
                        "boot_to_ready_ms": round(br_ms, 3) if br_ms is not None else None,
                        "process_exit_ms": round(pe_ms, 3) if pe_ms is not None else None,
                        "reason": klass,
                    }
                t0 = time.monotonic_ns()
                threads = [threading.Thread(target=_kvm_tp, args=(i,)) for i in range(conc)]
                for th in threads:
                    th.start()
                for th in threads:
                    th.join()
                t1 = time.monotonic_ns()
                el_s = (t1 - t0) / 1e9
                for fname, dbody in fail_diags:
                    save_diag(run_dir, fname, dbody)
                ok_c = sum(1 for r in results if r["status"] == "ok")
                to_c = sum(1 for r in results if r["status"] == "timeout")
                fa_c = conc - ok_c - to_c
                for r in results:
                    tp_jobs_csv.write(r)
                tp_csv.write({
                    "session": s_idx, "concurrency": conc, "runtime": rt, "rep": rep,
                    "attempts": conc, "successes": ok_c, "failures": fa_c, "timeouts": to_c,
                    "elapsed_ms": round(el_s * 1000.0, 3),
                    "jobs_per_sec": round(ok_c / el_s, 3) if el_s > 0 else None,
                })

        if args.run_cold:
            cold_home = tempfile.mkdtemp(prefix="silo-kvm-cold-home-")
            cold_rt = tempfile.mkdtemp(prefix="silo-kvm-cold-rt-")
            try:
                st, rc, br, fe, rsn, diag_rel = run_one_exec(
                    [args.bin, "run", "--image", "alpine", "-m", f"{args.mem_mib}m", "--pids", str(args.pids),
                     "--cpus", str(args.cpus), "/bin/sh", "-c", f"echo {bl.READY_MARKER}"],
                    make_silo_env(cold_rt, home_override=cold_home),
                    "cold-kvm-silo-provision.log",
                )
                att_csv.write({
                    "session": 0, "order": 1, "phase_group": "cold_cli_provision", "workload": "silo_alpine_cold_pull",
                    "is_principal": False, "attempt": 1, "status": st, "exit_code": rc,
                    "boot_to_ready_ms": round(br, 3) if br is not None else None, "full_exit_ms": round(fe, 3),
                    "reason": rsn, "diag": diag_rel,
                })
            finally:
                shutil.rmtree(cold_home, ignore_errors=True)
                shutil.rmtree(cold_rt, ignore_errors=True)

        wu_csv.close(); att_csv.close(); mem_csv.close(); tp_csv.close(); tp_jobs_csv.close()
        open_csvs = []
    finally:
        for _cf in open_csvs:
            try:
                _cf.close()
            except OSError:
                pass
        before_lo, after_lo = tracker.recover()
        with open(os.path.join(run_dir, "leftovers.json"), "w") as lf:
            json.dump({"before_recovery": before_lo, "after_recovery": after_lo}, lf, indent=2)
        with open(os.path.join(run_dir, "metadata.json"), "w") as mf:
            json.dump(meta, mf, indent=2)
        shutil.rmtree(tmp_rt, ignore_errors=True)
        # Always write report/validation even if preflight or warmup aborted early
        try:
            bl.write_report_from_run_dir(run_dir)
        except Exception:
            pass

    validation = bl.write_report_from_run_dir(run_dir)
    print(f"[KVM] Done: {run_dir} (validation={validation['overall']})")
    return 0 if (not args.strict or validation["overall"] == "PASS") else 1


# ── CLI Argument Parser ──────────────────────────────────────────────────────

def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description="Strict publication-grade Silo benchmark driver")
    sub = p.add_subparsers(dest="suite", required=True)

    pr = sub.add_parser("regen", help="Regenerate summary.csv, validation.json, and report.md offline")
    pr.add_argument("run_dir")
    pr.add_argument("--strict", action="store_true", help="Exit non-zero if validation overall != PASS")

    pp = sub.add_parser("prepare-kvm-artifacts", help="Build shared KVM kernel & initrd artifacts once")
    pp.add_argument("--cache-dir", default=os.environ.get("KVM_CACHE_DIR", os.path.expanduser("~/.cache/silo-kvm-bench")))
    pp.add_argument("--kernel", default=os.environ.get("KVM_KERNEL", None))
    pp.add_argument("--manifest", required=True)

    pm = sub.add_parser("m05-report", help="Generate consolidated M05 RAM sensitivity report")
    pm.add_argument("base_dir")

    for name in ("cli", "api", "kvm"):
        sp = sub.add_parser(name)
        sp.add_argument("--bin", default=os.environ.get("SILO_BIN", os.path.join(REPO_ROOT, "silo")))
        sp.add_argument("--out-dir", default=os.environ.get("BENCH_OUT_DIR", os.path.join(REPO_ROOT, "docs", "benchmarks")))
        sp.add_argument("--expected-sha256", default=os.environ.get("EXPECTED_SILO_SHA256", "").strip() or None)
        sp.add_argument("--regen", default=None, help="Alias for offline regeneration")
        sp.add_argument("--smoke", action="store_true", help="Fast sanity preset")
        sp.add_argument("--strict", dest="strict", action="store_true", default=True)
        sp.add_argument("--no-strict", dest="strict", action="store_false")
        sp.add_argument("--allow-dirty", action="store_true")
        sp.add_argument("--allow-missing-engines", action="store_true")
        sp.add_argument("--allow-image-mismatch", action="store_true")
        sp.add_argument("--run-cold", action="store_true", default=os.environ.get("BENCH_RUN_COLD", "0") == "1")
        sp.add_argument("--sessions", type=int, default=3)
        sp.add_argument("--runs", type=int, default=100)
        sp.add_argument("--warmup", type=int, default=5)
        sp.add_argument("--mem-reps", type=int, default=10)
        sp.add_argument("--throughput-reps", type=int, default=10)
        sp.add_argument("--concurrency", default="1,5,10")
        sp.add_argument("--seed-base", type=int, default=20261219)
        sp.add_argument("--mem-mib", type=int, default=64)
        sp.add_argument("--guest-mem-mib", type=int, default=(int(os.environ["KVM_GUEST_MEM_MIB"]) if os.environ.get("KVM_GUEST_MEM_MIB") else None))
        sp.add_argument("--config-id", default=None)
        sp.add_argument("--primary-candidate", action="store_true")
        sp.add_argument("--skip-build-artifacts", action="store_true")
        sp.add_argument("--expected-kernel-sha256", default=None)
        sp.add_argument("--expected-initrd-fast-sha256", default=None)
        sp.add_argument("--expected-initrd-barrier-sha256", default=None)
        sp.add_argument("--expected-busybox-sha256", default=None)
        sp.add_argument("--pids", type=int, default=50)
        sp.add_argument("--cpus", type=float, default=1.0)
        sp.add_argument("--timeout", type=float, default=20.0)
        sp.add_argument("--ext-image", default=os.environ.get("EXT_IMAGE", "docker.io/library/alpine:3.21.3"))
        sp.add_argument("--engines", default="silo,podman")
        sp.add_argument("--port", type=int, default=int(os.environ.get("SILO_BENCH_PORT", "18089")))
        sp.add_argument("--cache-dir", default=os.environ.get("KVM_CACHE_DIR", os.path.expanduser("~/.cache/silo-kvm-bench")))
        sp.add_argument("--kernel", default=os.environ.get("KVM_KERNEL", None))
    return p


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    if args.suite == "regen":
        val = bl.write_report_from_run_dir(args.run_dir)
        print(f"Regenerated {args.run_dir} offline (overall={val['overall']}, data_integrity={val['data_integrity']}, execution_reliability={val['execution_reliability']}).")
        return 1 if (args.strict and val["overall"] != "PASS") else 0
    if args.suite == "prepare-kvm-artifacts":
        try:
            manifest = prepare_kvm_artifacts(args.cache_dir, args.kernel, args.manifest)
            print(json.dumps(manifest, indent=2))
            return 0
        except bl.BenchmarkError as exc:
            print(f"[BENCHMARK ERROR] {exc}", file=sys.stderr)
            return 1
    if args.suite == "m05-report":
        res = bl.generate_m05_consolidated_report(args.base_dir)
        print(f"Consolidated M05 report written to {args.base_dir}/consolidated_report.md (artifact_parity_ok={res['artifact_parity_ok']}).")
        return 0
    if args.regen:
        val = bl.write_report_from_run_dir(args.regen)
        print(f"Regenerated {args.regen} offline (overall={val['overall']}, data_integrity={val['data_integrity']}, execution_reliability={val['execution_reliability']}).")
        return 1 if (args.strict and val["overall"] != "PASS") else 0
    if args.smoke:
        args.sessions = 1
        args.runs = 3
        args.warmup = 1
        args.mem_reps = 1
        args.throughput_reps = 1
        args.concurrency = [1, 2]
    else:
        args.concurrency = [int(x.strip()) for x in str(args.concurrency).split(",") if x.strip()]
    try:
        if args.suite == "cli":
            return run_cli_suite(args)
        if args.suite == "api":
            return run_api_suite(args)
        if args.suite == "kvm":
            return run_kvm_suite(args)
        return 2
    except bl.BenchmarkError as exc:
        print(f"[BENCHMARK ERROR] {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
