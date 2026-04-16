# `gw` — Google Workspace CLI Design Spec

**Date:** 2026-04-16
**Author:** Peter O'Connor with Claude Code (claude-opus-4-6)
**Status:** Draft — Pending Review

---

## 1. Problem Statement

The current `gw.sh` bash wrapper has three bugs that block the "local markdown to Google Doc" workflow:

1. **Shell escaping drops large content.** Multiline strings passed via `$(cat ...)` are silently truncated or mangled by argument expansion. `create_doc` with `content` appears to succeed but produces an empty document.
2. **The Python `workspace-cli` discards structured data.** The MCP server returns `is_error`, `structured_content`, and `_meta` in every response. The CLI throws all of it away and prints only human-readable text. Error classification is impossible.
3. **Skill reference docs are out of sync with actual tool schemas.** Parameter names in the docs (`action`, `name`, `file_id`) don't match what the tools accept (`start_index`, `file_name`, `content`), causing Pydantic validation errors.

## 2. Solution

Replace `gw.sh` and `workspace-cli` with a single Go binary that speaks MCP JSON-RPC directly to the workspace-mcp daemon over HTTP.

```
Before:  gw.sh → workspace-cli (Python) → HTTP → workspace-mcp (daemon) → Google APIs
After:   gw (Go binary) → HTTP → workspace-mcp (daemon) → Google APIs
```

**Why this solves all three bugs:**

- **ARG_MAX is structurally impossible.** Content travels in an HTTP POST body, not a CLI argument. No shell expansion, no escaping, no size limits beyond what Google's API accepts.
- **Full MCP response is preserved.** The Go client parses the JSON-RPC response directly — `is_error`, `structured_content`, `_meta`, content blocks — nothing is discarded.
- **Typed commands enforce correct parameters.** Each subcommand has a fixed set of typed flags. You can't pass `action=insert` to `modify_doc_text` because `action` isn't a flag. The compiler catches what the docs didn't.

## 3. Architecture

```mermaid
flowchart LR
    subgraph "User / Agent"
        CLI["gw (Go binary)"]
    end
    subgraph "localhost:8042"
        MCP["workspace-mcp v3.2.0<br/>(Python daemon, launchd)"]
    end
    subgraph "Google"
        API["Google Workspace APIs"]
    end
    CLI -- "MCP JSON-RPC<br/>over SSE" --> MCP
    MCP -- "OAuth 2.0" --> API
```

### MCP Protocol Flow

Every `gw` invocation performs a session handshake then the requested operation:

```
1. POST /mcp
   Body:    {"jsonrpc":"2.0","id":1,"method":"initialize","params":{
              "clientInfo":{"name":"gw","version":"<version>"},
              "protocolVersion":"2025-03-26",
              "capabilities":{}
            }}
   Accept:  application/json, text/event-stream

   Response: SSE frame with session capabilities
   Captures: Mcp-Session-Id header
   Validates: protocolVersion in response

2. POST /mcp
   Body:    {"jsonrpc":"2.0","id":2,"method":"tools/call","params":{
              "name":"<tool>","arguments":{...}
            }}
   Accept:  application/json, text/event-stream
   Headers: Mcp-Session-Id: <from step 1>

   Response: SSE frame with tool result
```

All responses arrive as Server-Sent Events:

```
event: message
data: {"jsonrpc":"2.0","id":2,"result":{"content":[...],"isError":false,"_meta":{...}}}
```

### SSE Parsing

- Scanner buffer: 1MB initial, 64MB hard cap (configurable via `Option`)
- Multi-line `data:` frames concatenated with newlines
- Unknown event types skipped (logged, not crashed)
- Empty response body returns a "no data frame" error

### Session Management

- Lazy initialization via `ensureSession()` on first call
- Session ID cached in `Client` struct (mutex-protected)
- On session-invalid error: clear cache, re-initialize, retry **once**
- No on-disk session caching in v1

### v1 Constraints

- **Single-user mode only.** No OAuth 2.1 PKCE flows.
- **Localhost only.** No remote MCP server support.
- **No streaming.** Tool calls return a single SSE frame. Progress notifications ignored.
- `gw doctor` verifies these assumptions at runtime.

## 4. Configuration

### Environment Variables

Resolved via Viper with `GW_` prefix. Legacy aliases supported during transition.

| Env Var | Legacy Alias | Default | Purpose |
|---------|-------------|---------|---------|
| `GW_EMAIL` | `USER_GOOGLE_EMAIL` | (required) | Google account email |
| `GW_MCP_URL` | `WORKSPACE_MCP_URL` | `http://localhost:8042/mcp` | MCP server endpoint |
| `GW_TIMEOUT` | — | `30s` | HTTP timeout per request |

`GW_EMAIL` takes precedence over `USER_GOOGLE_EMAIL` if both are set.

### Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--output <format>` | `-o` | Output format: `text` (default), `json` |
| `--quiet` | `-q` | Suppress non-essential output |
| `--timeout <duration>` | — | Override default timeout |
| `--dry-run` | — | Print JSON-RPC payload without sending (mutating commands) |

Flags override env vars. Viper binding: flag > env > default.

### Cobra Root Command

