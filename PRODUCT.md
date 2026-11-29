# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Go (`net/http`, `html/template`), embedded SQLite (`/app/data/jiddatdex.db`), zero-build server-rendered HTML with lightweight CSS (custom ergonomic light/dark variables) and minimal Vanilla JS/HTMX. Docker multi-stage build, GitHub Actions to `ghcr.io/basilsaeedbari/jiddatdex:main`, Caddy reverse proxy via `docker-compose.yml` on `proxy-net` (`jiddatdex.basilsaeedbari.com`, `dex.basilsaeedbari.com`), port `8090` (`PORT` env var).

## Users

Engineering students, makers, 3D-printing builders, and electronics hobbyists in Karachi (and across Pakistan) who need to quickly find where to buy specific components, hardware, or fabrication services—either at physical Karachi markets (Regal, Hashoo/Coop Market, Plaza, Saddar) or Pakistani online stores—without wasting trips or hunting through fragmented spreadsheets and WhatsApp groups.

## Product Purpose

JiddatDex is a lightweight, self-hosted Karachi parts & vendor lookup directory. Success means a student can type a part number, local market name, category, or shop name, scan clean minimal cards, and in one click see every seller carrying it—along with PKR price, market area, Google Maps link, WhatsApp contact, website URL, and concise student notes ("sells in small qty", "cash only")—while LLMs and search crawlers can cleanly index and navigate every part, category, and vendor.

## Positioning

Purpose-built for Karachi's real physical + online electronics and maker supply chain (bridging street-level Saddar/Regal/Hashoo/Plaza shop knowledge with live PKR online store catalogs), zero-bloat and instant-loading on student phones and laptops, and natively structured for AI/LLM discovery (`/llms.txt`, `/llms-full.txt`, JSON-LD, clean SSR URLs, read-only JSON API).

## Operating Context

- Used on laptops at workbenches/labs and on phones while walking through Karachi markets (Saddar, Regal, Hashoo, Plaza).
- Repeatable data ingestion cycle: raw research dumps placed in `Raw_Data_Dumb/` are cleaned, normalized, and merged into `data/` (and seeded into SQLite), then `Raw_Data_Dumb/` is cleared for the next cycle.
- Community-maintained: students submit new shops or parts via a low-friction form; submissions enter a `pending` queue and are approved via an `ADMIN_TOKEN`-protected `/admin` review page.

## Capabilities and Constraints

- **Browse & Search:** Fast top-level search matching part numbers, product titles, local Karachi market names, categories, and vendor names.
- **Category & Type Filters:** Symbol-based category tiles (Motors, Electronics, Wiring, Bearings/Hardware, Extrusions/Frame, PCB/Soldering, Fabrication Services, etc.) and quick toggles for Physical Karachi Markets vs. Online PK (plus mounting type / stock filters where helpful).
- **Two-Level Navigation:**
  - List/Grid View: Ultra-minimal cards (icon, part title, area/market badge, price range). No walls of text.
  - Item/Part Detail View: Dedicated SSR route (`/parts/{slug}`) showing all sellers for that part, local market names, Google Maps link, WhatsApp contact, website URL, specs, and concise student notes.
- **Vendor Directory & Detail:** Dedicated SSR routes (`/vendors`, `/vendors/{slug}`) so both humans and LLMs can browse by market/shop.
- **Community Submissions:** `/submit` form storing new shops/parts as `pending` in SQLite; `/admin` protected by `ADMIN_TOKEN` env var to approve or reject submissions.
- **Full AI / LLM Indexability:** Semantic SSR HTML, Schema.org JSON-LD (`Product`, `Offer`, `LocalBusiness`, `WebSite`, `SearchAction`), `/llms.txt`, `/llms-full.txt`, `/sitemap.xml`, `/robots.txt`, and read-only `/api/parts`, `/api/parts/{slug}`, `/api/vendors`, `/api/categories` JSON endpoints.
- **Zero-build frontend:** No Node.js/Webpack/Tailwind build pipelines; custom CSS variables with ergonomic light & dark themes.
- **Lightweight / Ponytail discipline:** Smallest complete implementation, no unnecessary abstractions or bloat.

## Brand Commitments

- Name: **JiddatDex** (domains: `jiddatdex.basilsaeedbari.com`, `dex.basilsaeedbari.com`).
- Tone: Direct, practical, workshop-grade utility for Karachi students and makers.

## Evidence on Hand

- `data/listings.json` & `data/listings.csv`: 796 cleaned electronics listings (`754` in-stock) across 13 Pakistani sellers (`2026-11-27` survey).
- `data/parts_index.json` & `data/parts_index.csv`: 485 distinct in-stock canonical parts with nested store offers and min/max PKR.
- `data/stores.json` & `data/stores.csv`: 13 Pakistani sellers (12 online + Component Centre Karachi Saddar).
- `Raw_Data_Dumb/MIN_Delta-Initial Costing.xlsx`: Karachi physical market sourcing guide (Regal, Hashoo, Saddar, Plaza, Gul Plaza, M.A. Jinnah Road), bearings/fasteners/extrusions/3D printer hardware, and additional local Karachi vendors — to be normalized into `data/` and then cleared from `Raw_Data_Dumb/`.

## Product Principles

1. **Speed to shop:** A student standing in Saddar or at a lab bench should find the right part and seller in under 10 seconds.
2. **Scannable, never noisy:** List cards stay ultra-minimal; details, maps, WhatsApp, and student notes live one click deep.
3. **Karachi-first ground truth:** Physical market areas, street notes, and local PKR pricing are first-class citizens alongside online PK stores.
4. **AI-native by default:** Every part, category, and vendor has a clean, crawlable URL, structured metadata, and plain-text/JSON representations for LLMs.
5. **Zero-bloat longevity:** Single Go binary + embedded SQLite + zero-build frontend that runs reliably in a tiny Docker container.

## Accessibility & Inclusion

- Semantic HTML landmarks, keyboard-navigable search/filters/cards, visible focus states, WCAG AA contrast in both light and dark themes, and legible mobile touch targets for one-handed use in physical markets.
