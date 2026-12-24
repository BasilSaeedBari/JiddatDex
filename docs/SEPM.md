# Software Engineering & Project Management (SEPM) Documentation — JiddatDex

**Version:** 2.0 (Post-UI Redesign)  
**Date:** 2026-12-24  
**Repository:** `https://github.com/BasilSaeedBari/JiddatDex`  
**Live URLs:** `https://jiddatdex.basilsaeedbari.com` · `https://dex.basilsaeedbari.com`  
**License:** MIT

---

## 1. Project Charter & Scope

### 1.1 Problem Statement
Engineering students, 3D-printer builders, and robotics makers in Karachi source hardware across two fragmented channels: physical Karachi markets (Saddar, Cooperative/Hashoo Market, Regal, Gul Plaza, Shershah, Katchi Gali, Denso Hall, Jail Road, Korangi Industrial Area) and Pakistani online electronics stores. Street vendors frequently use local Urdu/market terminology rather than datasheet part numbers (e.g., *"Jali wali supply"*, *"Relimate"*, *"M3 Paich"*), causing wasted trips, inconsistent pricing, and lost institutional knowledge between student cohorts.

### 1.2 Project Objectives
1. Provide a fast (<200ms), zero-bloat web directory uniting physical Karachi shops and online PK electronics stores.
2. Enable instant search across part numbers, titles, Karachi local market names, categories, and market areas.
3. Preserve provenance, trust, and price realism via contributor attribution (`added_by`), verified badges, reference dates (`surveyed_date`), and explicit price-fluctuation disclaimers.
4. Make the entire catalog natively discoverable and parsable by search engines and AI/LLM agents (`/robots.txt`, `/sitemap.xml`, `/llms.txt`, `/llms-full.txt`, Schema.org JSON-LD, read-only JSON API).
5. Support zero-cost self-hosting as a single static Go binary + embedded SQLite database inside Docker, easily forkable for other Pakistani cities or universities.

### 1.3 Stakeholders
| Stakeholder | Role / Need |
| :--- | :--- |
| **Karachi Engineering Students & Makers** | Primary end-users; fast mobile/desktop lookup, WhatsApp & Google Maps navigation. |
| **Maintainer (`Basil Saeed Bari - Jiddat3d`)** | Curates verified Karachi shops, approves `/admin` submissions, manages deployments. |
| **Community Contributors** | Submit new shops/parts via `/submit` or GitHub PRs with attribution. |
| **AI Assistants & Search Crawlers** | Consume SSR HTML, JSON-LD, `/llms.txt`, `/sitemap.xml`, and `/api/*`. |

---

## 2. Software Requirements Specification (SRS)

### 2.1 Functional Requirements
- **FR-1 Normalized Instant Search:** Match part numbers, product titles, Karachi local terms, categories, vendors, addresses, and contact names while ignoring case, spaces, and hyphens.
- **FR-2 Market & Seller Filtering:** Filter by market tabs (`Saddar`, `Regal`, `Gul Plaza`, `Shershah`, `Korangi`, `Other`), seller type (`All`, `Physical Karachi`, `Online PK`), and 8 top-level categories.
- **FR-3 Two-Level / Three-Tier Navigation:**
  - Desktop (`1100px+`): 3-column workspace (left filter rail, sticky-header table, sticky right detail panel via `/partials/part-detail/{slug}`).
  - Tablet (`700–1099px`): Compact filter dropdowns + slide-in detail drawer.
  - Mobile (`<700px`): Sticky header, horizontal market tabs, list rows, and dedicated `/parts/{slug}` detail page with full-width WhatsApp & Directions buttons.
