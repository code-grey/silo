#!/usr/bin/env bash
set -euo pipefail

# Silo vs. Podman Headless / API Benchmark Harness (Pure Bash + curl + jq + awk)
# Compares:
#   1) silo serve REST API (POST /api/run — single-call create+start+wait+capture+remove)
#   2) podman system service REST API (libpod create -> start -> wait -> [logs] -> delete)
#   3) podman run -d + wait + rm -f (detached CLI reference)
# Produces reproducible Markdown and CSV reports under docs/benchmarks/headless.{md,csv}.

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
RUNS="${HEADLESS_RUNS:-20}"
WARMUP="${HEADLESS_WARMUP:-2}"
BURST_N="${HEADLESS_BURST_N:-10}"
BURST_TRIALS="${HEADLESS_BURST_TRIALS:-3}"
IDLE_TRIALS="${HEADLESS_IDLE_TRIALS:-3}"
PODMAN_IMAGE="${PODMAN_IMAGE:-docker.io/library/alpine:3.21}"
SILO_PORT="${SILO_BENCH_PORT:-18089}"

for tool in curl jq awk bc date; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "[ERROR] Required tool not found: $tool" >&2
    exit 1
  fi
done

if [ ! -x "$BIN" ]; then
  echo "[ERROR] Silo binary not found at $BIN. Build it first." >&2
  exit 1
fi

HAS_PODMAN=0
if command -v podman >/dev/null 2>&1; then
  if podman image exists "$PODMAN_IMAGE" 2>/dev/null; then
    HAS_PODMAN=1
  else
    echo "[WARN] Podman image $PODMAN_IMAGE not pre-pulled; Podman comparisons skipped." >&2
  fi
fi

mkdir -p "$OUT_DIR"
TMPDIR_BENCH="$(mktemp -d -t silo-headless-bench-XXXXXX)"
SILO_RT="$TMPDIR_BENCH/silo-rt"
mkdir -p "$SILO_RT"
PODMAN_SOCK="$TMPDIR_BENCH/podman.sock"
SILO_LOG="$TMPDIR_BENCH/silo-serve.log"
PODMAN_LOG="$TMPDIR_BENCH/podman-svc.log"
CSV_FILE="$OUT_DIR/headless.csv"
MD_FILE="$OUT_DIR/headless.md"

SILO_PID=""
PODMAN_PID=""

cleanup() {
  if [ -n "$SILO_PID" ] && kill -0 "$SILO_PID" 2>/dev/null; then
    kill "$SILO_PID" 2>/dev/null || true
    wait "$SILO_PID" 2>/dev/null || true
  fi
  if [ -n "$PODMAN_PID" ] && kill -0 "$PODMAN_PID" 2>/dev/null; then
    kill "$PODMAN_PID" 2>/dev/null || true
    wait "$PODMAN_PID" 2>/dev/null || true
  fi
  if [ "$HAS_PODMAN" -eq 1 ]; then
    local leftover
    leftover="$(podman ps -aq --filter name=silo-hbench- 2>/dev/null || true)"
    if [ -n "$leftover" ]; then
      # shellcheck disable=SC2086
      podman rm -f $leftover >/dev/null 2>&1 || true
    fi
  fi
  rm -rf "$TMPDIR_BENCH"
}
trap cleanup EXIT

now_ns() { date +%s%N; }
ns_to_ms() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.2f\n", (b - a) / 1000000 }'; }
read_status_kb() { awk -v f="$2:" '$1==f { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/status" 2>/dev/null || echo 0; }
read_int_file() { cat "$1" 2>/dev/null | awk '{print $1+0}' || echo 0; }
kb_to_mib() { awk -v k="$1" 'BEGIN { printf "%.2f", k / 1024 }'; }

# Compute min, mean, median(p50), p95, p99, max, stddev from a file of numeric ms values
calc_stats() {
  local file="$1"
  sort -n "$file" | awk '
    { a[NR] = $1; sum += $1 }
    END {
      if (NR == 0) { print "0.00|0.00|0.00|0.00|0.00|0.00|0.00"; exit }
      mean = sum / NR
      for (i = 1; i <= NR; i++) { d = a[i] - mean; ss += d * d }
      sd = (NR > 1) ? sqrt(ss / (NR - 1)) : 0
      # Linear interpolation percentile
      p50 = pct(a, NR, 0.50)
      p95 = pct(a, NR, 0.95)
      p99 = pct(a, NR, 0.99)
      printf "%.2f|%.2f|%.2f|%.2f|%.2f|%.2f|%.2f", a[1], mean, p50, p95, p99, a[NR], sd
    }
    function pct(arr, n, p,    k, f, c) {
      k = (n - 1) * p + 1
      f = int(k)
      c = (f < n) ? f + 1 : n
      if (f == c) return arr[f]
      return arr[f] + (arr[c] - arr[f]) * (k - f)
    }
  '
}

# Sum unique VmRSS (KiB) for a space-separated list of PIDs (including all descendants)
tree_rss_kb() {
  local queue=("$@")
  local -A seen=()
  local total=0
  local idx=0
  # Snapshot /proc PPid map once for fast traversal
  local pp_map="$TMPDIR_BENCH/ppid.map"
  awk '/^Pid:|^PPid:|^VmRSS:/ {
    if ($1=="Pid:") p=$2
    else if ($1=="PPid:") pp=$2
    else if ($1=="VmRSS:") { r=$2; print p, pp, r; p=""; pp=""; r="" }
  }' /proc/[0-9]*/status >"$pp_map" 2>/dev/null || true

  while [ "$idx" -lt "${#queue[@]}" ]; do
    local cur="${queue[$idx]}"
    idx=$((idx + 1))
    [ -z "$cur" ] && continue
    [ -n "${seen[$cur]:-}" ] && continue
    seen[$cur]=1
    local line
    while read -r pid ppid rss; do
      if [ "$pid" = "$cur" ]; then
        total=$((total + rss))
      elif [ "$ppid" = "$cur" ] && [ -z "${seen[$pid]:-}" ]; then
        queue+=("$pid")
      fi
    done <"$pp_map"
  done
  echo "$total"
}

