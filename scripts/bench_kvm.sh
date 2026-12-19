#!/usr/bin/env bash
set -euo pipefail

# Silo vs. KVM/QEMU Bare-Metal Benchmark Harness (v2 — audit-hardened, Pure Bash + perl + jq + awk)
# Fixes the v1 `-append` word-splitting bug by passing real Bash arrays directly to QEMU.
# Writes every run to a unique immutable directory under docs/benchmarks/runs/kvm-*/.
# Preserves historical docs/benchmarks/kvm.{md,csv}.
#
# Usage:
#   ./scripts/bench_kvm.sh
#   ./scripts/bench_kvm.sh --smoke
#   ./scripts/bench_kvm.sh --regen docs/benchmarks/runs/kvm-...
#
# Key env overrides:
#   SILO_BIN=./silo                        KVM_RUNS=100                 KVM_WARMUP=5
#   KVM_SEED=20261219                      KVM_IDLE_TRIALS=3            KVM_BURST_TRIALS=3
#   KVM_CONCURRENCY_LEVELS="1 5 10"        KVM_MEM_MIB=64               KVM_PIDS=50
#   KVM_CPUS=1                             KVM_TIMEOUT_SEC=20           KVM_RUN_COLD=0
#   KVM_KERNEL=/path/vmlinuz-virt          KVM_INITRD_FAST=/path.gz     KVM_CACHE_DIR=$HOME/.cache/silo-kvm-bench
#   EXPECTED_SILO_SHA256=""                BENCH_OUT_DIR=docs/benchmarks

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
CACHE_DIR="${KVM_CACHE_DIR:-$HOME/.cache/silo-kvm-bench}"
REGEN_DIR=""
EXPECTED_SHA="${EXPECTED_SILO_SHA256:-}"
SMOKE_MODE=0

while [ $# -gt 0 ]; do
  case "$1" in
    --smoke)
      SMOKE_MODE=1
      shift
      ;;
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
      echo "Usage: $0 [--smoke] [--regen <run_dir>] [--expected-sha256 <hex>]"
      exit 0
      ;;
    *)
      echo "[ERROR] Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

for tool in awk date stat mktemp cpio gzip curl timeout jq perl sha256sum; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "[ERROR] Required tool not found: $tool" >&2
    exit 1
  fi
done

if [ "$SMOKE_MODE" -eq 1 ]; then
  RUNS="${KVM_RUNS:-5}"
  WARMUP="${KVM_WARMUP:-1}"
  IDLE_TRIALS="${KVM_IDLE_TRIALS:-1}"
  BURST_TRIALS="${KVM_BURST_TRIALS:-1}"
  CONC_LEVELS="${KVM_CONCURRENCY_LEVELS:-1 2}"
else
  RUNS="${KVM_RUNS:-100}"
  WARMUP="${KVM_WARMUP:-5}"
  IDLE_TRIALS="${KVM_IDLE_TRIALS:-3}"
  BURST_TRIALS="${KVM_BURST_TRIALS:-3}"
  CONC_LEVELS="${KVM_CONCURRENCY_LEVELS:-1 5 10}"
fi
SEED="${KVM_SEED:-20261219}"
MEM_MIB="${KVM_MEM_MIB:-64}"
MEM_BYTES=$((MEM_MIB * 1024 * 1024))
PIDS_LIMIT="${KVM_PIDS:-50}"
CPUS_LIMIT="${KVM_CPUS:-1}"
CPU_QUOTA_US="$(awk -v c="$CPUS_LIMIT" 'BEGIN { q=int(c*100000); if (q<1000) q=1000; print q }')"
CPU_MAX_STR="${CPU_QUOTA_US} 100000"
TIMEOUT_SEC="${KVM_TIMEOUT_SEC:-20}"
RUN_COLD="${KVM_RUN_COLD:-0}"
ALPINE_BRANCH="${KVM_ALPINE_BRANCH:-v3.21}"
EXPECTED_SHA="$(printf '%s' "$EXPECTED_SHA" | tr '[:upper:]' '[:lower:]')"
READY_MARKER="BENCH_READY"

