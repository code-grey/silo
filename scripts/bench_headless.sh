#!/usr/bin/env bash
set -euo pipefail

# Silo vs. Podman Headless / API Benchmark Harness (v2 — Pure Bash + perl + curl + jq + awk)
# Preserves historical reports under docs/benchmarks/headless.{md,csv}.
# Writes every run to a unique immutable directory under docs/benchmarks/runs/api-*/.
#
# Usage:
#   ./scripts/bench_headless.sh
#   ./scripts/bench_headless.sh --regen docs/benchmarks/runs/api-...
#
# Key env overrides:
#   SILO_BIN=./silo                        HEADLESS_RUNS=100            HEADLESS_WARMUP=5
#   HEADLESS_SEED=20261219                 HEADLESS_IDLE_TRIALS=3       HEADLESS_BURST_TRIALS=3
#   HEADLESS_CONCURRENCY_LEVELS="1 5 10"   HEADLESS_MEM_MIB=64          HEADLESS_PIDS=50
#   HEADLESS_CPUS=1                        HEADLESS_TIMEOUT_SEC=15      HEADLESS_RUN_COLD=0
#   EXPECTED_SILO_SHA256=""                PODMAN_IMAGE=docker.io/library/alpine:3.21

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
REGEN_DIR=""
EXPECTED_SHA="${EXPECTED_SILO_SHA256:-}"