- **FR-4 Pricing & Stock Integrity:** Aggregate min/max PKR ranges from in-stock priced offers only; display `Ask price` (POR) or `Out of stock` accurately; always show `surveyed_date` and fluctuation disclaimer.
- **FR-5 Vendor Directory & Profiles:** Dedicated `/vendors` and `/vendors/{id}` pages with street address, contacts, verified badge, buyer photo reviews, server-cached vendor logos (`/vendors/{id}/logo`), and free embedded Google Maps.
- **FR-6 Community Submissions & Moderation:** `/submit` stores pending entries in SQLite; `/admin` (protected by `ADMIN_TOKEN`) approves (promoting to live `vendors`, `parts`, `listings`) or rejects submissions.
- **FR-7 Part Media & Sprite System:** 6×6 isometric WebP sprite sheet (`icons.go`) with category SVG fallbacks, plus live disk overrides in `PARTS_MEDIA_DIR` (`photos/` and `drawings/`).
- **FR-8 AI & SEO Endpoints:** Serve `/robots.txt`, `/sitemap.xml`, `/llms.txt`, `/llms-full.txt`, Schema.org JSON-LD, and CORS-enabled `/api/parts`, `/api/vendors`, `/api/categories`.
- **FR-9 Repeatable Data Ingestion:** Normalize raw receipts/spreadsheets from `Raw_Data_Dumb/` via `scripts/ingest_raw_data.py` into `data/*.json` & `data/*.csv`, then clear `Raw_Data_Dumb/`.

### 2.2 Non-Functional Requirements
- **NFR-1 Performance:** Zero-build frontend; self-hosted `.woff2` fonts; immutable-cached WebP sprites; SQLite WAL mode with indexed lookups.
- **NFR-2 Portability & Persistence:** Single static `CGO_ENABLED=0` Go binary; SQLite persisted on Docker volume `jiddatdex_data` (`/app/data/jiddatdex.db`) so container updates never wipe community data.
- **NFR-3 Accessibility:** Semantic HTML5 landmarks, keyboard focus rings, high-contrast light workshop theme, `aria-hidden` decorative thumbnails, `46px` mobile touch targets.
- **NFR-4 Security:** Constant-time `ADMIN_TOKEN` comparison (`crypto/subtle`), `HttpOnly`/`SameSite=Lax` admin cookie, bounded logo fetch (`4s` timeout, `256 KB` max, MIME validation), parameterized SQL queries.

---

## 3. System Architecture

```mermaid
flowchart LR
  User["Browser / Mobile / LLM Crawler"] --> Caddy["Caddy Reverse Proxy (proxy-net)"]
  Caddy --> App["Go HTTP Server (:8090)"]
  App --> Templates["html/template SSR + Partials"]
  App --> Static["Embedded Static Assets (CSS, JS, Fonts, WebP Sprites)"]
  App --> API["JSON API + /llms.txt + /sitemap.xml + /robots.txt"]
  App --> Logo["logo.go (Lazy Icon Fetcher + Cache)"]
  App --> DB["SQLite (modernc.org/sqlite, WAL)"]
  DB --> Vol[("Docker Volume: jiddatdex_data")]
```

### Codebase Module Map
| File / Directory | Responsibility |
| :--- | :--- |
| `main.go` | Entry point, env config (`PORT`, `DB_PATH`, `ADMIN_TOKEN`, `BASE_URL`, `PARTS_MEDIA_DIR`), embedded FS wiring, HTTP server startup. |
| `db.go` | SQLite schema, idempotent `ALTER TABLE` migrations, `syncSeed()` from embedded `data/*.json`, normalized search, market-tab grouping, submission moderation. |
| `handlers.go` | SSR page handlers, HTMX/fetch partials (`/partials/parts`, `/partials/part-detail/{slug}`), JSON API, `/robots.txt`, `/sitemap.xml`, `/llms.txt`, `/llms-full.txt`, media serving. |
| `icons.go` | 6×6 isometric sprite cell mapping (`spriteOrder`), part-to-icon derivation rules, manual overrides (`partIconOverrides`), category SVG fallbacks. |
| `logo.go` | Vendor logo discovery (`<link rel="icon">`, `/favicon.ico`, fallback), SQLite `logo_cache` (30d TTL / 24h negative TTL), SVG monogram generator, free Google Maps embed URL builder. |
| `web/templates/` | Semantic SSR HTML templates (`layout.html`, `home.html`, `part_cards.html`, `part_detail.html`, `part_detail_panel.html`, `vendors.html`, `vendor_detail.html`, `submit.html`, `admin.html`). |
| `web/static/` | `style.css`, `app.js`, self-hosted `Barlow Condensed` & `IBM Plex Sans` `.woff2` fonts, hashed WebP sprites, PWA manifest/icons, buyer review photos. |
| `scripts/ingest_raw_data.py` | Idempotent Python ETL script merging curated/raw vendor & receipt data into `data/*.json` and `data/*.csv`. |

