# Release Guide

This document describes how to cut and publish a new release for `text-stream`.

## Recommended release model

- Use **SemVer tags** as the source of truth: `vMAJOR.MINOR.PATCH`
- Use **GoReleaser** for build + archive + checksum + GitHub publishing
- Use `make` as the operator interface for repeatable release steps
- Inject build metadata with linker flags:
  - `Version` (SemVer tag or override)
  - `Commit` (git SHA)
  - `BuildDate` (UTC timestamp)

## Build strategy: `make build` vs release build

Recommended approach:

1. Keep a single base build flow.
2. Default `make build` to:
   - `Version=dev`
   - `Commit=$(git rev-parse --short HEAD)`
3. Allow override for release reuse:
   - `make build VERSION=v1.2.3`

This avoids drift between local and release artifacts.

Optional split targets (clean operator UX):

- `make build` (local/dev build)
- `make build-release VERSION=vX.Y.Z` (strict tagged build)
- `make release` (publishes via GoReleaser)

## Prerequisites

- Clean git working tree
- All checks passing (`make static`, `go test ./...`)
- `goreleaser` installed
- GitHub auth configured (`GITHUB_TOKEN` or `gh auth login` + env export)

## Versioning policy (SemVer)

- **PATCH** (`x.y.Z`): bug fixes, docs-only clarifications, internal refactors with no user-facing behavior change
- **MINOR** (`x.Y.z`): backward-compatible features, new flags, new modes, optional integrations
- **MAJOR** (`X.y.z`): breaking CLI/config/protocol changes

If uncertain, treat behavior/contract changes as higher risk and choose the higher bump.

## Changelog categorization and bump guidance

Use one of these categories per entry:

- `feat`: new user-visible capability (**usually MINOR**)
- `fix`: bug fix (**usually PATCH**)
- `perf`: measurable performance improvement (**PATCH** unless behavior contract changes)
- `refactor`: internal change with no behavior change (**PATCH** or no bump if unreleased)
- `security`: vulnerability fix (**PATCH** or **MINOR/MAJOR** if hardening changes behavior)
- `docs`: documentation only (**no version bump by itself**)
- `build/ci/chore`: tooling/automation (**no bump by itself**, unless user-visible release impact)
- `breaking`: explicit breaking change marker (**MAJOR**)

Recommended rule:

- If any `breaking` entry exists -> **MAJOR**
- Else if any `feat` entry exists -> **MINOR**
- Else if any `fix`/`perf`/`security` entry exists -> **PATCH**
- Else -> no release needed

## Suggested changelog sections

- Breaking Changes
- Features
- Fixes
- Security
- Performance
- Internal/Build/CI
- Docs

## Release workflow

1. Ensure main branch is up to date and clean.
2. Run quality gates:
   - `make static`
   - `go test ./...`
3. Determine bump (`major|minor|patch`) from categorized changes.
4. Create and push SemVer tag:
   - `git tag vX.Y.Z`
   - `git push origin vX.Y.Z`
5. Run release automation (local or CI):
   - `make release-check`
   - `make release` (wraps `goreleaser release --clean`)
6. Validate published GitHub release:
   - archives and checksums uploaded
   - release notes/changelog present
   - install steps verified

## Installer behavior requirements

Release tarball must include `install.sh` and both binaries.

- `./install.sh`
  - installs to `$HOME/bin` **only if that directory exists**
  - otherwise fails with clear guidance
- `./install.sh system`
  - Linux only
  - requires root/sudo
  - installs binaries to `/usr/local/bin`

After install, users should verify:

- `agent --version`
- `local-engine --version`

Both should display the expected `Version` and `Commit`.

## GitHub publishing recommendations

- Prefer publishing from CI on tag push (more reproducible than local publishing).
- Use least-privilege token scoped for release publishing.
- Generate checksums and attach them to the release.
- Consider adding artifact signing (e.g., cosign) in a later hardening phase.

## Quick command reference

```bash
# preflight
make static
go test ./...

# tag
git tag vX.Y.Z
git push origin vX.Y.Z

# snapshot (no publish)
make release-snapshot

# publish
make release-check
make release
```