while [ $# -gt 0 ]; do
  case "$1" in
    --regen)
      [ $# -ge 2 ] || { echo "[ERROR] --regen requires a run directory" >&2; exit 1; }
      REGEN_DIR="$2"
      shift 2
      ;;
    --expected-sha256)
      [ $# -ge 2 ] || { echo "[ERROR] --expected-sha256 requires a hex digest" >&2; exit 1; }
      EXPECTED_SHA="$2"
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

for tool in curl jq awk bc date perl sha256sum timeout; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "[ERROR] Required tool not found: $tool" >&2
    exit 1
  fi
done

RUNS="${HEADLESS_RUNS:-100}"
WARMUP="${HEADLESS_WARMUP:-5}"
SEED="${HEADLESS_SEED:-20261219}"
IDLE_TRIALS="${HEADLESS_IDLE_TRIALS:-3}"
BURST_TRIALS="${HEADLESS_BURST_TRIALS:-3}"
CONC_LEVELS="${HEADLESS_CONCURRENCY_LEVELS:-1 5 10}"
MEM_MIB="${HEADLESS_MEM_MIB:-64}"
MEM_BYTES=$((MEM_MIB * 1024 * 1024))
PIDS_LIMIT="${HEADLESS_PIDS:-50}"
CPUS_LIMIT="${HEADLESS_CPUS:-1}"
CPU_QUOTA_US="$(awk -v c="$CPUS_LIMIT" 'BEGIN { q=int(c*100000); if (q<1000) q=1000; print q }')"
CPU_MAX_STR="${CPU_QUOTA_US} 100000"
TIMEOUT_SEC="${HEADLESS_TIMEOUT_SEC:-15}"
RUN_COLD="${HEADLESS_RUN_COLD:-0}"
PODMAN_IMAGE="${PODMAN_IMAGE:-docker.io/library/alpine:3.21}"
SILO_PORT="${SILO_BENCH_PORT:-18089}"
EXPECTED_SHA="$(printf '%s' "$EXPECTED_SHA" | tr '[:upper:]' '[:lower:]')"

# ── Monotonic clock & math helpers (zero Python) ─────────────────────────────
mono_ns() {
  perl -MTime::HiRes=clock_gettime,CLOCK_MONOTONIC -e 'printf "%d\n", clock_gettime(CLOCK_MONOTONIC) * 1e9'
}
ns_to_ms() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.3f\n", (b - a) / 1000000 }'; }
kb_to_mib() { awk -v k="$1" 'BEGIN { printf "%.2f", k / 1024 }'; }
read_status_kb() { awk -v f="$2:" '$1==f { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/status" 2>/dev/null || echo 0; }
read_smaps_pss_kb() { awk '$1=="Pss:" { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/smaps_rollup" 2>/dev/null || echo 0; }
read_int_file() { awk '{print $1+0; exit}' "$1" 2>/dev/null || echo 0; }
read_str_file() { tr -d '\r\n' <"$1" 2>/dev/null || true; }
read_netns() { readlink "/proc/$1/ns/net" 2>/dev/null || true; }

# Demux Docker/Podman 8-byte multiplexed log frames (stdout+stderr) into clean text.
demux_podman_logs() {
  perl -e '
    local $/;
    my $buf = <STDIN>;
    $buf = "" unless defined $buf;
    my $pos = 0;
    my $len = length($buf);
    my $out = "";
    my $parsed = 0;
    while ($pos + 8 <= $len) {
      my ($stype, $z1, $z2, $z3, $sz) = unpack("CCCCN", substr($buf, $pos, 8));
      last unless (($stype == 0 || $stype == 1 || $stype == 2) && $z1 == 0 && $z2 == 0 && $z3 == 0 && $pos + 8 + $sz <= $len);
      $out .= substr($buf, $pos + 8, $sz);
      $pos += 8 + $sz;
      $parsed = 1;
    }
    print($parsed ? $out : $buf);
  '
}

# R7 linear interpolation stats; suppresses P99 when valid sample count < 1000; emits "null" for missing data.
calc_stats_file() {
  local file="$1"
  if [ ! -s "$file" ]; then
    echo "0|null|null|null|null|null|null|null"
    return
  fi
  sort -n "$file" | awk '
    { a[NR] = $1; sum += $1 }
    END {
      if (NR == 0) { print "0|null|null|null|null|null|null|null"; exit }
      mean = sum / NR
      for (i = 1; i <= NR; i++) { d = a[i] - mean; ss += d * d }
      sd = (NR > 1) ? sqrt(ss / (NR - 1)) : 0
      p50 = pct(a, NR, 0.50)
      p95 = pct(a, NR, 0.95)
      p99 = (NR >= 1000) ? sprintf("%.3f", pct(a, NR, 0.99)) : "null"
      printf "%d|%.3f|%.3f|%.3f|%.3f|%s|%.3f|%.3f\n", NR, a[1], mean, p50, p95, p99, a[NR], sd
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

# Generate report.md and summary.csv purely offline from raw files inside $1
write_report_from_run_dir() {
  local rdir="$1"
  local meta_f="$rdir/metadata.json"
  local att_f="$rdir/attempts.csv"
  local mem_f="$rdir/memory.csv"
  local burst_f="$rdir/bursts.csv"
  local lo_f="$rdir/leftovers.json"
  local sum_f="$rdir/summary.csv"
  local md_f="$rdir/report.md"

  [ -f "$meta_f" ] && [ -f "$att_f" ] || { echo "[ERROR] Missing metadata.json or attempts.csv in $rdir" >&2; exit 1; }

  local work_tmp
  work_tmp="$(mktemp -d -t silo-api-regen-XXXXXX)"
  echo "phase_group,workload,attempts,valid_ok,failures,timeouts,failure_rate_pct,min_ms,mean_ms,p50_ms,p95_ms,p99_ms,max_ms,stddev_ms" >"$sum_f"

  local keys_f="$work_tmp/keys.txt"
  awk -F',' 'NR>1 { print $2 "|" $3 }' "$att_f" | sort -u >"$keys_f"

  local table_rows=""
  while IFS='|' read -r grp wl; do
    [ -z "$wl" ] && continue
    local ok_vals="$work_tmp/ok.txt"
    : >"$ok_vals"
    local counts
    counts="$(awk -F',' -v g="$grp" -v w="$wl" -v out="$ok_vals" '
      NR>1 && $2==g && $3==w {
        tot++
        if ($5=="ok") { ok++; print $13 >> out }
        else if ($5=="timeout") { to++ }
      }
      END { printf "%d|%d|%d\n", tot+0, ok+0, to+0 }
    ' "$att_f")"
    local tot ok to fail rate
    IFS='|' read -r tot ok to <<<"$counts"
    fail=$((tot - ok))
    rate="$(awk -v f="$fail" -v t="$tot" 'BEGIN { if (t>0) printf "%.2f", (f/t)*100; else print "null" }')"
    local st
    st="$(calc_stats_file "$ok_vals")"
    local n_ok min_v mean_v p50_v p95_v p99_v max_v sd_v
    IFS='|' read -r n_ok min_v mean_v p50_v p95_v p99_v max_v sd_v <<<"$st"
    echo "$grp,$wl,$tot,$ok,$fail,$to,$rate,$min_v,$mean_v,$p50_v,$p95_v,$p99_v,$max_v,$sd_v" >>"$sum_f"

    local md_p99="$p99_v"
    if [ "$md_p99" = "null" ]; then
      if [ "$ok" -gt 0 ] && [ "$ok" -lt 1000 ]; then md_p99="null (n<1000)"; else md_p99="null"; fi
    fi
    local md_min="$min_v"
    local md_mean="$mean_v"
    local md_p50="$p50_v"
    local md_p95="$p95_v"
    local md_max="$max_v"
    local md_sd="$sd_v"
    table_rows+="$(printf '| `%s` | `%s` | %s | %s | %s | %s | %s%% | %s | %s | %s | %s | %s | %s | %s |\n' \
      "$grp" "$wl" "$tot" "$ok" "$fail" "$to" "$rate" "$md_min" "$md_mean" "$md_p50" "$md_p95" "$md_p99" "$md_max" "$md_sd")"$'\n'
  done <"$keys_f"

  local m_run_id m_ts m_sha m_dirty m_bin_sha m_bin_sz m_bin_link m_flags m_go m_kernel m_arch m_cpu m_vcpus m_ram m_seed m_wu m_runs m_mem m_pids m_cpus m_cpumax m_xchk_mis m_xchk_note
  m_run_id="$(basename "$rdir")"
  m_ts="$(jq -r '.timestamp_utc' "$meta_f")"
  m_sha="$(jq -r '.git_commit_full' "$meta_f")"
  m_dirty="$(jq -r '.git_dirty' "$meta_f")"
  m_bin_sha="$(jq -r '.binary_sha256' "$meta_f")"
  m_bin_sz="$(jq -r '.binary_size_bytes' "$meta_f")"
  m_bin_link="$(jq -r '.binary_link_type' "$meta_f")"
  m_flags="$(jq -r '.build_flags | join(", ")' "$meta_f")"
  m_go="$(jq -r '.go_version' "$meta_f")"
  m_kernel="$(jq -r '.kernel' "$meta_f")"
  m_arch="$(jq -r '.arch' "$meta_f")"
  m_cpu="$(jq -r '.cpu_model' "$meta_f")"
  m_vcpus="$(jq -r '.cpu_count' "$meta_f")"
  m_ram="$(jq -r '.mem_total_gib' "$meta_f")"
  m_seed="$(jq -r '.seed' "$meta_f")"
  m_wu="$(jq -r '.warmup' "$meta_f")"
  m_runs="$(jq -r '.runs' "$meta_f")"
  m_mem="$(jq -r '.limits.memory_mib' "$meta_f")"
  m_pids="$(jq -r '.limits.pids' "$meta_f")"
  m_cpus="$(jq -r '.limits.cpus' "$meta_f")"
  m_cpumax="$(jq -r '.limits.cpu_max' "$meta_f")"
  m_xchk_mis="$(jq -r '.cross_suite_sha_check.mismatch' "$meta_f")"
  m_xchk_note="$(jq -r '.cross_suite_sha_check.note // ""' "$meta_f")"

  {
    echo "# Silo vs. Podman Headless / API Benchmark Report"
    echo ""
    echo "- **Run ID:** \`$m_run_id\`"
    echo "- **Timestamp (UTC):** \`$m_ts\`"
    echo "- **Commit:** \`$m_sha\` (dirty: \`$m_dirty\`)"
    echo "- **Binary SHA-256:** \`$m_bin_sha\` (\`$m_bin_sz\` bytes, \`$m_bin_link\`)"
    echo "- **Build flags:** \`${m_flags:-unknown}\`"
    echo "- **Go:** \`$m_go\`"
    echo "- **Host:** \`$m_kernel\` (\`$m_arch\`), \`$m_cpu\` ($m_vcpus vCPUs), \`${m_ram} GiB\` RAM"
    echo "- **Schedule:** seed \`$m_seed\`, \`$m_wu\` warmups, \`$m_runs\` interleaved attempts per engine/workload"
    echo "- **Symmetric limits:** \`${m_mem} MiB\`, \`${m_pids}\` PIDs, \`${m_cpus}\` CPU (\`${m_cpumax}\`), isolated/private netns"
    echo ""
    if [ "$m_dirty" = "true" ]; then
      echo "> **Warning:** working tree was dirty."
      echo ""
    fi
    if [ "$m_xchk_mis" = "true" ]; then
      echo "> **Warning (binary mismatch):** $m_xchk_note"
      echo ""
    fi

    echo "## 1. Environment, Idle Servers & Limit Verification"
    echo ""
    jq -r '.engines | to_entries[] | "- **`\(.key)`**: version=`\(.value.version)`, alpine=`\(.value.alpine_release)`, storage=`\(.value.storage_driver)`, cache_hit=`\(.value.cache_verified)`, idle_rss_kib=`\(.value.idle_server_rss_kib // "n/a")`, idle_pss_kib=`\(.value.idle_server_pss_kib // "n/a")`, note=\(.value.note)"' "$meta_f"
    echo ""
    echo "| Engine | \`memory.max\` | \`pids.max\` | \`cpu.max\` | Netns Isolated | Pass |"
    echo "| :--- | :--- | :--- | :--- | :--- | :--- |"
    jq -r '.limit_checks | to_entries[] | "| `\(.key)` | `\(.value.memory_max)` | `\(.value.pids_max)` | `\(.value.cpu_max)` | `\(.value.netns_isolated)` | `\(.value.ok)` |"' "$meta_f"
    echo ""

    echo "## 2. Sequential API & Detached CLI Latency (Valid Successes Only, R7, P99 Suppressed for n < 1000)"
    echo ""
    echo "| Group | Workload | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |"
    echo "| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"
    printf '%s' "$table_rows"
    echo ""

    echo "### Phase Breakdown (Median of Valid Successes, ms)"
    echo ""
    echo "| Workload | build | create | start | wait | logs | validate | delete | total |"
    echo "| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"
    while IFS='|' read -r grp wl; do
      [ -z "$wl" ] && continue
      local cols=""
      for cidx in 6 7 8 9 10 11 12 13; do
        local pf="$work_tmp/ph-$cidx.txt"
        awk -F',' -v g="$grp" -v w="$wl" -v c="$cidx" 'NR>1 && $2==g && $3==w && $5=="ok" && $c!="null" && $c!="" { print $c }' "$att_f" >"$pf"
        local pv
        pv="$(calc_stats_file "$pf" | cut -d'|' -f4)"
        [ "$pv" = "null" ] && pv="n/a"
        cols+=" $pv |"
      done
      echo "| \`$wl\` |$cols"
    done <"$keys_f"
    echo ""

    if [ -f "$mem_f" ]; then
      echo "## 3. Single Active Container Memory (Deduplicated PID Tree)"
      echo ""
      echo "| Runtime | Trial | Verified Live | Tree \`VmRSS\` (MiB) | Tree \`Pss\` (MiB) | Cgroup \`memory.current\` (KiB) | \`anon\`/\`file\`/\`kernel\` (KiB) |"
      echo "| :--- | ---: | :--- | ---: | ---: | ---: | :--- |"
      awk -F',' 'NR>1 { printf "| `%s` | %s | `%s` | %s | %s | %s | `%s/%s/%s` |\n", $1,$2,$3,$4,$5,$6,$7,$8,$9 }' "$mem_f"
      echo ""
    fi

    if [ -f "$burst_f" ]; then
      echo "## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)"
      echo ""
      echo "| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | Overlap Verified | Tree \`VmRSS\` (MiB) | Tree \`Pss\` (MiB) | Cgroup Sum (MiB) |"
      echo "| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: |"
      awk -F',' 'NR>1 { printf "| %s | `%s` | %s | %s | %s | %s | %s | %s | `%s` | %s | %s | %s |\n", $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12 }' "$burst_f"
      echo ""
    fi

    echo "## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)"
    echo ""
    echo '```json'
    cat "$lo_f" 2>/dev/null || echo '{}'
    echo '```'
    echo ""
    echo "## 6. Methodology & Disclosure"
    echo ""
    echo "- Head-to-head API latency uses Silo's \`command\` array (identical to Podman's \`command\` array); Silo's \`code\` submission endpoint is benchmarked separately (\`silo_api_code_echo\`)."
    echo "- Every attempt is timed with \`CLOCK_MONOTONIC\` from before request JSON construction through exact \`BENCH_OK\` output verification (with Podman 8-byte stream demuxing) and normal container cleanup."
    echo "- Sequential workloads are interleaved with a deterministic seeded PRNG (\`HEADLESS_SEED\`) after symmetric warmups."
    echo "- \`P99\` is reported as \`null (n<1000)\` in Markdown and \`null\` in CSV below 1,000 valid samples; missing data is reported as \`null\`."
    echo "- \`VmRSS\`, \`Pss\` (\`smaps_rollup\`), and cgroup \`memory.current\` are reported separately with deduplicated PIDs during verified overlap."
    echo "- Only exact tracked container IDs, host PIDs, cgroup dirs, and this run's isolated \`SILO_RUNTIME_DIR\` are inspected and cleaned."
    echo "- Re-generate offline anytime with: \`./scripts/bench_headless.sh --regen $rdir\`."
  } >"$md_f"

  rm -rf "$work_tmp"
}

if [ -n "$REGEN_DIR" ]; then
  write_report_from_run_dir "$REGEN_DIR"
  echo "Regenerated $REGEN_DIR/report.md and summary.csv offline."
  exit 0
fi

if [ ! -x "$BIN" ]; then
  echo "[ERROR] Silo binary not found at $BIN. Build it first." >&2
  exit 1
fi

mkdir -p "$OUT_DIR/runs"

# ── Host & Build Metadata ────────────────────────────────────────────────────
TIMESTAMP_UTC="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
GIT_FULL_SHA="$(git rev-parse HEAD 2>/dev/null || echo "unknown")"
GIT_SHORT_SHA="${GIT_FULL_SHA:0:7}"
DIRTY_JSON="$(git status --porcelain --untracked-files=no 2>/dev/null | jq -R . | jq -s .)"
GIT_DIRTY="false"
[ "$(printf '%s' "$DIRTY_JSON" | jq 'length')" -gt 0 ] && GIT_DIRTY="true"
BIN_REAL="$(readlink -f "$BIN")"
BIN_BYTES="$(stat -c%s "$BIN_REAL")"
BIN_SHA="$(sha256sum "$BIN_REAL" | awk '{print $1}')"
BIN_LINK="$(file "$BIN_REAL" 2>/dev/null | grep -qi 'statically linked' && echo 'static' || echo 'dynamic')"
GO_VER="$(go version -m "$BIN_REAL" 2>/dev/null | head -n1 || go version 2>/dev/null || echo "unknown")"
BUILD_FLAGS_JSON="$(go version -m "$BIN_REAL" 2>/dev/null | awk -F'\t' '$2 ~ /^build$/ { print $3 }' | jq -R . | jq -s .)"
KERNEL="$(uname -r)"
ARCH="$(uname -m)"
CPU_MODEL="$(awk -F: '/model name/{sub(/^ +/,"",$2); print $2; exit}' /proc/cpuinfo)"
VCPUS="$(nproc)"
HOST_RAM_GIB="$(awk '/MemTotal:/{printf "%.2f", $2/1048576}' /proc/meminfo)"
HOST_NETNS="$(read_netns $$)"

# Cross-suite SHA-256 mismatch check
CLI_LATEST_META="$(find "$OUT_DIR/runs" -maxdepth 2 -path '*/cli-*/metadata.json' 2>/dev/null | sort | tail -n1 || true)"
CLI_LATEST_SHA="null"
XCHK_MISMATCH="false"
XCHK_NOTE=""
if [ -n "$EXPECTED_SHA" ] && [ "$BIN_SHA" != "$EXPECTED_SHA" ]; then
  XCHK_MISMATCH="true"
  XCHK_NOTE="Expected SHA-256 ${EXPECTED_SHA:0:16}... != binary ${BIN_SHA:0:16}..."
fi
if [ -n "$CLI_LATEST_META" ] && [ -f "$CLI_LATEST_META" ]; then
  CLI_SHA_VAL="$(jq -r '.binary_sha256 // empty' "$CLI_LATEST_META")"
  if [ -n "$CLI_SHA_VAL" ]; then
    CLI_LATEST_SHA="\"$CLI_SHA_VAL\""
    if [ "$CLI_SHA_VAL" != "$BIN_SHA" ]; then
      XCHK_MISMATCH="true"
      CLI_RUN_NAME="$(basename "$(dirname "$CLI_LATEST_META")")"
      XCHK_NOTE="${XCHK_NOTE:+$XCHK_NOTE; }Latest CLI run ($CLI_RUN_NAME) used SHA-256 ${CLI_SHA_VAL:0:16}..."
    fi
  fi
fi

RAND_SUFFIX="$(perl -e 'printf "%06x", int(rand(0xffffff))')"
RUN_ID="api-$(date -u +%Y%m%dT%H%M%SZ)-${GIT_SHORT_SHA}-${RAND_SUFFIX}"
RUN_DIR="$OUT_DIR/runs/$RUN_ID"
mkdir -p "$RUN_DIR"

TMPDIR_BENCH="$(mktemp -d -t silo-api-bench-XXXXXX)"
SILO_RT="$TMPDIR_BENCH/silo-rt"
mkdir -p "$SILO_RT"
PODMAN_SOCK="$TMPDIR_BENCH/podman.sock"
SILO_LOG="$TMPDIR_BENCH/silo-serve.log"
PODMAN_LOG="$TMPDIR_BENCH/podman-svc.log"
TRACKED_PODMAN_IDS="$TMPDIR_BENCH/tracked_podman_ids.txt"
TRACKED_SILO_PIDS="$TMPDIR_BENCH/tracked_silo_pids.txt"
TRACKED_CGROUPS="$TMPDIR_BENCH/tracked_cgroups.txt"
: >"$TRACKED_PODMAN_IDS"; : >"$TRACKED_SILO_PIDS"; : >"$TRACKED_CGROUPS"

SILO_PID=""
PODMAN_PID=""

record_leftovers_snapshot() {
  local ext_alive=()
  if [ "$HAS_PODMAN" -eq 1 ] && [ -s "$TRACKED_PODMAN_IDS" ]; then
    while read -r cid; do
      [ -z "$cid" ] && continue
      if podman container exists "$cid" 2>/dev/null; then
        ext_alive+=("${cid:0:12}")
      fi
    done < <(sort -u "$TRACKED_PODMAN_IDS")
  fi
  local silo_alive=()
  while read -r p; do
    [ -z "$p" ] && continue
    if kill -0 "$p" 2>/dev/null; then silo_alive+=("$p"); fi
  done < <(sort -u "$TRACKED_SILO_PIDS")
  local cg_alive=()
  while read -r c; do
    [ -z "$c" ] && continue
    if [ -d "$c" ]; then cg_alive+=("$c"); fi
  done < <(sort -u "$TRACKED_CGROUPS")
  local st_left="[]"
  [ -d "$SILO_RT/state" ] && st_left="$(find "$SILO_RT/state" -maxdepth 1 -type f -printf '%f\n' | sort | jq -R . | jq -s .)"
  local inst_left="[]"
  [ -d "$SILO_RT/instances" ] && inst_left="$(find "$SILO_RT/instances" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort | jq -R . | jq -s .)"
  jq -nc \
    --argjson ext "$(printf '%s\n' "${ext_alive[@]:-}" | sed '/^$/d' | jq -R . | jq -s .)" \
    --argjson sp "$(printf '%s\n' "${silo_alive[@]:-}" | sed '/^$/d' | jq -R . | jq -s .)" \
    --argjson cg "$(printf '%s\n' "${cg_alive[@]:-}" | sed '/^$/d' | jq -R . | jq -s .)" \
    --argjson st "$st_left" \
    --argjson inst "$inst_left" \
    '{external_containers:$ext, silo_pids:$sp, cgroups:$cg, silo_state_files:$st, silo_instance_dirs:$inst}'
}

cleanup_services() {
  if [ -n "$SILO_PID" ] && kill -0 "$SILO_PID" 2>/dev/null; then
    kill "$SILO_PID" 2>/dev/null || true
    wait "$SILO_PID" 2>/dev/null || true
  fi
  if [ -n "$PODMAN_PID" ] && kill -0 "$PODMAN_PID" 2>/dev/null; then
    kill "$PODMAN_PID" 2>/dev/null || true
    wait "$PODMAN_PID" 2>/dev/null || true
  fi
}
trap 'cleanup_services; rm -rf "$TMPDIR_BENCH"' EXIT

# Deduplicated VmRSS and PSS across a list of root PIDs and all descendants (single /proc snapshot)
tree_mem_kb() {
  local queue=("$@")
  local -A seen=()
  local total_rss=0
  local total_pss=0
  local idx=0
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
    [[ "$cur" =~ ^[0-9]+$ ]] || continue
    [ -n "${seen[$cur]:-}" ] && continue
    seen[$cur]=1
    total_pss=$((total_pss + $(read_smaps_pss_kb "$cur")))
    local pid ppid rss
    while read -r pid ppid rss; do
      if [ "$pid" = "$cur" ]; then
        total_rss=$((total_rss + rss))
      elif [ "$ppid" = "$cur" ] && [ -z "${seen[$pid]:-}" ]; then
        queue+=("$pid")
      fi
    done <"$pp_map"
  done
  echo "${total_rss}|${total_pss}"
}

podman_tree_mem_kb() {
  local svc_pid="$1"; shift
  local roots=("$svc_pid")
  for cid in "$@"; do
    local cpid
    cpid="$(podman inspect -f '{{.State.Pid}}' "$cid" 2>/dev/null || echo 0)"
    if [[ "$cpid" =~ ^[0-9]+$ ]] && [ "$cpid" -gt 0 ]; then
      roots+=("$cpid")
      local pp
      pp="$(awk '$1=="PPid:"{print $2}' "/proc/$cpid/status" 2>/dev/null || echo 0)"
      if [[ "$pp" =~ ^[0-9]+$ ]] && [ "$pp" -gt 1 ]; then roots+=("$pp"); fi
    fi
  done
  tree_mem_kb "${roots[@]}"
}

# ── 1. Engine Discovery & Headless Servers ───────────────────────────────────
echo "[1/6] Checking engines, caches & starting headless servers..."

SILO_VER="$("$BIN" version | head -n1 | tr -d '\r')"
SILO_CACHE_OK="false"
if SILO_RUNTIME_DIR="$SILO_RT" "$BIN" images 2>/dev/null | awk '$1=="alpine" && $2=="Valid"{found=1} END{exit !found}'; then
  SILO_CACHE_OK="true"
fi
SILO_ALPINE="$(SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c 'cat /etc/alpine-release' 2>/dev/null | tr -d '\r\n' || echo "unknown")"

HAS_PODMAN=0
PODMAN_VER="not installed"
PODMAN_DRIVER="n/a"
PODMAN_CACHE_OK="false"
PODMAN_ALPINE="unknown"
if command -v podman >/dev/null 2>&1; then
  PODMAN_VER="$(podman --version 2>/dev/null || echo "unknown")"
  PODMAN_DRIVER="$(podman info --format '{{.Store.GraphDriverName}}' 2>/dev/null || echo "unknown")"
  if podman image exists "$PODMAN_IMAGE" 2>/dev/null; then
    HAS_PODMAN=1
    PODMAN_CACHE_OK="true"
    PODMAN_ALPINE="$(podman run --rm --network=none --memory="${MEM_MIB}m" --pids-limit="$PIDS_LIMIT" --cpus="$CPUS_LIMIT" "$PODMAN_IMAGE" /bin/sh -c 'cat /etc/alpine-release' 2>/dev/null | tr -d '\r\n' || echo "unknown")"
  fi
fi

SILO_RUNTIME_DIR="$SILO_RT" "$BIN" serve \
  --addr "127.0.0.1:$SILO_PORT" \
  --max-concurrent 16 \
  --default-memory "${MEM_MIB}m" \
  --default-timeout "${TIMEOUT_SEC}s" \
  >"$SILO_LOG" 2>&1 &
SILO_PID=$!
echo "$SILO_PID" >>"$TRACKED_SILO_PIDS"

for _ in $(seq 1 80); do
  curl -sf "http://127.0.0.1:$SILO_PORT/api/health" >/dev/null 2>&1 && break
  sleep 0.05
done
curl -sf "http://127.0.0.1:$SILO_PORT/api/health" >/dev/null 2>&1 || { cat "$SILO_LOG" >&2; exit 1; }
sleep 0.5
SILO_IDLE_RSS_KB="$(read_status_kb "$SILO_PID" VmRSS)"
SILO_IDLE_PSS_KB="$(read_smaps_pss_kb "$SILO_PID")"

PODMAN_IDLE_RSS_KB=0
PODMAN_IDLE_PSS_KB=0
if [ "$HAS_PODMAN" -eq 1 ]; then
  podman system service --time=0 "unix://$PODMAN_SOCK" >"$PODMAN_LOG" 2>&1 &
  PODMAN_PID=$!
  for _ in $(seq 1 80); do
    [ -S "$PODMAN_SOCK" ] && curl -sf --unix-socket "$PODMAN_SOCK" "http://d/v4.0.0/libpod/_ping" >/dev/null 2>&1 && break
    sleep 0.05
  done
  [ -S "$PODMAN_SOCK" ] || { cat "$PODMAN_LOG" >&2; exit 1; }
  sleep 0.5
  PODMAN_IDLE_RSS_KB="$(read_status_kb "$PODMAN_PID" VmRSS)"
  PODMAN_IDLE_PSS_KB="$(read_smaps_pss_kb "$PODMAN_PID")"
fi

# ── Helper API Runners (full monotonic phase timing + strict validation) ─────
# Prints: status|exit_code|build_ms|create_ms|start_ms|wait_ms|logs_ms|validate_ms|delete_ms|total_ms|reason
silo_api_attempt() {
  local mode="$1"      # "command" or "code"
  local body_cmd="$2"  # shell command string
  local expect="$3"    # expected stdout trimmed
  local t0 t1 t2 t3 payload resp http_c body_json exit_c stdout_v status reason rc
  t0="$(mono_ns)"
  if [ "$mode" = "command" ]; then
    payload="$(jq -nc --arg img alpine --arg c "$body_cmd" --arg mem "${MEM_MIB}m" --arg pids "$PIDS_LIMIT" --argjson cpus "$CPUS_LIMIT" --arg to "${TIMEOUT_SEC}s" \
      '{image:$img, command:["/bin/sh","-c",$c], memory:$mem, pids:$pids, cpus:$cpus, timeout:$to}')"
  else
    payload="$(jq -nc --arg img alpine --arg code "$body_cmd" --arg mem "${MEM_MIB}m" --arg pids "$PIDS_LIMIT" --argjson cpus "$CPUS_LIMIT" --arg to "${TIMEOUT_SEC}s" \
      '{image:$img, code:$code, memory:$mem, pids:$pids, cpus:$cpus, timeout:$to}')"
  fi
  t1="$(mono_ns)"
  set +e
  resp="$(timeout "$((TIMEOUT_SEC + 5))" curl -sS -w $'\n%{http_code}' -X POST -H "Content-Type: application/json" \
    -d "$payload" "http://127.0.0.1:$SILO_PORT/api/run" 2>/dev/null)"
  rc=$?
  set -e
  t2="$(mono_ns)"
  status="ok"; reason=""; exit_c=-1
  if [ "$rc" -eq 124 ]; then
    status="timeout"; reason="curl_timeout"
  elif [ "$rc" -ne 0 ]; then
    status="fail"; reason="curl_rc_${rc}"
  else
    http_c="$(printf '%s' "$resp" | tail -n1)"
    body_json="$(printf '%s' "$resp" | sed '$d')"
    if [ "$http_c" != "200" ]; then
      status="fail"; reason="http_${http_c}"
    else
      exit_c="$(printf '%s' "$body_json" | jq -r '.exit_code // -1' 2>/dev/null || echo -1)"
      stdout_v="$(printf '%s' "$body_json" | jq -r '.stdout // ""' 2>/dev/null | sed 's/\r$//' | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' || true)"
      # Trim single trailing newline only
      stdout_v="${stdout_v%$'\n'}"
      if [ "$exit_c" != "0" ]; then
        status="fail"; reason="exit_${exit_c}"
      elif [ "$expect" != "" ] && [ "$stdout_v" != "$expect" ]; then
        status="fail"; reason="bad_output"
      fi
    fi
  fi
  t3="$(mono_ns)"
  printf '%s|%s|%s|null|null|%s|null|%s|null|%s|%s\n' \
    "$status" "$exit_c" \
    "$(ns_to_ms "$t0" "$t1")" \
    "$(ns_to_ms "$t1" "$t2")" \
    "$(ns_to_ms "$t2" "$t3")" \
    "$(ns_to_ms "$t0" "$t3")" \
    "$reason"
}

podman_api_attempt() {
  local cmd_str="$1"
  local expect="$2"
  local cname="$3"
  local t0 t1 t2 t3 t4 t5 t6 t7 payload resp http_c cid wbody wcode raw_logs clean_logs del_code status reason rc
  t0="$(mono_ns)"
  payload="$(jq -nc --arg name "$cname" --arg img "$PODMAN_IMAGE" --arg cmd "$cmd_str" \
    --argjson mem "$MEM_BYTES" --argjson pids "$PIDS_LIMIT" --argjson quota "$CPU_QUOTA_US" \
    '{name:$name, image:$img, command:["/bin/sh","-c",$cmd], netns:{nsmode:"private"}, resource_limits:{memory:{limit:$mem}, pids:{limit:$pids}, cpu:{quota:$quota, period:100000}}}')"
  t1="$(mono_ns)"

  # Create
  set +e
  resp="$(timeout "$((TIMEOUT_SEC + 5))" curl -sS -w $'\n%{http_code}' --unix-socket "$PODMAN_SOCK" -X POST \
    -H "Content-Type: application/json" -d "$payload" "http://d/v4.0.0/libpod/containers/create" 2>/dev/null)"
  rc=$?
  set -e
  t2="$(mono_ns)"
  if [ "$rc" -ne 0 ]; then
    echo "$([ "$rc" -eq 124 ] && echo timeout || echo fail)|-1|$(ns_to_ms "$t0" "$t1")|$(ns_to_ms "$t1" "$t2")|null|null|null|null|null|$(ns_to_ms "$t0" "$t2")|create_rc_${rc}"
    return
  fi
  http_c="$(printf '%s' "$resp" | tail -n1)"
  cid="$(printf '%s' "$resp" | sed '$d' | jq -r '.Id // empty' 2>/dev/null || true)"
  if { [ "$http_c" != "201" ] && [ "$http_c" != "200" ]; } || [ -z "$cid" ]; then
    echo "fail|-1|$(ns_to_ms "$t0" "$t1")|$(ns_to_ms "$t1" "$t2")|null|null|null|null|null|$(ns_to_ms "$t0" "$t2")|create_http_${http_c}"
    return
  fi
  echo "$cid" >>"$TRACKED_PODMAN_IDS"

  # Start
  set +e
  http_c="$(timeout "$((TIMEOUT_SEC + 5))" curl -sS -o /dev/null -w '%{http_code}' --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/start" 2>/dev/null)"
  rc=$?
  set -e
  t3="$(mono_ns)"
  if [ "$rc" -ne 0 ] || { [ "$http_c" != "204" ] && [ "$http_c" != "304" ]; }; then
    del_code="$(curl -sS -o /dev/null -w '%{http_code}' --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true" 2>/dev/null || echo 0)"
    t7="$(mono_ns)"
    echo "fail|-1|$(ns_to_ms "$t0" "$t1")|$(ns_to_ms "$t1" "$t2")|$(ns_to_ms "$t2" "$t3")|null|null|null|$(ns_to_ms "$t3" "$t7")|$(ns_to_ms "$t0" "$t7")|start_http_${http_c}"
    return
  fi

  # Wait
  set +e
  wbody="$(timeout "$((TIMEOUT_SEC + 5))" curl -sS -w $'\n%{http_code}' --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/wait" 2>/dev/null)"
  rc=$?
  set -e
  t4="$(mono_ns)"
  status="ok"; reason=""; wcode="-1"
  if [ "$rc" -eq 124 ]; then
    status="timeout"; reason="wait_timeout"
  elif [ "$rc" -ne 0 ]; then
    status="fail"; reason="wait_rc_${rc}"
  else
    http_c="$(printf '%s' "$wbody" | tail -n1)"
    wcode="$(printf '%s' "$wbody" | sed '$d' | tr -d '[:space:]')"
    if [ "$http_c" != "200" ]; then
      status="fail"; reason="wait_http_${http_c}"
    elif [ "$wcode" != "0" ]; then
      status="fail"; reason="exit_${wcode}"
    fi
  fi

  # Logs
  local logs_tmp="$TMPDIR_BENCH/logs-$RANDOM-$$.bin"
  set +e
  http_c="$(timeout "$((TIMEOUT_SEC + 5))" curl -sS -o "$logs_tmp" -w '%{http_code}' --unix-socket "$PODMAN_SOCK" "http://d/v4.0.0/libpod/containers/$cid/logs?stdout=true&stderr=true" 2>/dev/null)"
  rc=$?
  set -e
  t5="$(mono_ns)"
  if [ "$status" = "ok" ]; then
    if [ "$rc" -ne 0 ] || [ "$http_c" != "200" ]; then
      status="fail"; reason="logs_http_${http_c}"
    else
      clean_logs="$(demux_podman_logs <"$logs_tmp" | tr -d '\r')"
      clean_logs="${clean_logs%$'\n'}"
      if [ "$expect" != "" ] && [ "$clean_logs" != "$expect" ]; then
        status="fail"; reason="bad_output"
      fi
    fi
  fi
  rm -f "$logs_tmp"
  t6="$(mono_ns)"

  # Delete (always verified)
  set +e
  del_code="$(timeout 10 curl -sS -o /dev/null -w '%{http_code}' --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true" 2>/dev/null)"
  rc=$?
  set -e
  t7="$(mono_ns)"
  if [ "$status" = "ok" ] && { [ "$rc" -ne 0 ] || { [ "$del_code" != "200" ] && [ "$del_code" != "204" ]; }; }; then
    status="fail"; reason="delete_http_${del_code}"
  fi

  printf '%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\n' \
    "$status" "$wcode" \
    "$(ns_to_ms "$t0" "$t1")" \
    "$(ns_to_ms "$t1" "$t2")" \
    "$(ns_to_ms "$t2" "$t3")" \
    "$(ns_to_ms "$t3" "$t4")" \
    "$(ns_to_ms "$t4" "$t5")" \
    "$(ns_to_ms "$t5" "$t6")" \
    "$(ns_to_ms "$t6" "$t7")" \
    "$(ns_to_ms "$t0" "$t7")" \
    "$reason"
}

podman_detach_cli_attempt() {
  local expect="$1"
  local cname="$2"
  local t0 t1 t2 t3 t4 t5 cid wc_out log_out status reason rc
  t0="$(mono_ns)"
  set +e
  cid="$(timeout "$((TIMEOUT_SEC + 5))" podman run -d --name "$cname" --network=none \
    --memory="${MEM_MIB}m" --pids-limit="$PIDS_LIMIT" --cpus="$CPUS_LIMIT" \
    "$PODMAN_IMAGE" /bin/sh -c "echo $expect" 2>/dev/null)"
  rc=$?
  set -e
  t1="$(mono_ns)"
  if [ "$rc" -ne 0 ] || [ -z "$cid" ]; then
    echo "$([ "$rc" -eq 124 ] && echo timeout || echo fail)|-1|0.000|$(ns_to_ms "$t0" "$t1")|null|null|null|null|null|$(ns_to_ms "$t0" "$t1")|run_rc_${rc}"
    return
  fi
  cid="$(printf '%s' "$cid" | tr -d '[:space:]')"
  echo "$cid" >>"$TRACKED_PODMAN_IDS"
  status="ok"; reason=""

  set +e
  wc_out="$(timeout "$((TIMEOUT_SEC + 5))" podman wait "$cid" 2>/dev/null)"
  rc=$?
  set -e
  t2="$(mono_ns)"
  wc_out="$(printf '%s' "$wc_out" | tr -d '[:space:]')"
  if [ "$rc" -ne 0 ] || [ "$wc_out" != "0" ]; then
    status="$( [ "$rc" -eq 124 ] && echo timeout || echo fail )"; reason="wait_${wc_out:-rc_$rc}"
  fi

  set +e
  log_out="$(timeout 10 podman logs "$cid" 2>/dev/null | tr -d '\r')"
  rc=$?
  set -e
  t3="$(mono_ns)"
  log_out="${log_out%$'\n'}"
  if [ "$status" = "ok" ] && { [ "$rc" -ne 0 ] || [ "$log_out" != "$expect" ]; }; then
    status="fail"; reason="bad_output"
  fi
  t4="$(mono_ns)"

  set +e
  timeout 10 podman rm -f "$cid" >/dev/null 2>&1
  rc=$?
  set -e
  t5="$(mono_ns)"
  if [ "$status" = "ok" ] && [ "$rc" -ne 0 ]; then
    status="fail"; reason="rm_rc_${rc}"
  fi

  printf '%s|%s|0.000|%s|null|%s|%s|%s|%s|%s|%s\n' \
    "$status" "${wc_out:--1}" \
    "$(ns_to_ms "$t0" "$t1")" \
    "$(ns_to_ms "$t1" "$t2")" \
    "$(ns_to_ms "$t2" "$t3")" \
    "$(ns_to_ms "$t3" "$t4")" \
    "$(ns_to_ms "$t4" "$t5")" \
    "$(ns_to_ms "$t0" "$t5")" \
    "$reason"
}

# ── 2. Verify Effective Limits (cgroup v2 + netns) ───────────────────────────
echo "[2/6] Verifying effective resource limits..."

SILO_LIM_JSON='{"memory_max":null,"pids_max":null,"cpu_max":null,"netns_isolated":false,"ok":false}'
silo_api_attempt "command" "sleep 2" "" >/dev/null &
chk_req=$!
for _ in $(seq 1 80); do
  sf="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | head -n1 || true)"
  [ -n "$sf" ] && break
  sleep 0.03
done
if [ -n "${sf:-}" ]; then
  cpid="$(jq -r '.pid // 0' "$sf")"
  cg="$(jq -r '.cgroup_dir // ""' "$sf")"
  [ -n "$cg" ] && echo "$cg" >>"$TRACKED_CGROUPS"
  [ "$cpid" -gt 0 ] && echo "$cpid" >>"$TRACKED_SILO_PIDS"
  mm="$(read_str_file "$cg/memory.max")"
  pm="$(read_str_file "$cg/pids.max")"
  cm="$(read_str_file "$cg/cpu.max")"
  nns="$(read_netns "$cpid")"
  iso="false"; [ -n "$nns" ] && [ "$nns" != "$HOST_NETNS" ] && iso="true"
  ok="false"; [ "$mm" = "$MEM_BYTES" ] && [ "$pm" = "$PIDS_LIMIT" ] && [ "$cm" = "$CPU_MAX_STR" ] && [ "$iso" = "true" ] && ok="true"
  SILO_LIM_JSON="$(jq -nc --arg mm "$mm" --arg pm "$pm" --arg cm "$cm" --argjson iso "$iso" --argjson ok "$ok" '{memory_max:$mm,pids_max:$pm,cpu_max:$cm,netns_isolated:$iso,ok:$ok}')"
fi
wait "$chk_req" 2>/dev/null || true

LIMIT_CHECKS_JSON="$(jq -nc --argjson silo "$SILO_LIM_JSON" '{silo:$silo}')"
if [ "$HAS_PODMAN" -eq 1 ]; then
  p_chk_name="silo-api-chk-$$"
  p_payload="$(jq -nc --arg name "$p_chk_name" --arg img "$PODMAN_IMAGE" --argjson mem "$MEM_BYTES" --argjson pids "$PIDS_LIMIT" --argjson quota "$CPU_QUOTA_US" \
    '{name:$name, image:$img, command:["/bin/sh","-c","sleep 3"], netns:{nsmode:"private"}, resource_limits:{memory:{limit:$mem}, pids:{limit:$pids}, cpu:{quota:$quota, period:100000}}}')"
  pcid="$(curl -sS --unix-socket "$PODMAN_SOCK" -X POST -H "Content-Type: application/json" -d "$p_payload" "http://d/v4.0.0/libpod/containers/create" | jq -r '.Id // empty')"
  POD_LIM_JSON='{"memory_max":null,"pids_max":null,"cpu_max":null,"netns_isolated":false,"ok":false}'
  if [ -n "$pcid" ]; then
    echo "$pcid" >>"$TRACKED_PODMAN_IDS"
    curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$pcid/start"
    sleep 0.4
    pcpid="$(podman inspect -f '{{.State.Pid}}' "$pcid" 2>/dev/null || echo 0)"
    pcg="$(awk -F'::' '$1=="0"{sub(/^\//,"",$2); print "/sys/fs/cgroup/"$2}' "/proc/$pcpid/cgroup" 2>/dev/null || true)"
    [ -n "$pcg" ] && echo "$pcg" >>"$TRACKED_CGROUPS"
    mm="$(read_str_file "$pcg/memory.max")"
    pm="$(read_str_file "$pcg/pids.max")"
    cm="$(read_str_file "$pcg/cpu.max")"
    nns="$(read_netns "$pcpid")"
    iso="false"; [ -n "$nns" ] && [ "$nns" != "$HOST_NETNS" ] && iso="true"
    ok="false"; [ "$mm" = "$MEM_BYTES" ] && [ "$pm" = "$PIDS_LIMIT" ] && [ "$cm" = "$CPU_MAX_STR" ] && [ "$iso" = "true" ] && ok="true"
    POD_LIM_JSON="$(jq -nc --arg mm "$mm" --arg pm "$pm" --arg cm "$cm" --argjson iso "$iso" --argjson ok "$ok" '{memory_max:$mm,pids_max:$pm,cpu_max:$cm,netns_isolated:$iso,ok:$ok}')"
    curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$pcid?force=true" || true
  fi
  LIMIT_CHECKS_JSON="$(printf '%s' "$LIMIT_CHECKS_JSON" | jq --argjson p "$POD_LIM_JSON" '. + {podman:$p}')"
fi

# ── 3. Warmups & Seeded Interleaved Sequential API Attempts ──────────────────
echo "[3/6] Running warmups ($WARMUP) and seeded interleaved attempts (runs=$RUNS, seed=$SEED)..."

ATTEMPTS_CSV="$RUN_DIR/attempts.csv"
echo "order,phase_group,workload,attempt,status,build_ms,create_ms,start_ms,wait_ms,logs_ms,validate_ms,delete_ms,total_ms,exit_code,reason" >"$ATTEMPTS_CSV"

for _ in $(seq 1 "$WARMUP"); do
  silo_api_attempt "command" "echo BENCH_OK" "BENCH_OK" >/dev/null || true
  silo_api_attempt "code" "echo BENCH_OK" "BENCH_OK" >/dev/null || true
  if [ "$HAS_PODMAN" -eq 1 ]; then
    podman_api_attempt "echo BENCH_OK" "BENCH_OK" "silo-api-wu-$$-$RANDOM" >/dev/null || true
    podman_detach_cli_attempt "BENCH_OK" "silo-api-dwu-$$-$RANDOM" >/dev/null || true
  fi
done

SCHEDULE_FILE="$TMPDIR_BENCH/schedule.txt"
WORKLOADS=("silo_api_cmd_echo" "silo_api_code_echo")
if [ "$HAS_PODMAN" -eq 1 ]; then
  WORKLOADS+=("podman_api_cmd_echo" "podman_detach_cli_echo")
fi
{
  for wl in "${WORKLOADS[@]}"; do
    for a in $(seq 1 "$RUNS"); do
      echo "$wl|$a"
    done
  done
} | awk -v seed="$SEED" 'BEGIN{srand(seed)} { printf "%.12f\t%s\n", rand(), $0 }' | sort -n | cut -f2 >"$SCHEDULE_FILE"

order_idx=0
while IFS='|' read -r wl attempt_no; do
  order_idx=$((order_idx + 1))
  res=""
  grp="api_command_parity"
  case "$wl" in
    silo_api_cmd_echo)
      grp="api_command_parity"
      res="$(silo_api_attempt "command" "echo BENCH_OK" "BENCH_OK")"
      ;;
    silo_api_code_echo)
      grp="api_silo_code_mode"
      res="$(silo_api_attempt "code" "echo BENCH_OK" "BENCH_OK")"
      ;;
    podman_api_cmd_echo)
      grp="api_command_parity"
      res="$(podman_api_attempt "echo BENCH_OK" "BENCH_OK" "silo-api-r-${order_idx}-$$")"
      ;;
    podman_detach_cli_echo)
      grp="cli_detached_ref"
      res="$(podman_detach_cli_attempt "BENCH_OK" "silo-api-d-${order_idx}-$$")"
      ;;
  esac
  IFS='|' read -r st ex b_ms c_ms s_ms w_ms l_ms v_ms d_ms tot_ms rsn <<<"$res"
  echo "$order_idx,$grp,$wl,$attempt_no,$st,$b_ms,$c_ms,$s_ms,$w_ms,$l_ms,$v_ms,$d_ms,$tot_ms,$ex,$rsn" >>"$ATTEMPTS_CSV"
