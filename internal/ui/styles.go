package ui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Palette: Go's official blues (logo #00ADD8, dark #00758D, gopher #7FDBEE)
// on a deep navy canvas.
var (
	colBg      = lipgloss.Color("#041A20") // deep Go navy
	colText    = lipgloss.Color("#E8F9FD") // pale cyan white
	colAccent  = lipgloss.Color("#00ADD8") // Go blue
	colAccent2 = lipgloss.Color("#7FDBEE") // gopher light blue
	colMuted   = lipgloss.Color("#6E97A1") // blue-grey
	colBorder  = lipgloss.Color("#16414C") // dark blue border
	colSuccess = lipgloss.Color("#00D8A0") // Go-ish teal green
	colDanger  = lipgloss.Color("#FF6B7A") // warm coral
)

// Go-style gradient: deep Go blue -> Go blue -> gopher light blue.
var gradientStops = []rgb{
	{0x00, 0x75, 0x8D},
	{0x00, 0xAD, 0xD8},
	{0x7F, 0xDB, 0xEE},
}

const (
	maxCardWidth = 76 // widest the dialog gets on big terminals
	minCardWidth = 30
	cardChromeX  = 6 // 2 border columns + 2*2 padding columns
	cardChromeY  = 12
)

// themeStyles is the single place where lipgloss is configured. Views never
// construct styles themselves; they call the helpers below.
type themeStyles struct {
	title    lipgloss.Style
	subtitle lipgloss.Style
	label    lipgloss.Style
	value    lipgloss.Style
	help     lipgloss.Style
	key      lipgloss.Style
	note     lipgloss.Style
	success  lipgloss.Style
	danger   lipgloss.Style
	card     lipgloss.Style
	inputBox lipgloss.Style
	barEmpty lipgloss.Style

	listStyles list.Styles
}

var theme = newThemeStyles()

func newThemeStyles() themeStyles {
	t := themeStyles{
		title:    lipgloss.NewStyle().Foreground(colAccent2).Bold(true),
		subtitle: lipgloss.NewStyle().Foreground(colMuted),
		label:    lipgloss.NewStyle().Foreground(colMuted),
		value:    lipgloss.NewStyle().Foreground(colText),
		help:     lipgloss.NewStyle().Foreground(colMuted),
		key:      lipgloss.NewStyle().Foreground(colAccent2).Bold(true),
		note:     lipgloss.NewStyle().Foreground(colMuted).Italic(true),
		success:  lipgloss.NewStyle().Foreground(colSuccess).Bold(true),
		danger:   lipgloss.NewStyle().Foreground(colDanger).Bold(true),
		card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Padding(1, 2),
		inputBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBorder).
			Padding(0, 1),
		barEmpty: lipgloss.NewStyle().Foreground(colBorder),
	}

	t.listStyles = list.DefaultStyles(true)
	t.listStyles.NoItems = lipgloss.NewStyle().Foreground(colMuted).Italic(true)

	return t
}

// ---------- gradient ----------

type rgb struct{ r, g, b uint8 }

func mixRGB(a, b rgb, t float64) rgb {
	lerp := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t)
	}
	return rgb{lerp(a.r, b.r), lerp(a.g, b.g), lerp(a.b, b.b)}
}

func (c rgb) color() color.Color {
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b))
}

// gradientColor samples the blue -> lavender -> pink gradient at t in [0,1].
func gradientColor(t float64) color.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	last := len(gradientStops) - 1
	pos := t * float64(last)
	i := int(pos)
	if i >= last {
		i = last - 1
	}

	return mixRGB(gradientStops[i], gradientStops[i+1], pos-float64(i)).color()
}

// gradientText colours each character along the gradient.
func gradientText(text string) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}

	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if len(runes) > 1 {
			t = float64(i) / float64(len(runes)-1)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(gradientColor(t)).Bold(true).Render(string(r)))
	}
	return b.String()
}

// gradientRule draws a horizontal rule with the gradient across its width.
func gradientRule(width int) string {
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	for i := 0; i < width; i++ {
		t := 0.0
		if width > 1 {
			t = float64(i) / float64(width-1)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(gradientColor(t)).Render("─"))
	}
	return b.String()
}

// gradientBar draws `fraction` of the bar filled along the gradient.
func gradientBar(width int, fraction float64) string {
	if width <= 0 {
		return ""
	}
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}

	filled := int(float64(width) * fraction)
	var b strings.Builder
	for i := 0; i < width; i++ {
		t := 0.0
		if width > 1 {
			t = float64(i) / float64(width-1)
		}
		if i < filled {
			b.WriteString(lipgloss.NewStyle().Foreground(gradientColor(t)).Render("█"))
		} else {
			b.WriteString(theme.barEmpty.Render("░"))
		}
	}
	return b.String()
}

// ---------- components ----------

