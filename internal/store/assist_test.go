package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAssistSessionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cs := NewCatalogStore(filepath.Join(dir, "catalog.json"))
	payload := CreatePayload{
		SchemaVersion:   1,
		Source:          "relist-pack",
		ItemID:          "assist-item",
		OldDepopID:      1,
		Description:     "hello",
		PriceAmount:     "10.00",
		CurrencyName:    "USD",
		PhotoURLs:       []string{"https://media-photos.depop.com/fixture/x.jpg"},
		PhotoCount:      1,
		CreateURL:       CreateListingURL,
		ConfirmRequired: true,
	}
	now := time.Date(2026, 12, 3, 18, 0, 0, 0, time.UTC)
	if err := cs.WriteAssistSession(payload, now); err != nil {
		t.Fatal(err)
	}
	got, err := cs.LoadAssistSession()
	if err != nil || got == nil {
		t.Fatalf("load: %v %#v", err, got)
	}
	if got.ItemID != "assist-item" || got.Payload.PriceAmount != "10.00" {
		t.Fatalf("got %+v", got)
	}
	if !got.Payload.ConfirmRequired {
		t.Fatal("confirm_required cleared")
	}
	if err := cs.ClearAssistSession(); err != nil {
		t.Fatal(err)
	}
	gone, err := cs.LoadAssistSession()
	if err != nil || gone != nil {
		t.Fatalf("expected cleared, got %#v err=%v", gone, err)
	}
}
