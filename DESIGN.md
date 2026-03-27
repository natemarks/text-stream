# DESIGN: Linux STT Text Injector

This document captures the detailed architecture, behavior decisions, and rollout plan for the Linux STT Text Injector project.

## Goals and scope

PoC objective: validate reliable transcript-to-text injection in desktop applications.

PoC scope:

- one desktop session (X11 or Wayland)
- one active target at a time
- final transcript chunks only

Primary user promise: **reliable text insertion** (latency optimization is secondary).

## Architecture

### Components

- **Source**: local test stream or remote STT stream
- **Engine**: normalizes transcript events and emits commit requests
- **Injector backend**:
  - IME backend (`IBus`/`Fcitx5`)
  - Clipboard backend (`wl-copy`, `xclip`, `xsel`) + paste trigger
- **Control plane**: local IPC for start/stop/mode/status

### Data flow

1. Source emits transcript events (`partial`/`final`)
2. Engine applies policy (final-only for PoC)
3. Injector backend performs text insertion
4. Target app receives text in focused input

## Service model

Recommended runtime:

- `systemd --user` service for lifecycle management
- restart on failure
- logs via journald
- local IPC endpoint (Unix socket preferred)

Rationale:

- decouples hotkey/UI controls from engine runtime
- provides stable startup/shutdown semantics
- enables diagnostics and health checks

## Injection model and desktop constraints

Two targeting modes:

1. **Focus-based targeting (default)**
   - text is injected into whichever input currently has focus
   - user selects destination by focusing window before speaking

2. **Target-lock mode (advanced, later)**
   - user locks a specific destination window
   - injector keeps sending there until lock is cleared

Notes:

- IME mode naturally follows focused text input through the desktop IM framework.
- Clipboard mode requires paste-trigger behavior per app profile.
- On Wayland, arbitrary window control is restricted by design; prefer focus-based and compositor-approved paths.

### X11 vs Wayland backend suitability

- **Clipboard + paste backend** is practical on both X11 and Wayland.
  - X11 is typically more permissive for synthetic key events.
  - Wayland commonly allows clipboard writes but may restrict synthetic paste triggers depending on compositor/policy.
- **IME backend (`IBus`/`Fcitx5`) is not Wayland-only**; it is used on both X11 and Wayland sessions.
  - Reliability depends on target app/toolkit IME integration (GTK/Qt usually better than some custom UIs/terminals).
  - IME behavior and setup can vary by desktop environment/compositor.

Operational takeaway:

- Keep clipboard+paste for PoC validation across sessions.
- Evolve toward IME-default where integration is supported, while retaining clipboard fallback for app/session gaps.

## Tracer path: PoC using clipboard + paste first

Build this first to validate transport, policies, and observability.

Sequence:

1. Local test engine emits final transcript text
2. Injector sets clipboard content
   - Wayland: `wl-copy`
   - X11: `xclip -selection clipboard` or `xsel --clipboard`
3. Injector sends paste shortcut to focused target
   - many apps: `Ctrl+V`
   - many terminals: `Ctrl+Shift+V`
4. Logging confirms each stage and latency

Tracer example:

- source emits `"git status"`
- engine marks event as committable
- clipboard backend writes `git status`
- injector triggers paste in focused terminal
- terminal input line now contains `git status`

## Local test engine design (Go)

The local engine should be deterministic and easy to script.

### Transport

- Unix domain socket or localhost WebSocket
- newline-delimited JSON messages

### Protocol-parity recommendation

Support the same subscription model used by future remote sources.

- Keep **Unix domain socket as the default** for same-host development
- Optionally expose a **localhost-only WebSocket endpoint** for protocol parity
- Use one shared event envelope/schema so engine behavior is identical regardless of source

### Example message schema

```json
{
  "type": "transcript",
  "id": "evt-001",
  "final": true,
  "text": "hello from local test",
  "ts": "2026-03-26T12:00:00Z"
}
```

### Local source modes

- **stdin mode**: each entered line becomes a final transcript
- **file replay mode**: emit fixture lines at fixed interval
- **scripted mode**: emit partial/final pairs for timing tests

### Injector behavior in local testing

- connect to local engine endpoint
- ignore partial events for PoC
- for each final event:
  - write clipboard
  - trigger paste
  - emit result telemetry

## PoC behavioral decisions (current baseline)

### Core processing behavior

- Commit policy: **final-only** events in Phase 1
- Dedupe policy: drop duplicates by `(id, text)` within `60s` TTL
- Ordering policy: process **as-received**; detect/log out-of-order arrivals
- Input size limit: max `4 KiB` text per event; reject larger payloads
- Encoding policy: require valid UTF-8; normalize `\r\n` to `\n`; reject invalid bytes
- Newline policy: paste multiline text exactly as-is (single-line mode is a later option)

### Injection + retry behavior

- Focus handling (PoC): no hard focus verification; best-effort paste
- Telemetry should include active app/window identity when detectable
- Unknown app paste shortcut default: `Ctrl+V`
- Terminal override: `Ctrl+Shift+V` via app profile
- If clipboard write succeeds but paste trigger fails:
  - one bounded retry at `200ms ± 50ms` jitter
  - then surface error (no unbounded retries)

### Error taxonomy (stable codes)

- `CLIPBOARD_WRITE_FAILED`
- `PASTE_TRIGGER_FAILED`
- `PERMISSION_BLOCKED`
- `INVALID_EVENT`
- `DEDUP_DROPPED`
- `TIMEOUT`

### Logging + observability baseline

Required event log fields:

- `event_id`, `source_ts`, `recv_ts`, `inject_start_ts`, `inject_end_ts`
- `backend`, `session_type`, `result`, `error_code`