mono_ns() {
  perl -MTime::HiRes=clock_gettime,CLOCK_MONOTONIC -e 'printf "%d\n", clock_gettime(CLOCK_MONOTONIC) * 1e9'
}
ns_to_ms() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.3f\n", (b - a) / 1000000 }'; }
kb_to_mib() { awk -v k="$1" 'BEGIN { printf "%.2f", k / 1024 }'; }
read_smaps_pss_kb() { awk '$1=="Pss:" { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/smaps_rollup" 2>/dev/null || echo 0; }
read_int_file() { awk '{print $1+0; exit}' "$1" 2>/dev/null || echo 0; }
read_str_file() { tr -d '\r\n' <"$1" 2>/dev/null || true; }
read_memavail_kb() { awk '$1=="MemAvailable:" { print $2; exit }' /proc/meminfo 2>/dev/null || echo 0; }
read_netns() { readlink "/proc/$1/ns/net" 2>/dev/null || true; }

# R7 linear interpolation; suppresses P99 below 1,000 valid samples; emits "null" for missing data.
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
  work_tmp="$(mktemp -d -t silo-kvm-regen-XXXXXX)"
  echo "phase_group,workload,metric,attempts,valid_ok,failures,timeouts,failure_rate_pct,min_ms,mean_ms,p50_ms,p95_ms,p99_ms,max_ms,stddev_ms" >"$sum_f"

  local keys_f="$work_tmp/keys.txt"
  awk -F',' 'NR>1 { print $2 "|" $3 }' "$att_f" | sort -u >"$keys_f"

  local table_rows=""
  while IFS='|' read -r grp wl; do
    [ -z "$wl" ] && continue
    for metric_col in "boot_to_ready:6" "full_exit:7"; do
      local mname="${metric_col%%:*}"
      local cidx="${metric_col#*:}"
      local ok_vals="$work_tmp/ok.txt"
      : >"$ok_vals"
      local counts
      counts="$(awk -F',' -v g="$grp" -v w="$wl" -v c="$cidx" -v out="$ok_vals" '
        NR>1 && $2==g && $3==w {
          tot++
          if ($5=="ok" && $c!="null" && $c!="") { ok++; print $c >> out }
          else if ($5=="timeout") { to++ }
        }
        END { printf "%d|%d|%d\n", tot+0, ok+0, to+0 }
      ' "$att_f")"
      local tot ok to fail rate
      IFS='|' read -r tot ok to <<<"$counts"
      fail=$((tot - ok))
      rate="$(awk -v f="$fail" -v t="$tot" 'BEGIN { if (t>0) printf "%.2f", (f/t)*100; else print "null" }')"
      local st n_ok min_v mean_v p50_v p95_v p99_v max_v sd_v
      st="$(calc_stats_file "$ok_vals")"
      IFS='|' read -r n_ok min_v mean_v p50_v p95_v p99_v max_v sd_v <<<"$st"
      echo "$grp,$wl,$mname,$tot,$ok,$fail,$to,$rate,$min_v,$mean_v,$p50_v,$p95_v,$p99_v,$max_v,$sd_v" >>"$sum_f"
      local p99_label="$p99_v"
      if [ "$p99_v" = "null" ]; then
        if [ "$ok" -gt 0 ] && [ "$ok" -lt 1000 ]; then
          p99_label="null (n<1000)"
        else
          p99_label="null"
        fi
      fi
      table_rows+="$(printf '| `%s` | `%s` | `%s` | %s | %s | %s | %s | %s%% | %s | %s | %s | %s | %s | %s | %s |\n' \
        "$grp" "$wl" "$mname" "$tot" "$ok" "$fail" "$to" "$rate" "$min_v" "$mean_v" "$p50_v" "$p95_v" "$p99_label" "$max_v" "$sd_v")"$'\n'
    done
  done <"$keys_f"

  local m_run_id m_ts m_sha m_dirty m_bin_sha m_bin_sz m_bin_link m_flags m_go m_kernel m_arch m_cpu m_vcpus m_ram m_ksm m_qemu m_seed m_wu m_runs m_mem m_pids m_cpus m_cpumax m_xchk_mis m_xchk_note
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
  m_ksm="$(jq -r '.ksm_run' "$meta_f")"
  m_qemu="$(jq -r '.qemu_version' "$meta_f")"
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
    echo "# Silo vs. KVM/QEMU Bare-Metal Benchmark Report"
    echo ""
    echo "- **Run ID:** \`$m_run_id\`"
    echo "- **Timestamp (UTC):** \`$m_ts\`"
    echo "- **Commit:** \`$m_sha\` (dirty: \`$m_dirty\`)"
    echo "- **Binary SHA-256:** \`$m_bin_sha\` (\`$m_bin_sz\` bytes, \`$m_bin_link\`)"
    echo "- **Build flags:** \`${m_flags:-unknown}\`"
    echo "- **Go:** \`$m_go\`"
    echo "- **Host:** \`$m_kernel\` (\`$m_arch\`), \`$m_cpu\` ($m_vcpus vCPUs), \`${m_ram} GiB\` RAM, KSM=\`$m_ksm\`"
    echo "- **QEMU:** \`$m_qemu\`"
    echo "- **Schedule:** seed \`$m_seed\`, \`$m_wu\` warmups, \`$m_runs\` interleaved attempts per workload"
    echo "- **Parity limits:** \`${m_mem} MiB\`, Silo \`${m_pids}\` PIDs / \`${m_cpus}\` CPU (\`${m_cpumax}\`), QEMU \`-smp 1 -m ${m_mem}M -nic none\`, isolated netns"
    echo ""
    if [ "$m_dirty" = "true" ]; then
      echo "> **Warning:** working tree was dirty."
      echo ""
    fi
    if [ "$m_xchk_mis" = "true" ]; then
      echo "> **Warning (binary mismatch):** $m_xchk_note"
      echo ""
    fi

    echo "## 1. Disk / Artifact Footprint & Verified Guest Metadata"
    echo ""
    echo "| Runtime | Binary | Guest Artifact | Total | Alpine Release |"
    echo "| :--- | ---: | ---: | ---: | :--- |"
    jq -r '.artifacts[] | "| `\(.runtime)` | `\(.binary)` | `\(.guest)` | `\(.total)` | `\(.alpine_release)` |"' "$meta_f"
    echo ""
    echo "| Engine | \`memory.max\` | \`pids.max\` | \`cpu.max\` | Netns Isolated | Pass |"
    echo "| :--- | :--- | :--- | :--- | :--- | :--- |"
    jq -r '.limit_checks | to_entries[] | "| `\(.key)` | `\(.value.memory_max)` | `\(.value.pids_max)` | `\(.value.cpu_max)` | `\(.value.netns_isolated)` | `\(.value.ok)` |"' "$meta_f"
    echo ""

    echo "## 2. Cached Exec Latency (Valid Successes Only, R7 Interpolation, P99 null for n < 1000)"
    echo ""
    echo "| Group | Workload | Metric | Attempts | OK | Fail | Timeout | Fail % | Min | Mean | P50 | P95 | P99 | Max | StdDev |"
    echo "| :--- | :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"
    printf '%s' "$table_rows"
    echo ""

    if [ -f "$mem_f" ]; then
      echo "## 3. Single Active Instance Memory (Deduplicated PID Tree, Verified Ready & Live)"
      echo ""
      echo "| Runtime | Trial | Verified Live | State Reg (ms) | Workload Ready (ms) | Tree \`VmRSS\` (MiB) | Tree \`Pss\` (MiB) | Cgroup \`memory.current\` (KiB) | \`MemAvailable\` Drop (MiB) |"
      echo "| :--- | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: |"
      awk -F',' 'NR>1 { printf "| `%s` | %s | `%s` | %s | %s | %s | %s | %s | %s |\n", $1,$2,$3,$4,$5,$6,$7,$8,$9 }' "$mem_f"
      echo ""
    fi

    if [ -f "$burst_f" ]; then
      echo "## 4. Concurrency Bursts (Throughput = Valid Successes / Elapsed Seconds)"
      echo ""
      echo "| Concurrency | Runtime | Trial | Attempts | OK | Fail | Elapsed (ms) | Jobs/sec | State Reg (ms) | All Ready (ms) | Overlap Verified | Tree \`VmRSS\` (MiB) | Tree \`Pss\` (MiB) | Cgroup Sum (MiB) | \`MemAvailable\` Drop (MiB) |"
      echo "| ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- | ---: | ---: | ---: | ---: |"
      awk -F',' 'NR>1 { printf "| %s | `%s` | %s | %s | %s | %s | %s | %s | %s | %s | `%s` | %s | %s | %s | %s |\n", $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15 }' "$burst_f"
      echo ""
    fi

    echo "## 5. Tracked Resource Leftovers (Before / After Targeted Recovery)"
    echo ""
    echo '```json'
    cat "$lo_f" 2>/dev/null || echo '{}'
    echo '```'
    echo ""
    echo "## 6. Methodology, Fairness & Structural Differences"
    echo ""
    echo "- **Direct argv execution (bugfix vs v1):** QEMU arguments are passed via Bash arrays, preserving `-append \"console=ttyS0 ...\"` as a single argv element."
    echo "- **Hardware virtualization parity:** QEMU runs with \`-enable-kvm -cpu host -nodefaults -no-user-config -nic none -no-reboot\` and direct kernel+initramfs boot (no BIOS/GRUB/disk/DHCP/cloud-init delay)."
    echo "- **Security boundary difference:** KVM/QEMU enforces hardware virtualization with a separate guest Linux kernel (stronger against kernel exploits). Silo shares the host kernel via namespaces, OverlayFS, cgroups v2, dropped capabilities, \`no_new_privs\`, and seccomp-bpf."
    echo "- **Cached vs cold provisioning:** Cached exec trials verify the pre-cached Alpine rootfs/kernel; optional \`KVM_RUN_COLD=1\` measures cold Silo image pull in a fresh isolated \`HOME\`."
    echo "- **Strict validation:** Every trial requires emitting \`$READY_MARKER\` and exiting \`0\`; failure stderr is preserved inside \`attempts.csv\`. Memory is sampled only after verifying readiness and liveness."
    echo "- **Statistical transparency:** \`CLOCK_MONOTONIC\` timing, R7 interpolation, \`P99\` reported as \`null (n<1000)\` when valid samples < 1000, and no missing entries hidden with dashes."
    echo "- **Re-generate offline:** \`./scripts/bench_kvm.sh --regen $rdir\`."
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
if [ ! -e /dev/kvm ] || [ ! -r /dev/kvm ] || [ ! -w /dev/kvm ]; then
  echo "[ERROR] /dev/kvm is missing or not read/writable by $(id -un)." >&2
  echo "        Run on bare metal with KVM enabled (e.g. Fedora potato) and ensure user is in the 'kvm' group." >&2
  exit 1
fi
if ! command -v qemu-system-x86_64 >/dev/null 2>&1; then
  echo "[ERROR] qemu-system-x86_64 not found. Install qemu-system-x86-core." >&2
  exit 1
fi

mkdir -p "$OUT_DIR/runs" "$CACHE_DIR"
TMPDIR_BENCH="$(mktemp -d -t silo-kvm-bench-XXXXXX)"
SILO_RT="$TMPDIR_BENCH/silo-rt"
mkdir -p "$SILO_RT"
TRACKED_PIDS="$TMPDIR_BENCH/tracked_pids.txt"
TRACKED_CGROUPS="$TMPDIR_BENCH/tracked_cgroups.txt"
: >"$TRACKED_PIDS"; : >"$TRACKED_CGROUPS"

cleanup() {
  rm -rf "$TMPDIR_BENCH"
}
trap cleanup EXIT

# Deduplicated VmRSS and PSS across root PIDs and all descendants (single /proc snapshot)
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

record_leftovers_snapshot() {
  local alive_pids=()
  while read -r p; do
    [ -z "$p" ] && continue
    kill -0 "$p" 2>/dev/null && alive_pids+=("$p")
  done < <(sort -u "$TRACKED_PIDS")
  local alive_cgs=()
  while read -r c; do
    [ -z "$c" ] && continue
    [ -d "$c" ] && alive_cgs+=("$c")
  done < <(sort -u "$TRACKED_CGROUPS")
  local st_left="[]"
  [ -d "$SILO_RT/state" ] && st_left="$(find "$SILO_RT/state" -maxdepth 1 -type f -printf '%f\n' | sort | jq -R . | jq -s .)"
  local inst_left="[]"
  [ -d "$SILO_RT/instances" ] && inst_left="$(find "$SILO_RT/instances" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort | jq -R . | jq -s .)"
  jq -nc \
    --argjson pids "$(printf '%s\n' "${alive_pids[@]:-}" | sed '/^$/d' | jq -R . | jq -s .)" \
    --argjson cgs "$(printf '%s\n' "${alive_cgs[@]:-}" | sed '/^$/d' | jq -R . | jq -s .)" \
    --argjson st "$st_left" \
    --argjson inst "$inst_left" \
    '{tracked_pids:$pids, cgroups:$cgs, silo_state_files:$st, silo_instance_dirs:$inst}'
}

# Build exact QEMU argv into global array QEMU_ARGS (never echo/word-split!)
build_qemu_args() {
  local machine="$1"
  local initrd="$2"
  if [ "$machine" = "microvm" ]; then
    QEMU_ARGS=(
      qemu-system-x86_64 -enable-kvm -cpu host
      -machine "microvm,accel=kvm,pit=off,pic=off,rtc=off"
      -m "${MEM_MIB}M" -smp 1 -nodefaults -no-user-config
      -display none -serial stdio -no-reboot
      -kernel "$KERNEL_PATH" -initrd "$initrd" -nic none
      -append "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init reboot=t"
    )
  else
    QEMU_ARGS=(
      qemu-system-x86_64 -enable-kvm -cpu host
      -machine "q35,accel=kvm"
      -m "${MEM_MIB}M" -smp 1 -nodefaults -no-user-config
      -display none -serial stdio -no-reboot
      -kernel "$KERNEL_PATH" -initrd "$initrd" -nic none
      -append "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init"
    )
  fi
}

# ── 1. Prepare Artifacts & Verify Versions/Limits ────────────────────────────
echo "[1/6] Preparing Alpine virt kernel, tiny initramfs & verifying Silo cache..."

SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "true" >/dev/null 2>&1
SILO_ALPINE="$(SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "cat /etc/alpine-release" 2>/dev/null | tr -d '\r\n' || echo "unknown")"

KERNEL_PATH="${KVM_KERNEL:-$CACHE_DIR/vmlinuz-virt}"
if [ ! -f "$KERNEL_PATH" ]; then
  KERNEL_URL="https://dl-cdn.alpinelinux.org/alpine/${ALPINE_BRANCH}/releases/x86_64/netboot/vmlinuz-virt"
  echo "  Downloading Alpine virt kernel from $KERNEL_URL ..."
  curl -fSL "$KERNEL_URL" -o "$KERNEL_PATH.tmp"
  mv "$KERNEL_PATH.tmp" "$KERNEL_PATH"
fi

build_tiny_initrd() {
  local out_path="$1"
  local sleep_secs="$2"
  local alpine_rootfs="$HOME/.silo/images/alpine/rootfs"
  if [ ! -x "$alpine_rootfs/bin/busybox" ]; then
    echo "[ERROR] Expected Alpine busybox at $alpine_rootfs/bin/busybox" >&2
    exit 1
  fi
  local stage="$TMPDIR_BENCH/initrd-stage-$sleep_secs"
  mkdir -p "$stage/bin" "$stage/dev" "$stage/proc" "$stage/sys" "$stage/etc"
  cp -a "$alpine_rootfs/bin/busybox" "$stage/bin/busybox"
  [ -f "$alpine_rootfs/etc/alpine-release" ] && cp -a "$alpine_rootfs/etc/alpine-release" "$stage/etc/alpine-release"
  if [ -d "$alpine_rootfs/lib" ]; then
    mkdir -p "$stage/lib"
    cp -a "$alpine_rootfs/lib/ld-musl-"* "$stage/lib/" 2>/dev/null || true
  fi
  for app in sh echo sleep poweroff mount cat; do
    ln -sf /bin/busybox "$stage/bin/$app"
  done
  cat >"$stage/init" <<EOF
#!/bin/sh
mount -t proc proc /proc 2>/dev/null || true
mount -t sysfs sysfs /sys 2>/dev/null || true
mount -t devtmpfs devtmpfs /dev 2>/dev/null || true
[ -f /etc/alpine-release ] && echo "ALPINE_RELEASE=\$(cat /etc/alpine-release)"
echo $READY_MARKER
EOF
  if [ "$sleep_secs" -gt 0 ]; then
    echo "sleep $sleep_secs" >>"$stage/init"
  fi
  echo "poweroff -f" >>"$stage/init"
  chmod 0755 "$stage/init"
  ( cd "$stage" && find . -print0 | cpio --null -o --format=newc 2>/dev/null | gzip -1 >"$out_path.tmp" )
  mv "$out_path.tmp" "$out_path"
}

INITRD_FAST="${KVM_INITRD_FAST:-$CACHE_DIR/bench-initrd-fast.cpio.gz}"
INITRD_SLEEP="$CACHE_DIR/bench-initrd-sleep.cpio.gz"
if [ -z "${KVM_INITRD_FAST:-}" ]; then
  build_tiny_initrd "$INITRD_FAST" 0
fi
build_tiny_initrd "$INITRD_SLEEP" 4

HAS_MICROVM=0
if qemu-system-x86_64 -machine microvm,help >/dev/null 2>&1; then
  HAS_MICROVM=1
fi

# Verify QEMU boots cleanly ONCE before timing so silent config errors fail loudly!
# Use </dev/null and temp-file capture (QEMU -serial stdio can misbehave when stdin is a TTY or stdout is a cmdsub pipe).
# Also verify guest Alpine version from inside the QEMU initramfs.
echo "  Running QEMU q35 preflight smoke check..."
build_qemu_args q35 "$INITRD_FAST"
qtest_file="$TMPDIR_BENCH/qtest-q35.out"
set +e
timeout 20 "${QEMU_ARGS[@]}" </dev/null >"$qtest_file" 2>&1
qtest_rc=$?
set -e
qtest_out="$(tr -d '\r' <"$qtest_file")"
if [ "$qtest_rc" -ne 0 ] || [[ "$qtest_out" != *"$READY_MARKER"* ]]; then
  echo "[ERROR] QEMU q35 self-test failed before benchmarking (rc=$qtest_rc):" >&2
  printf '%s\n' "$qtest_out" >&2
  exit 1
fi
QEMU_ALPINE="$(printf '%s\n' "$qtest_out" | awk '/^ALPINE_RELEASE=/{sub(/^ALPINE_RELEASE=/,""); print; exit}' | tr -d '\r\n')"
[ -z "$QEMU_ALPINE" ] && QEMU_ALPINE="unknown"
echo "  ✓ q35 booted and emitted $READY_MARKER (alpine=$QEMU_ALPINE)"
if [ "$HAS_MICROVM" -eq 1 ]; then
  echo "  Running QEMU microvm preflight smoke check..."
  build_qemu_args microvm "$INITRD_FAST"
  mtest_file="$TMPDIR_BENCH/qtest-microvm.out"
  set +e
  timeout 20 "${QEMU_ARGS[@]}" </dev/null >"$mtest_file" 2>&1
  mtest_rc=$?
  set -e
  mtest_out="$(tr -d '\r' <"$mtest_file")"
  if [ "$mtest_rc" -ne 0 ] || [[ "$mtest_out" != *"$READY_MARKER"* ]]; then
    echo "[WARN] QEMU microvm self-test failed (rc=$mtest_rc); disabling microvm rows. Output:" >&2
    printf '%s\n' "$mtest_out" >&2
    HAS_MICROVM=0
  else
    echo "  ✓ microvm booted and emitted $READY_MARKER"
  fi
fi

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
KSM_RUN="$(cat /sys/kernel/mm/ksm/run 2>/dev/null || echo "n/a")"
QEMU_VER="$(qemu-system-x86_64 --version | head -n1)"
QEMU_BIN="$(command -v qemu-system-x86_64)"
QEMU_BIN_MIB="$(awk -v b="$(stat -c%s "$QEMU_BIN")" 'BEGIN{printf "%.2f", b/1048576}')"
SILO_BIN_MIB="$(awk -v b="$BIN_BYTES" 'BEGIN{printf "%.2f", b/1048576}')"
SILO_ROOTFS_MIB="$(du -sm "$HOME/.silo/images/alpine/rootfs" | awk '{print $1}')"
KERN_MIB="$(awk -v b="$(stat -c%s "$KERNEL_PATH")" 'BEGIN{printf "%.2f", b/1048576}')"
INITRD_MIB="$(awk -v b="$(stat -c%s "$INITRD_FAST")" 'BEGIN{printf "%.2f", b/1048576}')"
HOST_NETNS="$(read_netns $$)"

XCHK_MISMATCH="false"; XCHK_NOTE=""; CLI_LATEST_SHA="null"
if [ -n "$EXPECTED_SHA" ] && [ "$BIN_SHA" != "$EXPECTED_SHA" ]; then
  XCHK_MISMATCH="true"
  XCHK_NOTE="Expected SHA-256 ${EXPECTED_SHA:0:16}... != binary ${BIN_SHA:0:16}..."
fi
CLI_META="$(find "$OUT_DIR/runs" -maxdepth 2 -path '*/cli-*/metadata.json' 2>/dev/null | sort | tail -n1 || true)"
if [ -n "$CLI_META" ] && [ -f "$CLI_META" ]; then
  csha="$(jq -r '.binary_sha256 // empty' "$CLI_META")"
  if [ -n "$csha" ]; then
    CLI_LATEST_SHA="\"$csha\""
    if [ "$csha" != "$BIN_SHA" ]; then
      XCHK_MISMATCH="true"
      XCHK_NOTE="${XCHK_NOTE:+$XCHK_NOTE; }Latest CLI run used SHA-256 ${csha:0:16}..."
    fi
  fi
fi

RAND_SUFFIX="$(perl -e 'printf "%06x", int(rand(0xffffff))')"
RUN_ID="kvm-$(date -u +%Y%m%dT%H%M%SZ)-${GIT_SHORT_SHA}-${RAND_SUFFIX}"
RUN_DIR="$OUT_DIR/runs/$RUN_ID"
mkdir -p "$RUN_DIR"

# Verify Silo effective cgroup limits + netns isolation
echo "[2/6] Verifying Silo effective cgroup v2 & netns limits..."
SILO_LIM_JSON='{"memory_max":null,"pids_max":null,"cpu_max":null,"netns_isolated":false,"ok":false}'
SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" -t 10s /bin/sh -c "sleep 2" >/dev/null 2>&1 &
chk_p=$!
echo "$chk_p" >>"$TRACKED_PIDS"
sf=""
for _ in $(seq 1 80); do
  sf="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | head -n1 || true)"
  [ -n "$sf" ] && break
  sleep 0.03
done
if [ -n "$sf" ]; then
  cpid="$(jq -r '.pid // 0' "$sf")"
  cg="$(jq -r '.cgroup_dir // ""' "$sf")"
  [ "$cpid" -gt 0 ] && echo "$cpid" >>"$TRACKED_PIDS"
  [ -n "$cg" ] && echo "$cg" >>"$TRACKED_CGROUPS"
  mm="$(read_str_file "$cg/memory.max")"; pm="$(read_str_file "$cg/pids.max")"; cm="$(read_str_file "$cg/cpu.max")"
  nns="$(read_netns "$cpid")"
  iso="false"; [ -n "$nns" ] && [ "$nns" != "$HOST_NETNS" ] && iso="true"
  ok="false"; [ "$mm" = "$MEM_BYTES" ] && [ "$pm" = "$PIDS_LIMIT" ] && [ "$cm" = "$CPU_MAX_STR" ] && [ "$iso" = "true" ] && ok="true"
  SILO_LIM_JSON="$(jq -nc --arg mm "$mm" --arg pm "$pm" --arg cm "$cm" --argjson iso "$iso" --argjson ok "$ok" '{memory_max:$mm,pids_max:$pm,cpu_max:$cm,netns_isolated:$iso,ok:$ok}')"
fi
wait "$chk_p" 2>/dev/null || true

# Helper: run one attempt, time boot-to-marker & full exit with CLOCK_MONOTONIC, capture stderr on fail
run_exec_attempt() {
  local err_f="$TMPDIR_BENCH/attempt.err"
  local ts_f="$TMPDIR_BENCH/attempt.ts"
  : >"$err_f"; : >"$ts_f"
  local t0 t_ready t_exit rc saw=0
  t0="$(mono_ns)"
  set +e
  timeout "$TIMEOUT_SEC" "$@" </dev/null 2>"$err_f" | {
    while IFS= read -r line; do
      line="${line%$'\r'}"
      if [ "$saw" -eq 0 ] && [[ "$line" == *"$READY_MARKER"* ]]; then
        saw=1
        mono_ns >"$ts_f"
      fi
    done
  }
  local p_rc=("${PIPESTATUS[@]}")
  set -e
  t_exit="$(mono_ns)"
  rc="${p_rc[0]}"
  local rsn="" st="ok"
  if [ "$rc" -eq 124 ]; then
    st="timeout"; rsn="timeout"
  elif [ "$rc" -ne 0 ]; then
    st="fail"; rsn="$(tr '\n,' '  ' <"$err_f" | head -c 80)"; [ -z "$rsn" ] && rsn="exit_${rc}"
  elif [ ! -s "$ts_f" ]; then
    st="fail"; rsn="missing_marker"
  fi
  if [ "$st" = "ok" ]; then
    t_ready="$(cat "$ts_f")"
    echo "ok|$rc|$(ns_to_ms "$t0" "$t_ready")|$(ns_to_ms "$t0" "$t_exit")|"
  else
    echo "$st|$rc|null|$(ns_to_ms "$t0" "$t_exit")|$rsn"
  fi
}

# ── 3. Warmups & Seeded Interleaved Exec Latency ─────────────────────────────
echo "[3/6] Running warmups ($WARMUP) and seeded interleaved attempts (runs=$RUNS, seed=$SEED)..."
ATTEMPTS_CSV="$RUN_DIR/attempts.csv"
echo "order,phase_group,workload,attempt,status,boot_to_ready_ms,full_exit_ms,exit_code,reason" >"$ATTEMPTS_CSV"

for _ in $(seq 1 "$WARMUP"); do
  SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "echo $READY_MARKER" </dev/null >/dev/null 2>&1 || true
  build_qemu_args q35 "$INITRD_FAST"; timeout "$TIMEOUT_SEC" "${QEMU_ARGS[@]}" </dev/null >/dev/null 2>&1 || true
  if [ "$HAS_MICROVM" -eq 1 ]; then
    build_qemu_args microvm "$INITRD_FAST"; timeout "$TIMEOUT_SEC" "${QEMU_ARGS[@]}" </dev/null >/dev/null 2>&1 || true
  fi
done

WORKLOADS=("silo_alpine" "qemu_kvm_q35")
[ "$HAS_MICROVM" -eq 1 ] && WORKLOADS+=("qemu_kvm_microvm")
SCHEDULE_FILE="$TMPDIR_BENCH/schedule.txt"
{
  for wl in "${WORKLOADS[@]}"; do
    for a in $(seq 1 "$RUNS"); do echo "$wl|$a"; done
  done
} | awk -v seed="$SEED" 'BEGIN{srand(seed)} { printf "%.12f\t%s\n", rand(), $0 }' | sort -n | cut -f2 >"$SCHEDULE_FILE"

order_idx=0
while IFS='|' read -r wl att; do
  order_idx=$((order_idx + 1))
  res=""
  case "$wl" in
    silo_alpine)
      res="$(SILO_RUNTIME_DIR="$SILO_RT" run_exec_attempt "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "echo $READY_MARKER")"
      ;;
    qemu_kvm_q35)
      build_qemu_args q35 "$INITRD_FAST"
      res="$(run_exec_attempt "${QEMU_ARGS[@]}")"
      ;;
    qemu_kvm_microvm)
      build_qemu_args microvm "$INITRD_FAST"
      res="$(run_exec_attempt "${QEMU_ARGS[@]}")"
      ;;
  esac
  IFS='|' read -r st rc br fe rsn <<<"$res"
  echo "$order_idx,cached_exec,$wl,$att,$st,$br,$fe,$rc,$rsn" >>"$ATTEMPTS_CSV"
