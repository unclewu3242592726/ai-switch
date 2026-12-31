package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	keychainService = "gemini"
	keychainAccount = "antigravity"
	notConfigured   = "未配置"
)

func keychainRead() (string, error) {
	out, err := exec.Command("security", "find-generic-password",
		"-s", keychainService, "-a", keychainAccount, "-w").Output()
	return strings.TrimSpace(string(out)), err
}

func keychainWrite(token string) error {
	_ = exec.Command("security", "delete-generic-password",
		"-s", keychainService, "-a", keychainAccount).Run()
	return exec.Command("security", "add-generic-password",
		"-s", keychainService, "-a", keychainAccount, "-w", token).Run()
}

func b64decode(s string) ([]byte, error) {
	s = strings.TrimRight(s, "=")
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// agyEmailFromToken 解析 Keychain 载荷。新版 AGY 直接存 id_token_email；
// 旧版只有 id_token（JWT），需解码 payload 取 email。
func agyEmailFromToken(raw string) string {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "go-keyring-base64:")
	if raw == "" {
		return notConfigured
	}
	b, err := b64decode(raw)
	if err != nil {
		return "已登录 (解析失败)"
	}
	var data struct {
		IDToken      string `json:"id_token"`
		IDTokenEmail string `json:"id_token_email"`
	}
	if json.Unmarshal(b, &data) != nil {
		return "已登录 (解析失败)"
	}
	if data.IDTokenEmail != "" {
		return data.IDTokenEmail
	}
	if parts := strings.Split(data.IDToken, "."); len(parts) >= 2 {
		if p, err := b64decode(parts[1]); err == nil {
			var info struct {
				Email string `json:"email"`
			}
			if json.Unmarshal(p, &info) == nil && info.Email != "" {
				return info.Email
			}
		}
	}
	return "已登录 (无法获取邮箱)"
}

func currentAgyAccount() string {
	raw, err := keychainRead()
	if err != nil || raw == "" {
		return notConfigured
	}
	return agyEmailFromToken(raw)
}

type agyProfile struct {
	Email         string          `json:"email"`
	Created       string          `json:"created"`
	KeychainToken string          `json:"keychain_token"`
	Settings      json.RawMessage `json:"settings,omitempty"`
	DotEnv        *string         `json:"dot_env,omitempty"`
}

type namedProfile struct{ Name, Desc string }

func listAgyProfiles() []namedProfile {
	var res []namedProfile
	for _, f := range jsonFiles(agyDir) {
		var p agyProfile
		email := "unknown"
		if readJSON(f, &p) == nil && p.Email != "" {
			email = p.Email
		}
		res = append(res, namedProfile{strings.TrimSuffix(filepath.Base(f), ".json"), email})
	}
	return res
}

func saveAgyProfile() {
	if env := currentAPIEnv(); env != nil {
		saveAPIProfile(env)
		return
	}
	email := currentAgyAccount()
	token, _ := keychainRead()
	if email == notConfigured || token == "" {
		errf("AGY 尚未登录，请先运行 agy 登录")
		return
	}
	fmt.Println(styled(cAGY, "当前 AGY 账号: ") + sBold.Render(email) + "\n")
	name := input("Profile 名称> ", "输入 profile 名称 (如: main, work, backup)", "")
	if !validName(name) {
		errf("取消保存（名称为空或含非法字符）")
		return
	}
	p := agyProfile{Email: email, Created: time.Now().Format(time.RFC3339), KeychainToken: token}
	if b, err := os.ReadFile(agySetting); err == nil && json.Valid(b) {
		p.Settings = b
	}
	if b, err := os.ReadFile(agyEnv); err == nil {
		s := string(b)
		p.DotEnv = &s
	}
	if err := writeJSON(filepath.Join(agyDir, name+".json"), p); err != nil {
		errf("保存失败: %v", err)
		return
	}
	okf("AGY profile '%s' 已保存 (%s)", name, email)
}

func switchAgyProfile() {
	oauth, api := listAgyProfiles(), listAPIProfiles()
	if len(oauth)+len(api) == 0 {
		warnf("⚠ 没有已保存的 AGY profile")
		dimf("请先使用「保存当前配置」功能")
		return
	}
	dimf("当前账号: %s · 模式: %s\n", currentAgyAccount(), apiModeLabel())
	items := make([]string, 0, len(oauth)+len(api))
	for _, p := range oauth {
		items = append(items, p.Name+"  →  "+p.Desc+"  [OAuth]")
	}
	for _, p := range api {
		items = append(items, p.Name+"  →  "+p.Desc+"  [API]")
	}
	idx := choose("选择要切换的 AGY Profile:", items)
	if idx < 0 {
		return
	}
	if idx >= len(oauth) {
		backupAgy()
		switchToAPIProfile(api[idx-len(oauth)].Name)
		warnf("提示: 需在已加载 ai-switch 的 zsh 中运行 agy（source ~/.zshrc），并重启 agy")
		return
	}
	name := oauth[idx].Name
	var p agyProfile
	if err := readJSON(filepath.Join(agyDir, name+".json"), &p); err != nil {
		errf("Profile 文件读取失败: %v", err)
		return
	}
	bk, err := backupAgy()
	if err != nil {
		errf("创建备份失败: %v", err)
		return
	}

	if p.KeychainToken != "" {
		if err := keychainWrite(p.KeychainToken); err != nil {
			errf("写入 Keychain 失败: %v", err)
			return
		}
	}
	if len(p.Settings) > 0 {
		if err := writeRawJSON(agySetting, p.Settings); err != nil {
			errf("恢复 settings 失败: %v", err)
			return
		}
	}
	if p.DotEnv != nil {
		_ = os.WriteFile(agyEnv, []byte(*p.DotEnv), 0o600)
	} else {
		_ = os.Remove(agyEnv)
	}
	// 切到 OAuth 账号：确保退出 API 模式（profile 内旧 settings 也可能带 modelProvider）。
	if err := deactivateAPI(); err != nil {
		errf("退出 API 模式失败: %v", err)
		return
	}
	okf("AGY 已切换到: %s", p.Email)
	dimf("备份保存在: %s/", bk)
	warnf("提示: 请重启 agy 以使新账号生效")
}

func labels(ps []namedProfile) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name + "  →  " + p.Desc
	}
	return out
}

// validName 禁止路径分隔符，避免 profile 名逃出配置目录。
func validName(n string) bool {
	return n != "" && n != "." && n != ".." && !strings.ContainsAny(n, "/\\\x00")
}

func backupAgy() (string, error) {
	bk, err := newBackup("agy")
	if err != nil {
		return "", err
	}
	if cur, err := keychainRead(); err == nil && cur != "" {
		_ = os.WriteFile(filepath.Join(bk, "keychain_token_backup.txt"), []byte(cur+"\n"), 0o600)
	}
	_ = copyIfExists(agySetting, filepath.Join(bk, "settings.json"))
	_ = copyIfExists(agyEnv, filepath.Join(bk, ".env"))
	return bk, nil
}
