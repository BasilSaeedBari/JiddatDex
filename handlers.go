package main

import (
	"bytes"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	store                  *Store
	tmpl                   map[string]*template.Template
	partial                *template.Template
	detailPartial          *template.Template
	logos                  *logoFetcher
	adminToken             string
	baseURL                string
	disableRemoteLogoFetch bool
}

type PageData struct {
	Title       string
	Description string
	Canonical   string
	ActiveNav   string
	JSONLD      template.JS
	Content     any
}

type HomeData struct {
	Query         string
	GroupSlug     string
	MarketType    string
	Area          string
	AreaLabel     string
	Categories    []Category
	MarketTabs    []MarketTab
	Parts         []PartSummary
	SelectedSlug  string
	SelectedPart  *PartDetail
	TotalMatches  int
	LoadedCount   int
	HasMore       bool
	NextLimit     int
	Limit         int
	PartsTotal    int
	VendorsTotal  int
	PhysicalTotal int
}

type VendorDetailData struct {
	Vendor *Vendor
	Parts  []PartSummary
}

type SubmitData struct {
	Categories []Category
	Success    bool
	Error      string
}

type AdminData struct {
	Authorized  bool
	TokenUnset  bool
	Error       string
	Submissions []Submission
}

var dimRe = regexp.MustCompile(`(?i)(\d+\s*[x×]\s*\d+|\d+(?:\.\d+)?\s*(?:mm|cm|m|in|ft)\b|\bM\d+\s*[x×])`)

func extractDimensions(pkg string) string {
	pkg = strings.TrimSpace(pkg)
	if pkg == "" || strings.EqualFold(pkg, "Unspecified") {
		return ""
	}
	if dimRe.MatchString(pkg) {
		return pkg
	}
	return ""
}

func formatPartPrice(minP, maxP *int, allOutOfStock, withPrefix bool) string {
	if minP != nil {
		prefix := ""
		if withPrefix {
			prefix = "Rs "
		}
		if maxP == nil || *minP == *maxP {
			return prefix + formatInt(*minP)
		}
		return fmt.Sprintf("%s%s–%s", prefix, formatInt(*minP), formatInt(*maxP))
	}
	if allOutOfStock {
		return "Out of stock"
	}
	return "Ask price"
}

func NewServer(store *Store, adminToken, baseURL string) (*Server, error) {
	funcMap := template.FuncMap{
		"formatPKR": func(p *int) string {
			if p == nil {
				return "Ask price"
			}
			return fmt.Sprintf("Rs %s", formatInt(*p))
		},
		"formatRS": func(n int) string {
			return fmt.Sprintf("Rs %s", formatInt(n))
		},
		"formatRSVal": func(p *int) string {
			if p == nil {
				return "—"
			}
			return fmt.Sprintf("Rs %s", formatInt(*p))
		},
		"formatQty":          formatQty,
		"difficultyWrenches": difficultyWrenchesSVG,
		"priceRange": func(minP, maxP *int) string {
			return formatPartPrice(minP, maxP, false, true)
		},
		"priceLabel": func(minP, maxP *int, allOutOfStock bool) string {
			return formatPartPrice(minP, maxP, allOutOfStock, true)
		},
		"tablePrice": func(minP, maxP *int, allOutOfStock bool) string {
			return formatPartPrice(minP, maxP, allOutOfStock, false)
		},
		"extractDimensions": extractDimensions,
		"areaLabel":         marketTabLabel,
		"catIcon":           categoryIconSVG,
		"spriteStyle":       spriteStyle,
	}

	pages := []string{"home.html", "part_detail.html", "vendors.html", "vendor_detail.html", "projects.html", "submit.html", "admin.html"}
	tmpls := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t, err := template.New("layout.html").Funcs(funcMap).ParseFS(webFS,
			"web/templates/layout.html",
			"web/templates/part_cards.html",
			"web/templates/part_detail_panel.html",
			"web/templates/"+p,
		)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", p, err)
		}
		tmpls[p] = t
	}
	partial, err := template.New("part_cards.html").Funcs(funcMap).ParseFS(webFS, "web/templates/part_cards.html")
	if err != nil {
		return nil, fmt.Errorf("parse partial: %w", err)
	}
	detailPartial, err := template.New("part_detail_panel.html").Funcs(funcMap).ParseFS(webFS, "web/templates/part_detail_panel.html")
	if err != nil {
		return nil, fmt.Errorf("parse detail partial: %w", err)
	}

	return &Server{
		store:         store,
		tmpl:          tmpls,
		partial:       partial,
		detailPartial: detailPartial,
		logos:         newLogoFetcher(),
		adminToken:    adminToken,
		baseURL:       strings.TrimRight(baseURL, "/"),
	}, nil
}

