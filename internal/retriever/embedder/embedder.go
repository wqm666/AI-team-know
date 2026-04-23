package embedder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HuggingFaceEmbedder uses the HuggingFace Inference API (free tier).
type HuggingFaceEmbedder struct {
	model  string
	apiKey string
	client *http.Client
}

// NewHuggingFace creates an embedder using HuggingFace Inference API.
// model: e.g. "BAAI/bge-m3"
// apiKey: HuggingFace API token (free tier available)
func NewHuggingFace(model, apiKey string) *HuggingFaceEmbedder {
	return &HuggingFaceEmbedder{
		model:  model,
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (e *HuggingFaceEmbedder) Embed(text string) ([]float64, error) {
	url := fmt.Sprintf("https://api-inference.huggingface.co/pipeline/feature-extraction/%s", e.model)

	body, _ := json.Marshal(map[string]any{
		"inputs": text,
		"options": map[string]bool{
			"wait_for_model": true,
		},
	})

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hf request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("hf read: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("hf status %d: %s", resp.StatusCode, string(respBody))
	}

	// Response is a flat array of floats: [0.1, 0.2, ...]
	var embedding []float64
	if err := json.Unmarshal(respBody, &embedding); err != nil {
		// Some models return nested: [[0.1, 0.2, ...]]
		var nested [][]float64
		if err2 := json.Unmarshal(respBody, &nested); err2 != nil {
			return nil, fmt.Errorf("hf parse: %w (raw: %s)", err, string(respBody[:min(200, len(respBody))]))
		}
		if len(nested) > 0 {
			embedding = nested[0]
		}
	}

	return embedding, nil
}

// OpenAIEmbedder uses OpenAI-compatible embedding API.
type OpenAIEmbedder struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// NewOpenAI creates an embedder using an OpenAI-compatible API.
func NewOpenAI(baseURL, apiKey, model string) *OpenAIEmbedder {
	return &OpenAIEmbedder{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   model,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (e *OpenAIEmbedder) Embed(text string) ([]float64, error) {
	url := e.baseURL + "/v1/embeddings"

	// Truncate to avoid exceeding token limit (~4 chars per token, limit 8192 tokens)
	const maxChars = 30000
	if len(text) > maxChars {
		text = text[:maxChars]
	}

	body, _ := json.Marshal(map[string]any{
		"input": text,
		"model": e.model,
	})

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai embed request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai embed read: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("openai embed status %d: %s", resp.StatusCode, string(respBody))
	}

	// OpenAI response: { "data": [{ "embedding": [0.1, 0.2, ...] }] }
	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("openai embed parse: %w (raw: %s)", err, string(respBody[:min(200, len(respBody))]))
	}

	if len(result.Data) == 0 || len(result.Data[0].Embedding) == 0 {
		return nil, fmt.Errorf("openai embed: empty response")
	}

	return result.Data[0].Embedding, nil
}

// NoopEmbedder returns nil embeddings. Used when vector search is disabled.
type NoopEmbedder struct{}

func (e *NoopEmbedder) Embed(text string) ([]float64, error) {
	return nil, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
