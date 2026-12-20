#!/usr/bin/env python3
"""Regression tests for Silo's strict benchmark library and driver."""

from __future__ import annotations

import argparse
import csv
import json
import os
import struct
import subprocess
import sys
import tempfile
import time
import unittest

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCRIPTS_DIR = os.path.join(REPO_ROOT, "scripts")
if SCRIPTS_DIR not in sys.path:
    sys.path.insert(0, SCRIPTS_DIR)

import benchlib as bl
import bench_driver as bd


def _frame(stream_type: int, payload: bytes) -> bytes:
    return struct.pack(">BBBBI", stream_type, 0, 0, 0, len(payload)) + payload


class TestStrictValidation(unittest.TestCase):
    def test_binary_hash_check(self) -> None:
        ok, _ = bl.check_binary_hash("abc123", "ABC123")
        self.assertTrue(ok)
        ok, msg = bl.check_binary_hash("abc123", "deadbeef")
        self.assertFalse(ok)
        self.assertIn("mismatch", msg)

    def test_strict_prechecks_abort_on_dirty_and_hash(self) -> None:
        args = argparse.Namespace(strict=True, allow_dirty=False, expected_sha256="deadbeef")
        meta = {
            "harness_dirty": True,
            "harness_dirty_files": ["M foo.go"],
            "embedded_vcs_modified": True,
            "binary_sha256": "abc123",
        }
        with self.assertRaises(bl.BenchmarkError):
            bd.common_strict_prechecks(args, meta)

        args.allow_dirty = True
        with self.assertRaises(bl.BenchmarkError):
            bd.common_strict_prechecks(args, meta)

        args.expected_sha256 = "abc123"
        bd.common_strict_prechecks(args, meta)
        self.assertTrue(meta["hash_check"]["ok"])

    def test_expected_sha256_propagates_through_parser(self) -> None:
        p = bd.build_parser()
        ns = p.parse_args(["cli", "--expected-sha256", "feedface"])
        self.assertEqual(ns.expected_sha256, "feedface")

    def test_alpine_identity_parity(self) -> None:
        same = {
            "silo": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "bb"},
            "podman": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "bb"},
        }
        self.assertTrue(bl.check_alpine_identity(same)[0])

        diff_ver = {
            "silo": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "bb"},
            "podman": {"alpine_release": "3.21.10", "busybox_sha256": "aa", "loader_sha256": "bb"},
        }
        self.assertFalse(bl.check_alpine_identity(diff_ver)[0])

        diff_bb = {
            "silo": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "bb"},
            "podman": {"alpine_release": "3.21.3", "busybox_sha256": "cc", "loader_sha256": "bb"},
        }
        self.assertFalse(bl.check_alpine_identity(diff_bb)[0])

        diff_ld = {
            "silo": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "bb"},
            "podman": {"alpine_release": "3.21.3", "busybox_sha256": "aa", "loader_sha256": "dd"},
        }
        self.assertFalse(bl.check_alpine_identity(diff_ld)[0])

    def test_strict_json_parser(self) -> None:
        self.assertEqual(bl.parse_strict_json('{"ok": true}'), {"ok": True})
        for bad in ("", "{", '{"ok": true} trailing', "[1, 2]", b"\xff\xfe"):
            with self.assertRaises(bl.ResponseFormatError):
                bl.parse_strict_json(bad)

    def test_podman_stream_demux_strict(self) -> None:
        raw = _frame(1, b"BENCH_OK\n") + _frame(2, b"warn\n")
        out, err = bl.demux_podman_stream(raw)
        self.assertEqual(out, b"BENCH_OK\n")
        self.assertEqual(err, b"warn\n")
        self.assertEqual(bl.demux_podman_stream(b""), (b"", b""))

        with self.assertRaises(bl.StreamFormatError):
            bl.demux_podman_stream(b"\x01\x00\x00")  # truncated header
        with self.assertRaises(bl.StreamFormatError):
            bl.demux_podman_stream(struct.pack(">BBBBI", 1, 0, 0, 0, 10) + b"short")  # truncated payload
        with self.assertRaises(bl.StreamFormatError):
            bl.demux_podman_stream(_frame(9, b"bad"))  # invalid stream type
        with self.assertRaises(bl.StreamFormatError):
            bl.demux_podman_stream(struct.pack(">BBBBI", 1, 0, 1, 0, 2) + b"ok")  # non-zero reserved byte

    def test_exact_output_and_line_markers(self) -> None:
        self.assertTrue(bl.validate_exact_output("BENCH_OK\n", "BENCH_OK")[0])
        self.assertTrue(bl.validate_exact_output("BENCH_OK\r\n", "BENCH_OK")[0])
        self.assertFalse(bl.validate_exact_output("BENCH_OK extra\n", "BENCH_OK")[0])
        self.assertFalse(bl.validate_exact_output("NOT_BENCH_OK\n", "BENCH_OK")[0])
        self.assertFalse(bl.validate_exact_output("", "BENCH_OK")[0])

        self.assertTrue(bl.validate_exact_line("boot\r\nBENCH_READY\r\nbye\r\n", "BENCH_READY")[0])
        self.assertFalse(bl.validate_exact_line("boot\r\nFOO BENCH_READY\r\n", "BENCH_READY")[0])
        self.assertFalse(bl.validate_exact_line("BENCH_READY_FAIL\r\n", "BENCH_READY")[0])

    def test_silo_api_false_success_cases(self) -> None:
        good = json.dumps({"exit_code": 0, "stdout": "BENCH_OK\n"}).encode()
        self.assertEqual(bl.validate_silo_api_response(200, good, "BENCH_OK")[0], "ok")
        self.assertEqual(bl.validate_silo_api_response(500, good, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_silo_api_response(200, b'{"exit_code": 0', "BENCH_OK")[0], "fail")
        self.assertEqual(
            bl.validate_silo_api_response(200, json.dumps({"exit_code": 0, "stdout": "BENCH_OK\n", "error": "boom"}).encode(), "BENCH_OK")[0],
            "fail",
        )
        self.assertEqual(
            bl.validate_silo_api_response(200, json.dumps({"exit_code": 0, "stdout": "BENCH_OK\n", "truncated": True}).encode(), "BENCH_OK")[0],
            "fail",
        )
        self.assertEqual(
            bl.validate_silo_api_response(200, json.dumps({"exit_code": 1, "stdout": "BENCH_OK\n"}).encode(), "BENCH_OK")[0],
            "fail",
        )
        self.assertEqual(
            bl.validate_silo_api_response(200, json.dumps({"exit_code": 0, "stdout": "WRONG\n"}).encode(), "BENCH_OK")[0],
            "fail",
        )

    def test_podman_api_false_success_cases(self) -> None:
        cbody = json.dumps({"Id": "abc123def456"}).encode()
        lbody = _frame(1, b"BENCH_OK\n")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 204, 200, b"0\n", 200, lbody, 204, "BENCH_OK")[0], "ok")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 304, 200, b"0\n", 200, lbody, 204, "BENCH_OK")[0], "fail")  # must be fresh start (204), not already-running (304)
        self.assertEqual(bl.validate_podman_api_result(500, cbody, 204, 200, b"0", 200, lbody, 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, b"{}", 204, 200, b"0", 200, lbody, 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 500, 200, b"0", 200, lbody, 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 204, 200, b"1", 200, lbody, 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 204, 200, b"0", 200, b"badframe", 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 204, 200, b"0", 200, _frame(1, b"NOPE\n"), 204, "BENCH_OK")[0], "fail")
        self.assertEqual(bl.validate_podman_api_result(201, cbody, 204, 200, b"0", 200, lbody, 500, "BENCH_OK")[0], "fail")

    def test_overlap_verification(self) -> None:
        self.assertTrue(bl.verify_overlap(5, 5, 5, 5)[0])
        self.assertFalse(bl.verify_overlap(5, 4, 4, 4)[0])
        self.assertFalse(bl.verify_overlap(5, 5, 4, 5)[0])
        self.assertFalse(bl.verify_overlap(5, 5, 5, 4)[0])

    def test_r7_stats_and_p99_suppression(self) -> None:
        empty = bl.calc_stats([])
        self.assertIsNone(empty["mean_ms"])
        self.assertIsNone(empty["p99_ms"])
        self.assertIsNone(empty["stddev_ms"])

        one = bl.calc_stats([42.0])
        self.assertEqual(one["p50_ms"], 42.0)
        self.assertIsNone(one["stddev_ms"])
        self.assertIsNone(one["p99_ms"])

        below = bl.calc_stats([float(i) for i in range(1, 1000)])
        self.assertIsNone(below["p99_ms"])
        self.assertEqual(below["p50_ms"], 500.0)

        thousand = bl.calc_stats([float(i) for i in range(1, 1001)])
        self.assertIsNotNone(thousand["p99_ms"])
        self.assertAlmostEqual(thousand["p99_ms"], 990.01, places=2)

    def test_qemu_argv_preserves_append_single_element(self) -> None:
        argv = bd.build_qemu_argv("q35", "/k", "/i", 64)
        idx = argv.index("-append")
        self.assertEqual(argv[idx + 1], "console=ttyS0 loglevel=3 panic=-1 rdinit=/init")
        cidx = argv.index("-chardev")
        self.assertEqual(argv[cidx + 1], "stdio,id=ser0,signal=off")
        self.assertEqual(argv[argv.index("-serial") + 1], "chardev:ser0")

        margv = bd.build_qemu_argv("microvm", "/k", "/i", 64)
        self.assertEqual(margv[margv.index("-append") + 1], "console=ttyS0 loglevel=3 panic=-1 rdinit=/init reboot=t")

    def test_classify_kvm_failure_all_classes(self) -> None:
        self.assertEqual(bd.bl.classify_kvm_failure(0, False, b"BENCH_READY\r\n", b"", "pipe_err"), "comm_failure")
        self.assertEqual(bd.bl.classify_kvm_failure(None, True, b"", b""), "timeout")
        self.assertEqual(bd.bl.classify_kvm_failure(1, False, b"", b"qemu: cannot allocate memory"), "insufficient_resources")
        self.assertEqual(bd.bl.classify_kvm_failure(0, False, b"Kernel panic - not syncing: VFS", b""), "boot_failure")
        self.assertEqual(bd.bl.classify_kvm_failure(2, False, b"BENCH_READY\n", b""), "nonzero_exit")
        self.assertEqual(bd.bl.classify_kvm_failure(0, False, b"", b""), "premature_exit")
        self.assertEqual(bd.bl.classify_kvm_failure(0, False, b"booting...\n", b""), "missing_marker")
        self.assertEqual(bd.bl.classify_kvm_failure(0, False, b"boot\r\nBENCH_READY\r\n", b""), "ok")
        # M05: guest_memory_panic MUST beat comm_error, exit_code=0, and prior BENCH_READY
        panic_log = b"BENCH_READY\r\n[0.402] Kernel panic - not syncing: System is deadlocked on memory\r\n"
        self.assertEqual(
            bd.bl.classify_kvm_failure(0, False, panic_log, b"", comm_error="BrokenPipeError"),
            "guest_memory_panic",
        )
        self.assertTrue(bd.bl.has_guest_panic(panic_log, b""))
        self.assertFalse(bd.bl.has_guest_panic(b"BENCH_READY\r\nBENCH_RELEASED\r\n", b""))
        # M05: missing BENCH_RELEASED ack rejected when released_marker is required
        self.assertEqual(
            bd.bl.classify_kvm_failure(0, False, b"BENCH_READY\r\n", b"", None, "BENCH_READY", "BENCH_RELEASED", None),
            "missing_release_ack",
        )
        self.assertEqual(
            bd.bl.classify_kvm_failure(0, False, b"BENCH_READY\r\nBENCH_RELEASED\r\n", b"", None, "BENCH_READY", "BENCH_RELEASED", 12345),
            "ok",
        )

    def test_guest_mem_mib_decoupling_and_artifact_hashes(self) -> None:
        p = bd.build_parser()
        ns_default = p.parse_args(["kvm", "--mem-mib", "64"])
        self.assertIsNone(ns_default.guest_mem_mib)
        self.assertEqual(bd.effective_guest_mem_mib(ns_default), 64)

        ns_decoupled = p.parse_args(["kvm", "--mem-mib", "64", "--guest-mem-mib", "128", "--config-id", "config-c-128m", "--primary-candidate"])
        self.assertEqual(ns_decoupled.mem_mib, 64)
        self.assertEqual(bd.effective_guest_mem_mib(ns_decoupled), 128)
        self.assertEqual(ns_decoupled.config_id, "config-c-128m")
        self.assertTrue(ns_decoupled.primary_candidate)

        ok, _ = bd.verify_kvm_artifact_hashes({"kernel_sha256": "aaa"}, {"kernel_sha256": "AAA"})
        self.assertTrue(ok)
        ok_bad, msg = bd.verify_kvm_artifact_hashes({"kernel_sha256": "aaa"}, {"kernel_sha256": "bbb"})
        self.assertFalse(ok_bad)
        self.assertIn("expected bbb, got aaa", msg)

    def test_data_integrity_vs_execution_reliability_and_m05_report(self) -> None:
        with tempfile.TemporaryDirectory() as base:
            cfg_a = os.path.join(base, "config-a-64m", "runs", "kvm-a")
            cfg_b = os.path.join(base, "config-b-96m", "runs", "kvm-b")
            cfg_c = os.path.join(base, "config-c-128m", "runs", "kvm-c")
            for pth in (cfg_a, cfg_b, cfg_c):
                self._write_valid_run_dir(pth)

            # Inject authentic guest_memory_panic failure & invalid null memory wave into Config A
            with open(os.path.join(cfg_a, "attempts.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "total_ms", "reason", "diag"])
                w.writerow([1, 1, "cached_cli", "silo_alpine_echo", "true", 1, "ok", 0, 100.0, "", ""])
                w.writerow([1, 2, "cached_cli", "silo_alpine_echo", "true", 2, "fail", 0, 840.0, "guest_memory_panic", "diagnostics/p.log"])
            with open(os.path.join(cfg_a, "memory.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "failure_class", "note"])
                w.writerow([1, 2, "silo", 1, "false", "null", "null", "null", "null", "guest_memory_panic", "guest_memory_panic;failed_jobs=1"])

            val_a = bl.write_report_from_run_dir(cfg_a)
            self.assertEqual(val_a["data_integrity"], "PASS")
            self.assertEqual(val_a["execution_reliability"], "FAIL")
            self.assertEqual(val_a["overall"], "FAIL")
            self.assertEqual(val_a["failure_summary"]["categories"]["guest_memory_panic"], 2)

            bl.write_report_from_run_dir(cfg_b)
            bl.write_report_from_run_dir(cfg_c)

            with open(os.path.join(base, "m05_state.json"), "w") as sf:
                json.dump({
                    "primary_stability_candidate": "config-c-128m",
                    "configs": {
                        "config-a-64m": {"status": "completed", "run_dir": cfg_a},
                        "config-b-96m": {"status": "completed", "run_dir": cfg_b},
                        "config-c-128m": {"status": "completed", "run_dir": cfg_c},
                    },
                }, sf)

            cons = bl.generate_m05_consolidated_report(base)
            self.assertTrue(cons["artifact_parity_ok"])
            self.assertEqual(cons["primary_stability_candidate"], "config-c-128m")
            by_id = {c["id"]: c for c in cons["configs"]}
            self.assertEqual(by_id["config-a-64m"]["data_integrity"], "PASS")
            self.assertEqual(by_id["config-a-64m"]["execution_reliability"], "FAIL")
            self.assertEqual(by_id["config-a-64m"]["overall"], "FAIL")
            self.assertEqual(by_id["config-c-128m"]["overall"], "PASS")
            self.assertTrue(by_id["config-c-128m"]["primary_candidate"])
            self.assertTrue(os.path.isfile(os.path.join(base, "consolidated_report.md")))
            self.assertTrue(os.path.isfile(os.path.join(base, "consolidated_summary.csv")))
            self.assertTrue(os.path.isfile(os.path.join(base, "consolidated_summary.json")))
            self.assertEqual(bd.main(["m05-report", base]), 0)

    def test_barrier_job_premature_exit_wakes_immediately_and_captures_trailing(self) -> None:
        jb = bd.BarrierJob([sys.executable, "-c", "import sys; sys.stdout.write('oops'); sys.stderr.write('err'); sys.exit(0)"], None)
        jb.start()
        t0 = time.monotonic()
        ready = jb.wait_ready(10.0)
        elapsed = time.monotonic() - t0
        self.assertFalse(ready)
        self.assertLess(elapsed, 2.0)  # woke immediately on EOF, did not block 10s
        ok = jb.finish(5.0)
        self.assertFalse(ok)
        self.assertEqual(bytes(jb.stdout_buf), b"oops")
        self.assertEqual(bytes(jb.stderr_buf), b"err")

    def test_barrier_job_release_marker_ack(self) -> None:
        script = "import sys; print('BENCH_READY', flush=True); sys.stdin.readline(); print('BENCH_RELEASED', flush=True)"
        jb = bd.BarrierJob([sys.executable, "-c", script], None, marker="BENCH_READY", released_marker="BENCH_RELEASED")
        jb.start()
        self.assertTrue(jb.wait_ready(5.0))
        self.assertTrue(jb.release())
        self.assertTrue(jb.finish(5.0))
        self.assertIsNotNone(jb.released_ns)

    def test_collect_tree_mem_kb_5tuple_and_invalid_pid(self) -> None:
        rss, pss, pids, complete, note = bl.collect_tree_mem_kb([99999999])
        self.assertIsNone(rss)
        self.assertIsNone(pss)
        self.assertEqual(pids, [99999999])
        self.assertFalse(complete)
        self.assertIn("state_None", note)

        rss_e, pss_e, pids_e, comp_e, note_e = bl.collect_tree_mem_kb([])
        self.assertIsNone(rss_e)
        self.assertIsNone(pss_e)
        self.assertEqual(pids_e, [])
        self.assertFalse(comp_e)
        self.assertEqual(note_e, "no_root_pids")

        rss_s, pss_s, pids_s, comp_s, note_s = bl.collect_tree_mem_kb([os.getpid()])
        self.assertIn(os.getpid(), pids_s)
        self.assertIsNotNone(rss_s)
        self.assertIsInstance(comp_s, bool)
        self.assertIsInstance(note_s, str)

    def test_pid_alive_rejects_zombie(self) -> None:
        proc = subprocess.Popen([sys.executable, "-c", "pass"])
        # Wait briefly until process exits and becomes zombie before reaping
        deadline = time.monotonic() + 2.0
        while time.monotonic() < deadline and bl.read_proc_state(proc.pid) != "Z":
            time.sleep(0.01)
        if bl.read_proc_state(proc.pid) == "Z":
            self.assertFalse(bl.pid_alive_with_ticks(proc.pid, None, reject_zombie=True))
        proc.wait(timeout=5)
        self.assertFalse(bl.pid_alive_with_ticks(proc.pid, None, reject_zombie=True))

    def _write_valid_run_dir(self, rdir: str) -> None:
        sha64 = "a" * 64
        meta = {
            "suite": "cli",
            "timestamp_utc": "2026-12-20T00:00:00Z",
            "harness_git_revision": "1234567890abcdef",
            "harness_dirty": False,
            "embedded_git_revision": "1234567890abcdef",
            "embedded_vcs_modified": False,
            "binary_sha256": sha64,
            "binary_size_bytes": 100,
            "binary_link_type": "static",
            "compiler": "go1.27.4",
            "build_flags": ["CGO_ENABLED=0"],
            "kernel": "6.8.0",
            "arch": "x86_64",
            "cpu_model": "Test",
            "cpu_count": 4,
            "mem_total_gib": 8.0,
            "strict": True,
            "sessions": 1,
            "seeds": [20261219],
            "warmup": 1,
            "runs_per_session": 2,
            "limits": {"memory_mib": 64, "memory_bytes": 67108864, "pids": 50, "cpus": 1.0, "cpu_max": "100000 100000", "network": "isolated"},
            "hash_check": {"ok": True, "expected": sha64, "detail": "matches expected SHA-256"},
            "alpine_parity_check": {"ok": True, "detail": "ok"},
            "limit_checks": {"silo": {"memory_max": "67108864", "pids_max": "50", "cpu_max": "100000 100000", "netns_isolated": True, "ok": True}},
            "engines": {"silo": {"version": "v0.4.3", "alpine_release": "3.21.3", "cache_verified": True}},
            "summary_metrics": [["total_ms", "total_ms"]],
        }
        os.makedirs(os.path.join(rdir, "schedules"), exist_ok=True)
        with open(os.path.join(rdir, "metadata.json"), "w") as f:
            json.dump(meta, f)
        with open(os.path.join(rdir, "schedules", "session-1.json"), "w") as f:
            json.dump({
                "session": 1,
                "seed": 20261219,
                "sequential": [["silo_alpine_echo", 1], ["silo_alpine_echo", 2]],
                "memory_waves": [[2, "silo", 1]],
                "throughput_waves": [[2, "silo", 1]],
            }, f)
        with open(os.path.join(rdir, "warmups.csv"), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["session", "workload", "warmup_idx", "status", "exit_code", "total_ms", "reason"])
            w.writerow([1, "silo_alpine_echo", 1, "ok", 0, 10.0, ""])
        with open(os.path.join(rdir, "attempts.csv"), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "total_ms", "reason", "diag"])
            w.writerow([1, 1, "cached_cli", "silo_alpine_echo", "true", 1, "ok", 0, 100.0, "", ""])
            w.writerow([1, 2, "cached_cli", "silo_alpine_echo", "true", 2, "ok", 0, 120.0, "", ""])
        with open(os.path.join(rdir, "memory.csv"), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "note"])
            w.writerow([1, 2, "silo", 1, "true", 12.5, 9.5, 4096.0, 10.0, "verified"])
        with open(os.path.join(rdir, "throughput.csv"), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["session", "concurrency", "runtime", "rep", "attempts", "successes", "failures", "timeouts", "elapsed_ms", "jobs_per_sec"])
            w.writerow([1, 2, "silo", 1, 2, 2, 0, 0, 200.0, 10.0])
        with open(os.path.join(rdir, "throughput_jobs.csv"), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["session", "concurrency", "runtime", "rep", "job_idx", "status", "exit_code", "start_ns", "end_ns", "elapsed_ms", "reason"])
            w.writerow([1, 2, "silo", 1, 0, "ok", 0, 1000000, 101000000, 100.0, ""])
            w.writerow([1, 2, "silo", 1, 1, "ok", 0, 1000000, 121000000, 120.0, ""])
        with open(os.path.join(rdir, "leftovers.json"), "w") as f:
            json.dump({"before_recovery": {}, "after_recovery": {"external_containers": [], "tracked_pids": [], "cgroups": [], "silo_state_files": [], "silo_instance_dirs": [], "cleanup_errors": []}}, f)

    def test_valid_dataset_passes_all_verdicts_and_regen_strict(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["overall"], "PASS")
            self.assertEqual(val["data_integrity"], "PASS")
            self.assertEqual(val["execution_reliability"], "PASS")
            self.assertEqual(val["verdicts"], {
                "latency": "PASS",
                "memory": "PASS",
                "throughput": "PASS",
                "data_integrity": "PASS",
                "execution_reliability": "PASS",
                "overall": "PASS",
            })
            self.assertEqual(bd.main(["regen", rdir, "--strict"]), 0)

    def test_metadata_only_dataset_fails_and_regen_strict_exits_nonzero(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            for fn in ("warmups.csv", "attempts.csv", "memory.csv", "throughput.csv", "throughput_jobs.csv", "leftovers.json"):
                os.remove(os.path.join(rdir, fn))
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["overall"], "FAIL")
            self.assertEqual(val["verdicts"]["latency"], "FAIL")
            self.assertEqual(val["verdicts"]["memory"], "FAIL")
            self.assertEqual(val["verdicts"]["throughput"], "FAIL")
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["mandatory_evidence_files"], "FAIL")
            self.assertEqual(bd.main(["regen", rdir, "--strict"]), 1)

    def test_validator_rejects_missing_session_duplicates_and_bad_schedule(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            mp = os.path.join(rdir, "metadata.json")
            with open(mp) as f:
                meta = json.load(f)
            meta["sessions"] = 2
            meta["seeds"] = [1, 2]
            with open(mp, "w") as f:
                json.dump(meta, f)
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["overall"], "FAIL")
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["all_sessions_present_in_attempts"], "FAIL")
            self.assertEqual(by_name["memory_non_empty_all_sessions"], "FAIL")
            self.assertEqual(by_name["throughput_non_empty_all_sessions"], "FAIL")

        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            with open(os.path.join(rdir, "attempts.csv"), "a", newline="") as f:
                csv.writer(f).writerow([1, 2, "cached_cli", "silo_alpine_echo", "true", 2, "ok", 0, 115.0, "", ""])
            val = bl.write_report_from_run_dir(rdir)
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["attempts_unique_and_ordered"], "FAIL")

        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            with open(os.path.join(rdir, "schedules", "session-1.json"), "w") as f:
                json.dump({"session": 1, "seed": 20261219, "sequential": [["silo_alpine_echo", 1]], "memory_waves": [[2, "silo", 1]], "throughput_waves": [[2, "silo", 1]]}, f)
            val = bl.write_report_from_run_dir(rdir)
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["schedule_correspondence"], "FAIL")

    def test_validator_rejects_throughput_math_timing_and_unknown_meta(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            with open(os.path.join(rdir, "throughput_jobs.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "concurrency", "runtime", "rep", "job_idx", "status", "exit_code", "start_ns", "end_ns", "elapsed_ms", "reason"])
                w.writerow([1, 2, "silo", 1, 0, "ok", 0, 1000000, 101000000, 108.84, ""])  # >0.05ms drift
                w.writerow([1, 2, "silo", 1, 1, "ok", 0, 1000000, 121000000, 120.0, ""])
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["verdicts"]["throughput"], "FAIL")
            self.assertEqual(val["verdicts"]["latency"], "PASS")

        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            with open(os.path.join(rdir, "throughput.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "concurrency", "runtime", "rep", "attempts", "successes", "failures", "timeouts", "elapsed_ms", "jobs_per_sec"])
                w.writerow([1, 2, "silo", 1, 2, 2, 0, 0, 200.0, 99.0])  # wrong jobs_per_sec
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["verdicts"]["throughput"], "FAIL")

        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            mp = os.path.join(rdir, "metadata.json")
            with open(mp) as f:
                meta = json.load(f)
            meta["compiler"] = "unknown"
            with open(mp, "w") as f:
                json.dump(meta, f)
            val = bl.write_report_from_run_dir(rdir)
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["mandatory_metadata_fields"], "FAIL")

    def test_validator_rejects_truncated_csv(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            open(os.path.join(rdir, "memory.csv"), "w").close()
            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["verdicts"]["memory"], "FAIL")
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["mandatory_evidence_files"], "FAIL")

    def test_offline_regen_and_cleanup_failure_validation(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            self._write_valid_run_dir(rdir)
            with open(os.path.join(rdir, "attempts.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "order", "phase_group", "workload", "is_principal", "attempt", "status", "exit_code", "total_ms", "reason", "diag"])
                w.writerow([1, 1, "cached_cli", "silo_alpine_echo", "true", 1, "ok", 0, 100.0, "", ""])
                w.writerow([1, 2, "cached_cli", "silo_alpine_echo", "true", 2, "timeout", -1, 5000.0, "timeout", ""])
            with open(os.path.join(rdir, "memory.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "concurrency", "runtime", "rep", "verified_overlap", "tree_rss_mib", "tree_pss_mib", "cgroup_sum_kib", "memavail_drop_mib", "note"])
                w.writerow([1, 2, "silo", 1, "false", "null", "null", "null", "null", "live_before=1!=expected=2"])
            with open(os.path.join(rdir, "leftovers.json"), "w") as f:
                json.dump({"before_recovery": {}, "after_recovery": {"external_containers": ["podman:abc123"], "cleanup_errors": ["rm failed"]}}, f)

            val = bl.write_report_from_run_dir(rdir)
            self.assertEqual(val["overall"], "FAIL")
            self.assertEqual(val["verdicts"]["memory"], "FAIL")
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["memory_overlap_integrity"], "FAIL")
            self.assertEqual(by_name["zero_leftovers_after_recovery"], "FAIL")
            self.assertEqual(bd.main(["regen", rdir, "--strict"]), 1)

            with open(os.path.join(rdir, "summary.csv")) as f:
                rows = list(csv.DictReader(f))
            agg = [r for r in rows if r["scope"] == "aggregate"][0]
            self.assertEqual(agg["valid_ok"], "1")
            self.assertEqual(agg["timeouts"], "1")
            self.assertEqual(agg["p99_ms"], "null")
            self.assertEqual(agg["p50_ms"], "100.0")  # timeout excluded from latency stats


if __name__ == "__main__":
    unittest.main()
