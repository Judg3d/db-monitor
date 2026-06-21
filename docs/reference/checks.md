# Checks reference

`internal/checks` contains one file per check type plus shared helpers. `checks.Run(cfg)` is the dispatcher: it appends results for each enabled config block in a stable order.

## Shared conventions

- Checks should return a populated `checks.Result` rather than logging only.
- Network checks use short timeouts, currently five seconds per contacted endpoint.
- Multi-host checks try configured hosts in order and record the first successful `CheckedHost`.
- Secret material is read from files with `ReadSecret`; permissions must be owner-only (`0400` or `0600`-style, no group/other bits).
- Large upstream HTTP responses are bounded before parsing.

## Patroni

File: `internal/checks/patroni.go`

- Calls `/cluster` on the first responding Patroni REST API host.
- Uses HTTPS when `use_tls` is true; certificate verification is on unless `tls_skip_verify` is true.
- Classifies as `HEALTHY` when all reported members are running/streaming, a leader exists, and `expected_nodes` is satisfied when set.
- Returns member details for the dashboard and stores raw member maps for notifier rules.

## MongoDB

File: `internal/checks/mongodb.go`

- Reads the password from `mongodb.credential_file`.
- Connects directly to each host until `replSetGetStatus` succeeds against `admin`.
- Classifies as `HEALTHY` when all reported members are healthy, a PRIMARY exists, and `expected_nodes` is satisfied when set.
- Stores member maps for notifier rules.

## Garage

File: `internal/checks/garage.go`

Garage has two modes:

- Without `credential_file`: probes each configured node's `/health` endpoint.
- With `credential_file`: calls authenticated `/metrics` on the first responding host, parses selected Prometheus metrics, and falls back to per-node `/health` probes when metrics do not include per-node labels.

A fully healthy Garage result requires all expected nodes to be connected/known. Per-node details are stored for notifier rules.

## TLS certificates

File: `internal/checks/cert.go`

- Opens a TLS connection to the first host that responds.
- Uses `server_name` for SNI when set, otherwise the host name.
- Reports `DEGRADED` when the leaf certificate is expired or expires within `warn_days`.

The certificate probe currently sets `InsecureSkipVerify` so it can inspect expiry even for otherwise invalid chains. Treat it as an expiry check, not a full trust-chain validation check.

## Backups

File: `internal/checks/backup.go`

- Stats a local path as seen by the process/container.
- Reports `HEALTHY` when file modification time is within `max_age_hours`.
- Reports `ERROR` when the file is missing or unreadable.

## Shared helpers

File: `internal/checks/util.go`

- `hosts` normalizes `host` vs `hosts` config.
- `firstRespondingHost` performs bounded HTTP GET probing.
- `ReadSecret` enforces owner-only secret-file permissions.
- `StringValue`, `IntValue`, and `Int64Value` normalize loosely typed upstream payload fields.

File: `internal/checks/prometheus.go`

- `ParsePrometheus` is a small parser for simple Prometheus exposition lines. It keeps the first value for each metric name and ignores labels except where Garage parses node labels directly.
