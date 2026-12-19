#!/usr/bin/env bash
set -euo pipefail

# Silo Headless API Benchmark Entrypoint (publication-grade strict driver)
# All validation, timing, strict Podman stream demuxing, memory accounting, and offline regen
# live in scripts/benchlib.py and scripts/bench_driver.py.
# Historical reports under docs/benchmarks/{latest,headless,kvm}.{md,csv} are preserved.

export PYTHONDONTWRITEBYTECODE=1
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ "${1:-}" = "--regen" ] && [ $# -eq 2 ]; then
  exec python3 "$SCRIPT_DIR/bench_driver.py" regen "$2"
fi
exec python3 "$SCRIPT_DIR/bench_driver.py" api "$@"
