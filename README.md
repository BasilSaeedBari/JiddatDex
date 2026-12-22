# <img src="assets/logo-mark-inverted.svg" alt="" width="34" height="34" align="absmiddle"> JiddatDex

**A lightweight, self-hosted Karachi parts & vendor lookup directory built for engineering students, makers, and robotics/3D-printing teams.**

Live deployment: `https://jiddatdex.basilsaeedbari.com` · `https://dex.basilsaeedbari.com`

| Overview | Why Karachi Needed This | Roadmap & Ideation |
| :---: | :---: | :---: |
| ![JiddatDex Overview](assets/jiddatdex_cover.jpg) | ![Why Karachi Needed This](assets/jiddatdex_karachi_markets.jpg) | ![Roadmap and Ideation](assets/jiddatdex_roadmap_ideation.jpg) |

## Redesigned Directory UI

Fast, flat, high-contrast light-theme catalog inspired by workshop reference manuals — thin solid rules, `3px` corners, self-hosted **Barlow Condensed** + **IBM Plex Sans**, tabular PKR prices, and an embedded 6×6 isometric part sprite sheet (`mix-blend-mode: multiply` over `#F7F8F6` and `#F4C20D` selection rows).

| Desktop (1440px) | Mobile List (390px) | Mobile Detail (390px) |
| :---: | :---: | :---: |
| ![JiddatDex Desktop UI](assets/screenshot-desktop.png) | ![JiddatDex Mobile Catalog](assets/screenshot-mobile-list.png) | ![JiddatDex Mobile Part Detail](assets/screenshot-mobile-detail.png) |

---

## Why JiddatDex Exists

If you've ever built a final-year project, 3D printer, PCB, or robotics rig in Karachi, you know the pain: half the parts you need live in physical markets like **Saddar, Regal, Hashoo / Cooperative Market, Gul Plaza, Shershah, Katchi Gali, Denso Hall, Jail Road, and Korangi Industrial Area**, while the other half are scattered across Pakistani online stores.

Worse, local shopkeepers rarely know datasheet names—you don't ask for a *"12V 30A SMPS"* or *"JST-XH 2.54mm connector"*, you ask for a **"Jali wali supply"** or **"Relimate connector"**. Students waste hours walking in circles, calling dead numbers, or digging through old WhatsApp chats and spreadsheets.

**JiddatDex** turns that tribal knowledge into a fast, searchable, zero-bloat directory:
- **Normalized instant search:** Matches part numbers, titles, local market terms, markets, and sellers while ignoring case, spaces, and hyphens (e.g. searching `"lm 8uu"` finds `LM8UU`).
- **Market tabs + seller switch:** Physical Karachi markets grouped into **Saddar, Regal, Gul Plaza, Shershah, Korangi, and Other** (multi-area shops like `Regal / Saddar` appear under both tabs, and detail views show the exact `market_area`), paired with an **All sellers / Physical Karachi / Online PK** switch.
- **Responsive three-tier layout:**
  - **Desktop (`1100px+`):** 3-column workspace with left filter rail, sticky-header table (`48px` sprites), and sticky self-scrolling right detail panel.
  - **Tablet (`700–1099px`):** Collapsed `Category` / `Sellers` dropdowns with a slide-in right detail drawer.
  - **Mobile (`<700px`):** Compact sticky green header, horizontally scrolling market tabs, dropdowns, wrapping list rows (`56px` sprites), and full-page `/parts/{slug}` detail view with `46px` full-width **WhatsApp** and **Directions** buttons and back-button filter/scroll restoration.
- **Consistent pricing rules:** Ranges aggregate **in-stock, priced** offers only. Parts with only price-on-request listings show **Ask price**; parts where all offers are out of stock show **Out of stock**. Every seller remains listed and clearly tagged in detail views.
- **Zero-detour shopping:** Every part view lists sellers with PKR reference prices, `surveyed_date` (*Last checked*), exact market area, street addresses, lazy-loaded **Google Maps** embeds (free, no API key), **Directions** links (`maps_url`), pre-filled **WhatsApp** links (`wa.me/92...?text=...`, hidden automatically for invalid numbers), and concise student notes.
- **Missing local terms handled honestly:** Parts without a verified `local_market_name` display muted `Code: <part_number>` rather than fabricated terms. See [data/missing_data.csv](data/missing_data.csv) for physical shops missing addresses/WhatsApp and parts missing local terms.

---

## Part Thumbnails, Photos & Engineering Drawings

- **6×6 Isometric Sprite Sheet:** Two embedded WebP variants generated from [assets/part-sprite.jpeg](assets/part-sprite.jpeg) (`1152×1152` for lists, `2040×2040` for detail views) served from `/static/sprites/` with content hashes and `Cache-Control: public, max-age=31536000, immutable`.
  ![JiddatDex Part Sprite Sheet](assets/part-sprite.jpeg)
- **Single source of truth:** All 36 cell positions, derivation rules, and manual per-part overrides live in [icons.go](icons.go) (`spriteOrder` + `partIconOverrides`). Parts without a confident match fall back to category line-icon SVGs.
- **Real photos & engineering drawings:** Drop slug-named files into:
  - `web/static/parts/photos/<slug>.{webp,jpg,jpeg,png}` — replaces the sprite icon in list and detail views.
  - `web/static/parts/drawings/<slug>.{svg,png,webp,jpg,jpeg}` — rendered **only** on part detail views.
  - Files placed on disk (or under `PARTS_MEDIA_DIR`) are served live without rebuilding.
- **Accessible & clean metadata:** List thumbnails are `aria-hidden="true"`, detail icons are labeled **Illustration**, and generic icons are excluded from JSON-LD and the JSON API.

---

