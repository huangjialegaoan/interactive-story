package llmclient

import "fmt"

// NewLLMClient creates an LLM client based on the provider.
// Supported providers: "openai", "gemini".
// For OpenAI-compatible APIs (including proxies), use "openai".
// For Google Gemini API, use "gemini".
func NewLLMClient(provider, baseURL, apiKey, model string) (LLMClient, error) {
	switch provider {
	case "gemini":
		return NewGeminiClient(apiKey, model), nil
	case "openai", "":
		return NewOpenAIClient(baseURL, apiKey, model), nil
	default:
		return nil, fmt.Errorf("unsupported LLM provider: %q (supported: openai, gemini)", provider)
	}
}
