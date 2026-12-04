package store

import (
	"fmt"
	"strings"
	"time"
)

// Relist phases (local only). Confirm before every create/delete step.
const (
	RelistPhaseIdle            = ""
	RelistPhasePlanned         = "planned"
	RelistPhaseCreated         = "created"
	RelistPhaseDeleteConfirmed = "delete_confirmed"
	RelistPhaseRetargeted      = "retargeted"
)

// CreatePayload is a fixture-shaped clone of what assisted create needs.
// Built from the Refresh pack — never sent to Depop from Cloud tests.
type CreatePayload struct {
	SchemaVersion   int      `json:"schema_version"`
	Source          string   `json:"source"`
	ItemID          string   `json:"item_id"`
	OldDepopID      int64    `json:"old_depop_id"`
	OldSlug         string   `json:"old_slug"`
	Description     string   `json:"description"`
	PriceAmount     string   `json:"price_amount"`
	CurrencyName    string   `json:"currency_name"`
	PhotoURLs       []string `json:"photo_urls"`
	PhotoCount      int      `json:"photo_count"`
	PhotosCoverOnly bool     `json:"photos_cover_only"`
	CreateURL       string   `json:"create_url"`
	OldListingURL   string   `json:"old_listing_url"`
	ConfirmRequired bool     `json:"confirm_required"`
	Gaps            []string `json:"gaps,omitempty"`
	Note            string   `json:"note"`
}

// BuildCreatePayload maps a product (+ chosen price) into an assist payload.
func BuildCreatePayload(p Product, priceAmount string) CreatePayload {
	photos, coverOnly := PhotosForPack(p)
	price := strings.TrimSpace(priceAmount)
	if price == "" {
		price = strings.TrimSpace(p.PendingPrice)
	}
	if price == "" {
		price = p.Price.PriceAmount
	}
	currency := p.Price.CurrencyName
	if currency == "" {
		currency = "USD"
	}
	gaps := []string{}
	if coverOnly {
		gaps = append(gaps, "photos may be cover-only — confirm full set before posting")
	}
	gaps = append(gaps,
		"brand / size / condition / shipping not in Sync pack yet — fill on Depop if needed",
	)
	return CreatePayload{
		SchemaVersion:   1,
		Source:          "relist-pack",
		ItemID:          p.ItemID,
		OldDepopID:      p.ID,
		OldSlug:         p.Slug,
		Description:     p.PostDescription(),
		PriceAmount:     FormatCentsMust(price),
		CurrencyName:    currency,
		PhotoURLs:       photos,
		PhotoCount:      len(photos),
		PhotosCoverOnly: coverOnly,
		CreateURL:       CreateListingURL,
		OldListingURL:   p.ListingURL(),
		ConfirmRequired: true,
		Gaps:            gaps,
		Note:            "Human must confirm and click Post on Depop. Helper never silent-submits.",
	}
}

// NormalizeRelistPhase returns a known phase or empty for unknown/idle.
func NormalizeRelistPhase(s string) string {
	switch strings.TrimSpace(s) {
	case RelistPhasePlanned, RelistPhaseCreated, RelistPhaseDeleteConfirmed, RelistPhaseRetargeted:
		return strings.TrimSpace(s)
	default:
		return RelistPhaseIdle
	}
}

