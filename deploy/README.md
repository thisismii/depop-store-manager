# Deploy scaffolding

Example unit/config files for running the Go dashboard/API on a VM behind a reverse proxy. **No secrets in this folder.** Do not put Depop credentials on the server. Hosting does not enable silent Depop writes.

The full free-tier-aware GCP operator runbook (cost pitfalls, firewall/DNS/TLS, what only the VM owner can do) is **not** in this repo — it lives in the Cursor Project store as `docs/gcp-hosted-setup.md`.

## Layout

| File | Purpose |
|------|---------|
| `systemd/depop-store-manager.service` | Run the binary as user `depop`, loopback only |
| `Caddyfile.example` | TLS reverse proxy + basic auth in front of the app |
| `env.example` | Env var names for `/etc/depop-store-manager.env` |
| `cloudflared-config.example.yml` | Optional tunnel instead of a public VM IP |

## Install sketch

1. Build: `go build -o depop-server ./cmd/server` (Go 1.22+). Install under `/opt/depop-store-manager` with `web/` and a writable `data/` (e.g. `/var/lib/depop-store-manager/data`).
2. Copy `env.example` → `/etc/depop-store-manager.env` (mode `640`); fill values on the VM only. Never commit the real file.
3. Install the systemd unit; `systemctl enable --now depop-store-manager`.
4. Put Caddy or `cloudflared` in front — **do not** open TCP `8787` to the internet.
5. Until app login exists, gate the site with Caddy `basicauth` or Cloudflare Access.

## Smoke

```bash
curl -sS http://127.0.0.1:8787/api/health
```

## Gaps (not solved here)

- Extension still defaults to `http://127.0.0.1:8787`.
- No multi-user / per-seller isolation in these examples.
