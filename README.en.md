# 🔍 whyrun · Know exactly why something is running

<p align="center">
  <b>🌐 Languages：</b>
  <a href="./README.md">简体中文</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img alt="Go version" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Zero dependencies" src="https://img.shields.io/badge/dependencies-zero-success">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-blue">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-green">
  <a href="https://github.com/gitstq/whyrun/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/gitstq/whyrun?color=orange&label=release"></a>
</p>

> **"Who is occupying this port? Which parent process launched this PID? Who is holding that file open?"**
> whyrun is a cross-platform CLI that traces a **port / PID / process name / open file** straight back to the process that owns it — and reconstructs the full parent chain that started it. One static binary, zero dependencies, zero telemetry.

---

## 📥 Download (recommended)

Grab a prebuilt binary from [**Releases · v1.0.0**](https://github.com/gitstq/whyrun/releases/tag/v1.0.0). No Go toolchain and no runtime required — just unzip and run.

| OS | Architecture | Artifact |
| --- | --- | --- |
| Linux | x86_64 / amd64 | `whyrun_1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 / aarch64 | `whyrun_1.0.0_linux_arm64.tar.gz` |
| macOS | Intel (amd64) | `whyrun_1.0.0_darwin_amd64.tar.gz` |
| macOS | Apple Silicon (arm64) | `whyrun_1.0.0_darwin_arm64.tar.gz` |
| Windows | x86_64 | `whyrun_1.0.0_windows_amd64.zip` |
| Windows | ARM64 | `whyrun_1.0.0_windows_arm64.zip` |

Every release ships `SHA256SUMS.txt` for integrity verification:

```bash
sha256sum -c SHA256SUMS.txt           # Linux / macOS
certutil -hashfile whyrun.exe SHA256  # Windows
```

---

## 🎉 Introduction

### The pain point 🧐

Every developer has been here:

- `address already in use :8080` — **who owns that port?** You bounce between `netstat`, `lsof` and `ps`, whose flags differ on every OS;
- You spot an unknown PID and want its **full command line, working directory, parent chain and container membership**;
- A file is locked and cannot be deleted — **which process holds the handle?**
- You just want a readable **process tree** of the whole machine.

Conventional tooling means memorising three incompatible command dialects and parsing inconsistent text output. **whyrun unifies all of it behind one consistent command surface — and one consistent JSON contract.**

### Differentiators ✨

- 🧊 **Truly dependency-free**: Go standard library only. On Linux it reads `/proc` directly — not even `lsof`/`netstat` is needed. The static binary is ~2 MB.
- 🧬 **Launch-chain reconstruction**: beyond finding the owner, whyrun walks PPID links all the way to PID 1, showing exactly what launched what.
- 🐳 **Container-aware**: on Linux it detects Docker / containerd / Kubernetes membership from cgroups and prints the short container ID.
- 🖥️ **One syntax, three OS families**: procfs on Linux, `ps`+`lsof` on macOS/BSD, CIM/PowerShell + `netstat -ano` on Windows (with a `tasklist` fallback).
- 🤖 **Scripting & CI friendly**: every query supports `--json`; exit codes are stable (found=0 / not found=1 / usage=2 / internal=3).
- 🔒 **Local & read-only by design**: no network calls, no telemetry, no mutation of the inspected system; honors `NO_COLOR`.

> 💡 **Inspiration & originality**: the product idea is inspired by "why is this running" diagnostic tools trending on GitHub, but whyrun was **written entirely from scratch** — the procfs reader, cross-platform abstraction, ancestry/tree engine and JSON contract are independently designed; no source code was copied.

---

## ✨ Features

| Feature | Description |
| --- | --- |
| 🔎 `port` | Resolve the process listening on / connected to a TCP or UDP port, with `--proto tcp\|udp` filter; IPv4 and IPv6 |
| 🪪 `pid` | Full profile: executable, command line, cwd, user, state, start time, sockets, container ID |
| 🏷️ `name` | Case-insensitive regex match across process name, executable path and command line |
| 📁 `file` | Every process currently holding a path open (precise `/proc/PID/fd` matching on Linux) |
| 🌳 `tree` | Whole-machine tree or a subtree rooted at a PID, depth-limited with `--depth` |
| 🔗 Ancestry chain | Every result carries its `launched by` chain; cycle-safe by construction |
| 📦 JSON mode | Add `--json` to any subcommand for structured output consumable by `jq` and pipelines |
| 🎨 UX | Auto color on TTY, auto plain-text when piped, smart truncation of long command lines |

---

## 🚀 Quick start

### Requirements

- **Prebuilt binary**: none at all — works on Linux/macOS/Windows;
- **Build from source**: Go 1.22+ (and nothing else — no third-party modules).

### Binary

```bash
tar -xzf whyrun_1.0.0_linux_amd64.tar.gz
cd whyrun_1.0.0_linux_amd64
./whyrun version
./whyrun port 8080
```

```powershell
# Windows: unzip, then
whyrun.exe port 8080
```

### go install

```bash
go install github.com/gitstq/whyrun@v1.0.0
whyrun port 8080
```

### From source

```bash
git clone https://github.com/gitstq/whyrun.git
cd whyrun
make build
./dist/whyrun help
```

### 30-second tour

```bash
whyrun port 8080              # who owns 8080?
whyrun port 53 --proto udp    # UDP only
whyrun pid 1234               # what is PID 1234 — and who launched it?
whyrun name nginx             # match processes by regex
whyrun file /var/log/app.log  # who has this file open?
whyrun tree                   # full process tree
whyrun tree 1234 --depth 3    # subtree, 3 levels max
whyrun port 8080 --json       # structured output
```

---

## 📖 Usage guide

<p align="center">
  <img src="./docs/terminal-demo.svg" alt="whyrun terminal demo" width="760">
</p>

### 1. Trace a port — `port`

```bash
whyrun port <PORT> [--proto tcp|udp] [--json]
```

Real output:

```text
$ whyrun port 18080
Port 18080 is held by 1 process(es):

PID 4469 · python3
  cmdline:    python3 -m http.server 18080 --bind 127.0.0.1
  exe:        /usr/bin/python3.10
  cwd:        /home/me/demo
  state:      S
  user:       me
  started:    2026-08-31 10:34:49 (3s ago)
  ports:      tcp://127.0.0.1:18080 (LISTEN)
  launched by: 1 systemd → 412 nginx → 3988 bash → 4469 python3
```

### 2. Inspect a PID — `pid`

```bash
whyrun pid 4469
whyrun pid 4469 --json | jq '.matches[0].ancestry[].name'
```

### 3. Find by name — `name`

```bash
whyrun name 'chrome|firefox'
whyrun name 'java.*jar'
```

### 4. Find a file's owners — `file`

```bash
whyrun file /data/locked.db
```

On Linux it inspects `/proc/PID/fd`, `exe`, `cwd` and `root`, so it also catches working-directory and binary locks.

### 5. Process tree — `tree`

```bash
whyrun tree
whyrun tree 1 --depth 2
whyrun tree --json
```

### 6. Automation: JSON contract & exit codes

```bash
# All ports listened on by nginx
whyrun name '^nginx' --json | jq -r '.matches[].process.ports[].local_port'

# Assert a port is free in CI (busy → 0, free → 1)
whyrun port 8080 --json >/dev/null && echo "8080 BUSY" || echo "8080 FREE"
```

| Exit | Meaning |
| --- | --- |
| `0` | Match found |
| `1` | No match |
| `2` | Usage error |
| `3` | Internal error |

### 7. Environment variables

- `NO_COLOR`: force-disable ANSI colors (also auto-disabled when piped).

### Platform capability matrix

| Capability | Linux | macOS / BSD | Windows |
| --- | --- | --- | --- |
| Process list / PPID chain | ✅ procfs | ✅ `ps` | ✅ CIM (`tasklist` fallback) |
| Port → process | ✅ procfs | ✅ `lsof` | ✅ `netstat -ano` |
| File → process | ✅ fd scan | ✅ `lsof` | ⚠️ requires `openfiles /local on` + reboot |
| Container ID | ✅ cgroup | — | — |
| Start time | ✅ btime | ✅ etime | ✅ CIM CreationDate |

> 🔒 A non-root user can only read full `/proc` details for its own processes. Use `sudo` (Linux/macOS) or an elevated shell (Windows) for other users' processes.

---

## 💡 Design & roadmap

### Architecture 🏗️

```
┌──────────────────────────────────────────────┐
│                  CLI (main.go)               │ dispatch / render / JSON
├──────────────────────────────────────────────┤
│           Engine (platform-agnostic)         │ snapshot · ancestry · tree · search
├───────────────┬──────────────┬───────────────┤
│ linux/procfs  │ darwin/BSD   │ windows       │
│ direct /proc  │ ps + lsof    │ CIM + netstat │
└───────────────┴──────────────┴───────────────┘
```

- Each OS implements one `Inspector` interface behind build tags; the engine and renderer never branch on platform.
- Every external text format (`netstat`, `lsof`, `ps`, CIM CSV) and `/proc` file is parsed by a **pure function** covered by captured-fixture unit tests — so Windows/macOS parsing stays verifiable without running those OSes in CI.
- Stdlib-only discipline eliminates supply-chain risk and makes static cross-compilation trivial (`CGO_ENABLED=0`).

### Why Go? 🤔

One language statically cross-compiles all six targets, its standard library covers every parsing need, and there is no runtime to install — a perfect match for a download-and-run diagnostic binary.

### Roadmap 🗺️

- [ ] `whyrun top`: lightweight CPU/memory ranking via read-only sampling
- [ ] `--watch`: event stream for port/file ownership changes
- [ ] Remote-address and ESTABLISHED connection attribution
- [ ] Windows file ownership via the Restart Manager API (no `openfiles` toggle)
- [ ] Optional `docker inspect` enrichment
- [ ] Shell completion scripts (bash/zsh/fish/PowerShell)

---

## 📦 Build & deploy

### One-shot release build

```bash
make release VERSION=v1.0.0
# or
bash build.sh v1.0.0
```

Outputs six archives plus `SHA256SUMS.txt` under `dist/`; version, commit and build time are injected via `-ldflags -X`.

### Manual cross-compilation

```bash
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64  go build -trimpath -o whyrun-linux-arm64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64  go build -trimpath -o whyrun-darwin-arm64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64  go build -trimpath -o whyrun.exe .
```

### Server / container deployment

Copy the single file to `/usr/local/bin/` and `chmod +x`. It is also handy in distroless images that lack `lsof`:

```dockerfile
COPY --from=builder /src/whyrun /usr/local/bin/whyrun
```

### Quality gates

```bash
make fmt && make vet && make test && make build
```

---

## 🤝 Contributing

Issues, PRs and doc translations are very welcome — please read [CONTRIBUTING.md](./CONTRIBUTING.md) first.

- Angular commit messages: `feat:` / `fix:` / `docs:` / `refactor:` / `test:`;
- **PRs introducing third-party Go dependencies are not accepted** (open an issue first if you believe one is unavoidable);
- Platform code must come with fixture-based parser tests;
- One logical change per PR.

---

## 📄 License

Released under the [**MIT License**](./LICENSE) — free for personal and commercial use, keep the copyright notice.

---

<p align="center">If whyrun saved you from memorising three command dialects, a ⭐ is much appreciated!</p>
