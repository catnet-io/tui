package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// theme holds every style of the interface. Color has one meaning each: accent for the brand,
// focus and selection, warn for sensitive services, danger for errors only, muted for secondary
// text. Normal text keeps the terminal's own color, so it is readable on any background.
type theme struct {
	text   lipgloss.Style
	strong lipgloss.Style
	muted  lipgloss.Style
	accent lipgloss.Style
	warn   lipgloss.Style
	danger lipgloss.Style
	line   lipgloss.Style

	selection color.Color
}

func newTheme(dark bool) theme {
	pick := lipgloss.LightDark(dark)
	fg := func(light, dark string) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(pick(lipgloss.Color(light), lipgloss.Color(dark)))
	}
	return theme{
		text:      lipgloss.NewStyle(),
		strong:    lipgloss.NewStyle().Bold(true),
		muted:     fg("#52657d", "#93a6bd"),
		accent:    fg("#0a6670", "#40e8e0").Bold(true),
		warn:      fg("#8a5300", "#f5b83d"),
		danger:    fg("#b3261e", "#ff7b72"),
		line:      fg("#b4c4cd", "#3a5173"),
		selection: pick(lipgloss.Color("#d7ecee"), lipgloss.Color("#1b3350")),
	}
}

// segment is a piece of a line with its own style.
type segment struct {
	text  string
	style lipgloss.Style
}

// row renders segments as one line of exactly width cells. A selected row gets a bar and a
// background, so the selection is visible with and without color.
func (t theme) row(width int, selected bool, segments ...segment) string {
	marker := segment{" ", t.text}
	if selected {
		marker = segment{"▌", t.accent}
	}
	var b strings.Builder
	left := width
	for _, s := range append([]segment{marker}, segments...) {
		text := ansi.Truncate(s.text, left, "…")
		left -= lipgloss.Width(text)
		style := s.style
		if selected {
			style = style.Background(t.selection)
		}
		b.WriteString(style.Render(text))
	}
	if left > 0 {
		style := t.text
		if selected {
			style = style.Background(t.selection)
		}
		b.WriteString(style.Render(strings.Repeat(" ", left)))
	}
	return b.String()
}

// fit cuts or pads s to exactly width cells.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", width-lipgloss.Width(s))
}

// spread puts left and right at the two ends of a line. When both do not fit, left is cut.
func spread(left, right string, width int) string {
	return fit(left, width-lipgloss.Width(right)) + right
}
