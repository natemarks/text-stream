# Execution Checklist: Build `agent` and `local-engine`

This checklist translates the implementation plan into concrete, file-by-file tasks.

## Test conventions (applies to all milestones)

- Prefer table-driven tests for policy/validation logic.
- Keep unit tests deterministic (no wall-clock sleeps unless unavoidable).
- For timing logic, inject a fake clock and deterministic jitter source.
- Run milestone tests with:
  - `go test ./...`
  - `make static`

## Milestone 0 — Contracts and guardrails first

### `DESIGN.md`
- [ ] Add a short “Implementation status” section with milestone checkboxes.
- [ ] Confirm canonical event schema fields and error-code list are marked **normative**.

### `internal/engine/events.go`
- [ ] Add error values mapped to taxonomy (`INVALID_EVENT`, etc.) or a clear mapping comment.
- [ ] Add `Validate(maxTextBytes int)` tests for:
  - [ ] wrong `type`
  - [ ] empty `id`
  - [ ] invalid UTF-8
  - [ ] text length over 4 KiB
- [ ] Add tests for `NormalizeText` (`\r\n` -> `\n`).

### `internal/engine/policy.go`
- [ ] Add tests for final-only commit policy.
- [ ] Add tests for non-transcript events not being committed.

### `internal/telemetry/logging.go`
- [ ] Add tests for `HashNormalizedText`:
  - [ ] same logical text with `\r\n` and `\n` hashes identically
  - [ ] expected `sha256:<hex>` format
  - [ ] `text_len` from normalized text

### How to test Milestone 0
- [ ] Run: `go test ./internal/engine ./internal/telemetry`.
- [ ] Add negative tests that assert explicit error values (not generic errors).
- [ ] Verify accepted baseline behavior:
  - [ ] final-only policy matches decisions in `DESIGN.md`
  - [ ] invalid input is rejected consistently
  - [ ] text hashing never requires raw-text logging

---

## Milestone 1 — Local source MVP (`stdin` + Unix socket)

### Create `internal/source/local/server.go`
- [ ] Implement Unix socket listener.
- [ ] Emit newline-delimited JSON events to connected subscribers.
- [ ] Handle subscriber disconnects gracefully.

### Create `internal/source/local/stdin.go`
- [ ] Read stdin line-by-line.
- [ ] Convert each line to `TranscriptEvent{Type: transcript, Final: true}`.
- [ ] Generate stable event IDs (monotonic counter with prefix).
- [ ] Timestamp with UTC RFC3339Nano.

### Create `internal/source/local/mode.go`
- [ ] Dispatch runtime mode (`stdin|file|scripted`) with stdin implemented first.
- [ ] Return explicit “not implemented” for file/scripted until added.

### Update `cmd/local-engine/main.go`
- [ ] Wire config + mode runner.
- [ ] Start Unix socket server and publish events from stdin mode.
- [ ] Add shutdown handling (`SIGINT`/`SIGTERM`).

### Create tests
- [ ] `internal/source/local/stdin_test.go` (line parsing -> events).
- [ ] `internal/source/local/server_test.go` (subscriber receives NDJSON events).

### How to test Milestone 1
- [ ] Unit tests:
  - [ ] stdin parser emits one final event per line
  - [ ] generated IDs are unique and deterministic in test mode
  - [ ] timestamps are UTC and parse as RFC3339Nano
- [ ] Integration test:
  - [ ] start server on temp Unix socket
  - [ ] connect a test subscriber
  - [ ] assert NDJSON event shape and field values
- [ ] Manual smoke:
  - [ ] run `local-engine --mode stdin --listen unix:///tmp/text-stream-local-engine.sock`
  - [ ] type 2-3 lines and confirm subscriber receives matching events

---

## Milestone 2 — Agent event-consume pipeline (no real injection yet)

### Create `internal/agent/runner.go`
- [ ] Build core loop: subscribe -> validate -> normalize -> policy -> dedupe -> inject.
- [ ] Return structured outcome for each processed event (success/failure/drop).

### Create `internal/agent/dedupe.go`
- [ ] Implement TTL-based dedupe cache keyed by `(id,text)`.
- [ ] Add bounded LRU max entries (default 10,000).

