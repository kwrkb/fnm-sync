# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`fnm-sync` is a Go CLI that copies global npm packages from one fnm-managed Node version to the currently active one. Single-binary, standard library only (no third-party dependencies — `go.mod` has zero `require` entries).

## Commands

```bash
# Test
go test ./...                              # all tests
go test -run TestFilterPackages ./...      # single test (regex match)

# Vet & build
go vet ./...
go build -o fnm-sync .                     # local build

# Cross-compile to bin/ (3 targets the project supports)
mkdir -p bin
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-darwin-arm64       .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-linux-amd64        .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-windows-amd64.exe  .

# Run
./fnm-sync 20.11.0                         # sync globals from Node v20.11.0 to current
```

## Architecture

Single-file CLI (`main.go`). Pipeline:

1. `run()` validates args (exactly one positional: the source version)
2. `listPackages(version)` runs `listPackagesCmd` (`fnm exec --using=<version> <npmCommandName()> list -g --depth=0 --json`) via `os/exec` (no shell), captures stdout
3. `filterPackages(raw)` unmarshals the JSON with `encoding/json` and returns package names, excluding `npm` and `corepack` (managed by the version manager itself)
4. `installPackages(pkgs)` runs `npm install -g <pkgs...>` with `cmd.Stdout`/`cmd.Stderr` wired directly to the process streams for live progress

### Non-obvious design decisions

- **No shell, no pipes.** All external commands go through `exec.Command` with explicit arg slices. The JSON is parsed in-process. This is the cross-platform contract — do not introduce `sh -c` or pipe chains.
- **`npm list -g` exit code is ignored when stdout is non-empty.** npm returns exit 1 on extraneous/peer dep warnings while still emitting valid JSON on stdout. `listPackages` tolerates `*exec.ExitError` when `len(out) > 0`; only non-`ExitError` failures or empty stdout surface as errors.
- **`npmBin()` resolves via `exec.LookPath`.** On Windows it tries `npm.cmd` then `npm`; on other OSes it tries `npm`. Returns the absolute path or an error. Use `npmBin()` when launching npm directly against the current Node (`installPackages`). When npm is passed as an argument to `fnm exec --using=<v>`, pass the bare name from `npmCommandName()`, never a resolved path — a resolved path pins the multishell shim to the current Node (guarded by `TestListPackagesCmdUsesBareNpmName`).
- **Packages are installed at `latest`, not the source version's pinned version.** This is intentional: re-syncing usually follows a Node upgrade, and pinning would reinstall binaries built against the old Node ABI. Do not change this to install `name@version` without revisiting the design.

### Testing approach

Tests target the pure helpers (`filterPackages`, `run`'s arg handling, `npmBin`'s resolution, and `listPackagesCmd`'s argv shape). `listPackages` and `installPackages` are not unit-tested because they shell out to `fnm`/`npm` — exercise them via the built binary against a real fnm install. If you need to test the shell-out paths, refactor with a command-runner interface rather than adding mocks ad hoc.
