package main

import (
	"os"
	"strings"
)

type codexInfo struct {
	Mode, Provider, ProviderName, BaseURL, WireAPI, Model string
	Official                                              bool
	Configured                                            bool
}

func unquote(v string) string {
	v = strings.TrimSpace(v)
	if i := strings.Index(v, " #"); i >= 0 && !strings.HasPrefix(v, "\"") {
		v = strings.TrimSpace(v[:i])
	}
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		if j := strings.IndexByte(v[1:], v[0]); j >= 0 {
			return v[1 : 1+j]
		}
	}
	return v
}

// parseCodexConfig 只读取需要的字段：顶层 model / model_provider 和
// [model_providers.<id>] 里的 name / base_url / wire_api。
func parseCodexConfig(text string) codexInfo {
	top := map[string]string{}
	prov := map[string]map[string]string{}
	section := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = strings.Trim(strings.Trim(line, "[]"), " ")
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.Trim(strings.TrimSpace(k), "\"")
		if section == "" {
			top[k] = unquote(v)
		} else if id, found := strings.CutPrefix(section, "model_providers."); found {
			id = strings.Trim(id, "\"")
			if prov[id] == nil {
				prov[id] = map[string]string{}
			}
			prov[id][k] = unquote(v)
		}
	}
	info := codexInfo{Provider: top["model_provider"], Model: top["model"], Configured: true}
	if info.Model == "" {
		info.Model = "default"
	}
	if info.Provider == "" || info.Provider == "openai" {
		info.Official, info.Provider = true, "openai"
		info.Mode, info.BaseURL = "官方 (OpenAI)", "https://api.openai.com"
		return info
	}
	p := prov[info.Provider]
	info.ProviderName = p["name"]
	if info.ProviderName == "" {
		info.ProviderName = info.Provider
	}
	info.BaseURL = p["base_url"]
	if info.BaseURL == "" {
		info.BaseURL = "未知"
	}
	info.WireAPI = p["wire_api"]
	info.Mode = "中转: " + info.ProviderName
	return info
}

func getCodexInfo() codexInfo {
	b, err := os.ReadFile(codexConf)
	if err != nil {
		return codexInfo{Mode: notConfigured}
	}
	return parseCodexConfig(string(b))
}
