package opencode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestModelKey(t *testing.T) {
	if got := modelKey("auto:smart"); got != "auto-smart" {
		t.Fatalf("got %q", got)
	}
	if got := modelKey("vendor/model:latest"); got != "vendor-model-latest" {
		t.Fatalf("got %q", got)
	}
}

func TestWriteConfigUsesFreeLLMAPIAndRestrictsTools(t *testing.T) {
	dir := t.TempDir()
	client := New("opencode", "http://localhost:3001/v1", "secret", "auto:smart")
	if err := client.writeConfig(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Model     string `json:"model"`
		Providers map[string]struct {
			Package  string   `json:"package"`
			Env      []string `json:"env"`
			Settings struct {
				BaseURL string `json:"baseURL"`
			} `json:"settings"`
			Models map[string]struct {
				ModelID string `json:"modelID"`
			} `json:"models"`
		} `json:"providers"`
		Permissions []struct {
			Action   string `json:"action"`
			Resource string `json:"resource"`
			Effect   string `json:"effect"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	provider, ok := config.Providers["freellmapi"]
	if !ok {
		t.Fatal("FreeLLMAPI provider missing")
	}
	if config.Model != "freellmapi/auto-smart" || provider.Package != "@opencode/ai/providers/openai-compatible" || provider.Settings.BaseURL != "http://localhost:3001/v1" || provider.Models["auto-smart"].ModelID != "auto:smart" {
		t.Fatalf("unexpected provider config: %#v", config)
	}
	denied := map[string]bool{}
	for _, rule := range config.Permissions {
		if rule.Effect == "deny" {
			denied[rule.Action] = true
		}
	}
	for _, action := range []string{"external_directory", "shell", "subagent", "webfetch", "websearch", "execute"} {
		if !denied[action] {
			t.Errorf("expected %s to be denied", action)
		}
	}
}


func TestExtractTextEvents(t *testing.T) {
	output := "{\"type\":\"step_start\"}\n" +
		"{\"type\":\"text\",\"part\":{\"type\":\"text\",\"text\":\"CAUSA: limite 429.\"}}\n" +
		"{\"type\":\"text\",\"part\":{\"type\":\"text\",\"text\":\" AÇÃO: trocar modelo.\"}}\n"
	got := extractTextEvents(output)
	want := "CAUSA: limite 429. AÇÃO: trocar modelo."
	if got != want { t.Fatalf("got %q, want %q", got, want) }
}
