#!/usr/bin/env python3
"""Shared pure-stdlib benchmarking library for Silo CLI, API, and KVM suites.

Provides strict validation, monotonic timing helpers, Unix/TCP HTTP client,
multiplexed Podman stream demuxing, deduplicated RSS/PSS/cgroup sampling,
R7 statistical aggregation (P99 suppressed below n=1000), methodology
PASS/FAIL auditing, and offline report regeneration.
"""

from __future__ import annotations

import csv
import datetime
import hashlib
import http.client
import json
import math
import os
import platform
import shutil
import socket
import statistics
import struct
import subprocess
import time
from typing import Any, Callable, Iterable


class BenchmarkError(RuntimeError):
    """Raised when strict benchmark preconditions or invariants fail."""


class StreamFormatError(BenchmarkError):
    """Raised on malformed or truncated Docker/Podman multiplexed log streams."""


class ResponseFormatError(BenchmarkError):
    """Raised on malformed, truncated, or unexpected JSON/HTTP payloads."""


DEFAULT_MEM_MIB = 64
DEFAULT_MEM_BYTES = DEFAULT_MEM_MIB * 1024 * 1024
DEFAULT_PIDS = 50
DEFAULT_CPUS = 1.0
DEFAULT_CPU_QUOTA_US = 100000
DEFAULT_CPU_MAX = "100000 100000"
READY_MARKER = "BENCH_READY"
OUTPUT_MARKER = "BENCH_OK"


def utc_now() -> str:
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def utc_stamp() -> str:
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def run_cmd(
    cmd: list[str],
    env: dict[str, str] | None = None,
    timeout: float = 20.0,
    stdin_data: bytes | None = None,
) -> tuple[int, bytes, bytes, bool]:
    """Run subprocess returning (exit_code, stdout_bytes, stderr_bytes, timed_out)."""
    try:
        proc = subprocess.run(
            cmd,
            input=stdin_data,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=env,
            timeout=timeout,
            check=False,
        )
        return proc.returncode, proc.stdout, proc.stderr, False
    except subprocess.TimeoutExpired as exc:
        out = exc.stdout if isinstance(exc.stdout, bytes) else (exc.stdout or "").encode()
        err = exc.stderr if isinstance(exc.stderr, bytes) else (exc.stderr or "").encode()
        return -1, out, err, True
    except OSError as exc:
        return -1, b"", str(exc).encode("utf-8", errors="replace"), False


def r7_percentile(sorted_vals: list[float], p: float) -> float | None:
    """Compute R-7 linear-interpolated percentile (matching NumPy/R default)."""
    n = len(sorted_vals)
    if n == 0:
        return None
    if n == 1:
        return sorted_vals[0]
    h = (n - 1) * p
    lo = math.floor(h)
    hi = min(lo + 1, n - 1)
    if lo == hi:
        return sorted_vals[lo]
    return sorted_vals[lo] + (sorted_vals[hi] - sorted_vals[lo]) * (h - lo)


def calc_stats(vals: list[float]) -> dict[str, Any]:
    """Return summary stats with sample stddev (n-1) and P99 suppressed for n < 1000."""
    n = len(vals)
    if n == 0:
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
    mean = sum(s) / n
    stddev = math.sqrt(sum((x - mean) ** 2 for x in s) / (n - 1)) if n >= 2 else None
    p99 = r7_percentile(s, 0.99) if n >= 1000 else None
    return {
        "n": n,
        "min_ms": round(s[0], 3),
        "mean_ms": round(mean, 3),
        "p50_ms": round(r7_percentile(s, 0.50), 3),
        "p95_ms": round(r7_percentile(s, 0.95), 3),
        "p99_ms": round(p99, 3) if p99 is not None else None,
        "max_ms": round(s[-1], 3),
        "stddev_ms": round(stddev, 3) if stddev is not None else None,
    }


def fmt_csv(val: Any) -> str:
    if val is None:
        return "null"
    if isinstance(val, bool):
        return "true" if val else "false"
    return str(val)


def fmt_md(val: Any, digits: int = 3, suffix: str = "") -> str:
    if val is None or val == "" or val == "null":
        return "null"
    if isinstance(val, (int, float)):
        return f"{val:.{digits}f}{suffix}"
    try:
        return f"{float(val):.{digits}f}{suffix}"
    except ValueError:
        return str(val)


def parse_strict_json(raw: bytes | str) -> dict[str, Any]:
    """Decode JSON strictly, requiring a single complete object with no trailing data."""
    if isinstance(raw, bytes):
        try:
            text = raw.decode("utf-8")
        except UnicodeDecodeError as exc:
            raise ResponseFormatError(f"invalid UTF-8 in JSON response: {exc}") from exc
    else:
        text = raw
    stripped = text.strip()
    if not stripped:
        raise ResponseFormatError("empty JSON response")
    decoder = json.JSONDecoder()
    try:
        obj, idx = decoder.raw_decode(stripped)
    except json.JSONDecodeError as exc:
        raise ResponseFormatError(f"malformed or truncated JSON: {exc}") from exc
    if idx != len(stripped):
        raise ResponseFormatError("unexpected trailing data after JSON object")
    if not isinstance(obj, dict):
        raise ResponseFormatError(f"expected JSON object, got {type(obj).__name__}")
    return obj


def demux_podman_stream(raw: bytes) -> tuple[bytes, bytes]:
    """Strictly demultiplex Docker/Podman 8-byte framed log stream.

    Each frame is: [stream_type(1B), 0, 0, 0, payload_len_be(4B), payload].
    stream_type: 0=stdin, 1=stdout, 2=stderr.
    Raises StreamFormatError on truncated headers, truncated payloads, invalid
    stream types, or non-zero reserved bytes.
    """
    stdout = bytearray()
    stderr = bytearray()
    pos = 0
    total = len(raw)
    while pos < total:
        if pos + 8 > total:
            raise StreamFormatError(
                f"truncated multiplexed frame header at offset {pos} (remaining={total - pos})"
            )
        stype, z1, z2, z3, size = struct.unpack(">BBBBI", raw[pos : pos + 8])
        if stype not in (0, 1, 2):
            raise StreamFormatError(f"invalid multiplexed stream type {stype} at offset {pos}")
        if (z1, z2, z3) != (0, 0, 0):
            raise StreamFormatError(f"non-zero reserved header bytes {(z1, z2, z3)} at offset {pos}")
        end = pos + 8 + size
        if end > total:
            raise StreamFormatError(
                f"truncated multiplexed frame payload at offset {pos} (want={size}, have={total - pos - 8})"
            )
        payload = raw[pos + 8 : end]
        if stype == 1:
            stdout.extend(payload)
        elif stype == 2:
            stderr.extend(payload)
        pos = end
    return bytes(stdout), bytes(stderr)


def normalize_output(text: str) -> str:
    text = text.replace("\r\n", "\n").replace("\r", "")
    if text.endswith("\n"):
        text = text[:-1]
    return text


def validate_exact_output(raw: str, expected: str) -> tuple[bool, str]:
    actual = normalize_output(raw)
    if actual != expected:
        return False, f"bad_output:got={actual[:60]!r},want={expected!r}"
    return True, ""


def validate_exact_line(raw: str, expected_line: str) -> tuple[bool, str]:
    lines = [ln.rstrip("\r") for ln in raw.replace("\r\n", "\n").split("\n")]
    if expected_line in lines:
        return True, ""
    return False, f"missing_exact_line:{expected_line!r}"


def validate_silo_api_response(
    http_status: int,
    raw_body: bytes,
    expect_stdout: str | None,
) -> tuple[str, int, str, dict[str, Any] | None]:
    """Validate Silo POST /api/run HTTP response strictly."""
    if http_status != 200:
        return "fail", -1, f"http_{http_status}", None
    try:
        obj = parse_strict_json(raw_body)
    except ResponseFormatError as exc:
        return "fail", -1, f"json_error:{exc}", None
    if obj.get("error"):
        return "fail", -1, f"api_error:{str(obj['error'])[:60]}", obj
    if obj.get("truncated"):
        return "fail", -1, "output_truncated", obj
    exit_code = obj.get("exit_code")
    if not isinstance(exit_code, int) or isinstance(exit_code, bool):
        return "fail", -1, "missing_exit_code", obj
    if exit_code != 0:
        return "fail", exit_code, f"exit_{exit_code}", obj
    stdout_val = obj.get("stdout")
    if not isinstance(stdout_val, str):
        return "fail", exit_code, "missing_stdout", obj
    if expect_stdout is not None:
        ok, reason = validate_exact_output(stdout_val, expect_stdout)
        if not ok:
            return "fail", exit_code, reason, obj
    return "ok", exit_code, "", obj


