#!/usr/bin/env bash
set -euo pipefail

# Silo vs. KVM/QEMU Bare-Metal Benchmark Entrypoint (publication-grade strict driver)
#
# Modes:
#   bash scripts/bench_kvm.sh --publication-m05 [--out-dir DIR] [--cache-dir DIR] [--resume] [--check-only]
#   bash scripts/bench_kvm.sh --regen <run_dir> [--strict]
#   bash scripts/bench_kvm.sh [bench_driver.py kvm flags...]
#
# Historical reports under docs/benchmarks/{latest,headless,kvm}.{md,csv} are preserved.

export PYTHONDONTWRITEBYTECODE=1
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ "${1:-}" = "--regen" ] && [ $# -ge 2 ]; then
  shift
  exec python3 "$SCRIPT_DIR/bench_driver.py" regen "$@"
fi

if [ "${1:-}" != "--publication-m05" ]; then
  exec python3 "$SCRIPT_DIR/bench_driver.py" kvm "$@"
fi

shift
OUT_DIR="$REPO_ROOT/docs/benchmarks/m05-publication-kvm"
CACHE_DIR="$HOME/.cache/silo-kvm-bench"
RESUME=0
CHECK_ONLY=0

while [ $# -gt 0 ]; do
  case "$1" in
    --out-dir) OUT_DIR="$2"; shift 2 ;;
    --cache-dir) CACHE_DIR="$2"; shift 2 ;;
    --resume) RESUME=1; shift ;;
    --check-only) CHECK_ONLY=1; shift ;;
    -h|--help)
      echo "Usage: bash scripts/bench_kvm.sh --publication-m05 [--out-dir DIR] [--cache-dir DIR] [--resume] [--check-only]"
      exit 0
      ;;
    *) echo "[M05 ERROR] Unknown option: $1" >&2; exit 2 ;;
  esac
done

TMP_LOG="$(mktemp /tmp/silo-m05-pre-XXXXXX.log)"
LOG_FILE=""
STATE_FILE="$OUT_DIR/m05_state.json"
MANIFEST_FILE="$OUT_DIR/artifact_manifest.json"
ACTIVE_CFG=""
CHILD_PID=""

ts() { date -u +"%Y-%m-%dT%H:%M:%SZ"; }
log() {
  local line="[$(ts)] $*"
  echo "$line"
  if [ -n "$LOG_FILE" ]; then
    echo "$line" >> "$LOG_FILE"
  else
    echo "$line" >> "$TMP_LOG"
  fi
}

cleanup_tmp() {
  rm -f "$TMP_LOG"
}

update_state() {
  local cfg_id="$1" status="$2" rc="$3" run_dir="$4" note="$5"
  python3 - "$STATE_FILE" "$cfg_id" "$status" "$rc" "$run_dir" "$note" "${SILO_SHA:-}" "${HEAD_REV:-}" <<'PYEOF'
import datetime, json, os, sys
sf, cid, status, rc, rdir, note, sha, rev = sys.argv[1:9]
data = {}
if os.path.isfile(sf):
    with open(sf, "r") as f:
        data = json.load(f)
data.setdefault("schema", "m05-state-v1")
data.setdefault("primary_stability_candidate", "config-c-128m")
if sha:
    data["binary_sha256"] = sha
if rev:
    data["git_revision"] = rev
cfgs = data.setdefault("configs", {})
entry = cfgs.get(cid, {})
now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
if status == "running":
    entry["started_utc"] = now
elif status in ("completed", "interrupted", "error"):
    entry["finished_utc"] = now
entry["status"] = status
entry["exit_code"] = int(rc) if rc != "" else None
if rdir:
    entry["run_dir"] = rdir
if note:
    entry["note"] = note
cfgs[cid] = entry
os.makedirs(os.path.dirname(os.path.abspath(sf)), exist_ok=True)
tmp = sf + ".tmp"
with open(tmp, "w") as f:
    json.dump(data, f, indent=2)
os.replace(tmp, sf)
PYEOF
}

get_cfg_status() {
  local cfg_id="$1"
  python3 - "$STATE_FILE" "$cfg_id" <<'PYEOF'
import json, os, sys
sf, cid = sys.argv[1:3]
if not os.path.isfile(sf):
    print("pending"); sys.exit(0)
with open(sf, "r") as f:
    d = json.load(f)
print(((d.get("configs") or {}).get(cid) or {}).get("status", "pending"))
PYEOF
}