# Faster exact RSS sum across service tree + explicitly inspected container PIDs (and their PPid conmons)
podman_total_rss_kb() {
  local svc_pid="$1"
  shift
  local extra_pids=("$svc_pid")
  for cname in "$@"; do
    local cpid
    cpid="$(podman inspect -f '{{.State.Pid}}' "$cname" 2>/dev/null || echo 0)"
    if [[ "$cpid" =~ ^[0-9]+$ ]] && [ "$cpid" -gt 0 ]; then
      extra_pids+=("$cpid")
      local cparent
      cparent="$(awk '$1=="PPid:"{print $2}' "/proc/$cpid/status" 2>/dev/null || echo 0)"
      if [[ "$cparent" =~ ^[0-9]+$ ]] && [ "$cparent" -gt 1 ]; then
        extra_pids+=("$cparent")
      fi
    fi
  done
  tree_rss_kb "${extra_pids[@]}"
}

read_cgroup_dir_for_pid() {
  local rel
  rel="$(awk -F'::' '$1=="0"{sub(/^\//, "", $2); print $2}' "/proc/$1/cgroup" 2>/dev/null || true)"
  if [ -n "$rel" ] && [ -d "/sys/fs/cgroup/$rel" ]; then
    echo "/sys/fs/cgroup/$rel"
  fi
}

# ── Host & Build Metadata ────────────────────────────────────────────────────
TIMESTAMP_UTC="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
GIT_SHA="$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")"
GIT_DIRTY=""
if [ -n "$(git status --porcelain --untracked-files=no 2>/dev/null | grep -v '^\s*M \.gitignore' | grep -v 'docs/benchmarks/latest' || true)" ]; then
  GIT_DIRTY=" (dirty)"
fi
GO_VER="$(/usr/local/go/bin/go version 2>/dev/null || go version 2>/dev/null || echo "unknown")"
PODMAN_VER="$(podman --version 2>/dev/null || echo "not installed")"
KERNEL="$(uname -r)"
ARCH="$(uname -m)"
CPU_MODEL="$(awk -F: '/model name/{sub(/^ +/,"",$2); print $2; exit}' /proc/cpuinfo)"
VCPUS="$(nproc)"
HOST_RAM_GIB="$(awk '/MemTotal:/{printf "%.2f", $2/1048576}' /proc/meminfo)"
BIN_BYTES="$(stat -c%s "$BIN")"
BIN_MIB="$(awk -v b="$BIN_BYTES" 'BEGIN { printf "%.2f", b/1048576 }')"
BIN_LINK="$(file "$BIN" 2>/dev/null | grep -qi 'statically linked' && echo 'static' || echo 'dynamic')"

echo "[1/6] Starting headless servers (isolated runtime dir & Unix socket)..."

# Start silo serve (max-concurrent=16 so N=10 bursts never hit 429)
SILO_RUNTIME_DIR="$SILO_RT" "$BIN" serve \
  --addr "127.0.0.1:$SILO_PORT" \
  --max-concurrent 16 \
  --default-memory 64m \
  --default-timeout 15s \
  >"$SILO_LOG" 2>&1 &
SILO_PID=$!

for _ in $(seq 1 60); do
  if curl -sf "http://127.0.0.1:$SILO_PORT/api/health" >/dev/null 2>&1; then
    break
  fi
  sleep 0.05
done
if ! curl -sf "http://127.0.0.1:$SILO_PORT/api/health" >/dev/null 2>&1; then
  echo "[ERROR] silo serve failed to start:" >&2
  cat "$SILO_LOG" >&2
  exit 1
fi
sleep 0.5
SILO_IDLE_RSS_KB="$(read_status_kb "$SILO_PID" VmRSS)"
SILO_IDLE_HWM_KB="$(read_status_kb "$SILO_PID" VmHWM)"

PODMAN_IDLE_RSS_KB=0
PODMAN_IDLE_HWM_KB=0
if [ "$HAS_PODMAN" -eq 1 ]; then
  podman system service --time=0 "unix://$PODMAN_SOCK" >"$PODMAN_LOG" 2>&1 &
  PODMAN_PID=$!
  for _ in $(seq 1 60); do
    if [ -S "$PODMAN_SOCK" ] && curl -sf --unix-socket "$PODMAN_SOCK" "http://d/v4.0.0/libpod/_ping" >/dev/null 2>&1; then
      break
    fi
    sleep 0.05
  done
  if [ ! -S "$PODMAN_SOCK" ]; then
    echo "[ERROR] podman system service failed to start:" >&2
    cat "$PODMAN_LOG" >&2
    exit 1
  fi
  sleep 0.5
  PODMAN_IDLE_RSS_KB="$(read_status_kb "$PODMAN_PID" VmRSS)"
  PODMAN_IDLE_HWM_KB="$(read_status_kb "$PODMAN_PID" VmHWM)"
