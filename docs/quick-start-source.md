# Source quick start

This guide runs db-monitor directly from a checkout with a local backup freshness check.

## Prerequisites

- Go matching `go.mod` (`go 1.26.4`).
- A checkout that includes `templates/index.html` beside the source tree.

## 1. Create a minimal config

From the repository root:

```sh
: > /tmp/db-monitor-smoke.dump
cat > config.yml <<'YAML'
refresh_interval: 60
web_host: 127.0.0.1
web_port: 8080
external_url: http://127.0.0.1:8080

backups:
  - name: Smoke backup
    path: /tmp/db-monitor-smoke.dump
    max_age_hours: 24
YAML
```

This enables one check immediately. db-monitor waits for the first check result before starting the HTTP server, so do not start with an empty config.

## 2. Run tests

```sh
go test ./...
```

## 3. Start the service

```sh
go run .
```

Wait for a log line like:

```text
db-monitor ready on http://127.0.0.1:8080
```

## 4. Verify endpoints

In another terminal:

```sh
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/api/status
```

Open the dashboard at:

```text
http://127.0.0.1:8080/
```

## 5. Optional terminal view

For a terminal status view instead of the web server:

```sh
go run . --terminal
```

## 6. Build the binary

```sh
go build -trimpath -o db-monitor .
```

With the service running, `--healthcheck` calls `http://127.0.0.1:8080/healthz` by default:

```sh
./db-monitor --healthcheck
```

Override the probe URL when the service listens elsewhere:

```sh
DB_MONITOR_HEALTHCHECK_URL=http://127.0.0.1:9090/healthz ./db-monitor --healthcheck
```

## Next steps

Copy real blocks from `config.example.yml` into `config.yml` as needed. Use `host` for one endpoint or `hosts` for clustered checks. If you enable credentials, keep token/password files owner-only (`0400` or `0600`).