done <"$SCHEDULE_FILE"

# Optional cold image provisioning trial (fresh isolated HOME)
if [ "$RUN_COLD" = "1" ]; then
  cold_home="$(mktemp -d -t silo-api-cold-home-XXXXXX)"
  cold_rt="$(mktemp -d -t silo-api-cold-rt-XXXXXX)"
  t0="$(mono_ns)"
  set +e
  cold_out="$(env -u SUDO_USER HOME="$cold_home" SILO_RUNTIME_DIR="$cold_rt" timeout 90 "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "echo BENCH_OK" 2>/dev/null | tr -d '\r')"
  cold_rc=$?
  set -e
  t1="$(mono_ns)"
  cold_st="ok"; cold_rsn=""
  if [ "$cold_rc" -eq 124 ]; then cold_st="timeout"; cold_rsn="timeout"
  elif [ "$cold_rc" -ne 0 ] || [ "$cold_out" != "BENCH_OK" ]; then cold_st="fail"; cold_rsn="rc_${cold_rc}"; fi
  order_idx=$((order_idx + 1))
  echo "$order_idx,cold_provision,silo_alpine_cold_pull,1,$cold_st,null,null,null,null,null,null,null,$(ns_to_ms "$t0" "$t1"),$cold_rc,$cold_rsn" >>"$ATTEMPTS_CSV"
  rm -rf "$cold_home" "$cold_rt"
