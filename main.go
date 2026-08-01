package main

import (
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// tips is the active tip list, selected by the -lang flag.
// Default is Portuguese; the -lang=en flag switches to English.
var tips = tipsPT

// Tokyo Night inspired palette.
var (
	// One color per clock character (HH:MM:SS is exactly 8 runes).
	clockColors = []string{
		"#f7768e", // red
		"#ff9e64", // orange
		"#e0af68", // yellow
		"#9ece6a", // green
		"#73daca", // teal
		"#7dcfff", // blue
		"#bb9af7", // purple
		"#c0caf5", // lavender
	}
	tipColor = lipgloss.Color("#c0caf5")
	dimColor = lipgloss.AdaptiveColor{Light: "#4c4f69", Dark: "#565f89"}
)

type tickMsg time.Time

type model struct {
	width   int
	height  int
	now     time.Time
	hourKey int64
	minKey  int64
	tip     string
	footer  string
	lang    string
}

func newModel(lang string) model {
	now := time.Now()
	m := model{now: now, hourKey: now.Unix() / 3600, minKey: now.Unix() / 60, lang: lang}
	m.tip = tipForHour(lang, m.hourKey)
	m.footer = footerFor(now, lang)
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tickMsg:
		m.now = time.Time(msg)
		// Re-select the tip only when the hour bucket changes, never per tick.
		if hk := m.now.Unix() / 3600; hk != m.hourKey {
			m.hourKey = hk
			m.tip = tipForHour(m.lang, hk)
		}
		// Keep the "minutes until next hour" footer fresh once a minute.
		if mk := m.now.Unix() / 60; mk != m.minKey {
			m.minKey = mk
			m.footer = footerFor(m.now, m.lang)
		}
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	}
	return m, nil
}

// tipForHour deterministically picks the tip for the given hour bucket:
// FNV-1a hash of Unix/3600 mod len(tips). Same hour -> same tip.
func tipForHour(lang string, hourKey int64) string {
	if len(tips) == 0 {
		if lang == "en" {
			return "no tips available"
		}
		return "nenhuma dica disponível"
	}
	h := fnv.New32a()
	fmt.Fprintf(h, "%d", hourKey)
	idx := int(h.Sum32()) % len(tips)
	if idx < 0 {
		idx = -idx
	}
	return tips[idx]
}

func footerFor(now time.Time, lang string) string {
	if lang == "en" {
		return fmt.Sprintf("next tip in %dm", 60-now.Minute())
	}
	return fmt.Sprintf("próxima dica em %dm", 60-now.Minute())
}

func renderClock(t time.Time) string {
	s := t.Format("15:04:05")
	var b strings.Builder
	for i, r := range s {
		c := lipgloss.Color(clockColors[i%len(clockColors)])
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(c).Render(string(r)))
	}
	return b.String()
}

// row is one line of the view. dropOrder decides what gets removed when the
// pane is too short: lowest dropOrder disappears first. 0 means the row is
// essential (the clock and the tip) and is only ever truncated, never dropped.
type row struct {
	text      string
	dropOrder int
}

func countLines(rows []row) int {
	n := 0
	for _, r := range rows {
		c := strings.Count(r.text, "\n") + 1
		if strings.HasSuffix(r.text, "\n") {
			c--
		}
		n += c
	}
	return n
}

// truncateTip wraps tip to width and keeps at most lines rows, marking the
// cut with an ellipsis.
func truncateTip(tip string, width, lines int) string {
	if lines < 1 {
		lines = 1
	}
	plain := lipgloss.NewStyle().Width(width).Render(tip)
	parts := strings.Split(plain, "\n")
	if len(parts) <= lines {
		return lipgloss.NewStyle().Width(width).Foreground(tipColor).Render(tip)
	}
	kept := parts[:lines]
	kept[len(kept)-1] = kept[len(kept)-1][:len(kept[len(kept)-1])-1] + "…"
	return lipgloss.NewStyle().Width(width).Foreground(tipColor).Render(strings.Join(kept, "\n"))
}

func (m model) View() string {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80 // fallback until the first WindowSizeMsg arrives
	}
	margin := 2
	if w < 28 { // tiny terminals: drop margins so the clock and tip still fit
		margin = 0
	}
	inner := w - 2*margin
	if inner <= 0 {
		inner = 1
	}

	center := lipgloss.NewStyle().Width(inner).Align(lipgloss.Center)
	dim := lipgloss.NewStyle().Foreground(dimColor)

	clock := center.Render(renderClock(m.now))
	date := center.Render(dim.Render(m.now.Format("Mon, 02 Jan 2006")))
	rule := center.Render(dim.Render(strings.Repeat("─", inner)))
	tipLabel := "◆ dica"
	if m.lang == "en" {
		tipLabel = "◆ tip"
	}
	label := center.Render(dim.Italic(true).Render(tipLabel))
	tip := lipgloss.NewStyle().Width(inner).Foreground(tipColor).Render(m.tip)
	footer := center.Render(dim.Faint(true).Render(m.footer))

	// Rows in display order. Bubble Tea clips overflow from the top of the
	// view, so we pre-drop expendable rows ourselves to keep the clock and
	// the tip visible on small panes.
	rows := []row{
		{clock, 0},
		{date, 1},
		{rule, 2},
		{label, 3},
		{tip, 0},
		{footer, 4},
	}
	if h > 0 {
		for countLines(rows) > h {
			drop, minOrder := -1, int(^uint(0)>>1)
			for i, r := range rows {
				if r.dropOrder > 0 && r.dropOrder < minOrder {
					minOrder, drop = r.dropOrder, i
				}
			}
			if drop < 0 {
				break
			}
			rows = append(rows[:drop], rows[drop+1:]...)
		}
		// The tip may still exceed the pane: truncate it to the rows left
		// after the other visible rows take their space.
		for i, r := range rows {
			if strings.Contains(r.text, "\n") { // the tip is the only multi-line row
				avail := h
				for j, other := range rows {
					if j != i {
						avail -= countLines([]row{other})
					}
				}
				rows[i].text = truncateTip(m.tip, inner, avail)
				break
			}
		}
	}

	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = r.text
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func main() {
	lang := flag.String("lang", "pt", "idioma das dicas: pt (padrão) ou en")
	flag.Parse()
	switch strings.ToLower(*lang) {
	case "pt":
	case "en":
		tips = tipsEN
	default:
		flag.Usage()
		os.Exit(2)
	}
	os.Stdout.WriteString("\x1b[2J\x1b[3J\x1b[H")
	p := tea.NewProgram(newModel(strings.ToLower(*lang)))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
