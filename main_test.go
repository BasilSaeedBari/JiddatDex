package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) (*Server, *Store) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := OpenStore(dbPath)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	srv, err := NewServer(store, "secret-token", "https://jiddatdex.basilsaeedbari.com")
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv, store
}

func TestSeedAndSearchKarachiTerms(t *testing.T) {
	srv, store := newTestServer(t)
	partsN, vendorsN, physN := store.Stats()
	if partsN < 500 || vendorsN < 30 || physN < 10 {
		t.Fatalf("unexpected seed stats: parts=%d vendors=%d physical=%d", partsN, vendorsN, physN)
	}

	// Search by Karachi local market Urdu term ("Jali wali")
	req := httptest.NewRequest("GET", "/api/parts?q=Jali+wali", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var resp struct {
		Total int           `json:"total"`
		Parts []PartSummary `json:"parts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode api: %v", err)
	}
	if resp.Total == 0 {
		t.Fatalf("expected match for Karachi local term 'Jali wali'")
	}

	// Detail page SSR + JSON-LD
	detailReq := httptest.NewRequest("GET", "/parts/"+resp.Parts[0].Slug, nil)
	detailRec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(detailRec, detailReq)
	if detailRec.Code != http.StatusOK {
		t.Fatalf("detail status=%d", detailRec.Code)
	}
	body := detailRec.Body.String()
	if !strings.Contains(body, `"@type":"Product"`) || !strings.Contains(body, "Faizan Electronics") {
		t.Fatalf("expected Product JSON-LD and seller on detail page")
	}
	if !strings.Contains(body, "Basil Saeed Bari - Jiddat3d") || !strings.Contains(body, "Reference pricing:") {
		t.Fatalf("expected attribution and price disclaimer on detail page")
	}

	// Verify newly added verified Karachi vendors (Laser Engravers Pvt Ltd & Zakai Enterprises)
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/vendors/laserengraverspvtltd", "Tanver Saleem"},
		{"/vendors/zakai_enterprises", "Shop #172, Saddar, Cooperative Market, Karachi"},
		{"/parts/pcb-copper-clad-4x12", "Rs 500"},
		{"/parts/pcb-ferric-chloride", "Rs 300"},
	} {
		r := httptest.NewRecorder()
		srv.Routes().ServeHTTP(r, httptest.NewRequest("GET", tc.path, nil))
		if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), tc.want) {
			t.Fatalf("%s expected 200 containing %q (got status=%d)", tc.path, tc.want, r.Code)
		}
	}
}

func TestAIIndexableEndpoints(t *testing.T) {
	srv, _ := newTestServer(t)
	h := srv.Routes()

	for _, tc := range []struct {
		path string
		want string
	}{
		{"/robots.txt", "GPTBot"},
		{"/sitemap.xml", "<urlset"},
		{"/llms.txt", "# JiddatDex"},
		{"/llms-full.txt", "Karachi ask-for:"},
		{"/api/vendors", "M.A Bearing Center"},
		{"/api/categories", "bearings_hardware"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s missing %q", tc.path, tc.want)
		}
	}
}

func TestCommunitySubmissionAndAdminApproval(t *testing.T) {
	srv, store := newTestServer(t)
	h := srv.Routes()

	form := url.Values{
		"part_name":         {"TMC2209 Silent Driver"},
		"local_market_name": {"Silent Stepper Driver"},
		"group_slug":        {"motors"},
		"vendor_name":       {"Regal Robotics Corner"},
		"market_area":       {"Regal Chowk, Saddar"},
		"market_type":       {"physical"},
		"price_pkr":         {"950"},
		"whatsapp":          {"+923001112222"},
		"student_notes":     {"Cash only, sells single pcs"},
	}
	req := httptest.NewRequest("POST", "/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("submit status=%d", rec.Code)
	}

	subs, err := store.ListSubmissions("pending")
	if err != nil || len(subs) != 1 {
		t.Fatalf("expected 1 pending submission, got %d (err=%v)", len(subs), err)
	}

	// Approve with Bearer token
	modForm := url.Values{"id": {"1"}, "action": {"approve"}}
	modReq := httptest.NewRequest("POST", "/admin/moderate", strings.NewReader(modForm.Encode()))
	modReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	modReq.Header.Set("Authorization", "Bearer secret-token")
	modRec := httptest.NewRecorder()
	h.ServeHTTP(modRec, modReq)
	if modRec.Code != http.StatusSeeOther {
		t.Fatalf("moderate status=%d", modRec.Code)
	}

	part, err := store.GetPart("tmc2209-silent-driver")
	if err != nil || len(part.Offers) != 1 || part.Offers[0].VendorName != "Regal Robotics Corner" {
		t.Fatalf("approved part not promoted properly: %+v (err=%v)", part, err)
	}
}

func TestVendorLogoCacheAndMapsEmbed(t *testing.T) {
	srv, store := newTestServer(t)

	// Fake vendor website serving an SVG favicon
	fakeIcon := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16"/></svg>`
	hits := 0
	mockSite := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/logo.svg" {
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = w.Write([]byte(fakeIcon))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head><link rel="icon" href="/logo.svg"></head></html>`))
	}))
	defer mockSite.Close()

	_, err := store.db.Exec(`INSERT INTO vendors (id, name, website_url, city, market_area, address, store_type, is_physical)
		VALUES ('mock_shop', 'Mock Karachi Shop', ?, 'Karachi', 'Saddar', 'Shop #1, Saddar, Karachi', 'Physical / Walk-in', 1)`, mockSite.URL)
	if err != nil {
		t.Fatalf("insert mock vendor: %v", err)
	}

	h := srv.Routes()
	// First request fetches from mockSite and caches in SQLite
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest("GET", "/vendors/mock_shop/logo", nil))
	if rec1.Code != http.StatusOK || !strings.Contains(rec1.Body.String(), "<svg") {
		t.Fatalf("first logo fetch failed: status=%d", rec1.Code)
	}
	hitsAfterFirst := hits

	// Second request serves straight from SQLite cache (0 additional HTTP hits)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest("GET", "/vendors/mock_shop/logo", nil))
	if rec2.Code != http.StatusOK || hits != hitsAfterFirst {
		t.Fatalf("expected cached logo with 0 new fetches (hits %d -> %d)", hitsAfterFirst, hits)
	}

	// Vendor detail page renders the free Google Maps iframe embed
	vRec := httptest.NewRecorder()
	h.ServeHTTP(vRec, httptest.NewRequest("GET", "/vendors/mock_shop", nil))
	if vRec.Code != http.StatusOK || !strings.Contains(vRec.Body.String(), "maps.google.com/maps?q=") {
		t.Fatalf("expected embedded Google Maps iframe on vendor detail page")
	}
}

func TestSearchNormalizationMarketTabsPricingAndWhatsApp(t *testing.T) {
	srv, store := newTestServer(t)
	h := srv.Routes()

	// 1. Space & hyphen insensitive search: "lm 8uu" and "lm-8uu" find LM8UU
	for _, q := range []string{"lm 8uu", "lm-8uu", "LM8UU"} {
		parts, total, err := store.SearchParts(SearchParams{Query: q, Limit: 20})
		if err != nil || total == 0 {
			t.Fatalf("SearchParts(%q) expected match, got total=%d err=%v", q, total, err)
		}
		found := false
		for _, p := range parts {
			if p.PartNumber == "LM8UU" {
				found = true
			}
		}
		if !found {
			t.Fatalf("SearchParts(%q) did not return LM8UU", q)
		}
	}

	// 2. Market tab grouping & multi-area shops
	tabs, err := store.ListMarketTabs()
	if err != nil {
		t.Fatalf("ListMarketTabs: %v", err)
	}
	wantTabs := []string{"saddar", "regal", "gul-plaza", "shershah", "korangi", "other"}
	if len(tabs) != len(wantTabs) {
		t.Fatalf("got %d tabs, want %d", len(tabs), len(wantTabs))
	}
	for i, wt := range wantTabs {
		if tabs[i].Slug != wt || tabs[i].Count == 0 {
			t.Fatalf("tab[%d] = %+v, want slug=%q count>0", i, tabs[i], wt)
		}
	}

	// Gul Plaza / Saddar shop (M.A Bearing Center) carries LM8UU -> must appear in both gul-plaza and saddar
	for _, area := range []string{"gul-plaza", "saddar"} {
		parts, _, err := store.SearchParts(SearchParams{Query: "LM8UU", Area: area, Limit: 10})
		if err != nil || len(parts) == 0 {
			t.Fatalf("expected LM8UU under area=%q, got %d err=%v", area, len(parts), err)
		}
	}
	// Regal / Saddar shop (etech_retails) parts must appear in both regal and saddar
	regalParts, rTotal, err := store.SearchParts(SearchParams{Area: "regal", Limit: 50})
	if err != nil || rTotal == 0 {
		t.Fatalf("expected parts under area=regal, got total=%d err=%v", rTotal, err)
	}
	foundInSaddar := false
	saddarParts, _, _ := store.SearchParts(SearchParams{Area: "saddar", Limit: 500})
	for _, sp := range saddarParts {
		if sp.Slug == regalParts[0].Slug {
			foundInSaddar = true
			break
		}
	}
	if !foundInSaddar {
		t.Fatalf("expected Regal/Saddar part %q to also appear under saddar", regalParts[0].Slug)
	}

	// 3. WhatsApp validation: invalid number hidden, valid part link includes ?text=
	if got := whatsappHref("+92312551094"); got != "" {
		t.Fatalf("expected invalid 11-digit number to be rejected, got %q", got)
	}
	if got := whatsappPartHref("+92312551094", "Acrylic Cut", "ACRYLIC"); got != "" {
		t.Fatalf("expected invalid 11-digit number to be rejected for part href, got %q", got)
	}
	validWA := whatsappPartHref("+923332249541", "LM8UU 8mm Linear Ball Bearing", "LM8UU")
	if !strings.HasPrefix(validWA, "https://wa.me/923332249541?text=") || !strings.Contains(validWA, "LM8UU") {
		t.Fatalf("unexpected valid WA part link: %q", validWA)
	}
	laserVendor, _, err := store.GetVendor("laserengraverspvtltd")
	if err != nil || laserVendor.WhatsAppHref != "" {
		t.Fatalf("expected laserengraverspvtltd WhatsAppHref to be empty, got %q (err=%v)", laserVendor.WhatsAppHref, err)
	}

	// 4. Unified pricing rule & unchanged API JSON shape
	_, _ = store.db.Exec(`INSERT INTO parts (slug, part_number, title, group_slug, group_label) VALUES ('test-oos', 'TEST-OOS', 'Test OOS Part', 'electronics', 'Electronics & ICs')`)
	_, _ = store.db.Exec(`INSERT INTO parts (slug, part_number, title, group_slug, group_label) VALUES ('test-por', 'TEST-POR', 'Test POR Part', 'electronics', 'Electronics & ICs')`)
	_, _ = store.db.Exec(`INSERT INTO listings (id, part_slug, vendor_id, price_pkr, price_type, in_stock) VALUES ('T1', 'test-oos', 'ma_bearing_center', 500, 'Fixed', 0)`)
	_, _ = store.db.Exec(`INSERT INTO listings (id, part_slug, vendor_id, price_pkr, price_type, in_stock) VALUES ('T2', 'test-por', 'ma_bearing_center', NULL, 'POR', 1)`)

	oosDet, err := store.GetPart("test-oos")
	if err != nil || oosDet.MinPricePKR != nil || !oosDet.AllOutOfStock {
		t.Fatalf("expected test-oos MinPrice=nil AllOutOfStock=true, got %+v err=%v", oosDet, err)
	}
	if got := formatPartPrice(oosDet.MinPricePKR, oosDet.MaxPricePKR, oosDet.AllOutOfStock, true); got != "Out of stock" {
		t.Fatalf("oos label=%q", got)
	}
	porDet, err := store.GetPart("test-por")
	if err != nil || porDet.MinPricePKR != nil || porDet.AllOutOfStock {
		t.Fatalf("expected test-por MinPrice=nil AllOutOfStock=false, got %+v err=%v", porDet, err)
	}
	if got := formatPartPrice(porDet.MinPricePKR, porDet.MaxPricePKR, porDet.AllOutOfStock, true); got != "Ask price" {
		t.Fatalf("por label=%q", got)
	}

	// API must NOT expose AllOutOfStock / extra keys
	apiRec := httptest.NewRecorder()
	h.ServeHTTP(apiRec, httptest.NewRequest("GET", "/api/parts?q=TEST-OOS", nil))
	if apiRec.Code != http.StatusOK {
		t.Fatalf("api status=%d", apiRec.Code)
	}
	if strings.Contains(apiRec.Body.String(), "all_out_of_stock") || strings.Contains(apiRec.Body.String(), "AllOutOfStock") {
		t.Fatalf("API JSON shape changed unexpectedly: %s", apiRec.Body.String())
	}

	// 5. No priceValidUntil in Product JSON-LD
	detRec := httptest.NewRecorder()
	h.ServeHTTP(detRec, httptest.NewRequest("GET", "/parts/lm8uu", nil))
	if strings.Contains(detRec.Body.String(), "priceValidUntil") {
		t.Fatalf("JSON-LD must not include priceValidUntil")
	}

	// 6. extractDimensions
	if got := extractDimensions("8x15x24mm"); got != "8x15x24mm" {
		t.Fatalf("extractDimensions(8x15x24mm)=%q", got)
	}
	if got := extractDimensions("DIP-8"); got != "" {
		t.Fatalf("extractDimensions(DIP-8)=%q, want empty", got)
	}
	if got := extractDimensions("Unspecified"); got != "" {
		t.Fatalf("extractDimensions(Unspecified)=%q, want empty", got)
	}
}

func TestPartIconKeysPhotosAndDrawings(t *testing.T) {
	srv, store := newTestServer(t)
	h := srv.Routes()

	// 1. Validate every part's icon_key is empty or in the 36 allowed keys, and print report
	parts, total, err := store.SearchParts(SearchParams{Limit: 600})
	if err != nil {
		t.Fatalf("SearchParts: %v", err)
	}
	if total != len(parts) {
		t.Fatalf("expected all parts, got %d of %d", len(parts), total)
	}
	counts := map[string]int{}
	var unmatched []string
	for _, p := range parts {
		if p.IconKey != "" && !isValidIconKey(p.IconKey) {
			t.Fatalf("part %s has invalid icon_key %q", p.Slug, p.IconKey)
		}
		if p.IconKey == "" {
			unmatched = append(unmatched, p.Slug)
		} else {
			counts[p.IconKey]++
		}
	}
	sort.Strings(unmatched)
	t.Logf("Total parts: %d | Matched: %d | Unmatched: %d", len(parts), len(parts)-len(unmatched), len(unmatched))

	// Key spot-checks
	for slug, want := range map[string]string{
		"lm8uu":                                 "linear-bearing",
		"623zz":                                 "ball-bearing",
		"3m-pos":                                "rod-end",
		"m3-shcs-10mm":                          "cap-screw",
		"m3-hex-nut":                            "hex-nut",
		"ext-2020-2m":                           "extrusion",
		"nema17":                                "nema17",
		"hotend-e3d-v6":                         "hotend",
		"pla-plus-1kg":                          "filament",
		"lcd-2004-sd-module-dev-board":          "lcd",
		"st-link-v2-tool-programmer":            "programmer",
		"stm32f103c8t6-module-dev-board":        "bluepill",
		"smps-12v-30a-module-dev-board":         "psu",
		"lm2596-module-dev-board":               "buck",
		"a4988-module-dev-board":                "stepper-carrier",
		"tb6600-module-dev-board":               "stepper-industrial",
		"l298-module-dev-board":                 "motor-driver",
		"wire-14awg-silicone":                   "wire",
		"conn-jst-xh":                           "connector",
		"solder-irons-stations-tool-programmer": "soldering-iron",
		"arduino-nano-uno-mega-module-dev-board": "",
		"arduino-uno-r3-module-dev-board":        "uno",
		"arduino-uno-r4-module-dev-board":        "uno",
		"tnut-m3-2020":                           "",
		"tnut-m5-2020":                           "",
		"stk672-050-module-dev-board":            "",
		"ramps-1-6-module-dev-board":            "",
	} {
		pd, err := store.GetPart(slug)
		if err != nil {
			t.Fatalf("GetPart(%s): %v", slug, err)
		}
		if pd.IconKey != want {
			t.Fatalf("part %s icon_key=%q, want %q", slug, pd.IconKey, want)
		}
	}

	// 2. Detail view labels generic icons "Illustration" and uses sprite positioning when no photo exists
	detNoPhoto := httptest.NewRecorder()
	h.ServeHTTP(detNoPhoto, httptest.NewRequest("GET", "/parts/lm8uu", nil))
	if !strings.Contains(detNoPhoto.Body.String(), "Illustration") ||
		!strings.Contains(detNoPhoto.Body.String(), `part-sprite`) ||
		!strings.Contains(detNoPhoto.Body.String(), `background-position-x:20%;background-position-y:80%`) {
		t.Fatalf("expected Illustration label and sprite positioning (20%% 80%%) for lm8uu on detail view without photo")
	}

	// Sprite assets served with long-term immutable Cache-Control
	spRec := httptest.NewRecorder()
	h.ServeHTTP(spRec, httptest.NewRequest("GET", "/static/sprites/part-sprite-1152.1fc772d5.webp", nil))
	if spRec.Code != http.StatusOK || !strings.Contains(spRec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected 200 immutable sprite response, got status=%d cc=%q", spRec.Code, spRec.Header().Get("Cache-Control"))
	}

	// 3. API JSON fields unchanged
	apiRec := httptest.NewRecorder()
	h.ServeHTTP(apiRec, httptest.NewRequest("GET", "/api/parts/lm8uu", nil))
	for _, forbidden := range []string{"icon_key", "photo_url", "drawing_url", "IconKey", "PhotoURL", "DrawingURL"} {
		if strings.Contains(apiRec.Body.String(), forbidden) {
			t.Fatalf("API response leaked %q: %s", forbidden, apiRec.Body.String())
		}
	}

	// 4. Real photo replaces icon, drawing shows only on detail view
	mediaDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(mediaDir, "photos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(mediaDir, "drawings"), 0o755); err != nil {
		t.Fatal(err)
	}
	fakePNG := []byte("\x89PNG\r\n\x1a\nfake")
	fakeSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"></svg>`)
	if err := os.WriteFile(filepath.Join(mediaDir, "photos", "lm8uu.png"), fakePNG, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "drawings", "lm8uu.svg"), fakeSVG, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PARTS_MEDIA_DIR", mediaDir)

	// List partial: shows photo, does NOT show drawing
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, httptest.NewRequest("GET", "/partials/parts?q=LM8UU", nil))
	listBody := listRec.Body.String()
	if !strings.Contains(listBody, "/static/parts/photos/lm8uu.png") {
		t.Fatalf("expected photo URL in list view")
	}
	if strings.Contains(listBody, "/static/parts/drawings/lm8uu.svg") {
		t.Fatalf("drawing must NOT appear in list view")
	}

	// Detail view: shows photo (no Illustration label) AND engineering drawing
	detRec := httptest.NewRecorder()
	h.ServeHTTP(detRec, httptest.NewRequest("GET", "/parts/lm8uu", nil))
	detBody := detRec.Body.String()
	if !strings.Contains(detBody, "/static/parts/photos/lm8uu.png") {
		t.Fatalf("expected photo URL on detail view")
	}
	if strings.Contains(detBody, `class="illustration-label"`) {
		t.Fatalf("must not show Illustration label when real photo exists")
	}
	if !strings.Contains(detBody, "/static/parts/drawings/lm8uu.svg") || !strings.Contains(detBody, "Engineering drawing") {
		t.Fatalf("expected engineering drawing on detail view")
	}

	// Media endpoint serves the real file and blocks path traversal
	mediaOK := httptest.NewRecorder()
	h.ServeHTTP(mediaOK, httptest.NewRequest("GET", "/static/parts/photos/lm8uu.png", nil))
	if mediaOK.Code != http.StatusOK {
		t.Fatalf("media serve status=%d", mediaOK.Code)
	}
	mediaBad := httptest.NewRecorder()
	h.ServeHTTP(mediaBad, httptest.NewRequest("GET", "/static/parts/photos/..%2F..%2Fgo.mod", nil))
	if mediaBad.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on traversal, got %d", mediaBad.Code)
	}
}

