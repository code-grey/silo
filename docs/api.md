# Silo Serve API Specification

`silo serve` exposes a foreground HTTP/REST + Server-Sent Events (SSE) API alongside an embedded single-page web console (`silo-core/web/index.html`). All endpoints are implemented in [`silo-core/serve.go`](../silo-core/serve.go).

---

## Starting the Server

```bash
./silo serve [flags]
```

| Flag | Default | Description |
|---|---|---|
| `--addr <host:port>` | `127.0.0.1:8080` | Listen address. Binding a non-loopback address without `--token` prints a warning to `stderr`. |
| `--token <secret>` | *(none)* | Require Bearer token authentication on protected API endpoints. |
| `--max-concurrent <n>` | `4` | Max concurrent `POST /api/run` executions (`1..64`). Additional requests receive `429`. |
| `--default-timeout <dur>` | `5s` | Default execution timeout when omitted from `/api/run` (max `60s`). |
| `--default-memory <size>` | `64m` | Default container memory limit when omitted from `/api/run`. |

HTTP server timeouts:
- `ReadHeaderTimeout`: `5s`
- `ReadTimeout`: `10s`
- `IdleTimeout`: `60s`
- `WriteTimeout`: disabled globally so SSE streams remain open; `/api/stream` enforces a `3s` per-frame write deadline.

---

## Authentication

When `--token <secret>` is configured:
- Send `Authorization: Bearer <secret>` on all protected endpoints.
- For `GET /api/stream`, the token may alternatively be passed via query parameter `?token=<secret>` because browser `EventSource` cannot set custom headers.
- Comparisons use constant-time equality (`crypto/subtle.ConstantTimeCompare`).
- Missing or invalid tokens return `401 Unauthorized`:
  ```json
  { "error": "unauthorized: valid bearer token required" }
  ```

Public (unauthenticated) endpoints: `GET /`, `GET /logo.jpg`, `GET /favicon.ico`, `GET /api/health`.

All JSON responses set `Content-Type: application/json; charset=utf-8` and `Cache-Control: no-store`.

---

