package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	openAIBaseURL = "https://api.openai.com/v1"
	// requestTimeout stays below the server's write timeout, so a stalled call
	// ends with an error response instead of a dropped connection.
	requestTimeout = 45 * time.Second
)

// Represents the client. Needs to know which key to use
type OpenAIClient struct {
	APIKey     string
	baseURL    string
	httpClient *http.Client
}

// Constructor
func NewOpenAIClient(apiKey string) *OpenAIClient {
	return &OpenAIClient{
		APIKey:     apiKey,
		baseURL:    openAIBaseURL,
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

// Request model
type openAIRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

// Response model
type openAIResponse struct {
	Output []struct {
		Text    string `json:"text"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	OutputText string `json:"output_text"`
}

type embeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func extractOpenAIText(result openAIResponse) string {
	var builder strings.Builder

	for _, output := range result.Output {
		if output.Text != "" {
			builder.WriteString(output.Text)
		}

		for _, content := range output.Content {
			if content.Text != "" {
				builder.WriteString(content.Text)
			}
		}
	}

	if builder.Len() > 0 {
		return builder.String()
	}

	return result.OutputText
}

// Implements the "Client" interface
func (c *OpenAIClient) Chat(prompt string) (string, error) {
	var result openAIResponse

	err := c.post("/responses", openAIRequest{
		Model: "gpt-6.1-terra",
		Input: prompt,
	}, &result)
	if err != nil {
		return "", err
	}

	answer := extractOpenAIText(result)
	if answer == "" {
		return "", fmt.Errorf("empty response from openai")
	}

	return answer, nil
}

// CreateEmbeddings embeds several texts in a single request.
func (c *OpenAIClient) CreateEmbeddings(texts []string) ([][]float32, error) {
	var result embeddingResponse

	err := c.post("/embeddings", embeddingRequest{
		Model: "text-embedding-3-small",
		Input: texts,
	}, &result)
	if err != nil {
		return nil, err
	}

	if len(result.Data) != len(texts) {
		return nil, fmt.Errorf(
			"openai returned %d embeddings for %d texts",
			len(result.Data),
			len(texts),
		)
	}

	vectors := make([][]float32, len(texts))

	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) || vectors[item.Index] != nil {
			return nil, fmt.Errorf("openai returned an invalid embedding index: %d", item.Index)
		}

		vectors[item.Index] = item.Embedding
	}

	return vectors, nil
}

// post sends a JSON request to the API and decodes a successful response.
func (c *OpenAIClient) post(path string, payload, result any) error {
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("openai request failed: %w", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read openai response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"openai returned status %d: %s",
			resp.StatusCode,
			string(bytes.TrimSpace(body)),
		)
	}

	return json.Unmarshal(body, result)
}
