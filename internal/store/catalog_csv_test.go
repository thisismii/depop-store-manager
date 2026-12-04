package store

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteCatalogCSV_roundTrip(t *testing.T) {
	soldAt := time.Date(2026, 9, 14, 3, 0, 0, 0, time.UTC)
	products := []Product{
		{
			ItemID:             "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeee1",
			ID:                 900001,
			Slug:               "sample-linen-blazer-navy-s",
			Description:        "Navy linen blazer, size S.\nLight wear.",
			PendingDescription: "Headline\n\n• Brand: …",
			CreatedAt:          time.Date(2025, 4, 12, 15, 22, 0, 0, time.UTC),
			FirstListedAt:      time.Date(2025, 4, 12, 15, 22, 0, 0, time.UTC),
			Status:             StatusActive,
			ListedFor:          "",
			RefreshCount:       1,
			CoverURL:           "https://media-photos.depop.com/fixture/sample/blazer-1.jpg",
			PhotoURLs: []string{
				"https://media-photos.depop.com/fixture/sample/blazer-1.jpg",
				"https://media-photos.depop.com/fixture/sample/blazer-2.jpg",
			},
			PendingRefreshSlug: "",
			PendingPrice:       "",
			DepopIDHistory:     []int64{800001},
			Price:              Price{PriceAmount: "48.00", CurrencyName: "USD"},
		},
		{
			ItemID:        "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeee2",
			ID:            900099,
			Slug:          "sample-sold-tee",
			Description:   "Sold tee",
			CreatedAt:     time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
			FirstListedAt: time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
			SoldAt:        &soldAt,
			Status:        StatusSold,
			ListedFor:     "Alex",
			Gross:         "16.53",
			BooksTitle:    "Sold tee",
			BooksReviewOK: true,
			Price:         Price{PriceAmount: "20.00", CurrencyName: "USD"},
		},
	}

	var buf bytes.Buffer
	n, err := WriteCatalogCSV(&buf, products)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}

	got, err := ReadCatalogCSV(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("read %d rows", len(got))
	}
	if got[0].ItemID != products[0].ItemID {
		t.Fatalf("item_id[0] = %s", got[0].ItemID)
	}
	if got[0].ID != 900001 || got[0].Slug != "sample-linen-blazer-navy-s" {
		t.Fatalf("depop fields: %+v", got[0])
	}
	if got[0].PendingDescription == "" || len(got[0].PhotoURLs) != 2 {
		t.Fatalf("pending/photos lost: %+v", got[0])
	}
	if len(got[0].DepopIDHistory) != 1 || got[0].DepopIDHistory[0] != 800001 {
		t.Fatalf("history = %v", got[0].DepopIDHistory)
	}
	if got[1].ItemID != products[1].ItemID {
		t.Fatalf("item_id[1] = %s", got[1].ItemID)
	}
	if got[1].Status != StatusSold || got[1].ListedFor != "Alex" || got[1].Gross != "16.53" {
		t.Fatalf("sold fields: %+v", got[1])
	}
	if got[1].SoldAt == nil || !got[1].SoldAt.Equal(soldAt) {
		t.Fatalf("sold_at = %v", got[1].SoldAt)
	}
	if !got[1].FirstListedAt.Equal(products[1].FirstListedAt) {
		t.Fatalf("first_listed_at changed: %v", got[1].FirstListedAt)
	}
}