## Endpoints Overview

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/` | No | Embedded web console UI (`text/html`). |
| `GET` | `/logo.jpg`, `/favicon.ico` | No | Embedded logo/favicon (`image/jpeg`, `max-age=86400`). |
| `GET` | `/api/health` | No | Server, kernel, runtime mode, and host vitals. |
| `GET` | `/api/images` | Yes | Image catalog entries with cache status and on-disk sizes. |
| `GET` | `/api/containers` | Yes | Currently running Silo containers with live cgroup/proc snapshots and log tails. |
| `GET` | `/api/crashes` | Yes | Up to 30 most recent structured crash reports (newest first). |
| `DELETE` | `/api/crashes` | Yes | Deletes all crash report files under `<runtime-dir>/crashes`. |
| `POST` | `/api/run` | Yes | Executes a workload in a fresh isolated container and returns output + resource metrics. |
| `POST` | `/api/containers/{pid}/freeze` | Yes | Freezes an active Silo container via `cgroup.freeze`. |
| `POST` | `/api/containers/{pid}/resume` | Yes | Resumes a frozen Silo container via `cgroup.freeze`. |
| `POST` | `/api/containers/{pid}/kill` | Yes | Terminates an active Silo container via cgroup kill. |
| `GET` | `/api/stream` | Yes | SSE stream pushing live health, container, crash, and exit-event snapshots. |

---

## `GET /api/health`

Returns runtime status and host telemetry from `/proc/meminfo`, `/proc/loadavg`, `/proc/uptime`, and `/proc/self/attr/current`.

```json
{
  "status": "ok",
  "version": "v0.4.3",
  "kernel": "6.8.0-155-generic",
  "mode": "rootless",
  "runtime_dir": "/run/user/1000/silo",
  "apparmor_label": "unconfined",
  "auth_required": false,
  "active_containers": 0,
  "max_concurrent": 4,
  "in_flight_runs": 0,
  "default_memory": "64m",
  "default_timeout": "5s",
  "host_cpus": 4,
  "host_mem_total_bytes": 8324964352,
  "host_mem_used_bytes": 2147483648,
  "host_load_1m": 0.42,
  "host_uptime_sec": 12345
}
```

Host fields (`host_mem_total_bytes`, `host_mem_used_bytes`, `host_load_1m`, `host_uptime_sec`) are omitted if the corresponding `/proc` file cannot be read.

---

## `GET /api/images`

Returns a sorted array of all images in `ImageCatalog`. Directory sizes for cached images are memoized for `30s` (invalidated on directory `mtime` change).

```json
[
  {
    "name": "alpine",
    "description": "Ultra-compact Alpine Linux minirootfs (musl libc, ~3.6MB)",
    "version": "3.21.3",
    "type": "official",
    "cached": true,
    "size_bytes": 8192000
  }
]
```

`type` is `"official"` for base rootfs images and `"synthesized"` for Alpine-based runtime images built via `apk` (`python`, `node`, `ruby`, `perl`, `php`, `java`).

---

## `POST /api/run`

Runs a script (`code`) or explicit command (`command`) inside an ephemeral isolated container.

### Request Limits & Validation
- Maximum JSON body size: `1 MiB` (`http.MaxBytesReader`).
- Trailing JSON data after the first object is rejected with `400 Bad Request`.
- Parameters are validated **before** acquiring a concurrency slot (`429` is only returned for valid requests when `max_concurrent` slots are in use).
- Output capture cap: `1 MiB` each for `stdout` and `stderr` (sets `truncated: true` if exceeded).
- Server-side execution context deadline: `65s` (`maxServeTimeout + 5s`). On cancellation, `silo run` receives `SIGTERM` first (allowing cgroup/state/overlay cleanup) with a `3s` `WaitDelay` before forced `SIGKILL`.

### Request Body

| Field | Type | Required | Description |
|---|---|---|---|
| `image` | `string` | No | Image name from `ImageCatalog` (defaults to `"alpine"`). |
| `code` | `string` | Either `code` or `command` | Script body written to a temporary file with image-appropriate extension (`.py`, `.js`, `.rb`, `.pl`, `.php`, `.bash`, or `.sh`). |
| `command` | `string[]` | Either `code` or `command` | Exact executable and arguments passed after `--` to `silo run`. Ignored if `code` is non-empty. |
| `args` | `string[]` | No | Additional arguments appended when running `code`. |
| `stdin` | `string` | No | Input passed to container `stdin`. |
| `memory` | `string` | No | Memory ceiling (e.g. `"32m"`, `"128m"`). Defaults to `--default-memory`. |
| `pids` | `string` | No | Process ceiling (positive integer or `"max"`). |
| `cpus` | `number` | No | CPU quota in cores (`0` = unlimited, finite, `<= 64`). |
| `timeout` | `string` | No | Wall-clock duration (e.g. `"2s"`, `"500ms"`). Defaults to `--default-timeout`, max `60s`. |
| `net` | `boolean` | No | Share host network namespace when `true` (isolated by default). |
| `init` | `boolean` | No | Run minimal PID 1 reaper/signal forwarder when `true`. |

### Response Body (`200 OK`)

```json
{
  "stdout": "SERVE_OK\n",
  "stderr": "...",
  "exit_code": 0,
  "duration_ms": 48,
  "image": "alpine",
  "resources": {
    "exit_code": 0,
    "elapsed_ms": 7.542,
    "memory_peak_bytes": 2310144,
    "cpu_usage_usec": 13950,
    "cpu_user_usec": 3990,
    "cpu_system_usec": 9960,
    "cpu_throttled_nr": 0,
    "cpu_throttled_usec": 0
  }
}
```

| Field | Type | Description |
|---|---|---|
| `stdout` | `string` | Captured container stdout (capped at `1 MiB`). |
| `stderr` | `string` | Captured supervisor/container stderr (capped at `1 MiB`). |
| `exit_code` | `number` | Process exit code (`124` on timeout, `128+sig` on signal termination, `1` on cgroup catastrophe). |
| `duration_ms` | `number` | End-to-end API wall-clock time (`cmd.Start()` through `cmd.Wait()`). |
| `image` | `string` | Resolved image name. |
| `truncated` | `boolean` | Omitted unless stdout or stderr exceeded `1 MiB`. |
| `crash_report` | `CrashReport \| null` | Omitted unless a new crash report was written for a non-zero exit. |
| `resources` | `ExecutionSummary \| null` | Always present. Structured per-execution metrics from the supervisor, or `null` if unavailable (e.g. rejected request, setup failure, or IPC failure). |
| `error` | `string` | Omitted on `200 OK`; describes error on `4xx`/`5xx`. |

### Structured `resources` Schema (`ExecutionSummary`)

Metrics are collected by the `silo run` supervisor **after the child exits and before cgroup teardown**, regardless of whether `cpus` is configured, and sent back to `silo serve` over a **dedicated per-request anonymous pipe** (`cmd.ExtraFiles` fd `3`, env `SILO_SUMMARY_FD=3`, `64 KiB` read cap). Concurrent `/api/run` calls cannot mix results, no human-readable logs are parsed, and the untrusted container child never inherits the pipe fd or env var.

Unavailable or malformed kernel metrics are always emitted as JSON `null` — never fabricated zeros. Explicit kernel zeros (e.g., `nr_throttled 0`) are preserved as `0`.

| Field | Type | Source & Notes |
|---|---|---|
| `exit_code` | `number` | Final container exit status (including `1` on OOM/PID catastrophe or `124` on timeout). |
| `elapsed_ms` | `number` | Monotonic execution duration in milliseconds (3-decimal precision) from pre-exec release handshake (`goW`) until `cmd.Wait()` returns. |
| `memory_peak_bytes` | `number \| null` | Cgroups v2 `memory.peak` in bytes (`null` if missing/unsupported). |
| `cpu_usage_usec` | `number \| null` | Cgroups v2 `cpu.stat` `usage_usec`. |
| `cpu_user_usec` | `number \| null` | Cgroups v2 `cpu.stat` `user_usec`. |
| `cpu_system_usec` | `number \| null` | Cgroups v2 `cpu.stat` `system_usec`. |
| `cpu_throttled_nr` | `number \| null` | Cgroups v2 `cpu.stat` `nr_throttled`. |
| `cpu_throttled_usec` | `number \| null` | Cgroups v2 `cpu.stat` `throttled_usec`. |

> **Measurement Boundary Note:** `duration_ms` covers the full HTTP-spawned `silo run` subprocess (`cmd.Start()` → `cmd.Wait()`). `resources.elapsed_ms` covers only the container payload window (post-release handshake → `cmd.Wait()`), excluding image resolution and setup. Meanwhile, `cpu.stat` counters span the entire cgroup lifetime from PID attachment through post-exit read, so `cpu_usage_usec` can exceed `elapsed_ms` on very short-lived runs.

### Error Status Codes
- `400 Bad Request` — Invalid JSON, trailing body data, unknown image, bad memory/pids/cpus/timeout, or missing both `code` and `command` (`resources` is `null`).
- `401 Unauthorized` — Missing or invalid Bearer token.
- `429 Too Many Requests` — `max_concurrent` active runs reached.
- `500 Internal Server Error` — Scratch directory allocation failure or recovered handler panic.

### `curl` Examples

```bash
# Command array execution with resource limits
curl -sS -X POST http://127.0.0.1:8080/api/run \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "image": "alpine",
    "command": ["/bin/sh", "-c", "echo SERVE_OK"],
    "memory": "32m",
    "pids": "16",
    "cpus": 0.5,
    "timeout": "5s"
  }'