```go
var rootCmd = &cobra.Command{
    Use:           "gw",
    Short:         "Google Workspace CLI",
    SilenceUsage:  true,
    SilenceErrors: true,
}
```

All command handlers use `cmd.OutOrStdout()` and `cmd.ErrOrStderr()` — never `os.Stdout`/`os.Stderr` directly.

## 5. Command Surface

### Doc Commands

| Command | Description | Wraps | Args Validator |
|---------|-------------|-------|----------------|
| `gw doc create <title> [--content <text>]` | Create Google Doc | `create_doc` | `ExactArgs(1)` |
| `gw doc import <local-file> [--folder ID] [--format md\|html\|docx]` | Local file to native Google Doc | `import_to_google_doc` | `ExactArgs(1)` |
| `gw doc export <doc-id> [--format md\|pdf] [-o file]` | Export doc to local file/stdout | `get_doc_as_markdown` or `export_doc_to_pdf` | `ExactArgs(1)` |
| `gw doc read <doc-id>` | Read raw doc content | `get_doc_content` | `ExactArgs(1)` |
| `gw doc append <doc-id> [file \| -]` | Append text to end of doc | `modify_doc_text` (end_of_segment=true) | `MinimumNArgs(1)` |
| `gw doc update <doc-id> [file \| -]` | Replace entire doc content | `get_doc_content` + `modify_doc_text` | `MinimumNArgs(1)` |
| `gw doc search <query>` | Search docs by name | `search_docs` | `ExactArgs(1)` |
| `gw doc list [--folder ID]` | List docs in folder | `list_docs_in_folder` | `NoArgs` |
| `gw doc comments <doc-id>` | List comments | `list_document_comments` | `ExactArgs(1)` |

**Content handling for `doc import`:** Reads the local file into memory and sends as the `content` parameter. For files >5MB, falls back to uploading via `create_drive_file` first, then converting.

**Content handling for `doc append` and `doc update`:** Accept a file path as the second positional arg, or `-` for explicit stdin, or implicit stdin when stdin is not a TTY and no file arg is given. Error if stdin is a TTY and no file arg is provided.

**`doc update` requires two MCP calls:** First `get_doc_content` to determine document length, then `modify_doc_text` with `start_index=1, end_index=<length-1>` to replace all content.

### Drive Commands

| Command | Description | Wraps | Args Validator |
|---------|-------------|-------|----------------|
| `gw drive upload <local-file> [--folder ID] [--mime-type TYPE]` | Upload as-is | `create_drive_file` | `ExactArgs(1)` |
| `gw drive ls [--folder ID]` | List files | `list_drive_items` | `NoArgs` |
| `gw drive search <query>` | Search | `search_drive_files` | `ExactArgs(1)` |
| `gw drive read <file-id>` | Read content | `get_drive_file_content` | `ExactArgs(1)` |
| `gw drive url <file-id>` | Get download URL | `get_drive_file_download_url` | `ExactArgs(1)` |
| `gw drive share <file-id> [--email USER --role ROLE]` | Get link or grant access | `get_drive_shareable_link` or `manage_drive_access` | `ExactArgs(1)` |
| `gw drive mkdir <name> [--parent ID]` | Create folder | `create_drive_folder` | `ExactArgs(1)` |
| `gw drive cp <file-id> [--folder ID]` | Copy file | `copy_drive_file` | `ExactArgs(1)` |
| `gw drive mv <file-id> [--name NAME] [--folder ID]` | Move/rename | `update_drive_file` | `ExactArgs(1)` |
| `gw drive rm <file-id>` | Trash file (works for docs too) | `update_drive_file` (trashed=true) | `ExactArgs(1)` |

**`drive mv` validation:** At least one of `--name` or `--folder` must be provided. Error with exit 2 if neither is set.

### Utility Commands

| Command | Description | Args Validator |
|---------|-------------|----------------|
| `gw doctor` | Health check: server reachable, session handshake, OAuth mode, protocol version, tool drift | `NoArgs` |
| `gw version` | Print version (ldflags with `debug.ReadBuildInfo` fallback) | `NoArgs` |
| `gw tools` | List all MCP server tools | `NoArgs` |

## 6. MCP Client (`internal/mcp`)

### Core Types

```go
type Client struct {
    httpClient *http.Client
    baseURL    string
    userEmail  string

    mu        sync.Mutex
    sessionID string
}

type JSONRPCRequest struct {
    JSONRPC string `json:"jsonrpc"`
    ID      int    `json:"id"`
    Method  string `json:"method"`
    Params  any    `json:"params"`
}

type JSONRPCResponse struct {
    JSONRPC string          `json:"jsonrpc"`
    ID      int             `json:"id"`
    Result  json.RawMessage `json:"result,omitempty"`
    Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
    Code    int             `json:"code"`
    Message string          `json:"message"`
    Data    json.RawMessage `json:"data,omitempty"`
}

type ToolResult struct {
    Content           []ContentBlock  `json:"content"`
    IsError           bool            `json:"isError"`
    StructuredContent json.RawMessage `json:"structuredContent,omitempty"`
    Meta              json.RawMessage `json:"_meta,omitempty"`
}

type ContentBlock struct {
    Type     string `json:"type"`
    Text     string `json:"text,omitempty"`
    MIMEType string `json:"mimeType,omitempty"`
    Data     string `json:"data,omitempty"`
}

type Tool struct {
    Name        string          `json:"name"`
    Description string          `json:"description"`
    InputSchema json.RawMessage `json:"inputSchema"`
}
```