func TestWriteCatalogCSV_headerOnly(t *testing.T) {
	var buf bytes.Buffer
	n, err := WriteCatalogCSV(&buf, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("n = %d", n)
	}
	got := strings.TrimSpace(buf.String())
	want := strings.Join(CatalogCSVHeaders, ",")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestReadCatalogCSV_requiresItemID(t *testing.T) {
	raw := "item_id,id,slug,status,description,created_at,first_listed_at,price_amount,currency_name\n" +
		",1,x,active,desc,2025-01-01T00:00:00Z,2025-01-01T00:00:00Z,1.00,USD\n"
	_, err := ReadCatalogCSV(strings.NewReader(raw))
	if err == nil || !strings.Contains(err.Error(), "item_id required") {
		t.Fatalf("err = %v", err)
	}
}

func TestMergeCatalogCSV_preservesItemID(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")
	cs := NewCatalogStore(path)

	firstListed := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	created := time.Date(2025, 4, 12, 15, 22, 0, 0, time.UTC)
	_, err := cs.Replace([]Product{
		{
			ItemID:        "keep-me-uuid-0001",
			ID:            900001,
			Slug:          "old-slug",
			Description:   "old desc",
			CreatedAt:     created,
			FirstListedAt: firstListed,
			Status:        StatusActive,
			Price:         Price{PriceAmount: "40.00", CurrencyName: "USD"},
		},
	}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	incoming := []Product{
		{
			ItemID:        "keep-me-uuid-0001",
			ID:            900777,
			Slug:          "new-slug-after-relist",
			Description:   "new desc",
			CreatedAt:     time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			FirstListedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), // should NOT overwrite
			Status:        StatusActive,
			PendingPrice:  "38.00",
			PhotoURLs:     []string{"https://media-photos.depop.com/fixture/a.jpg"},
			Price:         Price{PriceAmount: "38.00", CurrencyName: "USD"},
		},
		{
			ItemID:        "brand-new-uuid-0002",
			ID:            900002,
			Slug:          "sample-floral-midi-skirt-m",
			Description:   "Floral midi",
			CreatedAt:     time.Date(2025, 5, 1, 10, 5, 0, 0, time.UTC),
			FirstListedAt: time.Date(2025, 5, 1, 10, 5, 0, 0, time.UTC),
			Status:        StatusActive,
			Price:         Price{PriceAmount: "22.00", CurrencyName: "USD"},
		},
	}

	cat, res, err := cs.MergeCatalogCSV(incoming)
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated != 1 || res.Inserted != 1 {
		t.Fatalf("res = %+v", res)
	}
	if len(cat.Products) != 2 {
		t.Fatalf("products = %d", len(cat.Products))
	}

	var kept, inserted *Product
	for i := range cat.Products {
		switch cat.Products[i].ItemID {
		case "keep-me-uuid-0001":
			kept = &cat.Products[i]
		case "brand-new-uuid-0002":
			inserted = &cat.Products[i]
		}
	}
	if kept == nil || inserted == nil {
		t.Fatalf("missing rows: %+v", cat.Products)
	}
	if kept.ItemID != "keep-me-uuid-0001" {
		t.Fatal("item_id changed on update")
	}
	if !kept.FirstListedAt.Equal(firstListed) {
		t.Fatalf("first_listed_at overwritten: %v", kept.FirstListedAt)
	}
	if kept.ID != 900777 || kept.Slug != "new-slug-after-relist" {
		t.Fatalf("depop retarget fields: id=%d slug=%s", kept.ID, kept.Slug)
	}
	if kept.PendingPrice != "38.00" || kept.Description != "new desc" {
		t.Fatalf("updated fields missing: %+v", kept)
	}
	if inserted.ItemID != "brand-new-uuid-0002" || inserted.ID != 900002 {
		t.Fatalf("insert: %+v", inserted)
	}

	// Round-trip via CSV bytes through the same store does not mint new ids.
	var buf bytes.Buffer
	if _, err := WriteCatalogCSV(&buf, cat.Products); err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadCatalogCSV(&buf)
	if err != nil {
		t.Fatal(err)
	}
	_, res2, err := cs.MergeCatalogCSV(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Inserted != 0 || res2.Updated != 2 {
		t.Fatalf("second merge res = %+v", res2)
	}
	again, err := cs.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Products) != 2 {
		t.Fatalf("duplicated rows: %d", len(again.Products))
	}
	for _, p := range again.Products {
		if p.ItemID != "keep-me-uuid-0001" && p.ItemID != "brand-new-uuid-0002" {
			t.Fatalf("unexpected item_id %s", p.ItemID)
		}
	}
}

func TestMergeCatalogCSV_rejectsDepopIDCollision(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	_, err := cs.Replace([]Product{
		{
			ItemID:        "owner-a",
			ID:            100,
			Slug:          "a",
			Description:   "a",
			CreatedAt:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			FirstListedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			Status:        StatusActive,
			Price:         Price{PriceAmount: "1.00", CurrencyName: "USD"},
		},
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = cs.MergeCatalogCSV([]Product{{
		ItemID:        "owner-b",
		ID:            100,
		Slug:          "b",
		Description:   "b",
		CreatedAt:     time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		FirstListedAt: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		Status:        StatusActive,
		Price:         Price{PriceAmount: "2.00", CurrencyName: "USD"},
	}})
	if err == nil || !strings.Contains(err.Error(), "already owned") {
		t.Fatalf("err = %v", err)
	}
}

func TestFixtureCatalogCSV_parses(t *testing.T) {
	path := filepath.Join("..", "..", "fixtures", "catalog-export.csv")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	products, err := ReadCatalogCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(products) < 2 {
		t.Fatalf("fixture rows = %d", len(products))
	}
	for _, p := range products {
		if p.ItemID == "" {
			t.Fatal("fixture missing item_id")
		}
		if p.ID == 0 {
			t.Fatalf("fixture %s missing depop id", p.ItemID)
		}
	}
	// Ensure CSV headers match exported schema.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(strings.NewReader(string(raw))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs[0]) != len(CatalogCSVHeaders) {
		t.Fatalf("header width %d want %d", len(recs[0]), len(CatalogCSVHeaders))
	}
	for i, h := range CatalogCSVHeaders {
		if recs[0][i] != h {
			t.Fatalf("header[%d] = %q want %q", i, recs[0][i], h)
		}
	}
}