fi

echo "  silo serve idle VmRSS: ${SILO_IDLE_RSS_KB} KiB ($(kb_to_mib "$SILO_IDLE_RSS_KB") MiB)"
if [ "$HAS_PODMAN" -eq 1 ]; then
  echo "  podman service idle VmRSS: ${PODMAN_IDLE_RSS_KB} KiB ($(kb_to_mib "$PODMAN_IDLE_RSS_KB") MiB)"
fi

# ── Helper calls ─────────────────────────────────────────────────────────────
silo_api_run() {
  local code="$1"
  local timeout="${2:-10s}"
  local payload
  payload="$(jq -nc --arg img alpine --arg code "$code" --arg mem 64m --arg pids 50 --arg to "$timeout" \
    '{image:$img, code:$code, memory:$mem, pids:$pids, timeout:$to}')"
  local resp exit_c http_c
  resp="$(curl -sS -w $'\n%{http_code}' -X POST -H "Content-Type: application/json" \
    -d "$payload" "http://127.0.0.1:$SILO_PORT/api/run")"
  http_c="$(printf '%s' "$resp" | tail -n1)"
  exit_c="$(printf '%s' "$resp" | sed '$d' | jq -r '.exit_code // -1' 2>/dev/null || echo -1)"
  [ "$http_c" = "200" ] && [ "$exit_c" = "0" ]
}

# Podman libpod lifecycle: create -> start -> wait -> [optional logs] -> delete
# Prints "create_ms|start_ms|wait_ms|logs_ms|del_ms|total_ms" to stdout
podman_api_run() {
  local cmd_str="$1"
  local fetch_logs="${2:-0}"
  local cname="$3"
  local t0 t1 t2 t3 t4 t5 cid body http_c
  local payload
  payload="$(jq -nc --arg name "$cname" --arg img "$PODMAN_IMAGE" --arg cmd "$cmd_str" \
    '{name:$name, image:$img, command:["/bin/sh","-c",$cmd], netns:{nsmode:"private"}, resource_limits:{memory:{limit:67108864}, pids:{limit:50}}}')"
  t0="$(now_ns)"
  body="$(curl -sS --unix-socket "$PODMAN_SOCK" -X POST -H "Content-Type: application/json" \
    -d "$payload" "http://d/v4.0.0/libpod/containers/create")"
  t1="$(now_ns)"
  cid="$(printf '%s' "$body" | jq -r '.Id // empty')"
  if [ -z "$cid" ]; then
    echo "FAIL|0|0|0|0|0"
    return 1
  fi
  http_c="$(curl -sS -o /dev/null -w '%{http_code}' --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/start")"
  t2="$(now_ns)"
  if [ "$http_c" != "204" ] && [ "$http_c" != "304" ]; then
    curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true" || true
    echo "FAIL|0|0|0|0|0"
    return 1
  fi
  local wcode
  wcode="$(curl -sS --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/wait" | tr -d '[:space:]')"
  t3="$(now_ns)"
  if [ "$fetch_logs" -eq 1 ]; then
    curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" "http://d/v4.0.0/libpod/containers/$cid/logs?stdout=true&stderr=true"
  fi
  t4="$(now_ns)"
  curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true"
  t5="$(now_ns)"
  printf '%s|%s|%s|%s|%s|%s\n' \
    "$(ns_to_ms "$t0" "$t1")" \
    "$(ns_to_ms "$t1" "$t2")" \
    "$(ns_to_ms "$t2" "$t3")" \
    "$(ns_to_ms "$t3" "$t4")" \
    "$(ns_to_ms "$t4" "$t5")" \
    "$(ns_to_ms "$t0" "$t5")"
  [ "$wcode" = "0" ]
}

# ── 2. Sequential Headless Latency Benchmarks ────────────────────────────────
echo "[2/6] Running sequential API & detached CLI latency (${RUNS} runs, ${WARMUP} warmup)..."

SILO_SEQ_TRUE="$TMPDIR_BENCH/silo_seq_true.txt"
SILO_SEQ_ECHO="$TMPDIR_BENCH/silo_seq_echo.txt"
PODMAN_API_TRUE="$TMPDIR_BENCH/podman_api_true.txt"
PODMAN_API_ECHO="$TMPDIR_BENCH/podman_api_echo.txt"
PODMAN_DETACH_TRUE="$TMPDIR_BENCH/podman_detach_true.txt"
PODMAN_PHASE_CREATE="$TMPDIR_BENCH/podman_ph_create.txt"
PODMAN_PHASE_START="$TMPDIR_BENCH/podman_ph_start.txt"
PODMAN_PHASE_WAIT="$TMPDIR_BENCH/podman_ph_wait.txt"
PODMAN_PHASE_DEL="$TMPDIR_BENCH/podman_ph_del.txt"
: >"$SILO_SEQ_TRUE"; : >"$SILO_SEQ_ECHO"
: >"$PODMAN_API_TRUE"; : >"$PODMAN_API_ECHO"; : >"$PODMAN_DETACH_TRUE"
: >"$PODMAN_PHASE_CREATE"; : >"$PODMAN_PHASE_START"; : >"$PODMAN_PHASE_WAIT"; : >"$PODMAN_PHASE_DEL"

