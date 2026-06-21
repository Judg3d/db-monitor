# Exposed API

This page documents the HTTP surface db-monitor exposes. It does not document upstream APIs that db-monitor calls, such as Patroni, MongoDB, Garage, Telegram, or Prometheus metrics.

Base URL examples use the default bind from `config.example.yml`:

```text
http://127.0.0.1:8080
```

## Authentication

db-monitor does not implement authentication or authorization. Put access control in front of the service with a reverse proxy, VPN, mesh, or SSO layer.

Protect:

- `/`
- `/api/status`

Expose `/healthz` only where health probes need it.

## API summary

| Method | Path | Purpose | Success response | Notes |
| --- | --- | --- | --- | --- |
| `GET` | `/` | Browser dashboard HTML. | `200 OK`, `text/html` | The dashboard fetches `/api/status` from browser JavaScript. Non-root paths that fall through to this handler return `404 Not Found`. |
| `GET` | `/api/status` | Current monitor status as JSON. | `200 OK`, `application/json` | Returns latest in-memory check results and history. Does not trigger checks on demand. Adds `Cache-Control: no-store`. |
| `GET` | `/healthz` | Liveness endpoint for Docker, reverse proxies, and external probes. | `200 OK`, `text/plain`; body `ok` | Used by `db-monitor --healthcheck` by default at `http://127.0.0.1:8080/healthz`. |

The intended public method for every endpoint is `GET`. The current Go handlers do not explicitly reject other HTTP methods, so clients should not rely on `405 Method Not Allowed` behavior.

## Common headers

All responses pass through the web security middleware and include:

```text
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
X-Frame-Options: DENY
Content-Security-Policy: default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'
```

`/api/status` also includes:

```text
Cache-Control: no-store
Content-Type: application/json
```

`/healthz` includes:

```text
Content-Type: text/plain; charset=utf-8
```

## Dashboard: `GET /`

```sh
curl -i http://127.0.0.1:8080/
```

Response behavior:

- `200 OK` with rendered dashboard HTML.
- `404 Not Found` for non-root paths that would otherwise match the root handler.
- `500 Internal Server Error` if template execution fails.

The dashboard is a static HTML template served by db-monitor. It reads live data by calling `/api/status`.

## Status API: `GET /api/status`

```sh
curl -fsS http://127.0.0.1:8080/api/status
```

Response shape:

```json
{
  "results": [
    {
      "name": "Smoke backup",
      "status": "HEALTHY",
      "details": ["/app/backups/smoke.dump age 0.1h (max 24h)"],
      "error": null,
      "checked_host": "example-node.internal",
      "duration_ms": 12
    }
  ],
  "history": {
    "Smoke backup": [
      {"key": "2026-06-21 00:00", "status": "HEALTHY"},
      {"key": "now", "status": "HEALTHY", "partial": true}
    ]
  },
  "last_updated": "13:42:10",
  "refresh_interval": 60,
  "external_url": "https://db-monitor.example.com"
}
```

Fields:

| Field | Type | Description |
| --- | --- | --- |
| `results` | array | Latest result for each enabled check. |
| `results[].name` | string | Display name for the check. |
| `results[].status` | string | Current status: `HEALTHY`, `DEGRADED`, `UNREACHABLE`, `ERROR`, or `UNKNOWN`. |
| `results[].details` | array of strings | Human-readable status lines for dashboards and operators. |
| `results[].error` | string or null | Short error category when the check cannot produce normal details. |
| `results[].checked_host` | string, optional | Responding host for checks that try multiple hosts. Omitted when empty. |
| `results[].duration_ms` | number, optional | Check duration in milliseconds. Omitted when zero. |
| `history` | object | Finalized history buckets by check name, plus a current partial `now` bucket. |
| `history.*[].key` | string | Finalized six-hour bucket key, or `now` for the in-progress bucket. |
| `history.*[].status` | string | Majority status for that bucket. |
| `history.*[].partial` | boolean, optional | Present and `true` for the current in-progress bucket. |
| `last_updated` | string or null | Local time string for the latest check cycle. |
| `refresh_interval` | number | Configured check interval in seconds. |
| `external_url` | string, optional | Metadata only. Not used for redirects, CORS, auth, or host validation. |

Notes:

- The endpoint returns the latest in-memory state.
- The endpoint does not trigger checks on demand.
- Responses are intentionally uncached with `Cache-Control: no-store`.

## Health API: `GET /healthz`

```sh
curl -fsS http://127.0.0.1:8080/healthz
```

Response body:

```text
ok
```

The container healthcheck runs:

```sh
db-monitor --healthcheck
```

By default that command probes:

```text
http://127.0.0.1:8080/healthz
```

If `web_port` changes, set `DB_MONITOR_HEALTHCHECK_URL` so the healthcheck follows the configured internal port.

## Removed legacy endpoint

`/status` is not an API endpoint. It was replaced by `/api/status` and returns `404 Not Found` in the current service.