done <"$SCHEDULE_FILE"

# Optional cold Silo image pull in fresh isolated HOME
if [ "$RUN_COLD" = "1" ]; then
  cold_home="$(mktemp -d -t silo-kvm-cold-home-XXXXXX)"
  cold_rt="$(mktemp -d -t silo-kvm-cold-rt-XXXXXX)"
  res="$(env -u SUDO_USER HOME="$cold_home" SILO_RUNTIME_DIR="$cold_rt" run_exec_attempt "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" /bin/sh -c "echo $READY_MARKER")"
  IFS='|' read -r st rc br fe rsn <<<"$res"
  order_idx=$((order_idx + 1))
  echo "$order_idx,cold_provision,silo_alpine_cold_pull,1,$st,$br,$fe,$rc,$rsn" >>"$ATTEMPTS_CSV"
  rm -rf "$cold_home" "$cold_rt"
fi

# ── 4. Single Active Instance Memory (Verified Ready & Live) ─────────────────
echo "[4/6] Measuring single active instance memory ($IDLE_TRIALS trials)..."
MEM_CSV="$RUN_DIR/memory.csv"
echo "runtime,trial,verified_live,state_registration_ms,workload_readiness_ms,tree_rss_mib,tree_pss_mib,cgroup_current_kib,memavail_drop_mib" >"$MEM_CSV"