func formatInt(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	staticHandler := http.FileServer(http.FS(staticFS))
	mux.HandleFunc("GET /static/sprites/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		staticHandler.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /static/site.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		staticHandler.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /static/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		staticHandler.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /static/parts/{kind}/{file}", s.handlePartMedia)
	mux.Handle("GET /static/", staticHandler)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, staticFS, "static/favicon.ico")
	})

	// HTML SSR routes
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /partials/parts", s.handlePartsPartial)
	mux.HandleFunc("GET /partials/part-detail/{slug}", s.handlePartDetailPartial)
	mux.HandleFunc("GET /parts/{slug}", s.handlePartDetail)
	mux.HandleFunc("GET /vendors", s.handleVendors)
	mux.HandleFunc("GET /vendors/{id}", s.handleVendorDetail)
	mux.HandleFunc("GET /vendors/{id}/logo", s.handleVendorLogo)
	mux.HandleFunc("GET /projects", s.handleProjects)
	mux.HandleFunc("GET /projects/{slug}", s.handleProjectDetail)
	mux.HandleFunc("GET /submit", s.handleSubmitGet)
	mux.HandleFunc("POST /submit", s.handleSubmitPost)
	mux.HandleFunc("GET /admin", s.handleAdminGet)
	mux.HandleFunc("POST /admin/login", s.handleAdminLogin)
	mux.HandleFunc("POST /admin/moderate", s.handleAdminModerate)

	// AI / LLM & Search Engine discovery routes
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET /llms.txt", s.handleLLMsTxt)
	mux.HandleFunc("GET /llms-full.txt", s.handleLLMsFullTxt)

	// Read-only JSON API (CORS-enabled for LLMs, agents & student tools)
	mux.HandleFunc("GET /api/parts", s.handleAPIParts)
	mux.HandleFunc("GET /api/parts/{slug}", s.handleAPIPartDetail)
	mux.HandleFunc("GET /api/vendors", s.handleAPIVendors)
	mux.HandleFunc("GET /api/vendors/{id}", s.handleAPIVendorDetail)
	mux.HandleFunc("GET /api/categories", s.handleAPICategories)
	mux.HandleFunc("GET /api/projects", s.handleAPIProjects)
	mux.HandleFunc("GET /api/projects/{slug}", s.handleAPIProjectDetail)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return mux
}

func (s *Server) canonicalFor(r *http.Request, path string) string {
	if s.baseURL != "" {
		return s.baseURL + path
	}
	scheme := "https"
	if r.TLS == nil && (strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1")) {
		scheme = "http"
	}
	return scheme + "://" + r.Host + path
}

