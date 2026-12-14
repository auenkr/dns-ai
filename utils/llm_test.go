package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestGenerateContent(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	longAnswer := strings.Repeat("a", 254) + "é"
	tests := []struct {
		name       string
		model      string
		wantModel  string
		status     int
		response   string
		wantAnswer string
		wantError  string
	}{
		{
			name: "default model", wantModel: "openrouter/free", status: http.StatusOK,
			response: `{"choices":[{"message":{"role":"assistant","content":"  42  "}}]}`, wantAnswer: "42",
		},
		{
			name: "model override and TXT byte limit", model: "test/model", wantModel: "test/model", status: http.StatusOK,
			response: `{"choices":[{"message":{"content":"` + longAnswer + `"}}]}`, wantAnswer: strings.Repeat("a", 254),
		},
		{
			name: "rate limited", wantModel: "openrouter/free", status: http.StatusTooManyRequests,
			response: `{"error":{"message":"Rate limit exceeded"}}`, wantError: "OpenRouter returned HTTP 429",
		},
		{
			name: "no choices", wantModel: "openrouter/free", status: http.StatusOK,
			response: `{"choices":[]}`, wantError: "OpenRouter returned no choices",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("MODEL_NAME", test.model)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/v1/chat/completions" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("request missing OpenRouter authentication or content type")
				}
				var request struct {
					Model    string        `json:"model"`
					Messages []chatMessage `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if request.Model != test.wantModel {
					t.Errorf("model = %q, want %q", request.Model, test.wantModel)
				}
				wantMessages := []chatMessage{
					{Role: "system", Content: systemPrompt},
					{Role: "user", Content: "what is six times seven"},
				}
				if !slices.Equal(request.Messages, wantMessages) {
					t.Errorf("unexpected chat messages: %+v", request.Messages)
				}
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, test.response)
			}))
			defer server.Close()

			answer, err := generateContent(server.Client(), server.URL+"/api/v1/chat/completions", "what is six times seven ")
			if test.wantError != "" {
				if err == nil || err.Error() != test.wantError {
					t.Fatalf("error = %v, want %q", err, test.wantError)
				}
				return
			}
			if err != nil || answer != test.wantAnswer {
				t.Fatalf("answer = %q, error = %v, want %q", answer, err, test.wantAnswer)
			}
		})
	}
}

func TestGenerateContentRequiresOpenRouterKey(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	if _, err := GenerateContent("what is dns"); err == nil || err.Error() != "OPENROUTER_API_KEY is required" {
		t.Fatalf("error = %v, want missing OpenRouter key", err)
	}
}
