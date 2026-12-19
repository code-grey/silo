#!/usr/bin/env bash
set -euo pipefail

# Silo vs. KVM/QEMU Benchmark Harness (Pure Bash + awk + /proc — zero Python)
# Designed for bare-metal Linux hosts with /dev/kvm and qemu-system-x86_64 (e.g., Fedora potato).
#
# Usage:
#   ./scripts/bench_kvm.sh
# Optional env overrides:
#   SILO_BIN=./silo          KVM_RUNS=20         KVM_WARMUP=2
#   KVM_DENSITY=5            KVM_DENSITY_2=10    KVM_MEM_MIB=64
#   KVM_KERNEL=/path/vmlinuz KVM_INITRD=/path/initramfs.cpio.gz
#   BENCH_OUT_DIR=docs/benchmarks

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BIN="${SILO_BIN:-$REPO_ROOT/silo}"
OUT_DIR="${BENCH_OUT_DIR:-$REPO_ROOT/docs/benchmarks}"
CACHE_DIR="${KVM_CACHE_DIR:-$HOME/.cache/silo-kvm-bench}"
RUNS="${KVM_RUNS:-20}"
WARMUP="${KVM_WARMUP:-2}"
IDLE_TRIALS="${KVM_IDLE_TRIALS:-3}"
DENSITY_1="${KVM_DENSITY:-5}"
DENSITY_2="${KVM_DENSITY_2:-10}"
MEM_MIB="${KVM_MEM_MIB:-64}"
ALPINE_VER="${KVM_ALPINE_VER:-3.21.3}"
ALPINE_BRANCH="${KVM_ALPINE_BRANCH:-v3.21}"

for tool in awk date stat mktemp cpio gzip curl timeout; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    echo "[ERROR] Required tool not found: $tool" >&2
    exit 1
  fi
done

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

mkdir -p "$OUT_DIR" "$CACHE_DIR"
TMPDIR_BENCH="$(mktemp -d -t silo-kvm-bench-XXXXXX)"
SILO_RT="$TMPDIR_BENCH/silo-rt"
mkdir -p "$SILO_RT"
CSV_FILE="$OUT_DIR/kvm.csv"
MD_FILE="$OUT_DIR/kvm.md"

cleanup() {
  rm -rf "$TMPDIR_BENCH"
}
trap cleanup EXIT

