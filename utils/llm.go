package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	openRouterEndpoint = "https://openrouter.ai/api/v1/chat/completions"
	defaultModel       = "openrouter/free"
	maxTXTBytes        = 255
	maxResponseBytes   = 1 << 20
	systemPrompt       = "Answer DNS TXT queries concisely in plain text, using at most 255 bytes. For math queries, return only the result."
)

var openRouterClient = &http.Client{Timeout: 20 * time.Second}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func GenerateContent(query string) (string, error) {
	return generateContent(openRouterClient, openRouterEndpoint, query)
}

func generateContent(client *http.Client, endpoint, query string) (string, error) {
	apiKey := strings.TrimSpace(os.Getenv("OPENROUTER_API_KEY"))
	if apiKey == "" {
		return "", errors.New("OPENROUTER_API_KEY is required")
	}
	model := strings.TrimSpace(os.Getenv("MODEL_NAME"))
	if model == "" {
		model = defaultModel
	}

	payload, err := json.Marshal(struct {
		Model    string        `json:"model"`
		Messages []chatMessage `json:"messages"`
	}{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: strings.TrimSpace(query)},
		},
	})
	if err != nil {
		return "", fmt.Errorf("encode OpenRouter request: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create OpenRouter request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call OpenRouter: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenRouter returned HTTP %d", resp.StatusCode)
	}

	var completion struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&completion); err != nil {
		return "", fmt.Errorf("decode OpenRouter response: %w", err)
	}
	if len(completion.Choices) == 0 {
		return "", errors.New("OpenRouter returned no choices")
	}
	answer := strings.TrimSpace(completion.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("OpenRouter returned an empty answer")
	}
	if len(answer) > maxTXTBytes {
		end := maxTXTBytes
		for !utf8.RuneStart(answer[end]) {
			end--
		}
		answer = answer[:end]
	}
	return answer, nil
}
