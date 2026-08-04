package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// --- OpenAI Request Tests ---

func TestChatRequestMarshal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify headers
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing or wrong Authorization header")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing Content-Type header")
		}

		// Verify JSON body
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Model != "gpt-4o-mini" {
			t.Errorf("expected model gpt-4o-mini, got %s", req.Model)
		}
		if !req.Stream {
			t.Error("stream should be true")
		}
		if len(req.Messages) != 1 {
			t.Errorf("expected 1 message, got %d", len(req.Messages))
		}
		if req.Messages[0].Role != "user" || req.Messages[0].Content != "hello" {
			t.Errorf("unexpected message: %+v", req.Messages[0])
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	openaiBaseURL = srv.URL

	history := []message{{Role: "user", Content: "hello"}}
	resp, err := chat(history, "gpt-4o-mini", "test-key")
	if err != nil {
		t.Fatalf("chat() error: %v", err)
	}
	resp.Body.Close()
}

func TestChatRequestWithSystemPrompt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		json.NewDecoder(r.Body).Decode(&req)

		if len(req.Messages) != 2 {
			t.Fatalf("expected 2 messages, got %d", len(req.Messages))
		}
		if req.Messages[0].Role != "system" || req.Messages[0].Content != "be helpful" {
			t.Errorf("first message should be system: %+v", req.Messages[0])
		}
		if req.Messages[1].Role != "user" {
			t.Errorf("second message should be user: %+v", req.Messages[1])
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer srv.Close()

	openaiBaseURL = srv.URL

	history := []message{
		{Role: "system", Content: "be helpful"},
		{Role: "user", Content: "hello"},
	}
	resp, err := chat(history, "gpt-4o-mini", "test-key")
	if err != nil {
		t.Fatalf("chat() error: %v", err)
	}
	resp.Body.Close()
}

func TestChatErrorNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "invalid key"}`))
	}))
	defer srv.Close()

	openaiBaseURL = srv.URL

	history := []message{{Role: "user", Content: "hello"}}
	_, err := chat(history, "gpt-4o-mini", "bad-key")
	if err == nil {
		t.Fatal("expected error for 401 response")
	}
}

// --- Anthropic Request Tests ---

func TestAnthropicChatRequestMarshal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			t.Error("missing or wrong x-api-key header")
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Error("missing anthropic-version header")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing Content-Type header")
		}

		var req anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.System != "be helpful" {
			t.Errorf("expected system 'be helpful', got '%s'", req.System)
		}
		if len(req.Messages) != 1 {
			t.Errorf("expected 1 message (system stripped), got %d", len(req.Messages))
		}
		if req.Messages[0].Role != "user" {
			t.Errorf("expected user role, got %s", req.Messages[0].Role)
		}
		if req.MaxTokens != 1024 {
			t.Errorf("expected MaxTokens 1024, got %d", req.MaxTokens)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("data: {\"type\":\"message_stop\"}\n\n"))
	}))
	defer srv.Close()

	anthropicBaseURL = srv.URL

	history := []message{
		{Role: "system", Content: "be helpful"},
		{Role: "user", Content: "hello"},
	}
	resp, err := anthropicChat(history, "claude-3-haiku", "be helpful", "test-key")
	if err != nil {
		t.Fatalf("anthropicChat() error: %v", err)
	}
	resp.Body.Close()
}

// --- SSE Parsing Tests ---

func TestPrintStreamOpenAI(t *testing.T) {
	// Simulate a realistic SSE stream from OpenAI
	stream := `data: {"choices":[{"delta":{"content":"Hello"}}]}

data: {"choices":[{"delta":{"content":" world"}}]}

data: [DONE]
`
	body := strings.NewReader(stream)
	text, err := printStream(body)
	if err != nil {
		t.Fatalf("printStream error: %v", err)
	}
	if text != "Hello world" {
		t.Errorf("expected 'Hello world', got '%s'", text)
	}
}

func TestPrintStreamAnthropic(t *testing.T) {
	stream := `data: {"type":"content_block_delta","delta":{"text":"Hello"}}

data: {"type":"content_block_delta","delta":{"text":" world"}}

data: {"type":"message_stop"}
`
	body := strings.NewReader(stream)
	text, err := printAnthropicStream(body)
	if err != nil {
		t.Fatalf("printAnthropicStream error: %v", err)
	}
	if text != "Hello world" {
		t.Errorf("expected 'Hello world', got '%s'", text)
	}
}

// --- History Logic Tests ---

func TestHistoryGrowth(t *testing.T) {
	history := []message{}

	// Simulate a conversation turn
	history = append(history, message{Role: "user", Content: "hello"})
	history = append(history, message{Role: "assistant", Content: "hi there"})

	if len(history) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(history))
	}
	if history[0].Role != "user" {
		t.Error("first should be user")
	}
	if history[1].Role != "assistant" {
		t.Error("second should be assistant")
	}
}

func TestSystemPromptFirst(t *testing.T) {
	history := []message{}
	history = append(history, message{Role: "system", Content: "be helpful"})
	history = append(history, message{Role: "user", Content: "hello"})

	if history[0].Role != "system" {
		t.Error("system message should be first")
	}
}

func TestSystemPromptEmpty(t *testing.T) {
	history := []message{}
	// system is empty, we skip adding it
	history = append(history, message{Role: "user", Content: "hello"})

	if len(history) != 1 {
		t.Errorf("expected 1 message, got %d", len(history))
	}
	if history[0].Role != "user" {
		t.Error("only message should be user")
	}
}

func TestClearCommandKeepsSystem(t *testing.T) {
	history := []message{
		{Role: "system", Content: "be helpful"},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "hi"},
		{Role: "user", Content: "bye"},
	}

	// Simulate /clear — keep only system message
	if len(history) > 0 && history[0].Role == "system" {
		history = history[:1]
	}

	if len(history) != 1 {
		t.Errorf("expected 1 message after clear, got %d", len(history))
	}
	if history[0].Role != "system" {
		t.Error("system message should remain after clear")
	}
}

func TestAnthropicStripsSystemFromMessages(t *testing.T) {
	history := []message{
		{Role: "system", Content: "be helpful"},
		{Role: "user", Content: "hello"},
	}

	// Simulate the strip logic inside anthropicChat
	var msgs []message
	for _, m := range history {
		if m.Role != "system" {
			msgs = append(msgs, m)
		}
	}

	if len(msgs) != 1 {
		t.Errorf("expected 1 message after strip, got %d", len(msgs))
	}
	if msgs[0].Role != "user" {
		t.Error("only user message should remain")
	}
}