now_ns() { date +%s%N; }
ns_to_ms() { awk -v a="$1" -v b="$2" 'BEGIN { printf "%.2f\n", (b - a) / 1000000 }'; }
kb_to_mib() { awk -v k="$1" 'BEGIN { printf "%.2f", k / 1024 }'; }
read_status_kb() { awk -v f="$2:" '$1==f { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/status" 2>/dev/null || echo 0; }
read_smaps_pss_kb() { awk '$1=="Pss:" { print $2; found=1 } END { if (!found) print 0 }' "/proc/$1/smaps_rollup" 2>/dev/null || echo 0; }
read_memavail_kb() { awk '$1=="MemAvailable:" { print $2; exit }' /proc/meminfo 2>/dev/null || echo 0; }

calc_stats() {
  local file="$1"
  sort -n "$file" | awk '
    { a[NR] = $1; sum += $1 }
    END {
      if (NR == 0) { print "0.00|0.00|0.00|0.00|0.00|0.00|0.00"; exit }
      mean = sum / NR
      for (i = 1; i <= NR; i++) { d = a[i] - mean; ss += d * d }
      sd = (NR > 1) ? sqrt(ss / (NR - 1)) : 0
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

# Sum VmRSS and PSS across a list of root PIDs and all descendants (single /proc snapshot for PPid map)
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

# ── 1. Prepare Minimal Guest Kernel + Initramfs (zero disk/network boot overhead) ──
echo "[1/6] Ensuring Alpine virt kernel & minimal bench initramfs..."

# Ensure Silo's Alpine minirootfs is cached first (excluded from timed runs)
SILO_RUNTIME_DIR="$SILO_RT" "$BIN" run --image alpine -m "${MEM_MIB}m" /bin/sh -c "true" >/dev/null 2>&1

KERNEL_PATH="${KVM_KERNEL:-$CACHE_DIR/vmlinuz-virt}"
if [ ! -f "$KERNEL_PATH" ]; then
  KERNEL_URL="https://dl-cdn.alpinelinux.org/alpine/${ALPINE_BRANCH}/releases/x86_64/netboot/vmlinuz-virt"
  echo "  Downloading Alpine virt kernel from $KERNEL_URL ..."
  curl -fSL "$KERNEL_URL" -o "$KERNEL_PATH.tmp"
  mv "$KERNEL_PATH.tmp" "$KERNEL_PATH"
fi

INITRD_FAST="${KVM_INITRD:-$CACHE_DIR/bench-initrd-fast.cpio.gz}"
INITRD_SLEEP="$CACHE_DIR/bench-initrd-sleep.cpio.gz"

build_tiny_initrd() {
  local out_path="$1"
  local sleep_secs="$2"
  local alpine_rootfs="$HOME/.silo/images/alpine/rootfs"
  if [ ! -x "$alpine_rootfs/bin/busybox" ]; then
    echo "[ERROR] Expected Alpine busybox at $alpine_rootfs/bin/busybox" >&2
    exit 1
  fi
  local stage="$TMPDIR_BENCH/initrd-stage-$sleep_secs"
  mkdir -p "$stage/bin" "$stage/dev" "$stage/proc" "$stage/sys"
  cp -a "$alpine_rootfs/bin/busybox" "$stage/bin/busybox"
  # Copy musl dynamic loader if busybox is dynamically linked
  if [ -d "$alpine_rootfs/lib" ]; then
    mkdir -p "$stage/lib"
    cp -a "$alpine_rootfs/lib/ld-musl-"* "$stage/lib/" 2>/dev/null || true
  fi
  for app in sh echo sleep poweroff mount; do
    ln -sf /bin/busybox "$stage/bin/$app"
  done
  cat >"$stage/init" <<EOF
#!/bin/sh
mount -t proc proc /proc 2>/dev/null || true
echo KVM_READY
EOF
  if [ "$sleep_secs" -gt 0 ]; then
    echo "sleep $sleep_secs" >>"$stage/init"
  fi
  echo "poweroff -f" >>"$stage/init"
  chmod 0755 "$stage/init"

  ( cd "$stage" && find . -print0 | cpio --null -o --format=newc 2>/dev/null | gzip -1 >"$out_path.tmp" )
  mv "$out_path.tmp" "$out_path"
}

if [ -z "${KVM_INITRD:-}" ] && [ ! -f "$INITRD_FAST" ]; then
  build_tiny_initrd "$INITRD_FAST" 0
fi
build_tiny_initrd "$INITRD_SLEEP" 4

HAS_MICROVM=0
if qemu-system-x86_64 -machine microvm,help >/dev/null 2>&1; then
  HAS_MICROVM=1
fi

qemu_cmd() {
  local machine="$1"
  local initrd="$2"
  local append_extra=""
  if [ "$machine" = "microvm" ]; then
    echo qemu-system-x86_64 -enable-kvm -cpu host -machine "microvm,accel=kvm,pit=off,pic=off,rtc=off" \
      -m "${MEM_MIB}M" -smp 1 -nodefaults -no-user-config -display none -serial stdio -no-reboot \
      -kernel "$KERNEL_PATH" -initrd "$initrd" -nic none \
      -append "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init reboot=t"
  else
    echo qemu-system-x86_64 -enable-kvm -cpu host -machine "q35,accel=kvm" \
      -m "${MEM_MIB}M" -smp 1 -nodefaults -no-user-config -display none -serial stdio -no-reboot \
      -kernel "$KERNEL_PATH" -initrd "$initrd" -nic none \
      -append "console=ttyS0 quiet loglevel=0 panic=-1 rdinit=/init"
  fi
}

# Measures both boot-to-marker (KVM_READY / SILO_READY) and full exit time
bench_exec_pair() {
  local label="$1"
  local marker="$2"
  local ready_file="$3"
  local exit_file="$4"
  shift 4
  local cmd=("$@")
  local fail=0

  for _ in $(seq 1 "$WARMUP"); do
    timeout 20 "${cmd[@]}" >/dev/null 2>&1 || true
  done

  for _ in $(seq 1 "$RUNS"); do
    local t0 t_ready t_exit saw_ready=0 line
    t0="$(now_ns)"
    t_ready=0
    if ! timeout 20 "${cmd[@]}" 2>/dev/null | {
      while IFS= read -r line; do
        if [ "$saw_ready" -eq 0 ] && [[ "$line" == *"$marker"* ]]; then
          saw_ready=1
          t_ready="$(now_ns)"
        fi
      done
      [ "$saw_ready" -eq 1 ] && echo "$t_ready" || echo "0"
    } >"$TMPDIR_BENCH/ready.ts"; then
      fail=$((fail + 1))
      continue
    fi
    t_exit="$(now_ns)"
    t_ready="$(cat "$TMPDIR_BENCH/ready.ts")"
    if [ "$t_ready" = "0" ] || [ -z "$t_ready" ]; then
      fail=$((fail + 1))
      continue
    fi
    ns_to_ms "$t0" "$t_ready" >>"$ready_file"
    ns_to_ms "$t0" "$t_exit" >>"$exit_file"
  done
  echo "$fail"
}

# ── 2. Host & Artifact Metadata ──────────────────────────────────────────────
TIMESTAMP_UTC="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
GIT_SHA="$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")"
KERNEL="$(uname -r)"
ARCH="$(uname -m)"
CPU_MODEL="$(awk -F: '/model name/{sub(/^ +/,"",$2); print $2; exit}' /proc/cpuinfo)"
VCPUS="$(nproc)"
HOST_RAM_GIB="$(awk '/MemTotal:/{printf "%.2f", $2/1048576}' /proc/meminfo)"
KSM_RUN="$(cat /sys/kernel/mm/ksm/run 2>/dev/null || echo "n/a")"
QEMU_VER="$(qemu-system-x86_64 --version | head -n1)"
QEMU_BIN="$(command -v qemu-system-x86_64)"
QEMU_BIN_MIB="$(awk -v b="$(stat -c%s "$QEMU_BIN")" 'BEGIN{printf "%.2f", b/1048576}')"
SILO_BIN_MIB="$(awk -v b="$(stat -c%s "$BIN")" 'BEGIN{printf "%.2f", b/1048576}')"
SILO_ROOTFS_MIB="$(du -sm "$HOME/.silo/images/alpine/rootfs" | awk '{print $1}')"
KERN_MIB="$(awk -v b="$(stat -c%s "$KERNEL_PATH")" 'BEGIN{printf "%.2f", b/1048576}')"
INITRD_MIB="$(awk -v b="$(stat -c%s "$INITRD_FAST")" 'BEGIN{printf "%.2f", b/1048576}')"

# ── 3. Cold Boot-to-Ready & Exit Latency ─────────────────────────────────────
echo "[2/6] Measuring cold exec latency (${RUNS} runs, ${WARMUP} warmup)..."

SILO_READY="$TMPDIR_BENCH/silo_ready.txt"; SILO_EXIT="$TMPDIR_BENCH/silo_exit.txt"
Q35_READY="$TMPDIR_BENCH/q35_ready.txt"; Q35_EXIT="$TMPDIR_BENCH/q35_exit.txt"
MVM_READY="$TMPDIR_BENCH/mvm_ready.txt"; MVM_EXIT="$TMPDIR_BENCH/mvm_exit.txt"
: >"$SILO_READY"; : >"$SILO_EXIT"; : >"$Q35_READY"; : >"$Q35_EXIT"; : >"$MVM_READY"; : >"$MVM_EXIT"

SILO_FAIL="$(SILO_RUNTIME_DIR="$SILO_RT" bench_exec_pair silo SILO_READY "$SILO_READY" "$SILO_EXIT" \
  "$BIN" run --image alpine -m "${MEM_MIB}m" /bin/sh -c "echo SILO_READY")"

read -r -a Q35_FAST_CMD <<<"$(qemu_cmd q35 "$INITRD_FAST")"
Q35_FAIL="$(bench_exec_pair qemu_q35 KVM_READY "$Q35_READY" "$Q35_EXIT" "${Q35_FAST_CMD[@]}")"

MVM_FAIL=0
if [ "$HAS_MICROVM" -eq 1 ]; then
  read -r -a MVM_FAST_CMD <<<"$(qemu_cmd microvm "$INITRD_FAST")"
  MVM_FAIL="$(bench_exec_pair qemu_microvm KVM_READY "$MVM_READY" "$MVM_EXIT" "${MVM_FAST_CMD[@]}")"
fi

# ── 4. Single Idle Instance Memory (VmRSS, PSS, MemAvailable delta) ──────────
echo "[3/6] Measuring single idle instance memory (${IDLE_TRIALS} trials each)..."

measure_idle_mem() {
  local out_rss="$1"; local out_pss="$2"; local out_avail="$3"; shift 3
  : >"$out_rss"; : >"$out_pss"; : >"$out_avail"
  for _ in $(seq 1 "$IDLE_TRIALS"); do
    local before after pid mem rss pss
    before="$(read_memavail_kb)"
    "$@" >/dev/null 2>&1 &
    pid=$!
    sleep 1.2
    after="$(read_memavail_kb)"
    IFS='|' read -r rss pss <<<"$(tree_mem_kb "$pid")"
    echo "$rss" >>"$out_rss"
    echo "$pss" >>"$out_pss"
    echo "$((before - after))" >>"$out_avail"
    wait "$pid" 2>/dev/null || true
    sleep 0.3
  done
}

SILO_IRSS="$TMPDIR_BENCH/silo_irss"; SILO_IPSS="$TMPDIR_BENCH/silo_ipss"; SILO_IAV="$TMPDIR_BENCH/silo_iav"
Q35_IRSS="$TMPDIR_BENCH/q35_irss"; Q35_IPSS="$TMPDIR_BENCH/q35_ipss"; Q35_IAV="$TMPDIR_BENCH/q35_iav"
MVM_IRSS="$TMPDIR_BENCH/mvm_irss"; MVM_IPSS="$TMPDIR_BENCH/mvm_ipss"; MVM_IAV="$TMPDIR_BENCH/mvm_iav"

SILO_RUNTIME_DIR="$SILO_RT" measure_idle_mem "$SILO_IRSS" "$SILO_IPSS" "$SILO_IAV" \
  "$BIN" run --image alpine -m "${MEM_MIB}m" /bin/sh -c "echo SILO_READY; sleep 4"

read -r -a Q35_SLEEP_CMD <<<"$(qemu_cmd q35 "$INITRD_SLEEP")"
measure_idle_mem "$Q35_IRSS" "$Q35_IPSS" "$Q35_IAV" "${Q35_SLEEP_CMD[@]}"

if [ "$HAS_MICROVM" -eq 1 ]; then
  read -r -a MVM_SLEEP_CMD <<<"$(qemu_cmd microvm "$INITRD_SLEEP")"
  measure_idle_mem "$MVM_IRSS" "$MVM_IPSS" "$MVM_IAV" "${MVM_SLEEP_CMD[@]}"
fi

# ── 5. Concurrent Density (DENSITY_1 and DENSITY_2 parallel sleep 4) ─────────
echo "[4/6] Measuring concurrent density (${DENSITY_1}x and ${DENSITY_2}x)..."

measure_density() {
  local count="$1"; shift
  local before after pids=() t0 t1 mem rss pss wall
  before="$(read_memavail_kb)"
  t0="$(now_ns)"
  for _ in $(seq 1 "$count"); do
    "$@" >/dev/null 2>&1 &
    pids+=("$!")
  done
  sleep 1.6
  after="$(read_memavail_kb)"
  IFS='|' read -r rss pss <<<"$(tree_mem_kb "${pids[@]}")"
  for p in "${pids[@]}"; do wait "$p" 2>/dev/null || true; done
  t1="$(now_ns)"
  wall="$(ns_to_ms "$t0" "$t1")"
  echo "${wall}|${rss}|${pss}|$((before - after))"
}

echo "[5/6] Running density waves..."
SILO_D1="$(SILO_RUNTIME_DIR="$SILO_RT" measure_density "$DENSITY_1" "$BIN" run --image alpine -m "${MEM_MIB}m" /bin/sh -c "sleep 4")"
Q35_D1="$(measure_density "$DENSITY_1" "${Q35_SLEEP_CMD[@]}")"
SILO_D2="$(SILO_RUNTIME_DIR="$SILO_RT" measure_density "$DENSITY_2" "$BIN" run --image alpine -m "${MEM_MIB}m" /bin/sh -c "sleep 4")"
Q35_D2="$(measure_density "$DENSITY_2" "${Q35_SLEEP_CMD[@]}")"
MVM_D1=""; MVM_D2=""
if [ "$HAS_MICROVM" -eq 1 ]; then
  MVM_D1="$(measure_density "$DENSITY_1" "${MVM_SLEEP_CMD[@]}")"
  MVM_D2="$(measure_density "$DENSITY_2" "${MVM_SLEEP_CMD[@]}")"
fi

# ── 6. Write CSV & Markdown Reports ──────────────────────────────────────────
echo "[6/6] Writing $MD_FILE and $CSV_FILE..."

IFS='|' read -r sr_min sr_mean sr_p50 sr_p95 sr_p99 sr_max sr_sd <<<"$(calc_stats "$SILO_READY")"
IFS='|' read -r se_min se_mean se_p50 se_p95 se_p99 se_max se_sd <<<"$(calc_stats "$SILO_EXIT")"
IFS='|' read -r qr_min qr_mean qr_p50 qr_p95 qr_p99 qr_max qr_sd <<<"$(calc_stats "$Q35_READY")"
IFS='|' read -r qe_min qe_mean qe_p50 qe_p95 qe_p99 qe_max qe_sd <<<"$(calc_stats "$Q35_EXIT")"
IFS='|' read -r _ _ s_irss _ _ _ _ <<<"$(calc_stats "$SILO_IRSS")"
IFS='|' read -r _ _ s_ipss _ _ _ _ <<<"$(calc_stats "$SILO_IPSS")"
IFS='|' read -r _ _ s_iav _ _ _ _ <<<"$(calc_stats "$SILO_IAV")"
IFS='|' read -r _ _ q_irss _ _ _ _ <<<"$(calc_stats "$Q35_IRSS")"
IFS='|' read -r _ _ q_ipss _ _ _ _ <<<"$(calc_stats "$Q35_IPSS")"
IFS='|' read -r _ _ q_iav _ _ _ _ <<<"$(calc_stats "$Q35_IAV")"

{
  echo "workload,metric,runs,failures,min_ms,mean_ms,p50_ms,p95_ms,p99_ms,max_ms,stddev_ms"
  echo "silo_alpine,boot_to_ready,$RUNS,$SILO_FAIL,$sr_min,$sr_mean,$sr_p50,$sr_p95,$sr_p99,$sr_max,$sr_sd"
  echo "silo_alpine,full_exit,$RUNS,$SILO_FAIL,$se_min,$se_mean,$se_p50,$se_p95,$se_p99,$se_max,$se_sd"
  echo "qemu_kvm_q35,boot_to_ready,$RUNS,$Q35_FAIL,$qr_min,$qr_mean,$qr_p50,$qr_p95,$qr_p99,$qr_max,$qr_sd"
  echo "qemu_kvm_q35,full_exit,$RUNS,$Q35_FAIL,$qe_min,$qe_mean,$qe_p50,$qe_p95,$qe_p99,$qe_max,$qe_sd"
} >"$CSV_FILE"

if [ "$HAS_MICROVM" -eq 1 ]; then
  IFS='|' read -r mr_min mr_mean mr_p50 mr_p95 mr_p99 mr_max mr_sd <<<"$(calc_stats "$MVM_READY")"
  IFS='|' read -r me_min me_mean me_p50 me_p95 me_p99 me_max me_sd <<<"$(calc_stats "$MVM_EXIT")"
  IFS='|' read -r _ _ m_irss _ _ _ _ <<<"$(calc_stats "$MVM_IRSS")"
  IFS='|' read -r _ _ m_ipss _ _ _ _ <<<"$(calc_stats "$MVM_IPSS")"
  IFS='|' read -r _ _ m_iav _ _ _ _ <<<"$(calc_stats "$MVM_IAV")"
  {
    echo "qemu_kvm_microvm,boot_to_ready,$RUNS,$MVM_FAIL,$mr_min,$mr_mean,$mr_p50,$mr_p95,$mr_p99,$mr_max,$mr_sd"
    echo "qemu_kvm_microvm,full_exit,$RUNS,$MVM_FAIL,$me_min,$me_mean,$me_p50,$me_p95,$me_p99,$me_max,$me_sd"
  } >>"$CSV_FILE"
fi

cat >"$MD_FILE" <<EOF
# Silo vs. KVM/QEMU Bare-Metal Benchmark Report

- **Timestamp (UTC):** \`$TIMESTAMP_UTC\`
- **Commit:** \`$GIT_SHA\`
- **Host Kernel:** \`$KERNEL\` (\`$ARCH\`)
- **CPU:** \`$CPU_MODEL\` ($VCPUS vCPUs)
- **Host RAM:** \`${HOST_RAM_GIB} GiB\`
- **KSM (\`/sys/kernel/mm/ksm/run\`):** \`$KSM_RUN\`
- **QEMU:** \`$QEMU_VER\`
- **Memory Limit Parity:** \`${MEM_MIB} MiB\` (\`-m ${MEM_MIB}m\` vs. \`-m ${MEM_MIB}M\`)

## 1. Disk / Artifact Footprint

| Runtime | Binary | Guest Artifact | Total |
| :--- | ---: | ---: | ---: |
| \`silo\` (static) | \`${SILO_BIN_MIB} MiB\` | Alpine \`${ALPINE_VER}\` rootfs (~${SILO_ROOTFS_MIB} MiB extracted) | ~$(awk -v a="$SILO_BIN_MIB" -v b="$SILO_ROOTFS_MIB" 'BEGIN{printf "%.1f", a+b}') MiB |
| \`qemu-kvm\` | \`${QEMU_BIN_MIB} MiB\` (\`qemu-system-x86_64\`) | \`vmlinuz-virt\` (\`${KERN_MIB} MiB\`) + tiny initrd (\`${INITRD_MIB} MiB\`) | ~$(awk -v a="$QEMU_BIN_MIB" -v b="$KERN_MIB" -v c="$INITRD_MIB" 'BEGIN{printf "%.1f", a+b+c}') MiB |

## 2. Cold Exec Latency (\`$RUNS\` runs, \`$WARMUP\` warmup)

| Workload | Metric | Fail | Min | Mean | Median (P50) | P95 | P99 | Max | StdDev |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| \`silo_alpine\` | boot-to-ready (ms) | $SILO_FAIL | $sr_min | $sr_mean | $sr_p50 | $sr_p95 | $sr_p99 | $sr_max | $sr_sd |
| \`silo_alpine\` | full exit (ms) | $SILO_FAIL | $se_min | $se_mean | $se_p50 | $se_p95 | $se_p99 | $se_max | $se_sd |
| \`qemu_kvm_q35\` | boot-to-ready (ms) | $Q35_FAIL | $qr_min | $qr_mean | $qr_p50 | $qr_p95 | $qr_p99 | $qr_max | $qr_sd |
| \`qemu_kvm_q35\` | full exit (ms) | $Q35_FAIL | $qe_min | $qe_mean | $qe_p50 | $qe_p95 | $qe_p99 | $qe_max | $qe_sd |
EOF

if [ "$HAS_MICROVM" -eq 1 ]; then
  cat >>"$MD_FILE" <<EOF
| \`qemu_kvm_microvm\` | boot-to-ready (ms) | $MVM_FAIL | $mr_min | $mr_mean | $mr_p50 | $mr_p95 | $mr_p99 | $mr_max | $mr_sd |
| \`qemu_kvm_microvm\` | full exit (ms) | $MVM_FAIL | $me_min | $me_mean | $me_p50 | $me_p95 | $me_p99 | $me_max | $me_sd |
EOF
fi

cat >>"$MD_FILE" <<EOF

## 3. Single Idle Instance Memory (Median of \`$IDLE_TRIALS\` trials, \`sleep 4\`)

| Runtime | Full Tree \`VmRSS\` | Full Tree \`Pss\` | Host \`MemAvailable\` Drop |
| :--- | ---: | ---: | ---: |
| \`silo_alpine\` | \`$(kb_to_mib "$s_irss") MiB\` (\`${s_irss} KiB\`) | \`$(kb_to_mib "$s_ipss") MiB\` (\`${s_ipss} KiB\`) | \`$(kb_to_mib "$s_iav") MiB\` |
| \`qemu_kvm_q35\` | \`$(kb_to_mib "$q_irss") MiB\` (\`${q_irss} KiB\`) | \`$(kb_to_mib "$q_ipss") MiB\` (\`${q_ipss} KiB\`) | \`$(kb_to_mib "$q_iav") MiB\` |
EOF

if [ "$HAS_MICROVM" -eq 1 ]; then
  echo "| \`qemu_kvm_microvm\` | \`$(kb_to_mib "$m_irss") MiB\` (\`${m_irss} KiB\`) | \`$(kb_to_mib "$m_ipss") MiB\` (\`${m_ipss} KiB\`) | \`$(kb_to_mib "$m_iav") MiB\` |" >>"$MD_FILE"
fi

IFS='|' read -r sd1_w sd1_r sd1_p sd1_a <<<"$SILO_D1"
IFS='|' read -r qd1_w qd1_r qd1_p qd1_a <<<"$Q35_D1"
IFS='|' read -r sd2_w sd2_r sd2_p sd2_a <<<"$SILO_D2"
IFS='|' read -r qd2_w qd2_r qd2_p qd2_a <<<"$Q35_D2"

cat >>"$MD_FILE" <<EOF

## 4. Concurrent Density (\`sleep 4\`, zero network)

| Wave | Runtime | Wall Time (ms) | Total \`VmRSS\` | Total \`Pss\` | \`MemAvailable\` Drop |
| :--- | :--- | ---: | ---: | ---: | ---: |
| ${DENSITY_1}× | \`silo_alpine\` | $sd1_w | \`$(kb_to_mib "$sd1_r") MiB\` | \`$(kb_to_mib "$sd1_p") MiB\` | \`$(kb_to_mib "$sd1_a") MiB\` |
| ${DENSITY_1}× | \`qemu_kvm_q35\` | $qd1_w | \`$(kb_to_mib "$qd1_r") MiB\` | \`$(kb_to_mib "$qd1_p") MiB\` | \`$(kb_to_mib "$qd1_a") MiB\` |
EOF
if [ "$HAS_MICROVM" -eq 1 ]; then
  IFS='|' read -r md1_w md1_r md1_p md1_a <<<"$MVM_D1"
  echo "| ${DENSITY_1}× | \`qemu_kvm_microvm\` | $md1_w | \`$(kb_to_mib "$md1_r") MiB\` | \`$(kb_to_mib "$md1_p") MiB\` | \`$(kb_to_mib "$md1_a") MiB\` |" >>"$MD_FILE"
fi
cat >>"$MD_FILE" <<EOF
| ${DENSITY_2}× | \`silo_alpine\` | $sd2_w | \`$(kb_to_mib "$sd2_r") MiB\` | \`$(kb_to_mib "$sd2_p") MiB\` | \`$(kb_to_mib "$sd2_a") MiB\` |
| ${DENSITY_2}× | \`qemu_kvm_q35\` | $qd2_w | \`$(kb_to_mib "$qd2_r") MiB\` | \`$(kb_to_mib "$qd2_p") MiB\` | \`$(kb_to_mib "$qd2_a") MiB\` |
EOF
if [ "$HAS_MICROVM" -eq 1 ]; then
  IFS='|' read -r md2_w md2_r md2_p md2_a <<<"$MVM_D2"
  echo "| ${DENSITY_2}× | \`qemu_kvm_microvm\` | $md2_w | \`$(kb_to_mib "$md2_r") MiB\` | \`$(kb_to_mib "$md2_p") MiB\` | \`$(kb_to_mib "$md2_a") MiB\` |" >>"$MD_FILE"
fi

cat >>"$MD_FILE" <<EOF

## 5. Methodology, Fairness & Structural Differences

- **Hardware virtualization parity:** QEMU runs with \`-enable-kvm -cpu host\` (native VT-x/AMD-V), \`-nodefaults -no-user-config -nic none\`, and direct kernel+initramfs boot (no BIOS/GRUB/disk/DHCP/cloud-init delay).
- **Security boundary difference (crucial):** KVM/QEMU enforces a hardware-virtualized boundary with a **separate guest Linux kernel** (stronger against kernel exploits). Silo shares the host kernel via namespaces, OverlayFS, cgroups v2, dropped capabilities, \`no_new_privs\`, and seccomp-bpf (lighter and faster, narrower threat model).
- **Memory accounting:** Both \`VmRSS\` (includes shared RO mappings per process) and \`Pss\` (Proportional Set Size from \`smaps_rollup\`) plus host \`MemAvailable\` drop are reported. QEMU allocates guest RAM lazily in host pages as touched; minimal initrd guests typically touch far less than the \`${MEM_MIB} MiB\` ceiling.
EOF

echo "Done! Reports written to:"
echo "  - $MD_FILE"
echo "  - $CSV_FILE"