on_interrupt() {
  local sig="$1" code="$2"
  log "[M05] Caught $sig — performing safe interruption shutdown..."
  if [ -n "$CHILD_PID" ] && kill -0 "$CHILD_PID" 2>/dev/null; then
    kill -TERM "$CHILD_PID" 2>/dev/null || true
    wait "$CHILD_PID" 2>/dev/null || true
  fi
  if [ -n "$ACTIVE_CFG" ]; then
    update_state "$ACTIVE_CFG" "interrupted" "$code" "" "caught $sig"
  fi
  log "[M05] State preserved in $STATE_FILE. Resume with: bash scripts/bench_kvm.sh --publication-m05 --resume"
  cleanup_tmp
  exit "$code"
}
trap 'on_interrupt SIGINT 130' INT
trap 'on_interrupt SIGTERM 143' TERM
trap cleanup_tmp EXIT

cd "$REPO_ROOT"
log "=== Silo M05 KVM RAM Sensitivity Publication Suite ==="
log "Repo: $REPO_ROOT | Out: $OUT_DIR | Cache: $CACHE_DIR | Resume: $RESUME"

# 1. Prerequisite checks
log "[1/6] Checking remote host prerequisites..."
MISSING_TOOLS=()
for tool in git go python3 qemu-system-x86_64 cpio gzip find sha256sum file awk df; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    MISSING_TOOLS+=("$tool")
  fi
