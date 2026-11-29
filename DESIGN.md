# Design System — JiddatDex

## Mode & Visual Thesis
- **Mode:** Operate (fast lookup, scanability, consistency, zero fluff).
- **Thesis:** Precision workshop parts catalog for Karachi engineers and makers — drafting-paper clarity in light mode, low-glare workbench charcoal in dark mode, with signal copper for primary actions and crisp semantic badges distinguishing physical Karachi markets from online PK stores.

## Color Tokens
### Light (Default — bright lab & outdoor Karachi market readability)
- `--bg`: `#F7F6F2` (warm drafting stone)
- `--surface`: `#FFFFFF` (elevated panel/card)
- `--surface-subtle`: `#EFECE6` (toolbar/filter rail)
- `--border`: `#DFDDD6`
- `--border-strong`: `#C5C2B8`
- `--ink`: `#18181B` (primary text, ≥14:1 on white)
- `--ink-muted`: `#52525B` (secondary text, ≥6.5:1 on white)
- `--accent`: `#C2410C` (signal copper — primary actions, active filters, focus rings)
- `--accent-hover`: `#9A3412`
- `--accent-soft`: `#FFF1EB`
- `--physical-bg`: `#ECFDF3` / `--physical-ink`: `#166534` (Karachi physical market badge)
- `--online-bg`: `#EFF6FF` / `--online-ink`: `#1E40AF` (Online PK badge)
- `--warn-bg`: `#FEF9C3` / `--warn-ink`: `#854D0E` (POR / Refurb / Pending)

### Dark (Workbench night mode)
- `--bg`: `#111214`
- `--surface`: `#181A1E`
- `--surface-subtle`: `#202328`
- `--border`: `#2B2F36`
- `--border-strong`: `#3F4550`
- `--ink`: `#F4F4F5`
- `--ink-muted`: `#A1A1AA`
- `--accent`: `#F97316`
- `--accent-hover`: `#FB923C`
- `--accent-soft`: `#2D1A10`
- `--physical-bg`: `#0F291E` / `--physical-ink`: `#6EE7B7`
- `--online-bg`: `#112240` / `--online-ink`: `#93C5FD`
- `--warn-bg`: `#2E240B` / `--warn-ink`: `#FDE047`

## Typography
- **UI & Body:** System geometric/humanist sans (`"Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif`).
- **Part Numbers, Prices & Specs:** Monospace (`"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`) strictly for part numbers, PKR amounts (`font-variant-numeric: tabular-nums`), and technical specs — never as decoration.
- **Scale:** Fixed rem scale (`0.75rem`, `0.875rem`, `1rem`, `1.25rem`, `1.5rem`, `1.875rem`). No fluid `clamp()` display bloat.

## Layout & Navigation
- **Max width:** `1160px` centered container with `1rem`–`1.5rem` edge gutters.
- **Level 1 (Catalog):** Sticky compact header → Instant search bar + `All / Physical Karachi / Online PK` segmented filter → Symbol-based category tile strip (authored inline SVGs, 1.75px stroke) → Ultra-minimal part cards (icon, canonical title + part number, 1-line local Karachi ask-for alias when available, market badge, min PKR price + seller count).
- **Level 2 (Part Detail `/parts/{slug}`):** Breadcrumb → Part title, local Karachi market term, specs/mounting tags → Seller offers list with market area, PKR price, student notes, and direct Google Maps / WhatsApp / Website actions.
- **Secondary Surfaces:** `/vendors` (market & shop directory), `/vendors/{slug}` (shop profile + inventory), `/submit` (low-friction community form), `/admin` (`ADMIN_TOKEN`-gated pending queue).

## Craft Floor & Browser Surfaces
- Custom `::selection`, `caret-color`, `:focus-visible` outlines (`2px solid var(--accent)` with `2px` offset), `text-underline-offset: 3px`.
- No kickers/eyebrows above headings, no gradient text, no emoji icons, no nested cards, no modals where dedicated routes work better.
- Transitions: `150ms ease-out` for hover/focus/filter feedback only.