### Constructor

```go
func NewClient(baseURL, userEmail string, opts ...Option) *Client

type Option func(*Client)
func WithTimeout(d time.Duration) Option
func WithHTTPClient(c *http.Client) Option
func WithMaxSSEBuffer(size int) Option
```

### Methods

```go
// ensureSession lazily initializes or returns cached session.
func (c *Client) ensureSession(ctx context.Context) (string, error)

// CallTool handles session lifecycle internally.
// On session-invalid error: clears cache, re-initializes, retries once.
func (c *Client) CallTool(ctx context.Context, tool string, args map[string]any) (*ToolResult, error)

// ListTools returns all tools available on the MCP server.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error)
```

### Params Builder

```go
type Params map[string]any

func NewParams(email string) Params {
    return Params{"user_google_email": email}
}

// Set always sets the key. Use for required fields and explicit values.
// Set mutates the receiver. Do not branch from a shared Params instance.
func (p Params) Set(key string, value any) Params {
    p[key] = value
    return p
}

// SetIfNotEmpty sets only if the string is non-empty.
// Use for optional string flags.
func (p Params) SetIfNotEmpty(key, value string) Params {
    if value != "" {
        p[key] = value
    }
    return p
}
```

## 7. Error Handling

### Error Types

```go
var (
    ErrConnection = errors.New("connection failed")
    ErrAuth       = errors.New("authentication failed")
    ErrToolCall   = errors.New("tool call failed")
    ErrUsage      = errors.New("usage error")
)
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Runtime error (tool call failed, connection failed, auth failed) |
| 2 | Usage error (bad flags, missing arguments) |

Error types differentiated via stderr messages and `--output json` structured output.

### Error Sources

| Source | Condition | Wraps |
|--------|-----------|-------|
| `http.Client.Do` fails | Server down, network error | `ErrConnection` |
| JSON-RPC `error` field present | Bad request, unknown method | `ErrToolCall` or `ErrAuth` |
| `ToolResult.IsError == true` | Tool executed but failed | `ErrToolCall` |
| Cobra arg/flag validation | Missing required arg, bad flag | `ErrUsage` |

### stdout/stderr Discipline

- **stdout:** Tool output only (text for humans, JSON for `--output json`)
- **stderr:** Errors, warnings, diagnostics. Always.

### Signal Handling

```go
func main() {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    if err := rootCmd.ExecuteContext(ctx); err != nil {
        os.Exit(exitCodeFromError(err))
    }
}
```

All handlers use `cmd.Context()` for context propagation. In-flight HTTP requests cancelled on Ctrl-C.

## 8. Project Layout

```
~/ObsidianNotes/code/gw/
├── cmd/gw/
│   ├── main.go              # signal.NotifyContext, ExecuteContext, exit codes
│   ├── root.go              # Root command, Viper binding, PersistentPreRunE
│   ├── doc.go               # "doc" parent command
│   ├── doc_create.go
│   ├── doc_import.go
│   ├── doc_export.go
│   ├── doc_read.go
│   ├── doc_append.go
│   ├── doc_update.go
│   ├── doc_search.go
│   ├── doc_list.go
│   ├── doc_comments.go
│   ├── drive.go             # "drive" parent command
│   ├── drive_upload.go
│   ├── drive_ls.go
│   ├── drive_search.go
│   ├── drive_read.go
│   ├── drive_url.go
│   ├── drive_share.go
│   ├── drive_mkdir.go
│   ├── drive_cp.go
│   ├── drive_mv.go
│   ├── drive_rm.go
│   ├── doctor.go
│   ├── tools.go
│   └── version.go
├── internal/
│   ├── mcp/
│   │   ├── client.go        # Client struct, NewClient, ensureSession
│   │   ├── client_test.go
│   │   ├── call.go          # CallTool, ListTools
│   │   ├── call_test.go
│   │   ├── params.go
│   │   ├── params_test.go
│   │   ├── errors.go
│   │   └── types.go
│   ├── jsonrpc/
│   │   ├── types.go         # JSONRPCRequest, JSONRPCResponse, JSONRPCError
│   │   └── types_test.go
│   └── sse/
│       ├── parser.go        # SSE frame parser
│       └── parser_test.go
├── docs/superpowers/specs/
│   └── 2026-04-16-gw-cli-design.md  # this file
├── go.mod
├── go.sum
├── Makefile
├── CLAUDE.md
└── README.md
```

### Package Responsibilities

- `cmd/gw/` — Cobra commands. One file per command. No business logic.
- `internal/mcp/` — MCP client. Session management. Tool calling.
- `internal/jsonrpc/` — JSON-RPC 2.0 types. No MCP knowledge.
- `internal/sse/` — SSE frame parser. Reusable. No MCP or domain knowledge.

## 9. Testing Strategy

### Layer 1: SSE Parser (`internal/sse/`)

Unit tests with literal byte strings:

- Single frame happy path
- Large payload (>64KB, >1MB)
- Payload exceeding max buffer (64MB cap)
- Multi-line `data:` frame concatenation
- Unknown event types (skipped)
- Empty response body
- Malformed JSON in data field

### Layer 2: MCP Client (`internal/mcp/`)

Integration tests via `httptest.NewServer`:

```go
func newMCPTestServer(t *testing.T, handler func(method string, params json.RawMessage) any) *httptest.Server {
    t.Helper()
    return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        var req jsonrpc.Request
        json.NewDecoder(r.Body).Decode(&req)

        result := handler(req.Method, req.Params)

        w.Header().Set("Content-Type", "text/event-stream")
        w.Header().Set("Mcp-Session-Id", "test-session-id")
        flusher, _ := w.(http.Flusher)

        resp, _ := json.Marshal(jsonrpc.Response{
            JSONRPC: "2.0",
            ID:      req.ID,
            Result:  mustMarshal(result),
        })
        fmt.Fprintf(w, "event: message\ndata: %s\n\n", resp)
        flusher.Flush()
    }))
}
```

Covers: initialize lifecycle, session reuse, session-invalid retry, error responses, tool-level isError.

### Layer 3: Cobra Commands (`cmd/gw/`)

Capture output via `cmd.SetOut()` / `cmd.SetErr()`:

- Flag parsing and validation
- Required arg enforcement (ExactArgs)
- stdin piping (`doc append` with piped input)
- `--output json` format
- `--dry-run` payload output
- Exit codes for each error category

### No VCR/recorded responses.

Hand-crafted fixtures in test code.

## 10. BDD Contracts

### 10.1 Doc Commands

#### `gw doc create`

```gherkin
Feature: gw doc create

  Scenario: Happy path - create doc with title only
    Given the MCP server is reachable and authenticated
    When I run `gw doc create "Q4 Planning"`
    Then the exit code is 0
    And stdout contains the new document ID
    And the MCP server received a `create_doc` call with title "Q4 Planning"

  Scenario: Happy path - create doc with title and content
    Given the MCP server is reachable and authenticated
    When I run `gw doc create "Q4 Planning" --content "Draft content here"`
    Then the exit code is 0
    And stdout contains the new document ID
    And the MCP server received a `create_doc` call with title "Q4 Planning" and content "Draft content here"

  Scenario: Missing required argument - no title
    When I run `gw doc create`
    Then the exit code is 2
    And stderr contains "required argument" and "title"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error with code -32603 for `create_doc`
    When I run `gw doc create "Q4 Planning"`
    Then the exit code is 1
    And stderr contains the error message from the MCP server

  Scenario: JSON output mode
    Given the MCP server is reachable and authenticated
    When I run `gw doc create "Q4 Planning" --output json`
    Then the exit code is 0
    And stdout is valid JSON containing the raw MCP response

  Scenario: Dry-run mode
    Given the MCP server is reachable and authenticated
    When I run `gw doc create "Q4 Planning" --dry-run`
    Then the exit code is 0
    And stdout contains the JSON-RPC payload that would be sent
    And no MCP call is made
