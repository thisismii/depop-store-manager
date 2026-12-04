package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBuildCreatePayloadFromFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "sample-products.json"))
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSyncPayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	var found *Product
	for i := range req.Products {
		p := req.Products[i]
		if len(p.PhotoURLs) >= 2 {
			found = &p
			break
		}
	}
	if found == nil {
		t.Fatal("fixture missing multi-photo product")
	}
	found.ItemID = "fixture-item-1"
	found.Status = StatusActive
	payload := BuildCreatePayload(*found, "")
	if payload.SchemaVersion != 1 || payload.Source != "relist-pack" {
		t.Fatalf("payload meta: %+v", payload)
	}
	if !payload.ConfirmRequired {
		t.Fatal("confirm_required must be true")
	}
	if payload.Description == "" || payload.PriceAmount == "" {
		t.Fatalf("missing commercial fields: %+v", payload)
	}
	if payload.PhotoCount < 2 || len(payload.PhotoURLs) < 2 {
		t.Fatalf("want multi photo, got %v", payload.PhotoURLs)
	}
	if payload.CreateURL != CreateListingURL {
		t.Fatalf("create_url=%s", payload.CreateURL)
	}
	if payload.OldDepopID != found.ID {
		t.Fatalf("old_depop_id=%d", payload.OldDepopID)
	}
}

func TestCreatePayloadFixtureFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "create-payload.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload CreatePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.SchemaVersion != 1 {
		t.Fatalf("schema_version=%d", payload.SchemaVersion)
	}
	if !payload.ConfirmRequired {
		t.Fatal("fixture must require confirm")
	}
	if payload.ItemID == "" || payload.Description == "" || len(payload.PhotoURLs) < 1 {
		t.Fatalf("incomplete fixture: %+v", payload)
	}
}

func TestRelistPhaseMachine(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	t0 := now.Add(-90 * 24 * time.Hour)

	first, err := cs.Merge([]Product{{
		ID: 42, Slug: "old-slug", Description: "desc", CreatedAt: t0, Status: StatusActive,
		PhotoURLs: []string{"https://media-photos.depop.com/fixture/a.jpg", "https://media-photos.depop.com/fixture/b.jpg"},
		Price:     Price{PriceAmount: "40.00", CurrencyName: "USD"},
	}}, now, false)
	if err != nil {
		t.Fatal(err)
	}
	itemID := first.Products[0].ItemID

	if _, err := cs.SetRelistPhase(itemID, RelistPhaseCreated, "40.00", "https://www.depop.com/products/new-slug/", now); err == nil {
		t.Fatal("created before planned should fail")
	}
	if _, err := cs.SetRelistPhase(itemID, RelistPhaseDeleteConfirmed, "", "", now); err == nil {
		t.Fatal("delete before created should fail")
	}

	planned, err := cs.SetRelistPhase(itemID, RelistPhasePlanned, "40.00", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if planned.RelistPhase != RelistPhasePlanned || planned.RelistOldDepopID != 42 {
		t.Fatalf("planned=%+v", planned)
	}
	payload := BuildCreatePayload(*planned, planned.PendingPrice)
	if !payload.ConfirmRequired || payload.PriceAmount != "40.00" {
		t.Fatalf("payload=%+v", payload)
	}

	created, err := cs.SetRelistPhase(itemID, RelistPhaseCreated, "", "https://www.depop.com/products/new-slug/", now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if created.RelistPhase != RelistPhaseCreated || created.PendingRefreshSlug != "new-slug" {
		t.Fatalf("created=%+v", created)
	}
	if _, err := cs.SetRelistPhase(itemID, RelistPhaseCreated, "", "https://www.depop.com/products/old-slug/", now); err == nil {
		t.Fatal("same slug as old should fail")
	}

	deleted, err := cs.SetRelistPhase(itemID, RelistPhaseDeleteConfirmed, "", "", now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if deleted.RelistPhase != RelistPhaseDeleteConfirmed || deleted.RelistDeleteConfirmedAt.IsZero() {
		t.Fatalf("delete_confirmed=%+v", deleted)
	}

	cat, err := cs.Merge([]Product{{
		ID: 99, Slug: "new-slug", Description: "fresh", CreatedAt: now.Add(time.Hour), Status: StatusActive,
		Price: Price{PriceAmount: "40.00", CurrencyName: "USD"},
	}}, now.Add(time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Products) != 1 {
		t.Fatalf("rows=%d", len(cat.Products))
	}
	p := cat.Products[0]
	if p.ItemID != itemID {
		t.Fatalf("item_id changed: %s vs %s", p.ItemID, itemID)
	}
	if p.ID != 99 {
		t.Fatalf("depop id=%d", p.ID)
	}
	if p.RelistPhase != RelistPhaseRetargeted {
		t.Fatalf("phase after retarget=%q", p.RelistPhase)
	}
	if p.PendingRefreshSlug != "" {
		t.Fatalf("pending slug still set: %s", p.PendingRefreshSlug)
	}
}

func TestSetRefreshPlanSetsCreatedPhase(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	t0 := now.Add(-70 * 24 * time.Hour)
	first, err := cs.Merge([]Product{{
		ID: 7, Slug: "legacy-old", Description: "x", CreatedAt: t0, Status: StatusActive,
		Price: Price{PriceAmount: "12.00", CurrencyName: "USD"},
	}}, now, false)
	if err != nil {
		t.Fatal(err)
	}
	itemID := first.Products[0].ItemID
	p, err := cs.SetRefreshPlan(itemID, "12.00", "https://www.depop.com/products/legacy-new/")
	if err != nil {
		t.Fatal(err)
	}
	if p.RelistPhase != RelistPhaseCreated || p.PendingRefreshSlug != "legacy-new" {
		t.Fatalf("got %+v", p)
	}
}
