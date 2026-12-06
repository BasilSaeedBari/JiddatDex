# JiddatDex

**A lightweight, self-hosted Karachi parts & vendor lookup directory built for engineering students, makers, and robotics/3D-printing teams.**

Live deployment: `https://jiddatdex.basilsaeedbari.com` · `https://dex.basilsaeedbari.com`

| Overview | Why Karachi Needed This | Roadmap & Ideation |
| :---: | :---: | :---: |
| ![JiddatDex Overview](assets/jiddatdex_cover.jpg) | ![Why Karachi Needed This](assets/jiddatdex_karachi_markets.jpg) | ![Roadmap and Ideation](assets/jiddatdex_roadmap_ideation.jpg) |

---

## Why JiddatDex Exists

If you've ever built a final-year project, 3D printer, PCB, or robotics rig in Karachi, you know the pain: half the parts you need live in physical markets like **Saddar, Regal, Hashoo / Cooperative Market, Gul Plaza, Shershah, Katchi Gali, Denso Hall, Jail Road, and Korangi Industrial Area**, while the other half are scattered across Pakistani online stores.

Worse, local shopkeepers rarely know datasheet names—you don't ask for a *"12V 30A SMPS"* or *"JST-XH 2.54mm connector"*, you ask for a **"Jali wali supply"** or **"Relimate connector"**. Students waste hours walking in circles, calling dead numbers, or digging through old WhatsApp chats and spreadsheets.

**JiddatDex** turns that tribal knowledge into a fast, searchable, zero-bloat directory:
- **Search by anything:** Part numbers (`LM8UU`, `IRFZ44N`, `STM32F401`), Karachi local market terms (`Jali wali supply`, `Relimate`, `M3 Paich`, `Copper Clad`), categories, or market areas (`Saddar`, `Regal`, `Korangi`, `Gul Plaza`).
- **Physical Karachi vs. Online PK:** One-tap filter between walk-in Karachi markets and nationwide Pakistani online stores.
- **Zero-detour shopping:** Every part page lists all known sellers with PKR reference prices, reference dates, street addresses, **embedded Google Maps** (free, no API key), one-tap **WhatsApp** links, website/product links, cached vendor logos, verified badges, and concise student notes (*"sells in small qty"*, *"cash only"*).
- **Price transparency:** Karachi market and online prices fluctuate frequently—every listing carries a reference date (`surveyed_date`) and contributor attribution (`added_by`) so you know how fresh and trustworthy the data is.

---

## Built to Be AI & LLM Parsable

JiddatDex is designed so that anyone asking ChatGPT, Claude, Gemini, Perplexity, or a local coding agent *"Where can I buy LM8UU bearings or get CNC laser cutting in Karachi?"* gets accurate, structured answers straight from the site:

- **Server-Side Rendered HTML:** Every catalog view, part (`/parts/{slug}`), and vendor (`/vendors/{id}`) is clean, semantic HTML—no client-side JS required to read it.
- **Schema.org JSON-LD:** Embedded `WebSite` + `SearchAction`, `Product` + `Offer`, and `LocalBusiness` structured data on pages.
- **`/llms.txt` & `/llms-full.txt`:** Machine-readable Markdown directory index and complete catalog (vendors, addresses, WhatsApp, Maps, Karachi ask-for aliases, and PKR reference prices) following the [llmstxt.org](https://llmstxt.org) convention.
- **`/robots.txt` & `/sitemap.xml`:** Explicitly welcomes search engines and AI crawlers (`GPTBot`, `OAI-SearchBot`, `ClaudeBot`, `PerplexityBot`, `Google-Extended`) with a live dynamic sitemap.
- **Read-Only JSON API (CORS-enabled):**
  - `GET /api/parts?q=LM8UU&category=bearings_hardware&market=physical`
  - `GET /api/parts/{slug}`
  - `GET /api/vendors?market=physical`
  - `GET /api/vendors/{id}`
  - `GET /api/categories`

---

## How to Contribute & Add Data

Anyone can help keep JiddatDex accurate for the next batch of students:

1. **Submit directly on the website (`/submit`):**
   Use the low-friction **Submit a Shop or Part** form to add a Karachi shop, fabrication workshop, or part listing—including your name/organization for attribution. Submissions enter a pending queue in SQLite and go live after review on `/admin`.
2. **Contribute via Pull Request:**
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
2. Update your domain labels in `docker-compose.yml`.
3. On first boot (and whenever new seed entries are added), JiddatDex automatically syncs `data/*.json` into SQLite while preserving community submissions.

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
| `ADMIN_TOKEN` | *(unset)* | Secret token to unlock `/admin` submission approval queue |
| `BASE_URL` | *(auto-detected from request host)* | Canonical base URL for sitemaps, JSON-LD, and `llms.txt` |
| `TZ` | `Asia/Karachi` | Container timezone |

---

## Tech Stack

- **Backend:** Go (`net/http`, `html/template`, `embed`) — zero external web frameworks.
- **Database:** Embedded SQLite via pure-Go [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (`CGO_ENABLED=0`, WAL mode, persistent single-file DB + `logo_cache` table).
- **Frontend:** Zero-build server-rendered HTML, lightweight custom CSS with ergonomic light & dark themes, authored inline SVG icons, and ~60 lines of Vanilla JS for debounced instant search and theme toggling.
- **Maps & Logos:** Free API-keyless Google Maps iframe embeds + server-side vendor logo fetching and SQLite caching with SVG monogram fallbacks.
- **Deployment & CI/CD:** Multi-stage `Dockerfile` (`golang:1.26-alpine` → `alpine:3.21`), `docker-compose.yml` (Caddy `proxy-net`), and GitHub Actions pushing to GHCR.

---

## License

Released under the **MIT License** — free for all students, makers, universities, and communities to use, fork, and deploy. See [LICENSE](LICENSE).
