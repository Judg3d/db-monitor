# Web runtime and history reference

The web runtime lives in `internal/web`. It owns the long-running service mode: check scheduling, HTTP routes, in-memory state, history persistence, and notifier calls.

## Startup sequence

`web.Run(ctx, cfg, configDir)` performs these steps:

1. Builds the history path as `configDir/history.json`.
2. Loads existing history with `history.Load`.
3. Initializes Telegram notifications when `cfg.Notifications` is set.
4. Starts `checkerLoop` in a goroutine.
5. Waits until the first check result exists.
6. Parses `templates/index.html`.
7. Starts the HTTP server on `web_host:web_port`.

Waiting for the first result avoids serving an empty dashboard, but it also means at least one check should be enabled in config.

## HTTP routes

- `/`: renders `templates/index.html`.
- `/api/status`: returns current results, history buckets, current partial buckets, `last_updated`, `refresh_interval`, and `external_url` when set.
- `/healthz`: returns `ok` for liveness checks.

Security headers are applied to all routes. `/api/status` also sends `Cache-Control: no-store`.

## State model

`internal/web` keeps a package-level `appState` protected by a mutex:

- `Results`: latest check results.
- `LastUpdated`: time string from the latest check cycle.
- `BucketHistory`: finalized history buckets loaded from and saved to disk.
- `CurrentBuckets`: in-progress buckets for the current six-hour window.

This is intentionally simple: db-monitor is a single-process service and does not coordinate history between replicas.

## Checker loop

`checkerLoop` runs forever until context cancellation:

1. Calls `checks.Run(cfg)`.
2. Replaces current results and last-updated time.
3. Calls `history.RecordCheck`.
4. Saves history only when a bucket is finalized.
5. Passes results to the notifier when enabled.
6. Sleeps for `refresh_interval` seconds.

## History buckets

`internal/history` groups statuses into six-hour buckets and keeps up to 56 finalized buckets per check.

When multiple samples land in the same bucket, `MajorityStatus` picks the status with the most samples. Ties prefer worse statuses first: `UNREACHABLE`, then `ERROR`, `DEGRADED`, `HEALTHY`, and `UNKNOWN` last.

The current, unfinished bucket is included in API output as a partial `now` bucket so the dashboard can render recent status before the six-hour window closes.

## Notifications

The notifier is called after each check cycle. It tracks firing, failure counts, and recovery counts in memory, so debounce state resets when the process restarts.

Notification rules currently inspect Patroni, MongoDB, and Garage result internals. Generic certificate and backup checks are visible in the dashboard/API but do not have specialized Telegram alert rules yet.
