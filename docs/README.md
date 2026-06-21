# db-monitor docs

Start with the root [README](../README.md) for the shortest Docker Compose path. These docs provide more detailed setup notes.

Security context: db-monitor was vibe-coded / AI-assisted, then tested and used in a VPN-protected environment. It does not provide built-in authentication; protect the dashboard and status API with a VPN, private mesh, SSO, or authenticated reverse proxy.

Quick start guides:

- [Docker Compose quick start](quick-start-compose.md) - run the published container with a minimal working check.
- [Source quick start](quick-start-source.md) - run the Go service directly from a checkout.
- [Exposed API](api.md) - every HTTP endpoint served by db-monitor.
- [Code reference](reference/index.md) - package map and runtime flow for contributors.

Reference files in the repository:

- `config.example.yml` documents every supported configuration key.
- `compose.example.yml` is the production-oriented Compose template.
- `compose.dev.yml` builds the image locally for development or pre-release testing.

Security model: db-monitor does not implement dashboard authentication. Put authentication and access control at your reverse proxy, VPN, mesh, or SSO layer, and keep `/healthz` available only where probes need it.
