# Go Learnings — cht CLI Tool

What I learned building a streaming LLM chat tool in Go, from zero to a tested,
production-shaped CLI with two API providers, conversation history, and 11 tests.

---

## Language Fundamentals

| Concept | What I used | When |
|---------|------------|------|
| `:=` vs `=` | Short declaration vs reassignment | Declaring new vars with `:=`, updating existing with `=` |
| Pointers (`*`) | `*http.Response`, `*string` from `flag.String` | Return values, flag variables, dereferencing with `*model` |
| Structs + tags | `type message struct { Role string \`json:"role"\` }` | JSON serialization — backticks, not single quotes |
| Slices | `[]message{}`, `history[:1]`, `append()` | Conversation history, `/clear` trimming |
| Multiple returns | `func chat() (*http.Response, error)` | Every function that can fail |
| `defer` | `defer resp.Body.Close()` | Guaranteed cleanup without `finally` blocks |
| `strings.Builder` | String accumulation in `printStream` | Efficient concatenation in loops — faster than `+=` |

## Error Handling

| Pattern | Code | Why |
|---------|------|-----|
| Error propagation | `return err` — bubbles up to caller | Only `main()` prints errors; every other function returns them |
| Error wrapping | `fmt.Errorf("api call: %w", err)` | `%w` preserves the original so callers can `errors.Is()` it |
| Early return / guard clause | `if err != nil { return err }` | No `else` needed; happy path stays flat |
| `os.Exit(1)` | Kills process immediately | Only in `main()` — never in library functions |

## I/O Patterns

| Pattern | What I learned |
|---------|---------------|
| `bufio.Scanner` | Line-by-line reading from `os.Stdin` and HTTP bodies |
| `scanner.Err()` | Always check after `Scan()` loop — error vs EOF |
| `io.Reader` interface | `printStream(body io.Reader)` — works with any reader |
| `io.ReadAll` | Read entire stdin/body at once for oneshot mode |

## HTTP & APIs

| Concept | Go's approach |
|---------|--------------|
| HTTP client | `http.DefaultClient.Do(req)` — blocking calls, no async/await |
| Request construction | `http.NewRequest` + `req.Header.Set()` |
| Streaming response | Read `resp.Body` line by line — no buffering |
| SSE parsing | `strings.HasPrefix(line, "data: ")` + `json.Unmarshal()` |

## CLI & Configuration

| Tool | What I used |
|------|------------|
| `flag` package | `flag.String()`, `flag.StringVar()`, `flag.Bool()`, `flag.Parse()`, `flag.Args()` |
| Short aliases | `flag.StringVar(model, "m", ...)` binds `-m` to same var as `--model` |
| Env vars | `os.Getenv("OPENAI_API_KEY")` — simple string lookup |
| `.env` + `source` | `export` required for child processes to see variables |

## Testing

| Pattern | How I used it |
|---------|--------------|
| `httptest.NewServer` | Mock HTTP server — no external dependencies, runs in-process |
| Package-level `var` for URLs | `var openaiBaseURL = openaiURL` — override in tests without DI |
| `defer srv.Close()` | Clean up test servers automatically |
| Test coverage | 11 tests: requests, SSE parsing, history logic, error paths |

## Go Tooling

| Command | What it does |
|---------|-------------|
| `go mod init` | Creates `go.mod` — module path + Go version |
| `go build` | Compiles to a binary |
| `go run .` | Builds + runs in one step (`.` = "this package") |
| `go test -v ./...` | Runs all tests with verbose output |
| `gofmt -w main.go` | Formats code to Go's standard style |
| `go doc fmt` | Package documentation in terminal |

## Go Philosophy I Experienced

| Principle | Example from this project |
|-----------|--------------------------|
| Simplicity over magic | No annotations, no DI frameworks, no ORMs — just functions |
| Errors are values | `if err != nil { return err }` — no try/catch, no exceptions |
| Stdlib is rich | `net/http`, `encoding/json`, `bufio`, `flag`, `testing` — zero deps |
| Explicit over implicit | Pointers are visible (`*`), interfaces are structural |
| One way to do it | `gofmt` enforces formatting; idioms like `defer` and `if err := ...` are universal |
