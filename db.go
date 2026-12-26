package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed data/stores.json data/listings.json
var seedFS embed.FS

type Category struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type Vendor struct {
	ID           string `json:"store_id"`
	Name         string `json:"store_name"`
	WebsiteURL   string `json:"website_url"`
	City         string `json:"city"`
	MarketArea   string `json:"market_area"`
	Address      string `json:"address"`
	StoreType    string `json:"store_type"`
	IsPhysical   bool   `json:"is_physical"`
	Verified     bool   `json:"verified"`
	AddedBy      string `json:"added_by"`
	WhatsApp     string `json:"whatsapp"`
	WhatsAppHref string `json:"whatsapp_href,omitempty"`
	ContactName  string `json:"contact_name"`
	MapsURL      string `json:"maps_url"`
	MapsEmbedURL string `json:"maps_embed_url,omitempty"`
	Specialty    string `json:"specialty"`
	StudentNotes string `json:"student_notes"`
	ReviewText   string `json:"review_text,omitempty"`
	ReviewImage  string `json:"review_image,omitempty"`
	PartCount    int    `json:"part_count"`
}

type MarketTab struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type PartSummary struct {
	Slug            string `json:"slug"`
	PartNumber      string `json:"part_number"`
	Title           string `json:"product_title"`
	LocalMarketName string `json:"local_market_name"`
	GroupSlug       string `json:"group_slug"`
	GroupLabel      string `json:"group_label"`
	CategoryLabel   string `json:"category_label"`
	ItemType        string `json:"item_type"`
	MountingType    string `json:"mounting_type"`
	Package         string `json:"package"`
	SpecsSummary    string `json:"specs_summary"`
	MinPricePKR     *int   `json:"min_price_pkr"`
	MaxPricePKR     *int   `json:"max_price_pkr"`
	OfferCount      int    `json:"offer_count"`
	HasPhysical     bool   `json:"has_physical"`
	HasOnline       bool   `json:"has_online"`
	MarketBadge     string `json:"market_badge"`
	AllOutOfStock   bool   `json:"-"`
	IconKey         string `json:"-"`
	PhotoURL        string `json:"-"`
	DrawingURL      string `json:"-"`
}

type Offer struct {
	ID           string `json:"id"`
	VendorID     string `json:"vendor_id"`
	VendorName   string `json:"vendor_name"`
	MarketArea   string `json:"market_area"`
	Address      string `json:"address"`
	City         string `json:"city"`
	IsPhysical   bool   `json:"is_physical"`
	Verified     bool   `json:"verified"`
	ContactName  string `json:"contact_name"`
	PricePKR     *int   `json:"price_pkr"`
	PriceType    string `json:"price_type"`
	Condition    string `json:"condition"`
	InStock      bool   `json:"in_stock"`
	ProductURL   string `json:"product_url"`
	WebsiteURL   string `json:"website_url"`
	MapsURL      string `json:"maps_url"`
	MapsEmbedURL string `json:"maps_embed_url,omitempty"`
	WhatsApp     string `json:"whatsapp"`
	WhatsAppHref string `json:"whatsapp_href,omitempty"`
	Notes        string `json:"notes"`
	StudentNotes string `json:"student_notes"`
	AddedBy      string `json:"added_by"`
	SurveyedDate string `json:"surveyed_date"`
}

type PartDetail struct {
	PartSummary
	Offers []Offer `json:"offers"`
}

type Submission struct {
	ID              int64  `json:"id"`
	PartName        string `json:"part_name"`
	LocalMarketName string `json:"local_market_name"`
	GroupSlug       string `json:"group_slug"`
	VendorName      string `json:"vendor_name"`
	MarketArea      string `json:"market_area"`
	IsPhysical      bool   `json:"is_physical"`
	PricePKR        *int   `json:"price_pkr"`
	WhatsApp        string `json:"whatsapp"`
	MapsURL         string `json:"maps_url"`
	WebsiteURL      string `json:"website_url"`
	StudentNotes    string `json:"student_notes"`
	AddedBy         string `json:"added_by"`
	Status          string `json:"status"`
	CreatedAt       string `json:"created_at"`
}

var categoryOrder = []Category{
	{Slug: "electronics", Label: "Electronics & ICs"},
	{Slug: "motors", Label: "Motors & Motion"},
	{Slug: "bearings_hardware", Label: "Bearings & Hardware"},
	{Slug: "extrusions_frame", Label: "Extrusions & Frame"},
	{Slug: "wiring_power", Label: "Wiring & Power"},
	{Slug: "printing_toolhead", Label: "3D Printing & Toolhead"},
	{Slug: "pcb_tools", Label: "PCB, Soldering & Tools"},
	{Slug: "fabrication", Label: "Fabrication Services"},
}

var marketTabOrder = []MarketTab{
	{Slug: "saddar", Label: "Saddar"},
	{Slug: "regal", Label: "Regal"},
	{Slug: "gul-plaza", Label: "Gul Plaza"},
	{Slug: "shershah", Label: "Shershah"},
	{Slug: "korangi", Label: "Korangi"},
	{Slug: "other", Label: "Other"},
}

