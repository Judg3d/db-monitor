# Docker Compose quick start

This guide starts db-monitor with one local backup freshness check so the dashboard has a real status to render before you wire in Patroni, MongoDB, Garage, certificates, or Telegram alerts.

## Prerequisites

- Docker with Compose v2 (`docker compose ...`).
- A writable directory for `config.yml` and `history.json`.
- Network access from the container to any services you later monitor.

## 1. Prepare files

From the repository root:

```sh
cp compose.example.yml compose.yml
cp config.example.yml config.yml
mkdir -p backups secrets
: > history.json
: > backups/smoke.dump
```

`history.json` is bind-mounted so db-monitor can persist status history. The `backups/smoke.dump` file is only a first local check; replace it with your real backup paths later.

## 2. Use a minimal first config

Replace `config.yml` with this smoke-test configuration:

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

Then add the backup bind mount under the `volumes:` list in `compose.yml`:

```yaml
      - ./backups:/app/backups:ro
```

Keep credential files owner-only (`0400` or `0600`) when you add Telegram, MongoDB, or Garage token mounts.

## 3. Start db-monitor

```sh
docker compose up -d
```

Check the service:

```sh
docker compose ps
docker compose logs --tail=50 db-monitor
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/api/status
```

Open the dashboard at:

```text
http://127.0.0.1:8080/
```

## 4. Add real checks

Edit `config.yml` and add only the blocks you need from `config.example.yml`:

- `patroni` for PostgreSQL Patroni REST API checks.
- `mongodb` for MongoDB replica set status checks.
- `garage` for Garage `/health` or authenticated `/metrics` checks.
- `certificates` for TLS expiry checks.
- `backups` for local file freshness checks inside the container.
- `notifications` for Telegram alerts.

Restart the container after config changes:

```sh
docker compose restart db-monitor
```

## 5. Expose it safely

db-monitor serves:

- `/` dashboard HTML.
- `/api/status` JSON status, with `Cache-Control: no-store`.
- `/healthz` plain-text liveness probe.

Put authentication at your reverse proxy, VPN, mesh, or SSO layer. Protect `/` and `/api/status` from public anonymous access. Keep `/healthz` scoped to health probes.

## Troubleshooting

- `config.yml not found`: make sure `./config.yml:/app/config.yml:ro` is mounted.
- YAML parse errors: unknown keys are rejected; compare with `config.example.yml`.
- Credential read failures: secret files must be owner-only (`0400` or `0600`) and readable by the container user configured in Compose.
- Dashboard never becomes ready: enable at least one check. db-monitor waits for the first check result before serving the dashboard.
