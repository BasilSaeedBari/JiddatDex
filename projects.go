package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
)

//go:embed data/projects.json
var projectsFS embed.FS

const (
	annualInflationRate = 0.10  // 10% compound inflation per year from listing surveyed_date
	priceSafetyMargin   = 0.025 // 2.5% safety margin for market fluctuation
)

type PrintSettings struct {
	Perimeters      string   `json:"perimeters"`
	TopBottomLayers string   `json:"top_bottom_layers"`
	LayerHeight     string   `json:"layer_height"`
	Infill          string   `json:"infill"`
	Supports        string   `json:"supports"`
	FilamentKG      float64  `json:"filament_kg"`
	MultiPrintParts []string `json:"multi_print_parts"`
	Note            string   `json:"note"`
}

type ProjectBOMItemDef struct {
	Name      string  `json:"name"`
	BOMSpec   string  `json:"bom_spec"`
	Qty       float64 `json:"qty"`
	Unit      string  `json:"unit"`
	PartSlug  string  `json:"part_slug"`
	MatchType string  `json:"match_type"` // "exact", "substitute", "missing"
	Note      string  `json:"note"`
}

type ProjectSectionDef struct {
	Name  string              `json:"name"`
	Note  string              `json:"note"`
	Items []ProjectBOMItemDef `json:"items"`
}

type ProjectPhoto struct {
	URL     string `json:"url"`
	Caption string `json:"caption,omitempty"`
	Credit  string `json:"credit,omitempty"`
	LinkURL string `json:"link_url,omitempty"`
}

type ProjectDef struct {
	Slug          string              `json:"slug"`
	Name          string              `json:"name"`
	Author        string              `json:"author"`
	PresentedBy   string              `json:"presented_by"`
	DisplayTitle  string              `json:"display_title"`
	Difficulty    int                 `json:"difficulty"` // 1=Beginner .. 5=Expert
	BuildVolume   string              `json:"build_volume"`
	SourceURL     string              `json:"source_url,omitempty"`
	SourceLabel   string              `json:"source_label,omitempty"`
	MakesURL      string              `json:"makes_url,omitempty"`
	Photos        []ProjectPhoto      `json:"photos,omitempty"`
	Description   string              `json:"description"`
	PrintSettings *PrintSettings      `json:"print_settings,omitempty"`
	Sections      []ProjectSectionDef `json:"sections"`
}

type ProjectSummary struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	DisplayTitle    string `json:"display_title"`
	Difficulty      int    `json:"difficulty"`
	DifficultyLabel string `json:"difficulty_label"`
	BuildVolume     string `json:"build_volume"`
	Description  string `json:"description"`
	TotalLines   int    `json:"total_lines"`
	MatchedLines int    `json:"matched_lines"`
	MissingLines int    `json:"missing_lines"`
}

type ComputedBOMItem struct {
	Name           string  `json:"name"`
	BOMSpec        string  `json:"bom_spec"`
	Qty            float64 `json:"qty"`
	Unit           string  `json:"unit"`
	PartSlug       string  `json:"part_slug,omitempty"`
	PartNumber     string  `json:"part_number,omitempty"`
	PartTitle      string  `json:"part_title,omitempty"`
	MatchType      string  `json:"match_type"` // "exact", "substitute", "missing"
	Status         string  `json:"status"`     // "priced", "ask_price", "out_of_stock", "missing"
	Note           string  `json:"note,omitempty"`
	IconKey        string  `json:"-"`
	GroupSlug      string  `json:"-"`
	VendorID       string  `json:"vendor_id,omitempty"`
	VendorName     string  `json:"vendor_name,omitempty"`
	MarketArea     string  `json:"market_area,omitempty"`
	IsPhysical     bool    `json:"is_physical"`
	FallbackSeller bool    `json:"fallback_seller,omitempty"`
	Verified       bool    `json:"verified"`
	SurveyedDate   string  `json:"surveyed_date,omitempty"`
	AgeYears       float64 `json:"age_years,omitempty"`
	InflationPct   float64 `json:"inflation_pct,omitempty"`
	UnitBasePKR    *int    `json:"unit_base_pkr,omitempty"`
	UnitAdjPKR     *int    `json:"unit_adj_pkr,omitempty"`
	LineBasePKR    *int    `json:"line_base_pkr,omitempty"`
	LineAdjPKR     *int    `json:"line_adj_pkr,omitempty"`
	OfferCount     int     `json:"offer_count"`
}