```

#### `gw doc import`

```gherkin
Feature: gw doc import

  Scenario: Happy path - import markdown file
    Given the MCP server is reachable and authenticated
    And a local file "notes.md" exists with 100 bytes of content
    When I run `gw doc import notes.md`
    Then the exit code is 0
    And stdout contains the new document ID
    And the MCP server received an `import_to_google_doc` call with the file content

  Scenario: Happy path - import to specific folder
    Given the MCP server is reachable and authenticated
    And a local file "notes.md" exists
    When I run `gw doc import notes.md --folder abc123`
    Then the exit code is 0
    And the MCP server received an `import_to_google_doc` call with folder_id "abc123"

  Scenario: Large file fallback - file exceeds 5MB
    Given the MCP server is reachable and authenticated
    And a local file "big.docx" exists with 6MB of content
    When I run `gw doc import big.docx`
    Then the exit code is 0
    And the MCP server received a `create_drive_file` call followed by a convert call
    And stdout contains the new document ID

  Scenario: Missing required argument - no file
    When I run `gw doc import`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: File not found
    And no file exists at "missing.md"
    When I run `gw doc import missing.md`
    Then the exit code is 1
    And stderr contains "no such file"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `import_to_google_doc`
    And a local file "notes.md" exists
    When I run `gw doc import notes.md`
    Then the exit code is 1
    And stderr contains the error message from the MCP server
```

#### `gw doc export`

```gherkin
Feature: gw doc export

  Scenario: Happy path - export as markdown to stdout
    Given the MCP server is reachable and authenticated
    And document "doc123" exists
    When I run `gw doc export doc123`
    Then the exit code is 0
    And stdout contains the markdown content of the document
    And the MCP server received a `get_doc_as_markdown` call

  Scenario: Happy path - export as PDF to file
    Given the MCP server is reachable and authenticated
    And document "doc123" exists
    When I run `gw doc export doc123 --format pdf -o output.pdf`
    Then the exit code is 0
    And the file "output.pdf" exists
    And the MCP server received an `export_doc_to_pdf` call

  Scenario: Missing required argument - no doc-id
    When I run `gw doc export`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error - document not found
    Given the MCP server returns isError=true for `get_doc_as_markdown`
    When I run `gw doc export doc123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw doc read`

