package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// 统一配色（256 色，深浅终端都可读）。
var (
	cAccent  = lipgloss.Color("212")
	cAGY     = lipgloss.Color("141")
	cCodex   = lipgloss.Color("75")
	cClaude  = lipgloss.Color("78")
	cGrok    = lipgloss.Color("208")
	cMuted   = lipgloss.Color("244")
	cOK      = lipgloss.Color("78")
	cWarn    = lipgloss.Color("214")
	cErr     = lipgloss.Color("203")
	sMuted   = lipgloss.NewStyle().Foreground(cMuted)
	sBold    = lipgloss.NewStyle().Bold(true)
	sKey     = lipgloss.NewStyle().Foreground(cMuted).Width(10)
	sBanner  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cAccent).Padding(0, 2)
	sTitle   = lipgloss.NewStyle().Bold(true).Foreground(cAccent)
	huhTheme = huh.ThemeCharm()
)

func newForm(f huh.Field) *huh.Form {
	km := huh.NewDefaultKeyMap()
	km.Quit = key.NewBinding(key.WithKeys("ctrl+c", "esc"), key.WithHelp("esc", "取消"))
	return huh.NewForm(huh.NewGroup(f)).WithTheme(huhTheme).WithKeyMap(km)
}

// pick 展示可选列表；filter=true 时支持输入搜索。取消返回 -1。
func pick(header string, items []string, filter bool) int {
	if len(items) == 0 {
		return -1
	}
	h := len(items) + 2
	if h > 15 {
		h = 15
	}
	idx := -1
	opts := make([]huh.Option[int], len(items))
	for i, it := range items {
		opts[i] = huh.NewOption(it, i)
	}
	sel := huh.NewSelect[int]().Title(header).Options(opts...).Height(h).Value(&idx)
	if filter {
		sel = sel.Filtering(true)
	}
	if err := newForm(sel).Run(); err != nil {
		return -1
	}
	return idx
}

func choose(header string, items []string) int { return pick(header, items, false) }

func input(prompt, placeholder, value string) string {
	v := value
	in := huh.NewInput().Title(strings.TrimRight(strings.TrimSuffix(prompt, "> "), " ")).
		Placeholder(placeholder).Value(&v)
	if err := newForm(in).Run(); err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

func confirm(prompt string) bool {
	ok := false
	c := huh.NewConfirm().Title(prompt).Affirmative("是").Negative("否").Value(&ok)
	if err := newForm(c).Run(); err != nil {
		return false
	}
	return ok
}

// box 输出圆角横幅，第一行加粗强调色。
func box(lines ...string) {
	for i, l := range lines {
		if i == 0 {
			lines[i] = sTitle.Render(l)
		} else {
			lines[i] = sMuted.Render(l)
		}
	}
	fmt.Println()
	fmt.Println(sBanner.Render(strings.Join(lines, "\n")))
}

type row struct{ k, v string }

// card 渲染带彩色标题的状态卡片。
func card(color lipgloss.Color, title string, rows []row) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(color).Render(title))
	for _, r := range rows {
		b.WriteString("\n" + sKey.Render(r.k) + sBold.Render(r.v))
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).
		Padding(0, 2).Width(56).Render(b.String())
}

func styled(c lipgloss.Color, s string) string { return lipgloss.NewStyle().Foreground(c).Render(s) }

func okf(format string, a ...any) {
	fmt.Println(styled(cOK, "✓ "+fmt.Sprintf(format, a...)))
}
func warnf(format string, a ...any) { fmt.Println(styled(cWarn, fmt.Sprintf(format, a...))) }
func errf(format string, a ...any)  { fmt.Println(styled(cErr, "✗ "+fmt.Sprintf(format, a...))) }
func dimf(format string, a ...any)  { fmt.Println(sMuted.Render(fmt.Sprintf(format, a...))) }

func stderrf(format string, a ...any) {
	fmt.Fprintln(os.Stderr, styled(cErr, fmt.Sprintf(format, a...)))
}
