package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Single source of truth for the 6x6 sprite grid order (index 0..35, left-to-right, top-to-bottom).
var spriteOrder = []string{
	// Row 0
	"dip8", "dip16", "dip28", "dip40", "soic8", "qfp",
	// Row 1
	"to220", "to247", "sot23", "bluepill", "esp32", "uno",
	// Row 2
	"nano", "nucleo", "pico", "buck", "motor-driver", "stepper-carrier",
	// Row 3
	"stepper-industrial", "breakout", "programmer", "lcd", "nema17", "gear-motor",
	// Row 4
	"ball-bearing", "linear-bearing", "rod-end", "cap-screw", "hex-nut", "extrusion",
	// Row 5
	"connector", "wire", "psu", "hotend", "soldering-iron", "filament",
}

var spriteIndex = func() map[string]int {
	m := make(map[string]int, len(spriteOrder))
	for i, k := range spriteOrder {
		m[k] = i
	}
	return m
}()

func isValidIconKey(key string) bool {
	_, ok := spriteIndex[key]
	return ok
}

// spriteStyle returns background-position percentages computed from the single spriteOrder slice.
// 6 columns/rows with background-size 600% 600% => step = 100% / (6 - 1) = 20%.
func spriteStyle(key string) template.HTMLAttr {
	idx, ok := spriteIndex[key]
	if !ok {
		return ""
	}
	col := idx % 6
	row := idx / 6
	return template.HTMLAttr(fmt.Sprintf(`style="background-position-x:%d%%;background-position-y:%d%%"`, col*20, row*20))
}

// Manual per-part icon_key overrides keyed by part slug.
// Use this to pin an exact icon_key or explicitly set "" to force the category fallback.
var partIconOverrides = map[string]string{
	// Example:
	// "lm8uu": "linear-bearing",
}

var (
	iconReNonSpace = regexp.MustCompile(`\s+`)
	qfpPkgRe       = regexp.MustCompile(`(?i)^(qfp|lqfp|tqfp)(?:-\d+)?$`)
	to220PkgRe     = regexp.MustCompile(`(?i)^to-220(?:ab|f|fp|sis|-3l|mf-3l)?$`)
	sot23PkgRe     = regexp.MustCompile(`(?i)^sot-23(?:-[0-9]+)?$`)
)

// resolveIconKey derives a conservative icon_key from package, title, and category.
// Rules live solely in this file. Ambiguous or multi-variant entries return "".
func resolveIconKey(slug, pkg, title, category string) string {
	if override, ok := partIconOverrides[slug]; ok {
		if override == "" || isValidIconKey(override) {
			return override
		}
		return ""
	}

	p := strings.ToLower(strings.TrimSpace(iconReNonSpace.ReplaceAllString(pkg, " ")))
	t := strings.ToLower(strings.TrimSpace(title))
	c := strings.ToLower(strings.TrimSpace(category))

	// --- Mechanical / Hardware / 3D Printing / Tools / Wiring ---
	switch c {
	case "stepper_motor":
		if strings.Contains(t, "nema 17") || strings.Contains(t, "nema17") {
			return "nema17"
		}
		return ""
	case "bearing_linear":
		switch {
		case strings.Contains(t, "rod end") || strings.Contains(p, "rod end"):
			return "rod-end"
		case strings.Contains(t, "linear") && strings.Contains(t, "bearing"):
			return "linear-bearing"
		case strings.Contains(t, "ball bearing") || strings.Contains(t, "flanged") && strings.Contains(t, "bearing"):
			return "ball-bearing"
		}
		return ""
	case "fastener_hardware":
		switch {
		case strings.Contains(t, "socket head") || strings.Contains(t, "allen bolt") || strings.Contains(t, "cap screw"):
			return "cap-screw"
		case strings.Contains(t, "hex nut") || strings.Contains(t, "nyloc") || strings.Contains(t, "locknut"):
			return "hex-nut"
		}
		return ""
	case "extrusion_frame":
		if strings.Contains(t, "extrusion") && (strings.Contains(t, "t-slot") || strings.Contains(t, "v-slot")) && !strings.Contains(t, "nut") {
			return "extrusion"
		}
		return ""
	case "wiring_connector":
		switch {
		case strings.Contains(t, "connector") || strings.Contains(t, "dupont") || strings.Contains(t, "jst"):
			return "connector"
		case strings.Contains(t, "heat shrink"):
			return ""
		case strings.Contains(t, "wire"):
			return "wire"
		}
		return ""
	case "power_supply":
		if strings.Contains(t, "power supply") {
			return "psu"
		}
		return ""
	case "hotend_extruder":
		if strings.Contains(t, "hotend") {
			return "hotend"
		}
		return ""
	case "filament_bed":
		if strings.Contains(t, "filament") || strings.Contains(p, "spool") {
			return "filament"
		}
		return ""
	case "workshop_tool":
		if strings.Contains(t, "soldering iron") || strings.Contains(t, "soldering station") {
			return "soldering-iron"
		}
		return ""
	case "programmer_tool":
		if strings.Contains(t, "programmer") || strings.Contains(t, "st-link") {
			return "programmer"
		}
		return ""
	case "electronics_3d_printer":
		if strings.Contains(t, "lcd") || strings.Contains(p, "lcd") {
			return "lcd"
		}
		return ""
	case "motion_belt_pulley", "fabrication_service", "cooling_fan", "pneumatic_fitting":
		return ""
	}

	// --- Specific motor driver boards & modules ---
	if c == "motor_driver_module" {
		switch {
		case strings.Contains(t, "tb6600") || strings.Contains(t, "2dm542") || strings.Contains(t, "2dm860") ||
			(strings.Contains(t, "tb6560") && strings.Contains(t, "cnc")):
			return "stepper-industrial"
		case strings.Contains(t, "a4988") || strings.Contains(t, "drv8825") || strings.Contains(t, "tmc2208") ||
			strings.Contains(t, "a3967") || strings.Contains(t, "easydriver") || strings.Contains(p, "stepstick"):
			return "stepper-carrier"
		case strings.Contains(t, "l298") || strings.Contains(t, "l9110") || strings.Contains(t, "mx1508") ||
			strings.Contains(t, "tb6612") || strings.Contains(t, "bts7960") ||
			strings.Contains(t, "vnh2sp30") || strings.Contains(t, "vnh3asp30") ||
			strings.Contains(t, "monster motor shield"):
			return "motor-driver"
		}
		return ""
	}

	// --- Gear motor (none in current catalog, safe explicit match if added later) ---
	if strings.Contains(t, "gear motor") || strings.Contains(t, "gearmotor") {
		return "gear-motor"
	}

	// --- MCU Dev Boards & RF Modules ---
	if c == "mcu_dev_board" || (c == "microcontroller_ic" && p == "module") {
		// Skip ambiguous multi-board listings like "Nano / Uno / Mega" or "Nucleo / Discovery"
		if strings.Contains(t, "nano") && strings.Contains(t, "uno") {
			return ""
		}
		if strings.Contains(t, "nucleo") && strings.Contains(t, "discovery") {
			return ""
		}
		switch {
		case strings.Contains(t, "nucleo"):
			return "nucleo"
		case strings.Contains(t, "raspberry pi pico") || strings.Contains(t, "rp2040") || strings.Contains(t, "rp2350"):
			return "pico"
		case strings.Contains(t, "arduino uno"):
			return "uno"
		case strings.Contains(t, "arduino nano"):
			return "nano"
		case (strings.Contains(t, "stm32f103c8t6") || strings.Contains(t, "cks32f103c8t6")) &&
			strings.Contains(t, "minimum system"):
			return "bluepill"
		case strings.Contains(t, "nanoesp32"):
			return ""
		case strings.Contains(t, "esp32") || strings.Contains(t, "esp-wroom-32"):
			return "esp32"
		}
		return ""
	}

	// --- Buck converter & small breakout modules ---
	if p == "module" {
		if c == "regulator_smps_pmic" && (strings.Contains(t, "buck") || strings.Contains(t, "step-down") || strings.Contains(t, "step down")) {
			return "buck"
		}
		switch c {
		case "current_sense", "mosfet_module", "sensor_module", "optocoupler_isolator", "mixed_signal_ic", "op_amp_inamp_ic":
			return "breakout"
		case "regulator_smps_pmic":
			if strings.Contains(t, "ams1117") {
				return "breakout"
			}
		}
		return ""
	}

	// --- Exact IC / discrete package rules (strict; no multi-package guesses) ---
	switch p {
	case "dip-8", "pdip-8", "cdip-8":
		return "dip8"
	case "dip-16", "pdip-16":
		return "dip16"
	case "dip-28":
		return "dip28"
	case "dip-40":
		return "dip40"
	case "soic-8", "sop-8", "so-8":
		return "soic8"
	case "to-247":
		return "to247"
	}

	switch {
	case qfpPkgRe.MatchString(p):
		return "qfp"
	case to220PkgRe.MatchString(p):
		return "to220"
	case sot23PkgRe.MatchString(p):
		return "sot23"
	}

	return ""
}