```gherkin
Feature: gw doc read

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    And document "doc123" exists with content "Hello World"
    When I run `gw doc read doc123`
    Then the exit code is 0
    And stdout contains "Hello World"

  Scenario: Missing required argument - no doc-id
    When I run `gw doc read`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `get_doc_content`
    When I run `gw doc read doc123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw doc append`

```gherkin
Feature: gw doc append

  Scenario: Happy path - append from file
    Given the MCP server is reachable and authenticated
    And a local file "extra.txt" exists with content "appended text"
    When I run `gw doc append doc123 extra.txt`
    Then the exit code is 0
    And the MCP server received a `modify_doc_text` call with end_of_segment=true and text "appended text"

  Scenario: Happy path - append from explicit stdin
    Given the MCP server is reachable and authenticated
    When I pipe "stdin content" to `gw doc append doc123 -`
    Then the exit code is 0
    And the MCP server received a `modify_doc_text` call with text "stdin content"

  Scenario: Happy path - append from implicit stdin (not a terminal)
    Given the MCP server is reachable and authenticated
    And stdin is not a TTY
    When I pipe "piped content" to `gw doc append doc123`
    Then the exit code is 0
    And the MCP server received a `modify_doc_text` call with text "piped content"

  Scenario: No file arg and stdin IS a terminal
    Given stdin is a TTY
    When I run `gw doc append doc123`
    Then the exit code is 2
    And stderr contains a usage hint about providing a file or piping stdin

  Scenario: Empty stdin
    Given stdin is empty (EOF immediately)
    When I run `gw doc append doc123 -`
    Then the exit code is 1
    And stderr contains "empty input"

  Scenario: Missing required argument - no doc-id
    When I run `gw doc append`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `modify_doc_text`
    And a local file "extra.txt" exists
    When I run `gw doc append doc123 extra.txt`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw doc update`

```gherkin
Feature: gw doc update

  Scenario: Happy path - replace doc content from file
    Given the MCP server is reachable and authenticated
    And document "doc123" has content of length 500
    And a local file "new.txt" exists with content "replacement"
    When I run `gw doc update doc123 new.txt`
    Then the exit code is 0
    And the MCP server received a `get_doc_content` call to determine length
    And the MCP server received a `modify_doc_text` call with start_index=1, end_index=499, and text "replacement"

  Scenario: Happy path - replace from stdin
    Given the MCP server is reachable and authenticated
    And document "doc123" has content of length 500
    When I pipe "new content" to `gw doc update doc123 -`
    Then the exit code is 0
    And the MCP server received two calls: get length then replace

  Scenario: Missing required argument - no doc-id
    When I run `gw doc update`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error on first call (get length)
    Given the MCP server returns a JSON-RPC error for `get_doc_content`
    And a local file "new.txt" exists
    When I run `gw doc update doc123 new.txt`
    Then the exit code is 1
    And stderr contains the error message

  Scenario: MCP server error on second call (replace)
    Given the MCP server returns success for `get_doc_content` but error for `modify_doc_text`
    And a local file "new.txt" exists
    When I run `gw doc update doc123 new.txt`
    Then the exit code is 1
    And stderr contains the error message from the replace call
```

#### `gw doc search`

```gherkin
Feature: gw doc search

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw doc search "quarterly review"`
    Then the exit code is 0
    And stdout contains matching documents with IDs and titles

  Scenario: No results
    Given the MCP server returns an empty result set for `search_docs`
    When I run `gw doc search "nonexistent"`
    Then the exit code is 0
    And stdout indicates no documents found

  Scenario: Missing required argument - no query
    When I run `gw doc search`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `search_docs`
    When I run `gw doc search "test"`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw doc list`

```gherkin
Feature: gw doc list

  Scenario: Happy path - list all docs
    Given the MCP server is reachable and authenticated
    When I run `gw doc list`
    Then the exit code is 0
    And stdout contains a list of documents

  Scenario: Happy path - list docs in folder
    Given the MCP server is reachable and authenticated
    When I run `gw doc list --folder folder123`
    Then the exit code is 0
    And the MCP server received a `list_docs_in_folder` call with folder_id "folder123"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `list_docs_in_folder`
    When I run `gw doc list`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw doc comments`

```gherkin
Feature: gw doc comments

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    And document "doc123" has 3 comments
    When I run `gw doc comments doc123`
    Then the exit code is 0
    And stdout contains 3 comments with author and content

  Scenario: Missing required argument - no doc-id
    When I run `gw doc comments`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `list_document_comments`
    When I run `gw doc comments doc123`
    Then the exit code is 1
    And stderr contains the error message
```

### 10.2 Drive Commands

#### `gw drive upload`

