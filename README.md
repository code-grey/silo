# Silo

**Silo** (`v0.4.3`) is a lightweight, rootless-first Linux container runtime written in Go (`CGO_ENABLED=0`, ~9.3 MiB static binary). It executes scripts, binaries, and shell workloads directly on Linux kernel primitives—namespaces, ephemeral OverlayFS, Cgroups v2, capability dropping, and seccomp-bpf—with zero background daemon required for CLI runs.

> Looking for the original v0.1.1 README? It has been archived at [`docs/old_readme.md`](docs/old_readme.md).

---

## Key Capabilities

- **Zero-Daemon Isolation:** Single static binary executing directly via Linux syscalls (`CLONE_NEWUTS`, `CLONE_NEWPID`, `CLONE_NEWNS`, `CLONE_NEWIPC`, `CLONE_NEWNET` by default, `CLONE_NEWCGROUP`, and `CLONE_NEWUSER` for unprivileged runs).
- **Ephemeral Copy-on-Write Storage:** Per-container OverlayFS stacks (`lowerdir` read-only image + ephemeral `upperdir`), purged automatically on exit.
- **Cgroups v2 Enforcement & Crash Post-Mortems:** Configurable memory, PID, CPU quota (`cpu.max`), and timeout limits with `memory.swap.max=0`, `memory.oom.group=1`, and structured JSON crash dumps on OOM kills, PID ceiling breaches, and timeouts.
- **Sandbox Hardening:** Drops all capabilities, sets `PR_SET_NO_NEW_PRIVS`, installs an architecture-specific seccomp-bpf syscall filter (`amd64`/`arm64`), mounts `/sys` read-only, isolates `/dev` tmpfs + `/proc`, and sanitizes the container environment (never leaks host env vars or internal `SILO_*` variables).
- **Pre-Flight Runtime Detection:** Inspects payloads by extension, shebang, or heuristics to select and auto-wrap interpreters across `alpine`, `debian`, `ubuntu`, `python`, `node`, `ruby`, `perl`, `php`, and `java`.
- **Per-Execution Resource Summary:** Captures final cgroup `memory.peak`, `cpu.stat` (total/user/system CPU time and throttling counters), monotonic elapsed time, and exit status after child exit and before cgroup teardown—regardless of whether `--cpus` is set.
- **Live TUI Monitor (`silo mon`):** Interactive Bubble Tea terminal dashboard for active containers, live cgroup telemetry, OverlayFS layer browsing, and crash inspection.
- **Headless API & Web Console (`silo serve`):** Foreground REST + SSE server with an embedded web UI, Bearer token auth, concurrency limiting, and per-request structured resource metrics. See the full [**API Specification (`docs/api.md`)**](docs/api.md).
- **Self-Diagnostics (`silo wrench`):** Checks and repairs rootless Linux prerequisites (OverlayFS, user namespaces, AppArmor unprivileged userns policy, Cgroups v2 delegation, and storage ownership).

---

## Requirements

- **OS:** Linux (kernel with OverlayFS, namespaces, and Cgroups v2; `cgroup.kill` requires Linux 5.14+; `memory.peak` requires Linux 5.19+, otherwise reported honestly as `N/A` / `null`).
- **Go:** `1.26+` (for building from source; see [`go.mod`](go.mod)).
- **Optional:** `systemd-run --user` for automatic rootless Cgroups v2 slice delegation on systemd hosts; `apparmor_parser` if the host enforces `kernel.apparmor_restrict_unprivileged_userns=1`.

---

## Build & Setup

```bash
# Build static binary at repo root
(cd silo-core && CGO_ENABLED=0 go build -ldflags="-s -w" -o ../silo .)

# Verify version
./silo version

# Diagnose rootless readiness (and optionally repair with `fix`)
./silo wrench check
```

To run as a normal user without `sudo`, Silo automatically re-execs into `systemd-run --user --scope` when invoked from a `session-*.scope` so it can manage a delegated Cgroups v2 slice. Refusing to run payloads as host `UID 0` protects user-namespace isolation unless `--allow-root` is explicitly passed.

---

## CLI Commands

| Command | Description |
|---|---|
| `silo run [flags] <payload> [args...]` | Run a command, binary, or script inside an isolated container. |
| `silo ps [-q]` | List currently running Silo containers (`-q` prints PIDs only). |
| `silo serve [flags]` | Start the foreground REST + SSE API server and embedded web UI ([API spec](docs/api.md)). |
| `silo mon` | Launch the interactive live TUI container & cgroups monitor (requires a TTY). |
| `silo images` | List locally cached and synthesized runtime images. |
| `silo purge [flags]` | Reclaim disk space (`--all`, `--images`, `--instances`, `--crashes`, `-f`/`--force`). |
| `silo wrench [check\|fix] [-y]` | Diagnose or repair rootless kernel, AppArmor, and cgroup prerequisites. |
| `silo version` | Print version, architecture, storage engine, and isolation summary. |
| `silo help` | Print CLI usage. |

> Shorthand: passing a path/flag directly (e.g. `./silo ./app.py` or `./silo /bin/sh`) invokes `run`.

