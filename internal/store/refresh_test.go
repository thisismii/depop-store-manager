package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestApplyDiscountPercent(t *testing.T) {
	got, err := ApplyDiscountPercent("20.00", 15)
	if err != nil {
		t.Fatal(err)
	}
	if got != "17.00" {
		t.Fatalf("15%% of 20.00 got %s", got)
	}
	got, err = ApplyDiscountPercent("20.00", 25)
	if err != nil {
		t.Fatal(err)
	}
	if got != "15.00" {
		t.Fatalf("25%% of 20.00 got %s", got)
	}
	got, err = ApplyDiscountPercent("19.99", 15)
	if err != nil {
		t.Fatal(err)
	}
	if got != "16.99" {
		t.Fatalf("15%% of 19.99 got %s", got)
	}
}

func TestSuggestRefreshPrice(t *testing.T) {
	keep := SuggestRefreshPrice("20.00", 10)
	if keep.Percent != 0 || keep.Suggested != "20.00" {
		t.Fatalf("fresh listing should keep price: %+v", keep)
	}
	stale := SuggestRefreshPrice("20.00", 60)
	if stale.Percent != 15 || stale.Suggested != "17.00" {
		t.Fatalf("60d suggest 15%%: %+v", stale)
	}
	very := SuggestRefreshPrice("20.00", 120)
	if very.Percent != 25 || very.Suggested != "15.00" {
		t.Fatalf("120d suggest 25%%: %+v", very)
	}
}

func TestParseListingRef(t *testing.T) {
	ref, err := ParseListingRef("https://www.depop.com/products/sampleseller-coco-pants-8463/")
	if err != nil || ref.Slug != "sampleseller-coco-pants-8463" {
		t.Fatalf("url slug got %+v err=%v", ref, err)
	}
	ref, err = ParseListingRef("sampleseller-coco-pants-8463")
	if err != nil || ref.Slug != "sampleseller-coco-pants-8463" {
		t.Fatalf("bare slug got %+v err=%v", ref, err)
	}
	if _, err := ParseListingRef("https://www.depop.com/products/create/"); err == nil {
		t.Fatal("create url should fail")
	}
}

func TestParseNestedSellingHubPictures(t *testing.T) {
	raw := []byte(`{
	  "products": [{
	    "id": 9,
	    "slug": "nested-pics",
	    "description": "x",
	    "dateCreated": "2025-01-15T12:00:00Z",
	    "price": { "priceAmount": "18.00", "currencyName": "USD" },
	    "pictures": [
	      [
	        {"url":"https://media-photos.depop.com/a/P5.jpg","width":320,"id":1},
	        {"url":"https://media-photos.depop.com/a/P0.jpg","width":1280,"id":1}
	      ],
	      [
	        {"url":"https://media-photos.depop.com/b/P5.jpg","width":320,"id":2},
	        {"url":"https://media-photos.depop.com/b/P0.jpg","width":1280,"id":2}
	      ]
	    ]
	  }]
	}`)
	req, err := ParseSyncPayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	p := req.Products[0]
	if len(p.PhotoURLs) != 2 {
		t.Fatalf("photo_urls=%v", p.PhotoURLs)
	}
	if p.PhotoURLs[0] != "https://media-photos.depop.com/a/P0.jpg" {
		t.Fatalf("want largest first photo, got %s", p.PhotoURLs[0])
	}
	if p.PhotoURLs[1] != "https://media-photos.depop.com/b/P0.jpg" {
		t.Fatalf("want largest second photo, got %s", p.PhotoURLs[1])
	}
}