measure_one_idle() {
  local rt="$1"; local tr="$2"; local is_silo="$3"; shift 3
  local out_f="$TMPDIR_BENCH/idle-$rt-$tr.out"
  : >"$out_f"
  local before after t0 t_ready="" t_state="null" pid rss pss cg_cur="null" alive="false"
  before="$(read_memavail_kb)"
  t0="$(mono_ns)"
  "$@" </dev/null >"$out_f" 2>/dev/null &
  pid=$!
  echo "$pid" >>"$TRACKED_PIDS"
  local cpid=0 cg=""
  for _ in $(seq 1 120); do
    if [ "$is_silo" -eq 1 ] && [ "$t_state" = "null" ]; then
      local sf
      sf="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | head -n1 || true)"
      if [ -n "$sf" ]; then
        t_state="$(ns_to_ms "$t0" "$(mono_ns)")"
        cpid="$(jq -r '.pid // 0' "$sf")"
        cg="$(jq -r '.cgroup_dir // ""' "$sf")"
        [ "$cpid" -gt 0 ] && echo "$cpid" >>"$TRACKED_PIDS"
        [ -n "$cg" ] && echo "$cg" >>"$TRACKED_CGROUPS"
      fi
    fi
    if [ -z "$t_ready" ] && grep -q "$READY_MARKER" "$out_f" 2>/dev/null; then
      t_ready="$(ns_to_ms "$t0" "$(mono_ns)")"
    fi
    if [ -n "$t_ready" ] && { [ "$is_silo" -eq 0 ] || [ "$t_state" != "null" ]; }; then
      break
    fi
    sleep 0.02
  done
  sleep 0.6
  after="$(read_memavail_kb)"
  if kill -0 "$pid" 2>/dev/null && grep -q "$READY_MARKER" "$out_f" 2>/dev/null; then
    alive="true"
  fi
  local roots=("$pid")
  [ "$cpid" -gt 0 ] && roots+=("$cpid")
  IFS='|' read -r rss pss <<<"$(tree_mem_kb "${roots[@]}")"
  if [ "$is_silo" -eq 1 ] && [ -n "$cg" ]; then
    cg_cur="$(awk -v b="$(read_int_file "$cg/memory.current")" 'BEGIN{printf "%.1f", b/1024}')"
  fi
  wait "$pid" 2>/dev/null || alive="false"
  local drop_mib
  drop_mib="$(kb_to_mib "$((before - after))")"
  [ -z "$t_ready" ] && t_ready="null"
  echo "$rt,$tr,$alive,$t_state,$t_ready,$(kb_to_mib "$rss"),$(kb_to_mib "$pss"),$cg_cur,$drop_mib" >>"$MEM_CSV"
}