def validate_podman_api_result(
    create_status: int,
    create_body: bytes,
    start_status: int | None,
    wait_status: int | None,
    wait_body: bytes | None,
    logs_status: int | None,
    logs_body: bytes | None,
    delete_status: int | None,
    expect_stdout: str | None,
) -> tuple[str, int, str, str]:
    """Validate complete Podman libpod create->start->wait->logs->delete lifecycle.

    Requires a fresh container start (HTTP 204; HTTP 304 means already running and is rejected).
    """
    cid = ""
    if create_status not in (200, 201):
        return "fail", -1, f"create_http_{create_status}", cid
    try:
        cobj = parse_strict_json(create_body)
    except ResponseFormatError as exc:
        return "fail", -1, f"create_json_error:{exc}", cid
    cid = str(cobj.get("Id") or "").strip()
    if not cid:
        return "fail", -1, "missing_container_id", cid

    if start_status != 204:
        return "fail", -1, f"start_http_{start_status}", cid
    if wait_status != 200 or wait_body is None:
        return "fail", -1, f"wait_http_{wait_status}", cid
    wait_text = wait_body.decode("utf-8", errors="replace").strip()
    if not wait_text.lstrip("-").isdigit():
        return "fail", -1, f"wait_bad_body:{wait_text[:40]!r}", cid
    exit_code = int(wait_text)
    if exit_code != 0:
        return "fail", exit_code, f"exit_{exit_code}", cid

    if expect_stdout is not None:
        if logs_status != 200 or logs_body is None:
            return "fail", exit_code, f"logs_http_{logs_status}", cid
        try:
            stdout_b, _stderr_b = demux_podman_stream(logs_body)
        except StreamFormatError as exc:
            return "fail", exit_code, f"logs_stream_error:{exc}", cid
        try:
            stdout_s = stdout_b.decode("utf-8")
        except UnicodeDecodeError as exc:
            return "fail", exit_code, f"logs_utf8_error:{exc}", cid
        ok, reason = validate_exact_output(stdout_s, expect_stdout)
        if not ok:
            return "fail", exit_code, reason, cid

    if delete_status not in (200, 204):
        return "fail", exit_code, f"delete_http_{delete_status}", cid
    return "ok", exit_code, "", cid


def check_binary_hash(actual_sha: str, expected_sha: str | None) -> tuple[bool, str]:
    if not expected_sha:
        return True, "no expected SHA-256 provided"
    exp = expected_sha.strip().lower()
    act = actual_sha.strip().lower()
    if exp != act:
        return False, f"binary SHA-256 mismatch: expected {exp}, got {act}"
    return True, "matches expected SHA-256"


def check_alpine_identity(identities: dict[str, dict[str, Any]]) -> tuple[bool, str]:
    """Compare Alpine release, BusyBox SHA-256, and musl loader SHA-256 across engines."""
    comparable = {
        k: v for k, v in identities.items()
        if v and v.get("alpine_release") and v.get("alpine_release") not in ("unknown", "n/a")
    }
    if len(comparable) <= 1:
        return True, "single engine or no cross-engine comparison"
    mismatches = []
    for field in ("alpine_release", "busybox_sha256", "loader_sha256"):
        vals = {k: v.get(field) for k, v in comparable.items()}
        uniq = {val for val in vals.values() if val not in (None, "", "unknown")}
        if len(uniq) > 1:
            mismatches.append(f"{field}={vals}")
    if mismatches:
        return False, "; ".join(mismatches)
    return True, "release, busybox, and musl loader match"


class UnixHTTPConnection(http.client.HTTPConnection):
    """Persistent HTTP/1.1 connection over a Unix domain socket (stdlib only)."""

    def __init__(self, socket_path: str, timeout: float = 30.0) -> None:
        super().__init__("localhost", timeout=timeout)
        self.socket_path = socket_path

    def connect(self) -> None:
        sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        sock.settimeout(self.timeout)
        sock.connect(self.socket_path)
        self.sock = sock


def read_proc_status_int(pid: int, field: str) -> int | None:
    try:
        prefix = field + ":"
        with open(f"/proc/{pid}/status", "r") as f:
            for line in f:
                if line.startswith(prefix):
                    parts = line.split()
                    if len(parts) >= 2 and parts[1].isdigit():
                        return int(parts[1])
    except OSError:
        return None
    return None


def read_smaps_pss_kb(pid: int) -> int | None:
    try:
        with open(f"/proc/{pid}/smaps_rollup", "r") as f:
            for line in f:
                if line.startswith("Pss:"):
                    parts = line.split()
                    if len(parts) >= 2 and parts[1].isdigit():
                        return int(parts[1])
    except OSError:
        return None
    return None


def read_proc_start_ticks(pid: int) -> str | None:
    if pid <= 0:
        return None
    try:
        with open(f"/proc/{pid}/stat", "r") as f:
            raw = f.read()
        cp = raw.rfind(")")
        if cp < 0:
            return None
        fields = raw[cp + 1 :].split()
        if len(fields) <= 19:
            return None
        return fields[19]
    except OSError:
        return None


def read_proc_state(pid: int) -> str | None:
    """Return single-character Linux task state from /proc/<pid>/stat (e.g. R, S, Z)."""
    if pid <= 0:
        return None
    try:
        with open(f"/proc/{pid}/stat", "r") as f:
            raw = f.read()
        cp = raw.rfind(")")
        if cp < 0:
            return None
        fields = raw[cp + 1 :].split()
        if not fields:
            return None
        return fields[0]
    except OSError:
        return None


def pid_alive_with_ticks(pid: int, start_ticks: str | None = None, reject_zombie: bool = True) -> bool:
    if pid <= 0:
        return False
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        pass
    if reject_zombie:
        st = read_proc_state(pid)
        if st is None or st in ("Z", "X", "x"):
            return False
    if start_ticks is not None:
        cur = read_proc_start_ticks(pid)
        return cur is not None and cur == start_ticks
    return True


def has_guest_panic(stdout_bytes: bytes, stderr_bytes: bytes) -> bool:
    """Return True if guest serial output contains any Linux kernel panic or OOM deadlock signature."""
    low = (stdout_bytes + b"\n" + stderr_bytes).decode("utf-8", errors="replace").lower()
    if "system is deadlocked on memory" in low:
        return True
    if "out of memory and no killable processes" in low:
        return True
    for tok in ("kernel panic", "not syncing", "oops:", "general protection fault"):
        if tok in low:
            return True
    return False


def classify_kvm_failure(
    exit_code: int | None,
    timed_out: bool,
    stdout_bytes: bytes,
    stderr_bytes: bytes,
    comm_error: str | None = None,
    expected_marker: str = READY_MARKER,
    released_marker: str | None = None,
    released_ns: int | None = None,
) -> str:
    """Classify KVM/QEMU or workload failures into distinct root-cause categories.

    Detects guest kernel panics and memory exhaustion BEFORE generic communication
    errors so secondary BrokenPipeError never masks an OOM panic.
    """
    combined = (stdout_bytes + b"\n" + stderr_bytes).decode("utf-8", errors="replace")
    low = combined.lower()
    # 1. Guest memory panic (highest priority: never masked by BrokenPipeError or exit_code=0)
    if (
        "system is deadlocked on memory" in low
        or "out of memory and no killable processes" in low
        or ("kernel panic" in low and ("out of memory" in low or "deadlocked on memory" in low or "oom" in low))
    ):
        return "guest_memory_panic"
    # 2. Other kernel panics / fatal boot failures
    for tok in ("kernel panic", "not syncing", "oops:", "unable to mount root", "vfs: cannot open", "failed to execute /init", "segmentation fault", "general protection fault"):
        if tok in low:
            return "boot_failure"
    # 3. Host or guest memory/resource exhaustion
    for tok in ("cannot allocate memory", "enomem", "could not allocate", "out of memory", "resource temporarily unavailable"):
        if tok in low:
            return "insufficient_resources"
    # 4. Timeout
    if timed_out:
        return "timeout"
    # 5. Secondary/direct communication error
    if comm_error:
        return "comm_failure"
    # 6. Non-zero exit
    if exit_code is not None and exit_code != 0:
        return "nonzero_exit"
    # 7. Missing readiness marker (premature silent exit vs unexpected output)
    out_text = stdout_bytes.decode("utf-8", errors="replace")
    ok_line, _ = validate_exact_line(out_text, expected_marker)
    if not ok_line:
        if len(stdout_bytes.strip()) == 0 and len(stderr_bytes.strip()) == 0:
            return "premature_exit"
        return "missing_marker"
    # 8. Missing explicit release acknowledgement
    if released_marker is not None and released_ns is None:
        return "missing_release_ack"
    return "ok"


def read_netns(pid: int) -> str | None:
    try:
        return os.readlink(f"/proc/{pid}/ns/net")
    except OSError:
        return None


def read_memavail_kb() -> int | None:
    try:
        with open("/proc/meminfo", "r") as f:
            for line in f:
                if line.startswith("MemAvailable:"):
                    parts = line.split()
                    if len(parts) >= 2 and parts[1].isdigit():
                        return int(parts[1])
    except OSError:
        return None
    return None


def read_cgroup_dir_for_pid(pid: int) -> str | None:
    try:
        with open(f"/proc/{pid}/cgroup", "r") as f:
            for line in f:
                if line.startswith("0::"):
                    rel = line.strip().split("::", 1)[1].lstrip("/")
                    full = os.path.join("/sys/fs/cgroup", rel)
                    if os.path.isdir(full):
                        return full
    except OSError:
        return None
    return None


def read_str_or_none(path: str) -> str | None:
    try:
        with open(path, "r") as f:
            val = f.read().strip()
        return val if val != "" else None
    except OSError:
        return None


def read_int_or_none(path: str) -> int | None:
    raw = read_str_or_none(path)
    if raw is None:
        return None
    try:
        return int(raw)
    except ValueError:
        return None


