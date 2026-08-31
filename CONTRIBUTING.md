# Contributing to whyrun

First off — thank you for taking the time to contribute! 🎉 whyrun stays small
on purpose: a single static binary, **only the Go standard library**, and
predictable cross-platform behaviour. Please keep that spirit in mind.

## 🐛 Reporting issues

When opening an issue, include:

1. Output of `whyrun version`.
2. Operating system and architecture (`uname -a` on Unix, `winver` on Windows).
3. The exact command you ran and its output (redact sensitive command lines).
4. Whether running with elevated privileges changes the result (some `/proc`
   data or `lsof` output is restricted to the owner / root).

## 🔀 Pull request workflow

1. Fork and create a branch from `main`: `feat/<short-topic>` / `fix/<topic>`.
2. Follow the [Angular commit convention](https://www.conventionalcommits.org/):
   - `feat: add udp socket discovery on darwin`
   - `fix: parse bracketed IPv6 endpoints`
   - `docs: clarify windows openfiles limitation`
   - `refactor: split procfs readers`
   - `test: cover etime edge cases`
3. Keep PRs focused; one logical change per PR.
4. Make sure the quality gates pass locally:

   ```bash
   make fmt
   make vet
   make test
   make build
   ```

5. Cross-compile if you touched platform code:

   ```bash
   GOOS=darwin  go vet ./...
   GOOS=windows go vet ./...
   bash build.sh v1.0.1-rc.1
   ```

## 🧩 Coding rules

- **No third-party modules.** If you believe a dependency is unavoidable,
  open an issue first and explain why the standard library cannot do it.
- Platform-specific code lives behind build tags
  (`proc_linux.go` / `proc_darwin.go` / `proc_windows.go` / `proc_posix.go`).
  Shared, testable parsing logic goes into `parse.go` with fixture-based tests.
- Every parser must ship with unit tests using captured text fixtures — we
  cannot execute Windows/macOS code in CI for every change.
- Comments and identifiers in English; user-facing help text in English, with
  README translations updated for user-visible behaviour changes.

## 📐 Design principles

- **Best effort, never fake results.** If a data source is unavailable, say so
  in `notes` rather than guessing.
- **No telemetry, no network calls, no writes to the inspected system.**
- Respect `NO_COLOR` and keep stdout pipe-friendly.

## 📄 License

By contributing you agree your contributions are licensed under the MIT License.
