# Changelog

All notable changes to **whyrun** are documented here.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.0.0] - 2026-08-31

### Added
- `whyrun port <PORT>` — resolve the process listening on (or connected to) a TCP/UDP port.
- `whyrun pid <PID>` — full process profile: executable, command line, cwd, user, state, start time, sockets and container ID.
- `whyrun name <REGEX>` — fuzzy process lookup across name, executable and command line.
- `whyrun file <PATH>` — find which processes currently hold a file open.
- `whyrun tree [PID]` — render the whole process tree or a subtree, with `--depth` limiting.
- Parent-chain reconstruction ("launched by … → … → …") for every match.
- Native Linux `/proc` reader: zero external commands, no lsof/netstat dependency.
- macOS / BSD support through `ps` + `lsof`; Windows support through CIM/PowerShell + `netstat -ano` (tasklist fallback).
- Docker / containerd / kubepods container ID detection via cgroup on Linux.
- Machine-readable `--json` output on every query command and stable exit codes (0 found / 1 not found / 2 usage / 3 internal).
- Static, dependency-free binaries for linux/darwin/windows on amd64 & arm64.
- Unit tests covering the engine, all command-output parsers and the Linux procfs parsers.

[1.0.0]: https://github.com/gitstq/whyrun/releases/tag/v1.0.0
