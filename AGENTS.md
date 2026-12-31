# AGENTS.md

GitOwl is a native macOS Git desktop client built with Go and MyGo (`v0.11.1`).

Read [CONTEXT.md](CONTEXT.md) for domain context and `docs/adr/` for architecture
decisions before making non-trivial changes.

## Hard rules

- **MyGo UI & threading.** Run UI mutations on the UI thread via `post`/`win.Update`,
  never from background goroutines. Keep `updater.Plugin` initialized via
  `mygo.Use(updater.Plugin)` in `cmd/gitowl/main.go` before `mygo.App.Run`.
- **No silent outbound failures.** Log or surface errors from GitHub/network
  requests instead of swallowing them. For unauthenticated GitHub Releases API
  checks, keep the `/releases/latest` web redirect fallback on HTTP `403`/`429`.
- **Release CI & fallback.** `.github/workflows/main.yml` defaults to building
  macOS releases on `ubuntu-24.04` via `ShintoKosei/apple-cross-action`, while
  keeping `macos-latest` (`builder: macos`) as a fallback. Always pass
  `MYGO_UPDATER_PRIVATE_KEY` and upload `*.tar.gz`, `update-darwin-arm64.json`,
  and any `*.delta` assets alongside the `.dmg`.
- **Testing discipline.** Keep targeted unit tests fast and deterministic; avoid
  relying on wall-clock sleeps. Run `gofmt`, `go vet ./...`, and `go build ./...`
  before committing.

## Feature checklist

- **New menu action / command:** wire in `internal/desktop/`, register label and
  accelerator, and update `installMenus` in `cmd/gitowl/main.go`.
- **Updater / release change:** keep `mygo.json` (`version`, `updates`),
  `cmd/gitowl/main.go`, and `.github/workflows/main.yml` in sync.
- **UI copy / localization:** update `internal/locales/` (`en` source).

## Commands

```sh
gofmt -l .
go vet ./...
go build ./...
go test -v ./internal/desktop -run 'TestCompareVersions|TestFetchLatestRelease'
./scripts/build-macos.sh
./scripts/release.sh <version> [--push]
```

## Agent skills

### Issue tracker

Issues for this repository are tracked in GitHub Issues. See `docs/agents/issue-tracker.md`.

### Triage labels

Issue `Status:` values use the canonical roles: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, and `wontfix`, plus `complete` for issues that are done. See `docs/agents/triage-labels.md`.

### Domain docs

Use a single-context `CONTEXT.md` and root `docs/adr/`. See `docs/agents/domain.md`.