```gherkin
Feature: gw drive upload

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    And a local file "report.pdf" exists
    When I run `gw drive upload report.pdf`
    Then the exit code is 0
    And stdout contains the uploaded file ID
    And the MCP server received a `create_drive_file` call

  Scenario: Happy path - with folder and mime type
    Given the MCP server is reachable and authenticated
    And a local file "data.csv" exists
    When I run `gw drive upload data.csv --folder folder123 --mime-type text/csv`
    Then the exit code is 0
    And the MCP server received a `create_drive_file` call with folder_id "folder123" and mime_type "text/csv"

  Scenario: Missing required argument - no file
    When I run `gw drive upload`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: File not found
    When I run `gw drive upload nonexistent.pdf`
    Then the exit code is 1
    And stderr contains "no such file"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `create_drive_file`
    And a local file "report.pdf" exists
    When I run `gw drive upload report.pdf`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive ls`

```gherkin
Feature: gw drive ls

  Scenario: Happy path - list root
    Given the MCP server is reachable and authenticated
    When I run `gw drive ls`
    Then the exit code is 0
    And stdout contains a list of files and folders

  Scenario: Happy path - list specific folder
    Given the MCP server is reachable and authenticated
    When I run `gw drive ls --folder folder123`
    Then the exit code is 0
    And the MCP server received a `list_drive_items` call with folder_id "folder123"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `list_drive_items`
    When I run `gw drive ls`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive search`

```gherkin
Feature: gw drive search

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw drive search "budget 2026"`
    Then the exit code is 0
    And stdout contains matching files

  Scenario: Missing required argument - no query
    When I run `gw drive search`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `search_drive_files`
    When I run `gw drive search "test"`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive read`

```gherkin
Feature: gw drive read

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw drive read file123`
    Then the exit code is 0
    And stdout contains the file content

  Scenario: Missing required argument - no file-id
    When I run `gw drive read`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `get_drive_file_content`
    When I run `gw drive read file123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive url`

```gherkin
Feature: gw drive url

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw drive url file123`
    Then the exit code is 0
    And stdout contains a download URL

  Scenario: Missing required argument - no file-id
    When I run `gw drive url`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `get_drive_file_download_url`
    When I run `gw drive url file123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive share`

```gherkin
Feature: gw drive share

  Scenario: Happy path - get shareable link (no flags)
    Given the MCP server is reachable and authenticated
    When I run `gw drive share file123`
    Then the exit code is 0
    And stdout contains a shareable link
    And the MCP server received a `get_drive_shareable_link` call

  Scenario: Happy path - grant access to user
    Given the MCP server is reachable and authenticated
    When I run `gw drive share file123 --email user@example.com --role writer`
    Then the exit code is 0
    And the MCP server received a `manage_drive_access` call with email and role

  Scenario: Missing required argument - no file-id
    When I run `gw drive share`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `get_drive_shareable_link`
    When I run `gw drive share file123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive mkdir`

```gherkin
Feature: gw drive mkdir

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw drive mkdir "Project Files"`
    Then the exit code is 0
    And stdout contains the new folder ID

  Scenario: Happy path - with parent
    Given the MCP server is reachable and authenticated
    When I run `gw drive mkdir "Subfolder" --parent parent123`
    Then the exit code is 0
    And the MCP server received a `create_drive_folder` call with parent_id "parent123"

  Scenario: Missing required argument - no name
    When I run `gw drive mkdir`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `create_drive_folder`
    When I run `gw drive mkdir "Test"`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive cp`

```gherkin
Feature: gw drive cp

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw drive cp file123`
    Then the exit code is 0
    And stdout contains the copied file ID

  Scenario: Happy path - copy to folder
    Given the MCP server is reachable and authenticated
    When I run `gw drive cp file123 --folder dest456`
    Then the exit code is 0
    And the MCP server received a `copy_drive_file` call with folder_id "dest456"

  Scenario: Missing required argument - no file-id
    When I run `gw drive cp`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `copy_drive_file`
    When I run `gw drive cp file123`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive mv`

```gherkin
Feature: gw drive mv

  Scenario: Happy path - rename
    Given the MCP server is reachable and authenticated
    When I run `gw drive mv file123 --name "New Name.pdf"`
    Then the exit code is 0
    And the MCP server received an `update_drive_file` call with name "New Name.pdf"

  Scenario: Happy path - move to folder
    Given the MCP server is reachable and authenticated
    When I run `gw drive mv file123 --folder dest456`
    Then the exit code is 0
    And the MCP server received an `update_drive_file` call with folder_id "dest456"

  Scenario: Missing required argument - no file-id
    When I run `gw drive mv`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: No operation specified
    When I run `gw drive mv file123`
    Then the exit code is 2
    And stderr contains "at least one of --name or --folder is required"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `update_drive_file`
    When I run `gw drive mv file123 --name "x"`
    Then the exit code is 1
    And stderr contains the error message
```

#### `gw drive rm`

