# cht — CLI LLM Chat Tool

## Overview

A terminal-based interactive chat client for LLM APIs (OpenAI / Anthropic).
One project, implemented idiomatically in 7 languages to demonstrate fluency
across the stack.

---

## Functional Spec

### 1. Interactive Mode (default)

```
$ cht

[cht] model: gpt-4o-mini  |  system: (none)  |  /help for commands

> What is the capital of France?

Paris is the capital and most populous city of France...

> How far is it from London?

London to Paris is approximately 343 km (213 miles)...
```

- The prompt `>  ` waits for user input (multi-line: Ctrl+D or Ctrl+Enter to send).
- Responses stream token-by-token to stdout as they arrive from the API.
- A new prompt appears after each response completes.
- Ctrl+C exits gracefully.

### 2. One-Shot Mode (pipe-friendly)

```
$ cht --oneshot "summarize this code" < src/main.c
This code implements a circular buffer with thread-safe push/pop operations...
```

```
$ git diff HEAD~3 | cht --oneshot "write a commit message for these changes"
```

- Reads stdin if piped, or uses a positional argument as the query.
- Prints the response and exits (no interactive loop).
- Exit code 0 on success, non-zero on error.

### 3. Flags

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--model` | `-m` | Model name (e.g. `gpt-4o`, `claude-3-haiku`) | `gpt-4o-mini` |
| `--system` | `-s` | System prompt for the conversation | `(none)` |
| `--oneshot` | `-1` | Single query mode, print response and exit | `false` |
| `--provider` | `-p` | API provider: `openai` or `anthropic` | `openai` |
| `--max-tokens` | `-t` | Max response tokens | `2048` |
| `--temperature` | | Sampling temperature (0.0–2.0) | `0.7` |
| `--help` | `-h` | Print help and exit | |
| `--version` | `-v` | Print version and exit | |

### 4. In-Session Commands (interactive mode only)

| Command | Description |
|---------|-------------|
| `/help` | Show available commands |
| `/model <name>` | Switch model mid-session |
| `/system <prompt>` | Change system prompt (resets conversation) |
| `/clear` | Clear conversation history |
| `/save <file>` | Save conversation to a file |
| `/exit` or `/quit` | Exit |

### 5. Conversation Context

- Full message history is sent with each API call (multi-turn conversation).
- `/clear` resets history.
- Context is not persisted between runs (no session storage).

### 6. Configuration

Read from environment variables:

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | OpenAI API key |
| `ANTHROPIC_API_KEY` | Anthropic API key |
| `CHT_DEFAULT_MODEL` | Override default model |
| `CHT_DEFAULT_PROVIDER` | Override default provider |

Or from `~/.cht/config.json` (optional, env vars take precedence):

```json
{
  "default_model": "gpt-4o-mini",
  "default_provider": "openai",
  "openai_api_key": "sk-...",
  "max_tokens": 2048,
  "temperature": 0.7
}
```

### 7. Error Handling

| Scenario | Behavior |
|----------|----------|
| Missing API key | Print error to stderr, exit 1 |
| API returns 4xx | Print status + body to stderr, exit 1 |
| API returns 5xx | Print "API error, try again", exit 1 |
| Network timeout (30s) | Print "request timed out", exit 1 |
| Invalid flag value | Print usage, exit 1 |
| Empty input in oneshot mode | Print "no input provided", exit 1 |

---

## API Integration

### OpenAI (Chat Completions)

```
POST https://api.openai.com/v1/chat/completions
Authorization: Bearer $OPENAI_API_KEY
Content-Type: application/json

{
  "model": "gpt-4o-mini",
  "messages": [
    {"role": "system", "content": "..."},
    {"role": "user", "content": "..."},
    {"role": "assistant", "content": "..."}
  ],
  "stream": true,
  "max_tokens": 2048,
  "temperature": 0.7
}
```

Parse SSE stream: each `data: {"choices":[{"delta":{"content":"..."}}]}`

### Anthropic (Messages)

```
POST https://api.anthropic.com/v1/messages
x-api-key: $ANTHROPIC_API_KEY
anthropic-version: 2023-06-01
Content-Type: application/json

