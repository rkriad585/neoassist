package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	defaultThemeName = "sunny_beach_day"
	defaultThemeMode = "light"
	ThemeModeLight   = "light"
	ThemeModeDark    = "dark"
)

type Palette struct {
	CardBorder      string
	TitleForeground string
	TitleBackground string
	Section         string
	Key             string
	Value           string
	Bullet          string
	Success         string
	Error           string
	Warning         string
	Muted           string
}

type Theme struct {
	Name        string
	Label       string
	Description string
	Mode        string
	Colors      []string
	Palette     Palette
}

var themeCatalog = []Theme{
	themeFromColors("dark", "Dark Theme", ThemeModeDark, []string{"#0f172a", "#111827", "#1e293b", "#334155", "#64748b", "#e2e8f0"}),
	themeFromColors("light", "Light Theme", ThemeModeLight, []string{"#ffffff", "#f8fafc", "#e2e8f0", "#cbd5e1", "#475569", "#0f172a"}),
	themeFromColors("sunny_beach_day", "Sunny Beach Day (Default)", ThemeModeLight, []string{"#264653", "#2a9d8f", "#e9c46a", "#f4a261", "#e76f51"}),
	themeFromColors("olive_garden_feast", "Olive Garden Feast", ThemeModeLight, []string{"#606c38", "#283618", "#fefae0", "#dda15e", "#bc6c25"}),
	themeFromColors("summer_ocean_breeze", "Summer Ocean Breeze", ThemeModeLight, []string{"#e63946", "#f1faee", "#a8dadc", "#457b9d", "#1d3557"}),
	themeFromColors("refreshing_summer_fun", "Refreshing Summer Fun", ThemeModeLight, []string{"#8ecae6", "#219ebc", "#023047", "#ffb703", "#fb8500"}),
	themeFromColors("black_gold_elegance", "Black & Gold Elegance", ThemeModeDark, []string{"#000000", "#14213d", "#fca311", "#e5e5e5", "#ffffff"}),
	themeFromColors("vibrant_color_fiesta", "Vibrant Color Fiesta", ThemeModeDark, []string{"#ffbe0b", "#fb5607", "#ff006e", "#8338ec", "#3a86ff"}),
	themeFromColors("light_steel", "Light Steel", ThemeModeLight, []string{"#f8f9fa", "#e9ecef", "#dee2e6", "#ced4da", "#adb5bd", "#6c757d", "#495057", "#343a40", "#212529"}),
	themeFromColors("golden_twilight", "Golden Twilight", ThemeModeDark, []string{"#000814", "#001d3d", "#003566", "#ffc300", "#ffd60a"}),
	themeFromColors("deep_sea", "Deep Sea", ThemeModeDark, []string{"#0d1b2a", "#1b263b", "#415a77", "#778da9", "#e0e1dd"}),
	themeFromColors("bright_green", "Bright Green", ThemeModeDark, []string{"#004b23", "#006400", "#007200", "#008000", "#38b000", "#70e000", "#9ef01a", "#ccff33"}),
	themeFromColors("vivid_nightfall", "Vivid Nightfall", ThemeModeDark, []string{"#10002b", "#240046", "#3c096c", "#5a189a", "#7b2cbf", "#9d4edd", "#c77dff", "#e0aaff"}),
}

var themeAliases = map[string]string{
	"neo-sunrise": "sunny_beach_day",
	"sunrise":     "sunny_beach_day",
	"matrix":      "bright_green",
	"iceberg":     "deep_sea",
	"ember":       "golden_twilight",
}

func Themes() []Theme {
	items := append([]Theme(nil), themeCatalog...)
	sort.Slice(items, func(i, j int) bool {
		if items[i].Mode == items[j].Mode {
			return items[i].Name < items[j].Name
		}
		return items[i].Mode < items[j].Mode
	})
	return items
}

func ThemeNames() []string {
	items := Themes()
	names := make([]string, 0, len(items))
	for _, theme := range items {
		names = append(names, theme.Name)
	}
	return names
}

func HasTheme(name string) bool {
	_, ok := findTheme(name)
	return ok
}

