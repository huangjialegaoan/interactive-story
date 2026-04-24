package llmclient

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type geminiClient struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewGeminiClient creates an LLM client using Google Gemini official SDK.
// apiKey is the Google API key.
// model is the model name, e.g. "gemini-2.0-flash".
func NewGeminiClient(apiKey, model string) LLMClient {
	if model == "" {
		model = "gemini-2.0-flash"
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		// Return a client with nil model - will fail on usage
		return &geminiClient{
			client: nil,
			model:  nil,
		}
	}

	return &geminiClient{
		client: client,
		model:  client.GenerativeModel(model),
	}
}

func (c *geminiClient) GenerateStoryOutline(premise string) (*StoryOutline, error) {
	ctx := context.Background()

	systemInstruction := `You are a creative interactive story writer. Given a premise, generate a branching story with multiple paths and endings.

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

	c.model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemInstruction)},
	}
	temperature := float32(0.8)
	c.model.Temperature = &temperature
	topP := float32(0.95)
	c.model.TopP = &topP
	topK := int32(40)
	c.model.TopK = &topK

	userPrompt := fmt.Sprintf("Create an interactive branching story based on this premise:\n\n%s", premise)

	resp, err := c.model.GenerateContent(ctx, genai.Text(userPrompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini generation failed: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from Gemini")
	}

	text := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if tp, ok := part.(genai.Text); ok {
			text += string(tp)
		}
	}

	// Clean up potential markdown code blocks
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var outline StoryOutline
	if err := json.Unmarshal([]byte(text), &outline); err != nil {
		return nil, fmt.Errorf("failed to parse Gemini response as JSON: %w\nRaw: %s", err, text)
	}

	return &outline, nil
}

func (c *geminiClient) GenerateNodeNarrative(prompt string) (string, error) {
	ctx := context.Background()

	c.model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text("You are a creative story writer. Write a vivid narrative paragraph (2-4 sentences) for an interactive story node. Output only the narrative text, no formatting.")},
	}
	temperature := float32(0.8)
	c.model.Temperature = &temperature

	resp, err := c.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("Gemini generation failed: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from Gemini")
	}

	text := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if tp, ok := part.(genai.Text); ok {
			text += string(tp)
		}
	}

	return strings.TrimSpace(text), nil
}

func (c *geminiClient) EvaluateTension(prompt string) (*TensionResult, error) {
	ctx := context.Background()

	c.model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(`You are a story tension evaluator. Analyze the story context and determine if it needs dramatic injection.
Output ONLY valid JSON matching this exact schema (no markdown, no code fences):
{"need_drama": true/false, "type": "event_type"}

Event types: sudden_revelation, accidental_encounter, internal_conflict, external_threat, dramatic`)},
	}
	temperature := float32(0.3)
	c.model.Temperature = &temperature

	resp, err := c.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("Gemini tension evaluation failed: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from Gemini")
	}

	text := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if tp, ok := part.(genai.Text); ok {
			text += string(tp)
		}
	}

	// Parse JSON response
	var result TensionResult
	// Try to extract JSON from response (handle potential markdown)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	if idx := strings.Index(text, "{"); idx >= 0 {
		text = text[idx:]
	}
	if idx := strings.LastIndex(text, "}"); idx >= 0 {
		text = text[:idx+1]
	}

	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return nil, fmt.Errorf("failed to parse tension result: %w\nRaw: %s", err, text)
	}
	return &result, nil
}