fi

# ── 4. Single Idle Active Container Memory (Deduplicated RSS, PSS, Cgroup) ───
echo "[4/6] Measuring single active container memory ($IDLE_TRIALS trials)..."

MEM_CSV="$RUN_DIR/memory.csv"
echo "runtime,trial,verified_live,tree_rss_mib,tree_pss_mib,cgroup_current_kib,anon_kib,file_kib,kernel_kib" >"$MEM_CSV"

for tr in $(seq 1 "$IDLE_TRIALS"); do
  silo_api_attempt "command" "sleep 3" "" >/dev/null &
  req_pid=$!
  sf=""
  for _ in $(seq 1 80); do
    sf="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | head -n1 || true)"
    [ -n "$sf" ] && break
    sleep 0.04
  done
  sleep 0.6
  if [ -n "$sf" ] && [ -f "$sf" ]; then
    cpid="$(jq -r '.pid // 0' "$sf")"
    cg="$(jq -r '.cgroup_dir // ""' "$sf")"
    [ -n "$cg" ] && echo "$cg" >>"$TRACKED_CGROUPS"
    [ "$cpid" -gt 0 ] && echo "$cpid" >>"$TRACKED_SILO_PIDS"
    live="false"; kill -0 "$cpid" 2>/dev/null && live="true"
    IFS='|' read -r rss_kb pss_kb <<<"$(tree_mem_kb "$SILO_PID" "$cpid")"
    cg_cur="$(read_int_file "$cg/memory.current")"
    m_anon="$(awk '$1=="anon"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
    m_file="$(awk '$1=="file"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
    m_kern="$(awk '$1=="kernel"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
    echo "silo_serve,$tr,$live,$(kb_to_mib "$rss_kb"),$(kb_to_mib "$pss_kb"),$(awk -v b="$cg_cur" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_anon" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_file" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_kern" 'BEGIN{printf "%.1f",b/1024}')" >>"$MEM_CSV"
  fi
  wait "$req_pid" 2>/dev/null || true

  if [ "$HAS_PODMAN" -eq 1 ]; then
    cname="silo-api-idle-$tr-$$"
    payload="$(jq -nc --arg name "$cname" --arg img "$PODMAN_IMAGE" --argjson mem "$MEM_BYTES" --argjson pids "$PIDS_LIMIT" --argjson quota "$CPU_QUOTA_US" \
      '{name:$name, image:$img, command:["/bin/sh","-c","sleep 3"], netns:{nsmode:"private"}, resource_limits:{memory:{limit:$mem}, pids:{limit:$pids}, cpu:{quota:$quota, period:100000}}}')"
    cid="$(curl -sS --unix-socket "$PODMAN_SOCK" -X POST -H "Content-Type: application/json" -d "$payload" "http://d/v4.0.0/libpod/containers/create" | jq -r '.Id // empty')"
    if [ -n "$cid" ]; then
      echo "$cid" >>"$TRACKED_PODMAN_IDS"
      curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X POST "http://d/v4.0.0/libpod/containers/$cid/start"
      sleep 0.7
      cpid="$(podman inspect -f '{{.State.Pid}}' "$cid" 2>/dev/null || echo 0)"
      cg="$(awk -F'::' '$1=="0"{sub(/^\//,"",$2); print "/sys/fs/cgroup/"$2}' "/proc/$cpid/cgroup" 2>/dev/null || true)"
      [ -n "$cg" ] && echo "$cg" >>"$TRACKED_CGROUPS"
      live="false"; [ "$cpid" -gt 0 ] && kill -0 "$cpid" 2>/dev/null && live="true"
      IFS='|' read -r rss_kb pss_kb <<<"$(podman_tree_mem_kb "$PODMAN_PID" "$cid")"
      cg_cur="$(read_int_file "$cg/memory.current")"
      m_anon="$(awk '$1=="anon"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
      m_file="$(awk '$1=="file"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
      m_kern="$(awk '$1=="kernel"{print $2}' "$cg/memory.stat" 2>/dev/null || echo 0)"
      echo "podman_service,$tr,$live,$(kb_to_mib "$rss_kb"),$(kb_to_mib "$pss_kb"),$(awk -v b="$cg_cur" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_anon" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_file" 'BEGIN{printf "%.1f",b/1024}'),$(awk -v b="$m_kern" 'BEGIN{printf "%.1f",b/1024}')" >>"$MEM_CSV"
      curl -sS -o /dev/null --unix-socket "$PODMAN_SOCK" -X DELETE "http://d/v4.0.0/libpod/containers/$cid?force=true" || true
    fi
  fi