// Explicit mapping from exact vendors.market_area strings to one or more market tabs.
// Shops spanning two markets (e.g. "Regal / Saddar") appear under both tabs.
// Online sellers are filtered via the seller switch, not market tabs.
var marketAreaToTabs = map[string][]string{
	"Cooperative Market (Basement), Saddar":      {"saddar"},
	"Cooperative Market, Saddar":                 {"saddar"},
	"Hashoo / Cooperative Market, Saddar":        {"saddar"},
	"Saddar":                                     {"saddar"},
	"Saddar Electronics Market":                  {"saddar"},
	"Sarmad Road (Near Passport Office), Saddar": {"saddar"},
	"Saddar / Plaza":                             {"saddar"},
	"Saddar / Market Quarter":                    {"saddar"},
	"Star City Mall, Saddar":                     {"saddar"},
	"Regal / Saddar":                             {"regal", "saddar"},
	"Regal Chowk, Saddar":                        {"regal", "saddar"},
	"Gul Plaza / Saddar":                         {"gul-plaza", "saddar"},
	"Shershah":                                   {"shershah"},
	"Korangi Industrial Area (Sec. 24)":          {"korangi"},
	"Katchi Gali 3, Market Quarter":              {"other"},
	"Block-15, Gulistan-e-Johar":                 {"other"},
	"Azam Basti, DHA Phase 1":                    {"other"},
	"Denso Hall, North Napier Road":              {"other"},
	"Jail Road":                                  {"other"},
	"Karachi (Direct / Call)":                    {"other"},
}

func marketTabLabel(slug string) string {
	for _, t := range marketTabOrder {
		if t.Slug == slug {
			return t.Label
		}
	}
	return ""
}

func marketTabsForArea(area string, isPhysical bool) []string {
	if !isPhysical {
		return nil
	}
	if tabs, ok := marketAreaToTabs[area]; ok {
		return tabs
	}
	return []string{"other"}
}

func marketTabSQLClause(tabSlug string) (string, []any) {
	if tabSlug == "" {
		return "", nil
	}
	valid := false
	for _, t := range marketTabOrder {
		if t.Slug == tabSlug {
			valid = true
			break
		}
	}
	if !valid {
		return "1 = 0", nil
	}

	var matched []string
	var allMapped []string
	for area, tabs := range marketAreaToTabs {
		allMapped = append(allMapped, area)
		for _, t := range tabs {
			if t == tabSlug {
				matched = append(matched, area)
				break
			}
		}
	}

	if tabSlug == "other" {
		mPH := placeholders(len(matched))
		aPH := placeholders(len(allMapped))
		args := make([]any, 0, len(matched)+len(allMapped))
		for _, m := range matched {
			args = append(args, m)
		}
		for _, a := range allMapped {
			args = append(args, a)
		}
		if len(matched) == 0 {
			return fmt.Sprintf("EXISTS (SELECT 1 FROM listings lm JOIN vendors vm ON vm.id = lm.vendor_id WHERE lm.part_slug = p.slug AND vm.is_physical = 1 AND vm.market_area NOT IN (%s))", aPH), args
		}
		return fmt.Sprintf("EXISTS (SELECT 1 FROM listings lm JOIN vendors vm ON vm.id = lm.vendor_id WHERE lm.part_slug = p.slug AND vm.is_physical = 1 AND (vm.market_area IN (%s) OR vm.market_area NOT IN (%s)))", mPH, aPH), args
	}

	if len(matched) == 0 {
		return "1 = 0", nil
	}
	args := make([]any, 0, len(matched))
	for _, m := range matched {
		args = append(args, m)
	}
	return fmt.Sprintf("EXISTS (SELECT 1 FROM listings lm JOIN vendors vm ON vm.id = lm.vendor_id WHERE lm.part_slug = p.slug AND vm.is_physical = 1 AND vm.market_area IN (%s))", placeholders(len(matched))), args
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)
var nonDigitRe = regexp.MustCompile(`[^0-9]+`)