done
if [ ${#MISSING_TOOLS[@]} -gt 0 ]; then
  log "[ERROR] Missing required tools: ${MISSING_TOOLS[*]}"
  exit 1
fi

if [ ! -e /dev/kvm ] || [ ! -r /dev/kvm ] || [ ! -w /dev/kvm ]; then
  log "[ERROR] /dev/kvm is missing or not read/writable by $(id -un)."
  exit 1
fi

if ! qemu-system-x86_64 -machine q35,help >/dev/null 2>&1; then
  log "[ERROR] QEMU does not support q35 machine."
  exit 1
fi
HAS_MICROVM=0
if qemu-system-x86_64 -machine microvm,help >/dev/null 2>&1; then
  HAS_MICROVM=1
fi
log "  QEMU: $(qemu-system-x86_64 --version | head -n1) (microvm=$HAS_MICROVM)"

MEM_AVAIL_MIB="$(awk '/^MemAvailable:/ {print int($2/1024)}' /proc/meminfo)"
log "  MemAvailable: ${MEM_AVAIL_MIB} MiB"
if [ "$MEM_AVAIL_MIB" -lt 1536 ]; then
  log "[ERROR] Insufficient MemAvailable (${MEM_AVAIL_MIB} MiB < 1536 MiB required for 10x128 MiB concurrent VMs)."
  exit 1
elif [ "$MEM_AVAIL_MIB" -lt 2048 ]; then
  log "  [WARN] MemAvailable is tight (${MEM_AVAIL_MIB} MiB < 2048 MiB recommended)."
fi

mkdir -p "$CACHE_DIR"
REPO_FREE_MIB="$(df -Pm "$REPO_ROOT" | awk 'NR==2 {print $4}')"
CACHE_FREE_MIB="$(df -Pm "$CACHE_DIR" | awk 'NR==2 {print $4}')"
log "  Disk free: repo=${REPO_FREE_MIB} MiB, cache=${CACHE_FREE_MIB} MiB"
if [ "$REPO_FREE_MIB" -lt 500 ] || [ "$CACHE_FREE_MIB" -lt 500 ]; then
  log "[ERROR] Insufficient disk space (need >= 500 MiB on repo and cache filesystems)."
  exit 1
fi

if [ ! -f /sys/fs/cgroup/cgroup.controllers ]; then
  log "[ERROR] cgroup v2 (/sys/fs/cgroup/cgroup.controllers) not detected."
  exit 1
fi
CG_CONTROLLERS="$(cat /sys/fs/cgroup/cgroup.controllers)"
log "  cgroup v2 controllers: $CG_CONTROLLERS"
MY_CG_REL="$(awk -F:: '/^0::/ {print $2}' /proc/self/cgroup | head -n1)"
if [ -n "$MY_CG_REL" ] && [ -f "/sys/fs/cgroup${MY_CG_REL}/cgroup.controllers" ]; then
  USER_CG_CTRL="$(cat "/sys/fs/cgroup${MY_CG_REL}/cgroup.controllers")"
  log "  user cgroup (${MY_CG_REL}) controllers: ${USER_CG_CTRL:-<none>}"
fi

ALPINE_ROOTFS="$HOME/.silo/images/alpine/rootfs"
if [ ! -f "$ALPINE_ROOTFS/bin/busybox" ]; then
  log "[ERROR] Cached Silo Alpine rootfs not found at $ALPINE_ROOTFS."
  exit 1
fi

# 2. Clean Git-state verification (ignores untracked generated outputs)
log "[2/6] Verifying clean tracked Git state..."
DIRTY="$(git status --porcelain --untracked-files=no)"
if [ -n "$DIRTY" ]; then
  log "[ERROR] Dirty tracked working tree:"
  log "$DIRTY"
  exit 1
fi
HEAD_REV="$(git rev-parse HEAD)"
log "  Clean HEAD: $HEAD_REV"

if [ "$CHECK_ONLY" -eq 1 ]; then
  log "[CHECK-ONLY] All prerequisites and clean Git state passed."
  exit 0
fi

# 3. Reproducible Silo build BEFORE writing any outputs into the repo
log "[3/6] Building/verifying reproducible static Silo binary..."
rm -rf "$REPO_ROOT/scripts/__pycache__" "$REPO_ROOT/tests/__pycache__"
REUSE_BIN=0
if [ "$RESUME" -eq 1 ] && [ -x "$REPO_ROOT/silo" ]; then
  BIN_REV="$(go version -m "$REPO_ROOT/silo" | awk '/vcs\.revision=/ {sub(/.*=/,""); print}')"
  BIN_MOD="$(go version -m "$REPO_ROOT/silo" | awk '/vcs\.modified=/ {sub(/.*=/,""); print}')"
  if [ "$BIN_REV" = "$HEAD_REV" ] && [ "$BIN_MOD" = "false" ]; then
    REUSE_BIN=1
    log "  Reusing verified ./silo matching clean HEAD $HEAD_REV"
  fi
fi

if [ "$REUSE_BIN" -eq 0 ]; then
  CGO_ENABLED=0 go build -ldflags="-s -w" -o "$REPO_ROOT/silo" ./silo-core
fi

BIN_REV="$(go version -m "$REPO_ROOT/silo" | awk '/vcs\.revision=/ {sub(/.*=/,""); print}')"
BIN_MOD="$(go version -m "$REPO_ROOT/silo" | awk '/vcs\.modified=/ {sub(/.*=/,""); print}')"
SILO_SHA="$(sha256sum "$REPO_ROOT/silo" | awk '{print $1}')"
if [ "$BIN_REV" != "$HEAD_REV" ] || [ "$BIN_MOD" != "false" ]; then
  log "[ERROR] Binary build provenance invalid (vcs.revision=$BIN_REV, vcs.modified=$BIN_MOD, HEAD=$HEAD_REV)."
  exit 1
fi
log "  silo SHA-256: $SILO_SHA (vcs.modified=false)"

# Now that ./silo is built cleanly, open persistent log under OUT_DIR
mkdir -p "$OUT_DIR"
LOG_FILE="$OUT_DIR/m05-$(date -u +%Y%m%dT%H%M%SZ).log"
cat "$TMP_LOG" >> "$LOG_FILE"
log "  Persistent log: $LOG_FILE"

# Check SHA matches state file on resume
if [ "$RESUME" -eq 1 ] && [ -f "$STATE_FILE" ]; then
  PREV_SHA="$(python3 -c "import json; print(json.load(open('$STATE_FILE')).get('binary_sha256',''))")"
  if [ -n "$PREV_SHA" ] && [ "$PREV_SHA" != "$SILO_SHA" ]; then
    log "[ERROR] Resume binary SHA-256 ($SILO_SHA) differs from prior state ($PREV_SHA)."
    exit 1
  fi
fi

# 4. Shared guest artifact preparation (built ONCE and hash-verified across A, B, C)
log "[4/6] Preparing/verifying shared guest kernel & initramfs artifacts..."
if [ "$RESUME" -eq 1 ] && [ -f "$MANIFEST_FILE" ]; then
  log "  Verifying existing artifact manifest: $MANIFEST_FILE"
else
  python3 "$SCRIPT_DIR/bench_driver.py" prepare-kvm-artifacts \
    --cache-dir "$CACHE_DIR" \
    --manifest "$MANIFEST_FILE" >> "$LOG_FILE" 2>&1
fi

read -r KERNEL_SHA INITRD_FAST_SHA INITRD_BARRIER_SHA BB_SHA < <(
  python3 - "$MANIFEST_FILE" <<'PYEOF'
import hashlib, json, os, sys
m = json.load(open(sys.argv[1]))
def sha(p):
    h = hashlib.sha256()
    with open(p, "rb") as f:
        for ch in iter(lambda: f.read(1 << 20), b""):
            h.update(ch)
    return h.hexdigest()
for pkey, skey in (
    ("kernel_path", "kernel_sha256"),
    ("initrd_fast_path", "initrd_fast_sha256"),
    ("initrd_barrier_path", "initrd_barrier_sha256"),
):
    if not os.path.isfile(m[pkey]) or sha(m[pkey]) != m[skey]:
        raise SystemExit(f"artifact mismatch for {pkey}")
print(m["kernel_sha256"], m["initrd_fast_sha256"], m["initrd_barrier_sha256"], m["busybox_sha256"])
PYEOF
)
log "  kernel_sha256:         $KERNEL_SHA"
log "  initrd_fast_sha256:    $INITRD_FAST_SHA"
log "  initrd_barrier_sha256: $INITRD_BARRIER_SHA"
log "  busybox_sha256:        $BB_SHA"

# 5. Execute Configurations A, B, C (64 / 96 / 128 MiB guest RAM; Silo fixed at 64 MiB)
log "[5/6] Running M05 memory sensitivity configurations (A=64M, B=96M, C=128M primary)..."
CONFIGS=(
  "config-a-64m:64:0"
  "config-b-96m:96:0"
  "config-c-128m:128:1"
)

ANY_FAIL=0
for spec in "${CONFIGS[@]}"; do
  IFS=: read -r CFG_ID GUEST_MIB IS_PRIMARY <<< "$spec"
  CFG_DIR="$OUT_DIR/$CFG_ID"
  CUR_STATUS="$(get_cfg_status "$CFG_ID")"
  if [ "$RESUME" -eq 1 ] && [ "$CUR_STATUS" = "completed" ]; then
    log "  [SKIP] $CFG_ID already completed (preserving existing run dir and verdict)."
    continue
  fi

  ACTIVE_CFG="$CFG_ID"
  mkdir -p "$CFG_DIR"
  PRIMARY_ARGS=()
  if [ "$IS_PRIMARY" -eq 1 ]; then
    PRIMARY_ARGS=(--primary-candidate)
    log "  [START] $CFG_ID (Silo=64 MiB, QEMU=${GUEST_MIB} MiB — PRIMARY STABILITY CANDIDATE)"
  else
    log "  [START] $CFG_ID (Silo=64 MiB, QEMU=${GUEST_MIB} MiB)"
  fi
  update_state "$CFG_ID" "running" "" "" "guest_mem_mib=${GUEST_MIB}"

  set +e
  python3 "$SCRIPT_DIR/bench_driver.py" kvm \
    --bin "$REPO_ROOT/silo" \
    --out-dir "$CFG_DIR" \
    --cache-dir "$CACHE_DIR" \
    --expected-sha256 "$SILO_SHA" \
    --mem-mib 64 \
    --guest-mem-mib "$GUEST_MIB" \
    --config-id "$CFG_ID" \
    "${PRIMARY_ARGS[@]}" \
    --skip-build-artifacts \
    --expected-kernel-sha256 "$KERNEL_SHA" \
    --expected-initrd-fast-sha256 "$INITRD_FAST_SHA" \
    --expected-initrd-barrier-sha256 "$INITRD_BARRIER_SHA" \
    --expected-busybox-sha256 "$BB_SHA" \
    --sessions 3 \
    --warmup 5 \
    --runs 100 \
    --mem-reps 10 \
    --throughput-reps 10 \
    --concurrency 1,5,10 \
    --seed-base 20261219 \
    --pids 50 \
    --cpus 1.0 \
    >> "$LOG_FILE" 2>&1 &
  CHILD_PID=$!
  wait "$CHILD_PID"
  CFG_RC=$?
  CHILD_PID=""
  set -e

  LATEST_RUN="$(ls -1d "$CFG_DIR"/runs/* 2>/dev/null | sort | tail -n1 || true)"
  if [ "$CFG_RC" -eq 0 ]; then
    update_state "$CFG_ID" "completed" "$CFG_RC" "$LATEST_RUN" "PASS"
    log "  [DONE] $CFG_ID finished (rc=0, PASS) -> $LATEST_RUN"
  else
    ANY_FAIL=1
    update_state "$CFG_ID" "completed" "$CFG_RC" "$LATEST_RUN" "FAIL (preserved)"
    log "  [DONE] $CFG_ID finished with failed verdict (rc=$CFG_RC, preserved) -> $LATEST_RUN"
  fi
  ACTIVE_CFG=""
done

# 6. Consolidated comparison report
log "[6/6] Generating consolidated M05 RAM sensitivity report..."
python3 "$SCRIPT_DIR/bench_driver.py" m05-report "$OUT_DIR" >> "$LOG_FILE" 2>&1

log "=== M05 Suite Complete ==="
log "Consolidated report: $OUT_DIR/consolidated_report.md"
log "Consolidated JSON:   $OUT_DIR/consolidated_summary.json"
log "State file:          $STATE_FILE"
log "Log file:            $LOG_FILE"
if [ "$ANY_FAIL" -ne 0 ]; then
  log "[NOTICE] One or more configurations recorded a FAIL verdict (preserved honestly; inspect consolidated_report.md)."
fi
exit 0