for tr in $(seq 1 "$IDLE_TRIALS"); do
  SILO_RUNTIME_DIR="$SILO_RT" measure_one_idle silo_alpine "$tr" 1 \
    "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" -t 15s /bin/sh -c "echo $READY_MARKER; sleep 4"
  build_qemu_args q35 "$INITRD_SLEEP"
  measure_one_idle qemu_kvm_q35 "$tr" 0 "${QEMU_ARGS[@]}"
  if [ "$HAS_MICROVM" -eq 1 ]; then
    build_qemu_args microvm "$INITRD_SLEEP"
    measure_one_idle qemu_kvm_microvm "$tr" 0 "${QEMU_ARGS[@]}"
  fi
done

# ── 5. Concurrency Bursts (Honest Throughput + Verified Overlap) ─────────────
echo "[5/6] Measuring concurrency bursts ($CONC_LEVELS, $BURST_TRIALS trials each)..."
BURST_CSV="$RUN_DIR/bursts.csv"
echo "concurrency,runtime,trial,attempts,successes,failures,elapsed_ms,jobs_per_sec,state_registration_ms,workload_readiness_ms,verified_overlap,tree_rss_mib,tree_pss_mib,cgroup_sum_mib,memavail_drop_mib" >"$BURST_CSV"

measure_burst_wave() {
  local conc="$1"; local rt="$2"; local tr="$3"; local is_silo="$4"; shift 4
  local before after t0 t1 t_state="null" t_ready="null" pids=() outs=()
  before="$(read_memavail_kb)"
  t0="$(mono_ns)"
  for j in $(seq 1 "$conc"); do
    local of="$TMPDIR_BENCH/bw-$rt-$conc-$tr-$j.out"
    : >"$of"
    outs+=("$of")
    "$@" </dev/null >"$of" 2>/dev/null &
    local p=$!
    pids+=("$p")
    echo "$p" >>"$TRACKED_PIDS"
  done
  local ready_cnt=0
  for _ in $(seq 1 200); do
    if [ "$is_silo" -eq 1 ] && [ "$t_state" = "null" ]; then
      local st_n
      st_n="$(find "$SILO_RT/state" -maxdepth 1 -name 'state-*.json' 2>/dev/null | wc -l)"
      [ "$st_n" -ge "$conc" ] && t_state="$(ns_to_ms "$t0" "$(mono_ns)")"
    fi
    ready_cnt=0
    for of in "${outs[@]}"; do
      grep -q "$READY_MARKER" "$of" 2>/dev/null && ready_cnt=$((ready_cnt + 1))
    done
    if [ "$ready_cnt" -ge "$conc" ]; then
      t_ready="$(ns_to_ms "$t0" "$(mono_ns)")"
      break
    fi
    sleep 0.03
  done
  local live_before=0
  for p in "${pids[@]}"; do kill -0 "$p" 2>/dev/null && live_before=$((live_before + 1)); done
  local roots=("${pids[@]}")
  local cg_sum=0
  if [ "$is_silo" -eq 1 ] && [ -d "$SILO_RT/state" ]; then
    for sf in "$SILO_RT/state"/state-*.json; do
      [ -f "$sf" ] || continue
      local cpid cg
      cpid="$(jq -r '.pid // 0' "$sf")"
      cg="$(jq -r '.cgroup_dir // ""' "$sf")"
      [ "$cpid" -gt 0 ] && { roots+=("$cpid"); echo "$cpid" >>"$TRACKED_PIDS"; }
      [ -n "$cg" ] && { echo "$cg" >>"$TRACKED_CGROUPS"; cg_sum=$((cg_sum + $(read_int_file "$cg/memory.current"))); }
    done
  fi
  after="$(read_memavail_kb)"
  local rss pss
  IFS='|' read -r rss pss <<<"$(tree_mem_kb "${roots[@]}")"
  local live_after=0
  for p in "${pids[@]}"; do kill -0 "$p" 2>/dev/null && live_after=$((live_after + 1)); done
  local overlap="false"
  [ "$ready_cnt" -eq "$conc" ] && [ "$live_before" -eq "$conc" ] && [ "$live_after" -eq "$conc" ] && overlap="true"
  local ok_cnt=0
  for j in $(seq 0 $((conc - 1))); do
    local p="${pids[$j]}" of="${outs[$j]}"
    if wait "$p" 2>/dev/null && grep -q "$READY_MARKER" "$of" 2>/dev/null; then
      ok_cnt=$((ok_cnt + 1))
    fi
  done
  t1="$(mono_ns)"
  local el_ms jps cg_mib
  el_ms="$(ns_to_ms "$t0" "$t1")"
  jps="$(awk -v ok="$ok_cnt" -v ms="$el_ms" 'BEGIN { if (ms>0) printf "%.2f", (ok*1000)/ms; else print "null" }')"
  cg_mib="$( [ "$is_silo" -eq 1 ] && awk -v b="$cg_sum" 'BEGIN{printf "%.2f",b/1048576}' || echo "null" )"
  echo "$conc,$rt,$tr,$conc,$ok_cnt,$((conc - ok_cnt)),$el_ms,$jps,$t_state,$t_ready,$overlap,$(kb_to_mib "$rss"),$(kb_to_mib "$pss"),$cg_mib,$(kb_to_mib "$((before - after))")" >>"$BURST_CSV"
}