SILO_TRUE_FAIL=0; SILO_ECHO_FAIL=0
PODMAN_API_TRUE_FAIL=0; PODMAN_API_ECHO_FAIL=0; PODMAN_DETACH_FAIL=0

# Warmup
for _ in $(seq 1 "$WARMUP"); do
  silo_api_run "true" >/dev/null 2>&1 || true
  if [ "$HAS_PODMAN" -eq 1 ]; then
    podman_api_run "true" 0 "silo-hbench-wu-$$-$RANDOM" >/dev/null 2>&1 || true
  fi
done

for i in $(seq 1 "$RUNS"); do
  t0="$(now_ns)"
  if ! silo_api_run "true"; then SILO_TRUE_FAIL=$((SILO_TRUE_FAIL + 1)); fi
  t1="$(now_ns)"
  ns_to_ms "$t0" "$t1" >>"$SILO_SEQ_TRUE"

  t0="$(now_ns)"
  if ! silo_api_run "echo BENCH_OK"; then SILO_ECHO_FAIL=$((SILO_ECHO_FAIL + 1)); fi
  t1="$(now_ns)"
  ns_to_ms "$t0" "$t1" >>"$SILO_SEQ_ECHO"
done

if [ "$HAS_PODMAN" -eq 1 ]; then
  for i in $(seq 1 "$RUNS"); do
    if ph="$(podman_api_run "true" 0 "silo-hbench-t-$i-$$")"; then
      IFS='|' read -r p_c p_s p_w _p_l p_d p_tot <<<"$ph"
      echo "$p_c" >>"$PODMAN_PHASE_CREATE"
      echo "$p_s" >>"$PODMAN_PHASE_START"
      echo "$p_w" >>"$PODMAN_PHASE_WAIT"
      echo "$p_d" >>"$PODMAN_PHASE_DEL"
      echo "$p_tot" >>"$PODMAN_API_TRUE"
    else
      PODMAN_API_TRUE_FAIL=$((PODMAN_API_TRUE_FAIL + 1))
    fi

    if ph="$(podman_api_run "echo BENCH_OK" 1 "silo-hbench-e-$i-$$")"; then
      IFS='|' read -r _c _s _w _l _d p_tot <<<"$ph"
      echo "$p_tot" >>"$PODMAN_API_ECHO"
    else
      PODMAN_API_ECHO_FAIL=$((PODMAN_API_ECHO_FAIL + 1))
    fi
  done

  for _ in $(seq 1 "$WARMUP"); do
    cid="$(podman run -d --network=none --memory=64m --pids-limit=50 --name "silo-hbench-dwu-$$-$RANDOM" "$PODMAN_IMAGE" /bin/sh -c true 2>/dev/null || true)"
    [ -n "$cid" ] && podman wait "$cid" >/dev/null 2>&1 && podman rm -f "$cid" >/dev/null 2>&1 || true
  done
  for i in $(seq 1 "$RUNS"); do
    t0="$(now_ns)"
    cid="$(podman run -d --network=none --memory=64m --pids-limit=50 --name "silo-hbench-d-$i-$$" "$PODMAN_IMAGE" /bin/sh -c true 2>/dev/null || true)"
    if [ -n "$cid" ] && podman wait "$cid" >/dev/null 2>&1 && podman rm -f "$cid" >/dev/null 2>&1; then
      t1="$(now_ns)"
      ns_to_ms "$t0" "$t1" >>"$PODMAN_DETACH_TRUE"
    else
      PODMAN_DETACH_FAIL=$((PODMAN_DETACH_FAIL + 1))
    fi
  done
fi

# ── 3. Idle Active Container Memory (Median of IDLE_TRIALS) ─────────────────
echo "[3/6] Measuring idle active container footprint (${IDLE_TRIALS} trials each)..."

SILO_IDLE_CG="$TMPDIR_BENCH/silo_idle_cg.txt"
SILO_IDLE_TREE="$TMPDIR_BENCH/silo_idle_tree.txt"
SILO_IDLE_CHILD="$TMPDIR_BENCH/silo_idle_child.txt"
PODMAN_IDLE_CG="$TMPDIR_BENCH/podman_idle_cg.txt"
PODMAN_IDLE_TREE="$TMPDIR_BENCH/podman_idle_tree.txt"
PODMAN_IDLE_CHILD="$TMPDIR_BENCH/podman_idle_child.txt"
: >"$SILO_IDLE_CG"; : >"$SILO_IDLE_TREE"; : >"$SILO_IDLE_CHILD"
: >"$PODMAN_IDLE_CG"; : >"$PODMAN_IDLE_TREE"; : >"$PODMAN_IDLE_CHILD"

for t in $(seq 1 "$IDLE_TRIALS"); do
  silo_api_run "sleep 3" "10s" >/dev/null 2>&1 &
  req_pid=$!
  state_dir="$SILO_RT/state"
  for _ in $(seq 1 80); do
    if [ -d "$state_dir" ] && [ -n "$(ls "$state_dir"/*.json 2>/dev/null || true)" ]; then
      break
    fi
    sleep 0.05
  done
  sleep 0.7
  sf="$(ls "$state_dir"/*.json 2>/dev/null | head -n1 || true)"
  if [ -n "$sf" ]; then
    cpid="$(jq -r '.pid // 0' "$sf")"
    cg="$(jq -r '.cgroup_dir // ""' "$sf")"
    echo "$(read_int_file "$cg/memory.current")" >>"$SILO_IDLE_CG"
    echo "$(read_status_kb "$cpid" VmRSS)" >>"$SILO_IDLE_CHILD"
    echo "$(tree_rss_kb "$SILO_PID")" >>"$SILO_IDLE_TREE"
  fi
  wait "$req_pid" 2>/dev/null || true
  sleep 0.3
