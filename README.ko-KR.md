# dbe-server

[English](README.md) · 한국어

DBE Server: 내부 `*.localhost` 서비스이며 Go로 작성했습니다. 라이선스: GPL-2.0-or-later.

지원 하드웨어: **Intel64 (amd64) 전용.**

| 경로 | 패키지 | 내용 |
|---|---|---|
| `cmd/dbe-server` | `dbe-server` | 내부 `*.localhost` 도메인을 루프백에서 제공 |
| `internal/server` | | 호스트 라우팅과 서비스 |

예정: `cmd/dbe` (CLI), `cmd/dbesh` (DBE Shell), `internal/pkg` (`.dbe` 패키지 형식).

## 개발

```sh
go test ./...
go run ./cmd/dbe-server -listen 127.0.0.1:8080 -desktop-root ../dbe-desktop/desktop
# 그다음 http://desktop.localhost:8080/ 열기
```

## 패키지

Debian trixie에서 `dpkg-buildpackage -b -us -uc` (golang-go 1.24 이상 필요). `../dbe-os/iso`의 ISO 빌드는 이 작업을 대신 해 줍니다.
