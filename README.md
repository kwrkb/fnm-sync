# fnm-sync

A tiny Go CLI that copies global npm packages from one [fnm](https://github.com/Schniz/fnm)-managed Node.js version to the currently active one. Think `nvm install --reinstall-packages-from=<version>`, but for fnm.

```console
$ fnm install 22 && fnm use 22
$ fnm-sync 20.11.0
Listing global packages from Node 20.11.0 ...
Packages to install:
  - prettier
  - tsx
  - typescript
Installing ...
added 3 packages in 4s
```

## Why

fnm intentionally stays minimal and does not implement nvm's `--reinstall-packages-from`. Every time you upgrade Node, your global tooling (`tsx`, `prettier`, `pnpm`, ...) disappears. `fnm-sync` is the missing one-shot migration command.

## Features

- **Zero dependencies** — single static binary, only Go's standard library.
- **Cross-platform** — Linux, macOS (Apple Silicon), Windows. Pure `os/exec` + `encoding/json`, no shell pipes.
- **Safe defaults** — installs at `latest` instead of pinning the source version, so native modules pick up the new Node ABI cleanly.
- **Skips manager-owned packages** — `npm` and `corepack` are intentionally excluded.

## Installation

### From source

```sh
go install github.com/kwrkb/fnm-sync@latest
```

Or build manually:

```sh
git clone https://github.com/kwrkb/fnm-sync.git
cd fnm-sync
go build -o fnm-sync .
sudo install fnm-sync /usr/local/bin/
```

### Pre-built binaries

Download the archive matching your platform from the [Releases](https://github.com/kwrkb/fnm-sync/releases) page:

- `fnm-sync_<version>_darwin_arm64.tar.gz` — macOS Apple Silicon (M1/M2/M3)
- `fnm-sync_<version>_linux_amd64.tar.gz` — Linux / WSL2
- `fnm-sync_<version>_windows_amd64.zip` — Windows

Each archive contains the `fnm-sync` binary, `LICENSE`, and `README.md`.

## Usage

```
fnm-sync <source-version>
fnm-sync --version
fnm-sync --help
```

- `source-version` is the fnm-installed Node version to copy globals **from**. It must already be installed (`fnm install <version>`).
- The target is whatever `node` resolves to in the current shell (i.e. your currently-active fnm version).

### Example

```sh
# You're on Node 22, want to bring over your Node 20 globals
$ fnm-sync 20.11.0
```

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success (including "no packages to install") |
| `1` | Missing/extra arguments, fnm/npm error, or install failure |

## How it works

1. Runs `fnm exec --using=<version> npm list -g --depth=0 --json` to enumerate globals from the source version.
2. Parses the JSON with `encoding/json`, filters out `npm` and `corepack`.
3. Runs `npm install -g <pkg1> <pkg2> ...` against the current Node version, streaming stdout/stderr live.

The `npm` argument handed to `fnm exec` is intentionally a **bare command name** (`npm` / `npm.cmd`), not an absolute path. On Windows, fnm's `npm.cmd` is a batch shim with the target `node.exe` hardcoded inside it; passing the shim's absolute path bypasses fnm's version switch and silently queries the *current* Node version's globals. Linux and macOS do not exhibit this bug (npm-cli.js resolves its global prefix from the running Node, which `fnm exec` has already switched), but we keep the same bare-name code path on every OS to avoid surprising regressions if fnm's shim layout changes. See `npmCommandName()` in `main.go`.

No shell, no pipes — all external commands are invoked via `os/exec` with explicit argument slices.

## Building

```sh
go test ./...       # run unit tests
go vet ./...        # static analysis
go build .          # local binary
```

Cross-compile to `bin/` (handy for ad-hoc builds):

```sh
mkdir -p bin
GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-darwin-arm64       .
GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-linux-amd64        .
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/fnm-sync-windows-amd64.exe  .
```

### Release archives (local)

Release tarballs/zips are built locally with [GoReleaser](https://goreleaser.com):

```sh
goreleaser check                                # validate .goreleaser.yaml
goreleaser release --snapshot --clean --skip=publish   # produce archives in dist/
```

Artifacts in `dist/` (`fnm-sync_<version>_<os>_<arch>.tar.gz` / `.zip` + `checksums.txt`) can then be uploaded manually to a GitHub Release.

## Caveats

- **npm only.** pnpm and yarn globals are not handled. If you use those, the `fnm exec --using=<v>` recipe is the same idea — open an issue if you want them supported.
- **Always installs `latest`.** This is intentional (avoids dragging old-ABI native bindings forward). If you need version pinning, install manually.
- **`npm` and `corepack` are skipped.** They're managed by the Node version itself.

## License

MIT. See [LICENSE](LICENSE).