func slugify(s string) string {
	out := strings.Trim(nonAlnumRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if out == "" {
		return "item"
	}
	return out
}

func normalizeSearch(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	return s
}

func whatsappDigits(raw string) string {
	digits := nonDigitRe.ReplaceAllString(raw, "")
	if digits == "" {
		return ""
	}
	if strings.HasPrefix(digits, "0") && len(digits) == 11 {
		digits = "92" + digits[1:]
	}
	// Valid Pakistani international format: 92 + 10 digits (12 digits total).
	if len(digits) != 12 || !strings.HasPrefix(digits, "92") {
		return ""
	}
	return digits
}

func whatsappHref(raw string) string {
	digits := whatsappDigits(raw)
	if digits == "" {
		return ""
	}
	return "https://wa.me/" + digits
}

func whatsappPartHref(raw, partTitle, partNumber string) string {
	digits := whatsappDigits(raw)
	if digits == "" {
		return ""
	}
	label := strings.TrimSpace(partTitle)
	if partNumber != "" && !strings.Contains(strings.ToLower(label), strings.ToLower(partNumber)) {
		label = strings.TrimSpace(label + " (" + partNumber + ")")
	}
	msg := fmt.Sprintf("Assalam-o-Alaikum, I'm asking from JiddatDex about %s. Is it available, and what is the current price?", label)
	return "https://wa.me/" + digits + "?text=" + url.QueryEscape(msg)
}

type Store struct {
	db *sql.DB
}

func OpenStore(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite single-writer safety
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.syncSeed(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS vendors (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	website_url TEXT NOT NULL DEFAULT '',
	city TEXT NOT NULL DEFAULT '',
	market_area TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	store_type TEXT NOT NULL DEFAULT 'Online',
	is_physical INTEGER NOT NULL DEFAULT 0,
	verified INTEGER NOT NULL DEFAULT 0,
	added_by TEXT NOT NULL DEFAULT 'Basil Saeed Bari - Jiddat3d',
	whatsapp TEXT NOT NULL DEFAULT '',
	contact_name TEXT NOT NULL DEFAULT '',
	maps_url TEXT NOT NULL DEFAULT '',
	specialty TEXT NOT NULL DEFAULT '',
	student_notes TEXT NOT NULL DEFAULT '',
	review_text TEXT NOT NULL DEFAULT '',
	review_image TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS parts (
	slug TEXT PRIMARY KEY,
	part_number TEXT NOT NULL,
	title TEXT NOT NULL,
	local_market_name TEXT NOT NULL DEFAULT '',
	group_slug TEXT NOT NULL DEFAULT 'electronics',
	group_label TEXT NOT NULL DEFAULT 'Electronics & ICs',
	category_slug TEXT NOT NULL DEFAULT '',
	category_label TEXT NOT NULL DEFAULT '',
	item_type TEXT NOT NULL DEFAULT '',
	mounting_type TEXT NOT NULL DEFAULT '',
	package TEXT NOT NULL DEFAULT '',
	specs_summary TEXT NOT NULL DEFAULT '',
	icon_key TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS listings (
	id TEXT PRIMARY KEY,
	part_slug TEXT NOT NULL REFERENCES parts(slug) ON DELETE CASCADE,
	vendor_id TEXT NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
	price_pkr INTEGER,
	price_type TEXT NOT NULL DEFAULT 'Fixed',
	condition TEXT NOT NULL DEFAULT 'New',
	in_stock INTEGER NOT NULL DEFAULT 1,
	product_url TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	added_by TEXT NOT NULL DEFAULT 'Basil Saeed Bari - Jiddat3d',
	surveyed_date TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS submissions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	part_name TEXT NOT NULL,
	local_market_name TEXT NOT NULL DEFAULT '',
	group_slug TEXT NOT NULL DEFAULT 'electronics',
	vendor_name TEXT NOT NULL,
	market_area TEXT NOT NULL DEFAULT '',
	is_physical INTEGER NOT NULL DEFAULT 1,
	price_pkr INTEGER,
	whatsapp TEXT NOT NULL DEFAULT '',
	maps_url TEXT NOT NULL DEFAULT '',
	website_url TEXT NOT NULL DEFAULT '',
	student_notes TEXT NOT NULL DEFAULT '',
	added_by TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS logo_cache (
	vendor_id TEXT PRIMARY KEY,
	content_type TEXT NOT NULL DEFAULT '',
	data BLOB,
	source_url TEXT NOT NULL DEFAULT '',
	fetched_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_parts_group ON parts(group_slug);
CREATE INDEX IF NOT EXISTS idx_listings_part ON listings(part_slug);
CREATE INDEX IF NOT EXISTS idx_listings_vendor ON listings(vendor_id);
CREATE INDEX IF NOT EXISTS idx_submissions_status ON submissions(status);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	// Idempotent column upgrades for pre-existing SQLite databases
	for _, stmt := range []string{
		`ALTER TABLE vendors ADD COLUMN address TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE vendors ADD COLUMN verified INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE vendors ADD COLUMN added_by TEXT NOT NULL DEFAULT 'Basil Saeed Bari - Jiddat3d'`,
		`ALTER TABLE listings ADD COLUMN added_by TEXT NOT NULL DEFAULT 'Basil Saeed Bari - Jiddat3d'`,
		`ALTER TABLE submissions ADD COLUMN added_by TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE vendors ADD COLUMN review_text TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE vendors ADD COLUMN review_image TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE parts ADD COLUMN icon_key TEXT NOT NULL DEFAULT ''`,
	} {
		_, _ = s.db.Exec(stmt)
	}
	return nil
}

func (s *Store) syncSeed() error {
	storesBytes, err := seedFS.ReadFile("data/stores.json")
	if err != nil {
		return fmt.Errorf("read seed stores.json: %w", err)
	}
	listingsBytes, err := seedFS.ReadFile("data/listings.json")
	if err != nil {
		return fmt.Errorf("read seed listings.json: %w", err)
	}

	var storesFile struct {
		Stores []struct {
			StoreID      string `json:"store_id"`
			StoreName    string `json:"store_name"`
			WebsiteURL   string `json:"website_url"`
			City         string `json:"city"`
			MarketArea   string `json:"market_area"`
			Address      string `json:"address"`
			StoreType    string `json:"store_type"`
			Verified     bool   `json:"verified"`
			AddedBy      string `json:"added_by"`
			WhatsApp     string `json:"whatsapp"`
			ContactName  string `json:"contact_name"`
			MapsURL      string `json:"maps_url"`
			Specialty    string `json:"specialty"`
			StudentNotes string `json:"student_notes"`
			ReviewText   string `json:"review_text"`
			ReviewImage  string `json:"review_image"`
		} `json:"stores"`
	}
	if err := json.Unmarshal(storesBytes, &storesFile); err != nil {
		return fmt.Errorf("parse stores.json: %w", err)
	}

	var listingsFile struct {
		Listings []struct {
			ID              string `json:"id"`
			PartNumber      string `json:"part_number"`
			ProductTitle    string `json:"product_title"`
			LocalMarketName string `json:"local_market_name"`
			Category        string `json:"category"`
			CategoryLabel   string `json:"category_label"`
			GroupSlug       string `json:"group_slug"`
			GroupLabel      string `json:"group_label"`
			ItemType        string `json:"item_type"`
			MountingType    string `json:"mounting_type"`
			Package         string `json:"package"`
			SpecsSummary    string `json:"specs_summary"`
			Condition       string `json:"condition"`
			PricePKR        *int   `json:"price_pkr"`
			PriceType       string `json:"price_type"`
			InStock         bool   `json:"in_stock"`
			StoreID         string `json:"store_id"`
			ProductURL      string `json:"product_url"`
			Notes           string `json:"notes"`
			AddedBy         string `json:"added_by"`
			SurveyedDate    string `json:"surveyed_date"`
		} `json:"listings"`
	}
	if err := json.Unmarshal(listingsBytes, &listingsFile); err != nil {
		return fmt.Errorf("parse listings.json: %w", err)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	vStmt, err := tx.Prepare(`INSERT OR REPLACE INTO vendors
		(id, name, website_url, city, market_area, address, store_type, is_physical, verified, added_by, whatsapp, contact_name, maps_url, specialty, student_notes, review_text, review_image)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer vStmt.Close()

	for _, v := range storesFile.Stores {
		isPhys := 0
		if strings.Contains(strings.ToLower(v.StoreType), "physical") {
			isPhys = 1
		}
		ver := 0
		if v.Verified {
			ver = 1
		}
		addedBy := v.AddedBy
		if addedBy == "" {
			addedBy = "Basil Saeed Bari - Jiddat3d"
		}
		if _, err := vStmt.Exec(v.StoreID, v.StoreName, v.WebsiteURL, v.City, v.MarketArea, v.Address, v.StoreType, isPhys, ver, addedBy, v.WhatsApp, v.ContactName, v.MapsURL, v.Specialty, v.StudentNotes, v.ReviewText, v.ReviewImage); err != nil {
			return err
		}
	}

	pStmt, err := tx.Prepare(`INSERT OR IGNORE INTO parts
		(slug, part_number, title, local_market_name, group_slug, group_label, category_slug, category_label, item_type, mounting_type, package, specs_summary, icon_key)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer pStmt.Close()

	pIconStmt, err := tx.Prepare(`UPDATE parts SET icon_key = ? WHERE slug = ?`)
	if err != nil {
		return err
	}
	defer pIconStmt.Close()

	lStmt, err := tx.Prepare(`INSERT OR REPLACE INTO listings
		(id, part_slug, vendor_id, price_pkr, price_type, condition, in_stock, product_url, notes, added_by, surveyed_date)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer lStmt.Close()

	for _, l := range listingsFile.Listings {
		slugSource := l.PartNumber
		if l.ItemType != "" && l.ItemType != "Mechanical" && l.ItemType != "Consumable" && l.ItemType != "Electromechanical" && l.ItemType != "Service" {
			slugSource = l.PartNumber + "-" + l.ItemType
		}
		slug := slugify(slugSource)
		gSlug := l.GroupSlug
		if gSlug == "" {
			gSlug = "electronics"
		}
		gLabel := l.GroupLabel
		if gLabel == "" {
			gLabel = groupLabelFor(gSlug)
		}
		iconKey := resolveIconKey(slug, l.Package, l.ProductTitle, l.Category)
		if _, err := pStmt.Exec(slug, l.PartNumber, l.ProductTitle, l.LocalMarketName, gSlug, gLabel, l.Category, l.CategoryLabel, l.ItemType, l.MountingType, l.Package, l.SpecsSummary, iconKey); err != nil {
			return err
		}
		if _, err := pIconStmt.Exec(iconKey, slug); err != nil {
			return err
		}
		inStock := 0
		if l.InStock {
			inStock = 1
		}
		addedBy := l.AddedBy
		if addedBy == "" {
			addedBy = "Basil Saeed Bari - Jiddat3d"
		}
		if _, err := lStmt.Exec(l.ID, slug, l.StoreID, l.PricePKR, l.PriceType, l.Condition, inStock, l.ProductURL, l.Notes, addedBy, l.SurveyedDate); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func groupLabelFor(slug string) string {
	for _, c := range categoryOrder {
		if c.Slug == slug {
			return c.Label
		}
	}
	return "Electronics & ICs"
}

func (s *Store) ListCategories() ([]Category, error) {
	rows, err := s.db.Query(`SELECT group_slug, COUNT(*) FROM parts GROUP BY group_slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var slug string
		var n int
		if err := rows.Scan(&slug, &n); err != nil {
			return nil, err
		}
		counts[slug] = n
	}
	out := make([]Category, len(categoryOrder))
	for i, c := range categoryOrder {
		c.Count = counts[c.Slug]
		out[i] = c
	}
	return out, nil
}

func (s *Store) ListMarketTabs() ([]MarketTab, error) {
	rows, err := s.db.Query(`
		SELECT DISTINCT l.part_slug, v.market_area
		FROM listings l
		JOIN vendors v ON v.id = l.vendor_id
		WHERE v.is_physical = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seen := make(map[string]map[string]bool, len(marketTabOrder))
	for _, t := range marketTabOrder {
		seen[t.Slug] = make(map[string]bool)
	}
	for rows.Next() {
		var partSlug, area string
		if err := rows.Scan(&partSlug, &area); err != nil {
			return nil, err
		}
		for _, tab := range marketTabsForArea(area, true) {
			seen[tab][partSlug] = true
		}
	}
	out := make([]MarketTab, len(marketTabOrder))
	for i, t := range marketTabOrder {
		t.Count = len(seen[t.Slug])
		out[i] = t
	}
	return out, nil
}

type SearchParams struct {
	Query      string
	GroupSlug  string
	MarketType string // "", "physical", "online"
	Area       string // "", "saddar", "regal", "gul-plaza", "shershah", "korangi", "other"
	Limit      int
	Offset     int
}

func (s *Store) SearchParts(p SearchParams) ([]PartSummary, int, error) {
	var where []string
	var args []any

	if p.GroupSlug != "" {
		where = append(where, "p.group_slug = ?")
		args = append(args, p.GroupSlug)
	}
	if p.MarketType == "physical" {
		where = append(where, "EXISTS (SELECT 1 FROM listings l2 JOIN vendors v2 ON v2.id = l2.vendor_id WHERE l2.part_slug = p.slug AND v2.is_physical = 1)")
	} else if p.MarketType == "online" {
		where = append(where, "EXISTS (SELECT 1 FROM listings l2 JOIN vendors v2 ON v2.id = l2.vendor_id WHERE l2.part_slug = p.slug AND v2.is_physical = 0)")
	}
	if p.Area != "" {
		clause, areaArgs := marketTabSQLClause(p.Area)
		where = append(where, clause)
		args = append(args, areaArgs...)
	}

	normQ := normalizeSearch(p.Query)
	if normQ != "" {
		like := "%" + normQ + "%"
		normExpr := func(col string) string {
			return "REPLACE(REPLACE(LOWER(" + col + "), ' ', ''), '-', '') LIKE ?"
		}
		where = append(where, `(`+strings.Join([]string{
			normExpr("p.part_number"),
			normExpr("p.title"),
			normExpr("p.local_market_name"),
			normExpr("p.category_label"),
			normExpr("p.group_label"),
			normExpr("p.specs_summary"),
			`EXISTS (
				SELECT 1 FROM listings lx JOIN vendors vx ON vx.id = lx.vendor_id
				WHERE lx.part_slug = p.slug AND (` + strings.Join([]string{
				normExpr("vx.name"),
				normExpr("vx.market_area"),
				normExpr("vx.address"),
				normExpr("vx.contact_name"),
				normExpr("vx.city"),
			}, " OR ") + `)
			)`,
		}, " OR ")+`)`)
		for i := 0; i < 11; i++ {
			args = append(args, like)
		}
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM parts p %s`, whereSQL)
	if err := s.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := p.Limit
	if limit <= 0 || limit > 600 {
		limit = 100
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}

	// Prioritize physical Karachi parts + multi-seller parts.
	// Prices strictly aggregate in-stock, priced offers.
	querySQL := fmt.Sprintf(`
SELECT
	p.slug, p.part_number, p.title, p.local_market_name,
	p.group_slug, p.group_label, p.category_slug, p.category_label, p.item_type,
	p.mounting_type, p.package, p.specs_summary,
	MIN(CASE WHEN l.in_stock = 1 AND l.price_pkr IS NOT NULL THEN l.price_pkr END) AS min_price,
	MAX(CASE WHEN l.in_stock = 1 AND l.price_pkr IS NOT NULL THEN l.price_pkr END) AS max_price,
	COUNT(DISTINCT l.vendor_id) AS offer_count,
	MAX(v.is_physical) AS has_physical,
	MAX(CASE WHEN v.is_physical = 0 THEN 1 ELSE 0 END) AS has_online,
	COALESCE(MAX(CASE WHEN v.is_physical = 1 THEN v.market_area END), 'Online PK') AS primary_area,
	COALESCE(MAX(l.in_stock), 0) AS any_in_stock
FROM parts p
LEFT JOIN listings l ON l.part_slug = p.slug
LEFT JOIN vendors v ON v.id = l.vendor_id
%s
GROUP BY p.slug
ORDER BY has_physical DESC, offer_count DESC, p.part_number ASC
LIMIT ? OFFSET ?`, whereSQL)

	argsWithPage := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.Query(querySQL, argsWithPage...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []PartSummary
	for rows.Next() {
		var item PartSummary
		var minP, maxP sql.NullInt64
		var hasPhys, hasOnl, anyInStock sql.NullInt64
		var primaryArea, catSlug string
		if err := rows.Scan(
			&item.Slug, &item.PartNumber, &item.Title, &item.LocalMarketName,
			&item.GroupSlug, &item.GroupLabel, &catSlug, &item.CategoryLabel, &item.ItemType,
			&item.MountingType, &item.Package, &item.SpecsSummary,
			&minP, &maxP, &item.OfferCount, &hasPhys, &hasOnl, &primaryArea, &anyInStock,
		); err != nil {
			return nil, 0, err
		}
		item.IconKey = resolveIconKey(item.Slug, item.Package, item.Title, catSlug)
		resolvePartMedia(&item)
		if minP.Valid {
			v := int(minP.Int64)
			item.MinPricePKR = &v
		}
		if maxP.Valid {
			v := int(maxP.Int64)
			item.MaxPricePKR = &v
		}
		item.HasPhysical = hasPhys.Int64 == 1
		item.HasOnline = hasOnl.Int64 == 1
		item.AllOutOfStock = item.OfferCount > 0 && anyInStock.Int64 == 0
		if item.HasPhysical && primaryArea != "" && primaryArea != "Online PK" {
			item.MarketBadge = primaryArea
		} else if item.HasPhysical {
			item.MarketBadge = "Karachi Market"
		} else {
			item.MarketBadge = "Online PK"
		}
		results = append(results, item)
	}
	return results, total, nil
}

func (s *Store) GetPart(slug string) (*PartDetail, error) {
	var d PartDetail
	var catSlug string
	err := s.db.QueryRow(`
		SELECT slug, part_number, title, local_market_name, group_slug, group_label,
		       category_slug, category_label, item_type, mounting_type, package, specs_summary
		FROM parts WHERE slug = ?`, slug).Scan(
		&d.Slug, &d.PartNumber, &d.Title, &d.LocalMarketName, &d.GroupSlug, &d.GroupLabel,
		&catSlug, &d.CategoryLabel, &d.ItemType, &d.MountingType, &d.Package, &d.SpecsSummary,
	)
	if err != nil {
		return nil, err
	}
	d.IconKey = resolveIconKey(d.Slug, d.Package, d.Title, catSlug)
	resolvePartMedia(&d.PartSummary)

	rows, err := s.db.Query(`
		SELECT l.id, v.id, v.name, v.market_area, v.address, v.city, v.is_physical, v.verified, v.contact_name,
		       l.price_pkr, l.price_type, l.condition, l.in_stock,
		       l.product_url, v.website_url, v.maps_url, v.whatsapp, l.notes, v.student_notes, l.added_by, l.surveyed_date
		FROM listings l
		JOIN vendors v ON v.id = l.vendor_id
		WHERE l.part_slug = ?
		ORDER BY v.verified DESC, v.is_physical DESC, l.in_stock DESC, (l.price_pkr IS NULL), l.price_pkr ASC`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	anyInStock := false
	for rows.Next() {
		var o Offer
		var isPhys, ver, inStock int
		var price sql.NullInt64
		if err := rows.Scan(
			&o.ID, &o.VendorID, &o.VendorName, &o.MarketArea, &o.Address, &o.City, &isPhys, &ver, &o.ContactName,
			&price, &o.PriceType, &o.Condition, &inStock,
			&o.ProductURL, &o.WebsiteURL, &o.MapsURL, &o.WhatsApp, &o.Notes, &o.StudentNotes, &o.AddedBy, &o.SurveyedDate,
		); err != nil {
			return nil, err
		}
		o.IsPhysical = isPhys == 1
		o.Verified = ver == 1
		o.InStock = inStock == 1
		o.WhatsAppHref = whatsappPartHref(o.WhatsApp, d.Title, d.PartNumber)
		o.MapsEmbedURL = mapsEmbedURL(o.VendorName, o.Address, o.MarketArea, o.City, o.IsPhysical)
		if o.InStock {
			anyInStock = true
		}
		if price.Valid {
			v := int(price.Int64)
			o.PricePKR = &v
			if o.InStock {
				if d.MinPricePKR == nil || v < *d.MinPricePKR {
					cp := v
					d.MinPricePKR = &cp
				}
				if d.MaxPricePKR == nil || v > *d.MaxPricePKR {
					cp := v
					d.MaxPricePKR = &cp
				}
			}
		}
		if o.IsPhysical {
			d.HasPhysical = true
		} else {
			d.HasOnline = true
		}
		d.Offers = append(d.Offers, o)
	}
	d.OfferCount = len(d.Offers)
	d.AllOutOfStock = d.OfferCount > 0 && !anyInStock
	return &d, nil
}

func (s *Store) ListVendors(marketType string) ([]Vendor, error) {
	where := ""
	if marketType == "physical" {
		where = "WHERE v.is_physical = 1"
	} else if marketType == "online" {
		where = "WHERE v.is_physical = 0"
	}
	rows, err := s.db.Query(fmt.Sprintf(`
		SELECT v.id, v.name, v.website_url, v.city, v.market_area, v.address, v.store_type, v.is_physical, v.verified, v.added_by,
		       v.whatsapp, v.contact_name, v.maps_url, v.specialty, v.student_notes, v.review_text, v.review_image,
		       COUNT(DISTINCT l.part_slug) AS part_count
		FROM vendors v
		LEFT JOIN listings l ON l.vendor_id = v.id
		%s
		GROUP BY v.id
		ORDER BY v.verified DESC, v.is_physical DESC, part_count DESC, v.name ASC`, where))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Vendor
	for rows.Next() {
		var v Vendor
		var isPhys, ver int
		if err := rows.Scan(
			&v.ID, &v.Name, &v.WebsiteURL, &v.City, &v.MarketArea, &v.Address, &v.StoreType, &isPhys, &ver, &v.AddedBy,
			&v.WhatsApp, &v.ContactName, &v.MapsURL, &v.Specialty, &v.StudentNotes, &v.ReviewText, &v.ReviewImage, &v.PartCount,
		); err != nil {
			return nil, err
		}
		v.IsPhysical = isPhys == 1
		v.Verified = ver == 1
		v.WhatsAppHref = whatsappHref(v.WhatsApp)
		v.MapsEmbedURL = mapsEmbedURL(v.Name, v.Address, v.MarketArea, v.City, v.IsPhysical)
		out = append(out, v)
	}
	return out, nil
}

func (s *Store) GetVendor(id string) (*Vendor, []PartSummary, error) {
	var v Vendor
	var isPhys, ver int
	err := s.db.QueryRow(`
		SELECT id, name, website_url, city, market_area, address, store_type, is_physical, verified, added_by,
		       whatsapp, contact_name, maps_url, specialty, student_notes, review_text, review_image
		FROM vendors WHERE id = ?`, id).Scan(
		&v.ID, &v.Name, &v.WebsiteURL, &v.City, &v.MarketArea, &v.Address, &v.StoreType, &isPhys, &ver, &v.AddedBy,
		&v.WhatsApp, &v.ContactName, &v.MapsURL, &v.Specialty, &v.StudentNotes, &v.ReviewText, &v.ReviewImage,
	)
	if err != nil {
		return nil, nil, err
	}
	v.IsPhysical = isPhys == 1
	v.Verified = ver == 1
	v.WhatsAppHref = whatsappHref(v.WhatsApp)
	v.MapsEmbedURL = mapsEmbedURL(v.Name, v.Address, v.MarketArea, v.City, v.IsPhysical)

	rows, err := s.db.Query(`
		SELECT p.slug, p.part_number, p.title, p.local_market_name, p.group_slug, p.group_label,
		       p.category_slug, p.category_label, p.item_type, p.mounting_type, p.package, p.specs_summary,
		       MIN(CASE WHEN l.in_stock = 1 AND l.price_pkr IS NOT NULL THEN l.price_pkr END),
		       MAX(CASE WHEN l.in_stock = 1 AND l.price_pkr IS NOT NULL THEN l.price_pkr END),
		       COUNT(l.id),
		       COALESCE(MAX(l.in_stock), 0)
		FROM listings l
		JOIN parts p ON p.slug = l.part_slug
		WHERE l.vendor_id = ?
		GROUP BY p.slug
		ORDER BY p.part_number ASC`, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var parts []PartSummary
	for rows.Next() {
		var item PartSummary
		var minP, maxP sql.NullInt64
		var anyInStock int
		var catSlug string
		if err := rows.Scan(
			&item.Slug, &item.PartNumber, &item.Title, &item.LocalMarketName, &item.GroupSlug, &item.GroupLabel,
			&catSlug, &item.CategoryLabel, &item.ItemType, &item.MountingType, &item.Package, &item.SpecsSummary,
			&minP, &maxP, &item.OfferCount, &anyInStock,
		); err != nil {
			return nil, nil, err
		}
		item.IconKey = resolveIconKey(item.Slug, item.Package, item.Title, catSlug)
		resolvePartMedia(&item)
		if minP.Valid {
			val := int(minP.Int64)
			item.MinPricePKR = &val
		}
		if maxP.Valid {
			val := int(maxP.Int64)
			item.MaxPricePKR = &val
		}
		item.AllOutOfStock = item.OfferCount > 0 && anyInStock == 0
		item.HasPhysical = v.IsPhysical
		item.HasOnline = !v.IsPhysical
		if v.IsPhysical {
			item.MarketBadge = v.MarketArea
		} else {
			item.MarketBadge = "Online PK"
		}
		parts = append(parts, item)
	}
	v.PartCount = len(parts)
	return &v, parts, nil
}

func (s *Store) CreateSubmission(sub Submission) (int64, error) {
	isPhys := 0
	if sub.IsPhysical {
		isPhys = 1
	}
	addedBy := strings.TrimSpace(sub.AddedBy)
	if addedBy == "" {
		addedBy = "Community Contributor"
	}
	res, err := s.db.Exec(`
		INSERT INTO submissions
		(part_name, local_market_name, group_slug, vendor_name, market_area, is_physical, price_pkr, whatsapp, maps_url, website_url, student_notes, added_by, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?)`,
		sub.PartName, sub.LocalMarketName, sub.GroupSlug, sub.VendorName, sub.MarketArea,
		isPhys, sub.PricePKR, sub.WhatsApp, sub.MapsURL, sub.WebsiteURL, sub.StudentNotes, addedBy,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) ListSubmissions(status string) ([]Submission, error) {
	rows, err := s.db.Query(`
		SELECT id, part_name, local_market_name, group_slug, vendor_name, market_area, is_physical,
		       price_pkr, whatsapp, maps_url, website_url, student_notes, added_by, status, created_at
		FROM submissions
		WHERE (? = '' OR status = ?)
		ORDER BY id DESC LIMIT 100`, status, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Submission
	for rows.Next() {
		var sub Submission
		var isPhys int
		var price sql.NullInt64
		if err := rows.Scan(
			&sub.ID, &sub.PartName, &sub.LocalMarketName, &sub.GroupSlug, &sub.VendorName,
			&sub.MarketArea, &isPhys, &price, &sub.WhatsApp, &sub.MapsURL, &sub.WebsiteURL,
			&sub.StudentNotes, &sub.AddedBy, &sub.Status, &sub.CreatedAt,
		); err != nil {
			return nil, err
		}
		sub.IsPhysical = isPhys == 1
		if price.Valid {
			v := int(price.Int64)
			sub.PricePKR = &v
		}
		out = append(out, sub)
	}
	return out, nil
}

func (s *Store) ModerateSubmission(id int64, approve bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var sub Submission
	var isPhys int
	var price sql.NullInt64
	err = tx.QueryRow(`
		SELECT id, part_name, local_market_name, group_slug, vendor_name, market_area, is_physical,
		       price_pkr, whatsapp, maps_url, website_url, student_notes, added_by, status
		FROM submissions WHERE id = ?`, id).Scan(
		&sub.ID, &sub.PartName, &sub.LocalMarketName, &sub.GroupSlug, &sub.VendorName,
		&sub.MarketArea, &isPhys, &price, &sub.WhatsApp, &sub.MapsURL, &sub.WebsiteURL,
		&sub.StudentNotes, &sub.AddedBy, &sub.Status,
	)
	if err != nil {
		return err
	}
	if !approve {
		if _, err := tx.Exec(`UPDATE submissions SET status = 'rejected' WHERE id = ?`, id); err != nil {
			return err
		}
		return tx.Commit()
	}

	addedBy := sub.AddedBy
	if addedBy == "" {
		addedBy = "Community Contributor"
	}
	vendorID := slugify(sub.VendorName)
	storeType := "Online"
	city := "Pakistan (Online)"
	if isPhys == 1 {
		storeType = "Physical / Walk-in"
		city = "Karachi"
	}
	if _, err := tx.Exec(`
		INSERT OR IGNORE INTO vendors
		(id, name, website_url, city, market_area, store_type, is_physical, added_by, whatsapp, maps_url, student_notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		vendorID, sub.VendorName, sub.WebsiteURL, city, sub.MarketArea, storeType, isPhys, addedBy, sub.WhatsApp, sub.MapsURL, sub.StudentNotes,
	); err != nil {
		return err
	}

	partSlug := slugify(sub.PartName)
	gLabel := groupLabelFor(sub.GroupSlug)
	if _, err := tx.Exec(`
		INSERT OR IGNORE INTO parts
		(slug, part_number, title, local_market_name, group_slug, group_label, category_slug, category_label)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		partSlug, sub.PartName, sub.PartName, sub.LocalMarketName, sub.GroupSlug, gLabel, sub.GroupSlug, gLabel,
	); err != nil {
		return err
	}

	listingID := fmt.Sprintf("COMM-%d", sub.ID)
	priceType := "Fixed"
	var priceVal any = nil
	if price.Valid {
		priceVal = int(price.Int64)
	} else {
		priceType = "POR"
	}
	if _, err := tx.Exec(`
		INSERT OR REPLACE INTO listings
		(id, part_slug, vendor_id, price_pkr, price_type, condition, in_stock, product_url, notes, added_by, surveyed_date)
		VALUES (?, ?, ?, ?, ?, 'New', 1, ?, ?, ?, ?)`,
		listingID, partSlug, vendorID, priceVal, priceType, sub.WebsiteURL, sub.StudentNotes, addedBy, time.Now().Format("2006-01-02"),
	); err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE submissions SET status = 'approved' WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Stats() (partsCount, vendorsCount, physicalCount int) {
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM parts`).Scan(&partsCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM vendors`).Scan(&vendorsCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM vendors WHERE is_physical = 1`).Scan(&physicalCount)
	return
}