### Flags for `silo run`

| Flag | Default | Description |
|---|---|---|
| `-v, --volume [host:target[:ro\|rw]]` | *(none)* | Bind mount a host directory (bare `-v` mounts `$PWD` to `/workspace:rw`). |
| `-w, --workdir <path>` | `/workspace` if mounted | Initial working directory inside the container. |
| `--image <name>` | auto-detected | Explicitly select base image (`alpine`, `debian`, `ubuntu`, `python`, `node`, `ruby`, `perl`, `php`, `java`). |
| `-m, --memory <size>` | `50m` | Cgroups v2 memory limit (e.g. `512k`, `128m`, `1g`). |
| `--pids <count>` | `50` | Maximum process ceiling (positive integer or `max`). |
| `-t, --timeout <duration>` | *(none)* | Wall-clock execution timeout (e.g. `2s`, `500ms`, `1m`); exits `124`. |
| `--cpus <quota>` | *(unlimited)* | CPU bandwidth cap in cores via `cpu.max` (e.g. `0.5`, `1.5`). |
| `-e, --env <KEY[=VAL]>` | *(clean env)* | Explicitly pass an environment variable into the container. |
| `--net` | isolated | Share host network namespace and mount `/etc/resolv.conf`. |
| `--init` | off | Run minimal PID 1 zombie reaper / signal forwarder inside the container. |
| `--no-seccomp` | off | Disable the default seccomp-bpf syscall filter. |
| `--allow-root` | off | Permit execution as host `UID 0` (disables `CLONE_NEWUSER`). |

### Common Examples

```bash
# Run an Alpine shell
./silo run /bin/sh

# Auto-detect and execute a Python script (no shebang needed)
./silo run ./script.py arg1

# Mount current directory read-write and constrain memory, PIDs, CPU, and timeout
./silo run -v -m 64m --pids 32 --cpus 0.5 -t 5s ./app.py

# Explicitly select image and run a shell command
./silo run --image alpine -e GREETING=hello /bin/sh -c 'echo $GREETING'

# Inspect running containers and launch live TUI monitor
./silo ps
./silo mon
```

---

## Per-Execution Resource Summary

After the container child exits and **before** cgroup teardown, Silo captures final resource consumption from the container's cgroup regardless of whether `--cpus` was configured:

- **Exit code** (`exit_code`)
- **Elapsed execution time** (`elapsed_ms`, monotonic clock)
- **Peak memory** (`memory.peak` in bytes)
- **CPU time** (`cpu.stat`: `usage_usec`, `user_usec`, `system_usec`)
- **CPU throttling** (`cpu.stat`: `nr_throttled`, `throttled_usec`)

Unavailable or unparseable kernel metrics are reported honestly as `N/A` (CLI / Web UI) or JSON `null` (API)—never fabricated zeros. Explicit zeros emitted by the kernel (e.g., `nr_throttled 0`) are preserved as `0`.

### CLI Output
On clean completion (`exit=0`, not interrupted), Silo prints a compact single-line summary to `stderr`, keeping program `stdout` completely clean:

```text
HI
Silo: Container exited cleanly.
Silo: Summary | exit=0 | elapsed=7.54 ms | mem_peak=2.2 MB | cpu=13.95 ms (user 3.99 ms, sys 9.96 ms) | throttled=0x (0 µs)
```

### Measurement Boundaries
- **`elapsed` / `resources.elapsed_ms`:** Measured with Go's monotonic clock from the pre-exec release handshake (just before signalling the child to call `syscall.Exec`) until `cmd.Wait()` returns. It excludes image resolution, OverlayFS setup, and namespace/cgroup initialization before release.
- **`cpu.stat` counters:** Accumulated by the kernel across the entire cgroup lifetime from PID attachment through the post-exit read (so `cpu` can exceed `elapsed` on very short-lived runs).
- **`silo serve` `duration_ms`:** Covers the end-to-end wall-clock duration of the spawned `silo run` subprocess (`cmd.Start()` → `cmd.Wait()`).

---

## Headless Server & Web Console (`silo serve`)

```bash
# Start locally on http://127.0.0.1:8080
./silo serve --addr 127.0.0.1:8080 --token change-me --max-concurrent 4
```

- Provides an embedded web console at `/` with live SSE telemetry, container controls (freeze/resume/kill), crash history, image cache overview, and an interactive **Sandbox Runner** displaying structured per-run resource metrics alongside stdout/stderr/crash JSON.
- `POST /api/run` receives `ExecutionSummary` from each `silo run` supervisor over a **dedicated per-request anonymous pipe** (`cmd.ExtraFiles` fd `3`, env `SILO_SUMMARY_FD=3`), so concurrent requests cannot mix metrics and no logs are parsed.
- Complete endpoint, authentication, request/response, SSE, and error documentation lives in [**`docs/api.md`**](docs/api.md).

---

## Live TUI Monitor (`silo mon`)

Launch `./silo mon` in an interactive terminal to monitor running containers without a daemon. It provides four views (`Containers`, `Resources`, `Files`, `Crashes`), live memory/CPU/PID bars and Braille charts, OverlayFS layer inspection (`UPPER`/`LOWER`/`WHITE`/`LINK`), log tails, and freeze/resume/kill controls.

