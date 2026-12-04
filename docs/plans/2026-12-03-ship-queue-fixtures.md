# Plan: Ship queue v0 — fixtures + UI

- **Status:** needs_human
- **Backlog ref:** Automations plan §3.1 PR1 — shipping-label consolidation (Cloud-safe first slice); complementary to Relist
- **Owner:** cloud-agent
- **Branch / PR:** cursor/ship-queue-fixtures-2993 — https://github.com/thisismii/depop-store-manager/pull/6
- **Started:** 2026-12-03
- **Last updated:** 2026-12-03

## Goal

Seller can open a **Ship** queue against **synthetic fixture labels**, mark items **packed** or **skipped**, with no mailbox OAuth and no network send.

## Slice (in scope)

- Fixture “inbox” JSON under `fixtures/` (synthetic handles / order refs only — no real PII, no live PDFs)
- Local queue overlay in gitignored `data/` for packed/skipped state
- `GET /api/ship` + `POST /api/ship/status` (pending | packed | skipped)
- Dashboard link + `/ship.html` listing pending labels; filter tabs; mark packed / skipped
- Cloud + Human-later checkpoints in this plan

## Out of scope

- Gmail / IMAP OAuth
- Confirm-send digest / SMTP / mailto send
- Live Depop order APIs or Selling Hub “to ship”
- Relist create/delete automation
- Committing secrets, live catalog, or real shipping addresses / label PDFs
- Boost

## Checkpoints

### Cloud (agent must pass)

| ID | Check | How to verify | Result |
|----|-------|---------------|--------|
| C1 | Go tests | `export PATH=/usr/local/go/bin:$PATH && go test ./...` | **pass** |
| C2 | Go build | `go build -o /dev/null ./cmd/server` | **pass** |
| C3 | Fixture ship queue | `fixtures/ship-labels.json` exists; synthetic only (no real emails/addresses); `go test ./internal/ship/...` covers load + status | **pass** |
| C4 | Ship API + UI wired | `rg -n '/api/ship|ship\\.html' cmd/server web/` shows handlers + Ship page/link; no OAuth / send paths | **pass** |

### Human-later (owner / laptop)

| ID | Check | Blocked on | Result |
|----|-------|------------|--------|
| H1 | Open `/ship.html` with fixtures; mark one packed and one skipped; reload keeps local state under `data/` | Laptop + `./start` | open |
| H2 | Confirm fixture queue is useful shape vs real Depop/carrier label mail (for PR2 drop-folder / mail ingest) | Real inbox sample (local only; do not commit) | open |

## Demo checkpoint

With server running: open `/ship.html` → see pending synthetic labels → **Mark packed** / **Skip** → filters show packed/skipped → nothing emails or talks to Depop.

## Notes / failures

Implements automations plan §3.1 suggested PR1 only. Next slices (PDF drop-folder, mailbox read-only, confirm-send) need their own plans after Keishi answers open Qs in Project `docs/automations-plan.md` §5.
