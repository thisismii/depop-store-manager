package ship

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListFixturesDefaultPending(t *testing.T) {
	dir := t.TempDir()
	fixture := writeTestFixture(t, dir)
	state := filepath.Join(dir, "ship-queue.json")
	qs := NewQueueStore(fixture, state)

	all, err := qs.List("all")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("want 3 fixture labels, got %d", len(all))
	}
	for _, l := range all {
		if l.Status != StatusPending {
			t.Fatalf("fresh fixture should be pending, got %s for %s", l.Status, l.LabelID)
		}
		if l.BuyerHandle == "" || l.OrderRef == "" {
			t.Fatalf("missing synthetic fields: %+v", l)
		}
	}

	pending, err := qs.List("pending")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 3 {
		t.Fatalf("pending want 3, got %d", len(pending))
	}
}

func TestSetStatusPersistsAcrossReload(t *testing.T) {
	dir := t.TempDir()
	fixture := writeTestFixture(t, dir)
	state := filepath.Join(dir, "ship-queue.json")
	qs := NewQueueStore(fixture, state)

	got, err := qs.SetStatus("lbl-a", StatusPacked)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusPacked || got.StatusUpdatedAt == nil {
		t.Fatalf("packed: %+v", got)
	}

	_, err = qs.SetStatus("lbl-b", StatusSkipped)
	if err != nil {
		t.Fatal(err)
	}

	qs2 := NewQueueStore(fixture, state)
	pending, err := qs2.List("pending")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].LabelID != "lbl-c" {
		t.Fatalf("pending after overlay: %+v", pending)
	}
	packed, err := qs2.List("packed")
	if err != nil {
		t.Fatal(err)
	}
	if len(packed) != 1 || packed[0].LabelID != "lbl-a" {
		t.Fatalf("packed: %+v", packed)
	}
	skipped, err := qs2.List("skipped")
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 1 || skipped[0].LabelID != "lbl-b" {
		t.Fatalf("skipped: %+v", skipped)
	}

	// Reset to pending removes state entry.
	reset, err := qs2.SetStatus("lbl-a", StatusPending)
	if err != nil {
		t.Fatal(err)
	}
	if reset.Status != StatusPending || reset.StatusUpdatedAt != nil {
		t.Fatalf("reset: %+v", reset)
	}
	pending, err = qs2.List("pending")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 {
		t.Fatalf("pending after reset want 2, got %d", len(pending))
	}
}

func TestSetStatusUnknownAndInvalid(t *testing.T) {
	dir := t.TempDir()
	fixture := writeTestFixture(t, dir)
	qs := NewQueueStore(fixture, filepath.Join(dir, "ship-queue.json"))

	if _, err := qs.SetStatus("missing", StatusPacked); err == nil {
		t.Fatal("expected not found")
	} else if err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := qs.SetStatus("lbl-a", "shipped"); err == nil {
		t.Fatal("expected invalid status")
	}
	if _, err := qs.List("bogus"); err == nil {
		t.Fatal("expected invalid filter")
	}
}

func TestListSortsPendingFirstThenShipBy(t *testing.T) {
	dir := t.TempDir()
	fixture := writeTestFixture(t, dir)
	state := filepath.Join(dir, "ship-queue.json")
	qs := NewQueueStore(fixture, state)
	if _, err := qs.SetStatus("lbl-a", StatusPacked); err != nil {
		t.Fatal(err)
	}
	all, err := qs.List("all")
	if err != nil {
		t.Fatal(err)
	}
	if all[0].LabelID != "lbl-c" || all[1].LabelID != "lbl-b" {
		t.Fatalf("pending should sort by ship_by first: %s %s", all[0].LabelID, all[1].LabelID)
	}
	if all[2].Status != StatusPacked {
		t.Fatalf("packed should rank after pending: %+v", all[2])
	}
}

func writeTestFixture(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "ship-labels.json")
	body := `{
  "labels": [
    {
      "label_id": "lbl-a",
      "order_ref": "ORD-A",
      "buyer_handle": "fixture_a",
      "title": "Item A",
      "carrier": "USPS",
      "service": "Priority",
      "received_at": "2026-12-01T10:00:00Z",
      "ship_by": "2026-12-10",
      "label_preview": "stub A",
      "source": "fixture_inbox"
    },
    {
      "label_id": "lbl-b",
      "order_ref": "ORD-B",
      "buyer_handle": "fixture_b",
      "title": "Item B",
      "carrier": "USPS",
      "service": "Ground",
      "received_at": "2026-12-02T10:00:00Z",
      "ship_by": "2026-12-08",
      "label_preview": "stub B",
      "source": "fixture_inbox"
    },
    {
      "label_id": "lbl-c",
      "order_ref": "ORD-C",
      "buyer_handle": "fixture_c",
      "title": "Item C",
      "carrier": "UPS",
      "service": "Ground",
      "received_at": "2026-12-03T10:00:00Z",
      "ship_by": "2026-12-05",
      "label_preview": "stub C",
      "source": "fixture_inbox"
    }
  ]
}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
