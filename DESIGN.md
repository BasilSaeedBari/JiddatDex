# Design System — JiddatDex (v2 Redesign)

## Mode & Visual Thesis
- **Mode:** Operate (fast lookup, scanability, density with clarity, zero fluff).
- **Thesis:** Flat, high-contrast workshop reference manual — crisp hairline rules, `3px` corners, `#F7F8F6` drafting-paper canvas, `#F4C20D` active row highlight, and an embedded 6×6 isometric part sprite sheet (`mix-blend-mode: multiply`).

## Typography
- **Display / Headings:** Self-hosted `Barlow Condensed` (600, 700 `.woff2` in `web/static/fonts/`).
- **UI, Body & Data:** Self-hosted `IBM Plex Sans` (400, 500, 600, 700 `.woff2`) with `font-variant-numeric: tabular-nums` for PKR prices and counts.
- **No external font CDNs:** All fonts are embedded in the Go binary for instant offline-capable rendering.

## Responsive Three-Tier Layout
- **Desktop (`1100px+`):** 3-column workspace — left filter rail, sticky-header parts table (`48px` isometric sprites), and sticky self-scrolling right detail panel (`/partials/part-detail/{slug}`).
- **Tablet (`700–1099px`):** Collapsed `Category` / `Sellers` dropdowns + slide-in right detail drawer.
- **Mobile (`<700px`):** Compact sticky header, horizontally scrolling Karachi market tabs (`Saddar`, `Regal`, `Gul Plaza`, `Shershah`, `Korangi`, `Other`), wrapping list rows (`56px` sprites), and dedicated `/parts/{slug}` detail view with `46px` full-width **WhatsApp** and **Directions** buttons.

## Visual Assets & Iconography
- **6×6 Isometric Sprite Sheet:** Embedded WebP variants (`part-sprite-1152` for lists, `part-sprite-2040` for details) served with content hashes and immutable caching; mapped via `icons.go` with category SVG fallbacks.
- **Live Part Media:** Optional slug-named `photos/` and `drawings/` served from `PARTS_MEDIA_DIR` without rebuilding.
- **Brand & PWA Suite:** `favicon.svg`, `favicon.ico`, `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, `logo-mark-inverted.svg`, `site.webmanifest`.
