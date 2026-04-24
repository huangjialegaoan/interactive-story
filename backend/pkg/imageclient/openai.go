package imageclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type openAIClient struct {
	baseURL string
	apiKey  string
	model   string
	size    string
}

type openAIImageRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	N      int    `json:"n"`
	Size   string `json:"size"`
}

type openAIImageResponse struct {
	Data []struct {
		URL string `json:"url"`
	} `json:"data"`
}

// NewOpenAIClient creates an image client using OpenAI DALL-E API.
func NewOpenAIClient(baseURL, apiKey, model string) ImageClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "dall-e-3"
	}
	return &openAIClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   model,
		size:    "1024x1024",
	}
}

func (c *openAIClient) GenerateImage(prompt string) (string, error) {
	reqBody := openAIImageRequest{
		Model:  c.model,
		Prompt: prompt,
		N:      1,
		Size:   c.size,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", c.baseURL+"/images/generations", bytes.NewReader(body))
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
		return "", fmt.Errorf("Image API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed openAIImageResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("failed to parse image response: %w", err)
	}
	if len(parsed.Data) == 0 {
		return "", fmt.Errorf("no images in response")
	}
	return parsed.Data[0].URL, nil
}