done

# ── 5. Concurrency Bursts (Honest Throughput + Verified Overlap Memory) ──────
echo "[5/6] Running concurrency bursts ($CONC_LEVELS, $BURST_TRIALS trials each)..."

BURST_CSV="$RUN_DIR/bursts.csv"
echo "concurrency,runtime,trial,attempts,successes,failures,elapsed_ms,jobs_per_sec,verified_overlap,tree_rss_mib,tree_pss_mib,cgroup_sum_mib" >"$BURST_CSV"

for conc in $CONC_LEVELS; do
  for tr in $(seq 1 "$BURST_TRIALS"); do
    # Silo burst
    ok_f="$TMPDIR_BENCH/sok-$conc-$tr"; : >"$ok_f"
    t0="$(mono_ns)"
    pids=()
    for j in $(seq 1 "$conc"); do
      ( r="$(silo_api_attempt "command" "echo BENCH_OK; sleep 2.5" "BENCH_OK")"; [ "${r%%|*}" = "ok" ] && echo 1 >>"$ok_f" ) &
      pids+=("$!")
    done
    # Poll until all conc containers appear in state dir (verified overlap)
    live_n=0
    for _ in $(seq 1 120); do
      live_n="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | wc -l)"
      [ "$live_n" -ge "$conc" ] && break
      sleep 0.04
    done
    s_roots=("$SILO_PID")
    cg_sum=0
    for sf in "$SILO_RT/state"/state-*.json; do
      [ -f "$sf" ] || continue
      cpid="$(jq -r '.pid // 0' "$sf")"
      cg="$(jq -r '.cgroup_dir // ""' "$sf")"
      [ "$cpid" -gt 0 ] && { s_roots+=("$cpid"); echo "$cpid" >>"$TRACKED_SILO_PIDS"; }
      [ -n "$cg" ] && { echo "$cg" >>"$TRACKED_CGROUPS"; cg_sum=$((cg_sum + $(read_int_file "$cg/memory.current"))); }
    done
    IFS='|' read -r rss_kb pss_kb <<<"$(tree_mem_kb "${s_roots[@]}")"
    live_after="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | wc -l)"
    overlap="false"; [ "$live_n" -ge "$conc" ] && [ "$live_after" -ge "$conc" ] && overlap="true"
    for p in "${pids[@]}"; do wait "$p" || true; done
    t1="$(mono_ns)"
    ok_cnt="$(wc -l <"$ok_f")"
    el_ms="$(ns_to_ms "$t0" "$t1")"
    jps="$(awk -v ok="$ok_cnt" -v ms="$el_ms" 'BEGIN { if (ms>0) printf "%.2f", (ok*1000)/ms; else print "null" }')"
    echo "$conc,silo_serve,$tr,$conc,$ok_cnt,$((conc - ok_cnt)),$el_ms,$jps,$overlap,$(kb_to_mib "$rss_kb"),$(kb_to_mib "$pss_kb"),$(awk -v b="$cg_sum" 'BEGIN{printf "%.2f",b/1048576}')" >>"$BURST_CSV"

    if [ "$HAS_PODMAN" -eq 1 ]; then
      ok_f="$TMPDIR_BENCH/pok-$conc-$tr"; : >"$ok_f"
      t0="$(mono_ns)"
      pids=()
      cids_f="$TMPDIR_BENCH/pcids-$conc-$tr"; : >"$cids_f"
      for j in $(seq 1 "$conc"); do
        cn="silo-api-b-$conc-$tr-$j-$$"
        (
          r="$(podman_api_attempt "echo BENCH_OK; sleep 2.5" "BENCH_OK" "$cn")"
          [ "${r%%|*}" = "ok" ] && echo 1 >>"$ok_f"
        ) &
        pids+=("$!")
      done
      # Wait until all conc containers from this wave are running
      before_lines="$(wc -l <"$TRACKED_PODMAN_IDS")"
      for _ in $(seq 1 150); do
        cur_lines="$(wc -l <"$TRACKED_PODMAN_IDS")"
        [ "$cur_lines" -ge "$((before_lines + conc))" ] && break
        sleep 0.05
      done
      sleep 0.4
      wave_cids=()
      while read -r wcid; do [ -n "$wcid" ] && wave_cids+=("$wcid"); done < <(tail -n "$conc" "$TRACKED_PODMAN_IDS")
      running_before=0
      cg_sum=0
      for wcid in "${wave_cids[@]:-}"; do
        [ -z "$wcid" ] && continue
        st_r="$(podman inspect -f '{{.State.Running}}|{{.State.Pid}}' "$wcid" 2>/dev/null || echo "false|0")"
        if [ "${st_r%%|*}" = "true" ]; then
          running_before=$((running_before + 1))
          wpid="${st_r#*|}"
          wcg="$(awk -F'::' '$1=="0"{sub(/^\//,"",$2); print "/sys/fs/cgroup/"$2}' "/proc/$wpid/cgroup" 2>/dev/null || true)"
          [ -n "$wcg" ] && { echo "$wcg" >>"$TRACKED_CGROUPS"; cg_sum=$((cg_sum + $(read_int_file "$wcg/memory.current"))); }
        fi
      done
      IFS='|' read -r rss_kb pss_kb <<<"$(podman_tree_mem_kb "$PODMAN_PID" "${wave_cids[@]:-}")"
      running_after=0
      for wcid in "${wave_cids[@]:-}"; do
        [ -z "$wcid" ] && continue
        [ "$(podman inspect -f '{{.State.Running}}' "$wcid" 2>/dev/null || echo false)" = "true" ] && running_after=$((running_after + 1))
      done
      overlap="false"; [ "$running_before" -eq "$conc" ] && [ "$running_after" -eq "$conc" ] && overlap="true"
      for p in "${pids[@]}"; do wait "$p" || true; done
      t1="$(mono_ns)"
      ok_cnt="$(wc -l <"$ok_f")"
      el_ms="$(ns_to_ms "$t0" "$t1")"
      jps="$(awk -v ok="$ok_cnt" -v ms="$el_ms" 'BEGIN { if (ms>0) printf "%.2f", (ok*1000)/ms; else print "null" }')"
      echo "$conc,podman_service,$tr,$conc,$ok_cnt,$((conc - ok_cnt)),$el_ms,$jps,$overlap,$(kb_to_mib "$rss_kb"),$(kb_to_mib "$pss_kb"),$(awk -v b="$cg_sum" 'BEGIN{printf "%.2f",b/1048576}')" >>"$BURST_CSV"
    fi
  done