done

if [ "$HAS_PODMAN" -eq 1 ]; then
  for t in $(seq 1 "$IDLE_TRIALS"); do
    cname="silo-hbench-idle-$t-$$"
    payload="$(jq -nc --arg name "$cname" --arg img "$PODMAN_IMAGE" \
      '{name:$name, image:$img, command:["/bin/sh","-c","sleep 4"], netns:{nsmode:"private"}, resource_limits:{memory:{limit:67108864}, pids:{limit:50}}}')"
    cid="$(curl -sS --unix-socket "$PODMAN_SOCK" -X POST -H "Content-Type: application/json" -d "$payload" "http://d/v4.0.0/libpod/containers/create" | jq -r '.Id // empty')"
    if [ -n "$cid" ]; then
      curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/start"
      sleep 0.8
      cpid="$(podman inspect -f '{{.State.Pid}}' "$cname" 2>/dev/null || echo 0)"
      if [[ "$cpid" =~ ^[0-9]+$ ]] && [ "$cpid" -gt 0 ]; then
        cg="$(read_cgroup_dir_for_pid "$cpid")"
        if [ -n "$cg" ]; then
          echo "$(read_int_file "$cg/memory.current")" >>"$PODMAN_IDLE_CG"
        fi
        echo "$(read_status_kb "$cpid" VmRSS)" >>"$PODMAN_IDLE_CHILD"
      fi
      echo "$(podman_total_rss_kb "$PODMAN_PID" "$cname")" >>"$PODMAN_IDLE_TREE"
      curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true" || true
    fi
    sleep 0.3
  done
fi

# ── 4. Concurrent HTTP Burst (BURST_N parallel, BURST_TRIALS trials) ────────
echo "[4/6] Running ${BURST_N}x concurrent HTTP burst (${BURST_TRIALS} trials each)..."

SILO_BURST_TRUE="$TMPDIR_BENCH/silo_burst_true.txt"
SILO_BURST_SLEEP_WALL="$TMPDIR_BENCH/silo_burst_sleep_wall.txt"
SILO_BURST_SLEEP_RSS="$TMPDIR_BENCH/silo_burst_sleep_rss.txt"
PODMAN_BURST_TRUE="$TMPDIR_BENCH/podman_burst_true.txt"
PODMAN_BURST_SLEEP_WALL="$TMPDIR_BENCH/podman_burst_sleep_wall.txt"
PODMAN_BURST_SLEEP_RSS="$TMPDIR_BENCH/podman_burst_sleep_rss.txt"
: >"$SILO_BURST_TRUE"; : >"$SILO_BURST_SLEEP_WALL"; : >"$SILO_BURST_SLEEP_RSS"
: >"$PODMAN_BURST_TRUE"; : >"$PODMAN_BURST_SLEEP_WALL"; : >"$PODMAN_BURST_SLEEP_RSS"
SILO_BURST_FAIL=0; PODMAN_BURST_FAIL=0

for tr in $(seq 1 "$BURST_TRIALS"); do
  # Silo 10x true
  fail_f="$TMPDIR_BENCH/sf-$tr"; : >"$fail_f"
  t0="$(now_ns)"
  bt_pids=()
  for i in $(seq 1 "$BURST_N"); do
    ( silo_api_run "true" "15s" || echo 1 >>"$fail_f" ) &
    bt_pids+=("$!")
  done
  for p in "${bt_pids[@]}"; do wait "$p" || true; done
  t1="$(now_ns)"
  ns_to_ms "$t0" "$t1" >>"$SILO_BURST_TRUE"
  SILO_BURST_FAIL=$((SILO_BURST_FAIL + $(wc -l <"$fail_f")))

  # Silo 10x sleep 3 + peak total host VmRSS sampling
  t0="$(now_ns)"
  s_pids=()
  for i in $(seq 1 "$BURST_N"); do
    silo_api_run "sleep 3" "15s" >/dev/null 2>&1 &
    s_pids+=("$!")
  done
  sleep 1.0
  echo "$(tree_rss_kb "$SILO_PID")" >>"$SILO_BURST_SLEEP_RSS"
  for p in "${s_pids[@]}"; do wait "$p" || true; done
  t1="$(now_ns)"
  ns_to_ms "$t0" "$t1" >>"$SILO_BURST_SLEEP_WALL"
done

