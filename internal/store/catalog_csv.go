package store

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// CatalogCSVHeaders is the portable full-catalog CSV schema (Phase B).
// item_id is the identity spine; Depop id/slug are ephemeral.
var CatalogCSVHeaders = []string{
	"item_id",
	"id",
	"slug",
	"status",
	"description",
	"pending_description",
	"created_at",
	"first_listed_at",
	"sold_at",
	"listed_for",
	"location",
	"gross",
	"books_title",
	"books_review_ok",
	"refresh_count",
	"cover_url",
	"photo_urls",
	"pending_refresh_slug",
	"pending_price",
	"depop_id_history",
	"price_amount",
	"currency_name",
	"relist_phase",
	"relist_old_depop_id",
	"relist_old_slug",
}

// CatalogCSVImportResult summarizes MergeCatalogCSV.
type CatalogCSVImportResult struct {
	Rows     int
	Inserted int
	Updated  int
	Skipped  int
}

// WriteCatalogCSV writes every product as a portable catalog CSV (UTF-8).
// Sorted by item_id for stable diffs. Returns the number of data rows written.
func WriteCatalogCSV(w io.Writer, products []Product) (int, error) {
	cw := csv.NewWriter(w)
	if err := cw.Write(CatalogCSVHeaders); err != nil {
		return 0, fmt.Errorf("write catalog csv header: %w", err)
	}

	ordered := append([]Product(nil), products...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].ItemID == ordered[j].ItemID {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].ItemID < ordered[j].ItemID
	})

	for _, p := range ordered {
		row := []string{
			strings.TrimSpace(p.ItemID),
			strconv.FormatInt(p.ID, 10),
			p.Slug,
			normalizeStatus(p.Status),
			p.Description,
			p.PendingDescription,
			formatCSVTime(p.CreatedAt),
			formatCSVTime(p.FirstListedAt),
			formatCSVTimePtr(p.SoldAt),
			p.ListedFor,
			p.Location,
			p.Gross,
			p.BooksTitle,
			strconv.FormatBool(p.BooksReviewOK),
			strconv.Itoa(p.RefreshCount),
			p.CoverURL,
			joinPipe(p.PhotoURLs),
			p.PendingRefreshSlug,
			p.PendingPrice,
			joinInt64Pipe(p.DepopIDHistory),
			p.Price.PriceAmount,
			p.Price.CurrencyName,
			p.RelistPhase,
			formatOptionalInt64(p.RelistOldDepopID),
			p.RelistOldSlug,
		}
		if row[3] == "" {
			row[3] = StatusActive
		}
		if err := cw.Write(row); err != nil {
			return 0, fmt.Errorf("write catalog csv row: %w", err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return 0, err
	}
	return len(ordered), nil
}

// ReadCatalogCSV parses a portable catalog CSV into products.
// Every data row must include a non-empty item_id (identity spine).
func ReadCatalogCSV(r io.Reader) ([]Product, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read catalog csv: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("catalog csv empty")
	}
	idx := mapHeaders(records[0])
	if _, ok := idx["item_id"]; !ok {
		return nil, fmt.Errorf("catalog csv missing item_id column")
	}

	out := make([]Product, 0, len(records)-1)
	seenItem := map[string]struct{}{}
	for i, rec := range records[1:] {
		itemID := strings.TrimSpace(col(rec, idx, "item_id"))
		if itemID == "" {
			return nil, fmt.Errorf("catalog csv row %d: item_id required", i+2)
		}
		if _, dup := seenItem[itemID]; dup {
			return nil, fmt.Errorf("catalog csv row %d: duplicate item_id %s", i+2, itemID)
		}
		seenItem[itemID] = struct{}{}

		idStr := strings.TrimSpace(col(rec, idx, "id"))
		var id int64
		if idStr != "" {
			id, err = strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("catalog csv row %d: id: %w", i+2, err)
			}
		}

		createdAt, err := parseCSVTimeRequired(col(rec, idx, "created_at"), i+2, "created_at")
		if err != nil {
			return nil, err
		}
		firstListed := createdAt
		if s := strings.TrimSpace(col(rec, idx, "first_listed_at")); s != "" {
			firstListed, err = parseCSVTimeRequired(s, i+2, "first_listed_at")
			if err != nil {
				return nil, err
			}
		}
		var soldAt *time.Time
		if s := strings.TrimSpace(col(rec, idx, "sold_at")); s != "" {
			t, err := parseCSVTimeRequired(s, i+2, "sold_at")
			if err != nil {
				return nil, err
			}
			soldAt = &t
		}

		status := normalizeStatus(col(rec, idx, "status"))
		if status == "" {
			status = StatusActive
		}

		refreshCount := 0
		if s := strings.TrimSpace(col(rec, idx, "refresh_count")); s != "" {
			refreshCount, err = strconv.Atoi(s)
			if err != nil {
				return nil, fmt.Errorf("catalog csv row %d: refresh_count: %w", i+2, err)
			}
		}

		booksOK := false
		if s := strings.TrimSpace(col(rec, idx, "books_review_ok")); s != "" {
			booksOK, err = strconv.ParseBool(s)
			if err != nil {
				return nil, fmt.Errorf("catalog csv row %d: books_review_ok: %w", i+2, err)
			}
		}

		history, err := parseInt64Pipe(col(rec, idx, "depop_id_history"), i+2)
		if err != nil {
			return nil, err
		}

		var oldDepopID int64
		if s := strings.TrimSpace(col(rec, idx, "relist_old_depop_id")); s != "" {
			oldDepopID, err = strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("catalog csv row %d: relist_old_depop_id: %w", i+2, err)
			}
		}

		currency := strings.TrimSpace(col(rec, idx, "currency_name"))
		if currency == "" {
			currency = "USD"
		}

		out = append(out, Product{
			ItemID:             itemID,
			ID:                 id,
			Slug:               strings.TrimSpace(col(rec, idx, "slug")),
			Description:        col(rec, idx, "description"),
			PendingDescription: col(rec, idx, "pending_description"),
			CreatedAt:          createdAt,
			FirstListedAt:      firstListed,
			SoldAt:             soldAt,
			Status:             status,
			ListedFor:          strings.TrimSpace(col(rec, idx, "listed_for")),
			Location:           strings.TrimSpace(col(rec, idx, "location")),
			Gross:              strings.TrimSpace(col(rec, idx, "gross")),
			BooksTitle:         strings.TrimSpace(col(rec, idx, "books_title")),
			BooksReviewOK:      booksOK,
			RefreshCount:       refreshCount,
			CoverURL:           strings.TrimSpace(col(rec, idx, "cover_url")),
			PhotoURLs:          splitPipe(col(rec, idx, "photo_urls")),
			PendingRefreshSlug: strings.TrimSpace(col(rec, idx, "pending_refresh_slug")),
			PendingPrice:       strings.TrimSpace(col(rec, idx, "pending_price")),
			DepopIDHistory:     history,
			RelistPhase:        strings.TrimSpace(col(rec, idx, "relist_phase")),
			RelistOldDepopID:   oldDepopID,
			RelistOldSlug:      strings.TrimSpace(col(rec, idx, "relist_old_slug")),
			Price: Price{
				PriceAmount:  strings.TrimSpace(col(rec, idx, "price_amount")),
				CurrencyName: currency,
			},
		})
	}
	return out, nil
}