---

## Architecture & Repository Layout

```text
silo-core/
  main.go          CLI entrypoint, version (v0.4.3), systemd user-scope delegation
  host.go          RunConfig parsing, namespace spawning, sync handshake, timing & exit flow
  container.go     Child init, OverlayFS pivot_root, /dev & /proc & /sys setup, seccomp & exec
  cgroups.go       Cgroups v2 limits, crash post-mortems, ExecutionSummary & IPC writer
  sandbox.go       Capability dropping, PR_SET_NO_NEW_PRIVS, seccomp-bpf filters (amd64/arm64)
  overlay.go       Ephemeral OverlayFS workspace setup, payload injection, cleanup
  image.go         Image catalog (official minirootfs + Alpine-synthesized runtimes)
  inspect.go       Pre-flight payload detection & interpreter auto-wrapping
  state.go         Live container state manifests, /proc telemetry, log tailing, FS listing
  events.go        Non-crash exit event tracking for web UI notifications
  ps.go            `silo ps` table/quiet listing
  mon.go           Bubble Tea TUI monitor (`silo mon`)
  resources.go     TUI resource bars, charts, and memory composition breakdown
  layout.go        TUI navbar, sidebar, and stacked pane layout
  serve.go         REST + SSE API server, embedded web UI, per-run summary IPC reader
  web/index.html   Embedded single-page web console
  purge.go         Disk reclamation (`silo purge`) and byte formatting
  wrench.go        Rootless environment diagnostics and repair (`silo wrench`)
  thought.go       Annotated `[silo:thought]` educational stderr traces
  *_test.go        Unit tests (including cgroups_test.go, serve_test.go, sandbox_test.go)
tests/
  e2e_test.go      End-to-end rootless container, cgroups, CLI, API & concurrency tests
  test_bench_driver.py  Unit/regression tests for benchmark driver & validator
scripts/
  test.sh          Builds ./silo and runs unit + E2E test suites
  bench.sh         CLI benchmark harness (Silo vs Podman/Docker)
  bench_headless.sh API benchmark harness (`silo serve` vs `podman system service`)
  bench_kvm.sh     Bare-metal KVM/QEMU vs Silo benchmark harness (including M05 mode)
  bench_driver.py  Persistent monotonic benchmark driver & report regenerator
  benchlib.py      Shared validation, statistics, and reporting helpers
docs/
  api.md           Full `silo serve` REST + SSE API specification
  old_readme.md    Archived original v0.1.1 README
  benchmarks/      Historical & publication benchmark datasets and reports
  devlogs/         Development logs
  testing/         Hands-on verification labs
```

Runtime paths (rootless default):
- Images cache: `~/.silo/images`
- Ephemeral runtime state, instances, logs, events, crashes: `$SILO_RUNTIME_DIR`, else `$XDG_RUNTIME_DIR/silo`, else `/tmp/silo-<uid>`.
- Cgroup directory per container: `<cgroup-base>/silo-<host-pid>` (deleted on exit).

---

## Testing

```bash
# Build ./silo and run all unit + rootless E2E tests
bash scripts/test.sh

# Run unit tests only
go test -v ./silo-core/...

# Run E2E tests only (requires prebuilt ./silo)
go test -v -timeout 240s ./tests/...

# Run benchmark harness regression tests (Python, no KVM required)
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest tests/test_bench_driver.py
```

---

## Benchmarks & Documentation

- [**API Specification**](docs/api.md) — Complete `silo serve` REST + SSE reference and `resources` schema.
- [**Concurrency, OverlayFS & Resource Isolation Lab**](docs/testing/v0.3-concurrency-and-isolation.md) — Multi-terminal verification exercises.
- [**Roadmap**](ROADMAP.md) — Project roadmap and milestone status.
- [**Archived v0.1.1 README**](docs/old_readme.md) — Original README before the current rewrite.
- **Benchmark Reports & Evidence:**
  - CLI & API milestones: [`docs/benchmarks/m01-v0.4.3-parity/`](docs/benchmarks/m01-v0.4.3-parity/), [`docs/benchmarks/m02-alpine-3.21-parity/`](docs/benchmarks/m02-alpine-3.21-parity/), [`docs/benchmarks/m03-publication/`](docs/benchmarks/m03-publication/), [`docs/benchmarks/m04-publication/`](docs/benchmarks/m04-publication/)
  - KVM/QEMU bare-metal milestones: [`docs/benchmarks/m02-fedora-baremetal/`](docs/benchmarks/m02-fedora-baremetal/), [`docs/benchmarks/m03-publication-kvm/`](docs/benchmarks/m03-publication-kvm/), [`docs/benchmarks/m04-publication-kvm/`](docs/benchmarks/m04-publication-kvm/), [`docs/benchmarks/m05-publication-kvm/`](docs/benchmarks/m05-publication-kvm/)
  - Note: M05 KVM publication mode is executed unattended on a bare-metal Linux host with `/dev/kvm`: `bash scripts/bench_kvm.sh --publication-m05`.
