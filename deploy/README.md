# Deploy scaffolding (GCP e2-micro)

Ops-only examples for hosting the local Go dashboard/API on a small VM (e.g. Always Free–eligible `e2-micro`). **No secrets in this folder.** **No Depop credentials on the server.** Confirm-before-write stays enforced in the product; hosting does not enable silent Depop writes.

Full free-tier-aware runbook (cost pitfalls, Path A public IP vs Path B Cloudflare Tunnel, what only the operator can do) lives in the Project store doc `docs/gcp-hosted-setup.md` when working from the Cursor Project. Condensed steps below match the files here.

## Layout

| File | Purpose |
|------|---------|
| `systemd/depop-store-manager.service` | Run the binary as user `depop`, loopback only |
| `Caddyfile.example` | TLS reverse proxy + basic auth in front of the app |
| `env.example` | Env var names for `/etc/depop-store-manager.env` |
| `cloudflared-config.example.yml` | Optional tunnel instead of a billed external IPv4 |

## Operator checklist

1. Confirm VM is `e2-micro` in `us-west1` / `us-central1` / `us-east1`, boot disk **`pd-standard`**, ≤ ~30 GB if staying in Always Free disk allowance.
2. Build: `go build -o depop-server ./cmd/server` (Go 1.22+), install under `/opt/depop-store-manager` with `web/` and a writable `data/` (prefer `/var/lib/depop-store-manager/data`).
3. Copy `env.example` → `/etc/depop-store-manager.env` (mode `640`), fill shop labels / optional OpenAI key. Never commit the real file.
4. Install the systemd unit; `systemctl enable --now depop-store-manager`.
5. Put Caddy or `cloudflared` in front — **do not** open TCP `8787` to the internet.
6. v0 access control: Caddy `basicauth` or Cloudflare Access. The Go app has no seller login yet.
7. Backup `data/catalog.json` off-box. Snapshots are not Always Free.

## Smoke

```bash
curl -sS http://127.0.0.1:8787/api/health
# after proxy + auth:
# curl -sS -u USER:PASS https://YOUR_DOMAIN/api/health
```

## Gaps (not solved by this folder)

- Extension still defaults to `http://127.0.0.1:8787` — needs a configurable API base URL + HTTPS host permission before Sync posts to the hosted origin.
- Multi-user / per-seller isolation needs a separate product slice.
- Always Free is not a forever guarantee; re-check Google’s Free Tier and network pricing docs, and set budget alerts.