for conc in $CONC_LEVELS; do
  for tr in $(seq 1 "$BURST_TRIALS"); do
    SILO_RUNTIME_DIR="$SILO_RT" measure_burst_wave "$conc" silo_alpine "$tr" 1 \
      "$BIN" run --image alpine -m "${MEM_MIB}m" --pids "$PIDS_LIMIT" --cpus "$CPUS_LIMIT" -t 25s /bin/sh -c "echo $READY_MARKER; sleep 4"
    build_qemu_args q35 "$INITRD_SLEEP"
    measure_burst_wave "$conc" qemu_kvm_q35 "$tr" 0 "${QEMU_ARGS[@]}"
    if [ "$HAS_MICROVM" -eq 1 ]; then
      build_qemu_args microvm "$INITRD_SLEEP"
      measure_burst_wave "$conc" qemu_kvm_microvm "$tr" 0 "${QEMU_ARGS[@]}"
    fi
  done
done

# ── 6. Tracked Leftovers & Offline-Regenerable Report ────────────────────────
echo "[6/6] Recording tracked leftovers and writing report to $RUN_DIR..."
sleep 0.3
BEFORE_LO="$(record_leftovers_snapshot)"
AFTER_LO="$(record_leftovers_snapshot)"
jq -nc --argjson b "$BEFORE_LO" --argjson a "$AFTER_LO" '{before_recovery:$b, after_recovery:$a}' >"$RUN_DIR/leftovers.json"

