package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type claudeProfile struct {
	Description string          `json:"description"`
	Created     string          `json:"created"`
	Settings    json.RawMessage `json:"settings"`
}

// claudeBaseURL 返回 settings.json 中的 ANTHROPIC_BASE_URL；ok=false 表示文件不存在。
func claudeBaseURL() (url string, ok bool) {
	b, err := os.ReadFile(claudeConf)
	if err != nil {
		return "", false
	}
	var s struct {
		Env map[string]any `json:"env"`
	}
	if json.Unmarshal(b, &s) == nil {
		if u, _ := s.Env["ANTHROPIC_BASE_URL"].(string); u != "" {
			url = u
		}
	}
	return url, true
}

func listClaudeProfiles() []namedProfile {
	var res []namedProfile
	for _, f := range jsonFiles(claudeDir) {
		var p claudeProfile
		_ = readJSON(f, &p)
		res = append(res, namedProfile{strings.TrimSuffix(filepath.Base(f), ".json"), p.Description})
	}
	return res
}

func saveClaudeProfile() {
	b, err := os.ReadFile(claudeConf)
	if err != nil || !json.Valid(b) {
		errf("Claude Code settings.json 不存在或不是合法 JSON")
		return
	}
	url, _ := claudeBaseURL()
	fmt.Println(styled(cClaude, "当前 Claude Code 端点: ") + sBold.Render(orStr(url, "官方")) + "\n")
	name := input("Profile 名称> ", "输入 profile 名称 (如: official, proxy)", "")
	if !validName(name) {
		errf("取消保存（名称为空或含非法字符）")
		return
	}
	desc := input("描述> ", "简短描述 (如: 官方, 中转)", "")
	p := claudeProfile{Description: desc, Created: time.Now().Format(time.RFC3339), Settings: b}
	if err := writeJSON(filepath.Join(claudeDir, name+".json"), p); err != nil {
		errf("保存失败: %v", err)
		return
	}
	okf("Claude profile '%s' 已保存 (%s)", name, desc)
}

func switchClaudeProfile() {
	ps := listClaudeProfiles()
	if len(ps) == 0 {
		warnf("⚠ 没有已保存的 Claude profile")
		return
	}
	idx := choose("选择 Claude Code Profile:", labels(ps))
	if idx < 0 {
		return
	}
	name := ps[idx].Name
	var p claudeProfile
	if err := readJSON(filepath.Join(claudeDir, name+".json"), &p); err != nil || len(p.Settings) == 0 {
		errf("Profile 文件读取失败")
		return
	}
	bk, err := newBackup("claude")
	if err != nil {
		errf("创建备份失败: %v", err)
		return
	}
	_ = copyIfExists(claudeConf, filepath.Join(bk, "settings.json"))
	if err := writeRawJSON(claudeConf, p.Settings); err != nil {
		errf("写入失败: %v", err)
		return
	}
	okf("Claude Code 已切换到: %s", name)
	warnf("请重启 claude 以使新配置生效")
}