func TestMergeRetargetsPendingRefreshSlug(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	t0 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	synced := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)

	first, err := cs.Merge([]Product{{
		ID: 10, Slug: "old-slug", Description: "old", CreatedAt: t0, Status: StatusActive,
		Price: Price{PriceAmount: "20.00", CurrencyName: "USD"},
	}}, synced, false)
	if err != nil {
		t.Fatal(err)
	}
	itemID := first.Products[0].ItemID
	if _, err := cs.SetRefreshPlan(itemID, "17.00", "https://www.depop.com/products/new-slug/"); err != nil {
		t.Fatal(err)
	}

	t1 := time.Date(2026, 10, 31, 13, 0, 0, 0, time.UTC)
	cat, err := cs.Merge([]Product{
		{
			ID: 10, Slug: "old-slug", Description: "old", CreatedAt: t0, Status: StatusActive,
			Price: Price{PriceAmount: "20.00", CurrencyName: "USD"},
		},
		{
			ID: 99, Slug: "new-slug", Description: "fresh copy", CreatedAt: t1, Status: StatusActive,
			Price: Price{PriceAmount: "17.00", CurrencyName: "USD"},
		},
	}, synced.Add(time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Products) != 1 {
		t.Fatalf("want 1 local row after retarget, got %d", len(cat.Products))
	}
	p := cat.Products[0]
	if p.ItemID != itemID {
		t.Fatalf("item_id changed: %s vs %s", p.ItemID, itemID)
	}
	if p.ID != 99 {
		t.Fatalf("depop id want 99 got %d", p.ID)
	}
	if p.RefreshCount != 1 {
		t.Fatalf("refresh_count=%d", p.RefreshCount)
	}
	if len(p.DepopIDHistory) != 1 || p.DepopIDHistory[0] != 10 {
		t.Fatalf("history=%v", p.DepopIDHistory)
	}
	if !p.FirstListedAt.Equal(t0) {
		t.Fatalf("first_listed_at wiped: %v", p.FirstListedAt)
	}
	if p.PendingRefreshSlug != "" {
		t.Fatalf("pending slug still set: %s", p.PendingRefreshSlug)
	}
}

func TestMergeSkipsRetiredDepopID(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	t0 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 10, 31, 13, 0, 0, 0, time.UTC)
	synced := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)

	first, err := cs.Merge([]Product{{
		ID: 10, Slug: "old-slug", Description: "old", CreatedAt: t0, Status: StatusActive,
		Price: Price{PriceAmount: "20.00", CurrencyName: "USD"},
	}}, synced, false)
	if err != nil {
		t.Fatal(err)
	}
	itemID := first.Products[0].ItemID
	if _, err := cs.SetRefreshPlan(itemID, "17.00", "new-slug"); err != nil {
		t.Fatal(err)
	}
	if _, err := cs.Merge([]Product{{
		ID: 99, Slug: "new-slug", Description: "fresh", CreatedAt: t1, Status: StatusActive,
		Price: Price{PriceAmount: "17.00", CurrencyName: "USD"},
	}}, synced.Add(time.Hour), false); err != nil {
		t.Fatal(err)
	}

	cat, err := cs.Merge([]Product{
		{
			ID: 10, Slug: "old-slug", Description: "old still live", CreatedAt: t0, Status: StatusActive,
			Price: Price{PriceAmount: "20.00", CurrencyName: "USD"},
		},
		{
			ID: 99, Slug: "new-slug", Description: "fresh", CreatedAt: t1, Status: StatusActive,
			Price: Price{PriceAmount: "17.00", CurrencyName: "USD"},
		},
	}, synced.Add(2*time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Products) != 1 {
		t.Fatalf("retired old id minted extra row: %d", len(cat.Products))
	}
	if cat.Products[0].ID != 99 || cat.Products[0].ItemID != itemID {
		t.Fatalf("row=%+v", cat.Products[0])
	}
}

func TestSampleFixtureMultiPhotoRefreshPack(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "fixtures", "sample-products.json"))
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSyncPayload(raw)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	var multi, coverOnly int
	for _, p := range req.Products {
		if p.Status == "" {
			p.Status = StatusActive
		}
		pack := RefreshPack(p, now)
		if pack.PhotoCount >= 2 {
			multi++
			if pack.PhotosCoverOnly {
				t.Fatalf("%s multi-photo flagged cover-only", p.Slug)
			}
		}
		if pack.PhotosCoverOnly {
			coverOnly++
		}
	}
	if multi < 2 {
		t.Fatalf("fixture should include ≥2 multi-photo products, got %d", multi)
	}
	if coverOnly < 1 {
		t.Fatalf("fixture should include ≥1 cover-only product, got %d", coverOnly)
	}
}