```gherkin
Feature: gw drive rm

  Scenario: Happy path - trash file
    Given the MCP server is reachable and authenticated
    When I run `gw drive rm file123`
    Then the exit code is 0
    And the MCP server received an `update_drive_file` call with trashed=true

  Scenario: Missing required argument - no file-id
    When I run `gw drive rm`
    Then the exit code is 2
    And stderr contains "required argument"

  Scenario: MCP server error
    Given the MCP server returns a JSON-RPC error for `update_drive_file`
    When I run `gw drive rm file123`
    Then the exit code is 1
    And stderr contains the error message

  Scenario: Dry-run mode
    When I run `gw drive rm file123 --dry-run`
    Then the exit code is 0
    And stdout contains the JSON-RPC payload with trashed=true
    And no MCP call is made
```

### 10.3 Utility Commands

#### `gw doctor`

```gherkin
Feature: gw doctor

  Scenario: Happy path - all checks pass
    Given the MCP server is reachable
    And session handshake succeeds
    And OAuth 2.1 is not enabled
    And the protocol version is compatible
    And no tool drift is detected
    When I run `gw doctor`
    Then the exit code is 0
    And stdout shows all checks passing

  Scenario: MCP server unreachable
    Given the MCP server is not reachable at the configured URL
    When I run `gw doctor`
    Then the exit code is 1
    And stderr contains "MCP server unreachable"

  Scenario: Protocol version mismatch
    Given the MCP server returns an incompatible protocol version
    When I run `gw doctor`
    Then the exit code is 1
    And stdout shows the protocol version check failing

  Scenario: Tool drift detected
    Given the MCP server exposes tools not known to the CLI
    When I run `gw doctor`
    Then the exit code is 0
    And stdout warns about tool drift with unknown tool names
```

#### `gw version`

```gherkin
Feature: gw version

  Scenario: Version from ldflags
    Given the binary was built with ldflags version "1.2.3"
    When I run `gw version`
    Then the exit code is 0
    And stdout contains "1.2.3"

  Scenario: Fallback to debug.ReadBuildInfo
    Given the binary was built without ldflags
    When I run `gw version`
    Then the exit code is 0
    And stdout contains a version string from build info
```

#### `gw tools`

```gherkin
Feature: gw tools

  Scenario: Happy path
    Given the MCP server is reachable and authenticated
    When I run `gw tools`
    Then the exit code is 0
    And stdout contains tool names and descriptions

  Scenario: MCP server error
    Given the MCP server is not reachable
    When I run `gw tools`
    Then the exit code is 1
    And stderr contains a connection error message
```

### 10.4 Critical Behaviors

#### SSE Parsing

```gherkin
Feature: SSE stream parsing

  Scenario: Single SSE frame with valid JSON
    Given an SSE stream containing `event: message\ndata: {"result":"ok"}\n\n`
    When the parser processes the stream
    Then it yields one event with JSON payload {"result":"ok"}

  Scenario: Large payload within initial buffer
    Given an SSE stream with a 500KB JSON data field
    When the parser processes the stream
    Then it yields the complete payload without truncation

  Scenario: Payload exceeding initial buffer but within max
    Given an SSE stream with a 2MB JSON data field
    When the parser processes the stream
    Then the scanner grows its buffer and yields the complete payload

  Scenario: Payload exceeding max buffer (64MB)
    Given an SSE stream with a 65MB data field
    When the parser processes the stream
    Then it returns a buffer overflow error

  Scenario: Multi-line data field
    Given an SSE stream with data split across multiple `data:` lines
    When the parser processes the stream
    Then the lines are concatenated with newlines and parsed as one payload

  Scenario: Unknown event type
    Given an SSE stream with `event: custom_type`
    When the parser processes the stream
    Then it skips the unknown event without error

  Scenario: Empty response body
    Given an empty SSE stream
    When the parser processes the stream
    Then it returns a "no data frame" error

  Scenario: Malformed JSON in data field
    Given an SSE stream with `data: {not valid json}\n\n`
    When the parser processes the stream
    Then it returns a JSON parse error
```

#### Session Management

```gherkin
Feature: MCP session management

  Scenario: Lazy initialization on first call
    Given no session has been established
    When the client makes its first CallTool request
    Then ensureSession initializes a new session
    And the session ID is cached in the client struct
    And the tool call proceeds with the new session

  Scenario: Cached session reuse
    Given a session has already been established
    When the client makes a second CallTool request
    Then ensureSession returns immediately without a new handshake
    And the cached session ID is used

  Scenario: Session-invalid error triggers single retry
    Given a cached session exists but the server returns session-invalid
    When the client makes a CallTool request
    Then the client clears the cached session
    And initializes a new session
    And retries the call exactly once

  Scenario: Retry also fails
    Given a cached session exists and retry also returns session-invalid
    When the client makes a CallTool request
    Then the client returns the error after the single retry (no infinite loop)
```

#### Large Content Handling

```gherkin
Feature: Large content handling

  Scenario: Content under 5MB sent directly
    Given a local file of 4MB
    When `gw doc import` is invoked with this file
    Then the content is sent as the `content` parameter in the HTTP POST body

  Scenario: Content over 5MB triggers Drive upload fallback
    Given a local file of 6MB
    When `gw doc import` is invoked with this file
    Then the client first uploads via `create_drive_file`
    Then converts the uploaded file to a Google Doc
```

#### Stdin Piping

