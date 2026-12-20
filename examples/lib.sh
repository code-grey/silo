# Shared by every examples/*/run.sh. Source it; do not run it directly.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SILO="$ROOT/silo"
if [ ! -x "$SILO" ]; then
    echo "No ./silo found. Build it first:" >&2
    echo "  cd $ROOT && CGO_ENABLED=0 go build -o silo ./silo-core" >&2
    exit 1
fi
export SILO_TEE_LOG=1 # keep logs, so silo mon and silo serve can show them

PIDS=()
TMP=""
trap '[ -n "$TMP" ] && rm -rf "$TMP"' EXIT

# build_go <source.go> <name>: static binary in a temporary folder, path in $BIN.
build_go() {
    [ -n "$TMP" ] || TMP="$(mktemp -d)"
    BIN="$TMP/$2"
    CGO_ENABLED=0 go build -o "$BIN" "$1" || exit 1
}

# start <name> <expected exit codes, e.g. 0 or "137|124"> <silo run arguments...>
start() {
    local name="$1" want="$2"
    shift 2
    (
        "$SILO" run "$@" </dev/null >/dev/null 2>&1
        got=$?
        if [[ $got =~ ^($want)$ ]]; then
            echo "  ok    $name (exit $got)"
        else
            echo "  FAIL  $name: expected $want, got $got"
            exit 1
        fi
    ) &
    PIDS+=($!)
}

# finish: wait for every container; fails if any ended unexpectedly.
finish() {
    local failed=0 pid
    for pid in "${PIDS[@]}"; do
        wait "$pid" || failed=1
    done
    return $failed
}
