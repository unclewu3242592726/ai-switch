package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Grok CLI 通过环境变量读取配置（XAI_API_KEY、GROK_MODELS_BASE_URL）。
// 启用某个 Profile 时写出 grok-active.env，由 shell 里的 grok() 包装函数 source 后运行 CLI；
// 切回官方时删除该文件即可。
var (
	grokDir        = filepath.Join(configDir, "grok-profiles")
	grokActiveEnv  = filepath.Join(configDir, "grok-active.env")
	grokActiveJSON = filepath.Join(configDir, "grok-active.json")
	grokKeys       = []string{"XAI_API_KEY", "GROK_MODELS_BASE_URL"}
	grokOfficial   = "官方（清除中转配置）"
)

type grokProfile struct {
	Description string            `json:"description"`
	Created     string            `json:"created"`
	Env         map[string]string `json:"env"`
}

func currentGrokEnv() map[string]string {
	env := map[string]string{}
	if readJSON(grokActiveJSON, &env) != nil || env["XAI_API_KEY"] == "" {
		return nil
	}
	return env
}

func grokModeLabel() string {
	if env := currentGrokEnv(); env != nil {
		return "中转: " + orStr(env["GROK_MODELS_BASE_URL"], "默认端点")
	}
	return "官方"
}

func listGrokProfiles() []namedProfile {
	var res []namedProfile
	for _, f := range jsonFiles(grokDir) {
		var p grokProfile
		_ = readJSON(f, &p)
		res = append(res, namedProfile{strings.TrimSuffix(filepath.Base(f), ".json"), p.Description})
	}
	return res
}

func grokExports(env map[string]string) string {
	var b strings.Builder
	for _, k := range grokKeys {
		if v := env[k]; v != "" {
			fmt.Fprintf(&b, "export %s=%s\n", k, shellQuote([]string{v}))
		}
	}
	return b.String()
}

func activateGrok(env map[string]string) error {
	if err := writeJSON(grokActiveJSON, env); err != nil {
		return err
	}
	return os.WriteFile(grokActiveEnv, []byte(grokExports(env)), 0o600)
}

func deactivateGrok() error {
	var err error
	for _, f := range []string{grokActiveEnv, grokActiveJSON} {
		if e := os.Remove(f); e != nil && !os.IsNotExist(e) && err == nil {
			err = e
		}
	}
	return err
}

func saveGrokProfile() {
	env := currentGrokEnv()
	if env == nil {
		// 未启用时回退到当前 shell 环境变量
		env = map[string]string{}
		for _, k := range grokKeys {
			if v := os.Getenv(k); v != "" {
				env[k] = v
			}
		}
	}
	if env["XAI_API_KEY"] == "" {
		errf("未找到 XAI_API_KEY：请先启用一个 Grok 配置，或在当前 shell 中 export XAI_API_KEY")
		return
	}
	fmt.Println(styled(cGrok, "当前 Grok 端点: ") + sBold.Render(orStr(env["GROK_MODELS_BASE_URL"], "默认")) + "\n")
	name := input("Profile 名称> ", "输入 profile 名称 (如: proxy)", "")
	if !validName(name) {
		errf("取消保存（名称为空或含非法字符）")
		return
	}
	desc := input("描述> ", "简短描述", orStr(env["GROK_MODELS_BASE_URL"], ""))
	p := grokProfile{Description: desc, Created: time.Now().Format(time.RFC3339), Env: env}
	if err := writeJSON(filepath.Join(grokDir, name+".json"), p); err != nil {
		errf("保存失败: %v", err)
		return
	}
	okf("Grok profile '%s' 已保存 (%s)", name, desc)
}

func switchGrokProfile() {
	ps := listGrokProfiles()
	dimf("当前模式: %s\n", grokModeLabel())
	idx := choose("选择 Grok 配置:", append(labels(ps), grokOfficial))
	if idx < 0 {
		return
	}
	if bk, err := newBackup("grok"); err == nil {
		_ = copyIfExists(grokActiveEnv, filepath.Join(bk, "grok-active.env"))
	}
	if idx == len(ps) {
		if err := deactivateGrok(); err != nil {
			errf("清除失败: %v", err)
			return
		}
		okf("Grok 已切回官方")
	} else {
		var p grokProfile
		if err := readJSON(filepath.Join(grokDir, ps[idx].Name+".json"), &p); err != nil || p.Env["XAI_API_KEY"] == "" {
			errf("Profile 文件无效")
			return
		}
		if err := activateGrok(p.Env); err != nil {
			errf("切换失败: %v", err)
			return
		}
		okf("Grok 已切换到: %s (%s)", ps[idx].Name, orStr(p.Env["GROK_MODELS_BASE_URL"], "默认端点"))
	}
	warnf("提示: 需在已加载 ai-switch 的 zsh 中运行 grok（source ~/.zshrc），并重启 grok")
}