def read_cgroup_metrics(cgroup_dir: str | None) -> dict[str, int | str | None]:
    if not cgroup_dir or not os.path.isdir(cgroup_dir):
        return {
            "memory_max": None,
            "pids_max": None,
            "cpu_max": None,
            "memory_current_bytes": None,
            "anon_bytes": None,
            "file_bytes": None,
            "kernel_bytes": None,
        }
    mstat: dict[str, int] = {}
    try:
        with open(os.path.join(cgroup_dir, "memory.stat"), "r") as f:
            for line in f:
                parts = line.strip().split()
                if len(parts) == 2 and parts[1].isdigit():
                    mstat[parts[0]] = int(parts[1])
    except OSError:
        pass
    return {
        "memory_max": read_str_or_none(os.path.join(cgroup_dir, "memory.max")),
        "pids_max": read_str_or_none(os.path.join(cgroup_dir, "pids.max")),
        "cpu_max": read_str_or_none(os.path.join(cgroup_dir, "cpu.max")),
        "memory_current_bytes": read_int_or_none(os.path.join(cgroup_dir, "memory.current")),
        "anon_bytes": mstat.get("anon"),
        "file_bytes": mstat.get("file"),
        "kernel_bytes": mstat.get("kernel"),
    }


def collect_tree_mem_kb(root_pids: Iterable[int]) -> tuple[int | None, int | None, list[int], bool, str]:
    """Deduplicate PID tree and sum VmRSS and PSS independently.

    Returns (rss_kb, pss_kb, pids, complete, note). Marks complete=False if any
    requested root PID cannot be read or any discovered PID lacks VmRSS/PSS/children info.
    """
    roots = [p for p in root_pids if p and p > 0]
    if not roots:
        return None, None, [], False, "no_root_pids"
    seen: set[int] = set()
    queue = list(roots)
    total_rss = 0
    total_pss = 0
    rss_seen = False
    pss_seen = False
    incomplete_reasons: list[str] = []
    while queue:
        pid = queue.pop()
        if pid in seen:
            continue
        seen.add(pid)
        st = read_proc_state(pid)
        if st is None or st in ("Z", "X", "x"):
            incomplete_reasons.append(f"pid_{pid}_state_{st}")
            continue
        rss = read_proc_status_int(pid, "VmRSS")
        if rss is None:
            incomplete_reasons.append(f"pid_{pid}_missing_rss")
        else:
            total_rss += rss
            rss_seen = True
        pss = read_smaps_pss_kb(pid)
        if pss is None:
            incomplete_reasons.append(f"pid_{pid}_missing_pss")
        else:
            total_pss += pss
            pss_seen = True
        task_dir = f"/proc/{pid}/task"
        try:
            tids = os.listdir(task_dir)
        except OSError:
            incomplete_reasons.append(f"pid_{pid}_unreadable_tasks")
            continue
        for tid in tids:
            try:
                with open(f"{task_dir}/{tid}/children", "r") as cf:
                    for tok in cf.read().split():
                        if tok.isdigit():
                            cp = int(tok)
                            if cp not in seen:
                                queue.append(cp)
            except OSError:
                incomplete_reasons.append(f"pid_{pid}_tid_{tid}_unreadable_children")
    complete = len(incomplete_reasons) == 0 and rss_seen and pss_seen
    note = "complete" if complete else ";".join(incomplete_reasons[:5])
    return (total_rss if rss_seen else None), (total_pss if pss_seen else None), sorted(seen), complete, note


def verify_overlap(
    expected_count: int,
    ready_count: int,
    live_before: int,
    live_after: int,
) -> tuple[bool, str]:
    if ready_count != expected_count:
        return False, f"ready_count={ready_count}!=expected={expected_count}"
    if live_before != expected_count:
        return False, f"live_before={live_before}!=expected={expected_count}"
    if live_after != expected_count:
        return False, f"live_after={live_after}!=expected={expected_count}"
    return True, "verified"


def collect_build_and_host_metadata(repo_root: str, bin_path: str) -> dict[str, Any]:
    rc, rev_b, _, _ = run_cmd(["git", "-C", repo_root, "rev-parse", "HEAD"])
    harness_rev = rev_b.decode().strip() if rc == 0 else "unknown"
    rc, porc_b, _, _ = run_cmd(["git", "-C", repo_root, "status", "--porcelain", "--untracked-files=no"])
    dirty_files = [ln.strip() for ln in porc_b.decode(errors="replace").splitlines() if ln.strip()] if rc == 0 else []
    harness_dirty = len(dirty_files) > 0

    bin_real = os.path.realpath(bin_path)
    bin_sha = sha256_file(bin_real)
    bin_bytes = os.path.getsize(bin_real)

    rc, govm_b, _, _ = run_cmd(["go", "version", "-m", bin_real])
    compiler = "unknown"
    build_flags: list[str] = []
    embedded_rev = "unknown"
    embedded_modified: bool | None = None
    if rc == 0:
        lines = govm_b.decode(errors="replace").splitlines()
        if lines:
            parts = lines[0].split()
            if len(parts) >= 2:
                compiler = parts[-1]
        for ln in lines:
            s = ln.strip()
            if s.startswith("build\t"):
                kv = s.split("\t", 1)[1]
                build_flags.append(kv)
                if kv.startswith("vcs.revision="):
                    embedded_rev = kv.split("=", 1)[1]
                elif kv.startswith("vcs.modified="):
                    embedded_modified = kv.split("=", 1)[1].lower() == "true"

    rc, file_b, _, _ = run_cmd(["file", bin_real])
    bin_link = "static" if (rc == 0 and b"statically linked" in file_b) else "dynamic"

    cpu_model = "unknown"
    try:
        with open("/proc/cpuinfo", "r") as f:
            for ln in f:
                if ln.startswith("model name"):
                    cpu_model = ln.split(":", 1)[1].strip()
                    break
    except OSError:
        pass
    mem_total_gib = None
    try:
        with open("/proc/meminfo", "r") as f:
            for ln in f:
                if ln.startswith("MemTotal:"):
                    mem_total_gib = round(int(ln.split()[1]) / (1024 * 1024), 2)
                    break
    except OSError:
        pass

    return {
        "harness_git_revision": harness_rev,
        "harness_git_short": harness_rev[:7] if harness_rev != "unknown" else "unknown",
        "harness_dirty": harness_dirty,
        "harness_dirty_files": dirty_files,
        "binary_path": bin_real,
        "binary_size_bytes": bin_bytes,
        "binary_sha256": bin_sha,
        "binary_link_type": bin_link,
        "embedded_git_revision": embedded_rev,
        "embedded_vcs_modified": embedded_modified,
        "compiler": compiler,
        "build_flags": build_flags,
        "kernel": platform.release(),
        "arch": platform.machine(),
        "cpu_model": cpu_model,
        "cpu_count": os.cpu_count() or 0,
        "mem_total_gib": mem_total_gib,
        "python_version": platform.python_version(),
    }


def _is_finite_number(raw: Any) -> float | None:
    if raw is None or raw == "" or raw == "null" or raw == "None":
        return None
    try:
        v = float(raw)
    except (TypeError, ValueError):
        return None
    return v if math.isfinite(v) else None