// MergeCatalogCSV merges CSV products into the local store by item_id.
// Existing item_id rows are updated in place (identity preserved).
// Unknown item_id rows are inserted. Never mints a new item_id for a CSV row.
// Does not delete local rows missing from the CSV (merge, not replace).
func (s *CatalogStore) MergeCatalogCSV(incoming []Product) (*Catalog, *CatalogCSVImportResult, error) {
	res := &CatalogCSVImportResult{Rows: len(incoming)}
	if len(incoming) == 0 {
		cat, err := s.Load()
		if err != nil && !errors.Is(err, ErrNotSynced) {
			return nil, nil, err
		}
		if cat == nil {
			cat = &Catalog{SyncedAt: time.Now().UTC(), Products: nil}
		}
		return cat, res, nil
	}

	existing := map[string]int{} // item_id -> index
	var products []Product
	prev, err := s.Load()
	if err != nil && !errors.Is(err, ErrNotSynced) {
		return nil, nil, err
	}
	syncedAt := time.Now().UTC()
	if prev != nil {
		products = append([]Product(nil), prev.Products...)
		syncedAt = prev.SyncedAt
		for i, p := range products {
			if p.ItemID != "" {
				existing[p.ItemID] = i
			}
		}
	}

	depopOwners := map[int64]string{} // depop id -> item_id
	rebuildDepopOwners := func() {
		depopOwners = map[int64]string{}
		for _, p := range products {
			if p.ID != 0 {
				depopOwners[p.ID] = p.ItemID
			}
		}
	}
	rebuildDepopOwners()

	for _, in := range incoming {
		itemID := strings.TrimSpace(in.ItemID)
		if itemID == "" {
			return nil, nil, fmt.Errorf("import row missing item_id")
		}
		if in.ID != 0 {
			if owner, ok := depopOwners[in.ID]; ok && owner != itemID {
				return nil, nil, fmt.Errorf("import item_id %s: depop id %d already owned by %s", itemID, in.ID, owner)
			}
		}

		if idx, ok := existing[itemID]; ok {
			products[idx] = mergeCatalogCSVRow(products[idx], in)
			res.Updated++
			rebuildDepopOwners()
			continue
		}
		p := in
		migrateProduct(&p)
		if p.ItemID != itemID {
			// migrateProduct must never replace a provided item_id.
			p.ItemID = itemID
		}
		if p.Status == "" {
			p.Status = StatusActive
		}
		if p.ID == 0 {
			res.Skipped++
			return nil, nil, fmt.Errorf("import item_id %s: depop id required for new rows", itemID)
		}
		products = append(products, p)
		existing[itemID] = len(products) - 1
		res.Inserted++
		rebuildDepopOwners()
	}

	cat := &Catalog{
		SyncedAt:     syncedAt,
		ProductCount: countActive(products),
		Products:     products,
	}
	if err := s.write(cat); err != nil {
		return nil, nil, err
	}
	return cat, res, nil
}