## Built to Be AI & LLM Parsable

JiddatDex is designed so that anyone asking ChatGPT, Claude, Gemini, Perplexity, or a local coding agent *"Where can I buy LM8UU bearings or get CNC laser cutting in Karachi?"* gets accurate, structured answers straight from the site:

- **Server-Side Rendered HTML:** Every catalog view, part (`/parts/{slug}`), and vendor (`/vendors/{id}`) is clean, semantic HTML—no client-side JS required to read it.
- **Schema.org JSON-LD:** Embedded `WebSite` + `SearchAction`, `Product` + `Offer` (without `priceValidUntil` — `surveyed_date` records when checked, not expiry), and `LocalBusiness` structured data.
- **`/llms.txt` & `/llms-full.txt`:** Machine-readable Markdown directory index and complete catalog (vendors, addresses, WhatsApp, Maps, Karachi ask-for aliases, and PKR reference prices) following the [llmstxt.org](https://llmstxt.org) convention.
- **`/robots.txt` & `/sitemap.xml`:** Explicitly welcomes search engines and AI crawlers (`GPTBot`, `OAI-SearchBot`, `ClaudeBot`, `PerplexityBot`, `Google-Extended`) with a live dynamic sitemap.
- **Read-Only JSON API (CORS-enabled):**
  - `GET /api/parts?q=LM8UU&category=bearings_hardware&market=physical&area=saddar&limit=50&offset=0`
  - `GET /api/parts/{slug}`
  - `GET /api/vendors?market=physical`
  - `GET /api/vendors/{id}`
  - `GET /api/categories`

---

## How to Contribute & Add Data

Anyone can help keep JiddatDex accurate for the next batch of students:

1. **Submit directly on the website (`/submit`):**
   Use the low-friction **Submit a Shop or Part** form to add a Karachi shop, fabrication workshop, or part listing—including your name/organization for attribution. Submissions enter a pending queue in SQLite and go live after review on `/admin`.
2. **Fill missing data:** Check [data/missing_data.csv](data/missing_data.csv) (sorted by number of parts/sellers) for physical shops needing street addresses or WhatsApp numbers and parts needing Karachi local terms.
3. **Contribute via Pull Request:**
   - Curated seed data lives in `data/stores.json` and `data/listings.json` (with CSV mirrors).
   - For bulk spreadsheets or notes, drop raw files into `Raw_Data_Dumb/`, normalize them with `scripts/ingest_raw_data.py` into `data/`, and open a PR.

---

## Deploy Your Own Variant (For Your University or City)

JiddatDex compiles into a single static binary with an embedded SQLite database, making it trivial to fork and run for **Lahore (Hall Road), Islamabad/Rawalpindi (College Road), Peshawar, or your university makerspace**:

### 1. Run Locally (Go)
```bash
git clone https://github.com/BasilSaeedBari/JiddatDex.git
cd JiddatDex
ADMIN_TOKEN="choose-a-strong-secret" go run .
# Open http://localhost:8090
```

### 2. Customize for Your City / University
1. Replace or edit `data/stores.json` and `data/listings.json` with your local markets and vendors.
2. Adjust market tab groupings in `db.go` (`marketAreaToTabs`) and icon rules/overrides in `icons.go`.
3. Update your domain labels in `docker-compose.yml`.
4. On first boot (and whenever new seed entries are added), JiddatDex automatically syncs `data/*.json` into SQLite while preserving community submissions.

### 3. Deploy with Docker Compose + Caddy
The included `docker-compose.yml` uses the published image (`ghcr.io/basilsaeedbari/jiddatdex:main`, auto-built via `.github/workflows/docker-publish.yml` on every push to `main`) behind a Caddy reverse proxy on an external `proxy-net` network:

```bash
docker compose up -d
```

### Environment Variables
| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `8090` | HTTP port to listen on |
| `DB_PATH` | `/app/data/jiddatdex.db` (or `data/jiddatdex.db`) | Path to persistent SQLite database |
| `PARTS_MEDIA_DIR` | `web/static/parts` | Optional directory on disk for live-added part `photos/` and `drawings/` |
| `ADMIN_TOKEN` | *(unset)* | Secret token to unlock `/admin` submission approval queue |
| `BASE_URL` | *(auto-detected from request host)* | Canonical base URL for sitemaps, JSON-LD, and `llms.txt` |
| `TZ` | `Asia/Karachi` | Container timezone |

---

## Tech Stack

- **Backend:** Go `1.26` (`net/http`, `html/template`, `embed`) — zero external web frameworks.
- **Database:** Embedded SQLite via pure-Go [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (`CGO_ENABLED=0`, WAL mode, persistent single-file DB + `logo_cache` table).
- **Frontend:** Zero-build server-rendered HTML, light-theme custom CSS variables, self-hosted `Barlow Condensed` & `IBM Plex Sans` `.woff2` fonts, embedded WebP sprite sheet (`600% × 600%`, `mix-blend-mode: multiply`), authored inline SVG fallbacks, PWA manifest & favicon suite (`favicon.svg`, `favicon.ico`, `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, `logo-mark-inverted.svg`), and lightweight Vanilla JS for debounced search, URL-synced filters, drawer/back-button state, and map switching.
- **Maps & Logos:** Free API-keyless Google Maps iframe embeds + server-side vendor logo fetching and SQLite caching with SVG monogram fallbacks.
- **Deployment & CI/CD:** Multi-stage `Dockerfile` (`golang:1.26-alpine` → `alpine:3.21`), `docker-compose.yml` (Caddy `proxy-net`), and GitHub Actions pushing to GHCR.

---

## License

Released under the **MIT License** — free for all students, makers, universities, and communities to use, fork, and deploy. See [LICENSE](LICENSE).