### Create `internal/agent/health.go`
- [ ] Track rolling window of last 200 outcomes.
- [ ] Compute `error_rate` and derived status (`healthy|degraded|unhealthy`).

### Create `internal/agent/errors.go`
- [ ] Centralize mapping from internal errors to external error codes.

### Update `cmd/agent/main.go`
- [ ] Add `run` behavior to connect to source and start runner.
- [ ] Keep JSON startup output optional behind `--print-config`.
- [ ] Add graceful shutdown.

### Create tests
- [ ] `internal/agent/dedupe_test.go`
- [ ] `internal/agent/runner_test.go` (use fake source + fake injector)
- [ ] `internal/agent/health_test.go`

### How to test Milestone 2
- [ ] Unit tests:
  - [ ] dedupe drops repeats within TTL and allows after expiry
  - [ ] dedupe LRU cap evicts oldest entries when full
  - [ ] health computes rolling `error_rate` over exactly 200 events
- [ ] Runner integration test (all in-process fakes):
  - [ ] input: partial event -> not injected
  - [ ] input: final valid event -> injected once
  - [ ] input: duplicate final event -> dropped with `DEDUP_DROPPED`
  - [ ] input: oversize/invalid UTF-8 -> `INVALID_EVENT`
- [ ] Assert structured outcomes include `result`, `error_code`, and retry count default `0`.

---

## Milestone 3 — Clipboard injector backend

### Create `internal/injector/clipboard/clipboard.go`
- [ ] Implement clipboard write command selection by session:
  - [ ] Wayland: `wl-copy`
  - [ ] X11: `xclip`/`xsel`
- [ ] Implement paste trigger with app profile mapping.

### Create `internal/injector/clipboard/retry.go`
- [ ] Implement one bounded retry with `200ms ± 50ms` jitter.
- [ ] Emit retry count in processing result for telemetry.

### Create `internal/injector/clipboard/runner.go`
- [ ] Add `CommandRunner` abstraction for exec/testability.

### Update `internal/session/detect.go`
- [ ] Add explicit diagnostic payload for unknown session detection.

### Create tests
- [ ] `internal/injector/clipboard/clipboard_test.go`
- [ ] `internal/injector/clipboard/retry_test.go`
- [ ] verify failure maps to `PASTE_TRIGGER_FAILED`.

### How to test Milestone 3
- [ ] Unit tests with fake `CommandRunner`:
  - [ ] Wayland chooses `wl-copy`
  - [ ] X11 chooses `xclip`/`xsel` path correctly
  - [ ] unknown session returns actionable diagnostic
- [ ] Retry tests:
  - [ ] first paste failure + second success => success with `retry_count=1`
  - [ ] first + retry fail => `PASTE_TRIGGER_FAILED`
  - [ ] no unbounded retries occur
- [ ] Manual smoke on desktop:
  - [ ] focus terminal/editor
  - [ ] inject sample text
  - [ ] confirm one paste only (no duplicates)

---

## Milestone 4 — Control plane (`start/stop/status/set-mode/health`)

### Create `internal/control/server.go`
- [ ] Implement Unix socket control server with request/response JSON.
- [ ] Validate command names and args.

### Create `internal/control/handlers.go`
- [ ] Implement handlers for:
  - [ ] `start`
  - [ ] `stop`
  - [ ] `status`
  - [ ] `set-mode`
  - [ ] `health`

### Create `internal/control/client.go`
- [ ] Simple client helper for local CLI control/testing.

### Update `cmd/agent/main.go`
- [ ] Add subcommands or flags to send control commands.

### Create tests
- [ ] `internal/control/server_test.go`
- [ ] `internal/control/client_test.go`

### How to test Milestone 4
- [ ] Start control server on temp Unix socket in tests.
- [ ] Roundtrip each command (`start|stop|status|set-mode|health`) via client.
- [ ] Validate unknown command returns structured non-OK response.
- [ ] Verify socket permissions and same-user access assumptions.
- [ ] Manual check:
  - [ ] run agent
  - [ ] send `status` and `health`
  - [ ] confirm values match runtime state

---

## Milestone 5 — Remaining local-engine modes

### Create `internal/source/local/file_replay.go`
- [ ] Load replay fixture file.
- [ ] Emit at fixed interval.
- [ ] Preserve deterministic IDs/order.