func mergeCatalogCSVRow(old, in Product) Product {
	// Identity spine — never change item_id.
	if in.ID != 0 {
		old.ID = in.ID
	}
	if in.Slug != "" {
		old.Slug = in.Slug
	}
	old.Description = in.Description
	old.PendingDescription = in.PendingDescription
	if !in.CreatedAt.IsZero() {
		old.CreatedAt = in.CreatedAt.UTC()
	}
	// first_listed_at: keep existing; fill only if local is zero.
	if old.FirstListedAt.IsZero() && !in.FirstListedAt.IsZero() {
		old.FirstListedAt = in.FirstListedAt.UTC()
	}
	if in.SoldAt != nil {
		t := in.SoldAt.UTC()
		old.SoldAt = &t
	}
	if st := normalizeStatus(in.Status); st != "" {
		old.Status = st
	}
	old.ListedFor = in.ListedFor
	old.Location = in.Location
	old.Gross = in.Gross
	old.BooksTitle = in.BooksTitle
	old.BooksReviewOK = in.BooksReviewOK
	old.RefreshCount = in.RefreshCount
	if in.CoverURL != "" {
		old.CoverURL = in.CoverURL
	}
	if len(in.PhotoURLs) > 0 {
		old.PhotoURLs = append([]string(nil), in.PhotoURLs...)
	}
	old.PendingRefreshSlug = in.PendingRefreshSlug
	old.PendingPrice = in.PendingPrice
	if len(in.DepopIDHistory) > 0 {
		old.DepopIDHistory = append([]int64(nil), in.DepopIDHistory...)
	}
	old.RelistPhase = in.RelistPhase
	old.RelistOldDepopID = in.RelistOldDepopID
	old.RelistOldSlug = in.RelistOldSlug
	if in.Price.PriceAmount != "" || in.Price.CurrencyName != "" {
		old.Price = in.Price
		if old.Price.CurrencyName == "" {
			old.Price.CurrencyName = "USD"
		}
	}
	return old
}

func formatCSVTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatCSVTimePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatOptionalInt64(n int64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

func parseCSVTimeRequired(s string, row int, field string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("catalog csv row %d: %s required", row, field)
	}
	t, err := parseCreatedAt(s)
	if err != nil {
		return time.Time{}, fmt.Errorf("catalog csv row %d: %s: %w", row, field, err)
	}
	return t.UTC(), nil
}

func joinPipe(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return strings.Join(ss, "|")
}

func splitPipe(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "|")
	return uniqueNonEmpty(parts)
}

func joinInt64Pipe(ns []int64) string {
	if len(ns) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ns))
	for _, n := range ns {
		parts = append(parts, strconv.FormatInt(n, 10))
	}
	return strings.Join(parts, "|")
}

func parseInt64Pipe(s string, row int) ([]int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, "|")
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("catalog csv row %d: depop_id_history: %w", row, err)
		}
		out = append(out, n)
	}
	return out, nil
}