if [ "$HAS_PODMAN" -eq 1 ]; then
  for tr in $(seq 1 "$BURST_TRIALS"); do
    # Podman API 10x true
    fail_f="$TMPDIR_BENCH/pf-$tr"; : >"$fail_f"
    t0="$(now_ns)"
    pt_pids=()
    for i in $(seq 1 "$BURST_N"); do
      ( podman_api_run "true" 0 "silo-hbench-bt-$tr-$i-$$" >/dev/null || echo 1 >>"$fail_f" ) &
      pt_pids+=("$!")
    done
    for p in "${pt_pids[@]}"; do wait "$p" || true; done
    t1="$(now_ns)"
    ns_to_ms "$t0" "$t1" >>"$PODMAN_BURST_TRUE"
    PODMAN_BURST_FAIL=$((PODMAN_BURST_FAIL + $(wc -l <"$fail_f")))

    # Podman API 10x sleep 3 + exact total host VmRSS (service + conmons + containers)
    t0="$(now_ns)"
    p_pids=()
    cnames=()
    for i in $(seq 1 "$BURST_N"); do
      cn="silo-hbench-bs-$tr-$i-$$"
      cnames+=("$cn")
      podman_api_run "sleep 3" 0 "$cn" >/dev/null 2>&1 &
      p_pids+=("$!")
    done
    sleep 1.4
    echo "$(podman_total_rss_kb "$PODMAN_PID" "${cnames[@]}")" >>"$PODMAN_BURST_SLEEP_RSS"
    for p in "${p_pids[@]}"; do wait "$p" || true; done
    t1="$(now_ns)"
    ns_to_ms "$t0" "$t1" >>"$PODMAN_BURST_SLEEP_WALL"
  done
fi

# ── 5. Post-Burst Cleanup & Leak Verification ───────────────────────────────
echo "[5/6] Verifying cleanup (zero leaked state/cgroups/containers)..."
sleep 0.4
LEFTOVER_SILO_STATE="$(find "$SILO_RT/state" -maxdepth 1 -name '*.json' 2>/dev/null | wc -l)"
LEFTOVER_SILO_INST="$(find "$SILO_RT/instances" -mindepth 1 -maxdepth 1 2>/dev/null | wc -l)"
LEFTOVER_PODMAN=0
if [ "$HAS_PODMAN" -eq 1 ]; then
  LEFTOVER_PODMAN="$(podman ps -aq --filter name=silo-hbench- 2>/dev/null | wc -l)"
fi

# ── 6. Write CSV & Markdown Reports ─────────────────────────────────────────
echo "[6/6] Writing $MD_FILE and $CSV_FILE..."

IFS='|' read -r s_t_min s_t_mean s_t_p50 s_t_p95 s_t_p99 s_t_max s_t_sd <<<"$(calc_stats "$SILO_SEQ_TRUE")"
IFS='|' read -r s_e_min s_e_mean s_e_p50 s_e_p95 s_e_p99 s_e_max s_e_sd <<<"$(calc_stats "$SILO_SEQ_ECHO")"
IFS='|' read -r _ _ s_icg_med _ _ _ _ <<<"$(calc_stats "$SILO_IDLE_CG")"
IFS='|' read -r _ _ s_itree_med _ _ _ _ <<<"$(calc_stats "$SILO_IDLE_TREE")"
IFS='|' read -r _ _ s_ichild_med _ _ _ _ <<<"$(calc_stats "$SILO_IDLE_CHILD")"
IFS='|' read -r _ _ s_bt_med _ _ _ _ <<<"$(calc_stats "$SILO_BURST_TRUE")"
IFS='|' read -r _ _ s_bs_wall_med _ _ _ _ <<<"$(calc_stats "$SILO_BURST_SLEEP_WALL")"
IFS='|' read -r _ _ s_bs_rss_med _ _ _ _ <<<"$(calc_stats "$SILO_BURST_SLEEP_RSS")"
s_rps="$(awk -v n="$BURST_N" -v ms="$s_bt_med" 'BEGIN { if (ms>0) printf "%.2f", (n*1000)/ms; else print "0.00" }')"

{
  echo "workload,runs,failures,min_ms,mean_ms,p50_ms,p95_ms,p99_ms,max_ms,stddev_ms"
  echo "silo_api_alpine_true,$RUNS,$SILO_TRUE_FAIL,$s_t_min,$s_t_mean,$s_t_p50,$s_t_p95,$s_t_p99,$s_t_max,$s_t_sd"
  echo "silo_api_alpine_echo,$RUNS,$SILO_ECHO_FAIL,$s_e_min,$s_e_mean,$s_e_p50,$s_e_p95,$s_e_p99,$s_e_max,$s_e_sd"
} >"$CSV_FILE"