{
  "model": "claude-3-haiku-20240307",
  "system": "...",
  "messages": [
    {"role": "user", "content": "..."},
    {"role": "assistant", "content": "..."}
  ],
  "max_tokens": 2048,
  "temperature": 0.7,
  "stream": true
}
```

Parse SSE stream: each `data: {"type":"content_block_delta","delta":{"text":"..."}}`

---

## Language-Specific Requirements

### Common to All Implementations

- Standard library HTTP client where possible; minimal external dependencies (1–3 libraries max).
- Test coverage for argument parsing, API call construction, stream parsing, and error paths.
- A `README.md` documenting: build instructions, dependencies, design decisions unique to that language.
- Version using semantic versioning (0.1.0 for all starters).

### C# (`csharp/cht/`)
- Target `net8.0`
- `System.Text.Json` for JSON, `System.Net.Http` for HTTP
- CLI: `System.CommandLine` or manual arg parsing
- Tests: xUnit
- **Idiomatic demo:** `IAsyncEnumerable<T>` for stream parsing; `await foreach` consumption

### Java (`java/cht/`)
- Target Java 21+
- No framework — standard library `java.net.http.HttpClient` + `java.util.concurrent`
- CLI: manual or `picocli` (1 dep allowed)
- Build: Gradle
- Tests: JUnit 5
- **Idiomatic demo:** Virtual threads (`Executors.newVirtualThreadPerTaskExecutor`) for concurrent stream reading; records for DTOs

### Go (`go/cht/`)
- Target Go 1.22+
- Zero external dependencies (use `net/http`, `encoding/json`, `flag`)
- Tests: standard `testing` package with table-driven tests
- **Idiomatic demo:** Goroutine + channel pipeline for streaming; `bufio.Scanner` for SSE lines

### Python (`python/cht/`)
- Target Python 3.12+
- Zero dependencies (use `urllib` or `http.client` from stdlib, `argparse`)
- Tests: `pytest` (dev dependency only)
- **Idiomatic demo:** Generator-based streaming; `contextlib.closing` for resource cleanup; type hints throughout

### Rust (`rust/cht/`)
- Target stable Rust
- Dependencies: `tokio` (async runtime), `reqwest` (HTTP), `serde`/`serde_json` (JSON)
- CLI: `clap`
- Tests: built-in `#[cfg(test)]`
- **Idiomatic demo:** Async streams with `tokio`; `enum` for typed API responses; `Result<T, E>` error propagation; zero-cost abstractions

### C++ (`cpp/cht/`)
- Target C++17
- Dependencies: `nlohmann/json` (header-only), `cpr` or `cpp-httplib` for HTTP
- Build: CMake
- Tests: Google Test or Catch2
- **Idiomatic demo:** RAII for connection/curl handles; `std::variant` for polymorphic response types; move semantics

### Bash (`bash/cht/`)
- Target Bash 4.0+
- Dependencies: `curl`, `jq` (both likely already installed)
- Tests: `bats` (Bash Automated Testing System)
- **Idiomatic demo:** Portable Unix pipelines; `trap` for cleanup; `tput` for terminal formatting; demonstrates shell scripting discipline (not just a wrapper)

---

## Language Philosophy & Design Differentiation

Each implementation tells a story about **when and why** you'd reach for that language.
The functional spec is identical across all versions, but the architecture, patterns,
and tradeoffs are deliberately different.

### Go — The Concurrent CLI

**Why you'd choose Go:** Single-binary deployment, goroutine-based concurrency without callback
hell, zero-dependency builds, fast compile-test cycle.

