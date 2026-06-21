# db-monitor

Small Go service that monitors database and infrastructure health and exposes a web dashboard, JSON status API, liveness endpoint, and optional Telegram alerts.

## Project status and security context

This project was vibe-coded / AI-assisted, then tested and used in a VPN-protected environment. Treat it as an operationally useful internal monitoring tool, not a hardened public internet service.

db-monitor intentionally does not provide built-in authentication or authorization. Put it behind a trusted boundary such as a VPN, private mesh, SSO, or authenticated reverse proxy before exposing the dashboard or status API.

Supported checks:

- PostgreSQL Patroni clusters
- MongoDB replica sets
- Garage S3 clusters
- TLS certificate expiry
- Local backup freshness

## Quick start with Docker Compose

Start with one local backup freshness check so the dashboard has a real status result before you wire in production services.

```sh
cp compose.example.yml compose.yml
cp config.example.yml config.yml
mkdir -p backups secrets
: > history.json
: > backups/smoke.dump
```

Replace `config.yml` with this minimal config:

```yaml
refresh_interval: 60
web_host: 0.0.0.0
web_port: 8080
external_url: http://localhost:8080

backups:
  - name: Smoke backup
    path: /app/backups/smoke.dump
    max_age_hours: 24
```

Add the backup bind mount under the `volumes:` list in `compose.yml`:

```yaml
      - ./backups:/app/backups:ro
```

Start and verify:

```sh
docker compose up -d
docker compose ps
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/api/status
```

Open the dashboard:

```text
http://127.0.0.1:8080/
```

## Configuration

`config.example.yml` documents every supported key. Enable only the blocks you need:

- `patroni` for PostgreSQL Patroni REST API checks.
- `mongodb` for MongoDB replica set status checks.
- `garage` for Garage `/health` or authenticated `/metrics` checks.
- `certificates` for TLS expiry checks.
- `backups` for local file freshness checks.
- `notifications` for Telegram alerts.

Unknown YAML keys are rejected. Copy keys from `config.example.yml` rather than inventing aliases.

Secret files must be owner-only (`0400` or `0600`). Do not put tokens or passwords directly in YAML.

## Endpoints

- `/` dashboard HTML
- `/api/status` JSON status API
- `/healthz` liveness endpoint

Authentication is intentionally out of scope for db-monitor. Protect `/` and `/api/status` with your reverse proxy, VPN, mesh, or SSO layer. Keep `/healthz` scoped to health probes.

## Development

Run tests:

```sh
go test ./...
```

Run from source:

```sh
go run .
```

Build locally:

```sh
go build -trimpath -o db-monitor .
```

## More docs

See [docs/](docs/) for deeper setup guides, the exposed API, configuration notes, and contributor reference docs.
