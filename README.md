# cht — CLI LLM Chat Tool

A terminal-based interactive chat client for OpenAI and Anthropic APIs.
One project, implemented idiomatically across multiple languages to demonstrate
fluency and design thinking in each ecosystem.

## Features

- **Interactive REPL** with conversation history — the model remembers context
- **Oneshot mode** — pipe-friendly: `git diff | cht -1 "write a commit message"`
- **Streaming** — tokens appear as they arrive, no waiting for the full response
- **Two providers** — OpenAI (gpt-4o-mini) and Anthropic (Claude Haiku)
- **In-session commands** — `/model`, `/system`, `/clear`, `/save`, `/help`, `/exit`
- **Configurable** — CLI flags for model, system prompt, provider, and oneshot mode

## Install

```bash
# Build the Go binary
cd go/cht && go build -o cht .

# Optional: install to your PATH
mv cht /usr/local/bin/cht       # macOS/Linux
# or add the directory to your PATH and run ./cht
```

## Usage

```bash
# Interactive mode
cht

# Oneshot from arguments
cht -1 "What is a goroutine?"

# Oneshot from pipe
echo "explain this diff" | git diff | cht -1

# With system prompt
cht -s "You are a Go expert. Answer in one sentence."

# With Anthropic
cht -p anthropic -m claude-3-haiku-20240307
```

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--model` | `-m` | `gpt-4o-mini` | Model name |
| `--oneshot` | `-1` | `false` | Single-query mode (no REPL) |
| `--system` | `-s` | `""` | System prompt for the conversation |
| `--provider` | `-p` | `openai` | API provider (`openai` or `anthropic`) |
| `--help` | `-h` | | Print usage |

## Environment

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | OpenAI API key |
| `ANTHROPIC_API_KEY` | Anthropic API key |

## In-Session Commands

| Command | Behavior |
|---------|----------|
| `/help` | Show available commands |
| `/model gpt-4o` | Switch model mid-session |
| `/system You are a poet` | Change system prompt, reset history |
| `/clear` | Clear conversation history (keeps system prompt) |
| `/save chat.json` | Export history as JSON |
| `/exit` or `/quit` | Exit |

## Structure

```
cht/
├── README.md
├── go/cht/          ← Go implementation ✅
├── python/cht/      ← Python (TBD)
├── rust/cht/        ← Rust (TBD)
├── java/cht/        ← Java (TBD)
├── csharp/cht/      ← C# (TBD)
├── cpp/cht/         ← C++ (TBD)
└── bash/cht         ← Bash (TBD)
```

## Language Implementations

| Language | Status | Key idiom demonstrated |
|----------|--------|----------------------|
| **Go** | ✅ Done | Goroutine/channel pipeline, zero-dependency stdlib, `httptest` mocking |
| Python | ⬜ | Generator-based streaming, stdlib-only, pytest |
| Rust | ⬜ | `tokio` async, `serde` derives, `Result<T,E>` propagation |
| Java | ⬜ | Virtual threads, records, Gradle |
| C# | ⬜ | `IAsyncEnumerable`, LINQ, xUnit |
| C++ | ⬜ | RAII, move semantics, CMake |
| Bash | ⬜ | Unix pipelines, `trap`, `bats` testing |

## Go Build & Test

```bash
cd go/cht
go build -o cht .
go test -v ./...
```

## Design Philosophy

Each implementation tells a story about **when and why** you'd choose that language.
The functional spec is identical, but the architecture, patterns, and tradeoffs
are deliberately different. See the [full spec](./spec.md) for details.
