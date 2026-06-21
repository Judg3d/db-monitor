# Configuration lifecycle reference

Configuration is implemented in `internal/config` and loaded before either web mode or terminal mode starts.

## Load order

`config.Load()` searches for `config.yml` in this order:

1. The current working directory.
2. The executable directory.

It returns both the parsed config and the directory containing the config. Web mode uses that directory to find `history.json` and `templates/index.html`.

## Parsing

`Parse` decodes YAML with `KnownFields(true)`, so unknown keys are rejected. This is intentional: typos should fail startup instead of silently disabling checks.

After decoding, config goes through:

1. `ApplyDefaults`
2. `Validate`

## Defaults

Global defaults:

- `refresh_interval`: `60`
- `web_host`: `0.0.0.0`
- `web_port`: `8080`

Notification defaults:

- `alert_after_failures`: `1`
- `recover_after_successes`: `1`

Several check-specific defaults are applied inside the check implementation instead of config parsing, such as Patroni port `8008`, MongoDB port `27017`, Garage admin port `3903`, certificate port `443`, and certificate warning window `30` days.

## Validation boundaries

Config validation checks structural requirements such as:

- port ranges
- required hosts
- required MongoDB credentials
- non-negative expected node counts
- Garage `node_names` length matching host count
- certificate and backup required fields
- absolute `external_url` when set

Validation does not contact monitored services. Runtime connectivity and response validation happen in `internal/checks`.

## Auth and exposure

`external_url` is metadata only. It is not used for redirects, CORS, auth, or host validation.

Dashboard authentication belongs outside db-monitor: reverse proxy, VPN, mesh, or SSO. Protect `/` and `/api/status`; expose `/healthz` only where probes need it.
