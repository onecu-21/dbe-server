# dbe-server

English · [한국어](README.ko-KR.md)

DBE Server: the internal `*.localhost` services, in Go. License: GPL-2.0-or-later.

Supported hardware: **Intel64 (amd64) only.**

| Path | Package | What |
|---|---|---|
| `cmd/dbe-server` | `dbe-server` | Serves the internal `*.localhost` domains on loopback |
| `internal/server` | | Host routing and services |

Planned here: `cmd/dbe` (CLI), `cmd/dbesh` (DBE Shell), `internal/pkg` (`.dbe` package format).

## Develop

```sh
go test ./...
go run ./cmd/dbe-server -listen 127.0.0.1:8080 -desktop-root ../dbe-desktop/desktop
# then open http://desktop.localhost:8080/
```

## Package

`dpkg-buildpackage -b -us -uc` on Debian trixie (needs golang-go >= 1.24). The ISO build in `../dbe-os/iso` does this for you.
