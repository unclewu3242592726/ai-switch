package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func listCodexProfiles() []namedProfile {
	var res []namedProfile
	entries, _ := os.ReadDir(codexDir)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		desc := "无描述"
		if b, err := os.ReadFile(filepath.Join(codexDir, e.Name(), "description.txt")); err == nil {
			desc = strings.TrimSpace(string(b))
		}
		res = append(res, namedProfile{e.Name(), desc})
	}
	return res
}

func printCodexInfo(ci codexInfo, withProvider bool) {
	rows := []row{{"模式", ci.Mode}}
	if withProvider && ci.ProviderName != "" {
		rows = append(rows, row{"Provider", ci.ProviderName})
	}
	rows = append(rows, row{"端点", orStr(ci.BaseURL, "https://api.openai.com")}, row{"模型", ci.Model})
	fmt.Println(card(cCodex, "Codex", rows))
}

func orStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func saveCodexProfile() {
	ci := getCodexInfo()
	fmt.Println(styled(cCodex, "当前 Codex 配置:"))
	printCodexInfo(ci, false)
	fmt.Println()
	sugName, sugDesc := "official", "OpenAI官方"
	if !ci.Official && ci.Provider != "" {
		sugName, sugDesc = ci.Provider, orStr(ci.ProviderName, "中转")
	}
	name := input("Profile 名称> ", "输入 profile 名称 (如: official, proxy, backup)", sugName)
	if !validName(name) {
		errf("取消保存（名称为空或含非法字符）")
		return
	}
	desc := input("描述> ", "简短描述 (如: OpenAI官方, 中转)", sugDesc)
	dir := filepath.Join(codexDir, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		errf("保存失败: %v", err)
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "description.txt"), []byte(desc+"\n"), 0o600)
	_ = copyIfExists(codexConf, filepath.Join(dir, "config.toml"))
	_ = copyIfExists(codexAuth, filepath.Join(dir, "auth.json"))
	okf("Codex profile '%s' 已保存 (%s)", name, desc)
	if !ci.Official && ci.Configured {
		if _, err := os.Stat(filepath.Join(codexDir, "official")); err != nil {
			fmt.Println()
			warnf("💡 提示：当前为中转配置，尚未保存「官方」profile。")
			dimf("如需切换至官方 OpenAI，请先在 ~/.codex/config.toml 移除 model_provider 行，")
			dimf("然后再运行「保存当前配置」并命名为 official。")
		}
	}
}

func switchCodexProfile() {
	ps := listCodexProfiles()
	if len(ps) == 0 {
		warnf("⚠ 没有已保存的 Codex profile")
		dimf("请先使用「保存当前配置」功能")
		return
	}
	dimf("当前模式: %s\n", getCodexInfo().Mode)
	idx := choose("选择要切换的 Codex Profile:", labels(ps))
	if idx < 0 {
		return
	}
	name := ps[idx].Name
	dir := filepath.Join(codexDir, name)
	bk, err := newBackup("codex")
	if err != nil {
		errf("创建备份失败: %v", err)
		return
	}
	_ = copyIfExists(codexConf, filepath.Join(bk, "config.toml"))
	_ = copyIfExists(codexAuth, filepath.Join(bk, "auth.json"))
	_ = os.MkdirAll(codexHome, 0o700)
	if err := copyIfExists(filepath.Join(dir, "config.toml"), codexConf); err != nil {
		errf("恢复 config.toml 失败: %v", err)
		return
	}
	if err := copyIfExists(filepath.Join(dir, "auth.json"), codexAuth); err != nil {
		errf("恢复 auth.json 失败: %v", err)
		return
	}
	okf("Codex 已切换到: %s", ps[idx].Desc)
	dimf("备份保存在: %s/", bk)
	fmt.Println()
	printCodexInfo(getCodexInfo(), true)
	fmt.Println()
	warnf("提示: 请重启 Codex 应用以使新配置生效")
}
