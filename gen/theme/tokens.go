// Package theme is the single source of the Void & Lumen palette (Arcanto).
package theme

// Palette holds every color and metric the profile cards use.
type Palette struct {
	Void, VoidElevated, VoidSoft string
	Text, Muted                  string
	Primary, Accent, Gold, Ok    string
	BorderHex, BorderAlpha       string // rgba(167,139,250,.14) split for SVG stroke/stroke-opacity
	RadiusCard, RadiusChip       int
	GlowAccent                   string // CSS box-shadow; SVG cards approximate it with a blur filter
}

// P is the palette used by all generators.
var P = Palette{
	Void:         "#07060B",
	VoidElevated: "#100E18",
	VoidSoft:     "#1A1626",
	Text:         "#EDE8F5",
	Muted:        "#9B93B0",
	Primary:      "#8B5CF6",
	Accent:       "#22D3EE",
	Gold:         "#E8B86D",
	Ok:           "#34D399",
	BorderHex:    "#A78BFA",
	BorderAlpha:  ".14",
	RadiusCard:   14,
	RadiusChip:   10,
	GlowAccent:   "0 0 40px rgba(34,211,238,.12)",
}
