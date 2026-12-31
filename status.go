package main

import (
	"encoding/json"
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"os"
	"path/filepath"
)

func agyModel() string {
	b, err := os.ReadFile(agySetting)
	if err != nil {
		return "unknown"
	}
	var s struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(b, &s) != nil {
		return "unknown"
	}
	return orStr(s.Model, "default")
}

func showStatusShort() {
	ci := getCodexInfo()
	claude := "未安装"
	if u, ok := claudeBaseURL(); ok {
		claude = orStr(u, "官方")
	}
	fmt.Printf("AGY:%s | Codex:%s/%s | Claude:%s\n", currentAgyAccount(), ci.Mode, ci.Model, claude)
}

func countDir(dir string, dirs bool) int {
	if !dirs {
		return len(jsonFiles(dir))
	}
	n := 0
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() {
			n++
		}
	}
	return n
}

func showStatus() {
	ci := getCodexInfo()
	codexRows := []row{{"模式", ci.Mode}}
	if ci.ProviderName != "" {
		codexRows = append(codexRows, row{"Provider", ci.ProviderName})
	}
	codexRows = append(codexRows, row{"端点", orStr(ci.BaseURL, "https://api.openai.com")},
		row{"模型", ci.Model}, row{"API 类型", orStr(ci.WireAPI, "chat")})

	claude := "未安装"
	if u, ok := claudeBaseURL(); ok {
		if u == "" {
			claude = "官方 (Anthropic)"
		} else {
			claude = "中转: " + u
		}
	}
	fmt.Println()
	fmt.Println(card(cAGY, "● AGY (Gemini)", []row{{"账号", currentAgyAccount()}, {"模型", agyModel()}, {"认证", apiModeLabel()}}))
	fmt.Println(card(cCodex, "● Codex", codexRows))
	fmt.Println(card(cClaude, "● Claude Code", []row{{"模式", claude}}))
	fmt.Println(card(cGrok, "● Grok", []row{{"模式", grokModeLabel()}}))
	dimf("  已保存 Profile: AGY(%d) · Codex(%d) · Claude(%d)",
		countDir(agyDir, false), countDir(codexDir, true), countDir(claudeDir, false))
}

func manageProfiles() {
	type entry struct{ kind, name, label string }
	var all []entry
	section := func(color lipgloss.Color, title, kind string, ps []namedProfile) {
		fmt.Printf("\n%s\n", styled(color, "── "+title+" ──"))
		for _, p := range ps {
			fmt.Printf("  • %s  →  %s\n", p.Name, p.Desc)
			all = append(all, entry{kind, p.Name, fmt.Sprintf("%s: %s (%s)", kind, p.Name, p.Desc)})
		}
		if len(ps) == 0 {
			dimf("  (空)")
		}
	}
	section(cAGY, "AGY Profiles", "AGY", listAgyProfiles())
	section(cAGY, "AGY API Profiles", "AGY-API", listAPIProfiles())
	section(cCodex, "Codex Profiles", "Codex", listCodexProfiles())
	section(cClaude, "Claude Code Profiles", "Claude", listClaudeProfiles())
	section(cGrok, "Grok Profiles", "Grok", listGrokProfiles())
	fmt.Println()
	if len(all) == 0 || !confirm("是否删除某个 Profile?") {
		return
	}
	items := make([]string, len(all))
	for i, e := range all {
		items[i] = e.label
	}
	idx := choose("选择要删除的 Profile:", items)
	if idx < 0 {
		return
	}
	e := all[idx]
	if !confirm(fmt.Sprintf("确认删除 %s Profile '%s'?", e.kind, e.name)) {
		return
	}
	var err error
	switch e.kind {
	case "AGY":
		err = os.Remove(filepath.Join(agyDir, e.name+".json"))
	case "Codex":
		err = os.RemoveAll(filepath.Join(codexDir, e.name))
	case "Claude":
		err = os.Remove(filepath.Join(claudeDir, e.name+".json"))
	case "Grok":
		err = os.Remove(filepath.Join(grokDir, e.name+".json"))
	case "AGY-API":
		err = os.Remove(filepath.Join(apiDir, e.name+".json"))
	}
	if err != nil {
		errf("删除失败: %v", err)
		return
	}
	okf("已删除 %s Profile '%s'", e.kind, e.name)
}