done

# ── 6. Tracked Leftovers (Before / After Recovery) & Write Evidence ──────────
echo "[6/6] Recording tracked leftovers and generating offline-regenerable report..."
cleanup_services
sleep 0.3
BEFORE_LO="$(record_leftovers_snapshot)"
if [ "$HAS_PODMAN" -eq 1 ] && [ -s "$TRACKED_PODMAN_IDS" ]; then
  while read -r cid; do
    [ -z "$cid" ] && continue
    podman container exists "$cid" 2>/dev/null && podman rm -f "$cid" >/dev/null 2>&1 || true
  done < <(sort -u "$TRACKED_PODMAN_IDS")
fi
AFTER_LO="$(record_leftovers_snapshot)"
jq -nc --argjson b "$BEFORE_LO" --argjson a "$AFTER_LO" '{before_recovery:$b, after_recovery:$a}' >"$RUN_DIR/leftovers.json"

ENGINES_JSON="$(jq -nc \
  --arg sver "$SILO_VER" --arg salp "$SILO_ALPINE" --argjson sc "$SILO_CACHE_OK" \
  --argjson srss "$SILO_IDLE_RSS_KB" --argjson spss "$SILO_IDLE_PSS_KB" \
  --arg pver "$PODMAN_VER" --arg palp "$PODMAN_ALPINE" --arg pdrv "$PODMAN_DRIVER" --argjson pc "$PODMAN_CACHE_OK" \
  --argjson prss "$PODMAN_IDLE_RSS_KB" --argjson ppss "$PODMAN_IDLE_PSS_KB" \
  --arg pimg "$PODMAN_IMAGE" --argjson hasp "$HAS_PODMAN" \
  '{
    silo: {version:$sver, alpine_release:$salp, storage_driver:"overlayfs (kernel)", cache_verified:$sc, idle_server_rss_kib:$srss, idle_server_pss_kib:$spss, note:"cached"},
    podman: {version:$pver, alpine_release:$palp, storage_driver:$pdrv, cache_verified:$pc, idle_server_rss_kib:(if $hasp==1 then $prss else null end), idle_server_pss_kib:(if $hasp==1 then $ppss else null end), note:(if $hasp==1 then ("cached ("+$pimg+")") else "skipped (missing or image not pre-pulled)" end)}
  }')"

