# Plan: Bulk select + exact Refresh pack fidelity

- **Status:** needs_human
- **Backlog ref:** North-star / exact-relist Phase 2 + bulk select for stale Refresh; pairs with Should #3 photos
- **Owner:** cloud-agent
- **Branch / PR:** cursor/bulk-exact-refresh-f1bc — https://github.com/thisismii/depop-store-manager/pull/3
- **Started:** 2026-12-03
- **Last updated:** 2026-12-03

## Goal

Seller can **select some or all stale listings**, start Refresh for that selection, and get an **exact pack** per item (description / approved pending rewrite, price keep-by-default, **all** `photo_urls`) with a clear **cover-only** warning when Sync only stored the cover.

## Slice (in scope)

- Refresh queue: checkboxes, select all / none, **Refresh selected** → walk packs in order (bulk session; prices from chosen column)
- Dashboard Stale tab: checkboxes + **Refresh selected** → same bulk session (`?item_ids=…`)
- Pack fidelity: expose all `photo_urls`; fall back to `cover_url` when photos empty; `photos_cover_only` flag + UI warning when fewer than 2 photo URLs
- Multi-photo synthetic fixture product(s) + store tests (pack length ≥ 2; cover-only flag; retarget identity still green)
- Short create-form gap list (brand / size / condition / shipping) — docs only
- No Depop write, no live catalog / secrets in git

## Out of scope

- Silent or auto create/delete on Depop (confirm-before-write stays)
- Live Sync photo fidelity / degradation checks (Human-later)
- Assisted create fill (exact-relist Phase B) and confirm-delete assist (Phase C)
- Hold-age ledger, Boost, portable Sheets account

## Create-form gaps (exact pack today)

| Field | In Sync / store? | In Refresh pack? |
|-------|------------------|------------------|
| Description / `pending_description` | yes | yes (`post_description`) |
| Price (keep default) | yes | yes |
| All `photo_urls` | when hub sends pictures | yes (+ cover-only warning) |
| Brand / size / condition | not stored as first-class fields | **no** |
| Shipping address ids | no | **no** |

Capture more fields only via fixtures later — never commit live dumps.

## Checkpoints

### Cloud (agent must pass)

| ID | Check | How to verify | Result |
|----|-------|---------------|--------|
| C1 | Unit tests green | `export PATH=/usr/local/go/bin:$PATH && go test ./...` | **pass** (2026-12-03) |
| C2 | Server builds | `go build -o /dev/null ./cmd/server` | **pass** (2026-12-03) |
| C3 | Multi-photo pack | Store test: synthetic product with ≥2 `photo_urls` → `RefreshPack` exposes all; `photos_cover_only` false | **pass** — `TestRefreshPackIncludesAllPhotoURLs` + `TestSampleFixtureMultiPhotoRefreshPack` |
| C4 | Cover-only flag | Store test: cover only / single cover URL → `photos_cover_only` true; pack still exposes at least cover for copy | **pass** — `TestRefreshPackCoverOnlyWarning` |
| C5 | Retarget identity | Existing `TestMergeRetargetsPendingRefreshSlug` still passes | **pass** |
| C6 | Bulk UI static | Review `web/refresh.js` + `web/app.js`: select some/all, start Refresh for selection, pack cover-only warning, no silent Depop write | **pass** — queue + Stale checkboxes, bulk nav, cover-warn; create is open-link only |

### Human-later (owner / laptop)

| ID | Check | Blocked on | Result |
|----|-------|------------|--------|
| H1 | Live Sync of a multi-photo listing fills full `photo_urls` (not cover-only) | Chrome extension + Selling Hub | open |
| H2 | After Sync, cover-only warning matches reality; no false “done” if hub still cover-only | Laptop Sync sample | open |
| H3 | Photo quality / degradation when saving pack URLs into a new Depop create | Laptop + Depop create | open |
| H4 | Bulk select → walk packs → manual create + paste URL + delete old; `item_id` unchanged after Sync | Laptop + plugin + Depop | open |
| H5 | Real create/delete still human-gated (no silent write from this slice) | Same | open |

## Demo checkpoint

With fixtures / empty catalog: open `/refresh.html` → select 2+ stale rows (or from Stale tab) → **Refresh selected** → pack shows description, keep-price, multiple photo URLs **or** explicit cover-only warning → Copy photos / description works. Nothing posts to Depop.

## Related plans

- [`2026-11-18-photos-on-refresh.md`](2026-11-18-photos-on-refresh.md) — C1–C4 photo fidelity (this PR should satisfy)
- [`2026-11-18-exact-relist-sku.md`](2026-11-18-exact-relist-sku.md) — Phase A pack fidelity
- [`2026-11-25-extension-stale-popup.md`](2026-11-25-extension-stale-popup.md) — Phase 1 popup (merged PR #2)

## Notes / failures

Leave H1–H5 open. Do not mark live photo fidelity done from Cloud.
