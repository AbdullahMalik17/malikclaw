package config

const redactedPlaceholder = "***REDACTED***"

func redactString(v string) string {
	if v == "" {
		return ""
	}
	return redactedPlaceholder
}

func redactStringSlice(vals []string) []string {
	if vals == nil {
		return nil
	}
	out := make([]string, len(vals))
	for i := range vals {
		if vals[i] != "" {
			out[i] = redactedPlaceholder
		}
	}
	return out
}

func redactStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if v != "" {
			out[k] = redactedPlaceholder
		} else {
			out[k] = ""
		}
	}
	return out
}

// Redacted returns a shallow-copied Config with sensitive credential fields
// (API keys, tokens, secrets, passwords, and webhook URLs) replaced by
// "***REDACTED***" when non-empty, leaving the original Config unmodified.
func (c *Config) Redacted() *Config {
	if c == nil {
		return nil
	}

	out := *c

	// Providers
	out.Providers.Anthropic.APIKey = redactString(out.Providers.Anthropic.APIKey)
	out.Providers.OpenAI.APIKey = redactString(out.Providers.OpenAI.APIKey)
	out.Providers.LiteLLM.APIKey = redactString(out.Providers.LiteLLM.APIKey)
	out.Providers.OpenRouter.APIKey = redactString(out.Providers.OpenRouter.APIKey)
	out.Providers.Groq.APIKey = redactString(out.Providers.Groq.APIKey)
	out.Providers.Zhipu.APIKey = redactString(out.Providers.Zhipu.APIKey)
	out.Providers.VLLM.APIKey = redactString(out.Providers.VLLM.APIKey)
	out.Providers.Gemini.APIKey = redactString(out.Providers.Gemini.APIKey)
	out.Providers.Nvidia.APIKey = redactString(out.Providers.Nvidia.APIKey)
	out.Providers.Ollama.APIKey = redactString(out.Providers.Ollama.APIKey)
	out.Providers.Moonshot.APIKey = redactString(out.Providers.Moonshot.APIKey)
	out.Providers.ShengSuanYun.APIKey = redactString(out.Providers.ShengSuanYun.APIKey)
	out.Providers.DeepSeek.APIKey = redactString(out.Providers.DeepSeek.APIKey)
	out.Providers.Cerebras.APIKey = redactString(out.Providers.Cerebras.APIKey)
	out.Providers.Vivgrid.APIKey = redactString(out.Providers.Vivgrid.APIKey)
	out.Providers.VolcEngine.APIKey = redactString(out.Providers.VolcEngine.APIKey)
	out.Providers.GitHubCopilot.APIKey = redactString(out.Providers.GitHubCopilot.APIKey)
	out.Providers.Antigravity.APIKey = redactString(out.Providers.Antigravity.APIKey)
	out.Providers.Qwen.APIKey = redactString(out.Providers.Qwen.APIKey)
	out.Providers.Mistral.APIKey = redactString(out.Providers.Mistral.APIKey)
	out.Providers.Avian.APIKey = redactString(out.Providers.Avian.APIKey)
	out.Providers.Minimax.APIKey = redactString(out.Providers.Minimax.APIKey)
	out.Providers.LongCat.APIKey = redactString(out.Providers.LongCat.APIKey)
	out.Providers.ModelScope.APIKey = redactString(out.Providers.ModelScope.APIKey)

	// ModelList
	if c.ModelList != nil {
		models := make([]ModelConfig, len(c.ModelList))
		copy(models, c.ModelList)
		for i := range models {
			models[i].APIKey = redactString(models[i].APIKey)
		}
		out.ModelList = models
	}

	// Channels
	out.Channels.Telegram.Token = redactString(out.Channels.Telegram.Token)
	out.Channels.Feishu.AppSecret = redactString(out.Channels.Feishu.AppSecret)
	out.Channels.Feishu.EncryptKey = redactString(out.Channels.Feishu.EncryptKey)
	out.Channels.Feishu.VerificationToken = redactString(out.Channels.Feishu.VerificationToken)
	out.Channels.Discord.Token = redactString(out.Channels.Discord.Token)
	out.Channels.QQ.AppSecret = redactString(out.Channels.QQ.AppSecret)
	out.Channels.DingTalk.ClientSecret = redactString(out.Channels.DingTalk.ClientSecret)
	out.Channels.Slack.BotToken = redactString(out.Channels.Slack.BotToken)
	out.Channels.Slack.AppToken = redactString(out.Channels.Slack.AppToken)
	out.Channels.Matrix.AccessToken = redactString(out.Channels.Matrix.AccessToken)
	out.Channels.GoogleChat.VerificationToken = redactString(out.Channels.GoogleChat.VerificationToken)
	out.Channels.LINE.ChannelSecret = redactString(out.Channels.LINE.ChannelSecret)
	out.Channels.LINE.ChannelAccessToken = redactString(out.Channels.LINE.ChannelAccessToken)
	out.Channels.OneBot.AccessToken = redactString(out.Channels.OneBot.AccessToken)
	out.Channels.WeCom.Token = redactString(out.Channels.WeCom.Token)
	out.Channels.WeCom.EncodingAESKey = redactString(out.Channels.WeCom.EncodingAESKey)
	out.Channels.WeCom.WebhookURL = redactString(out.Channels.WeCom.WebhookURL)
	out.Channels.WeComApp.CorpSecret = redactString(out.Channels.WeComApp.CorpSecret)
	out.Channels.WeComApp.Token = redactString(out.Channels.WeComApp.Token)
	out.Channels.WeComApp.EncodingAESKey = redactString(out.Channels.WeComApp.EncodingAESKey)
	out.Channels.WeComAIBot.Token = redactString(out.Channels.WeComAIBot.Token)
	out.Channels.WeComAIBot.EncodingAESKey = redactString(out.Channels.WeComAIBot.EncodingAESKey)
	out.Channels.Pico.Token = redactString(out.Channels.Pico.Token)
	out.Channels.IRC.Password = redactString(out.Channels.IRC.Password)
	out.Channels.IRC.NickServPassword = redactString(out.Channels.IRC.NickServPassword)
	out.Channels.IRC.SASLPassword = redactString(out.Channels.IRC.SASLPassword)
	out.Channels.Gmail.Token = redactString(out.Channels.Gmail.Token)
	out.Channels.Gmail.CredentialsJSON = redactString(out.Channels.Gmail.CredentialsJSON)
	out.Channels.Calendar.Token = redactString(out.Channels.Calendar.Token)
	out.Channels.Calendar.CredentialsJSON = redactString(out.Channels.Calendar.CredentialsJSON)
	out.Channels.Odoo.Password = redactString(out.Channels.Odoo.Password)
	out.Channels.Instagram.Token = redactString(out.Channels.Instagram.Token)
	out.Channels.Instagram.VerifyToken = redactString(out.Channels.Instagram.VerifyToken)
	out.Channels.Twitter.BearerToken = redactString(out.Channels.Twitter.BearerToken)
	out.Channels.Twitter.APIKey = redactString(out.Channels.Twitter.APIKey)
	out.Channels.Twitter.APISecret = redactString(out.Channels.Twitter.APISecret)
	out.Channels.Twitter.AccessToken = redactString(out.Channels.Twitter.AccessToken)
	out.Channels.Twitter.AccessSecret = redactString(out.Channels.Twitter.AccessSecret)
	out.Channels.TikTok.Token = redactString(out.Channels.TikTok.Token)
	out.Channels.Reddit.ClientSecret = redactString(out.Channels.Reddit.ClientSecret)
	out.Channels.Reddit.Password = redactString(out.Channels.Reddit.Password)

	// Web tools
	out.Tools.Web.Brave.APIKey = redactString(out.Tools.Web.Brave.APIKey)
	out.Tools.Web.Brave.APIKeys = redactStringSlice(out.Tools.Web.Brave.APIKeys)
	out.Tools.Web.Tavily.APIKey = redactString(out.Tools.Web.Tavily.APIKey)
	out.Tools.Web.Tavily.APIKeys = redactStringSlice(out.Tools.Web.Tavily.APIKeys)
	out.Tools.Web.Perplexity.APIKey = redactString(out.Tools.Web.Perplexity.APIKey)
	out.Tools.Web.Perplexity.APIKeys = redactStringSlice(out.Tools.Web.Perplexity.APIKeys)
	out.Tools.Web.GLMSearch.APIKey = redactString(out.Tools.Web.GLMSearch.APIKey)

	// Skills tools
	out.Tools.Skills.Github.Token = redactString(out.Tools.Skills.Github.Token)
	out.Tools.Skills.Registries.ClawHub.AuthToken = redactString(out.Tools.Skills.Registries.ClawHub.AuthToken)

	// MCP server env & headers
	if c.Tools.MCP.Servers != nil {
		servers := make(map[string]MCPServerConfig, len(c.Tools.MCP.Servers))
		for name, srv := range c.Tools.MCP.Servers {
			srv.Env = redactStringMap(srv.Env)
			srv.Headers = redactStringMap(srv.Headers)
			servers[name] = srv
		}
		out.Tools.MCP.Servers = servers
	}

	return &out
}
