package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// declarations
const openaiURL = "https://api.openai.com/v1/chat/completions"
const anthropicURL = "https://api.anthropic.com/v1/messages"

// Overridable in tests
var openaiBaseURL = openaiURL
var anthropicBaseURL = anthropicURL

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type anthropicRequest struct {
	Model  string `json:"model"`
	System string `json:"system,omitempty"`
	//omitempty on system means if it's an empty string, it's left out of the JSON entirely
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func main() {

	//CLI flags
	model := flag.String("model", "gpt-4o-mini", "model name")
	flag.StringVar(model, "m", "gpt-4o-mini", "model name (short)")
	oneshot := flag.Bool("oneshot", false, "single query mode")
	flag.BoolVar(oneshot, "1", false, "single query mode (short)")
	system := flag.String("system", "", "system prompt")
	flag.StringVar(system, "s", "", "system prompt (short)")
	provider := flag.String("provider", "openai", "API provider (openai or anthropic)")
	flag.StringVar(provider, "p", "openai", "API provider (short)")
	flag.Parse()

	//check model api key
	var apiKey string
	if *provider == "anthropic" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			fmt.Fprintln(os.Stderr, "ANTHROPIC_API_KEY not set")
			os.Exit(1)
		}
	} else {
		apiKey = os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			fmt.Fprintln(os.Stderr, "OPENAI_API_KEY not set")
			os.Exit(1)
		}
	}

	if err := run(apiKey, *provider, *model, *system, *oneshot); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(apiKey string, provider string, model string, system string, oneshot bool) error {
	var query string
	history := []message{}

	if system != "" {
		history = append(history, message{Role: "system", Content: system})
	}

	if oneshot {
		args := flag.Args()
		if len(args) > 0 {
			query = args[0]
		} else {
			// from stdin
			input, err := io.ReadAll(os.Stdin)
			if err != nil {
				return err
			}
			query = string(input)
		}
		if query == "" {
			return fmt.Errorf("no query provided")
		}

		history = append(history, message{Role: "user", Content: query})
		var resp *http.Response
		var err error
		if provider == "anthropic" {
			resp, err = anthropicChat(history, model, system, apiKey)
		} else {
			resp, err = chat(history, model, apiKey)
		}

		if err != nil {
			return err
		}

		defer resp.Body.Close()
		var errStream error
		if provider == "anthropic" {
			_, errStream = printAnthropicStream(resp.Body)
		} else {
			_, errStream = printStream(resp.Body)
		}

		return errStream
	}

	// print the header
	fmt.Printf("cht %s | system: ", model)
	if system == "" {
		fmt.Print("(none)")
	} else {
		fmt.Print(system)
	}
	fmt.Println(" | /help for commands")

	//read input
	scanner := bufio.NewScanner(os.Stdin)

loop:
	for {
		//print promot ->
		fmt.Print("> ")
		if !scanner.Scan() { // read a line
			break //Ctrl+D = quit
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" { // empty? skip
			continue
		}
		switch {
		case line == "/exit" || line == "/quit":
			break loop
		case line == "/help":
			fmt.Println("commands: /help /model /system /clear /save /exit")
			continue
		case strings.HasPrefix(line, "/model "):
			model = strings.TrimPrefix(line, "/model ")
			fmt.Printf("switched to %s\n", model)
			continue
		case strings.HasPrefix(line, "/system "):
			system = strings.TrimPrefix(line, "/system ")
			history = []message{}
			if system != "" {
				history = append(history, message{Role: "system", Content: system})
			}
			fmt.Println("system prompt updated, history cleared")
			continue
		case line == "/clear":
			if len(history) > 0 && history[0].Role == "system" {
				history = history[:1]
			} else {
				history = nil
			}
			fmt.Println("history cleared")
			continue
		case strings.HasPrefix(line, "/save "):
			filename := strings.TrimPrefix(line, "/save ")
			data, err := json.MarshalIndent(history, "", "  ") //two spaces
			if err != nil {
				fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			} else if err := os.WriteFile(filename, data, 0644); err != nil {
				fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			} else {
				fmt.Printf("saved to %s\n", filename)
			}
			continue
		}

		history = append(history, message{Role: "user", Content: line})
		var resp *http.Response
		var err error
		if provider == "anthropic" {
			resp, err = anthropicChat(history, model, system, apiKey)
		} else {
			resp, err = chat(history, model, apiKey)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			continue
		}
		var fullText string
		if provider == "anthropic" {
			fullText, err = printAnthropicStream(resp.Body)
		} else {
			fullText, err = printStream(resp.Body)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}

		history = append(history, message{Role: "assistant", Content: fullText})

		resp.Body.Close()
		fmt.Println()
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "input error: %v\n", err)
	}

	return nil
}

func printStream(body io.Reader) (string, error) {
	scanner := bufio.NewScanner(body)
	var sb strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		//skip non-data lines
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		//strip the prefix
		jsonStr := strings.TrimPrefix(line, "data: ")
		if jsonStr == "[DONE]" {
			break
		}
		//one sample:
		// data: {"id":"chatcmpl-E8GGk5NZon6CSle21sm6kxHET2h59","object":"chat.completion.chunk","created":1785637870,"model":"gpt-4o-mini-2024-07-18","service_tier":"default","system_fingerprint":"fp_98f538dc1a",
		// "choices":[{"index":0,"delta":{"content":" be"},"logprobs":null,"finish_reason":null}],"obfuscation":"Hetdz"}

		var event struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		err := json.Unmarshal([]byte(jsonStr), &event)
		if err != nil {
			continue
		}

		for _, choice := range event.Choices {
			token := choice.Delta.Content
			fmt.Print(token)
			sb.WriteString(token)
		}
	}

	return sb.String(), scanner.Err()
}

func printAnthropicStream(body io.Reader) (string, error) {
	scanner := bufio.NewScanner(body)
	var sb strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		//strip the prefix
		jsonStr := strings.TrimPrefix(line, "data: ")

		var event struct {
			Type  string `json:"type"`
			Delta struct {
				Text string `json:"text"`
			} `json:"delta"`
		}

		err := json.Unmarshal([]byte(jsonStr), &event)
		if err != nil {
			continue
		}
		if event.Type == "message_stop" {
			break
		}

		token := event.Delta.Text
		fmt.Print(token)
		sb.WriteString(token)

	}

	return sb.String(), scanner.Err()
}

func chat(history []message, model string, apiKey string) (*http.Response, error) {

	body := chatRequest{
		Model:    model,
		Messages: history,
		Stream:   true,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", openaiBaseURL, strings.NewReader(string(payload)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req) //return a pointer resp
	if err != nil {
		return nil, fmt.Errorf("api call: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		defer resp.Body.Close()
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(errBody))
	}

	return resp, nil
}

func anthropicChat(history []message, model, system, apiKey string) (*http.Response, error) {
	// Strip system messages — Anthropic wants them as a top-level field, not in messages[]
	var msgs []message
	for _, m := range history {
		if m.Role != "system" {
			msgs = append(msgs, m)
		}
	}

	body := anthropicRequest{
		Model:     model,
		System:    system,
		Messages:  msgs,
		MaxTokens: 1024,
		Stream:    true,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", anthropicBaseURL, strings.NewReader(string(payload)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req) //return a pointer resp
	if err != nil {
		return nil, fmt.Errorf("api call: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		defer resp.Body.Close()
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(errBody))
	}

	return resp, nil
}