**Design emphasis:**
- Goroutine pipeline: one goroutine reads SSE lines from HTTP, another parses & prints tokens.
  No thread pools, no async/await — just channels and `select`.
- Zero external dependencies. `net/http` and `encoding/json` from stdlib only.
- Table-driven tests (Go's signature pattern).
- Cross-compile to linux/amd64, darwin/arm64 with `GOOS`/`GOARCH` — demonstrate the binary.

**Interview narrative:** "For a CLI tool distributed to users, Go's single static binary wins.
No runtime to install, instant startup, and goroutines make streaming I/O trivial without
the ceremony of async runtimes."

### Rust — The Safe Systems Tool

**Why you'd choose Rust:** Memory safety without GC, zero-cost abstractions, fearless concurrency,
exhaustive error handling enforced by the compiler.

**Design emphasis:**
- `enum` for typed API response variants (OpenAI vs Anthropic) — the compiler proves you handled
  every variant. No `isinstance` checks at runtime.
- `Result<T, E>` throughout — errors are values, not exceptions. `?` operator propagates cleanly.
- `serde` derives for zero-boilerplate JSON parsing into strongly-typed structs.
- Async streaming via `tokio` + `StreamExt`.

**Interview narrative:** "If this tool were embedded in a latency-critical system — say, a trading
desk assistant — Rust eliminates entire classes of bugs. The compiler catches missing error
handling, data races, and use-after-free at build time, not in production."

### Python — The Rapid Prototype

**Why you'd choose Python:** Fastest path from idea to working code, maximum readability,
ubiquitous LLM ecosystem (LangChain, OpenAI SDK, etc.).

**Design emphasis:**
- **Stdlib-only** — `http.client` + `argparse` + `json`, no `pip install` needed.
  Proves you understand the language, not just its package ecosystem.
- Generator-based streaming: `yield` tokens from a function, consumed in a `for` loop.
  No buffers, no callbacks — just a generator pipeline.
- Rich type hints (`-> Generator[str, None, None]`) even though they're optional.
- Pytest with fixtures for API mocking.

**Interview narrative:** "Python is the obvious choice for LLM prototyping — the ecosystem is
unmatched. But I deliberately used only stdlib to show I can ship a zero-dependency tool
that anyone can run without a virtualenv. The generator pattern maps cleanly to streaming."

### C# — The Enterprise Pipeline

**Why you'd choose C#:** First-class async/await, LINQ for data transformation,
strong typing with low ceremony, excellent tooling (debugging, profiling).

**Design emphasis:**
- `IAsyncEnumerable<T>` pipeline: the stream parser is an async iterator consumed with
  `await foreach`. This is C#'s killer streaming feature — lazy, cancellable, composable.
- LINQ for transforming raw SSE text into typed tokens in a single expression chain.
- `System.Text.Json` source-generated serializers for zero-reflection JSON.
- xUnit with `Theory` / `InlineData` for parameterized API tests.

**Interview narrative:** "In an enterprise .NET shop, IAsyncEnumerable is the idiomatic way to
stream data through a pipeline. It integrates naturally with ASP.NET Core's request pipeline,
so the same streaming pattern used in this CLI tool would plug directly into a web API endpoint."

### Java — The High-Throughput Server

**Why you'd choose Java:** Virtual threads eliminate async/await complexity, mature ecosystem,
predictable GC, excellent observability (JMX, flight recorder).

**Design emphasis:**
- Virtual threads (`Executors.newVirtualThreadPerTaskExecutor`) — each SSE stream runs on
  its own virtual thread with blocking I/O, but the JVM multiplexes thousands cheaply.
  No `async`/`await`, no callback pyramids, no reactive frameworks — just clean synchronous code.
- Records for DTOs (`record ChatMessage(...)`) — immutable, auto-generated equals/hashCode/toString.
- Structured concurrency (preview) — scoped values for cancellation propagation.
- Gradle build with application plugin — `./gradlew run`.

**Interview narrative:** "Virtual threads are Java's answer to Go's goroutines. You write simple
blocking code, but the runtime gives you non-blocking scalability. For a chat tool that might
serve many concurrent users (think: a Slack bot), virtual threads mean no callback spaghetti."

### C++ — The Performance Baseline

**Why you'd choose C++:** Absolute control over memory layout and allocation, zero-overhead
abstractions, predictable latency (no GC pauses).

**Design emphasis:**
- RAII for resource management: the HTTP connection handle, JSON parser, and output buffer
  all clean up deterministically when they leave scope. No `finally` blocks, no `defer`.
- Move semantics: parsed tokens are moved (not copied) through the pipeline.
- `std::variant` + `std::visit` for type-safe union of API response shapes — pattern matching
  at compile time.
- CMake + header-only libs (`nlohmann/json`, `cpp-httplib`) — no package manager needed.

**Interview narrative:** "C++ shines when every microsecond matters. If this tool were processing
thousands of streaming responses on a CPU-bound server — like a real-time translation service —
C++ gives you predictable latency with no GC. You pay in development time, but the runtime is
exactly what you wrote."

### Bash — The Unix Pipeline Citizen

**Why you'd choose Bash:** Zero installation, composes with every Unix tool, ideal for automation
and CI/CD. Proves you understand the OS, not just languages.

**Design emphasis:**
- Pure pipeline composition: `curl` plus `jq` for JSON parsing, `tput` for terminal formatting.
- `trap` for signal handling (Ctrl+C cleanup).
- Named pipes or temp files for multi-line input in interactive mode.
- `bats` for testable shell scripts — treating Bash with the same rigor as a compiled language.
- ShellCheck compliance (no unquoted variables, no word splitting bugs).

**Interview narrative:** "Bash isn't for building applications — it's for gluing them together.
The fact that this tool works as `curl | cht -1` without installing anything is the point.
In production, Bash shines in CI pipelines, deployment scripts, and one-liner data processing.
Writing it testably and portably is harder than it looks."

### Language Selection Guide (Interview Cheat Sheet)

| Scenario | Language | Why |
|----------|----------|-----|
| CLI tool distributed to users | **Go** | Single binary, no runtime, fast startup |
| Latency-critical embedded system | **Rust** | No GC pauses, memory safety at compile time |
| LLM prototype / internal script | **Python** | Fastest dev speed, richest ecosystem |
| Enterprise backend / .NET shop | **C#** | LINQ, IAsyncEnumerable, Visual Studio tooling |
| High-throughput concurrent server | **Java** | Virtual threads, mature observability, predictable GC |
| CPU-bound real-time processing | **C++** | Zero-overhead, predictable latency, no GC |
| CI/CD glue / one-liner automation | **Bash** | Ubiquitous, composes with every Unix tool |

---

## Key Design Decisions (Shared)

1. **No OOP frameworks** — each language uses its own native idioms, not a lowest-common-denominator pattern.
2. **Streaming is required** — no buffering the full response before printing. This is half the challenge.
3. **Two providers** — OpenAI and Anthropic have different API shapes; the abstraction is part of the exercise.
4. **Tests are part of the work** — a language implementation isn't "done" without passing tests.

---

## Recommended IDE

For a multi-language project like this, you have three good options:

| IDE | Best for | Cost |
|-----|----------|------|
| **VS Code** | All 7 languages with extensions. Pragmatic, one tool for everything. | Free |
| **JetBrains Fleet** | Multi-language, lighter than full IntelliJ. Still maturing. | Free (preview) |
| **Zed** (you already use it) | Rust, Go, Python, Bash. Weaker for Java/C++/C#. | Free |

**Recommendation:** Stick with **Zed** for Rust, Go, Python, and Bash (it's excellent for these). Use **VS Code** for C#, Java, and C++ (better language server support). This avoids context-switching overhead while giving you the best tooling per language.