### Create `internal/source/local/scripted.go`
- [ ] Emit scripted partial/final event sequences with timing control.

### Update `cmd/local-engine/main.go`
- [ ] Expose mode-specific flags (`--replay-file`, `--interval`).

### Create tests
- [ ] `internal/source/local/file_replay_test.go`
- [ ] `internal/source/local/scripted_test.go`

### How to test Milestone 5
- [ ] File replay tests:
  - [ ] fixture lines emit in deterministic order
  - [ ] interval is respected (with fake clock/timer where possible)
  - [ ] EOF handling closes stream cleanly
- [ ] Scripted mode tests:
  - [ ] partial/final sequence exactly matches script definition
  - [ ] timing offsets are applied deterministically
- [ ] Integration test:
  - [ ] run mode -> connect subscriber -> assert full sequence fidelity

---

## Milestone 6 — Config and profiles

### Update `internal/config/config.go`
- [ ] Add config file load + env override helpers.
- [ ] Validate bounds (e.g., max text bytes > 0, health window > 0).

### Create `internal/config/profiles.go`
- [ ] Define app profile schema for paste keybind overrides.

### Create `internal/config/load.go`
- [ ] Resolve config path (default in `~/.config/...`).
- [ ] Parse and validate YAML/JSON format.

### Create tests
- [ ] `internal/config/load_test.go`
- [ ] `internal/config/profiles_test.go`

### How to test Milestone 6
- [ ] Config load tests:
  - [ ] default-only config
  - [ ] file overrides defaults
  - [ ] env overrides file
  - [ ] invalid bounds fail fast with clear errors
- [ ] Profile tests:
  - [ ] default `Ctrl+V` fallback
  - [ ] terminal override `Ctrl+Shift+V`
  - [ ] unknown app uses default profile
- [ ] Manual check:
  - [ ] place sample config/profile file in expected path
  - [ ] run binaries and confirm applied values in status output

---

## Milestone 7 — Packaging and ops polish

### Create `packaging/systemd/text-stream-agent.service`
- [ ] User service template with restart policy and environment file support.

### Update `README.md`
- [ ] Add quickstart commands for both apps.
- [ ] Link to `DESIGN.md` and this checklist.

### Optional docs
- [ ] `docs/OPERATIONS.md` for troubleshooting and health interpretation.

### How to test Milestone 7
- [ ] Validate service unit syntax: `systemd-analyze verify packaging/systemd/text-stream-agent.service`.
- [ ] User service smoke:
  - [ ] `systemctl --user daemon-reload`
  - [ ] `systemctl --user start text-stream-agent`
  - [ ] `systemctl --user status text-stream-agent`
- [ ] Confirm journald logs include required structured fields.

---

## Milestone 8 — Validation gates

### `Makefile`
- [ ] Ensure `make static` is green.
- [ ] Add `make test` target for `go test ./...`.

### Test execution
- [ ] Run deterministic integration test: local-engine -> agent -> fake injector.
- [ ] Run manual desktop smoke test with real clipboard backend.

### PoC exit criteria
- [ ] Measure success rate over 500 events (`>= 98%`).
- [ ] Measure p95 latency in local mode (`< 250ms`).
- [ ] If either misses, document waiver/risk or block Phase 2.

### How to test Milestone 8
- [ ] CI/local gate:
  - [ ] `make static`
  - [ ] `go test ./...`
- [ ] Deterministic integration benchmark:
  - [ ] drive 500 events from local-engine replay fixture
  - [ ] collect outcomes and latency metrics from structured logs
  - [ ] compute success rate and p95 latency from captured data
- [ ] Manual desktop smoke (one terminal + one editor) and record pass/fail notes.

---

## Immediate next 5 coding tasks (recommended)

1. [ ] Implement `internal/source/local/stdin.go`.
2. [ ] Implement `internal/source/local/server.go`.
3. [ ] Implement `internal/agent/runner.go` with fake injector path.
4. [ ] Add tests for `internal/engine/events.go` and `internal/engine/policy.go`.
5. [ ] Wire `cmd/local-engine` and `cmd/agent` run loops end-to-end (without real clipboard yet).