type ComputedBOMSection struct {
	Name         string            `json:"name"`
	Note         string            `json:"note,omitempty"`
	BaseTotalPKR int               `json:"base_total_pkr"`
	AdjTotalPKR  int               `json:"adj_total_pkr"`
	Items        []ComputedBOMItem `json:"items"`
}

type VendorStopItem struct {
	Name        string  `json:"name"`
	PartSlug    string  `json:"part_slug"`
	Qty         float64 `json:"qty"`
	Unit        string  `json:"unit"`
	Status      string  `json:"status"`
	LineBasePKR *int    `json:"line_base_pkr,omitempty"`
	LineAdjPKR  *int    `json:"line_adj_pkr,omitempty"`
}

type VendorStop struct {
	VendorID     string           `json:"vendor_id"`
	VendorName   string           `json:"vendor_name"`
	MarketArea   string           `json:"market_area"`
	Address      string           `json:"address,omitempty"`
	City         string           `json:"city,omitempty"`
	IsPhysical   bool             `json:"is_physical"`
	Verified     bool             `json:"verified"`
	WhatsApp     string           `json:"whatsapp,omitempty"`
	WhatsAppHref string           `json:"whatsapp_href,omitempty"`
	MapsURL      string           `json:"maps_url,omitempty"`
	WebsiteURL   string           `json:"website_url,omitempty"`
	BaseTotalPKR int              `json:"base_total_pkr"`
	AdjTotalPKR  int              `json:"adj_total_pkr"`
	ItemCount    int              `json:"item_count"`
	Items        []VendorStopItem `json:"items"`
}

type ComputedProjectBOM struct {
	Slug              string               `json:"slug"`
	Name              string               `json:"name"`
	Author            string               `json:"author"`
	PresentedBy       string               `json:"presented_by"`
	DisplayTitle      string               `json:"display_title"`
	Difficulty        int                  `json:"difficulty"`
	DifficultyLabel   string               `json:"difficulty_label"`
	BuildVolume       string               `json:"build_volume"`
	SourceURL         string               `json:"source_url,omitempty"`
	SourceLabel       string               `json:"source_label,omitempty"`
	MakesURL          string               `json:"makes_url,omitempty"`
	Photos            []ProjectPhoto       `json:"photos,omitempty"`
	Description       string               `json:"description"`
	PrintSettings     *PrintSettings       `json:"print_settings,omitempty"`
	SellerFilter      string               `json:"seller_filter"`
	AsOfDate          string               `json:"as_of_date"`
	InflationRatePct  float64              `json:"inflation_rate_pct"`
	SafetyMarginPct   float64              `json:"safety_margin_pct"`
	TotalLines        int                  `json:"total_lines"`
	PricedLines       int                  `json:"priced_lines"`
	SubstituteLines   int                  `json:"substitute_lines"`
	AskPriceLines     int                  `json:"ask_price_lines"`
	OutOfStockLines   int                  `json:"out_of_stock_lines"`
	MissingLines      int                  `json:"missing_lines"`
	BaseTotalPKR      int                  `json:"base_total_pkr"`
	InflationDeltaPKR int                  `json:"inflation_delta_pkr"`
	MarginDeltaPKR    int                  `json:"margin_delta_pkr"`
	GrandTotalPKR     int                  `json:"grand_total_pkr"`
	Sections          []ComputedBOMSection `json:"sections"`
	VendorStops       []VendorStop         `json:"vendor_stops"`
	MissingItems      []ComputedBOMItem    `json:"missing_items"`
	AskPriceItems     []ComputedBOMItem    `json:"ask_price_items"`
}