var (
	photoExts   = []string{".webp", ".jpg", ".jpeg", ".png"}
	drawingExts = []string{".svg", ".png", ".webp", ".jpg", ".jpeg"}
	safeSlugRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	safeFileRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.(webp|jpg|jpeg|png|svg)$`)
)

func partsMediaBaseDir() string {
	if d := strings.TrimSpace(os.Getenv("PARTS_MEDIA_DIR")); d != "" {
		return d
	}
	return filepath.Join("web", "static", "parts")
}

// resolvePartMediaURL checks disk first (so files added over time work without rebuild),
// then falls back to the embedded staticFS. Returns "" if no matching file exists.
func resolvePartMediaURL(kind, slug string, exts []string) string {
	if !safeSlugRe.MatchString(slug) || (kind != "photos" && kind != "drawings") {
		return ""
	}
	baseDir := partsMediaBaseDir()
	for _, ext := range exts {
		name := slug + ext
		diskPath := filepath.Join(baseDir, kind, name)
		if info, err := os.Stat(diskPath); err == nil && !info.IsDir() {
			return "/static/parts/" + kind + "/" + name
		}
		embedPath := "static/parts/" + kind + "/" + name
		if info, err := fs.Stat(staticFS, embedPath); err == nil && !info.IsDir() {
			return "/static/parts/" + kind + "/" + name
		}
	}
	return ""
}

func resolvePartMedia(p *PartSummary) {
	p.PhotoURL = resolvePartMediaURL("photos", p.Slug, photoExts)
	p.DrawingURL = resolvePartMediaURL("drawings", p.Slug, drawingExts)
}

// handlePartMedia serves real photos and engineering drawings from disk first,
// falling back to embedded staticFS. Strict filename validation prevents path traversal.
func (s *Server) handlePartMedia(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	file := r.PathValue("file")
	if (kind != "photos" && kind != "drawings") || !safeFileRe.MatchString(file) {
		http.NotFound(w, r)
		return
	}
	diskPath := filepath.Join(partsMediaBaseDir(), kind, file)
	if info, err := os.Stat(diskPath); err == nil && !info.IsDir() {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, diskPath)
		return
	}
	embedPath := "static/parts/" + kind + "/" + file
	if info, err := fs.Stat(staticFS, embedPath); err == nil && !info.IsDir() {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, staticFS, embedPath)
		return
	}
	http.NotFound(w, r)
}
