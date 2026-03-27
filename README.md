# Linux STT Text Injector

Linux speech-to-text (STT) injector service that inserts recognized text into the active application.

Current backend strategy:

1. Clipboard + paste (PoC tracer path)
2. IME (`IBus`/`Fcitx5`) as long-term default, with clipboard fallback

The injector engine is designed to consume transcript events from local sources during development and remote sources in normal operation.

## Project status

- Phase: PoC architecture and behavior baseline defined
- Primary PoC promise: **reliable text insertion**
- Quality gate for PoC progression:
  - success rate `>= 98%` over `500` events
  - p95 end-to-end latency `< 250ms` in local mode

## High-level architecture

- **Source**: local test stream or remote STT stream
- **Engine**: normalizes transcript events and applies policy
- **Injector backend**: clipboard/paste now, IME integration next
- **Control plane**: local IPC for lifecycle + status

See [DESIGN.md](./DESIGN.md) for complete architecture, behavior decisions, and tradeoffs.

## Why Go

Go is the recommended implementation language for this phase because it provides:

- straightforward `systemd --user` daemonization
- solid stdlib support for sockets/JSON/timeouts/process control
- fast build/test loop and cross-platform distribution ergonomics

## Documentation map

- [DESIGN.md](./DESIGN.md): detailed architecture, policies, logging schema, health model, security model, and roadmap

## Static quality checks

Run the project quality gate with:

```bash
make static
```

The `static` target runs:

- `go fmt`
- `deadcode`
- `govulncheck`
- `golangci-lint`
- `goimports` (check mode)
- `go vet`
- `gocyclo`

## Backend/session compatibility note

- Clipboard + paste is practical on both X11 and Wayland, but synthetic paste triggering is generally more constrained on Wayland.
- IME (`IBus`/`Fcitx5`) is not Wayland-only; it can work on both X11 and Wayland where app/toolkit IME integration exists.
