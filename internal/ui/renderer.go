package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const maxTableCellWidth = 52

type Renderer struct {
	theme        Theme
	cardStyle    lipgloss.Style
	titleStyle   lipgloss.Style
	sectionStyle lipgloss.Style
	keyStyle     lipgloss.Style
	valueStyle   lipgloss.Style
	bulletStyle  lipgloss.Style
	successStyle lipgloss.Style
	errorStyle   lipgloss.Style
	warningStyle lipgloss.Style
	mutedStyle   lipgloss.Style
}

func NewRenderer(themeName string) *Renderer {
	return NewRendererWithMode(themeName, "")
}

func NewRendererWithMode(themeName, themeMode string) *Renderer {
	theme := ResolveThemeWithMode(themeName, themeMode)
	palette := theme.Palette
	return &Renderer{
		theme: theme,
		cardStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(palette.CardBorder)).
			Padding(1, 2),
		titleStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.TitleForeground)).
			Background(lipgloss.Color(palette.TitleBackground)).
			Padding(0, 1).
			Bold(true),
		sectionStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Section)).
			Bold(true),
		keyStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Key)).
			Bold(true),
		valueStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Value)),
		bulletStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Bullet)),
		successStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Success)).
			Bold(true),
		errorStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Error)).
			Bold(true),
		warningStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Warning)).
			Bold(true),
		mutedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color(palette.Muted)),
	}
}

func (r *Renderer) Theme() Theme {
	return r.theme
}

func (r *Renderer) Card(title, body string) string {
	content := r.titleStyle.Render(title) + "\n" + body
	return r.cardStyle.Render(content)
}

func (r *Renderer) Section(title string) string {
	return r.sectionStyle.Render(title)
}

func (r *Renderer) Bullets(items []string) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item) == "" {
			continue
		}
		lines = append(lines, r.bulletStyle.Render("•")+" "+r.valueStyle.Render(item))
	}
	return strings.Join(lines, "\n")
}

func (r *Renderer) KeyValue(rows [][2]string) string {
	width := 0
	for _, row := range rows {
		if len(row[0]) > width {
			width = len(row[0])
		}
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		key := row[0] + strings.Repeat(" ", width-len(row[0]))
		lines = append(lines, r.keyStyle.Render(key)+"  "+r.valueStyle.Render(row[1]))
	}
	return strings.Join(lines, "\n")
}

func (r *Renderer) Table(headers []string, rows [][]string) string {
	if len(headers) == 0 {
		return ""
	}

	widths := make([]int, len(headers))
	for index, header := range headers {
		widths[index] = len(compactTableCell(header))
	}
	for _, row := range rows {
		for index, value := range row {
			value = compactTableCell(value)
			if index < len(widths) && len(value) > widths[index] {
				widths[index] = len(value)
			}
		}
	}

	renderRow := func(values []string, style lipgloss.Style) string {
		cells := make([]string, 0, len(headers))
		for index := range headers {
			value := ""
			if index < len(values) {
				value = compactTableCell(values[index])
			}
			padding := widths[index] - len(value)
			cells = append(cells, style.Render(value+strings.Repeat(" ", padding)))
		}
		return strings.Join(cells, "  ")
	}

	lines := []string{renderRow(headers, r.keyStyle)}
	for _, row := range rows {
		lines = append(lines, renderRow(row, r.valueStyle))
	}
	return strings.Join(lines, "\n")
}

func (r *Renderer) Success(message string) string {
	return r.successStyle.Render(message)
}

func (r *Renderer) Error(message string) string {
	return r.errorStyle.Render(message)
}

func (r *Renderer) Warning(message string) string {
	return r.warningStyle.Render(message)
}

func (r *Renderer) Muted(message string) string {
	return r.mutedStyle.Render(message)
}

func compactTableCell(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\n", "  "))
	if len(value) <= maxTableCellWidth {
		return value
	}
	return value[:maxTableCellWidth-3] + "..."
}
