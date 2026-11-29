package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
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