func (s *Server) render(w http.ResponseWriter, page string, data PageData) {
	var buf bytes.Buffer
	if err := s.tmpl[page].ExecuteTemplate(&buf, "layout.html", data); err != nil {
		http.Error(w, "Template render error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

const defaultPageSize = 50

func parsePageLimit(raw string, fallback int) int {
	if raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 600 {
			return n
		}
	}
	return fallback
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	market := strings.TrimSpace(r.URL.Query().Get("market"))
	area := strings.TrimSpace(r.URL.Query().Get("area"))
	selected := strings.TrimSpace(r.URL.Query().Get("selected"))
	limit := parsePageLimit(r.URL.Query().Get("limit"), defaultPageSize)

	cats, err := s.store.ListCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	marketTabs, err := s.store.ListMarketTabs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	parts, total, err := s.store.SearchParts(SearchParams{
		Query:      q,
		GroupSlug:  cat,
		MarketType: market,
		Area:       area,
		Limit:      limit,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	partsTotal, vendorsTotal, physicalTotal := s.store.Stats()

	var selectedPart *PartDetail
	if selected != "" {
		if pd, err := s.store.GetPart(selected); err == nil {
			selectedPart = pd
		} else {
			selected = ""
		}
	}
	if selectedPart == nil && len(parts) > 0 {
		if pd, err := s.store.GetPart(parts[0].Slug); err == nil {
			selectedPart = pd
			selected = parts[0].Slug
		}
	}

	nextLimit := limit + defaultPageSize
	if nextLimit > 600 {
		nextLimit = 600
	}

	base := s.canonicalFor(r, "")
	ld, _ := json.Marshal(map[string]any{
		"@context":    "https://schema.org",
		"@type":       "WebSite",
		"name":        "JiddatDex",
		"url":         base + "/",
		"description": "Karachi & Pakistan electronics, 3D printing, hardware, and local market vendor lookup directory.",
		"potentialAction": map[string]any{
			"@type":       "SearchAction",
			"target":      base + "/?q={search_term_string}",
			"query-input": "required name=search_term_string",
		},
	})

	s.render(w, "home.html", PageData{
		Title:       "JiddatDex — Karachi Parts & Vendor Directory",
		Description: "Find electronics, motors, bearings, extrusions, and hardware across Karachi physical markets (Saddar, Regal, Gul Plaza, Shershah, Korangi) and Pakistani online stores.",
		Canonical:   s.canonicalFor(r, "/"),
		ActiveNav:   "catalog",
		JSONLD:      template.JS(ld),
		Content: HomeData{
			Query:         q,
			GroupSlug:     cat,
			MarketType:    market,
			Area:          area,
			AreaLabel:     marketTabLabel(area),
			Categories:    cats,
			MarketTabs:    marketTabs,
			Parts:         parts,
			SelectedSlug:  selected,
			SelectedPart:  selectedPart,
			TotalMatches:  total,
			LoadedCount:   len(parts),
			HasMore:       len(parts) < total,
			NextLimit:     nextLimit,
			Limit:         limit,
			PartsTotal:    partsTotal,
			VendorsTotal:  vendorsTotal,
			PhysicalTotal: physicalTotal,
		},
	})
}

func (s *Server) handlePartsPartial(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	market := strings.TrimSpace(r.URL.Query().Get("market"))
	area := strings.TrimSpace(r.URL.Query().Get("area"))
	selected := strings.TrimSpace(r.URL.Query().Get("selected"))
	limit := parsePageLimit(r.URL.Query().Get("limit"), defaultPageSize)

	parts, total, err := s.store.SearchParts(SearchParams{
		Query:      q,
		GroupSlug:  cat,
		MarketType: market,
		Area:       area,
		Limit:      limit,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	nextLimit := limit + defaultPageSize
	if nextLimit > 600 {
		nextLimit = 600
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.partial.ExecuteTemplate(w, "part_cards", HomeData{
		Query:        q,
		GroupSlug:    cat,
		MarketType:   market,
		Area:         area,
		AreaLabel:    marketTabLabel(area),
		Parts:        parts,
		SelectedSlug: selected,
		TotalMatches: total,
		LoadedCount:  len(parts),
		HasMore:      len(parts) < total,
		NextLimit:    nextLimit,
		Limit:        limit,
	})
}

func (s *Server) handlePartDetailPartial(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	part, err := s.store.GetPart(slug)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.detailPartial.ExecuteTemplate(w, "part_detail_panel", part)
}

func (s *Server) handlePartDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	part, err := s.store.GetPart(slug)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var offersLD []map[string]any
	for _, o := range part.Offers {
		avail := "https://schema.org/InStock"
		if !o.InStock {
			avail = "https://schema.org/OutOfStock"
		}
		item := map[string]any{
			"@type":         "Offer",
			"priceCurrency": "PKR",
			"availability":  avail,
			"seller": map[string]any{
				"@type": "LocalBusiness",
				"name":  o.VendorName,
				"areaServed": o.MarketArea,
			},
		}
		if o.PricePKR != nil {
			item["price"] = *o.PricePKR
		}
		if o.ProductURL != "" {
			item["url"] = o.ProductURL
		} else if o.WebsiteURL != "" {
			item["url"] = o.WebsiteURL
		}
		offersLD = append(offersLD, item)
	}

	ld, _ := json.Marshal(map[string]any{
		"@context":    "https://schema.org",
		"@type":       "Product",
		"name":        part.Title,
		"sku":         part.PartNumber,
		"category":    part.GroupLabel,
		"description": strings.TrimSpace(part.SpecsSummary + " " + part.LocalMarketName),
		"offers":      offersLD,
	})

	desc := fmt.Sprintf("Where to buy %s (%s) in Karachi & Pakistan across %d seller(s).", part.Title, part.PartNumber, part.OfferCount)
	if part.LocalMarketName != "" {
		desc += " Local market name: " + part.LocalMarketName + "."
	}

	s.render(w, "part_detail.html", PageData{
		Title:       fmt.Sprintf("%s — JiddatDex", part.PartNumber),
		Description: desc,
		Canonical:   s.canonicalFor(r, "/parts/"+url.PathEscape(part.Slug)),
		ActiveNav:   "part-detail",
		JSONLD:      template.JS(ld),
		Content:     part,
	})
}

func (s *Server) handleVendors(w http.ResponseWriter, r *http.Request) {
	market := strings.TrimSpace(r.URL.Query().Get("market"))
	vendors, err := s.store.ListVendors(market)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.render(w, "vendors.html", PageData{
		Title:       "Karachi Markets & Pakistani Vendors — JiddatDex",
		Description: "Directory of physical Karachi markets (Saddar, Regal, Hashoo, Gul Plaza, Shershah, Jail Road, Denso Hall) and Pakistani online electronics stores.",
		Canonical:   s.canonicalFor(r, "/vendors"),
		ActiveNav:   "vendors",
		Content: struct {
			MarketType string
			Vendors    []Vendor
		}{MarketType: market, Vendors: vendors},
	})
}

func (s *Server) handleVendorDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	vendor, parts, err := s.store.GetVendor(id)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ld, _ := json.Marshal(map[string]any{
		"@context":    "https://schema.org",
		"@type":       "LocalBusiness",
		"name":        vendor.Name,
		"description": vendor.Specialty,
		"url":         vendor.WebsiteURL,
		"telephone":   vendor.WhatsApp,
		"address": map[string]any{
			"@type":           "PostalAddress",
			"streetAddress":   vendor.Address,
			"addressLocality": vendor.MarketArea,
			"addressRegion":   vendor.City,
			"addressCountry":  "PK",
		},
	})

	s.render(w, "vendor_detail.html", PageData{
		Title:       fmt.Sprintf("%s — JiddatDex", vendor.Name),
		Description: fmt.Sprintf("%s (%s): %s", vendor.Name, vendor.MarketArea, vendor.Specialty),
		Canonical:   s.canonicalFor(r, "/vendors/"+url.PathEscape(vendor.ID)),
		ActiveNav:   "vendors",
		JSONLD:      template.JS(ld),
		Content:     VendorDetailData{Vendor: vendor, Parts: parts},
	})
}

func (s *Server) handleSubmitGet(w http.ResponseWriter, r *http.Request) {
	cats, _ := s.store.ListCategories()
	s.render(w, "submit.html", PageData{
		Title:       "Submit a Shop or Part — JiddatDex",
		Description: "Contribute a Karachi hardware shop, electronics market vendor, or part listing to JiddatDex.",
		Canonical:   s.canonicalFor(r, "/submit"),
		ActiveNav:   "submit",
		Content: SubmitData{
			Categories: cats,
			Success:    r.URL.Query().Get("ok") == "1",
		},
	})
}

func (s *Server) handleSubmitPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	partName := strings.TrimSpace(r.FormValue("part_name"))
	vendorName := strings.TrimSpace(r.FormValue("vendor_name"))
	cats, _ := s.store.ListCategories()

	if partName == "" || vendorName == "" {
		w.WriteHeader(http.StatusBadRequest)
		s.render(w, "submit.html", PageData{
			Title:     "Submit a Shop or Part — JiddatDex",
			ActiveNav: "submit",
			Content:   SubmitData{Categories: cats, Error: "Part name and vendor/shop name are required."},
		})
		return
	}

	var pricePtr *int
	if ps := strings.TrimSpace(r.FormValue("price_pkr")); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v >= 0 {
			pricePtr = &v
		}
	}
	groupSlug := strings.TrimSpace(r.FormValue("group_slug"))
	if groupSlug == "" {
		groupSlug = "electronics"
	}

	_, err := s.store.CreateSubmission(Submission{
		PartName:        partName,
		LocalMarketName: strings.TrimSpace(r.FormValue("local_market_name")),
		GroupSlug:       groupSlug,
		VendorName:      vendorName,
		MarketArea:      strings.TrimSpace(r.FormValue("market_area")),
		IsPhysical:      r.FormValue("market_type") != "online",
		PricePKR:        pricePtr,
		WhatsApp:        strings.TrimSpace(r.FormValue("whatsapp")),
		MapsURL:         strings.TrimSpace(r.FormValue("maps_url")),
		WebsiteURL:      strings.TrimSpace(r.FormValue("website_url")),
		StudentNotes:    strings.TrimSpace(r.FormValue("student_notes")),
		AddedBy:         strings.TrimSpace(r.FormValue("added_by")),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/submit?ok=1", http.StatusSeeOther)
}

func (s *Server) isAdmin(r *http.Request) bool {
	if s.adminToken == "" {
		return false
	}
	if auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); auth != "" && auth != r.Header.Get("Authorization") {
		if subtle.ConstantTimeCompare([]byte(auth), []byte(s.adminToken)) == 1 {
			return true
		}
	}
	if c, err := r.Cookie("jiddatdex_admin"); err == nil {
		if subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.adminToken)) == 1 {
			return true
		}
	}
	return false
}

func (s *Server) handleAdminGet(w http.ResponseWriter, r *http.Request) {
	data := AdminData{TokenUnset: s.adminToken == ""}
	if s.isAdmin(r) {
		data.Authorized = true
		subs, err := s.store.ListSubmissions("")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data.Submissions = subs
	}
	s.render(w, "admin.html", PageData{
		Title:     "Admin Review — JiddatDex",
		ActiveNav: "admin",
		Content:   data,
	})
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	tok := r.FormValue("token")
	if s.adminToken == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(s.adminToken)) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		s.render(w, "admin.html", PageData{
			Title:   "Admin Review — JiddatDex",
			Content: AdminData{TokenUnset: s.adminToken == "", Error: "Invalid admin token."},
		})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "jiddatdex_admin",
		Value:    s.adminToken,
		Path:     "/admin",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7,
	})
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Server) handleAdminModerate(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	_ = r.ParseForm()
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid submission id", http.StatusBadRequest)
		return
	}
	approve := r.FormValue("action") == "approve"
	if err := s.store.ModerateSubmission(id, approve); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// --- AI / LLM & Search Engine Endpoints ---

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	base := s.canonicalFor(r, "")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, `User-agent: *
Allow: /
Disallow: /admin

User-agent: GPTBot
Allow: /

User-agent: OAI-SearchBot
Allow: /

User-agent: ClaudeBot
Allow: /

User-agent: PerplexityBot
Allow: /

User-agent: Google-Extended
Allow: /

Sitemap: %s/sitemap.xml
# LLM Directory Index: %s/llms.txt
# Complete LLM Catalog: %s/llms-full.txt
`, base, base, base)
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	base := s.canonicalFor(r, "")
	parts, _, err := s.store.SearchParts(SearchParams{Limit: 600})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	vendors, err := s.store.ListVendors("")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	today := time.Now().Format("2006-01-02")
	addURL := func(path string) {
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc><lastmod>%s</lastmod></url>\n", base, path, today)
	}
	addURL("/")
	addURL("/projects")
	addURL("/vendors")
	addURL("/submit")
	addURL("/llms.txt")
	if projs, err := ListProjectSummaries(); err == nil {
		for _, pr := range projs {
			addURL("/projects/" + url.PathEscape(pr.Slug))
		}
	}
	for _, c := range categoryOrder {
		addURL("/?category=" + c.Slug)
	}
	for _, v := range vendors {
		addURL("/vendors/" + url.PathEscape(v.ID))
	}
	for _, p := range parts {
		addURL("/parts/" + url.PathEscape(p.Slug))
	}
	b.WriteString("</urlset>\n")

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) handleLLMsTxt(w http.ResponseWriter, r *http.Request) {
	base := s.canonicalFor(r, "")
	partsCount, vendorsCount, physCount := s.store.Stats()
	cats, _ := s.store.ListCategories()

	var b strings.Builder
	fmt.Fprintf(&b, "# JiddatDex\n\n")
	fmt.Fprintf(&b, "> Karachi & Pakistan electronics, 3D printing, mechanical hardware, and local market parts & vendor directory (%d parts across %d vendors, including %d physical Karachi shops/markets).\n\n", partsCount, vendorsCount, physCount)
	fmt.Fprintf(&b, "**Price Disclaimer:** Prices in Karachi physical markets and Pakistani online stores fluctuate frequently. All listed PKR prices are for reference only—check each listing's `surveyed_date` and confirm current pricing with the vendor.\n\n")
	fmt.Fprintf(&b, "## Key Endpoints\n")
	fmt.Fprintf(&b, "- [Catalog & Search](%s/): Browse and search parts by part number, Karachi local market name (Urdu/street terms), category, or vendor.\n", base)
	fmt.Fprintf(&b, "- [Projects & Auto-BOM](%s/projects): Project bills of materials auto-priced from live JiddatDex listings with 10%%/yr inflation and 2.5%% safety margin.\n", base)
	fmt.Fprintf(&b, "- [Karachi Markets & Vendors](%s/vendors): Directory of physical Karachi shops (Saddar, Regal, Hashoo, Gul Plaza, Shershah, Jail Road, Denso Hall) and Pakistani online stores.\n", base)
	fmt.Fprintf(&b, "- [Full Markdown Catalog for LLMs](%s/llms-full.txt): Complete list of vendors, local market aliases, PKR prices, WhatsApp numbers, and Google Maps links.\n", base)
	fmt.Fprintf(&b, "- [JSON API — Parts](%s/api/parts): Searchable JSON (`?q=`, `?category=`, `?market=physical|online`, `?area=saddar|regal|gul-plaza|shershah|korangi|other`, `?limit=`, `?offset=`).\n", base)
	fmt.Fprintf(&b, "- [JSON API — Vendors](%s/api/vendors): Full vendor directory in JSON.\n", base)
	fmt.Fprintf(&b, "- [JSON API — Projects](%s/api/projects): Project list and live computed BOMs (`/api/projects/{slug}?seller=all|physical|online`).\n", base)
	fmt.Fprintf(&b, "- [Submit a Shop or Part](%s/submit): Community contribution form.\n\n", base)
	fmt.Fprintf(&b, "## Categories\n")
	for _, c := range cats {
		fmt.Fprintf(&b, "- [%s](%s/?category=%s) (%d parts)\n", c.Label, base, c.Slug, c.Count)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) handleLLMsFullTxt(w http.ResponseWriter, r *http.Request) {
	base := s.canonicalFor(r, "")
	vendors, _ := s.store.ListVendors("")
	parts, _, _ := s.store.SearchParts(SearchParams{Limit: 600})

	var b strings.Builder
	b.WriteString("# JiddatDex — Complete Karachi & Pakistan Parts & Vendor Index\n\n")
	b.WriteString("> **Price Disclaimer:** Prices fluctuate frequently in Karachi markets and online stores. All PKR prices are reference figures—check each listing's reference date before visiting.\n\n")
	b.WriteString("## Physical Karachi Markets & Pakistani Online Vendors\n\n")
	for _, v := range vendors {
		kind := "Online PK"
		if v.IsPhysical {
			kind = "Physical Karachi"
		}
		verTag := ""
		if v.Verified {
			verTag = " [Verified]"
		}
		fmt.Fprintf(&b, "- **%s**%s (%s — %s) | URL: %s/vendors/%s", v.Name, verTag, kind, v.MarketArea, base, v.ID)
		if v.Address != "" {
			fmt.Fprintf(&b, " | Address: %s", v.Address)
		}
		if v.ContactName != "" {
			fmt.Fprintf(&b, " | Contact: %s", v.ContactName)
		}
		if v.WhatsApp != "" {
			fmt.Fprintf(&b, " | WhatsApp: %s", v.WhatsApp)
		}
		if v.WebsiteURL != "" {
			fmt.Fprintf(&b, " | Site: %s", v.WebsiteURL)
		}
		if v.MapsURL != "" {
			fmt.Fprintf(&b, " | Maps: %s", v.MapsURL)
		}
		if v.AddedBy != "" {
			fmt.Fprintf(&b, " | Added by: %s", v.AddedBy)
		}
		if v.StudentNotes != "" {
			fmt.Fprintf(&b, " | Note: %s", v.StudentNotes)
		}
		if v.ReviewText != "" {
			fmt.Fprintf(&b, " | Review: %s", v.ReviewText)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n## Parts Index\n\n")
	for _, p := range parts {
		price := formatPartPrice(p.MinPricePKR, p.MaxPricePKR, p.AllOutOfStock, true)
		fmt.Fprintf(&b, "- **%s** (%s) [%s] — %s | %s | %d seller(s) | %s/parts/%s",
			p.PartNumber, p.Title, p.GroupLabel, price, p.MarketBadge, p.OfferCount, base, p.Slug)
		if p.LocalMarketName != "" {
			fmt.Fprintf(&b, " | Karachi ask-for: %s", p.LocalMarketName)
		}
		b.WriteString("\n")
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

// --- JSON API ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleAPIParts(w http.ResponseWriter, r *http.Request) {
	limit := parsePageLimit(r.URL.Query().Get("limit"), 100)
	offset := 0
	if os := r.URL.Query().Get("offset"); os != "" {
		if n, err := strconv.Atoi(os); err == nil && n >= 0 {
			offset = n
		}
	}
	parts, total, err := s.store.SearchParts(SearchParams{
		Query:      strings.TrimSpace(r.URL.Query().Get("q")),
		GroupSlug:  strings.TrimSpace(r.URL.Query().Get("category")),
		MarketType: strings.TrimSpace(r.URL.Query().Get("market")),
		Area:       strings.TrimSpace(r.URL.Query().Get("area")),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total": total,
		"count": len(parts),
		"parts": parts,
	})
}

func (s *Server) handleAPIPartDetail(w http.ResponseWriter, r *http.Request) {
	part, err := s.store.GetPart(r.PathValue("slug"))
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "part not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, part)
}

func (s *Server) handleAPIVendors(w http.ResponseWriter, r *http.Request) {
	vendors, err := s.store.ListVendors(strings.TrimSpace(r.URL.Query().Get("market")))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   len(vendors),
		"vendors": vendors,
	})
}

func (s *Server) handleAPIVendorDetail(w http.ResponseWriter, r *http.Request) {
	vendor, parts, err := s.store.GetVendor(r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "vendor not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"vendor": vendor,
		"parts":  parts,
	})
}

func (s *Server) handleAPICategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.store.ListCategories()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

type ProjectsPageData struct {
	Projects []ProjectSummary
	Active   *ComputedProjectBOM
}

func (s *Server) renderProjectPage(w http.ResponseWriter, r *http.Request, slug string) {
	summaries, err := ListProjectSummaries()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if slug == "" && len(summaries) > 0 {
		slug = summaries[0].Slug
	}
	seller := strings.TrimSpace(r.URL.Query().Get("seller"))

	var active *ComputedProjectBOM
	if slug != "" {
		bom, err := s.store.BuildProjectBOM(slug, seller, time.Now())
		if err != nil {
			http.NotFound(w, r)
			return
		}
		active = bom
	}

	title := "Projects & Auto-BOM — JiddatDex"
	desc := "Auto-generated bills of materials priced from live Karachi & Pakistani vendor data with 10%/yr compound inflation and a 2.5% safety margin."
	canon := s.canonicalFor(r, "/projects")
	var ld template.JS
	if active != nil {
		title = fmt.Sprintf("%s BOM — JiddatDex", active.Name)
		desc = active.Description
		canon = s.canonicalFor(r, "/projects/"+url.PathEscape(active.Slug))
		rawLD, _ := json.Marshal(map[string]any{
			"@context":    "https://schema.org",
			"@type":       "TechArticle",
			"name":        active.DisplayTitle,
			"description": active.Description,
			"url":         canon,
		})
		ld = template.JS(rawLD)
	}

	s.render(w, "projects.html", PageData{
		Title:       title,
		Description: desc,
		Canonical:   canon,
		ActiveNav:   "projects",
		JSONLD:      ld,
		Content: ProjectsPageData{
			Projects: summaries,
			Active:   active,
		},
	})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	s.renderProjectPage(w, r, strings.TrimSpace(r.URL.Query().Get("p")))
}

func (s *Server) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	s.renderProjectPage(w, r, r.PathValue("slug"))
}