SILO_TOT_MIB="$(awk -v a="$SILO_BIN_MIB" -v b="$SILO_ROOTFS_MIB" 'BEGIN{printf "%.1f", a+b}')"
QEMU_TOT_MIB="$(awk -v a="$QEMU_BIN_MIB" -v b="$KERN_MIB" -v c="$INITRD_MIB" 'BEGIN{printf "%.1f", a+b+c}')"
ARTIFACTS_JSON="$(jq -nc \
  --arg sbin "${SILO_BIN_MIB} MiB" --arg sg "Alpine rootfs (~${SILO_ROOTFS_MIB} MiB)" --arg st "~${SILO_TOT_MIB} MiB" --arg salp "$SILO_ALPINE" \
  --arg qbin "${QEMU_BIN_MIB} MiB" --arg qg "vmlinuz-virt (${KERN_MIB} MiB) + initrd (${INITRD_MIB} MiB)" --arg qt "~${QEMU_TOT_MIB} MiB" --arg qalp "$QEMU_ALPINE" \
  '[{runtime:"silo",binary:$sbin,guest:$sg,total:$st,alpine_release:$salp},{runtime:"qemu-kvm",binary:$qbin,guest:$qg,total:$qt,alpine_release:$qalp}]')"

jq -nc \
  --arg ts "$TIMESTAMP_UTC" --arg sha "$GIT_FULL_SHA" --argjson dirty "$GIT_DIRTY" --argjson dfiles "$DIRTY_JSON" \
  --arg bpath "$BIN_REAL" --argjson bsz "$BIN_BYTES" --arg bsha "$BIN_SHA" --arg blink "$BIN_LINK" \
  --arg gover "$GO_VER" --argjson bflags "$BUILD_FLAGS_JSON" \
  --arg kern "$KERNEL" --arg arch "$ARCH" --arg cpu "$CPU_MODEL" --argjson vcpus "$VCPUS" --argjson ram "$HOST_RAM_GIB" \
  --arg ksm "$KSM_RUN" --arg qver "$QEMU_VER" \
  --argjson seed "$SEED" --argjson wu "$WARMUP" --argjson runs "$RUNS" \
  --argjson mm "$MEM_MIB" --argjson mb "$MEM_BYTES" --argjson pids "$PIDS_LIMIT" --argjson cpus "$CPUS_LIMIT" --arg cmax "$CPU_MAX_STR" \
  --argjson arts "$ARTIFACTS_JSON" --argjson slim "$SILO_LIM_JSON" \
  --argjson exp "$([ -n "$EXPECTED_SHA" ] && printf '"%s"' "$EXPECTED_SHA" || echo null)" \
  --argjson csha "$CLI_LATEST_SHA" --argjson xmis "$XCHK_MISMATCH" --arg xnote "$XCHK_NOTE" \
  '{
    suite:"kvm", timestamp_utc:$ts, git_commit_full:$sha, git_dirty:$dirty, git_dirty_files:$dfiles,
    binary_path:$bpath, binary_size_bytes:$bsz, binary_sha256:$bsha, binary_link_type:$blink,
    go_version:$gover, build_flags:$bflags,
    kernel:$kern, arch:$arch, cpu_model:$cpu, cpu_count:$vcpus, mem_total_gib:$ram,
    ksm_run:$ksm, qemu_version:$qver,
    seed:$seed, warmup:$wu, runs:$runs,
    limits:{memory_mib:$mm, memory_bytes:$mb, pids:$pids, cpus:$cpus, cpu_max:$cmax, network:"isolated"},
    artifacts:$arts, limit_checks:{silo:$slim},
    cross_suite_sha_check:{expected_sha256:$exp, cli_latest_sha256:$csha, mismatch:$xmis, note:$xnote}
  }' >"$RUN_DIR/metadata.json"

write_report_from_run_dir "$RUN_DIR"
echo "Done! Run directory: $RUN_DIR"
if [ "$XCHK_MISMATCH" = "true" ]; then
  echo "[WARN] Binary SHA-256 mismatch: $XCHK_NOTE" >&2
fi