// AdvanceRelistPhase validates a human-gated transition.
// listingRaw is required when advancing to created (new listing URL/slug).
func AdvanceRelistPhase(p *Product, toPhase, priceAmount, listingRaw string, now time.Time) error {
	if p == nil {
		return fmt.Errorf("product required")
	}
	to := NormalizeRelistPhase(toPhase)
	if to == RelistPhaseIdle {
		return fmt.Errorf("unknown relist phase %q", toPhase)
	}
	from := NormalizeRelistPhase(p.RelistPhase)

	switch to {
	case RelistPhasePlanned:
		if status := normalizeStatus(p.Status); status != "" && status != StatusActive {
			return fmt.Errorf("relist only for active listings")
		}
		if from != RelistPhaseIdle && from != RelistPhaseRetargeted && from != RelistPhasePlanned {
			return fmt.Errorf("cannot plan relist from phase %q", from)
		}
		priceAmount = strings.TrimSpace(priceAmount)
		if priceAmount != "" {
			if _, err := ParseCents(priceAmount); err != nil {
				return err
			}
			p.PendingPrice = FormatCentsMust(priceAmount)
		} else if p.PendingPrice == "" {
			p.PendingPrice = FormatCentsMust(p.Price.PriceAmount)
		}
		p.RelistPhase = RelistPhasePlanned
		p.RelistOldDepopID = p.ID
		p.RelistOldSlug = p.Slug
		p.RelistPlannedAt = now.UTC()
		p.RelistCreatedAt = time.Time{}
		p.RelistDeleteConfirmedAt = time.Time{}
		// Planning again clears a prior pending new slug.
		p.PendingRefreshSlug = ""
		return nil

	case RelistPhaseCreated:
		if from != RelistPhasePlanned && from != RelistPhaseCreated {
			return fmt.Errorf("confirm create only after planned (have %q)", from)
		}
		ref, err := ParseListingRef(listingRaw)
		if err != nil {
			return err
		}
		if ref.Slug == "" {
			return fmt.Errorf("paste the new listing URL (needs the slug)")
		}
		if NormalizeSlug(ref.Slug) == NormalizeSlug(p.Slug) || NormalizeSlug(ref.Slug) == NormalizeSlug(p.RelistOldSlug) {
			return fmt.Errorf("new listing slug must differ from the old listing")
		}
		priceAmount = strings.TrimSpace(priceAmount)
		if priceAmount != "" {
			if _, err := ParseCents(priceAmount); err != nil {
				return err
			}
			p.PendingPrice = FormatCentsMust(priceAmount)
		}
		p.PendingRefreshSlug = ref.Slug
		p.RelistPhase = RelistPhaseCreated
		p.RelistCreatedAt = now.UTC()
		if p.RelistOldDepopID == 0 {
			p.RelistOldDepopID = p.ID
		}
		if p.RelistOldSlug == "" {
			p.RelistOldSlug = p.Slug
		}
		return nil

	case RelistPhaseDeleteConfirmed:
		if from != RelistPhaseCreated && from != RelistPhaseDeleteConfirmed {
			return fmt.Errorf("confirm delete only after created (have %q)", from)
		}
		if strings.TrimSpace(p.PendingRefreshSlug) == "" {
			return fmt.Errorf("save new listing URL before confirming delete")
		}
		p.RelistPhase = RelistPhaseDeleteConfirmed
		p.RelistDeleteConfirmedAt = now.UTC()
		return nil

	case RelistPhaseRetargeted:
		// Retarget is applied by Sync merge; allow explicit mark for tests/UI.
		if from != RelistPhaseDeleteConfirmed && from != RelistPhaseCreated && from != RelistPhaseRetargeted {
			return fmt.Errorf("retarget only after created/delete_confirmed (have %q)", from)
		}
		p.RelistPhase = RelistPhaseRetargeted
		return nil
	}
	return fmt.Errorf("unsupported relist phase %q", to)
}

// SetRelistPhase advances the local relist state machine for item_id.
func (s *CatalogStore) SetRelistPhase(itemID, toPhase, priceAmount, listingRaw string, now time.Time) (*Product, error) {
	itemID = strings.TrimSpace(itemID)
	if itemID == "" {
		return nil, fmt.Errorf("item_id required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	cat, err := s.Load()
	if err != nil {
		return nil, err
	}
	idx := -1
	for i := range cat.Products {
		if cat.Products[i].ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("item_id not found")
	}
	p := &cat.Products[idx]
	if err := AdvanceRelistPhase(p, toPhase, priceAmount, listingRaw, now); err != nil {
		return nil, err
	}
	if err := s.write(cat); err != nil {
		return nil, err
	}
	out := *p
	return &out, nil
}

// ClearRelistPhaseAfterRetarget resets ephemeral relist fields after Sync retarget.
func ClearRelistPhaseAfterRetarget(p *Product) {
	if p == nil {
		return
	}
	p.RelistPhase = RelistPhaseRetargeted
	// Keep old id in history; clear working pointers for the next cycle after a beat.
	// Callers may leave RelistPhase=retargeted until the next plan clears it.
	p.RelistOldDepopID = 0
	p.RelistOldSlug = ""
	p.RelistPlannedAt = time.Time{}
	p.RelistCreatedAt = time.Time{}
	p.RelistDeleteConfirmedAt = time.Time{}
}