jq -nc \
  --arg ts "$TIMESTAMP_UTC" --arg sha "$GIT_FULL_SHA" --argjson dirty "$GIT_DIRTY" --argjson dfiles "$DIRTY_JSON" \
  --arg bpath "$BIN_REAL" --argjson bsz "$BIN_BYTES" --arg bsha "$BIN_SHA" --arg blink "$BIN_LINK" \
  --arg gover "$GO_VER" --argjson bflags "$BUILD_FLAGS_JSON" \
  --arg kern "$KERNEL" --arg arch "$ARCH" --arg cpu "$CPU_MODEL" --argjson vcpus "$VCPUS" --argjson ram "$HOST_RAM_GIB" \
  --argjson seed "$SEED" --argjson wu "$WARMUP" --argjson runs "$RUNS" \
  --argjson mm "$MEM_MIB" --argjson mb "$MEM_BYTES" --argjson pids "$PIDS_LIMIT" --argjson cpus "$CPUS_LIMIT" --arg cmax "$CPU_MAX_STR" \
  --argjson engines "$ENGINES_JSON" --argjson lchk "$LIMIT_CHECKS_JSON" \
  --argjson exp "$([ -n "$EXPECTED_SHA" ] && printf '"%s"' "$EXPECTED_SHA" || echo null)" \
  --argjson csha "$CLI_LATEST_SHA" --argjson xmis "$XCHK_MISMATCH" --arg xnote "$XCHK_NOTE" \
  '{
    suite:"api", timestamp_utc:$ts, git_commit_full:$sha, git_dirty:$dirty, git_dirty_files:$dfiles,
    binary_path:$bpath, binary_size_bytes:$bsz, binary_sha256:$bsha, binary_link_type:$blink,
    go_version:$gover, build_flags:$bflags,
    kernel:$kern, arch:$arch, cpu_model:$cpu, cpu_count:$vcpus, mem_total_gib:$ram,
    seed:$seed, warmup:$wu, runs:$runs,
    limits:{memory_mib:$mm, memory_bytes:$mb, pids:$pids, cpus:$cpus, cpu_max:$cmax, network:"isolated"},
    engines:$engines, limit_checks:$lchk,
    cross_suite_sha_check:{expected_sha256:$exp, cli_latest_sha256:$csha, mismatch:$xmis, note:$xnote}
  }' >"$RUN_DIR/metadata.json"

write_report_from_run_dir "$RUN_DIR"
echo "Done! Run directory: $RUN_DIR"
if [ "$XCHK_MISMATCH" = "true" ]; then
  echo "[WARN] Binary SHA-256 mismatch: $XCHK_NOTE" >&2
fi