```gherkin
Feature: Stdin piping

  Scenario: Explicit stdin marker `-`
    Given stdin contains "hello from pipe"
    When I run `gw doc append doc123 -`
    Then the command reads from stdin
    And the MCP call includes text "hello from pipe"

  Scenario: Implicit stdin (not a terminal)
    Given stdin is not a TTY and contains "implicit pipe"
    When I run `gw doc append doc123`
    Then the command reads from stdin

  Scenario: No file arg and stdin IS a terminal
    Given stdin is a TTY
    When I run `gw doc append doc123`
    Then the exit code is 2
    And stderr contains a usage hint

  Scenario: Empty stdin
    Given stdin is empty (EOF immediately)
    When I run `gw doc append doc123 -`
    Then the exit code is 1
    And stderr contains "empty input"
```

#### Signal Handling

```gherkin
Feature: Signal handling

  Scenario: Ctrl-C during in-flight HTTP request
    Given the client has an in-flight request to the MCP server
    When the process receives SIGINT
    Then the HTTP request is cancelled via context
    And the process exits with a non-zero exit code

  Scenario: Ctrl-C before any request
    Given the CLI is parsing arguments
    When the process receives SIGINT
    Then the process exits promptly
```

#### Error Classification

```gherkin
Feature: Error classification

  Scenario: JSON-RPC error response
    Given the MCP server returns a JSON-RPC error with code -32600
    When any gw command processes the response
    Then exit code is 1
    And stderr contains the error message

  Scenario: Tool-level isError
    Given the MCP server returns isError=true in the tool result
    When any gw command processes the response
    Then exit code is 1
    And stderr contains the tool error text

  Scenario: Connection refused
    Given the MCP server is not listening
    When any gw command attempts a call
    Then exit code is 1
    And stderr contains "connection" error text

  Scenario: Usage error
    Given an invalid command invocation
    When any gw command is run
    Then exit code is 2
    And stderr contains usage guidance
```

#### Output Formats

```gherkin
Feature: Output format control

  Scenario: Default text output
    Given the MCP server returns a result
    When I run `gw doc search "test"`
    Then stdout contains human-readable text

  Scenario: JSON output
    Given the MCP server returns a result
    When I run `gw doc search "test" --output json`
    Then stdout is valid JSON matching the raw MCP response

  Scenario: Invalid output format
    When I run `gw doc search "test" --output xml`
    Then the exit code is 2
    And stderr contains "invalid output format"
```

#### Env Var Resolution

```gherkin
Feature: Environment variable resolution

  Scenario: GW_EMAIL sets the email
    Given GW_EMAIL="user@example.com"
    When the CLI resolves configuration
    Then the email is "user@example.com"

  Scenario: USER_GOOGLE_EMAIL legacy alias
    Given GW_EMAIL is not set and USER_GOOGLE_EMAIL="legacy@example.com"
    When the CLI resolves configuration
    Then the email is "legacy@example.com"

  Scenario: GW_EMAIL takes precedence
    Given GW_EMAIL="primary@example.com" and USER_GOOGLE_EMAIL="legacy@example.com"
    When the CLI resolves configuration
    Then the email is "primary@example.com"

  Scenario: GW_MCP_URL override
    Given GW_MCP_URL="http://localhost:8080/mcp"
    When the CLI resolves configuration
    Then the MCP URL is "http://localhost:8080/mcp"

  Scenario: GW_TIMEOUT default
    Given GW_TIMEOUT is not set
    When the CLI resolves configuration
    Then the timeout is 30 seconds

  Scenario: GW_TIMEOUT override
    Given GW_TIMEOUT="60s"
    When the CLI resolves configuration
    Then the timeout is 60 seconds
```

#### Dry-Run

```gherkin
Feature: Dry-run mode

  Scenario: Dry-run on mutating command
    When I run `gw doc create "Test" --dry-run`
    Then exit code is 0
    And stdout contains the JSON-RPC request payload
    And no HTTP request is sent to the MCP server

  Scenario: Dry-run with JSON output
    When I run `gw doc create "Test" --dry-run --output json`
    Then stdout is valid JSON containing the request payload
```

## 11. Build and Install

```makefile
VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/gw ./cmd/gw

install: build
	cp bin/gw ~/.local/bin/gw

test:
	go test ./...

lint:
	golangci-lint run
```

Binary installs to `~/.local/bin/gw`.

## 12. Migration Plan

1. Build and test `gw` Go binary
2. Install to `~/.local/bin/gw`
3. Remove `gw.sh` from `~/.claude/skills/google-workspace/scripts/`
4. Update skill reference docs to match actual tool parameter schemas
5. Update `SKILL.md` to reference Go binary
6. Remove `workspace-cli` Python dependency
7. Keep workspace-mcp daemon running (unchanged backend)

## 13. What This Does Not Do

- **Does not replace workspace-mcp.** The Python daemon stays as the backend.
- **Does not cover all 12 services in v1.** Doc + Drive only. Gmail, Calendar, Sheets, etc. deferred.
- **Does not handle OAuth 2.1 flows.** Single-user mode only. `gw doctor` warns if OAuth 2.1 is enabled.
- **Does not replace MCP tool access from Claude Code.** Claude Code can still call workspace-mcp directly. This is for CLI and script usage.
