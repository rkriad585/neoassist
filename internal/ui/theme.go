package ui

import (
	"sort"
	"strings"
)

const defaultThemeName = "neo-sunrise"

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
	Description string
	Palette     Palette
}

var themes = map[string]Theme{
	"neo-sunrise": {
		Name:        "neo-sunrise",
		Description: "Balanced default with bright blue framing and warm amber sections.",
		Palette: Palette{
			CardBorder:      "#4A90E2",
			TitleForeground: "#F5F7FA",
			TitleBackground: "#0F4C81",
			Section:         "#FFB000",
			Key:             "#7BDFF2",
			Value:           "#F5F7FA",
			Bullet:          "#9AE6B4",
			Success:         "#2ECC71",
			Error:           "#FF6B6B",
			Warning:         "#F6C90E",
			Muted:           "#B8C0CC",
		},
	},
	"matrix": {
		Name:        "matrix",
		Description: "High-contrast green terminal styling for dense command-line sessions.",
		Palette: Palette{
			CardBorder:      "#1F7A1F",
			TitleForeground: "#081B08",
			TitleBackground: "#57F287",
			Section:         "#57F287",
			Key:             "#9BF6A3",
			Value:           "#D7FEE0",
			Bullet:          "#57F287",
			Success:         "#7CFC00",
			Error:           "#FF5F5F",
			Warning:         "#F7E06E",
			Muted:           "#8BCF9B",
		},
	},
	"iceberg": {
		Name:        "iceberg",
		Description: "Cool cyan and slate palette with softer contrast for long reading sessions.",
		Palette: Palette{
			CardBorder:      "#6CB6FF",
			TitleForeground: "#EAF6FF",
			TitleBackground: "#2D4F67",
			Section:         "#9AD1FF",
			Key:             "#B8E1FF",
			Value:           "#EAF6FF",
			Bullet:          "#7FE3C5",
			Success:         "#62D6A5",
			Error:           "#FF7A90",
			Warning:         "#F5C86A",
			Muted:           "#A8BDD0",
		},
	},
	"ember": {
		Name:        "ember",
		Description: "Amber-focused theme with warm highlights for classic terminal aesthetics.",
		Palette: Palette{
			CardBorder:      "#C77D00",
			TitleForeground: "#FFF8E7",
			TitleBackground: "#6B3E00",
			Section:         "#FFB347",
			Key:             "#FFD38A",
			Value:           "#FFF8E7",
			Bullet:          "#FFCC70",
			Success:         "#77DD77",
			Error:           "#FF6F61",
			Warning:         "#FFC94A",
			Muted:           "#D7B98C",
		},
	},
}

func Themes() []Theme {
	names := make([]string, 0, len(themes))
	for name := range themes {
		names = append(names, name)
	}
	sort.Strings(names)

	items := make([]Theme, 0, len(names))
	for _, name := range names {
		items = append(items, themes[name])
	}
	return items
}

func HasTheme(name string) bool {
	_, ok := themes[normalizeThemeName(name)]
	return ok
}

func ResolveTheme(name string) Theme {
	normalized := normalizeThemeName(name)
	if normalized == "" {
		normalized = defaultThemeName
	}
	if theme, ok := themes[normalized]; ok {
		return theme
	}
	return themes[defaultThemeName]
}

func normalizeThemeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
