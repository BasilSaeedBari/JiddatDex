package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	logoMaxBytes   = 256 * 1024
	logoCacheTTL   = 30 * 24 * time.Hour
	logoFailTTL    = 24 * time.Hour
	logoFetchLimit = 64 * 1024
)

var (
	linkTagRe  = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	relAttrRe  = regexp.MustCompile(`(?i)\brel\s*=\s*["']([^"']+)["']`)
	hrefAttrRe = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']+)["']`)
)

type logoFetcher struct {
	client *http.Client
	mu     sync.Mutex
	inUse  map[string]bool
}

func newLogoFetcher() *logoFetcher {
	return &logoFetcher{
		client: &http.Client{Timeout: 4 * time.Second},
		inUse:  make(map[string]bool),
	}
}

func (s *Store) GetCachedLogo(vendorID string) (contentType string, data []byte, fetchedAt time.Time, ok bool) {
	var ts string
	err := s.db.QueryRow(`SELECT content_type, data, fetched_at FROM logo_cache WHERE vendor_id = ?`, vendorID).
		Scan(&contentType, &data, &ts)
	if err != nil {
		return "", nil, time.Time{}, false
	}
	t, _ := time.Parse(time.RFC3339, ts)
	return contentType, data, t, true
}

func (s *Store) SaveCachedLogo(vendorID, contentType string, data []byte, sourceURL string) error {
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO logo_cache (vendor_id, content_type, data, source_url, fetched_at)
		VALUES (?, ?, ?, ?, ?)`,
		vendorID, contentType, data, sourceURL, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func (f *logoFetcher) fetchForWebsite(websiteURL string) (string, []byte, string, bool) {
	base, err := url.Parse(strings.TrimSpace(websiteURL))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return "", nil, "", false
	}

	candidates := f.discoverIconURLs(base)
	candidates = append(candidates,
		fmt.Sprintf("%s://%s/favicon.ico", base.Scheme, base.Host),
		"https://www.google.com/s2/favicons?sz=64&domain="+url.QueryEscape(base.Hostname()),
	)

	seen := map[string]bool{}
	for _, u := range candidates {
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		ct, data, ok := f.downloadImage(u)
		if ok {
			return ct, data, u, true
		}
	}
	return "", nil, "", false
}

func (f *logoFetcher) discoverIconURLs(base *url.URL) []string {
	req, err := http.NewRequest("GET", base.String(), nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "JiddatDex/1.0 (+https://jiddatdex.basilsaeedbari.com)")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, logoFetchLimit))
	if err != nil {
		return nil
	}

	var urls []string
	for _, tag := range linkTagRe.FindAllString(string(body), 30) {
		relM := relAttrRe.FindStringSubmatch(tag)
		hrefM := hrefAttrRe.FindStringSubmatch(tag)
		if len(relM) < 2 || len(hrefM) < 2 {
			continue
		}
		rel := strings.ToLower(relM[1])
		if !strings.Contains(rel, "icon") {
			continue
		}
		ref, err := url.Parse(strings.TrimSpace(hrefM[1]))
		if err != nil {
			continue
		}
		resolved := base.ResolveReference(ref)
		if resolved.Scheme == "http" || resolved.Scheme == "https" {
			urls = append(urls, resolved.String())
		}
	}
	return urls
}

func (f *logoFetcher) downloadImage(target string) (string, []byte, bool) {
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", nil, false
	}
	req.Header.Set("User-Agent", "JiddatDex/1.0 (+https://jiddatdex.basilsaeedbari.com)")
	resp, err := f.client.Do(req)
	if err != nil {
		return "", nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", nil, false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, logoMaxBytes+1))
	if err != nil || len(data) == 0 || len(data) > logoMaxBytes {
		return "", nil, false
	}

	ct := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if ct == "" || ct == "application/octet-stream" {
		ct = http.DetectContentType(data)
	}
	// Accept standard raster images, ICO, and SVG
	isSVG := strings.Contains(ct, "svg") || bytes.Contains(bytes.ToLower(data[:min(256, len(data))]), []byte("<svg"))
	if isSVG {
		return "image/svg+xml", data, true
	}
	if strings.HasPrefix(ct, "image/") {
		return ct, data, true
	}
	return "", nil, false
}

func monogramSVG(name string, isPhysical bool) []byte {
	words := strings.Fields(name)
	var initials string
	for _, w := range words {
		for _, r := range w {
			if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				initials += strings.ToUpper(string(r))
				break
			}
		}
		if len(initials) == 2 {
			break
		}
	}
	if initials == "" {
		initials = "JD"
	}
	bg, fg := "#eff6ff", "#1e40af"
	if isPhysical {
		bg, fg = "#ecfdf3", "#166534"
	}
	return []byte(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40" width="40" height="40"><rect width="40" height="40" rx="8" fill="%s"/><text x="50%%" y="54%%" dominant-baseline="middle" text-anchor="middle" fill="%s" font-family="system-ui,sans-serif" font-size="15" font-weight="700">%s</text></svg>`,
		bg, fg, html.EscapeString(initials),
	))
}

// mapsEmbedURL returns a free, API-keyless Google Maps iframe embed URL for physical Karachi shops.
func mapsEmbedURL(name, address, marketArea, city string, isPhysical bool) string {
	if !isPhysical {
		return ""
	}
	q := strings.TrimSpace(address)
	if q == "" {
		parts := []string{}
		if name != "" {
			parts = append(parts, name)
		}
		if marketArea != "" && marketArea != "Online PK" {
			parts = append(parts, marketArea)
		}
		if city != "" {
			parts = append(parts, city)
		} else {
			parts = append(parts, "Karachi, Pakistan")
		}
		q = strings.Join(parts, ", ")
	}
	if q == "" {
		return ""
	}
	return "https://maps.google.com/maps?q=" + url.QueryEscape(q) + "&t=&z=16&ie=UTF8&iwloc=&output=embed"
}

func (s *Server) handleVendorLogo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var name, website string
	var isPhys int
	err := s.store.db.QueryRow(`SELECT name, website_url, is_physical FROM vendors WHERE id = ?`, id).
		Scan(&name, &website, &isPhys)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Serve cached logo if fresh
	if ct, data, fetchedAt, ok := s.store.GetCachedLogo(id); ok {
		ttl := logoCacheTTL
		if len(data) == 0 {
			ttl = logoFailTTL
		}
		if time.Since(fetchedAt) < ttl {
			if len(data) > 0 {
				w.Header().Set("Content-Type", ct)
				w.Header().Set("Cache-Control", "public, max-age=604800")
				_, _ = w.Write(data)
				return
			}
			serveMonogram(w, name, isPhys == 1)
			return
		}
	}

	// Fetch & cache if vendor has a website and remote fetch is enabled
	if website != "" && !s.disableRemoteLogoFetch {
		ct, data, src, ok := s.logos.fetchForWebsite(website)
		if ok {
			_ = s.store.SaveCachedLogo(id, ct, data, src)
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Cache-Control", "public, max-age=604800")
			_, _ = w.Write(data)
			return
		}
		// Cache negative lookup for 24h so we don't repeatedly stall on unreachable sites
		_ = s.store.SaveCachedLogo(id, "", nil, website)
	}

	serveMonogram(w, name, isPhys == 1)
}

func serveMonogram(w http.ResponseWriter, name string, isPhysical bool) {
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(monogramSVG(name, isPhysical))
}
