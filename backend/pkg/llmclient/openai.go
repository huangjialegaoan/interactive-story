package llmclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type openAIClient struct {
	baseURL string
	apiKey  string
	model   string
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRequest struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	Temperature float64         `json:"temperature"`
}

type openAIResponse struct {
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
}

// NewOpenAIClient creates an LLM client using OpenAI-compatible API.
func NewOpenAIClient(baseURL, apiKey, model string) LLMClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "gpt-4o"
	}
	return &openAIClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   model,
	}
}

func (c *openAIClient) GenerateStoryOutline(premise string) (*StoryOutline, error) {
	systemPrompt := `You are a creative interactive story writer. Given a premise, generate a branching story with multiple paths and endings.

Output ONLY valid JSON matching this exact schema (no markdown, no code fences):
{
  "nodes": [
    {"nodeKey": "string", "narrative": "string (2-4 sentences)", "isRoot": boolean, "imagePrompt": "string (scene description for image generation)"}
  ],
  "choices": [
    {"fromNodeKey": "string", "toNodeKey": "string", "choiceText": "string (player-facing choice, 5-15 words)", "sortOrder": number}
  ]
}

Rules:
- Create 6-12 nodes with branching paths
- Each non-terminal node must have 2-3 outgoing choices
- Terminal nodes (endings) have 0 outgoing choices
- Mark exactly one node as isRoot: true
- Include at least 2 different endings (good/bad/neutral)
- Use ending_type in narrative to signal endings: prefix terminal narrative with [GOOD], [BAD], or [NEUTRAL]
- Choices should lead to meaningfully different outcomes
- Stories should be internally consistent and emotionally engaging`

	userPrompt := fmt.Sprintf("Create an interactive branching story based on this premise:\n\n%s", premise)

	raw, err := c.chat(systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM call failed: %w", err)
	}

	var outline StoryOutline
	if err := json.Unmarshal([]byte(raw), &outline); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response as JSON: %w\nRaw: %s", err, raw)
	}
	return &outline, nil
}

func (c *openAIClient) GenerateNodeNarrative(context string) (string, error) {
	systemPrompt := `You are a creative story writer. Write a vivid narrative paragraph (2-4 sentences) for an interactive story node. Output only the narrative text, no formatting.`
	return c.chat(systemPrompt, context)
}

func (c *openAIClient) chat(system, user string) (string, error) {
	reqBody := openAIRequest{
		Model:       c.model,
		Messages:    []openAIMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Temperature: 0.8,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("LLM API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed openAIResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("no choices in LLM response")
	}
	return parsed.Choices[0].Message.Content, nil
}

func (c *openAIClient) EvaluateTension(prompt string) (*TensionResult, error) {
	systemPrompt := `You are a story tension evaluator. Analyze the story context and determine if it needs dramatic injection.
Output ONLY valid JSON matching this exact schema (no markdown, no code fences):
{"need_drama": true/false, "type": "event_type"}

Event types: sudden_revelation, accidental_encounter, internal_conflict, external_threat, dramatic`

	raw, err := c.chat(systemPrompt, prompt)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	var result TensionResult
	// Try to extract JSON from response (handle potential markdown)
	text := raw
	if idx := strings.Index(text, "{"); idx >= 0 {
		text = text[idx:]
	}
	if idx := strings.LastIndex(text, "}"); idx >= 0 {
		text = text[:idx+1]
	}

	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return nil, fmt.Errorf("failed to parse tension result: %w\nRaw: %s", err, raw)
	}
	return &result, nil
}
