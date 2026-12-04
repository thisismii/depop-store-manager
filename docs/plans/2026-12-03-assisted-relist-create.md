# Plan: Assisted Relist create + confirm-delete (human-gated)

- **Status:** needs_human
- **Backlog ref:** North-star — exact-relist Phase B/C (assisted create + confirm delete); pairs with [`2026-11-18-exact-relist-sku.md`](2026-11-18-exact-relist-sku.md)
- **Owner:** cloud-agent
- **Branch / PR:** cursor/assisted-relist-create-fd92 — https://github.com/thisismii/depop-store-manager/pull/7
- **Started:** 2026-12-03
- **Last updated:** 2026-12-03

## Goal

Seller can run a **confirm-gated Relist loop** locally: confirm create intent → open Depop create with an **assist pack** (fill/copy helpers, never silent submit) → mark new listing created → **confirm** delete of the old Depop id → Sync **retargets** keeping `item_id`.

## Slice (in scope)

- Local **relist phase** state machine on the catalog row: `planned` → `created` → `delete_confirmed` → `retargeted`
- Confirm UX on `/refresh.html` pack: explicit confirm before create jump; confirm before delete step
- Fixture-shaped **create payload** from Refresh pack (desc / photos / price / old ids) + unit tests that never hit Depop
- Extension **create assist**: when a planned pack is pending, inject a non-submitting helper on Depop create (fill/copy + “you still click Post”)
- Wire pack CTA toward: Confirm Relist → Assist create → Confirm delete → Sync
- Docs: this plan; Human-later for live Record Post + real create/delete

## Out of scope

- Silent create or delete on Depop (Never until owner changes rules)
- Boost / forced price cuts
- Full create-form parity (brand/size/condition/shipping) beyond what Sync already stores
- Proving live submit automation without Depop (blocked → Human-later)
- Committing `data/`, live captures, or secrets

## Grill / confirm gates (product)

1. **Every create** requires an explicit local Confirm Relist (phase → `planned`) before assisted open.
2. **Extension never auto-clicks Post** — assist may fill fields / copy pack; seller submits.
3. **Every delete** requires Confirm delete old (phase → `delete_confirmed`) before we treat the old listing as ready to remove; still no silent Depop delete API in this slice.
4. Identity: Sync retarget keeps `item_id` / `first_listed_at` (existing); phase becomes `retargeted`.

## Checkpoints

### Cloud (agent must pass)

| ID | Check | How to verify | Result |
|----|-------|---------------|--------|
| C1 | Go tests | `export PATH=/usr/local/go/bin:$PATH && go test ./...` | **pass** (2026-12-03) |
| C2 | Go build | `go build -o /dev/null ./cmd/server` | **pass** (2026-12-03) |
| C3 | State machine transitions | Unit tests: plan → created → delete_confirmed → retargeted; illegal skips rejected; `item_id` unchanged on retarget | **pass** — `TestRelistPhaseMachine` |
| C4 | Create payload from fixture pack | Fixture/product → `BuildCreatePayload` has description, ≥1 photo URL, price, `confirm_required=true`, no live network | **pass** — `TestBuildCreatePayloadFromFixture` + `fixtures/create-payload.json` |
| C5 | Confirm UX present (static) | `rg` Relist pack / extension: confirm create + confirm delete copy; no “auto-post” / silent submit claims | **pass** |

### Human-later (owner / laptop)

| ID | Check | Blocked on | Result |
|----|-------|------------|--------|
| H1 | Record Post capture of one real create; compare to fixture create-payload shape | Laptop + Chrome + Depop | open |
| H2 | Assisted create: Confirm Relist → open create → assist fills/copies → seller Posts → paste URL → phase `created` | Live Depop | open |
| H3 | Confirm delete old → Sync → same `item_id`, phase `retargeted`, catalog healthy | Live Depop + Sync | open |

## Demo checkpoint (Cloud)

With a temp catalog / unit tests: plan an item → create-payload JSON looks like a Relist pack clone → mark created with synthetic slug → confirm delete → Merge retarget keeps `item_id`. Pack UI shows phase steps and confirm buttons. Extension ships create-assist script that refuses to submit without a human Post click.

## Notes / failures

- Full submit automation cannot be proven in Cloud (no Depop login). Ship strongest assist + gates + docs; leave H1–H3 open.
- Prefer Record Post learnings over forged create `fetch` (WAF / SW). See [`docs/HANDOFF.md`](../HANDOFF.md).
