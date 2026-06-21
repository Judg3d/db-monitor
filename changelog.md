# Changelog

## v0.1.0 - 2026-06-21

### Security
- Switched the runtime container base from Debian slim to distroless static to reduce scanner surface area while preserving root-owned 0600 credential bind mount compatibility.
- Updated vulnerable Go transitive dependencies, including `golang.org/x/crypto`.
- Changed the SBOM CI job to install Syft in an Alpine shell image so GitLab Docker runners can execute the job script.
- Escaped dynamic dashboard HTML and whitelisted status CSS classes.
- Escaped dynamic Telegram alert fields before sending HTML-formatted messages.
- Added bounded upstream HTTP response reads for Patroni and Garage metrics checks.
- Made Patroni TLS skip verification explicit via `tls_skip_verify`; TLS now verifies by default.
- Added strict YAML config parsing and validation for ports, hosts, expected node counts, credentials, Garage node names, and external URL metadata.
- Added HTTP security headers and `Cache-Control: no-store` for the status API.
- Hardened container runtime examples with dropped capabilities, read-only root filesystem, and no-new-privileges while keeping root-owned 0400/0600 credential files readable.
- Added CI gates for `go vet`, `govulncheck`, Gitleaks, and Trivy image scanning.

### Added
- Added root README and docs with Docker Compose/source quick starts, exposed API reference, configuration notes, and contributor code references.
- Added a manual GitLab child pipeline for mirroring to `git@github.com:Judg3d/db-monitor.git` while excluding GitLab-only CI files from the public mirror.
- Added a GitHub Actions release workflow for publishing mirrored release tags to GitHub Container Registry.
- Added configurable `web_host` bind address and metadata-only `external_url`.
- Moved dashboard JSON from `/status` to `/api/status` and added simple liveness endpoint `/healthz`.
- Added graceful SIGINT/SIGTERM shutdown for the HTTP server and checker loop.
- Added alert debounce thresholds with `alert_after_failures` and `recover_after_successes`.
- Added check duration and responding host fields to status JSON.
- Added generic TLS certificate expiry checks.
- Added generic local backup freshness checks.
- Added Docker image healthcheck support via `db-monitor --healthcheck`.
- Added SBOM generation and optional Cosign image signing jobs in CI.

### Changed
- Retired the legacy Python implementation and made the Go service the supported runtime.
- Restored Garage per-node dashboard details in metrics mode by probing each configured node's `/health` endpoint when `/metrics` does not expose per-node labels.
- Dashboard JavaScript now fetches `/api/status` instead of `/status`.
- Invalid monitor responses are classified as `ERROR` where distinguishable from network/connectivity failures.
- Example configuration documents reverse-proxy/VPN/mesh-managed authentication and placeholder-only operational checks.