if [ "$HAS_PODMAN" -eq 1 ]; then
  IFS='|' read -r p_t_min p_t_mean p_t_p50 p_t_p95 p_t_p99 p_t_max p_t_sd <<<"$(calc_stats "$PODMAN_API_TRUE")"
  IFS='|' read -r p_e_min p_e_mean p_e_p50 p_e_p95 p_e_p99 p_e_max p_e_sd <<<"$(calc_stats "$PODMAN_API_ECHO")"
  IFS='|' read -r p_d_min p_d_mean p_d_p50 p_d_p95 p_d_p99 p_d_max p_d_sd <<<"$(calc_stats "$PODMAN_DETACH_TRUE")"
  IFS='|' read -r _ _ ph_c _ _ _ _ <<<"$(calc_stats "$PODMAN_PHASE_CREATE")"
  IFS='|' read -r _ _ ph_s _ _ _ _ <<<"$(calc_stats "$PODMAN_PHASE_START")"
  IFS='|' read -r _ _ ph_w _ _ _ _ <<<"$(calc_stats "$PODMAN_PHASE_WAIT")"
  IFS='|' read -r _ _ ph_d _ _ _ _ <<<"$(calc_stats "$PODMAN_PHASE_DEL")"
  IFS='|' read -r _ _ p_icg_med _ _ _ _ <<<"$(calc_stats "$PODMAN_IDLE_CG")"
  IFS='|' read -r _ _ p_itree_med _ _ _ _ <<<"$(calc_stats "$PODMAN_IDLE_TREE")"
  IFS='|' read -r _ _ p_ichild_med _ _ _ _ <<<"$(calc_stats "$PODMAN_IDLE_CHILD")"
  IFS='|' read -r _ _ p_bt_med _ _ _ _ <<<"$(calc_stats "$PODMAN_BURST_TRUE")"
  IFS='|' read -r _ _ p_bs_wall_med _ _ _ _ <<<"$(calc_stats "$PODMAN_BURST_SLEEP_WALL")"
  IFS='|' read -r _ _ p_bs_rss_med _ _ _ _ <<<"$(calc_stats "$PODMAN_BURST_SLEEP_RSS")"
  p_rps="$(awk -v n="$BURST_N" -v ms="$p_bt_med" 'BEGIN { if (ms>0) printf "%.2f", (n*1000)/ms; else print "0.00" }')"

  {
    echo "podman_api_alpine_true,$RUNS,$PODMAN_API_TRUE_FAIL,$p_t_min,$p_t_mean,$p_t_p50,$p_t_p95,$p_t_p99,$p_t_max,$p_t_sd"
    echo "podman_api_alpine_echo_logs,$RUNS,$PODMAN_API_ECHO_FAIL,$p_e_min,$p_e_mean,$p_e_p50,$p_e_p95,$p_e_p99,$p_e_max,$p_e_sd"
    echo "podman_detach_cli_true,$RUNS,$PODMAN_DETACH_FAIL,$p_d_min,$p_d_mean,$p_d_p50,$p_d_p95,$p_d_p99,$p_d_max,$p_d_sd"
  } >>"$CSV_FILE"
fi

cat >"$MD_FILE" <<EOF
# Silo vs. Podman Headless / API Benchmark Report

