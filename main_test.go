package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func keyring(v any) string {
	b, _ := json.Marshal(v)
	return "go-keyring-base64:" + base64.StdEncoding.EncodeToString(b)
}

func TestAgyEmailNewFormat(t *testing.T) {
	raw := keyring(map[string]any{"token": map[string]any{}, "id_token_email": "a@b.com"})
	if got := agyEmailFromToken(raw); got != "a@b.com" {
		t.Fatalf("got %q", got)
	}
}

func TestAgyEmailLegacyJWT(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"old@b.com"}`))
	raw := keyring(map[string]any{"id_token": "h." + payload + ".s"})
	if got := agyEmailFromToken(raw); got != "old@b.com" {
		t.Fatalf("got %q", got)
	}
}

func TestAgyEmailFallbacks(t *testing.T) {
	if got := agyEmailFromToken(keyring(map[string]any{})); !strings.Contains(got, "无法获取邮箱") {
		t.Fatalf("got %q", got)
	}
	if got := agyEmailFromToken("go-keyring-base64:!!!"); !strings.Contains(got, "解析失败") {
		t.Fatalf("got %q", got)
	}
	if got := agyEmailFromToken(""); got != notConfigured {
		t.Fatalf("got %q", got)
	}
}

func TestParseCodexConfig(t *testing.T) {
	ci := parseCodexConfig("model = \"gpt-x\"\n[model_providers.p]\nname = \"Proxy\"\nbase_url = \"https://h/v1\"\nwire_api = \"responses\"\n")
	if !ci.Official || ci.Model != "gpt-x" {
		t.Fatalf("%+v", ci)
	}
	ci = parseCodexConfig("model_provider = \"p\"\nmodel = \"m\"\n[model_providers.p]\nname = \"Proxy\" # c\nbase_url = \"https://h/v1\"\nwire_api = \"responses\"\n")
	if ci.Official || ci.Mode != "中转: Proxy" || ci.BaseURL != "https://h/v1" || ci.WireAPI != "responses" {
		t.Fatalf("%+v", ci)
	}
}

func TestResumeCommand(t *testing.T) {
	th := thread{ID: "id1"}
	cfg := map[string]any{"model_provider": "p\"x", "model": "m", "model_reasoning_effort": "high"}
	cmd, err := resumeCommand(th, cfg, "/w", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"codex", "resume", "id1", "-C", "/w", "-c", `model_provider="p\"x"`, "--model", "m", "-c", `model_reasoning_effort="high"`}
	if strings.Join(cmd, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("%q", cmd)
	}
	if _, err := resumeCommand(th, map[string]any{}, "/w", ""); err == nil {
		t.Fatal("expected missing-model error")
	}
}

func TestCleanAndValidName(t *testing.T) {
	if got := clean("a\x1b[31m\n b"); strings.ContainsAny(got, "\x1b\n") {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"", "..", "a/b"} {
		if validName(bad) {
			t.Fatalf("%q should be invalid", bad)
		}
	}
}

func TestAgyProviderRoundTrip(t *testing.T) {
	dir := t.TempDir()
	agySetting = dir + "/settings.json"
	prevModelFile = dir + "/prev.json"
	activeEnvFile = dir + "/active.env"
	activeJSONFile = dir + "/active.json"
	if err := os.WriteFile(agySetting, []byte(`{"model":"Claude Sonnet 4 (Medium)","n":12345678901234567890}`), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"GEMINI_API_KEY": "k'1", "GEMINI_MODEL": "gemini-2.5-pro", "GOOGLE_GEMINI_BASE_URL": "https://x"}
	if err := activateAPI(env); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(agySetting)
	if !strings.Contains(string(b), `"modelProvider": "gemini"`) || !strings.Contains(string(b), "Gemini 2.5 Pro (Medium)") || !strings.Contains(string(b), "12345678901234567890") {
		t.Fatalf("%s", b)
	}
	e, _ := os.ReadFile(activeEnvFile)
	if !strings.Contains(string(e), `export GEMINI_API_KEY='k'"'"'1'`) {
		t.Fatalf("%s", e)
	}
	if got := currentAPIEnv(); got["GEMINI_API_KEY"] != "k'1" {
		t.Fatalf("%v", got)
	}
	if err := deactivateAPI(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(agySetting)
	if strings.Contains(string(b), "modelProvider") || !strings.Contains(string(b), "Claude Sonnet 4 (Medium)") || currentAPIEnv() != nil {
		t.Fatalf("%s", b)
	}
}

func TestGrokActivateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	grokActiveEnv, grokActiveJSON = dir+"/a.env", dir+"/a.json"
	env := map[string]string{"XAI_API_KEY": "k", "GROK_MODELS_BASE_URL": "https://h/v1"}
	if err := activateGrok(env); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(grokActiveEnv)
	if !strings.Contains(string(b), "export XAI_API_KEY=k") || currentGrokEnv()["GROK_MODELS_BASE_URL"] != "https://h/v1" {
		t.Fatalf("%s", b)
	}
	if err := deactivateGrok(); err != nil || currentGrokEnv() != nil {
		t.Fatal("not cleared")
	}
}