func (s *Server) handleAPIProjects(w http.ResponseWriter, r *http.Request) {
	summaries, err := ListProjectSummaries()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":    len(summaries),
		"projects": summaries,
	})
}

func (s *Server) handleAPIProjectDetail(w http.ResponseWriter, r *http.Request) {
	bom, err := s.store.BuildProjectBOM(r.PathValue("slug"), strings.TrimSpace(r.URL.Query().Get("seller")), time.Now())
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, bom)
}

func categoryIconSVG(slug string) template.HTML {
	var paths string
	switch slug {
	case "motors":
		paths = `<circle cx="12" cy="12" r="3"/><path d="M12 2v3m0 14v3M4.93 4.93l2.12 2.12m9.9 9.9 2.12 2.12M2 12h3m14 0h3M4.93 19.07l2.12-2.12m9.9-9.9 2.12-2.12"/>`
	case "bearings_hardware":
		paths = `<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3.5"/><circle cx="12" cy="5.75" r="1"/><circle cx="12" cy="18.25" r="1"/><circle cx="5.75" cy="12" r="1"/><circle cx="18.25" cy="12" r="1"/>`
	case "extrusions_frame":
		paths = `<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18M15 3v18M3 9h18M3 15h18"/>`
	case "wiring_power":
		paths = `<path d="M13 2 4 14h7l-1 8 9-12h-7l1-8z"/>`
	case "printing_toolhead":
		paths = `<path d="M7 3h10v6l-3 5h-4L7 9V3z"/><path d="M10 14l2 4 2-4"/><path d="M4 21h16"/>`
	case "pcb_tools":
		paths = `<path d="M14.7 6.3a4 4 0 0 0-5.4 5.4l-5.6 5.6a1.5 1.5 0 1 0 2.1 2.1l5.6-5.6a4 4 0 0 0 5.4-5.4l-2.3 2.3-2.1-2.1 2.3-2.3z"/>`
	case "fabrication":
		paths = `<path d="M12 3v8m0 0-3 3m3-3 3 3M4 17h16M6 21h12"/>`
	default: // electronics
		paths = `<rect x="6" y="6" width="12" height="12" rx="1.5"/><path d="M9 2v4m6-4v4M9 18v4m6-4v4M2 9h4m-4 6h4M18 9h4m-4 6h4"/>`
	}
	return template.HTML(`<svg class="cat-svg" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + paths + `</svg>`)
}

func difficultyWrenchesSVG(level int) template.HTML {
	level = clampDifficulty(level)
	label := difficultyLabel(level)
	var b strings.Builder
	fmt.Fprintf(&b, `<span class="diff-wrenches diff-lvl-%d" role="img" aria-label="Difficulty %d of 5: %s">`, level, level, label)
	for i := 1; i <= 5; i++ {
		cls := "wrench-empty"
		if i <= level {
			cls = "wrench-filled"
		}
		fmt.Fprintf(&b, `<svg class="wrench-svg %s" viewBox="0 0 24 24" width="13" height="13" fill="currentColor" stroke="none" aria-hidden="true"><path d="M21.7 6.3a1 1 0 0 0-1.4 0l-2.6 2.6-2.6-2.6 2.6-2.6a1 1 0 0 0 0-1.4 6 6 0 0 0-7.6 7.5L3.3 16.6a2.1 2.1 0 1 0 3 3l6.8-6.8a6 6 0 0 0 7.5-7.6z"/></svg>`, cls)
	}
	b.WriteString(`</span>`)
	return template.HTML(b.String())
}