// newListDelegate returns the styled, single-line list delegate.
func newListDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = false

	// A left border renders once per row. Using a blank border for idle rows
	// and an arrow for the selected row gives a "> item" selector while
	// keeping every label aligned.
	normalBorder := lipgloss.Border{Left: " "}
	selectedBorder := lipgloss.Border{Left: "❯"}

	base := lipgloss.NewStyle().Padding(0, 0, 0, 1)

	s := d.Styles
	s.NormalTitle = base.
		Foreground(colMuted).
		Border(normalBorder, false, false, false, true).
		BorderForeground(colBorder)
	s.SelectedTitle = base.
		Foreground(colAccent2).
		Bold(true).
		Border(selectedBorder, false, false, false, true).
		BorderForeground(colAccent2)
	s.DimmedTitle = s.NormalTitle
	d.Styles = s

	return d
}

// styleList hides the list's built-in chrome (the view supplies its own) and
// applies the theme.
func styleList(l *list.Model) {
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetShowHelp(false)
	l.Styles = theme.listStyles
}

// styleInput applies the theme to a text input.
func styleInput(m *textinput.Model) {
	s := textinput.DefaultStyles(true)
	s.Focused.Prompt = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	s.Focused.Placeholder = lipgloss.NewStyle().Foreground(colMuted)
	s.Focused.Text = lipgloss.NewStyle().Foreground(colText)
	s.Blurred.Placeholder = lipgloss.NewStyle().Foreground(colMuted)
	s.Blurred.Text = lipgloss.NewStyle().Foreground(colMuted)
	s.Cursor = textinput.CursorStyle{
		Color: colAccent,
		Shape: tea.CursorBlock,
		Blink: true,
	}

	m.SetStyles(s)
	m.Prompt = "› "
}

// ---------- layout ----------

func cardWidth(termWidth int) int {
	w := termWidth - 4
	if w > maxCardWidth {
		w = maxCardWidth
	}
	if w > termWidth-2 {
		w = termWidth - 2
	}
	if w < minCardWidth {
		w = termWidth - 2
	}
	if w < 20 {
		w = 20
	}
	return w
}

// innerWidth is the usable width inside the card (border + padding removed).
func innerWidth(termWidth int) int {
	w := cardWidth(termWidth) - cardChromeX
	if w < 12 {
		w = 12
	}
	return w
}

// inputWidth is the text-input width that fits inside the input box.
func inputWidth(termWidth int) int {
	w := innerWidth(termWidth) - 4 // input box border + padding
	if w < 8 {
		w = 8
	}
	return w
}

// listSize is the size a list needs to fit inside the card.
func listSize(termWidth, termHeight int) (int, int) {
	w := innerWidth(termWidth)
	h := termHeight - cardChromeY
	if h < 3 {
		h = 3
	}
	return w, h
}

// ---------- rendering ----------

// styledView wraps content in a full-screen, themed Bubble Tea view.
func styledView(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	v.BackgroundColor = colBg
	v.ForegroundColor = colText
	return v
}

// renderCard draws the shared window chrome around a screen's body.
func renderCard(termWidth, termHeight int, title, subtitle, body, help string) string {
	if termWidth <= 0 {
		termWidth = 80
	}
	if termHeight <= 0 {
		termHeight = 24
	}

	w := cardWidth(termWidth)
	inner := innerWidth(termWidth)

	header := lipgloss.JoinHorizontal(lipgloss.Left,
		gradientText("Gopull"),
		theme.help.Render("  ·  "),
		theme.title.Render(title),
	)

	block := lipgloss.JoinVertical(lipgloss.Left,
		header,
		theme.subtitle.Width(inner).Render(subtitle),
		"",
		body,
		"",
		gradientRule(inner),
		help,
	)

	card := theme.card.Width(w).Render(block)
	return lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, card)
}

// renderHelp renders "key value" pairs joined by a subtle separator.
func renderHelp(pairs ...string) string {
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, theme.key.Render(pairs[i])+theme.help.Render(" "+pairs[i+1]))
	}
	return strings.Join(parts, theme.help.Render("   •   "))
}

// renderField renders a label/value row, wrapping the value to fit and
// aligning continuation lines under the value column.
func renderField(label, value string, totalWidth int) string {
	const labelWidth = 9
	valueWidth := totalWidth - labelWidth
	if valueWidth < 8 {
		valueWidth = 8
	}

	rendered := theme.value.Width(valueWidth).Render(value)
	rendered = strings.ReplaceAll(rendered, "\n", "\n"+strings.Repeat(" ", labelWidth))

	return theme.label.Width(labelWidth).Render(label) + rendered
}

// renderInput renders a text input inside a bordered field.
func renderInput(termWidth int, input textinput.Model) string {
	return theme.inputBox.Width(innerWidth(termWidth)).Render(input.View())
}

// renderProgress draws a full-width progress bar with the current status.
func renderProgress(termWidth int, progress float64, status string) string {
	width := innerWidth(termWidth)
	if status == "" {
		status = "working"
	}

	if progress < 0 {
		return theme.help.Render(status+"...") + "\n\n" +
			theme.barEmpty.Render(strings.Repeat("░", width))
	}

	bar := gradientBar(width, progress)
	return theme.help.Render(status) + "\n\n" +
		bar + "\n" +
		theme.title.Render(fmt.Sprintf("%.0f%%", progress*100))
}

func renderSuccess(text string) string { return theme.success.Render(text) }
func renderNote(text string) string    { return theme.note.Render(text) }

func renderDanger(text string, width int) string {
	return theme.danger.Width(width).Render(text)
}
