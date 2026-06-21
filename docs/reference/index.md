# Code reference

This reference explains how db-monitor is put together without duplicating every function. Use it to orient yourself before changing code, then read the specific package or test for exact behavior.

## Package map

- `main.go`: CLI entrypoint. Loads config, handles `--healthcheck` and `--terminal`, then starts the web runtime.
- `internal/config`: strict YAML parsing, defaults, and validation.
- `internal/checks`: monitor implementations. Each enabled config block produces one or more `checks.Result` values.
- `internal/web`: HTTP server, dashboard/API routing, periodic check loop, in-memory state, history persistence, and notifier integration.
- `internal/history`: six-hour status buckets persisted to `history.json`.
- `internal/notifier`: Telegram alert state machine and alert formatting.
- `internal/terminal`: simple terminal UI for `db-monitor --terminal`.
- `templates`: browser dashboard HTML/JS loaded by the web package.

## Runtime flow

1. `main.go` calls `config.Load()`.
2. `config.Load()` searches for `config.yml` in the current directory, then beside the executable.
3. Normal mode calls `web.Run(ctx, cfg, configDir)`.
4. `web.Run` loads `history.json`, optionally initializes Telegram notifications, starts the checker loop, waits for the first result, parses `templates/index.html`, then serves HTTP.
5. The checker loop calls `checks.Run(cfg)` every `refresh_interval` seconds.
6. Results are stored in memory, recorded into history buckets, and passed to the notifier when configured.
7. `/api/status` returns the current results plus persisted and current history buckets.

`--terminal` skips the web server and repeatedly renders `checks.Run(cfg)` to stdout. `--healthcheck` only probes `/healthz` and does not load config.

## Data model

All checks return `checks.Result`:

- `Name`: display/API name for the check.
- `Status`: one of the status strings used by the dashboard and history.
- `Details`: human-readable detail lines.
- `Error`: short error category when the check cannot produce normal details.
- `CheckedHost`: the host that responded, when a multi-host check succeeds.
- `DurationMS`: check runtime.

Some fields are intentionally excluded from JSON and exist for alerting or internal rendering: Patroni/MongoDB members, Garage nodes, and Garage cluster health.

## Status meanings

- `HEALTHY`: the check met its configured expectations.
- `DEGRADED`: reachable/readable, but not fully healthy or outside threshold.
- `UNREACHABLE`: db-monitor could not contact or read the monitored dependency.
- `ERROR`: db-monitor reached something but the response or local state was invalid.
- `UNKNOWN`: initial/default state; should not usually be the final status of a completed check.

## More focused references

- [Checks](checks.md)
- [Web runtime and history](web-and-history.md)
- [Configuration lifecycle](configuration.md)
