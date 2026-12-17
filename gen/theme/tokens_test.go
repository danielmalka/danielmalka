package theme

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// planHex are the values fixed by the profile plan (section 2).
var planHex = map[string]string{
	"--void": "#07060B", "--void-elevated": "#100E18", "--void-soft": "#1A1626",
	"--text": "#EDE8F5", "--muted": "#9B93B0", "--primary": "#8B5CF6",
	"--accent": "#22D3EE", "--gold": "#E8B86D", "--ok": "#34D399",
}

func palette() map[string]string {
	return map[string]string{
		"--void": P.Void, "--void-elevated": P.VoidElevated, "--void-soft": P.VoidSoft,
		"--text": P.Text, "--muted": P.Muted, "--primary": P.Primary,
		"--accent": P.Accent, "--gold": P.Gold, "--ok": P.Ok,
	}
}

func TestPaletteMatchesPlan(t *testing.T) {
	for k, want := range planHex {
		if got := palette()[k]; !strings.EqualFold(got, want) {
			t.Errorf("%s = %s, plan says %s", k, got, want)
		}
	}
	if P.RadiusCard != 14 || P.RadiusChip != 10 {
		t.Errorf("radii = %d/%d, want 14/10", P.RadiusCard, P.RadiusChip)
	}
}

func TestPaletteMatchesShellCSS(t *testing.T) {
	path := os.Getenv("ARCANTO_SHELL_CSS")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, "projetos/my-skills/doc-template-html-arcanto/assets/shell.css")
	}
	css, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("shell.css not available: %v", err)
	}
	re := regexp.MustCompile(`(--[a-z-]+):\s*(#[0-9A-Fa-f]{6})\s*;`)
	found := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(string(css), -1) {
		found[m[1]] = m[2]
	}
	for k, got := range palette() {
		if want, ok := found[k]; !ok || !strings.EqualFold(got, want) {
			t.Errorf("%s: tokens.go %s, shell.css %q", k, got, want)
		}
	}
	border := regexp.MustCompile(`--border:\s*rgba\(167,\s*139,\s*250,\s*0?\.14\)`)
	if !border.Match(css) {
		t.Error("shell.css --border is not rgba(167,139,250,.14)")
	}
	if P.BorderHex != "#A78BFA" || P.BorderAlpha != ".14" {
		t.Errorf("border = %s/%s", P.BorderHex, P.BorderAlpha)
	}
}
