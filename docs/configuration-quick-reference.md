# Configuration quick reference

`config.example.yml` is the authoritative example for all supported keys. This page is a quick map for the first setup pass.

## Global keys

- `refresh_interval`: seconds between check cycles. Default: `60`.
- `web_host`: bind address. Default: `0.0.0.0`. Use `127.0.0.1` when only a local reverse proxy should reach the process.
- `web_port`: HTTP port. Default: `8080`.
- `external_url`: metadata shown in status output. It is not used for auth, redirects, CORS, or host validation.

Unknown YAML keys are rejected, so copy keys from `config.example.yml` rather than inventing aliases.

## Check blocks

Enable only the blocks you need:

- `patroni`: checks a PostgreSQL Patroni cluster through the REST API.
- `mongodb`: checks MongoDB replica set status using a readonly/admin user that can run `replSetGetStatus`.
- `garage`: checks Garage nodes through `/health`; adding `credential_file` enables authenticated metrics mode.
- `certificates`: checks TLS certificate expiry for one or more hosts.
- `backups`: checks local file modification times inside the process/container.

Most network checks accept either:

```yaml
host: one-node.example.internal
```

or:

```yaml
hosts:
  - node-1.example.internal
  - node-2.example.internal
```

Use `hosts` for clustered services.

## Notifications

Add `notifications` to send Telegram alerts:

```yaml
notifications:
  token_file: /run/secrets/telegram-bot-token
  chat_id: "<telegram-chat-id>"
  alert_after_failures: 2
  recover_after_successes: 2
```

Keep secret files owner-only (`0400` or `0600`). Do not put tokens directly in YAML.

## Web endpoints

- `/`: dashboard.
- `/api/status`: JSON status API.
- `/healthz`: liveness endpoint.

Authentication belongs outside db-monitor: reverse proxy, VPN, mesh, or SSO.