func TestRefreshPackIncludesAllPhotoURLs(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	created := now.Add(-90 * 24 * time.Hour)
	urls := []string{
		"https://media-photos.depop.com/fixture/a/P0.jpg",
		"https://media-photos.depop.com/fixture/b/P0.jpg",
		"https://media-photos.depop.com/fixture/c/P0.jpg",
	}
	p := Product{
		ItemID:      "item-multi-photo",
		ID:          42,
		Slug:        "fixture-multi-photo-jacket",
		Description: "Multi-photo fixture",
		CreatedAt:   created,
		Status:      StatusActive,
		CoverURL:    urls[0],
		PhotoURLs:   urls,
		Price:       Price{PriceAmount: "40.00", CurrencyName: "USD"},
	}
	pack := RefreshPack(p, now)
	if len(pack.PhotoURLs) != 3 {
		t.Fatalf("want 3 photo_urls, got %v", pack.PhotoURLs)
	}
	for i, want := range urls {
		if pack.PhotoURLs[i] != want {
			t.Fatalf("photo_urls[%d]=%s want %s", i, pack.PhotoURLs[i], want)
		}
	}
	if pack.PhotoCount != 3 {
		t.Fatalf("photo_count=%d", pack.PhotoCount)
	}
	if pack.PhotosCoverOnly {
		t.Fatal("multi-photo pack should not be cover-only")
	}
	if pack.PostDescription != "Multi-photo fixture" {
		t.Fatalf("post_description=%q", pack.PostDescription)
	}
	if pack.SuggestedPercent != 15 || pack.PriceAmount != "40.00" {
		t.Fatalf("keep-by-default price signal broken: %+v", pack)
	}
	if pack.SuggestedAmount == "" || pack.CreateURL == "" {
		t.Fatalf("incomplete pack: %+v", pack)
	}
}

func TestRefreshPackCoverOnlyWarning(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	created := now.Add(-70 * 24 * time.Hour)
	cover := "https://media-photos.depop.com/fixture/cover-only/P0.jpg"

	emptyPhotos := RefreshPack(Product{
		ItemID: "cover-fallback", ID: 1, Slug: "cover-fallback",
		Description: "x", CreatedAt: created, Status: StatusActive,
		CoverURL: cover, Price: Price{PriceAmount: "12.00", CurrencyName: "USD"},
	}, now)
	if !emptyPhotos.PhotosCoverOnly {
		t.Fatal("expected photos_cover_only when Sync stored no photo_urls")
	}
	if len(emptyPhotos.PhotoURLs) != 1 || emptyPhotos.PhotoURLs[0] != cover {
		t.Fatalf("want cover fallback in photo_urls, got %v", emptyPhotos.PhotoURLs)
	}

	single := RefreshPack(Product{
		ItemID: "cover-single", ID: 2, Slug: "cover-single",
		Description: "y", CreatedAt: created, Status: StatusActive,
		CoverURL: cover, PhotoURLs: []string{cover},
		Price: Price{PriceAmount: "12.00", CurrencyName: "USD"},
	}, now)
	if !single.PhotosCoverOnly {
		t.Fatal("single photo_url should flag cover-only")
	}
	if single.PhotoCount != 1 {
		t.Fatalf("photo_count=%d", single.PhotoCount)
	}
}

func TestRefreshPackPrefersPendingDescription(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	p := Product{
		ItemID: "pending-desc", ID: 3, Slug: "pending-desc",
		Description: "original", PendingDescription: "approved rewrite",
		CreatedAt: now.Add(-80 * 24 * time.Hour), Status: StatusActive,
		PhotoURLs: []string{
			"https://media-photos.depop.com/fixture/1.jpg",
			"https://media-photos.depop.com/fixture/2.jpg",
		},
		Price: Price{PriceAmount: "25.00", CurrencyName: "USD"},
	}
	pack := RefreshPack(p, now)
	if pack.PostDescription != "approved rewrite" {
		t.Fatalf("post_description=%q", pack.PostDescription)
	}
	if pack.PhotosCoverOnly {
		t.Fatal("two photos should not be cover-only")
	}
}

func TestSetRefreshPlanRejectsSold(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	synced := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	t0 := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	first, err := cs.Merge([]Product{{
		ID: 1, Slug: "sold", Description: "x", CreatedAt: t0, Status: StatusSold,
		Price: Price{PriceAmount: "10.00", CurrencyName: "USD"},
	}}, synced, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cs.SetRefreshPlan(first.Products[0].ItemID, "8.00", ""); err == nil {
		t.Fatal("expected error for sold listing")
	}
}