func TestBrandAssetsAndManifest(t *testing.T) {
	srv, _ := newTestServer(t)
	h := srv.Routes()

	for _, tc := range []struct {
		path string
		ct   string
	}{
		{"/static/favicon.svg", "image/svg+xml"},
		{"/static/favicon.ico", "image/x-icon"},
		{"/favicon.ico", "image/x-icon"},
		{"/static/apple-touch-icon.png", "image/png"},
		{"/static/icon-192.png", "image/png"},
		{"/static/icon-512.png", "image/png"},
		{"/static/logo-mark-inverted.svg", "image/svg+xml"},
		{"/static/site.webmanifest", "application/manifest+json"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d, want 200", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tc.ct) {
			t.Fatalf("%s Content-Type=%q, want containing %q", tc.path, got, tc.ct)
		}
	}

	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, httptest.NewRequest("GET", "/static/site.webmanifest", nil))
	if !strings.Contains(mRec.Body.String(), `"/static/icon-192.png"`) || !strings.Contains(mRec.Body.String(), `"/static/icon-512.png"`) {
		t.Fatalf("manifest icon paths not updated: %s", mRec.Body.String())
	}
}

func TestProjectsAndHyperCubeBOM(t *testing.T) {
	srv, store := newTestServer(t)
	h := srv.Routes()

	// 1. Compound 10%/yr inflation + 2.5% safety margin math
	base := 1000.0
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	inf0, adj0, yrs0, _ := adjustPrice(base, "2026-01-01", t0)
	if math.Abs(yrs0) > 1e-6 || math.Abs(inf0-1000) > 0.01 || math.Abs(adj0-1025) > 0.01 {
		t.Fatalf("0yr adjustPrice got inf=%.2f adj=%.2f yrs=%.4f", inf0, adj0, yrs0)
	}
	t1 := t0.Add(time.Duration(365.25 * 24 * float64(time.Hour)))
	inf1, adj1, _, pct1 := adjustPrice(base, "2026-01-01", t1)
	if math.Abs(inf1-1100) > 0.1 || math.Abs(adj1-1127.5) > 0.1 || math.Abs(pct1-10.0) > 0.01 {
		t.Fatalf("1yr adjustPrice got inf=%.2f adj=%.2f pct=%.2f", inf1, adj1, pct1)
	}
	t2 := t0.Add(time.Duration(2 * 365.25 * 24 * float64(time.Hour)))
	inf2, adj2, _, pct2 := adjustPrice(base, "2026-01-01", t2)
	if math.Abs(inf2-1210) > 0.1 || math.Abs(adj2-1240.25) > 0.1 || math.Abs(pct2-21.0) > 0.01 {
		t.Fatalf("2yr adjustPrice got inf=%.2f adj=%.2f pct=%.2f", inf2, adj2, pct2)
	}

	// 2. Every non-missing part_slug in data/projects.json must resolve in SQLite
	defs, err := loadProjects()
	if err != nil || len(defs) == 0 {
		t.Fatalf("loadProjects: len=%d err=%v", len(defs), err)
	}
	for _, p := range defs {
		for _, sec := range p.Sections {
			for _, it := range sec.Items {
				if it.PartSlug != "" {
					if _, err := store.GetPart(it.PartSlug); err != nil {
						t.Fatalf("project %s item %q references missing part_slug %q: %v", p.Slug, it.Name, it.PartSlug, err)
					}
				}
			}
		}
	}

	// 3. Build HyperCube BOM across seller filters
	bom, err := store.BuildProjectBOM("hypercube-3d-printer", "all", time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("BuildProjectBOM: %v", err)
	}
	if bom.DisplayTitle != "HyperCube 3D Printer by Tech2C - Presented by Jiddat3D" {
		t.Fatalf("unexpected display title: %q", bom.DisplayTitle)
	}
	if bom.PricedLines == 0 || bom.MissingLines == 0 || bom.AskPriceLines == 0 {
		t.Fatalf("expected priced, missing, and ask-price items: priced=%d missing=%d ask=%d", bom.PricedLines, bom.MissingLines, bom.AskPriceLines)
	}
	if bom.GrandTotalPKR <= bom.BaseTotalPKR {
		t.Fatalf("expected adjusted total (%d) > base total (%d)", bom.GrandTotalPKR, bom.BaseTotalPKR)
	}
	if len(bom.VendorStops) == 0 {
		t.Fatalf("expected grouped vendor stops")
	}
	t.Logf("HyperCube BOM (as of %s): %d total | %d priced | %d substitutes | %d ask-price | %d missing | Base=Rs %d | Infl=+Rs %d | Margin=+Rs %d | Total=Rs %d | Shops=%d",
		bom.AsOfDate, bom.TotalLines, bom.PricedLines, bom.SubstituteLines, bom.AskPriceLines, bom.MissingLines,
		bom.BaseTotalPKR, bom.InflationDeltaPKR, bom.MarginDeltaPKR, bom.GrandTotalPKR, len(bom.VendorStops))

	// 4. Seller filter returns valid BOM
	for _, f := range []string{"physical", "online"} {
		fb, err := store.BuildProjectBOM("hypercube-3d-printer", f, time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC))
		if err != nil || fb.SellerFilter != f || fb.GrandTotalPKR == 0 {
			t.Fatalf("filter %q failed: total=%d err=%v", f, fb.GrandTotalPKR, err)
		}
	}

	// 5. All projects compute cleanly and return HTTP 200 on SSR + API
	asOf := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	if len(defs) != 21 {
		t.Fatalf("expected 21 projects, got %d", len(defs))
	}
	for _, p := range defs {
		if p.Difficulty < 1 || p.Difficulty > 5 {
			t.Fatalf("project %s has invalid difficulty %d (want 1..5)", p.Slug, p.Difficulty)
		}
		pb, err := store.BuildProjectBOM(p.Slug, "all", asOf)
		if err != nil {
			t.Fatalf("BuildProjectBOM(%s): %v", p.Slug, err)
		}
		t.Logf("Project [%d/5 %-12s] %-32s | %2d/%2d priced | %2d missing | Base=Rs %6d | Total=Rs %6d",
			pb.Difficulty, pb.DifficultyLabel, pb.Slug, pb.PricedLines, pb.TotalLines, pb.MissingLines, pb.BaseTotalPKR, pb.GrandTotalPKR)
		for _, path := range []string{"/projects/" + p.Slug, "/api/projects/" + p.Slug} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s status=%d", path, rec.Code)
			}
			if strings.HasPrefix(path, "/projects/") && !strings.Contains(rec.Body.String(), "diff-wrenches") {
				t.Fatalf("%s missing difficulty wrench indicator", path)
			}
		}
	}

	// 6. SSR + JSON API + discovery routes
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/projects", "HyperCube 3D Printer by Tech2C - Presented by Jiddat3D"},
		{"/projects/hypercube-3d-printer", "https://www.thingiverse.com/thing:1752766"},
		{"/projects/hypercube-3d-printer", "Build photos"},
		{"/projects/hypercube-3d-printer", "Where to buy everything"},
		{"/projects/4-axis-cnc-hot-wire-foam-cutter", "https://www.instructables.com/4-Axis-CNC-Hot-wire-Foam-Cutter-ArduinoRamps14/"},
		{"/projects/bottle-to-filament-machine", "https://www.instructables.com/Marlin-Based-Bottle-to-Filament-Machine/"},
		{"/projects/multicolor-drawbot", "https://www.instructables.com/Multicolor-DrawBot/"},
		{"/projects/kinetic-sand-table", "https://www.instructables.com/Sand-Table/"},
		{"/projects/digital-electronic-load-30w", "https://www.instructables.com/I-Made-a-30W-Digitally-Controlled-Electronic-Load/"},
		{"/projects/esp32s3-cam-rc-car", "https://www.instructables.com/ESP32S3-CAM-RC-Car/"},
		{"/projects/nema17-peristaltic-pump", "https://www.instructables.com/NEMA-17-Peristaltic-Pump/"},
		{"/projects/split-flap-display", "https://www.instructables.com/Split-Flap-Assembly-and-Design/"},
		{"/projects/zvs-induction-heater", "https://www.instructables.com/How-to-Make-Small-Induction-Heater/"},
		{"/projects/inverter-150w-sg3525", "https://www.instructables.com/How-to-Build-a-150W-Inverter-Using-SG3525-and-IRF3205/"},
		{"/parts/endstop-mech-ramps", "/static/parts/photos/endstop-mech-ramps.jpg"},
		{"/parts/bed-level-kit-m4", "/static/parts/photos/bed-level-kit-m4.jpg"},
		{"/projects/hypercube-3d-printer?seller=physical", "Physical Karachi"},
		{"/api/projects", "hypercube-3d-printer"},
		{"/api/projects/hypercube-3d-printer", `"grand_total_pkr"`},
		{"/sitemap.xml", "/projects/hypercube-3d-printer"},
		{"/sitemap.xml", "/projects/bottle-to-filament-machine"},
		{"/llms.txt", "/projects"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s status=%d missing %q", tc.path, rec.Code, tc.want)
		}
	}

	// Unknown project returns 404
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, httptest.NewRequest("GET", "/projects/does-not-exist", nil))
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("unknown project status=%d, want 404", rec404.Code)
	}
}
