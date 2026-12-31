package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	home       = mustHome()
	configDir  = filepath.Join(home, ".config", "ai-switch")
	backupDir  = filepath.Join(configDir, "backups")
	agyDir     = filepath.Join(configDir, "agy-profiles")
	codexDir   = filepath.Join(configDir, "codex-profiles")
	claudeDir  = filepath.Join(configDir, "claude-profiles")
	agySetting = filepath.Join(home, ".gemini", "antigravity-cli", "settings.json")
	agyEnv     = filepath.Join(home, ".gemini", ".env")
	codexHome  = envOr("CODEX_HOME", filepath.Join(home, ".codex"))
	codexConf  = filepath.Join(codexHome, "config.toml")
	codexAuth  = filepath.Join(codexHome, "auth.json")
	claudeConf = filepath.Join(envOr("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude")), "settings.json")
)

func mustHome() string {
	h, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "无法确定 HOME：", err)
		os.Exit(1)
	}
	return h
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func initConfig() error {
	for _, d := range []string{backupDir, agyDir, codexDir, claudeDir, apiDir, grokDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func timestamp() string { return time.Now().Format("20060102_150405") }

func newBackup(kind string) (string, error) {
	d := filepath.Join(backupDir, kind+"-"+timestamp())
	return d, os.MkdirAll(d, 0o700)
}

// copyIfExists 复制文件（保留 0600 权限，凭据文件不外泄）。
func copyIfExists(src, dst string) error {
	data, err := os.ReadFile(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	data := bytes.TrimRight(buf.Bytes(), "\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func jsonFiles(dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	return m
}

// writeRawJSON 原样（保留键顺序）缩进写入已有 JSON 文本。
func writeRawJSON(path string, raw []byte) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		return err
	}
	buf.WriteByte('\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o600)
}
