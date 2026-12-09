package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigRedacted(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Providers.Gemini.APIKey = "gemini-secret-key"
	cfg.ModelList = []ModelConfig{
		{ModelName: "test-model", Model: "openai/gpt-4o", APIKey: "model-list-secret"},
	}
	cfg.Channels.Discord.Token = "discord-bot-token"
	cfg.Channels.WeCom.EncodingAESKey = "wecom-aes-key"
	cfg.Channels.WeCom.WebhookURL = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=secret"
	cfg.Channels.Instagram.VerifyToken = "ig-verify-token"
	cfg.Channels.Gmail.Token = "gmail-oauth-token"
	cfg.Channels.Gmail.CredentialsJSON = `{"client_secret":"gmail-client-secret"}`
	cfg.Channels.Calendar.Token = "calendar-oauth-token"
	cfg.Channels.Calendar.CredentialsJSON = `{"client_secret":"calendar-client-secret"}`
	cfg.Tools.Web.Brave.APIKey = "brave-single-key"
	cfg.Tools.Web.Brave.APIKeys = []string{"brave-key-1", "brave-key-2"}
	cfg.Tools.Web.Tavily.APIKeys = []string{"tavily-key-1"}
	cfg.Tools.Web.Perplexity.APIKeys = []string{"pplx-key-1"}
	cfg.Tools.Skills.Github.Token = "ghp_secret"
	cfg.Tools.Skills.Registries.ClawHub.AuthToken = "clawhub-secret"
	cfg.Tools.MCP.Servers = map[string]MCPServerConfig{
		"demo": {
			Enabled: true,
			Command: "npx",
			Env:     map[string]string{"API_TOKEN": "mcp-env-secret", "EMPTY": ""},
			Headers: map[string]string{"Authorization": "Bearer mcp-header-secret"},
		},
	}

	redacted := cfg.Redacted()

	data, err := json.Marshal(redacted)
	if err != nil {
		t.Fatalf("json.Marshal(redacted): %v", err)
	}
	serialized := string(data)

	secrets := []string{
		"gemini-secret-key",
		"model-list-secret",
		"discord-bot-token",
		"wecom-aes-key",
		"cgi-bin/webhook/send?key=secret",
		"ig-verify-token",
		"gmail-oauth-token",
		"gmail-client-secret",
		"calendar-oauth-token",
		"calendar-client-secret",
		"brave-single-key",
		"brave-key-1",
		"brave-key-2",
		"tavily-key-1",
		"pplx-key-1",
		"ghp_secret",
		"clawhub-secret",
		"mcp-env-secret",
		"mcp-header-secret",
	}
	for _, s := range secrets {
		if strings.Contains(serialized, s) {
			t.Errorf("redacted config JSON leaked secret %q", s)
		}
	}

	if redacted.Providers.Gemini.APIKey != redactedPlaceholder {
		t.Errorf("Gemini.APIKey = %q, want %q", redacted.Providers.Gemini.APIKey, redactedPlaceholder)
	}
	if len(redacted.Tools.Web.Brave.APIKeys) != 2 || redacted.Tools.Web.Brave.APIKeys[0] != redactedPlaceholder {
		t.Errorf("Brave.APIKeys = %v, want redacted placeholders", redacted.Tools.Web.Brave.APIKeys)
	}
	if redacted.Tools.MCP.Servers["demo"].Env["EMPTY"] != "" {
		t.Errorf("empty env value should remain empty, got %q", redacted.Tools.MCP.Servers["demo"].Env["EMPTY"])
	}

	// Ensure original cfg was not mutated.
	if cfg.Providers.Gemini.APIKey != "gemini-secret-key" {
		t.Errorf("original cfg.Providers.Gemini.APIKey mutated to %q", cfg.Providers.Gemini.APIKey)
	}
	if cfg.Tools.Web.Brave.APIKeys[0] != "brave-key-1" {
		t.Errorf("original cfg.Tools.Web.Brave.APIKeys mutated to %v", cfg.Tools.Web.Brave.APIKeys)
	}
}