def evaluate_methodology(
    meta: dict[str, Any],
    warmups: list[dict[str, Any]],
    attempts: list[dict[str, Any]],
    memory_rows: list[dict[str, Any]],
    leftovers: dict[str, Any],
    *,
    run_dir: str | None = None,
    throughput_rows: list[dict[str, Any]] | None = None,
    throughput_jobs: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """Strict PASS/FAIL methodology validator covering data integrity and execution reliability.

    Separates data-integrity verdicts (complete, authentic, internally consistent
    evidence) from execution-reliability verdicts (zero unexpected workload failures,
    zero invalid memory waves, zero leftovers). A fully successful publication
    verdict (overall=PASS) requires both to PASS.
    """
    checks: list[dict[str, Any]] = []

    def add(name: str, passed: bool, detail: str, category: str = "overall", kind: str = "integrity") -> None:
        checks.append({"check": name, "category": category, "kind": kind, "status": "PASS" if passed else "FAIL", "detail": detail})

    # 1. Mandatory evidence files (when run_dir is provided)
    mandatory_files = [
        "metadata.json",
        "warmups.csv",
        "attempts.csv",
        "memory.csv",
        "throughput.csv",
        "throughput_jobs.csv",
        "leftovers.json",
    ]
    missing_files: list[str] = []
    if run_dir is not None:
        for fn in mandatory_files:
            p = os.path.join(run_dir, fn)
            if not os.path.isfile(p) or os.path.getsize(p) == 0:
                missing_files.append(fn)
    add(
        "mandatory_evidence_files",
        len(missing_files) == 0,
        "all present" if not missing_files else f"missing_or_empty={missing_files}",
    )

    # 2. Mandatory metadata fields & non-unknown provenance
    required_meta = [
        "suite", "strict", "sessions", "seeds", "warmup", "runs_per_session",
        "binary_sha256", "harness_git_revision", "embedded_git_revision",
        "compiler", "build_flags", "limits", "engines", "limit_checks",
        "hash_check", "alpine_parity_check",
    ]
    missing_meta = [k for k in required_meta if k not in meta or meta[k] is None or meta[k] == "" or meta[k] == "unknown"]
    add(
        "mandatory_metadata_fields",
        len(missing_meta) == 0,
        "all populated" if not missing_meta else f"missing_or_unknown={missing_meta}",
    )

    clean_build = (meta.get("harness_dirty") is False) and (meta.get("embedded_vcs_modified") is False)
    add(
        "clean_committed_build",
        clean_build,
        f"harness_dirty={meta.get('harness_dirty')}, embedded_vcs_modified={meta.get('embedded_vcs_modified')}",
    )

    hchk = meta.get("hash_check") or {}
    hash_ok = hchk.get("ok") is True and (not meta.get("strict") or bool(hchk.get("expected")) or "matches" in str(hchk.get("detail", "")))
    if hchk.get("ok") is True and not hchk.get("expected"):
        # Legacy runs without --expected-sha256 must still have a valid 64-hex binary_sha256
        bsha = str(meta.get("binary_sha256") or "")
        hash_ok = len(bsha) == 64 and all(c in "0123456789abcdefABCDEF" for c in bsha)
    add("binary_hash_verified", hash_ok, str(hchk.get("detail", "missing hash_check")))

    achk = meta.get("alpine_parity_check") or {}
    add("alpine_identity_parity", achk.get("ok") is True, str(achk.get("detail", "missing alpine_parity_check")))

    lchks = meta.get("limit_checks") or {}
    lim_ok = bool(lchks) and all(v.get("ok") is True for v in lchks.values())
    add(
        "effective_limits_verified",
        lim_ok,
        ", ".join(f"{k}={v.get('ok')}" for k, v in sorted(lchks.items())) or "no limit checks recorded",
    )

    # 3. Expected sessions & distinct seeds
    exp_sessions = int(meta.get("sessions") or 0) if isinstance(meta.get("sessions"), int) else 0
    seeds = meta.get("seeds") if isinstance(meta.get("seeds"), list) else []
    add(
        "sessions_and_distinct_seeds",
        exp_sessions >= 1 and len(seeds) == exp_sessions and len(set(seeds)) == exp_sessions,
        f"sessions={exp_sessions}, seeds={seeds}",
    )
    expected_sessions_set = {str(i) for i in range(1, exp_sessions + 1)}

    # 4. Warmups completeness & zero failures
    wu_fails = sum(1 for r in warmups if r.get("status") != "ok")
    wu_sessions = {str(r.get("session", "")) for r in warmups}
    wu_complete = len(warmups) > 0 and expected_sessions_set.issubset(wu_sessions) and wu_fails == 0
    add(
        "warmups_all_passed",
        wu_complete,
        f"warmup_attempts={len(warmups)}, warmup_failures={wu_fails}, sessions={sorted(wu_sessions)}",
        category="latency",
        kind="reliability",
    )

    # 5. Attempts completeness, uniqueness, schedule correspondence, finite timings
    add("attempts_non_empty", len(attempts) > 0, f"attempts={len(attempts)}", category="latency")
    seen_att_keys: set[tuple[str, str, str]] = set()
    dup_att = 0
    seen_orders: set[tuple[str, str]] = set()
    dup_ord = 0
    bad_statuses = 0
    bad_timings = 0
    att_failures = 0
    att_timeouts = 0
    fail_categories: dict[str, int] = {}
    att_sessions: set[str] = set()
    principal_counts: dict[tuple[str, str], int] = {}
    exp_runs = int(meta.get("runs_per_session") or 0) if isinstance(meta.get("runs_per_session"), int) else 0
    metric_cols = meta.get("summary_metrics") or [["total_ms", "total_ms"]]

    for r in attempts:
        sess = str(r.get("session", ""))
        wl = str(r.get("workload", ""))
        att = str(r.get("attempt", ""))
        ord_i = str(r.get("order", ""))
        if sess != "0":
            att_sessions.add(sess)
        key = (sess, wl, att)
        if key in seen_att_keys:
            dup_att += 1
        seen_att_keys.add(key)
        okey = (sess, ord_i)
        if ord_i != "" and okey in seen_orders:
            dup_ord += 1
        seen_orders.add(okey)
        st = r.get("status")
        if st not in ("ok", "fail", "timeout", "excluded"):
            bad_statuses += 1
        elif st == "fail":
            att_failures += 1
            rsn = str(r.get("reason") or "unknown")
            fail_categories[rsn] = fail_categories.get(rsn, 0) + 1
        elif st == "timeout":
            att_timeouts += 1
            rsn = str(r.get("reason") or "timeout")
            fail_categories[rsn] = fail_categories.get(rsn, 0) + 1
        if st == "ok":
            for _mname, col in metric_cols:
                if col in r:
                    v = _is_finite_number(r.get(col))
                    if v is None or v < 0:
                        bad_timings += 1
        if r.get("is_principal") in (True, "true", "True", "1"):
            principal_counts[(sess, wl)] = principal_counts.get((sess, wl), 0) + 1

    uniq_counts = sorted(set(principal_counts.values()))
    add(
        "attempts_unique_and_ordered",
        dup_att == 0 and dup_ord == 0,
        f"dup_attempt_keys={dup_att}, dup_orders={dup_ord}",
        category="latency",
    )
    add(
        "equal_principal_sample_counts",
        bool(principal_counts) and len(uniq_counts) == 1 and (exp_runs == 0 or uniq_counts[0] == exp_runs),
        f"counts_per_session_workload={uniq_counts}, expected_runs={exp_runs}",
        category="latency",
    )
    add(
        "all_sessions_present_in_attempts",
        exp_sessions >= 1 and expected_sessions_set.issubset(att_sessions),
        f"expected={sorted(expected_sessions_set)}, found={sorted(att_sessions)}",
        category="latency",
    )
    add("no_invalid_attempt_status", bad_statuses == 0, f"invalid_statuses={bad_statuses}", category="latency")
    add("valid_finite_attempt_timings", len(attempts) > 0 and bad_timings == 0, f"bad_timings={bad_timings}", category="latency")
    add(
        "attempt_zero_failures",
        len(attempts) > 0 and att_failures == 0 and att_timeouts == 0,
        f"failures={att_failures}, timeouts={att_timeouts}",
        category="latency",
        kind="reliability",
    )

    # Schedule correspondence check (when run_dir has schedules/session-*.json)
    sched_ok = True
    sched_detail = "no run_dir schedule check"
    mem_sched_ok = True
    mem_sched_detail = "no run_dir schedule check"
    tp_sched_ok = True
    tp_sched_detail = "no run_dir schedule check"
    mem_keys_seen = {
        (str(m.get("session", "")), str(m.get("concurrency", "")), str(m.get("runtime", "")), str(m.get("rep", "")))
        for m in memory_rows
    }
    tp_keys_seen = {
        (str(t.get("session", "")), str(t.get("concurrency", "")), str(t.get("runtime", "")), str(t.get("rep", "")))
        for t in (throughput_rows or [])
    }
    if run_dir is not None and exp_sessions >= 1:
        missing_sched = []
        mismatch_sched = []
        mem_mismatch = []
        tp_mismatch = []
        for s_idx in range(1, exp_sessions + 1):
            sp = os.path.join(run_dir, "schedules", f"session-{s_idx}.json")
            if not os.path.isfile(sp):
                missing_sched.append(f"session-{s_idx}.json")
                continue
            try:
                with open(sp, "r") as sf:
                    sobj = json.load(sf)
            except (OSError, json.JSONDecodeError):
                mismatch_sched.append(f"session-{s_idx}.json:unreadable")
                continue
            sched_seq = {(str(s_idx), str(item[0]), str(item[1])) for item in sobj.get("sequential", [])}
            found_seq = {(s, w, a) for (s, w, a) in seen_att_keys if s == str(s_idx)}
            if sched_seq != found_seq:
                mismatch_sched.append(f"session-{s_idx}:sched={len(sched_seq)},att={len(found_seq)}")
            if "memory_waves" in sobj:
                sched_mem = {(str(s_idx), str(it[0]), str(it[1]), str(it[2])) for it in sobj["memory_waves"]}
                found_mem = {k for k in mem_keys_seen if k[0] == str(s_idx)}
                if sched_mem != found_mem:
                    mem_mismatch.append(f"session-{s_idx}:sched={len(sched_mem)},mem={len(found_mem)}")
            if "throughput_waves" in sobj:
                sched_tp = {(str(s_idx), str(it[0]), str(it[1]), str(it[2])) for it in sobj["throughput_waves"]}
                found_tp = {k for k in tp_keys_seen if k[0] == str(s_idx)}
                if sched_tp != found_tp:
                    tp_mismatch.append(f"session-{s_idx}:sched={len(sched_tp)},tp={len(found_tp)}")
        sched_ok = not missing_sched and not mismatch_sched
        sched_detail = "1:1 match" if sched_ok else f"missing={missing_sched}, mismatch={mismatch_sched}"
        mem_sched_ok = not missing_sched and not mem_mismatch
        mem_sched_detail = "1:1 match" if mem_sched_ok else f"missing={missing_sched}, mismatch={mem_mismatch}"
        tp_sched_ok = not missing_sched and not tp_mismatch
        tp_sched_detail = "1:1 match" if tp_sched_ok else f"missing={missing_sched}, mismatch={tp_mismatch}"
    add("schedule_correspondence", sched_ok, sched_detail, category="latency")

    # 6. Memory integrity
    mem_sessions = {str(m.get("session", "")) for m in memory_rows}
    invalid_overlap = sum(1 for m in memory_rows if str(m.get("verified_overlap", "")).lower() != "true")
    bad_mem_vals = 0
    for m in memory_rows:
        ov = str(m.get("verified_overlap", "")).lower() == "true"
        rss = _is_finite_number(m.get("tree_rss_mib"))
        pss = _is_finite_number(m.get("tree_pss_mib"))
        if ov and (rss is None or pss is None or rss <= 0 or pss <= 0):
            bad_mem_vals += 1
        if not ov:
            if rss is not None or pss is not None:
                bad_mem_vals += 1
            fc = str(m.get("failure_class") or "").strip()
            if fc and fc != "ok":
                fail_categories[fc] = fail_categories.get(fc, 0) + 1
    add(
        "memory_non_empty_all_sessions",
        len(memory_rows) > 0 and expected_sessions_set.issubset(mem_sessions) and mem_sched_ok,
        f"memory_samples={len(memory_rows)}, sessions={sorted(mem_sessions)}, schedule={mem_sched_detail}",
        category="memory",
        kind="integrity",
    )
    add(
        "memory_null_value_integrity",
        len(memory_rows) > 0 and bad_mem_vals == 0,
        f"memory_samples={len(memory_rows)}, bad_mem_vals={bad_mem_vals}",
        category="memory",
        kind="integrity",
    )
    add(
        "memory_overlap_integrity",
        len(memory_rows) > 0 and invalid_overlap == 0 and bad_mem_vals == 0,
        f"memory_samples={len(memory_rows)}, invalid_overlap={invalid_overlap}, bad_mem_vals={bad_mem_vals}",
        category="memory",
        kind="reliability",
    )

    # 7. Throughput integrity & recalculation check
    tp_rows = throughput_rows if throughput_rows is not None else []
    tp_jobs = throughput_jobs if throughput_jobs is not None else []
    tp_sessions = {str(t.get("session", "")) for t in tp_rows}
    tp_math_errs = 0
    tp_job_timing_errs = 0
    dup_tp_jobs = 0
    seen_tp_job_keys: set[tuple[str, str, str, str, str]] = set()
    tp_job_failures = 0
    tp_job_timeouts = 0
    jobs_by_wave: dict[tuple[str, str, str, str], list[dict[str, str]]] = {}
    for jb in tp_jobs:
        wk = (str(jb.get("session", "")), str(jb.get("concurrency", "")), str(jb.get("runtime", "")), str(jb.get("rep", "")))
        jk = (*wk, str(jb.get("job_idx", "")))
        if jk in seen_tp_job_keys:
            dup_tp_jobs += 1
        seen_tp_job_keys.add(jk)
        jobs_by_wave.setdefault(wk, []).append(jb)
        jst = jb.get("status")
        if jst == "fail":
            tp_job_failures += 1
            rsn = str(jb.get("reason") or "unknown")
            fail_categories[rsn] = fail_categories.get(rsn, 0) + 1
        elif jst == "timeout":
            tp_job_timeouts += 1
            rsn = str(jb.get("reason") or "timeout")
            fail_categories[rsn] = fail_categories.get(rsn, 0) + 1
        s_ns = _is_finite_number(jb.get("start_ns"))
        e_ns = _is_finite_number(jb.get("end_ns"))
        el_ms = _is_finite_number(jb.get("elapsed_ms"))
        if s_ns is None or e_ns is None or el_ms is None or e_ns < s_ns:
            tp_job_timing_errs += 1
        elif abs(((e_ns - s_ns) / 1e6) - el_ms) > 0.05:
            tp_job_timing_errs += 1

    if tp_rows and not tp_jobs:
        tp_math_errs += 1

    for t in tp_rows:
        wk = (str(t.get("session", "")), str(t.get("concurrency", "")), str(t.get("runtime", "")), str(t.get("rep", "")))
        try:
            conc = int(t.get("concurrency"))
            atts = int(t.get("attempts"))
            succ = int(t.get("successes"))
            fails = int(t.get("failures"))
            tos = int(t.get("timeouts"))
        except (TypeError, ValueError):
            tp_math_errs += 1
            continue
        if atts != conc or (succ + fails + tos) != atts:
            tp_math_errs += 1
            continue
        el_ms = _is_finite_number(t.get("elapsed_ms"))
        jps = _is_finite_number(t.get("jobs_per_sec"))
        if el_ms is None or el_ms <= 0 or jps is None:
            tp_math_errs += 1
            continue
        expected_jps = succ / (el_ms / 1000.0)
        if abs(expected_jps - jps) > 0.02:
            tp_math_errs += 1
        if tp_jobs:
            wjobs = jobs_by_wave.get(wk, [])
            if len(wjobs) != conc:
                tp_math_errs += 1
            else:
                j_ok = sum(1 for j in wjobs if j.get("status") == "ok")
                j_to = sum(1 for j in wjobs if j.get("status") == "timeout")
                j_fa = len(wjobs) - j_ok - j_to
                if j_ok != succ or j_to != tos or j_fa != fails:
                    tp_math_errs += 1

    add(
        "throughput_non_empty_all_sessions",
        len(tp_rows) > 0 and expected_sessions_set.issubset(tp_sessions) and tp_sched_ok,
        f"throughput_waves={len(tp_rows)}, jobs={len(tp_jobs)}, sessions={sorted(tp_sessions)}, schedule={tp_sched_detail}",
        category="throughput",
    )
    add(
        "throughput_math_and_timing",
        len(tp_rows) > 0 and tp_math_errs == 0 and tp_job_timing_errs == 0 and dup_tp_jobs == 0,
        f"tp_math_errs={tp_math_errs}, tp_job_timing_errs={tp_job_timing_errs}, dup_tp_jobs={dup_tp_jobs}",
        category="throughput",
        kind="integrity",
    )
    add(
        "throughput_zero_failures",
        len(tp_rows) > 0 and tp_job_failures == 0 and tp_job_timeouts == 0,
        f"job_failures={tp_job_failures}, job_timeouts={tp_job_timeouts}",
        category="throughput",
        kind="reliability",
    )

    # 8. Cleanup / leftover check
    after = leftovers.get("after_recovery") if isinstance(leftovers, dict) else None
    if not isinstance(after, dict):
        add("zero_leftovers_after_recovery", False, "missing leftovers.after_recovery", kind="reliability")
    else:
        leftover_total = sum(len(v) for v in after.values() if isinstance(v, list))
        cleanup_errors = after.get("cleanup_errors", []) if isinstance(after.get("cleanup_errors"), list) else ["invalid"]
        add(
            "zero_leftovers_after_recovery",
            leftover_total == 0 and len(cleanup_errors) == 0,
            f"after_recovery_leftovers={leftover_total}, cleanup_errors={len(cleanup_errors)}",
            kind="reliability",
        )

    def _cat_verdict(cat: str) -> str:
        rel = [c for c in checks if c["category"] == cat]
        return "PASS" if (rel and all(c["status"] == "PASS" for c in rel)) else "FAIL"

    def _kind_verdict(kind: str) -> str:
        rel = [c for c in checks if c["kind"] == kind]
        return "PASS" if (rel and all(c["status"] == "PASS" for c in rel)) else "FAIL"

    data_integrity = _kind_verdict("integrity")
    execution_reliability = _kind_verdict("reliability")
    overall = (data_integrity == "PASS") and (execution_reliability == "PASS")
    return {
        "overall": "PASS" if overall else "FAIL",
        "data_integrity": data_integrity,
        "execution_reliability": execution_reliability,
        "verdicts": {
            "latency": _cat_verdict("latency"),
            "memory": _cat_verdict("memory"),
            "throughput": _cat_verdict("throughput"),
            "data_integrity": data_integrity,
            "execution_reliability": execution_reliability,
            "overall": "PASS" if overall else "FAIL",
        },
        "failure_summary": {
            "attempt_failures": att_failures,
            "attempt_timeouts": att_timeouts,
            "invalid_memory_waves": invalid_overlap,
            "throughput_job_failures": tp_job_failures,
            "throughput_job_timeouts": tp_job_timeouts,
            "categories": dict(sorted(fail_categories.items())),
        },
        "checks": checks,
    }


def _read_csv_if_exists(path: str) -> list[dict[str, str]]:
    if not os.path.exists(path):
        return []
    with open(path, "r", newline="") as f:
        return list(csv.DictReader(f))


def write_report_from_run_dir(run_dir: str) -> dict[str, Any]:
    """Regenerate summary.csv, validation.json, and report.md purely offline."""
    with open(os.path.join(run_dir, "metadata.json"), "r") as f:
        meta = json.load(f)
    warmups = _read_csv_if_exists(os.path.join(run_dir, "warmups.csv"))
    attempts = _read_csv_if_exists(os.path.join(run_dir, "attempts.csv"))
    memory_rows = _read_csv_if_exists(os.path.join(run_dir, "memory.csv"))
    throughput_rows = _read_csv_if_exists(os.path.join(run_dir, "throughput.csv"))
    throughput_jobs = _read_csv_if_exists(os.path.join(run_dir, "throughput_jobs.csv"))
    leftovers_path = os.path.join(run_dir, "leftovers.json")
    if os.path.exists(leftovers_path):
        with open(leftovers_path, "r") as lf:
            leftovers = json.load(lf)
    else:
        leftovers = {}

    # Compute per-session and aggregate stats (valid successes only!)
    summary_rows: list[dict[str, Any]] = []
    metric_cols = meta.get("summary_metrics") or [("total_ms", "total_ms")]

    session_groups: dict[tuple[str, str, str, str], list[dict[str, str]]] = {}
    agg_groups: dict[tuple[str, str, str], list[dict[str, str]]] = {}
    for row in attempts:
        grp = row.get("phase_group", "")
        wl = row.get("workload", "")
        sess = row.get("session", "1")
        for mname, col in metric_cols:
            if col not in row:
                continue
            session_groups.setdefault((sess, grp, wl, mname), []).append(row)
            agg_groups.setdefault((grp, wl, mname), []).append(row)

    def summarize_bucket(scope: str, sess: str, grp: str, wl: str, mname: str, col: str, rows: list[dict[str, str]]) -> dict[str, Any]:
        tot = len(rows)
        ok_rows = [r for r in rows if r.get("status") == "ok"]
        fails = sum(1 for r in rows if r.get("status") == "fail")
        timeouts = sum(1 for r in rows if r.get("status") == "timeout")
        excluded = sum(1 for r in rows if r.get("status") == "excluded")
        vals: list[float] = []
        for r in ok_rows:
            raw = r.get(col, "")
            if raw not in ("", "null", "None"):
                vals.append(float(raw))
        st = calc_stats(vals)
        return {
            "scope": scope,
            "session": sess,
            "phase_group": grp,
            "workload": wl,
            "metric": mname,
            "attempts": tot,
            "valid_ok": len(vals),
            "failures": fails,
            "timeouts": timeouts,
            "excluded": excluded,
            "failure_rate_pct": round(((fails + timeouts) / tot) * 100.0, 2) if tot else None,
            "timeout_rate_pct": round((timeouts / tot) * 100.0, 2) if tot else None,
            "min_ms": st["min_ms"],
            "mean_ms": st["mean_ms"],
            "p50_ms": st["p50_ms"],
            "p95_ms": st["p95_ms"],
            "p99_ms": st["p99_ms"],
            "max_ms": st["max_ms"],
            "stddev_ms": st["stddev_ms"],
        }

    col_lookup = {m: c for m, c in metric_cols}
    for (sess, grp, wl, mname), rows in sorted(session_groups.items()):
        summary_rows.append(summarize_bucket("session", sess, grp, wl, mname, col_lookup[mname], rows))
    for (grp, wl, mname), rows in sorted(agg_groups.items()):
        summary_rows.append(summarize_bucket("aggregate", "all", grp, wl, mname, col_lookup[mname], rows))

    sum_fields = [
        "scope", "session", "phase_group", "workload", "metric",
        "attempts", "valid_ok", "failures", "timeouts", "excluded",
        "failure_rate_pct", "timeout_rate_pct",
        "min_ms", "mean_ms", "p50_ms", "p95_ms", "p99_ms", "max_ms", "stddev_ms",
    ]
    with open(os.path.join(run_dir, "summary.csv"), "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=sum_fields)
        w.writeheader()
        for r in summary_rows:
            w.writerow({k: fmt_csv(r[k]) for k in sum_fields})

    validation = evaluate_methodology(
        meta, warmups, attempts, memory_rows, leftovers,
        run_dir=run_dir, throughput_rows=throughput_rows, throughput_jobs=throughput_jobs,
    )
    with open(os.path.join(run_dir, "validation.json"), "w") as f:
        json.dump(validation, f, indent=2)

    # Render Markdown report
    suite = meta.get("suite", "unknown").upper()
    vmap = validation.get("verdicts", {})
    md: list[str] = [
        f"# Silo {suite} Benchmark Report (Publication Harness)",
        "",
        f"- **Run ID:** `{os.path.basename(run_dir)}`",
        f"- **Methodology Validation:** **`{validation['overall']}`** (data_integrity=`{vmap.get('data_integrity')}`, execution_reliability=`{vmap.get('execution_reliability')}`, latency=`{vmap.get('latency')}`, memory=`{vmap.get('memory')}`, throughput=`{vmap.get('throughput')}`)",
        f"- **Timestamp (UTC):** `{meta.get('timestamp_utc')}`",
        f"- **Harness Git Revision:** `{meta.get('harness_git_revision')}` (dirty: `{meta.get('harness_dirty')}`)",
        f"- **Embedded Binary Revision:** `{meta.get('embedded_git_revision')}` (vcs.modified: `{meta.get('embedded_vcs_modified')}`)",
        f"- **Binary SHA-256:** `{meta.get('binary_sha256')}` (`{meta.get('binary_size_bytes')}` bytes, `{meta.get('binary_link_type')}`)",
        f"- **Compiler:** `{meta.get('compiler')}` | **Build flags:** `{', '.join(meta.get('build_flags', [])) or 'null'}`",
        f"- **Host:** `{meta.get('kernel')}` (`{meta.get('arch')}`), `{meta.get('cpu_model')}` ({meta.get('cpu_count')} vCPUs), `{meta.get('mem_total_gib')}` GiB RAM",
        f"- **Mode:** strict=`{meta.get('strict')}`, sessions=`{meta.get('sessions')}`, seeds=`{meta.get('seeds')}`, warmups=`{meta.get('warmup')}`, runs/session=`{meta.get('runs_per_session')}`",
        f"- **Limits:** Silo=`{meta.get('limits', {}).get('memory_mib')}` MiB (`{meta.get('limits', {}).get('memory_bytes')}` B), Guest VM=`{meta.get('limits', {}).get('guest_memory_mib', meta.get('limits', {}).get('memory_mib'))}` MiB, `{meta.get('limits', {}).get('pids')}` PIDs, `{meta.get('limits', {}).get('cpus')}` CPU (`{meta.get('limits', {}).get('cpu_max')}`), network=`{meta.get('limits', {}).get('network')}`",
        "",
        "## 1. Methodology Validation (PASS / FAIL)",
        "",
        "| Check | Kind | Status | Detail |",
        "| :--- | :--- | :--- | :--- |",
    ]
    for chk in validation["checks"]:
        md.append(f"| `{chk['check']}` | `{chk.get('kind', 'integrity')}` | **{chk['status']}** | {chk['detail']} |")

    md.extend(["", "## 2. Engines, Pinned Image Identity & Effective Limits", ""])
    for eng, info in sorted(meta.get("engines", {}).items()):
        md.append(
            f"- **`{eng}`**: version=`{info.get('version')}`, transport=`{info.get('transport', 'n/a')}`, "
            f"storage=`{info.get('storage_driver', 'n/a')}`, alpine=`{info.get('alpine_release')}`, "
            f"busybox_sha256=`{info.get('busybox_sha256')}`, loader_sha256=`{info.get('loader_sha256')}`, "
            f"cache_verified=`{info.get('cache_verified')}`"
        )
    if meta.get("qemu_artifacts"):
        qa = meta["qemu_artifacts"]
        md.extend([
            "",
            f"- **QEMU artifacts:** kernel=`{qa.get('kernel_path')}` (sha256=`{qa.get('kernel_sha256')}`, `{qa.get('kernel_bytes')}` B), "
            f"initrd_fast_sha256=`{qa.get('initrd_fast_sha256')}`, initrd_barrier_sha256=`{qa.get('initrd_barrier_sha256') or qa.get('initrd_sleep_sha256')}`, "
            f"busybox_sha256=`{qa.get('busybox_sha256')}`, ksm=`{qa.get('ksm_run')}`",
            f"- **QEMU q35 argv:** `{json.dumps(qa.get('q35_argv'))}`",
            f"- **QEMU microvm argv:** `{json.dumps(qa.get('microvm_argv'))}`",
        ])

    if meta.get("limit_checks"):
        md.extend([
            "",
            "| Engine | `memory.max` | `pids.max` | `cpu.max` | Netns Isolated | Pass |",
            "| :--- | :--- | :--- | :--- | :--- | :--- |",
        ])
        for eng, lchk in sorted(meta["limit_checks"].items()):
            md.append(
                f"| `{eng}` | `{lchk.get('memory_max')}` | `{lchk.get('pids_max')}` | `{lchk.get('cpu_max')}` | `{lchk.get('netns_isolated')}` | `{lchk.get('ok')}` |"
            )

    md.extend([
        "",
        "## 3. Execution Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)",
        "",
        "| Scope | Session | Group | Workload | Metric | Attempts | OK | Fail | Timeout | Excl | Fail % | Timeout % | Min | Mean | P50 | P95 | P99 | Max | StdDev |",
        "| :--- | :--- | :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
    ])
    for r in summary_rows:
        p99_txt = "null (n<1000)" if (r["p99_ms"] is None and 0 < r["valid_ok"] < 1000) else fmt_md(r["p99_ms"])
        md.append(
            f"| `{r['scope']}` | `{r['session']}` | `{r['phase_group']}` | `{r['workload']}` | `{r['metric']}` | "
            f"{r['attempts']} | {r['valid_ok']} | {r['failures']} | {r['timeouts']} | {r['excluded']} | "
            f"{fmt_md(r['failure_rate_pct'], 2, '%')} | {fmt_md(r['timeout_rate_pct'], 2, '%')} | "
            f"{fmt_md(r['min_ms'])} | {fmt_md(r['mean_ms'])} | {fmt_md(r['p50_ms'])} | {fmt_md(r['p95_ms'])} | "
            f"{p99_txt} | {fmt_md(r['max_ms'])} | {fmt_md(r['stddev_ms'])} |"
        )

    if memory_rows:
        md.extend([
            "",
            "## 4. Synchronized Concurrent Memory (Readiness Barrier, Verified Overlap, Deduplicated PID Tree)",
            "",
            "| Session | Concurrency | Runtime | Rep | Overlap Verified | Tree `VmRSS` (MiB) | Tree `Pss` (MiB) | Cgroup Sum (KiB) | `MemAvailable` Drop (MiB) | Note |",
            "| :--- | ---: | :--- | ---: | :--- | ---: | ---: | ---: | ---: | :--- |",
        ])
        for m in memory_rows:
            md.append(
                f"| `{m.get('session')}` | {m.get('concurrency')} | `{m.get('runtime')}` | {m.get('rep')} | "
                f"`{m.get('verified_overlap')}` | {fmt_md(m.get('tree_rss_mib'), 2)} | {fmt_md(m.get('tree_pss_mib'), 2)} | "
                f"{fmt_md(m.get('cgroup_sum_kib'), 1)} | {fmt_md(m.get('memavail_drop_mib'), 2)} | {m.get('note', '')} |"
            )

    if throughput_rows:
        md.extend([
            "",
            "## 5. Pure Throughput Bursts (No Artificial Sleeps, Valid Successes / Elapsed Seconds)",
            "",
            "| Session | Concurrency | Runtime | Rep | Attempts | OK | Fail | Timeout | Elapsed (ms) | Jobs/sec |",
            "| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
        ])
        for t in throughput_rows:
            md.append(
                f"| `{t.get('session')}` | {t.get('concurrency')} | `{t.get('runtime')}` | {t.get('rep')} | "
                f"{t.get('attempts')} | {t.get('successes')} | {t.get('failures')} | {t.get('timeouts')} | "
                f"{fmt_md(t.get('elapsed_ms'), 2)} | {fmt_md(t.get('jobs_per_sec'), 2)} |"
            )

    md.extend([
        "",
        "## 6. Tracked Resource Leftovers (Before / After Targeted Recovery)",
        "",
        "```json",
        json.dumps(leftovers, indent=2),
        "```",
        "",
        "## 7. Methodology & Limitations",
        "",
        "- **Clock & driver:** Single persistent Python driver using `time.monotonic_ns()` (no per-attempt external timing forks).",
        "- **Failures & exclusions:** Every attempt, failure, timeout, and exclusion is preserved in `attempts.csv`; failed measured attempts are never retried or discarded.",
        "- **Unavailable values:** Reported as `null`, never fabricated zeros.",
        "- **Tail statistics:** R-7 linear interpolation; `P99` is suppressed (`null (n<1000)`) below 1,000 valid samples.",
        "- **Security boundary differences:** Silo shares the host Linux kernel (namespaces, OverlayFS, cgroups v2, cap drop, `no_new_privs`, seccomp-bpf). Podman provides a full OCI engine (`conmon` + `crun`/registries/Compose). KVM/QEMU enforces hardware virtualization with a separate guest kernel.",
        "- **Memory barrier differences:** CLI and KVM suites synchronize concurrent memory waves with stdin-pipe readiness/release acknowledgements (`BENCH_READY` / `BENCH_RELEASED`). HTTP run APIs lack bidirectional stdin streaming, so the API suite verifies in-guest readiness (`BENCH_READY` marker file in Silo `upper_dir`, demuxed `BENCH_READY` stdout in Podman logs) and releases all held workloads simultaneously via each engine's HTTP kill endpoint.",
        "- **KVM serial diagnostics:** QEMU runs with `-chardev stdio,id=ser0,signal=off` and `loglevel=3 panic=-1` so normal boots remain quiet while kernel errors, oopses, and panics are preserved in per-failure diagnostic logs.",
        f"- **Offline regeneration:** `python3 scripts/bench_driver.py regen {run_dir} --strict`",
        "",
    ])

    with open(os.path.join(run_dir, "report.md"), "w") as f:
        f.write("\n".join(md))

    return validation


M05_CONFIGS: list[dict[str, Any]] = [
    {"id": "config-a-64m", "label": "Config A (Silo 64 MiB / QEMU 64 MiB)", "silo_mem_mib": 64, "guest_mem_mib": 64, "primary_candidate": False},
    {"id": "config-b-96m", "label": "Config B (Silo 64 MiB / QEMU 96 MiB)", "silo_mem_mib": 64, "guest_mem_mib": 96, "primary_candidate": False},
    {"id": "config-c-128m", "label": "Config C (Silo 64 MiB / QEMU 128 MiB — primary stability candidate)", "silo_mem_mib": 64, "guest_mem_mib": 128, "primary_candidate": True},
]


def _median_or_none(vals: list[float]) -> float | None:
    if not vals:
        return None
    return round(statistics.median(vals), 3)


def _find_latest_run_dir(config_dir: str) -> str | None:
    runs_root = os.path.join(config_dir, "runs")
    if not os.path.isdir(runs_root):
        return None
    cands = sorted(
        os.path.join(runs_root, d)
        for d in os.listdir(runs_root)
        if os.path.isdir(os.path.join(runs_root, d))
    )
    return cands[-1] if cands else None


def generate_m05_consolidated_report(base_dir: str) -> dict[str, Any]:
    """Build consolidated M05 RAM sensitivity comparison across Configs A, B, and C."""
    state_path = os.path.join(base_dir, "m05_state.json")
    state: dict[str, Any] = {}
    if os.path.isfile(state_path):
        with open(state_path, "r") as f:
            state = json.load(f)

    manifest_path = os.path.join(base_dir, "artifact_manifest.json")
    manifest: dict[str, Any] = {}
    if os.path.isfile(manifest_path):
        with open(manifest_path, "r") as f:
            manifest = json.load(f)

    entries: list[dict[str, Any]] = []
    artifact_hashes_seen: dict[str, set[str]] = {
        "kernel_sha256": set(),
        "initrd_fast_sha256": set(),
        "initrd_barrier_sha256": set(),
        "busybox_sha256": set(),
    }
    binary_hashes_seen: set[str] = set()
    csv_rows: list[dict[str, Any]] = []

    for cfg in M05_CONFIGS:
        cid = cfg["id"]
        st_cfg = (state.get("configs") or {}).get(cid, {})
        rdir = st_cfg.get("run_dir")
        if rdir and not os.path.isdir(rdir):
            # Support relative path if repo moved between machines
            cand = os.path.join(base_dir, cid, "runs", os.path.basename(rdir))
            if os.path.isdir(cand):
                rdir = cand
        if not rdir:
            rdir = _find_latest_run_dir(os.path.join(base_dir, cid))

        entry: dict[str, Any] = {
            **cfg,
            "status": st_cfg.get("status", "missing" if not rdir else "completed"),
            "run_dir": os.path.relpath(rdir, base_dir) if rdir else None,
            "data_integrity": "FAIL",
            "execution_reliability": "FAIL",
            "overall": "FAIL",
            "latency": [],
            "memory": [],
            "throughput": [],
            "failure_categories": {},
            "leftovers_after": None,
            "cleanup_errors": None,
            "binary_sha256": None,
        }
        if rdir and os.path.isfile(os.path.join(rdir, "metadata.json")):
            with open(os.path.join(rdir, "metadata.json"), "r") as mf:
                meta = json.load(mf)
            entry["binary_sha256"] = meta.get("binary_sha256")
            if meta.get("binary_sha256"):
                binary_hashes_seen.add(str(meta["binary_sha256"]))
            qa = meta.get("qemu_artifacts") or {}
            for hk in artifact_hashes_seen:
                if qa.get(hk):
                    artifact_hashes_seen[hk].add(str(qa[hk]))

            val_path = os.path.join(rdir, "validation.json")
            if os.path.isfile(val_path):
                with open(val_path, "r") as vf:
                    val = json.load(vf)
                vmap = val.get("verdicts") or {}
                entry["data_integrity"] = val.get("data_integrity") or vmap.get("data_integrity", "FAIL")
                entry["execution_reliability"] = val.get("execution_reliability") or vmap.get("execution_reliability", "FAIL")
                entry["overall"] = val.get("overall", "FAIL")
                entry["failure_categories"] = dict((val.get("failure_summary") or {}).get("categories") or {})

            lo_path = os.path.join(rdir, "leftovers.json")
            if os.path.isfile(lo_path):
                with open(lo_path, "r") as lf:
                    lo = json.load(lf)
                aft = lo.get("after_recovery") or {}
                entry["leftovers_after"] = sum(len(v) for v in aft.values() if isinstance(v, list))
                entry["cleanup_errors"] = len(aft.get("cleanup_errors") or [])

            for row in _read_csv_if_exists(os.path.join(rdir, "summary.csv")):
                if row.get("scope") == "aggregate":
                    entry["latency"].append(row)
                    csv_rows.append({
                        "config_id": cid,
                        "guest_mem_mib": cfg["guest_mem_mib"],
                        "primary_candidate": cfg["primary_candidate"],
                        "section": "latency",
                        "workload_or_runtime": row.get("workload"),
                        "metric": row.get("metric"),
                        "concurrency": 1,
                        "attempts_or_waves": row.get("attempts"),
                        "ok_or_verified": row.get("valid_ok"),
                        "failures": row.get("failures"),
                        "timeouts": row.get("timeouts"),
                        "p50_or_rss_or_jps": row.get("p50_ms"),
                        "p95_or_pss": row.get("p95_ms"),
                    })

            mem_grp: dict[tuple[str, int], list[dict[str, str]]] = {}
            for row in _read_csv_if_exists(os.path.join(rdir, "memory.csv")):
                try:
                    cval = int(row.get("concurrency") or 0)
                except ValueError:
                    continue
                mem_grp.setdefault((row.get("runtime", ""), cval), []).append(row)
            for (rt, cval), rows in sorted(mem_grp.items()):
                valid_rss = [v for r in rows if str(r.get("verified_overlap", "")).lower() == "true" and (v := _is_finite_number(r.get("tree_rss_mib"))) is not None]
                valid_pss = [v for r in rows if str(r.get("verified_overlap", "")).lower() == "true" and (v := _is_finite_number(r.get("tree_pss_mib"))) is not None]
                rec = {
                    "runtime": rt,
                    "concurrency": cval,
                    "total_waves": len(rows),
                    "verified_waves": len(valid_rss),
                    "invalid_waves": len(rows) - len(valid_rss),
                    "rss_median_mib": _median_or_none(valid_rss),
                    "pss_median_mib": _median_or_none(valid_pss),
                }
                entry["memory"].append(rec)
                csv_rows.append({
                    "config_id": cid,
                    "guest_mem_mib": cfg["guest_mem_mib"],
                    "primary_candidate": cfg["primary_candidate"],
                    "section": "memory",
                    "workload_or_runtime": rt,
                    "metric": "tree_rss_pss_mib",
                    "concurrency": cval,
                    "attempts_or_waves": len(rows),
                    "ok_or_verified": len(valid_rss),
                    "failures": len(rows) - len(valid_rss),
                    "timeouts": 0,
                    "p50_or_rss_or_jps": fmt_csv(rec["rss_median_mib"]),
                    "p95_or_pss": fmt_csv(rec["pss_median_mib"]),
                })

            tp_grp: dict[tuple[str, int], list[dict[str, str]]] = {}
            for row in _read_csv_if_exists(os.path.join(rdir, "throughput.csv")):
                try:
                    cval = int(row.get("concurrency") or 0)
                except ValueError:
                    continue
                tp_grp.setdefault((row.get("runtime", ""), cval), []).append(row)
            for (rt, cval), rows in sorted(tp_grp.items()):
                jps_vals = [v for r in rows if (v := _is_finite_number(r.get("jobs_per_sec"))) is not None]
                fa_sum = sum(int(r.get("failures") or 0) for r in rows if str(r.get("failures") or "").isdigit())
                to_sum = sum(int(r.get("timeouts") or 0) for r in rows if str(r.get("timeouts") or "").isdigit())
                att_sum = sum(int(r.get("attempts") or 0) for r in rows if str(r.get("attempts") or "").isdigit())
                ok_sum = sum(int(r.get("successes") or 0) for r in rows if str(r.get("successes") or "").isdigit())
                rec = {
                    "runtime": rt,
                    "concurrency": cval,
                    "waves": len(rows),
                    "job_attempts": att_sum,
                    "job_successes": ok_sum,
                    "job_failures": fa_sum,
                    "job_timeouts": to_sum,
                    "jps_median": _median_or_none(jps_vals),
                }
                entry["throughput"].append(rec)
                csv_rows.append({
                    "config_id": cid,
                    "guest_mem_mib": cfg["guest_mem_mib"],
                    "primary_candidate": cfg["primary_candidate"],
                    "section": "throughput",
                    "workload_or_runtime": rt,
                    "metric": "jobs_per_sec",
                    "concurrency": cval,
                    "attempts_or_waves": att_sum,
                    "ok_or_verified": ok_sum,
                    "failures": fa_sum,
                    "timeouts": to_sum,
                    "p50_or_rss_or_jps": fmt_csv(rec["jps_median"]),
                    "p95_or_pss": "null",
                })

        entries.append(entry)

    artifact_parity_ok = all(len(v) <= 1 for v in artifact_hashes_seen.values()) and len(binary_hashes_seen) <= 1
    consolidated = {
        "generated_utc": utc_now(),
        "primary_stability_candidate": "config-c-128m",
        "artifact_manifest": manifest,
        "artifact_parity_ok": artifact_parity_ok,
        "artifact_hashes_seen": {k: sorted(v) for k, v in artifact_hashes_seen.items()},
        "binary_hashes_seen": sorted(binary_hashes_seen),
        "configs": entries,
    }

    os.makedirs(base_dir, exist_ok=True)
    with open(os.path.join(base_dir, "consolidated_summary.json"), "w") as f:
        json.dump(consolidated, f, indent=2)

    fields = [
        "config_id", "guest_mem_mib", "primary_candidate", "section",
        "workload_or_runtime", "metric", "concurrency", "attempts_or_waves",
        "ok_or_verified", "failures", "timeouts", "p50_or_rss_or_jps", "p95_or_pss",
    ]
    with open(os.path.join(base_dir, "consolidated_summary.csv"), "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=fields)
        w.writeheader()
        for r in csv_rows:
            w.writerow(r)

    md: list[str] = [
        "# M05 KVM Guest RAM Sensitivity Report (Consolidated)",
        "",
        f"- **Generated (UTC):** `{consolidated['generated_utc']}`",
        "- **Predeclared Primary Stability Candidate:** **`config-c-128m`** (Silo 64 MiB cgroup, QEMU 128 MiB guest RAM)",
        f"- **Shared Artifact & Binary Parity:** **`{'PASS' if artifact_parity_ok else 'FAIL'}`**",
        f"- **Binary SHA-256(s):** `{', '.join(sorted(binary_hashes_seen)) or 'none'}`",
        "",
        "## 1. Configuration Verdicts",
        "",
        "| Config | Silo Limit | Guest RAM | Candidate | Status | Data Integrity | Execution Reliability | Overall | Leftovers | Cleanup Errors | Failure Categories |",
        "| :--- | ---: | ---: | :--- | :--- | :--- | :--- | :--- | ---: | ---: | :--- |",
    ]
    for e in entries:
        fc_txt = ", ".join(f"{k}={v}" for k, v in sorted(e["failure_categories"].items())) or "none"
        cand_txt = "Primary" if e["primary_candidate"] else "Comparison"
        md.append(
            f"| `{e['id']}` | {e['silo_mem_mib']} MiB | {e['guest_mem_mib']} MiB | {cand_txt} | `{e['status']}` | "
            f"**{e['data_integrity']}** | **{e['execution_reliability']}** | **{e['overall']}** | "
            f"{fmt_md(e['leftovers_after'], 0)} | {fmt_md(e['cleanup_errors'], 0)} | {fc_txt} |"
        )

    md.extend([
        "",
        "## 2. Sequential Latency Comparison (`boot_to_ready` and `full_exit`, valid successes only)",
        "",
        "| Config | Guest RAM | Workload | Metric | OK / Attempts | Fail | Timeout | Fail % | P50 (ms) | P95 (ms) |",
        "| :--- | ---: | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |",
    ])
    for e in entries:
        for r in e["latency"]:
            md.append(
                f"| `{e['id']}` | {e['guest_mem_mib']} MiB | `{r.get('workload')}` | `{r.get('metric')}` | "
                f"{r.get('valid_ok')}/{r.get('attempts')} | {r.get('failures')} | {r.get('timeouts')} | "
                f"{fmt_md(r.get('failure_rate_pct'), 2, '%')} | {fmt_md(r.get('p50_ms'))} | {fmt_md(r.get('p95_ms'))} |"
            )

    md.extend([
        "",
        "## 3. Synchronized Concurrent Memory (Verified Waves Only)",
        "",
        "| Config | Guest RAM | Runtime | Concurrency | Verified / Total | Invalid | Median `VmRSS` (MiB) | Median `Pss` (MiB) |",
        "| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: |",
    ])
    for e in entries:
        for m in e["memory"]:
            md.append(
                f"| `{e['id']}` | {e['guest_mem_mib']} MiB | `{m['runtime']}` | {m['concurrency']} | "
                f"{m['verified_waves']}/{m['total_waves']} | {m['invalid_waves']} | "
                f"{fmt_md(m['rss_median_mib'], 2)} | {fmt_md(m['pss_median_mib'], 2)} |"
            )

    md.extend([
        "",
        "## 4. Throughput Comparison (Completed Jobs / Elapsed Seconds)",
        "",
        "| Config | Guest RAM | Runtime | Concurrency | OK / Attempts | Fail | Timeout | Median Jobs/sec |",
        "| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: |",
    ])
    for e in entries:
        for t in e["throughput"]:
            md.append(
                f"| `{e['id']}` | {e['guest_mem_mib']} MiB | `{t['runtime']}` | {t['concurrency']} | "
                f"{t['job_successes']}/{t['job_attempts']} | {t['job_failures']} | {t['job_timeouts']} | "
                f"{fmt_md(t['jps_median'], 2)} |"
            )

    md.extend([
        "",
        "## 5. Artifact Hash Parity",
        "",
    ])
    for hk, vals in sorted(artifact_hashes_seen.items()):
        md.append(f"- `{hk}`: `{', '.join(sorted(vals)) or 'none'}`")

    with open(os.path.join(base_dir, "consolidated_report.md"), "w") as f:
        f.write("\n".join(md) + "\n")

    return consolidated