func ResolveTheme(name string) Theme {
	return ResolveThemeWithMode(name, "")
}

func ResolveThemeWithMode(name, mode string) Theme {
	if theme, ok := findTheme(name); ok {
		return theme
	}
	mode = NormalizeThemeMode(mode)
	if mode == ThemeModeDark {
		if theme, ok := findTheme(ThemeModeDark); ok {
			return theme
		}
	}
	if theme, ok := findTheme(defaultThemeName); ok {
		return theme
	}
	return themeCatalog[0]
}

func NormalizeThemeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case ThemeModeDark:
		return ThemeModeDark
	case ThemeModeLight, "":
		return ThemeModeLight
	default:
		return ThemeModeLight
	}
}

func findTheme(name string) (Theme, bool) {
	normalized := normalizeThemeName(name)
	if normalized == "" {
		normalized = defaultThemeName
	}
	if alias, ok := themeAliases[normalized]; ok {
		normalized = alias
	}
	for _, theme := range themeCatalog {
		if theme.Name == normalized {
			return theme, true
		}
	}
	return Theme{}, false
}

func themeFromColors(name, label, mode string, colors []string) Theme {
	mode = NormalizeThemeMode(mode)
	theme := Theme{
		Name:        name,
		Label:       label,
		Description: fmt.Sprintf("%s neon palette with %d colors.", label, len(colors)),
		Mode:        mode,
		Colors:      append([]string(nil), colors...),
	}
	theme.Palette = paletteFromColors(theme.Colors, mode)
	return theme
}

func paletteFromColors(colors []string, mode string) Palette {
	mode = NormalizeThemeMode(mode)
	c := func(index int) string {
		if len(colors) == 0 {
			return "#ffffff"
		}
		if index < 0 {
			index = 0
		}
		return colors[index%len(colors)]
	}
	if mode == ThemeModeDark {
		return Palette{
			CardBorder:      c(2),
			TitleForeground: c(len(colors) - 1),
			TitleBackground: c(0),
			Section:         c(len(colors) - 2),
			Key:             c(len(colors) - 1),
			Value:           c(len(colors) - 1),
			Bullet:          c(len(colors) - 2),
			Success:         c(4),
			Error:           c(3),
			Warning:         c(len(colors) - 2),
			Muted:           c(4),
		}
	}
	return Palette{
		CardBorder:      c(3),
		TitleForeground: c(len(colors) - 1),
		TitleBackground: c(1),
		Section:         c(4),
		Key:             c(3),
		Value:           c(len(colors) - 1),
		Bullet:          c(2),
		Success:         c(1),
		Error:           c(4),
		Warning:         c(3),
		Muted:           c(4),
	}
}

func normalizeThemeName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.Join(strings.Fields(name), "_")
	return name
}

type Role int

const (
	RolePrimary Role = iota
	RoleSuccess
	RoleWarning
	RoleError
	RoleAccent
)

func (t Theme) Hex(role Role) string {
	idx := int(role)
	if idx >= len(t.Colors) {
		idx %= len(t.Colors)
	}
	return t.Colors[idx]
}

type RoleColors struct {
	Primary, Success, Warning, Error, Accent string
}

func Resolve(name string) RoleColors {
	t, ok := findTheme(name)
	if !ok {
		t, _ = findTheme(defaultThemeName)
	}
	return RoleColors{
		Primary: t.Hex(RolePrimary),
		Success: t.Hex(RoleSuccess),
		Warning: t.Hex(RoleWarning),
		Error:   t.Hex(RoleError),
		Accent:  t.Hex(RoleAccent),
	}
}

func parseHex(hex string) (uint8, uint8, uint8) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return 255, 255, 255
	}
	r, _ := strconv.ParseUint(hex[0:2], 16, 8)
	g, _ := strconv.ParseUint(hex[2:4], 16, 8)
	b, _ := strconv.ParseUint(hex[4:6], 16, 8)
	return uint8(r), uint8(g), uint8(b)
}

func Colorize(text, hex string) string {
	r, g, b := parseHex(hex)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}

func ColorizeBold(text, hex string) string {
	r, g, b := parseHex(hex)
	return fmt.Sprintf("\x1b[1;38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}