# Code submission execution
curl -sS -X POST http://127.0.0.1:8080/api/run \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "image": "python",
    "code": "print(sum(range(1000)))",
    "memory": "64m",
    "timeout": "5s"
  }'
```

---

## `GET /api/containers`

Returns live Silo container views (`serveContainerView[]`). Top-level snapshot fields from `LiveContainerSnapshot` are serialized in PascalCase; nested `State` (`ContainerState`) and `log_tail` use snake_case.

```json
[
  {
    "State": {
      "pid": 12345,
      "start_ticks": "987654",
      "image": "alpine",
      "payload": "/bin/sh",
      "args": ["/bin/sh", "-c", "sleep 30"],
      "started_at": "2026-12-20T12:00:00.000000000Z",
      "cgroup_dir": "/sys/fs/cgroup/user.slice/user-1000.slice/user@1000.service/silo-12345",
      "instance_dir": "/run/user/1000/silo/instances/inst-1234",
      "lower_dir": "/home/user/.silo/images/alpine/rootfs",
      "upper_dir": "/run/user/1000/silo/instances/inst-1234/upper",
      "merged_dir": "/run/user/1000/silo/instances/inst-1234/merged",
      "log_path": "/run/user/1000/silo/logs/inst-1234.log",
      "memory_limit_bytes": "52428800",
      "pids_limit": "50",
      "cpus_limit": 0.5,
      "timeout": "5s"
    },
    "Alive": true,
    "Frozen": false,
    "MemCurrent": 1048576,
    "MemPeak": 2097152,
    "MemMax": 52428800,
    "MemAnon": 524288,
    "MemFile": 262144,
    "MemKernel": 262144,
    "PIDsCurrent": 1,
    "PIDsMax": 50,
    "CPUUsageUsec": 12000,
    "CPUUserUsec": 5000,
    "CPUSysUsec": 7000,
    "CPUThrottled": 0,
    "Namespaces": { "pid": "pid:[...]", "mnt": "mnt:[...]" },
    "ChildProcInfo": "sleep",
    "Uptime": 4500000000,
    "log_tail": ["...up to 8 trailing lines..."]
  }
]
```

---

## Container Control Endpoints

- `POST /api/containers/{pid}/freeze`
- `POST /api/containers/{pid}/resume`
- `POST /api/containers/{pid}/kill`

Each endpoint validates that `{pid}` matches a currently active Silo container manifest (guarding against PID reuse via `start_ticks` and cgroup path) before writing to cgroups. Arbitrary host PIDs cannot be signalled.

- `200 OK`: `{"status": "<action>_ok", "pid": 12345}`
- `400 Bad Request`: invalid PID format
- `404 Not Found`: active Silo container PID not found
- `500 Internal Server Error`: kernel/cgroup control error

---

## `GET /api/crashes` & `DELETE /api/crashes`

- `GET /api/crashes` returns up to 30 recent `CrashReport` objects (newest first; `[]` if none).
- `DELETE /api/crashes` clears all crash dumps in `<runtime-dir>/crashes` and returns `{"status":"cleared"}`.

`CrashReport` fields:

```json
{
  "timestamp": "2026-12-20T12:00:00Z",
  "container_pid": 12345,
  "failure_reason": "OUT_OF_MEMORY_KILL",
  "memory_limit_bytes": "52428800",
  "peak_memory_bytes": "52428800",
  "oom_kills": 1,
  "limit_hit_max": "1",
  "pids_limit": "50",
  "pids_max_hits": 0,
  "cpus_limit": 0,
  "timeout_duration": "",
  "cpu_usage_usec": 0,
  "cpu_throttled_nr": 0,
  "cpu_throttled_usec": 0,
  "log_path": "/run/user/1000/silo/logs/inst-1234.log"
}
```

Known `failure_reason` values include `OUT_OF_MEMORY_KILL`, `PID_LIMIT_BREACHED`, `TIME_LIMIT_EXCEEDED`, and `MANUAL_KILL` (exit events streamed under `endings` use `CLEAN_EXIT`, `ERROR_EXIT`, `SIGNAL_EXIT`, and `SETUP_FAILURE`).

---

## `GET /api/stream` (SSE)

Streams live state snapshots as Server-Sent Events (`Content-Type: text/event-stream`).

- Concurrent subscriber cap: `32` (`429 Too Many Requests` when full).
- Shared snapshot cache TTL: `400ms` across all connected clients.
- Emit interval: `500ms` (with an immediate initial frame on connect).
- Per-frame write deadline: `3s`.
- Closes promptly on client disconnect or server shutdown (`SIGINT`/`SIGTERM`).

Frame format:

```text
data: {"timestamp":"2026-12-20T12:00:00.000000000Z","health":{...},"containers":[...],"crashes":[...],"endings":[...]}

```