Logging sensitivity default:

- do not include raw transcript text in normal logs
- include checksum/hash metadata for correlation
- standard format: `text_hash` = SHA-256 of normalized text, plus `text_len`
- no raw text in info logs

Example structured log event:

```json
{
  "event_id": "evt-001",
  "source_ts": "2026-03-26T12:00:00Z",
  "recv_ts": "2026-03-26T12:00:00.040Z",
  "inject_start_ts": "2026-03-26T12:00:00.045Z",
  "inject_end_ts": "2026-03-26T12:00:00.112Z",
  "backend": "clipboard",
  "session_type": "wayland",
  "result": "success",
  "error_code": "",
  "text_hash": "sha256:5f4dcc3b5aa765d61d8327deb882cf99a4b6d6b8d3f3f89c77f5273b0f0f8d96",
  "text_len": 21,
  "active_app": "org.gnome.Terminal",
  "latency_ms": 72
}
```

Example structured log event (failure):

```json
{
  "event_id": "evt-002",
  "source_ts": "2026-03-26T12:00:01Z",
  "recv_ts": "2026-03-26T12:00:01.022Z",
  "inject_start_ts": "2026-03-26T12:00:01.027Z",
  "inject_end_ts": "2026-03-26T12:00:01.281Z",
  "backend": "clipboard",
  "session_type": "wayland",
  "result": "failure",
  "error_code": "PASTE_TRIGGER_FAILED",
  "text_hash": "sha256:8a8f0e7c3d8534f733b6b1d9f8a4232ec3a3dc9534d7f09de138f4f5c6aa0f62",
  "text_len": 14,
  "active_app": "org.gnome.Terminal",
  "latency_ms": 254,
  "retry_count": 1
}
```

### Health + control plane

- Minimal control commands: `start`, `stop`, `status`, `set-mode`, `health`
- Healthy means:
  - source connected (or local source active)
  - injector backend ready
  - rolling error rate below threshold (`last 200 events`, `error_rate < 2%`)
- Session detection fallback:
  - if X11/Wayland detection is inconclusive, fail with actionable diagnostics
  - do not guess backend/tooling

### Config + resource bounds

- Per-app paste mappings live in versioned user config
  - e.g. `~/.config/.../profiles.yaml`
- Dedupe cache bounds: TTL + max entries (e.g. `10,000`) with LRU eviction

### Security posture for source connections

- Local-only mode may allow no-auth when explicitly configured
  - scope limited to Unix socket or localhost bind
- Any remote/multi-host source requires token auth at minimum
- Prefer mTLS for production multi-host deployments

## Proposed Go project layout

```text
cmd/agent/main.go
cmd/local-engine/main.go
internal/engine/stream.go
internal/engine/policy.go
internal/injector/injector.go
internal/injector/clipboard/clipboard.go
internal/injector/ime/ime.go
internal/control/socket.go
internal/session/detect.go
internal/telemetry/logging.go
```

Key interface:

```go
type Injector interface {
    Inject(ctx context.Context, text string) error
    Name() string
}
```

Keep this boundary stable so backends can evolve independently.

## Future plan: remote transcript sources (subscription model)

After PoC validation, the source layer should support remote event subscriptions while preserving engine/injector boundaries.

### Recommended source contract

- Define a source interface around long-lived stream consumption (subscribe/receive/unsubscribe)
- Require stable event IDs and timestamps for dedupe + observability
- Keep event schema versioned (for forward/backward compatibility)
- Preserve transport-agnostic `transcript` envelope (`partial`/`final`, `id`, `text`, `ts`, optional metadata)

### Candidate transports and Go libraries

1. **WebSocket streams**
   - `github.com/coder/websocket`
   - `nhooyr.io/websocket`
   - `net/http`
2. **gRPC server streaming**
   - `google.golang.org/grpc`
3. **NATS pub/sub or JetStream**
   - `github.com/nats-io/nats.go`
4. **MQTT topics**
   - `github.com/eclipse/paho.mqtt.golang`
5. **Redis Streams**
   - `github.com/redis/go-redis/v9`

### Connection behavior requirements

- bounded reconnect with exponential backoff + jitter
- authentication and authorization at source boundary
  - local-only explicit mode may allow no-auth on Unix socket/localhost
  - remote/multi-host mode requires token minimum; prefer mTLS in production
- bounded internal queues and backpressure policy
- explicit delivery semantics (`at-least-once` + engine dedupe is practical default)
- health/status reporting for subscription state (connected, degraded, reconnecting)

### Migration path

1. Keep local source as baseline with deterministic replay
2. Add remote source adapter behind same source interface
3. Reuse the same schema and event policy in both paths
4. Promote remote adapters incrementally (WebSocket/gRPC first), retain local source for diagnostics

## Delivery plan

### Phase 1

- Go local engine + clipboard injector PoC
- end-to-end tracer test and logs

### Phase 2

- package as `systemd --user` service
- add control socket and health/status commands

### Phase 3

- implement `IBus`/`Fcitx5` backend
- make IME default, keep clipboard fallback

### Phase 4

- add target-lock mode and app profiles
- harden reliability and observability

## PoC acceptance criteria

- local engine emits deterministic final transcript events
- injector receives and inserts text into focused GUI target
- validated in at least one terminal emulator and one text editor
- structured logs include stage timestamps and outcome
- service can be started/stopped under user service manager
- success rate `>= 98%` over `500` events
- p95 end-to-end latency `< 250ms` in local mode
- if either metric fails, block Phase 2 by default (waiver requires explicit risk note)