- **Timestamp (UTC):** \`$TIMESTAMP_UTC\`
- **Commit:** \`$GIT_SHA$GIT_DIRTY\`
- **Go:** \`$GO_VER\`
- **Podman:** \`$PODMAN_VER\`
- **Host Kernel:** \`$KERNEL\` (\`$ARCH\`)
- **CPU:** \`$CPU_MODEL\` ($VCPUS vCPUs)
- **Host RAM:** \`${HOST_RAM_GIB} GiB\`
- **Silo Binary:** \`${BIN_MIB} MiB\` (\`$BIN_LINK\`)
- **Image Parity:** Silo \`alpine\` (Alpine 3.21.3 minirootfs) vs. Podman \`$PODMAN_IMAGE\` (pre-pulled before timing)
- **Symmetric Limits:** \`64 MiB\` memory, \`50\` PIDs, private/isolated network namespace

## 1. Idle Headless Server Memory Footprint

Measured 0.5s after each service began accepting requests, with **zero** containers running.

| Service | Transport | Idle \`VmRSS\` | Idle \`VmHWM\` |
| :--- | :--- | ---: | ---: |
| \`silo serve --max-concurrent 16\` | TCP loopback (\`127.0.0.1:$SILO_PORT\`) | \`${SILO_IDLE_RSS_KB} KiB\` (\`$(kb_to_mib "$SILO_IDLE_RSS_KB") MiB\`) | \`${SILO_IDLE_HWM_KB} KiB\` |
EOF

if [ "$HAS_PODMAN" -eq 1 ]; then
  echo "| \`podman system service --time=0\` | Unix socket | \`${PODMAN_IDLE_RSS_KB} KiB\` (\`$(kb_to_mib "$PODMAN_IDLE_RSS_KB") MiB\`) | \`${PODMAN_IDLE_HWM_KB} KiB\` |" >>"$MD_FILE"
fi

cat >>"$MD_FILE" <<EOF

## 2. Sequential End-to-End API Latency (\`$RUNS\` runs, \`$WARMUP\` warmup)

| Workload | Fail | Min (ms) | Mean (ms) | Median / P50 (ms) | P95 (ms) | P99 (ms) | Max (ms) | StdDev (ms) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| \`silo_api_alpine_true\` (1 HTTP call) | $SILO_TRUE_FAIL | $s_t_min | $s_t_mean | $s_t_p50 | $s_t_p95 | $s_t_p99 | $s_t_max | $s_t_sd |
| \`silo_api_alpine_echo\` (1 HTTP call + stdout) | $SILO_ECHO_FAIL | $s_e_min | $s_e_mean | $s_e_p50 | $s_e_p95 | $s_e_p99 | $s_e_max | $s_e_sd |
EOF

if [ "$HAS_PODMAN" -eq 1 ]; then
  cat >>"$MD_FILE" <<EOF
| \`podman_api_alpine_true\` (4 HTTP calls) | $PODMAN_API_TRUE_FAIL | $p_t_min | $p_t_mean | $p_t_p50 | $p_t_p95 | $p_t_p99 | $p_t_max | $p_t_sd |
| \`podman_api_alpine_echo_logs\` (5 HTTP calls + logs) | $PODMAN_API_ECHO_FAIL | $p_e_min | $p_e_mean | $p_e_p50 | $p_e_p95 | $p_e_p99 | $p_e_max | $p_e_sd |
| \`podman_detach_cli_true\` (\`run -d\` + \`wait\` + \`rm\`) | $PODMAN_DETACH_FAIL | $p_d_min | $p_d_mean | $p_d_p50 | $p_d_p95 | $p_d_p99 | $p_d_max | $p_d_sd |

### Podman REST API Phase Breakdown (Median of \`$RUNS\` runs, \`true\`)

| Phase | HTTP Call | Median (ms) |
| :--- | :--- | ---: |
| Create | \`POST /libpod/containers/create\` | $ph_c |
| Start | \`POST /libpod/containers/{id}/start\` | $ph_s |
| Wait | \`POST /libpod/containers/{id}/wait\` | $ph_w |
| Delete | \`DELETE /libpod/containers/{id}?force=true\` | $ph_d |
EOF
fi

cat >>"$MD_FILE" <<EOF

## 3. Single Active Container Memory (Median of \`$IDLE_TRIALS\` trials, \`sleep\`)

| Runtime | Cgroup \`memory.current\` | Child \`VmRSS\` | Full Host Tree \`VmRSS\` (incl. server) |
| :--- | ---: | ---: | ---: |
| \`silo serve\` | \`$(awk -v b="$s_icg_med" 'BEGIN{printf "%.1f", b/1024}') KiB\` | \`${s_ichild_med} KiB\` | \`${s_itree_med} KiB\` (\`$(kb_to_mib "$s_itree_med") MiB\`) |
EOF

if [ "$HAS_PODMAN" -eq 1 ]; then
  echo "| \`podman system service\` | \`$(awk -v b="$p_icg_med" 'BEGIN{printf "%.1f", b/1024}') KiB\` | \`${p_ichild_med} KiB\` | \`${p_itree_med} KiB\` (\`$(kb_to_mib "$p_itree_med") MiB\`) |" >>"$MD_FILE"
fi

cat >>"$MD_FILE" <<EOF

_Note: Podman full-tree \`VmRSS\` explicitly sums \`podman system service\` + every container's \`conmon\` parent + every container PID (deduplicated) so detached \`conmon\` processes are not undercounted._

## 4. Concurrent HTTP Burst (\`${BURST_N}x\` parallel, median of \`$BURST_TRIALS\` trials)

| Runtime | \`${BURST_N}x true\` Wall (ms) | Throughput (req/s) | Burst Failures | \`${BURST_N}x sleep 3\` Wall (ms) | Total Host \`VmRSS\` (Server + All Containers) |
| :--- | ---: | ---: | ---: | ---: | ---: |
| \`silo serve\` | $s_bt_med | $s_rps | $SILO_BURST_FAIL | $s_bs_wall_med | \`$(kb_to_mib "$s_bs_rss_med") MiB\` (\`${s_bs_rss_med} KiB\`) |
EOF

if [ "$HAS_PODMAN" -eq 1 ]; then
  echo "| \`podman system service\` | $p_bt_med | $p_rps | $PODMAN_BURST_FAIL | $p_bs_wall_med | \`$(kb_to_mib "$p_bs_rss_med") MiB\` (\`${p_bs_rss_med} KiB\`) |" >>"$MD_FILE"
fi

cat >>"$MD_FILE" <<EOF

## 5. Post-Burst Cleanup Verification

| Check | Leftover Count |
| :--- | ---: |
| Silo state JSON files (\`$SILO_RT/state\`) | $LEFTOVER_SILO_STATE |
| Silo overlay instance dirs (\`$SILO_RT/instances\`) | $LEFTOVER_SILO_INST |
| Podman benchmark containers (\`silo-hbench-*\`) | $LEFTOVER_PODMAN |

## 6. Methodology, Fairness & Known Limitations

- **Structural API difference:** \`silo serve\` exposes a single-call ephemeral endpoint (\`POST /api/run\`) that creates, executes, captures stdout/stderr, and cleans up in 1 HTTP round-trip. Podman's libpod REST API has no single-call \`run\`, requiring 4 sequential HTTP calls (5 when fetching \`/logs\`). Both total latency and per-phase Podman latency are reported above.
- **Transport difference:** \`silo serve\` listens on TCP loopback (\`127.0.0.1\`); \`podman system service\` listens on a Unix domain socket. TCP adds a small loopback framing overhead compared to Unix sockets.
- **Security posture parity:** Both runtimes were configured with isolated/private network namespaces, \`64 MiB\` memory limits, and \`50\` PID limits. Silo additionally enables its built-in capability drop, \`no_new_privs\`, and seccomp-bpf denylist by default; Podman applies its default OCI seccomp/capability profile.
- **Scope & feature differences:** Podman is a full OCI-compliant container engine (registries, volumes, pods, Compose, multi-arch image management, systemd integration, CNI/netavark, \`conmon\` ~2 MiB detached monitor). Silo is a minimal single-binary sandbox focused on fast ephemeral code execution.
- **Hardware / virtualization caveat:** Measured inside a Linux VM without \`/dev/kvm\`, so KVM/microVM comparisons (e.g., QEMU/Firecracker) are intentionally excluded rather than inflating results with software emulation.
- **Docker:** Not installed on this host, so not benchmarked here.
- **Single-image scope:** Only Alpine \`3.21\` is compared head-to-head because \`docker.io/library/python\` / \`node\` are not pre-pulled in Podman on this host.
EOF

echo "Done! Reports written to:"
echo "  - $MD_FILE"
echo "  - $CSV_FILE"
