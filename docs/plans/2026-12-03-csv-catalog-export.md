# Plan: CSV catalog export / import (portable store Phase B)

- **Status:** needs_human
- **Backlog ref:** Later / portable catalog preference — CSV by `item_id` before Sheets / hosted
- **Owner:** cloud-agent
- **Branch / PR:** [`cursor/csv-catalog-export-31a7`](https://github.com/thisismii/depop-store-manager/pull/9) · [#9](https://github.com/thisismii/depop-store-manager/pull/9)
- **Started:** 2026-12-03
- **Last updated:** 2026-12-03

## Goal

Seller can **download a portable CSV** of the local catalog (stable `item_id` + key fields) and **merge the same CSV back** on this or another laptop without minting duplicate identities.

## Slice (in scope)

- `WriteCatalogCSV` / `ReadCatalogCSV` / `MergeCatalogCSV` by `item_id`
- Synthetic fixture `fixtures/catalog-export.csv` + round-trip unit tests
- `GET /api/export/catalog.csv` and `POST /api/import/catalog.csv` (multipart `file` or raw CSV body)
- Dashboard: Export catalog CSV + confirm-gated Import catalog CSV
- Local store remains canonical; merge does not delete rows missing from CSV

## Out of scope

- Google Sheets / OAuth
- Hosted multi-user auth / Phase C API
- Silent Depop write, Boost
- Live catalog or secrets in git
- Replacing sold-books sheet export (`/api/export/sold.csv`)

## Checkpoints

### Cloud (agent must pass)

| ID | Check | How to verify | Result |
|----|-------|---------------|--------|
| C1 | Go tests | `export PATH=/usr/local/go/bin:$PATH && go test ./...` | **pass** (2026-12-03) |
| C2 | Go build | `export PATH=/usr/local/go/bin:$PATH && go build -o /dev/null ./cmd/server` | **pass** (2026-12-03) |
| C3 | Round-trip identity | Unit tests: export→import keeps `item_id` / `first_listed_at`; no duplicate rows on second merge; fixture CSV parses | **pass** — `TestWriteCatalogCSV_roundTrip`, `TestMergeCatalogCSV_preservesItemID`, `TestFixtureCatalogCSV_parses` |
| C4 | HTTP affordances | `GET /api/export/catalog.csv` returns CSV header; `POST /api/import/catalog.csv` with fixture merges (temp `data/`) | **pass** — empty export 200; fixture import inserted=3; re-import updated=3 inserted=0 |

### Human-later (owner / laptop)

| ID | Check | Blocked on | Result |
|----|-------|------------|--------|
| H1 | Export live catalog CSV after Sync; open in spreadsheet; `item_id` column present for stale + sold | Laptop + Sync | open |
| H2 | On a clean/`data`-cleared local server, import that CSV; dashboard shows same `item_id`s; Sync afterward does not mint duplicates for those rows | Laptop restore drill | open |
| H3 | Confirm import dialog + merge does not wipe unrelated local rows | Laptop | open |

## Demo checkpoint

Against fixtures / empty catalog: download catalog CSV (header + synthetic rows), POST import of `fixtures/catalog-export.csv`, catalog lists those `item_id`s; re-import updates in place (inserted=0). Dashboard shows Export / Import buttons next to sold CSV.

## Notes / failures

- Photo URLs are pipe-separated in one CSV cell (not binary blobs).
- New CSV rows require a Depop `id`; empty `item_id` is rejected.
- Depop id owned by a different `item_id` → import error (protects identity spine).
