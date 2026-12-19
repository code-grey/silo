#!/usr/bin/env python3
"""Regression tests for Silo's strict benchmark library and driver."""

from __future__ import annotations

import argparse
import csv
import json
import os
import struct
import sys
import tempfile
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
        self.assertEqual(argv[idx + 1], "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init")

    def test_offline_regen_and_cleanup_failure_validation(self) -> None:
        with tempfile.TemporaryDirectory() as rdir:
            meta = {
                "suite": "cli",
                "timestamp_utc": "2026-12-19T00:00:00Z",
                "harness_git_revision": "abc",
                "harness_dirty": False,
                "embedded_git_revision": "abc",
                "embedded_vcs_modified": False,
                "binary_sha256": "deadbeef",
                "binary_size_bytes": 100,
                "binary_link_type": "static",
                "compiler": "go1.27.4",
                "build_flags": [],
                "kernel": "6.8.0",
                "arch": "x86_64",
                "cpu_model": "Test",
                "cpu_count": 4,
                "mem_total_gib": 8.0,
                "strict": True,
                "sessions": 1,
                "seeds": [1],
                "warmup": 1,
                "runs_per_session": 2,
                "limits": {"memory_mib": 64, "memory_bytes": 67108864, "pids": 50, "cpus": 1.0, "cpu_max": "100000 100000", "network": "isolated"},
                "hash_check": {"ok": True, "detail": "ok"},
                "alpine_parity_check": {"ok": True, "detail": "ok"},
                "limit_checks": {"silo": {"memory_max": "67108864", "pids_max": "50", "cpu_max": "100000 100000", "netns_isolated": True, "ok": True}},
                "engines": {"silo": {"version": "v0.4.3", "alpine_release": "3.21.3", "cache_verified": True}},
                "summary_metrics": [["total_ms", "total_ms"]],
            }
            with open(os.path.join(rdir, "metadata.json"), "w") as f:
                json.dump(meta, f)
            with open(os.path.join(rdir, "warmups.csv"), "w", newline="") as f:
                w = csv.writer(f)
                w.writerow(["session", "workload", "warmup_idx", "status", "exit_code", "total_ms", "reason"])
                w.writerow([1, "silo_alpine_echo", 1, "ok", 0, 10.0, ""])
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
            by_name = {c["check"]: c["status"] for c in val["checks"]}
            self.assertEqual(by_name["memory_overlap_integrity"], "FAIL")
            self.assertEqual(by_name["zero_leftovers_after_recovery"], "FAIL")

            with open(os.path.join(rdir, "summary.csv")) as f:
                rows = list(csv.DictReader(f))
            agg = [r for r in rows if r["scope"] == "aggregate"][0]
            self.assertEqual(agg["valid_ok"], "1")
            self.assertEqual(agg["timeouts"], "1")
            self.assertEqual(agg["p99_ms"], "null")
            self.assertEqual(agg["p50_ms"], "100.0")  # timeout excluded from latency stats


if __name__ == "__main__":
    unittest.main()