func loadProjects() ([]ProjectDef, error) {
	raw, err := projectsFS.ReadFile("data/projects.json")
	if err != nil {
		return nil, fmt.Errorf("read data/projects.json: %w", err)
	}
	var file struct {
		Projects []ProjectDef `json:"projects"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("parse data/projects.json: %w", err)
	}
	return file.Projects, nil
}

func ListProjectSummaries() ([]ProjectSummary, error) {
	defs, err := loadProjects()
	if err != nil {
		return nil, err
	}
	out := make([]ProjectSummary, 0, len(defs))
	for _, p := range defs {
		total, matched, missing := 0, 0, 0
		for _, sec := range p.Sections {
			for _, it := range sec.Items {
				total++
				if it.PartSlug == "" || it.MatchType == "missing" {
					missing++
				} else {
					matched++
				}
			}
		}
		out = append(out, ProjectSummary{
			Slug:            p.Slug,
			Name:            p.Name,
			DisplayTitle:    p.DisplayTitle,
			Difficulty:      clampDifficulty(p.Difficulty),
			DifficultyLabel: difficultyLabel(p.Difficulty),
			BuildVolume:     p.BuildVolume,
			Description:     p.Description,
			TotalLines:      total,
			MatchedLines:    matched,
			MissingLines:    missing,
		})
	}
	return out, nil
}

func clampDifficulty(level int) int {
	if level < 1 {
		return 1
	}
	if level > 5 {
		return 5
	}
	return level
}

func difficultyLabel(level int) string {
	switch clampDifficulty(level) {
	case 1:
		return "Beginner"
	case 2:
		return "Easy"
	case 3:
		return "Intermediate"
	case 4:
		return "Hard"
	default:
		return "Expert"
	}
}

// adjustPrice applies compound annual inflation from surveyedDate to asOf, then the safety margin.
func adjustPrice(base float64, surveyedDate string, asOf time.Time) (inflated float64, adjusted float64, ageYears float64, inflationPct float64) {
	if surveyedDate != "" {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(surveyedDate)); err == nil {
			years := asOf.Sub(t).Hours() / (24.0 * 365.25)
			if years > 0 {
				ageYears = years
			}
		}
	}
	infFactor := math.Pow(1.0+annualInflationRate, ageYears)
	inflationPct = (infFactor - 1.0) * 100.0
	inflated = base * infFactor
	adjusted = inflated * (1.0 + priceSafetyMargin)
	return inflated, adjusted, ageYears, inflationPct
}

// pickBestOffer chooses the best offer for a BOM line, respecting sellerFilter ("", "all", "physical", "online").
// Preference order: matching seller filter > in stock > priced > lowest PKR > verified > physical Karachi.
func pickBestOffer(offers []Offer, sellerFilter string) (Offer, bool, bool) {
	if len(offers) == 0 {
		return Offer{}, false, false
	}
	matchesFilter := func(o Offer) bool {
		switch sellerFilter {
		case "physical":
			return o.IsPhysical
		case "online":
			return !o.IsPhysical
		default:
			return true
		}
	}

	var pool []Offer
	fallback := false
	for _, o := range offers {
		if matchesFilter(o) {
			pool = append(pool, o)
		}
	}
	if len(pool) == 0 {
		pool = offers
		fallback = sellerFilter == "physical" || sellerFilter == "online"
	}

	best := pool[0]
	better := func(a, b Offer) bool {
		if a.InStock != b.InStock {
			return a.InStock
		}
		aPriced := a.PricePKR != nil
		bPriced := b.PricePKR != nil
		if aPriced != bPriced {
			return aPriced
		}
		if aPriced && bPriced && *a.PricePKR != *b.PricePKR {
			return *a.PricePKR < *b.PricePKR
		}
		if a.Verified != b.Verified {
			return a.Verified
		}
		if a.IsPhysical != b.IsPhysical {
			return a.IsPhysical
		}
		return a.VendorName < b.VendorName
	}
	for _, cand := range pool[1:] {
		if better(cand, best) {
			best = cand
		}
	}
	return best, true, fallback
}

func formatQty(q float64) string {
	if math.Abs(q-math.Round(q)) < 0.001 {
		return fmt.Sprintf("%.0f", math.Round(q))
	}
	return fmt.Sprintf("%.2g", q)
}

func whatsappStopHref(raw, projectName string, items []VendorStopItem) string {
	digits := whatsappDigits(raw)
	if digits == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Assalam-o-Alaikum, I'm building the %s and checking availability/prices from JiddatDex for:\n", projectName)
	for _, it := range items {
		fmt.Fprintf(&b, "- %s x%s %s\n", it.Name, formatQty(it.Qty), it.Unit)
	}
	return "https://wa.me/" + digits + "?text=" + url.QueryEscape(strings.TrimSpace(b.String()))
}

func (s *Store) BuildProjectBOM(slug, sellerFilter string, asOf time.Time) (*ComputedProjectBOM, error) {
	defs, err := loadProjects()
	if err != nil {
		return nil, err
	}
	var def *ProjectDef
	for i := range defs {
		if defs[i].Slug == slug {
			def = &defs[i]
			break
		}
	}
	if def == nil {
		return nil, fmt.Errorf("project not found: %s", slug)
	}

	switch sellerFilter {
	case "physical", "online":
	default:
		sellerFilter = "all"
	}

	out := &ComputedProjectBOM{
		Slug:             def.Slug,
		Name:             def.Name,
		Author:           def.Author,
		PresentedBy:      def.PresentedBy,
		DisplayTitle:     def.DisplayTitle,
		Difficulty:       clampDifficulty(def.Difficulty),
		DifficultyLabel:  difficultyLabel(def.Difficulty),
		BuildVolume:      def.BuildVolume,
		SourceURL:        def.SourceURL,
		SourceLabel:      def.SourceLabel,
		MakesURL:         def.MakesURL,
		Photos:           def.Photos,
		Description:      def.Description,
		PrintSettings:    def.PrintSettings,
		SellerFilter:     sellerFilter,
		AsOfDate:         asOf.Format("2006-01-02"),
		InflationRatePct: annualInflationRate * 100.0,
		SafetyMarginPct:  priceSafetyMargin * 100.0,
	}

	var totalBaseF, totalInflatedF, totalAdjF float64
	vendorMap := map[string]*VendorStop{}
	vendorBaseF := map[string]float64{}
	vendorAdjF := map[string]float64{}

	for _, secDef := range def.Sections {
		sec := ComputedBOMSection{
			Name: secDef.Name,
			Note: secDef.Note,
		}
		var secBaseF, secAdjF float64

		for _, itemDef := range secDef.Items {
			out.TotalLines++
			ci := ComputedBOMItem{
				Name:      itemDef.Name,
				BOMSpec:   itemDef.BOMSpec,
				Qty:       itemDef.Qty,
				Unit:      itemDef.Unit,
				PartSlug:  itemDef.PartSlug,
				MatchType: itemDef.MatchType,
				Note:      itemDef.Note,
			}
			if ci.MatchType == "substitute" {
				out.SubstituteLines++
			}

			if itemDef.PartSlug == "" || itemDef.MatchType == "missing" {
				ci.Status = "missing"
				out.MissingLines++
				out.MissingItems = append(out.MissingItems, ci)
				sec.Items = append(sec.Items, ci)
				continue
			}

			part, err := s.GetPart(itemDef.PartSlug)
			if err != nil {
				ci.Status = "missing"
				ci.PartSlug = ""
				out.MissingLines++
				out.MissingItems = append(out.MissingItems, ci)
				sec.Items = append(sec.Items, ci)
				continue
			}

			ci.PartNumber = part.PartNumber
			ci.PartTitle = part.Title
			ci.IconKey = part.IconKey
			ci.GroupSlug = part.GroupSlug
			ci.OfferCount = part.OfferCount

			best, ok, fallback := pickBestOffer(part.Offers, sellerFilter)
			if !ok {
				ci.Status = "missing"
				out.MissingLines++
				out.MissingItems = append(out.MissingItems, ci)
				sec.Items = append(sec.Items, ci)
				continue
			}

			ci.VendorID = best.VendorID
			ci.VendorName = best.VendorName
			ci.MarketArea = best.MarketArea
			if !best.IsPhysical {
				ci.MarketArea = "Online PK"
			}
			ci.IsPhysical = best.IsPhysical
			ci.FallbackSeller = fallback
			ci.Verified = best.Verified
			ci.SurveyedDate = best.SurveyedDate

			var lineBasePtr, lineAdjPtr *int
			if !best.InStock {
				ci.Status = "out_of_stock"
				out.OutOfStockLines++
			} else if best.PricePKR == nil {
				ci.Status = "ask_price"
				out.AskPriceLines++
			} else {
				ci.Status = "priced"
				out.PricedLines++
				baseUnit := float64(*best.PricePKR)
				_, adjUnit, ageYrs, infPct := adjustPrice(baseUnit, best.SurveyedDate, asOf)
				lineBase := baseUnit * itemDef.Qty
				lineInf, lineAdj, _, _ := adjustPrice(lineBase, best.SurveyedDate, asOf)

				uBase := *best.PricePKR
				uAdj := int(math.Round(adjUnit))
				lBase := int(math.Round(lineBase))
				lAdj := int(math.Round(lineAdj))

				ci.AgeYears = ageYrs
				ci.InflationPct = infPct
				ci.UnitBasePKR = &uBase
				ci.UnitAdjPKR = &uAdj
				ci.LineBasePKR = &lBase
				ci.LineAdjPKR = &lAdj
				lineBasePtr = &lBase
				lineAdjPtr = &lAdj

				secBaseF += lineBase
				secAdjF += lineAdj
				totalBaseF += lineBase
				totalInflatedF += lineInf
				totalAdjF += lineAdj
			}

			if ci.Status == "ask_price" || ci.Status == "out_of_stock" {
				out.AskPriceItems = append(out.AskPriceItems, ci)
			}

			stop, exists := vendorMap[best.VendorID]
			if !exists {
				stop = &VendorStop{
					VendorID:   best.VendorID,
					VendorName: best.VendorName,
					MarketArea: ci.MarketArea,
					Address:    best.Address,
					City:       best.City,
					IsPhysical: best.IsPhysical,
					Verified:   best.Verified,
					WhatsApp:   best.WhatsApp,
					MapsURL:    best.MapsURL,
					WebsiteURL: best.WebsiteURL,
				}
				vendorMap[best.VendorID] = stop
			}
			stop.Items = append(stop.Items, VendorStopItem{
				Name:        ci.Name,
				PartSlug:    ci.PartSlug,
				Qty:         ci.Qty,
				Unit:        ci.Unit,
				Status:      ci.Status,
				LineBasePKR: lineBasePtr,
				LineAdjPKR:  lineAdjPtr,
			})
			stop.ItemCount = len(stop.Items)
			if lineBasePtr != nil {
				vendorBaseF[best.VendorID] += float64(*lineBasePtr)
				vendorAdjF[best.VendorID] += float64(*lineAdjPtr)
			}

			sec.Items = append(sec.Items, ci)
		}

		sec.BaseTotalPKR = int(math.Round(secBaseF))
		sec.AdjTotalPKR = int(math.Round(secAdjF))
		out.Sections = append(out.Sections, sec)
	}

	out.BaseTotalPKR = int(math.Round(totalBaseF))
	out.InflationDeltaPKR = int(math.Round(totalInflatedF - totalBaseF))
	out.MarginDeltaPKR = int(math.Round(totalAdjF - totalInflatedF))
	out.GrandTotalPKR = int(math.Round(totalAdjF))

	stops := make([]VendorStop, 0, len(vendorMap))
	for id, st := range vendorMap {
		st.BaseTotalPKR = int(math.Round(vendorBaseF[id]))
		st.AdjTotalPKR = int(math.Round(vendorAdjF[id]))
		st.WhatsAppHref = whatsappStopHref(st.WhatsApp, def.Name, st.Items)
		stops = append(stops, *st)
	}
	sort.Slice(stops, func(i, j int) bool {
		if stops[i].IsPhysical != stops[j].IsPhysical {
			return stops[i].IsPhysical
		}
		if stops[i].ItemCount != stops[j].ItemCount {
			return stops[i].ItemCount > stops[j].ItemCount
		}
		return stops[i].AdjTotalPKR > stops[j].AdjTotalPKR
	})
	out.VendorStops = stops

	return out, nil
}