---

## 4. Database Schema & Persistence

Five relational tables in SQLite (`WAL` mode, `foreign_keys=ON`, `busy_timeout=5000`):
1. **`vendors`**: `id (PK)`, `name`, `website_url`, `city`, `market_area`, `address`, `store_type`, `is_physical`, `verified`, `added_by`, `whatsapp`, `contact_name`, `maps_url`, `specialty`, `student_notes`, `review_text`, `review_image`.
2. **`parts`**: `slug (PK)`, `part_number`, `title`, `local_market_name`, `group_slug`, `group_label`, `category_slug`, `category_label`, `item_type`, `mounting_type`, `package`, `specs_summary`.
3. **`listings`**: `id (PK)`, `part_slug (FK)`, `vendor_id (FK)`, `price_pkr`, `price_type`, `condition`, `in_stock`, `product_url`, `notes`, `added_by`, `surveyed_date`.
4. **`submissions`**: `id (PK)`, `part_name`, `local_market_name`, `group_slug`, `vendor_name`, `market_area`, `is_physical`, `price_pkr`, `whatsapp`, `maps_url`, `website_url`, `student_notes`, `added_by`, `status`, `created_at`.
5. **`logo_cache`**: `vendor_id (PK)`, `content_type`, `data (BLOB)`, `source_url`, `fetched_at`.

**Persistence Guarantee:** Seeded rows use `JDEX-*` IDs and are synced idempotently on startup (`syncSeed()`). Community submissions (`submissions`) and approved community listings (`COMM-*`) are never overwritten or deleted on image redeploy as long as the `jiddatdex_data` Docker volume is preserved.

---

## 5. Verification, Testing & QA Strategy

- **Automated Go Tests (`main_test.go`):** Covers SQLite seeding, normalized & Karachi local-term search, market-tab filtering, pricing/stock edge cases, SSR + JSON-LD rendering, AI/SEO endpoints (`/robots.txt`, `/sitemap.xml`, `/llms.txt`, `/llms-full.txt`, `/api/*`), community submission → `ADMIN_TOKEN` approval workflow, and vendor logo caching + Google Maps embed generation.
- **Static UI Craft Checks:** Verified with Impeccable mechanical detector (`impeccable detect`) and browser rendering checks across desktop (`1440px`) and mobile (`390px`).
- **Data Completeness Tracking:** `data/missing_data.csv` surfaces physical shops missing street addresses/WhatsApp and parts missing Karachi local terms for prioritized community follow-up.

---

## 6. CI/CD, Deployment & Maintenance

- **Build:** Multi-stage `Dockerfile` (`golang:1.26-alpine` → `alpine:3.21`, `CGO_ENABLED=0`, static binary).
- **CI/CD:** `.github/workflows/docker-publish.yml` builds and pushes `ghcr.io/basilsaeedbari/jiddatdex:main` on every push to `main`.
- **Production:** Portainer stack using `docker-compose.yml` attached to external `proxy-net` with Caddy auto-HTTPS labels for `jiddatdex.basilsaeedbari.com` and `dex.basilsaeedbari.com`.
- **Data Cycle:** Drop receipts/cards/spreadsheets into `Raw_Data_Dumb/` → extract & normalize via `scripts/ingest_raw_data.py` → clear `Raw_Data_Dumb/` → run `go test ./...` → push to `main` → re-pull in Portainer.

---

## 7. Risk Register

| Risk | Likelihood | Impact | Mitigation |
| :--- | :---: | :---: | :--- |
| Karachi market price volatility | High | Medium | Display `surveyed_date` (*Last checked*) on every offer + explicit reference-pricing disclaimer. |
| Volume deletion / server migration data loss | Low | High | Periodically back up `/app/data/jiddatdex.db` from `jiddatdex_data` volume; merge approved community entries into `data/*.json`. |
| Slow/unreachable vendor websites blocking logo fetch | Medium | Low | `4s` HTTP timeout, `256 KB` cap, 24h negative cache in `logo_cache`, instant SVG monogram fallback. |
| Outdated or invalid WhatsApp numbers | Medium | Low | Validate Pakistani number length before rendering `wa.me` links; track gaps in `data/missing_data.csv`. |
