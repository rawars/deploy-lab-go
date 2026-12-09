# Deploy Lab — Go

Public sandbox to observe GitHub → Vercel deployments with a minimal Go HTTP function.

- `GET /` or `GET /api`: service health and release version as JSON.
- Other methods return HTTP 405.
- Each request produces a runtime log without storing request bodies or credentials.
- GitHub Actions runs `go test -race -v ./...` and `go vet ./...` on pushes and pull requests.
- Vercel builds and deploys independently of the GitHub Actions test job by default.

Run checks locally:

```sh
go test -race -v ./...
go vet ./...
```

This sandbox uses Vercel's Go function runtime, not a Docker container.

## Periodic polling verification

This repository is also monitored by a self-hosted Actions installation. A new
commit on `main` lets us verify outbound periodic change detection independently
of the existing Vercel integration.

## Docker

The same Go handler can run as a standalone HTTP server in Docker. The image
build runs the Go tests before compiling a static binary. The runtime uses a
non-root user and listens on `PORT` (3000 by default).

```sh
docker build -t deploy-lab-go .
docker run --rm -p 127.0.0.1:3000:3000 deploy-lab-go
```

## Prueba de instalación limpia de Actions 0.1.4

La rama `codex/clean-install-014` comprueba la consulta periódica y el pipeline de tests, construcción y despliegue en una instalación nueva. La prueba mantiene `main` sin cambios.
