package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AGY 的 Gemini API 模式：settings.json 里 modelProvider=gemini，
// 且运行 agy 时环境里有 GEMINI_API_KEY（可选 GOOGLE_GEMINI_BASE_URL）。
// agy 不读取 ~/.gemini/.env，因此由 shell 包装函数 source activeEnvFile 注入。
var (
	apiDir         = filepath.Join(configDir, "gemini-profiles") // 沿用旧目录，免迁移
	activeEnvFile  = filepath.Join(configDir, "gemini-active.env")
	activeJSONFile = filepath.Join(configDir, "gemini-active.json")
	prevModelFile  = filepath.Join(configDir, "gemini-prev.json")
	apiKeys        = []string{"GEMINI_API_KEY", "GOOGLE_GEMINI_BASE_URL", "GEMINI_MODEL"}
)

type apiProfile struct {
	Description string            `json:"description"`
	Created     string            `json:"created"`
	Env         map[string]string `json:"env"`
}

// currentAPIEnv 返回当前启用的 API 配置；未启用返回 nil。
func currentAPIEnv() map[string]string {
	env := map[string]string{}
	if readJSON(activeJSONFile, &env) != nil || env["GEMINI_API_KEY"] == "" {
		return nil
	}
	return env
}

func apiModeLabel() string {
	if env := currentAPIEnv(); env != nil {
		return "API: " + orStr(env["GOOGLE_GEMINI_BASE_URL"], "官方端点")
	}
	return "官方 OAuth"
}

func listAPIProfiles() []namedProfile {
	var res []namedProfile
	for _, f := range jsonFiles(apiDir) {
		var p apiProfile
		_ = readJSON(f, &p)
		res = append(res, namedProfile{strings.TrimSuffix(filepath.Base(f), ".json"), p.Description})
	}
	return res
}

// patchJSON 读取 JSON 对象文件（保留数字精度），交给 fn 修改后写回。
func patchJSON(path string, fn func(map[string]any) error) error {
	settings := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		dec := json.NewDecoder(strings.NewReader(string(b)))
		dec.UseNumber()
		if err := dec.Decode(&settings); err != nil {
			return fmt.Errorf("%s 不是合法 JSON: %w", path, err)
		}
	}
	if err := fn(settings); err != nil {
		return err
	}
	return writeJSON(path, settings)
}

// agyModelLabel 把 gemini-2.5-pro 转成 agy 使用的 "Gemini 2.5 Pro (Medium)"。
func agyModelLabel(m string) string {
	if m == "" || strings.Contains(m, "(") {
		return m
	}
	parts := strings.Split(m, "-")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ") + " (Medium)"
}

func shellExports(env map[string]string) string {
	var b strings.Builder
	for _, k := range apiKeys {
		if v := env[k]; v != "" {
			fmt.Fprintf(&b, "export %s=%s\n", k, shellQuote([]string{v}))
		}
	}
	return b.String()
}

// activateAPI 让 agy 走 Gemini API。
func activateAPI(env map[string]string) error {
	err := patchJSON(agySetting, func(st map[string]any) error {
		if st["modelProvider"] != "gemini" { // 仅首次切入时记录原模型
			if m, ok := st["model"]; ok {
				_ = writeJSON(prevModelFile, map[string]any{"model": m})
			}
		}
		st["modelProvider"] = "gemini"
		if m := agyModelLabel(env["GEMINI_MODEL"]); m != "" {
			st["model"] = m
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := writeJSON(activeJSONFile, env); err != nil {
		return err
	}
	return os.WriteFile(activeEnvFile, []byte(shellExports(env)), 0o600)
}

// deactivateAPI 清除 API 模式并恢复切入前的模型（若有）。
func deactivateAPI() error {
	err := patchJSON(agySetting, func(st map[string]any) error {
		if st["modelProvider"] == "gemini" {
			delete(st, "modelProvider")
			prev := map[string]any{}
			if readJSON(prevModelFile, &prev) == nil {
				if m, ok := prev["model"]; ok {
					st["model"] = m
				}
			}
		}
		return nil
	})
	for _, f := range []string{activeEnvFile, activeJSONFile, prevModelFile} {
		if e := os.Remove(f); e != nil && !os.IsNotExist(e) && err == nil {
			err = e
		}
	}
	return err
}

func saveAPIProfile(env map[string]string) {
	fmt.Println(styled(cAGY, "当前 AGY API 端点: ") + sBold.Render(orStr(env["GOOGLE_GEMINI_BASE_URL"], "官方")) + "\n")
	name := input("Profile 名称> ", "输入 profile 名称 (如: proxy)", "")
	if !validName(name) {
		errf("取消保存（名称为空或含非法字符）")
		return
	}
	desc := input("描述> ", "简短描述", orStr(env["GOOGLE_GEMINI_BASE_URL"], ""))
	p := apiProfile{Description: desc, Created: time.Now().Format(time.RFC3339), Env: env}
	if err := writeJSON(filepath.Join(apiDir, name+".json"), p); err != nil {
		errf("保存失败: %v", err)
		return
	}
	okf("AGY API profile '%s' 已保存 (%s)", name, desc)
}

func switchToAPIProfile(name string) {
	var p apiProfile
	if err := readJSON(filepath.Join(apiDir, name+".json"), &p); err != nil || p.Env["GEMINI_API_KEY"] == "" {
		errf("Profile 文件无效")
		return
	}
	if err := activateAPI(p.Env); err != nil {
		errf("切换失败: %v", err)
		return
	}
	okf("AGY 已切换到 API: %s (%s)", name, orStr(p.Env["GOOGLE_GEMINI_BASE_URL"], "官方端点"))
}
