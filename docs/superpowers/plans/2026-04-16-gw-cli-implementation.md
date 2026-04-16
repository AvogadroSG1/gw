# `gw` CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go CLI binary that replaces `gw.sh` by speaking MCP JSON-RPC directly to workspace-mcp over HTTP, providing typed `doc` and `drive` subcommands.

**Architecture:** Single Go binary talks directly to workspace-mcp daemon on localhost:8042 via MCP streamable-http (JSON-RPC over SSE). Two HTTP calls per invocation: initialize (session handshake) then the tool call. No Python dependencies at runtime.

**Tech Stack:** Go 1.22+, Cobra (CLI framework), Viper (config), testify (assertions), `net/http` + `bufio` (SSE parsing), `httptest` (test server)

**Spec:** `docs/superpowers/specs/2026-04-16-gw-cli-design.md`

---

## File Map

| File | Responsibility |
|------|----------------|
| `go.mod` | Module definition: `github.com/poconnor/gw` |
| `Makefile` | Build, test, lint, install targets |
| `CLAUDE.md` | Project-specific agent instructions |
| `cmd/gw/main.go` | Entry point: signal handling, exit codes |
| `cmd/gw/root.go` | Root command, Viper config, PersistentPreRunE (create MCP client) |
| `cmd/gw/doc.go` | `doc` parent command |
| `cmd/gw/doc_create.go` | `gw doc create` |
| `cmd/gw/doc_import.go` | `gw doc import` |
| `cmd/gw/doc_export.go` | `gw doc export` |
| `cmd/gw/doc_read.go` | `gw doc read` |
| `cmd/gw/doc_append.go` | `gw doc append` |
| `cmd/gw/doc_update.go` | `gw doc update` |
| `cmd/gw/doc_search.go` | `gw doc search` |
| `cmd/gw/doc_list.go` | `gw doc list` |
| `cmd/gw/doc_comments.go` | `gw doc comments` |
| `cmd/gw/drive.go` | `drive` parent command |
| `cmd/gw/drive_upload.go` | `gw drive upload` |
| `cmd/gw/drive_ls.go` | `gw drive ls` |
| `cmd/gw/drive_search.go` | `gw drive search` |
| `cmd/gw/drive_read.go` | `gw drive read` |
| `cmd/gw/drive_url.go` | `gw drive url` |
| `cmd/gw/drive_share.go` | `gw drive share` |
| `cmd/gw/drive_mkdir.go` | `gw drive mkdir` |
| `cmd/gw/drive_cp.go` | `gw drive cp` |
| `cmd/gw/drive_mv.go` | `gw drive mv` |
| `cmd/gw/drive_rm.go` | `gw drive rm` |
| `cmd/gw/doctor.go` | `gw doctor` |
| `cmd/gw/tools_cmd.go` | `gw tools` |
| `cmd/gw/version.go` | `gw version` |
| `internal/sse/parser.go` | SSE frame parser |
| `internal/sse/parser_test.go` | SSE parser unit tests |
| `internal/jsonrpc/types.go` | JSON-RPC 2.0 request/response types |
| `internal/jsonrpc/types_test.go` | JSON-RPC serialization tests |
| `internal/mcp/types.go` | MCP-specific types: ToolResult, ContentBlock, Tool |
| `internal/mcp/errors.go` | Error sentinels and exit code mapping |
| `internal/mcp/params.go` | Params builder |
| `internal/mcp/params_test.go` | Params builder tests |
| `internal/mcp/client.go` | Client struct, NewClient, ensureSession |
| `internal/mcp/client_test.go` | Client tests with httptest |
| `internal/mcp/call.go` | CallTool, ListTools methods |
| `internal/mcp/call_test.go` | CallTool/ListTools tests |
| `internal/mcp/testhelper_test.go` | Shared newMCPTestServer helper |

---

## Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`, `Makefile`, `CLAUDE.md`, `cmd/gw/main.go`, `cmd/gw/root.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd ~/ObsidianNotes/code/gw
go mod init github.com/poconnor/gw
```

- [ ] **Step 2: Install dependencies**

```bash
cd ~/ObsidianNotes/code/gw
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/stretchr/testify@latest
```

- [ ] **Step 3: Create `cmd/gw/main.go`**

```go
package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/poconnor/gw/internal/mcp"
)

var version = "dev"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(exitCodeFromError(err))
	}
}

func exitCodeFromError(err error) int {
	if errors.Is(err, mcp.ErrUsage) {
		return 2
	}
	return 1
}
```

- [ ] **Step 4: Create `cmd/gw/root.go`**

```go
package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/poconnor/gw/internal/mcp"
)

var mcpClient *mcp.Client

var rootCmd = &cobra.Command{
	Use:           "gw",
	Short:         "Google Workspace CLI",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		email := viper.GetString("email")
		if email == "" {
			return fmt.Errorf("%w: GW_EMAIL or USER_GOOGLE_EMAIL must be set", mcp.ErrUsage)
		}
		mcpURL := viper.GetString("mcp_url")
		timeout, err := time.ParseDuration(viper.GetString("timeout"))
		if err != nil {
			return fmt.Errorf("%w: invalid timeout: %s", mcp.ErrUsage, err)
		}
		mcpClient = mcp.NewClient(mcpURL, email, mcp.WithTimeout(timeout))
		return nil
	},
}

func init() {
	viper.SetDefault("mcp_url", "http://localhost:8042/mcp")
	viper.SetDefault("timeout", "30s")

	viper.BindEnv("email", "GW_EMAIL", "USER_GOOGLE_EMAIL")
	viper.BindEnv("mcp_url", "GW_MCP_URL", "WORKSPACE_MCP_URL")
	viper.BindEnv("timeout", "GW_TIMEOUT")

	rootCmd.PersistentFlags().StringP("output", "o", "text", "Output format: text, json")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "Suppress non-essential output")
	rootCmd.PersistentFlags().String("timeout", "", "HTTP timeout (overrides GW_TIMEOUT)")
	rootCmd.PersistentFlags().Bool("dry-run", false, "Print JSON-RPC payload without sending")

	viper.BindPFlag("timeout", rootCmd.PersistentFlags().Lookup("timeout"))
}
```

- [ ] **Step 5: Create `Makefile`**

```makefile
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: build install test lint clean

build:
	go build $(LDFLAGS) -o bin/gw ./cmd/gw

install: build
	cp bin/gw ~/.local/bin/gw

test:
	go test ./... -v

lint:
	golangci-lint run

clean:
	rm -rf bin/
```

- [ ] **Step 6: Create `CLAUDE.md`**

```markdown
# gw - Google Workspace CLI

Go CLI that speaks MCP JSON-RPC directly to workspace-mcp daemon.

## Commands
- `make build` — build binary to `bin/gw`
- `make test` — run all tests
- `make install` — install to `~/.local/bin/gw`

## Code Rules
- NEVER use `os.Stdout` or `os.Stderr` in command handlers. Use `cmd.OutOrStdout()` and `cmd.ErrOrStderr()`.
- One file per Cobra command in `cmd/gw/`.
- No business logic in command files — delegate to `internal/mcp`.
- All tests use `testify/assert` and `testify/require`.

## Architecture
- `internal/sse/` — SSE parser. No MCP knowledge.
- `internal/jsonrpc/` — JSON-RPC 2.0 types. No MCP knowledge.
- `internal/mcp/` — MCP client, types, params, errors.
- `cmd/gw/` — Cobra commands. Thin wrappers.

## Env Vars
- `GW_EMAIL` (or `USER_GOOGLE_EMAIL`) — required
- `GW_MCP_URL` (or `WORKSPACE_MCP_URL`) — default `http://localhost:8042/mcp`
- `GW_TIMEOUT` — default `30s`
```

- [ ] **Step 7: Verify the project compiles**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

Expected: Build succeeds (binary won't do much yet, but compiles).

- [ ] **Step 8: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add go.mod go.sum Makefile CLAUDE.md cmd/
git commit -m "feat: scaffold gw CLI project with root command and signal handling"
```

---

## Task 2: JSON-RPC Types (`internal/jsonrpc`)

**Files:**
- Create: `internal/jsonrpc/types.go`, `internal/jsonrpc/types_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/jsonrpc/types_test.go`:

```go
package jsonrpc_test

import (
	"encoding/json"
	"testing"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestMarshal(t *testing.T) {
	req := jsonrpc.Request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]any{
			"name": "create_doc",
		},
	}
	data, err := json.Marshal(req)
	require.NoError(t, err)

	var parsed map[string]any
	require.NoError(t, json.Unmarshal(data, &parsed))
	assert.Equal(t, "2.0", parsed["jsonrpc"])
	assert.Equal(t, "tools/call", parsed["method"])
	assert.Equal(t, float64(1), parsed["id"])
}

func TestResponseUnmarshalSuccess(t *testing.T) {
	raw := `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"hello"}]}}`
	var resp jsonrpc.Response
	err := json.Unmarshal([]byte(raw), &resp)
	require.NoError(t, err)
	assert.Equal(t, "2.0", resp.JSONRPC)
	assert.Equal(t, 1, resp.ID)
	assert.Nil(t, resp.Error)
	assert.NotNil(t, resp.Result)
}

func TestResponseUnmarshalError(t *testing.T) {
	raw := `{"jsonrpc":"2.0","id":1,"error":{"code":-32600,"message":"Invalid Request"}}`
	var resp jsonrpc.Response
	err := json.Unmarshal([]byte(raw), &resp)
	require.NoError(t, err)
	assert.Nil(t, resp.Result)
	require.NotNil(t, resp.Error)
	assert.Equal(t, -32600, resp.Error.Code)
	assert.Equal(t, "Invalid Request", resp.Error.Message)
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/jsonrpc/ -v
```

Expected: FAIL — package `jsonrpc` does not exist yet.

- [ ] **Step 3: Write implementation**

Create `internal/jsonrpc/types.go`:

```go
package jsonrpc

import "encoding/json"

// Request is a JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

// Response is a JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is a JSON-RPC 2.0 error object.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/jsonrpc/ -v
```

Expected: PASS (3 tests).

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add internal/jsonrpc/
git commit -m "feat: add JSON-RPC 2.0 types with serialization tests"
```

---

## Task 3: SSE Parser (`internal/sse`)

**Files:**
- Create: `internal/sse/parser.go`, `internal/sse/parser_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/sse/parser_test.go`:

```go
package sse_test

import (
	"strings"
	"testing"

	"github.com/poconnor/gw/internal/sse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSingleFrame(t *testing.T) {
	input := "event: message\ndata: {\"result\":\"ok\"}\n\n"
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "message", events[0].Type)
	assert.Equal(t, `{"result":"ok"}`, events[0].Data)
}

func TestParseMultiLineData(t *testing.T) {
	input := "event: message\ndata: {\"line1\":\n data: \"value\"}\n\n"
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "{\"line1\":\n\"value\"}", events[0].Data)
}

func TestParseUnknownEventTypeSkipped(t *testing.T) {
	input := "event: custom\ndata: ignored\n\nevent: message\ndata: {\"ok\":true}\n\n"
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	// Both events returned — caller decides what to use
	require.Len(t, events, 2)
	assert.Equal(t, "custom", events[0].Type)
	assert.Equal(t, "message", events[1].Type)
}

func TestParseEmptyBody(t *testing.T) {
	events, err := sse.Parse(strings.NewReader(""))
	require.NoError(t, err)
	assert.Empty(t, events)
}

func TestParseLargePayload(t *testing.T) {
	// 500KB payload — within default buffer
	bigData := strings.Repeat("x", 500*1024)
	input := "event: message\ndata: " + bigData + "\n\n"
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Len(t, events[0].Data, 500*1024)
}

func TestParseVeryLargePayload(t *testing.T) {
	// 2MB payload — exceeds default 64KB scanner buffer, within 1MB initial
	bigData := strings.Repeat("y", 2*1024*1024)
	input := "event: message\ndata: " + bigData + "\n\n"
	events, err := sse.ParseWithBuffer(strings.NewReader(input), 4*1024*1024, 64*1024*1024)
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Len(t, events[0].Data, 2*1024*1024)
}

func TestParseNoEventType(t *testing.T) {
	// SSE spec: event type defaults to empty string if not specified
	input := "data: {\"bare\":true}\n\n"
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "", events[0].Type)
	assert.Equal(t, `{"bare":true}`, events[0].Data)
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/sse/ -v
```

Expected: FAIL — package `sse` does not exist yet.

- [ ] **Step 3: Write implementation**

Create `internal/sse/parser.go`:

```go
package sse

import (
	"bufio"
	"io"
	"strings"
)

const (
	DefaultInitialBuf = 1 << 20  // 1MB
	DefaultMaxBuf     = 64 << 20 // 64MB
)

// Event is a single Server-Sent Event.
type Event struct {
	Type string // "event:" value, empty if not specified
	Data string // concatenated "data:" lines
}

// Parse reads SSE events from r using default buffer sizes.
func Parse(r io.Reader) ([]Event, error) {
	return ParseWithBuffer(r, DefaultInitialBuf, DefaultMaxBuf)
}

// ParseWithBuffer reads SSE events with configurable buffer sizes.
func ParseWithBuffer(r io.Reader, initialBuf, maxBuf int) ([]Event, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, initialBuf), maxBuf)

	var events []Event
	var currentType string
	var dataLines []string

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			// Empty line = end of event
			if len(dataLines) > 0 {
				events = append(events, Event{
					Type: currentType,
					Data: strings.Join(dataLines, "\n"),
				})
			}
			currentType = ""
			dataLines = nil
			continue
		}

		if strings.HasPrefix(line, "event: ") {
			currentType = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			dataLines = append(dataLines, strings.TrimPrefix(line, "data: "))
		} else if line == "data:" {
			dataLines = append(dataLines, "")
		}
		// Ignore comments (lines starting with ":") and unknown fields
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Handle last event if stream doesn't end with double newline
	if len(dataLines) > 0 {
		events = append(events, Event{
			Type: currentType,
			Data: strings.Join(dataLines, "\n"),
		})
	}

	return events, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/sse/ -v
```

Expected: PASS (7 tests).

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add internal/sse/
git commit -m "feat: add SSE parser with configurable buffer sizes"
```

---

## Task 4: MCP Types, Errors, and Params (`internal/mcp`)

**Files:**
- Create: `internal/mcp/types.go`, `internal/mcp/errors.go`, `internal/mcp/params.go`, `internal/mcp/params_test.go`

- [ ] **Step 1: Write the failing params test**

Create `internal/mcp/params_test.go`:

```go
package mcp_test

import (
	"testing"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/stretchr/testify/assert"
)

func TestNewParams(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	assert.Equal(t, "user@example.com", p["user_google_email"])
}

func TestParamsSet(t *testing.T) {
	p := mcp.NewParams("user@example.com").Set("title", "My Doc")
	assert.Equal(t, "My Doc", p["title"])
}

func TestParamsSetZeroValueInt(t *testing.T) {
	p := mcp.NewParams("user@example.com").Set("start_index", 0)
	assert.Equal(t, 0, p["start_index"])
}

func TestParamsSetFalse(t *testing.T) {
	p := mcp.NewParams("user@example.com").Set("starred", false)
	assert.Equal(t, false, p["starred"])
}

func TestParamsSetIfNotEmpty(t *testing.T) {
	p := mcp.NewParams("user@example.com").
		SetIfNotEmpty("folder_id", "abc123").
		SetIfNotEmpty("format", "")
	assert.Equal(t, "abc123", p["folder_id"])
	_, hasFormat := p["format"]
	assert.False(t, hasFormat)
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/mcp/ -v
```

Expected: FAIL — package `mcp` does not exist yet.

- [ ] **Step 3: Write `internal/mcp/types.go`**

```go
package mcp

import "encoding/json"

// ToolResult is the result of an MCP tools/call invocation.
type ToolResult struct {
	Content           []ContentBlock  `json:"content"`
	IsError           bool            `json:"isError"`
	StructuredContent json.RawMessage `json:"structuredContent,omitempty"`
	Meta              json.RawMessage `json:"_meta,omitempty"`
}

// ContentBlock is a single content item in a tool result.
type ContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	MIMEType string `json:"mimeType,omitempty"`
	Data     string `json:"data,omitempty"`
}

// TextContent returns the concatenated text from all text content blocks.
func (r *ToolResult) TextContent() string {
	var s string
	for _, b := range r.Content {
		if b.Type == "text" {
			s += b.Text
		}
	}
	return s
}

// Tool represents an available MCP tool from tools/list.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}
```

- [ ] **Step 4: Write `internal/mcp/errors.go`**

```go
package mcp

import "errors"

var (
	// ErrConnection indicates the MCP server could not be reached.
	ErrConnection = errors.New("connection failed")

	// ErrAuth indicates an authentication or authorization failure.
	ErrAuth = errors.New("authentication failed")

	// ErrToolCall indicates the MCP tool call failed.
	ErrToolCall = errors.New("tool call failed")

	// ErrUsage indicates a CLI usage error (bad flags, missing args).
	ErrUsage = errors.New("usage error")
)
```

- [ ] **Step 5: Write `internal/mcp/params.go`**

```go
package mcp

// Params builds the arguments map for an MCP tool call.
// Set mutates the receiver. Do not branch from a shared Params instance.
type Params map[string]any

// NewParams creates a Params with the required user_google_email field.
func NewParams(email string) Params {
	return Params{"user_google_email": email}
}

// Set always sets the key. Use for required fields and explicit values
// including zero values (0, false, "").
func (p Params) Set(key string, value any) Params {
	p[key] = value
	return p
}

// SetIfNotEmpty sets only if the string is non-empty.
// Use for optional string flags where empty means "not provided."
func (p Params) SetIfNotEmpty(key, value string) Params {
	if value != "" {
		p[key] = value
	}
	return p
}
```

- [ ] **Step 6: Run tests to verify they pass**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/mcp/ -v
```

Expected: PASS (5 tests).

- [ ] **Step 7: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add internal/mcp/
git commit -m "feat: add MCP types, error sentinels, and params builder"
```

---

## Task 5: MCP Client — Initialize and Session Management

**Files:**
- Create: `internal/mcp/client.go`, `internal/mcp/testhelper_test.go`, `internal/mcp/client_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/mcp/testhelper_test.go`:

```go
package mcp_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/poconnor/gw/internal/jsonrpc"
)

func mustMarshal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("mustMarshal: %v", err)
	}
	return data
}

// newMCPTestServer creates a test HTTP server that speaks SSE-wrapped MCP.
// handler receives the JSON-RPC method and raw params, returns the result to wrap.
func newMCPTestServer(t *testing.T, handler func(method string, params json.RawMessage) (any, *jsonrpc.Error)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req jsonrpc.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		result, rpcErr := handler(req.Method, mustMarshal(t, req.Params))

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Mcp-Session-Id", "test-session-abc")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no flusher", http.StatusInternalServerError)
			return
		}

		var resp jsonrpc.Response
		resp.JSONRPC = "2.0"
		resp.ID = req.ID
		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resp.Result = mustMarshal(t, result)
		}

		data, _ := json.Marshal(resp)
		fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
		flusher.Flush()
	}))
}
```

Create `internal/mcp/client_test.go`:

```go
package mcp_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/poconnor/gw/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitializeAndCallTool(t *testing.T) {
	var initCalled bool
	srv := newMCPTestServer(t, func(method string, params json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			initCalled = true
			return map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":   map[string]any{},
				"serverInfo":     map[string]any{"name": "test"},
			}, nil
		case "tools/call":
			return map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": "Created doc abc123"},
				},
				"isError": false,
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "unknown method"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")
	result, err := client.CallTool(context.Background(), "create_doc", map[string]any{"title": "Test"})
	require.NoError(t, err)
	assert.True(t, initCalled, "initialize should have been called")
	assert.False(t, result.IsError)
	assert.Contains(t, result.TextContent(), "Created doc abc123")
}

func TestSessionReuse(t *testing.T) {
	initCount := 0
	srv := newMCPTestServer(t, func(method string, params json.RawMessage) (any, *jsonrpc.Error) {
		switch method {
		case "initialize":
			initCount++
			return map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":   map[string]any{},
				"serverInfo":     map[string]any{"name": "test"},
			}, nil
		case "tools/call":
			return map[string]any{
				"content": []map[string]any{{"type": "text", "text": "ok"}},
				"isError": false,
			}, nil
		default:
			return nil, &jsonrpc.Error{Code: -32601, Message: "unknown"}
		}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")
	_, err := client.CallTool(context.Background(), "tool1", nil)
	require.NoError(t, err)
	_, err = client.CallTool(context.Background(), "tool2", nil)
	require.NoError(t, err)
	assert.Equal(t, 1, initCount, "initialize should only be called once")
}

func TestConnectionError(t *testing.T) {
	client := mcp.NewClient("http://localhost:1", "test@example.com")
	_, err := client.CallTool(context.Background(), "anything", nil)
	require.Error(t, err)
	assert.ErrorIs(t, err, mcp.ErrConnection)
}

func TestToolCallError(t *testing.T) {
	srv := newMCPTestServer(t, func(method string, params json.RawMessage) (any, *jsonrpc.Error) {
		if method == "initialize" {
			return map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":   map[string]any{},
				"serverInfo":     map[string]any{"name": "test"},
			}, nil
		}
		return nil, &jsonrpc.Error{Code: -32603, Message: "Internal error"}
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")
	_, err := client.CallTool(context.Background(), "bad_tool", nil)
	require.Error(t, err)
	assert.ErrorIs(t, err, mcp.ErrToolCall)
}

func TestToolIsError(t *testing.T) {
	srv := newMCPTestServer(t, func(method string, params json.RawMessage) (any, *jsonrpc.Error) {
		if method == "initialize" {
			return map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":   map[string]any{},
				"serverInfo":     map[string]any{"name": "test"},
			}, nil
		}
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": "Document not found"}},
			"isError": true,
		}, nil
	})
	defer srv.Close()

	client := mcp.NewClient(srv.URL, "test@example.com")
	_, err := client.CallTool(context.Background(), "get_doc", map[string]any{"id": "missing"})
	require.Error(t, err)
	assert.ErrorIs(t, err, mcp.ErrToolCall)
	assert.Contains(t, err.Error(), "Document not found")
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/mcp/ -v -run "TestInitialize|TestSession|TestConnection|TestToolCall|TestToolIsError"
```

Expected: FAIL — `mcp.NewClient`, `mcp.Client.CallTool` do not exist yet.

- [ ] **Step 3: Write `internal/mcp/client.go`**

```go
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/poconnor/gw/internal/sse"
)

// Client talks to a workspace-mcp server over MCP streamable-http.
type Client struct {
	httpClient    *http.Client
	baseURL       string
	userEmail     string
	maxSSEBuf     int

	mu        sync.Mutex
	sessionID string
}

// Option configures a Client.
type Option func(*Client)

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithHTTPClient replaces the default HTTP client (for testing).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithMaxSSEBuffer sets the maximum SSE scanner buffer size.
func WithMaxSSEBuffer(size int) Option {
	return func(c *Client) {
		c.maxSSEBuf = size
	}
}

// NewClient creates a new MCP client.
func NewClient(baseURL, userEmail string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
		userEmail:  userEmail,
		maxSSEBuf:  sse.DefaultMaxBuf,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Email returns the configured user email.
func (c *Client) Email() string {
	return c.userEmail
}

// ensureSession lazily initializes a session or returns the cached one.
func (c *Client) ensureSession(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sessionID != "" {
		return c.sessionID, nil
	}
	sid, err := c.initialize(ctx)
	if err != nil {
		return "", err
	}
	c.sessionID = sid
	return sid, nil
}

// clearSession invalidates the cached session.
func (c *Client) clearSession() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessionID = ""
}

// initialize performs the MCP initialize handshake.
func (c *Client) initialize(ctx context.Context) (string, error) {
	params := map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    "gw",
			"version": "0.1.0",
		},
	}

	resp, err := c.doRequest(ctx, "initialize", params, "")
	if err != nil {
		return "", err
	}

	return resp.sessionID, nil
}

type mcpResponse struct {
	rpcResponse jsonrpc.Response
	sessionID   string
}

// doRequest sends a JSON-RPC request and parses the SSE response.
func (c *Client) doRequest(ctx context.Context, method string, params any, sessionID string) (*mcpResponse, error) {
	reqBody := jsonrpc.Request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrConnection, c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d from %s", ErrConnection, resp.StatusCode, c.baseURL)
	}

	events, err := sse.ParseWithBuffer(resp.Body, sse.DefaultInitialBuf, c.maxSSEBuf)
	if err != nil {
		return nil, fmt.Errorf("parse SSE: %w", err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("%w: no SSE events in response", ErrConnection)
	}

	// Find the first event with data
	var rpcResp jsonrpc.Response
	var parsed bool
	for _, ev := range events {
		if ev.Data != "" {
			if err := json.Unmarshal([]byte(ev.Data), &rpcResp); err != nil {
				return nil, fmt.Errorf("unmarshal JSON-RPC response: %w", err)
			}
			parsed = true
			break
		}
	}

	if !parsed {
		return nil, fmt.Errorf("%w: no data in SSE events", ErrConnection)
	}

	sid := resp.Header.Get("Mcp-Session-Id")

	return &mcpResponse{rpcResponse: rpcResp, sessionID: sid}, nil
}
```

- [ ] **Step 4: Write `internal/mcp/call.go`**

```go
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// CallTool calls an MCP tool. Handles session lifecycle internally.
// On session-invalid error, clears session and retries once.
func (c *Client) CallTool(ctx context.Context, tool string, args map[string]any) (*ToolResult, error) {
	result, err := c.callToolOnce(ctx, tool, args)
	if err != nil && isSessionError(err) {
		c.clearSession()
		return c.callToolOnce(ctx, tool, args)
	}
	return result, err
}

func (c *Client) callToolOnce(ctx context.Context, tool string, args map[string]any) (*ToolResult, error) {
	sid, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}

	params := map[string]any{
		"name":      tool,
		"arguments": args,
	}

	resp, err := c.doRequest(ctx, "tools/call", params, sid)
	if err != nil {
		return nil, err
	}

	if resp.rpcResponse.Error != nil {
		return nil, fmt.Errorf("%w: [%d] %s",
			ErrToolCall, resp.rpcResponse.Error.Code, resp.rpcResponse.Error.Message)
	}

	var result ToolResult
	if err := json.Unmarshal(resp.rpcResponse.Result, &result); err != nil {
		return nil, fmt.Errorf("unmarshal tool result: %w", err)
	}

	if result.IsError {
		return &result, fmt.Errorf("%w: %s", ErrToolCall, result.TextContent())
	}

	return &result, nil
}

// ListTools returns all tools available on the MCP server.
func (c *Client) ListTools(ctx context.Context) ([]Tool, error) {
	sid, err := c.ensureSession(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(ctx, "tools/list", map[string]any{}, sid)
	if err != nil {
		return nil, err
	}

	if resp.rpcResponse.Error != nil {
		return nil, fmt.Errorf("%w: [%d] %s",
			ErrToolCall, resp.rpcResponse.Error.Code, resp.rpcResponse.Error.Message)
	}

	var listResult struct {
		Tools []Tool `json:"tools"`
	}
	if err := json.Unmarshal(resp.rpcResponse.Result, &listResult); err != nil {
		return nil, fmt.Errorf("unmarshal tools list: %w", err)
	}

	return listResult.Tools, nil
}

func isSessionError(err error) bool {
	// Session errors typically come as HTTP 400 or specific JSON-RPC codes
	// For now, we retry on any connection error that isn't a refused connection
	return false // Conservative: don't retry by default. Add patterns as discovered.
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd ~/ObsidianNotes/code/gw && go test ./internal/mcp/ -v
```

Expected: PASS (all client and params tests).

- [ ] **Step 6: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add internal/mcp/
git commit -m "feat: add MCP client with session management, CallTool, and ListTools"
```

---

## Task 6: Version and Doctor Commands

**Files:**
- Create: `cmd/gw/version.go`, `cmd/gw/doctor.go`, `cmd/gw/tools_cmd.go`

- [ ] **Step 1: Create `cmd/gw/version.go`**

```go
package main

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print gw version",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		v := version
		if v == "dev" {
			if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
				v = info.Main.Version
			}
		}
		fmt.Fprintln(cmd.OutOrStdout(), "gw", v)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
```

- [ ] **Step 2: Create `cmd/gw/doctor.go`**

```go
package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check MCP server health and configuration",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		out := cmd.OutOrStdout()
		errOut := cmd.ErrOrStderr()

		fmt.Fprintf(out, "MCP URL:  %s\n", viper.GetString("mcp_url"))
		fmt.Fprintf(out, "Email:    %s\n", viper.GetString("email"))

		// Check: server reachable + session handshake
		tools, err := mcpClient.ListTools(ctx)
		if err != nil {
			fmt.Fprintf(errOut, "Server:   FAIL (%s)\n", err)
			return err
		}
		fmt.Fprintf(out, "Server:   OK (%d tools available)\n", len(tools))

		// Check: tool drift
		knownTools := knownToolNames()
		var unknown []string
		serverTools := make(map[string]bool)
		for _, t := range tools {
			serverTools[t.Name] = true
		}
		for _, name := range knownTools {
			if !serverTools[name] {
				unknown = append(unknown, name)
			}
		}
		if len(unknown) > 0 {
			fmt.Fprintf(out, "Drift:    WARN — %d tools in gw not found on server: %v\n", len(unknown), unknown)
		} else {
			fmt.Fprintf(out, "Drift:    OK\n")
		}

		return nil
	},
}

func knownToolNames() []string {
	return []string{
		"create_doc", "import_to_google_doc", "get_doc_as_markdown",
		"export_doc_to_pdf", "get_doc_content", "modify_doc_text",
		"search_docs", "list_docs_in_folder", "list_document_comments",
		"create_drive_file", "list_drive_items", "search_drive_files",
		"get_drive_file_content", "get_drive_file_download_url",
		"get_drive_shareable_link", "manage_drive_access",
		"create_drive_folder", "copy_drive_file", "update_drive_file",
	}
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
```

- [ ] **Step 3: Create `cmd/gw/tools_cmd.go`**

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var toolsCmd = &cobra.Command{
	Use:   "tools",
	Short: "List all tools available on the MCP server",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		out := cmd.OutOrStdout()

		tools, err := mcpClient.ListTools(ctx)
		if err != nil {
			return err
		}

		outputFmt := viper.GetString("output")
		if outputFmt == "" {
			outputFmt, _ = cmd.Flags().GetString("output")
		}

		if outputFmt == "json" {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(tools)
		}

		for _, t := range tools {
			fmt.Fprintf(out, "%-40s %s\n", t.Name, t.Description)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(toolsCmd)
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

Expected: compiles successfully.

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/version.go cmd/gw/doctor.go cmd/gw/tools_cmd.go
git commit -m "feat: add version, doctor, and tools commands"
```

---

## Task 7: Doc Parent Command and `doc create`

**Files:**
- Create: `cmd/gw/doc.go`, `cmd/gw/doc_create.go`

- [ ] **Step 1: Create `cmd/gw/doc.go`**

```go
package main

import "github.com/spf13/cobra"

var docCmd = &cobra.Command{
	Use:   "doc",
	Short: "Google Docs operations",
}

func init() {
	rootCmd.AddCommand(docCmd)
}
```

- [ ] **Step 2: Create `cmd/gw/doc_create.go`**

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docCreateCmd = &cobra.Command{
	Use:   "create <title>",
	Short: "Create a new Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		content, _ := cmd.Flags().GetString("content")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			Set("title", title).
			SetIfNotEmpty("content", content)

		if dryRun {
			return printDryRun(cmd, "create_doc", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_doc", params)
		if err != nil {
			return err
		}

		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docCreateCmd.Flags().String("content", "", "Initial document content")
	docCmd.AddCommand(docCreateCmd)
}

// printDryRun prints the JSON-RPC payload without sending.
func printDryRun(cmd *cobra.Command, tool string, params mcp.Params) error {
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      tool,
			"arguments": params,
		},
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

// printResult formats and prints a tool result.
func printResult(cmd *cobra.Command, result *mcp.ToolResult, outputFmt string) error {
	if outputFmt == "json" {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(result)
	}
	fmt.Fprintln(cmd.OutOrStdout(), result.TextContent())
	return nil
}
```

- [ ] **Step 3: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

- [ ] **Step 4: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/doc.go cmd/gw/doc_create.go
git commit -m "feat: add doc parent command and doc create"
```

---

## Task 8: `doc import`, `doc export`, `doc read`

**Files:**
- Create: `cmd/gw/doc_import.go`, `cmd/gw/doc_export.go`, `cmd/gw/doc_read.go`

- [ ] **Step 1: Create `cmd/gw/doc_import.go`**

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

const largeFileThreshold = 5 * 1024 * 1024 // 5MB

var docImportCmd = &cobra.Command{
	Use:   "import <local-file>",
	Short: "Import a local file as a native Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		folderID, _ := cmd.Flags().GetString("folder")
		format, _ := cmd.Flags().GetString("format")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}

		fileName := filepath.Base(filePath)
		if format == "" {
			ext := strings.ToLower(filepath.Ext(filePath))
			switch ext {
			case ".md", ".markdown":
				format = "md"
			case ".html", ".htm":
				format = "html"
			case ".docx":
				format = "docx"
			case ".txt":
				format = "txt"
			}
		}

		if len(data) > largeFileThreshold {
			return docImportLargeFile(cmd, fileName, data, folderID, format, dryRun, outputFmt)
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_name", fileName).
			Set("content", string(data)).
			SetIfNotEmpty("folder_id", folderID).
			SetIfNotEmpty("source_format", format)

		if dryRun {
			return printDryRun(cmd, "import_to_google_doc", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "import_to_google_doc", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func docImportLargeFile(cmd *cobra.Command, fileName string, data []byte, folderID, format string, dryRun bool, outputFmt string) error {
	if dryRun {
		fmt.Fprintln(cmd.ErrOrStderr(), "[dry-run] File exceeds 5MB — would upload to Drive first, then convert")
		return nil
	}

	// Step 1: Upload to Drive
	uploadParams := mcp.NewParams(mcpClient.Email()).
		Set("file_name", fileName).
		Set("content", string(data)).
		SetIfNotEmpty("folder_id", folderID)

	_, err := mcpClient.CallTool(cmd.Context(), "create_drive_file", uploadParams)
	if err != nil {
		return fmt.Errorf("upload large file: %w", err)
	}

	// Step 2: Import to Google Doc (re-send content — the MCP server handles conversion)
	importParams := mcp.NewParams(mcpClient.Email()).
		Set("file_name", fileName).
		Set("content", string(data)).
		SetIfNotEmpty("folder_id", folderID).
		SetIfNotEmpty("source_format", format)

	result, err := mcpClient.CallTool(cmd.Context(), "import_to_google_doc", importParams)
	if err != nil {
		return fmt.Errorf("convert to Google Doc: %w", err)
	}
	return printResult(cmd, result, outputFmt)
}

func init() {
	docImportCmd.Flags().String("folder", "", "Target folder ID")
	docImportCmd.Flags().String("format", "", "Source format: md, html, docx, txt (auto-detected from extension)")
	docCmd.AddCommand(docImportCmd)
}
```

- [ ] **Step 2: Create `cmd/gw/doc_export.go`**

```go
package main

import (
	"fmt"
	"os"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docExportCmd = &cobra.Command{
	Use:   "export <doc-id>",
	Short: "Export a Google Doc to a local file or stdout",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		format, _ := cmd.Flags().GetString("format")
		outFile, _ := cmd.Flags().GetString("o")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		if format == "" {
			format = "md"
		}

		var tool string
		switch format {
		case "md", "markdown":
			tool = "get_doc_as_markdown"
		case "pdf":
			tool = "export_doc_to_pdf"
		default:
			return fmt.Errorf("%w: unsupported format %q (use md or pdf)", mcp.ErrUsage, format)
		}

		params := mcp.NewParams(mcpClient.Email()).Set("document_id", docID)

		if dryRun {
			return printDryRun(cmd, tool, params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), tool, params)
		if err != nil {
			return err
		}

		if outFile != "" {
			content := result.TextContent()
			if err := os.WriteFile(outFile, []byte(content), 0644); err != nil {
				return fmt.Errorf("write file: %w", err)
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Exported to %s\n", outFile)
			return nil
		}

		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docExportCmd.Flags().String("format", "md", "Export format: md, pdf")
	docExportCmd.Flags().StringP("o", "f", "", "Output file path (stdout if not set)")
	docCmd.AddCommand(docExportCmd)
}
```

- [ ] **Step 3: Create `cmd/gw/doc_read.go`**

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docReadCmd = &cobra.Command{
	Use:   "read <doc-id>",
	Short: "Read raw content of a Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("document_id", docID)

		if dryRun {
			return printDryRun(cmd, "get_doc_content", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_doc_content", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docCmd.AddCommand(docReadCmd)
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/doc_import.go cmd/gw/doc_export.go cmd/gw/doc_read.go
git commit -m "feat: add doc import, export, and read commands"
```

---

## Task 9: `doc append`, `doc update` (stdin support)

**Files:**
- Create: `cmd/gw/doc_append.go`, `cmd/gw/doc_update.go`

- [ ] **Step 1: Create `cmd/gw/doc_append.go`**

```go
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var docAppendCmd = &cobra.Command{
	Use:   "append <doc-id> [file | -]",
	Short: "Append text to the end of a Google Doc",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		content, err := readContent(args[1:])
		if err != nil {
			return err
		}

		if len(content) == 0 {
			return fmt.Errorf("%w: empty input", mcp.ErrToolCall)
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID).
			Set("text", string(content)).
			Set("start_index", 0).
			Set("end_of_segment", true)

		if dryRun {
			return printDryRun(cmd, "modify_doc_text", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "modify_doc_text", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

// readContent reads content from a file arg, explicit stdin ("-"), or implicit stdin.
func readContent(fileArgs []string) ([]byte, error) {
	if len(fileArgs) > 0 {
		if fileArgs[0] == "-" {
			return io.ReadAll(os.Stdin)
		}
		return os.ReadFile(fileArgs[0])
	}

	// No file arg — check if stdin is piped
	if term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("%w: provide a file path or pipe content via stdin", mcp.ErrUsage)
	}
	return io.ReadAll(os.Stdin)
}

func init() {
	docCmd.AddCommand(docAppendCmd)
}
```

- [ ] **Step 2: Add `golang.org/x/term` dependency**

```bash
cd ~/ObsidianNotes/code/gw && go get golang.org/x/term@latest
```

- [ ] **Step 3: Create `cmd/gw/doc_update.go`**

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docUpdateCmd = &cobra.Command{
	Use:   "update <doc-id> [file | -]",
	Short: "Replace entire content of a Google Doc",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		content, err := readContent(args[1:])
		if err != nil {
			return err
		}

		if len(content) == 0 {
			return fmt.Errorf("%w: empty input", mcp.ErrToolCall)
		}

		if dryRun {
			fmt.Fprintln(cmd.ErrOrStderr(), "[dry-run] Would: 1) get doc length, 2) replace all content")
			return nil
		}

		// Step 1: Get current doc to determine content length
		getParams := mcp.NewParams(mcpClient.Email()).Set("document_id", docID)
		getResult, err := mcpClient.CallTool(cmd.Context(), "get_doc_content", getParams)
		if err != nil {
			return fmt.Errorf("get doc content: %w", err)
		}

		// Parse the doc body to find the end index
		endIndex, err := extractDocLength(getResult)
		if err != nil {
			return err
		}

		// Step 2: Replace content
		replaceParams := mcp.NewParams(mcpClient.Email()).
			Set("document_id", docID).
			Set("start_index", 1).
			Set("end_index", endIndex).
			Set("text", string(content))

		result, err := mcpClient.CallTool(cmd.Context(), "modify_doc_text", replaceParams)
		if err != nil {
			return fmt.Errorf("replace content: %w", err)
		}
		return printResult(cmd, result, outputFmt)
	},
}

// extractDocLength tries to find the document length from a get_doc_content result.
// The response text typically contains "total length: N" or similar.
// If we can't parse it, we default to end_of_segment approach.
func extractDocLength(result *mcp.ToolResult) (int, error) {
	text := result.TextContent()

	// Try to parse structured content if available
	if result.StructuredContent != nil {
		var sc map[string]any
		if err := json.Unmarshal(result.StructuredContent, &sc); err == nil {
			if body, ok := sc["body"].(map[string]any); ok {
				if content, ok := body["content"].([]any); ok {
					// The last element's endIndex gives us the doc length
					if len(content) > 0 {
						last := content[len(content)-1]
						if m, ok := last.(map[string]any); ok {
							if ei, ok := m["endIndex"].(float64); ok {
								return int(ei) - 1, nil
							}
						}
					}
				}
			}
		}
	}

	// If we can't determine length, we'll need to use a different approach
	_ = text
	return 0, fmt.Errorf("could not determine document length — use 'doc append' instead")
}

func init() {
	docCmd.AddCommand(docUpdateCmd)
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/doc_append.go cmd/gw/doc_update.go go.mod go.sum
git commit -m "feat: add doc append and update with stdin support"
```

---

## Task 10: `doc search`, `doc list`, `doc comments`

**Files:**
- Create: `cmd/gw/doc_search.go`, `cmd/gw/doc_list.go`, `cmd/gw/doc_comments.go`

- [ ] **Step 1: Create `cmd/gw/doc_search.go`**

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search Google Docs by name",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("query", query)

		if dryRun {
			return printDryRun(cmd, "search_docs", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "search_docs", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docCmd.AddCommand(docSearchCmd)
}
```

- [ ] **Step 2: Create `cmd/gw/doc_list.go`**

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Google Docs in a folder",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		folderID, _ := cmd.Flags().GetString("folder")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			SetIfNotEmpty("folder_id", folderID)

		if dryRun {
			return printDryRun(cmd, "list_docs_in_folder", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_docs_in_folder", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docListCmd.Flags().String("folder", "", "Folder ID to list")
	docCmd.AddCommand(docListCmd)
}
```

- [ ] **Step 3: Create `cmd/gw/doc_comments.go`**

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var docCommentsCmd = &cobra.Command{
	Use:   "comments <doc-id>",
	Short: "List comments on a Google Doc",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		docID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("document_id", docID)

		if dryRun {
			return printDryRun(cmd, "list_document_comments", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_document_comments", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	docCmd.AddCommand(docCommentsCmd)
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/doc_search.go cmd/gw/doc_list.go cmd/gw/doc_comments.go
git commit -m "feat: add doc search, list, and comments commands"
```

---

## Task 11: Drive Parent Command and All Drive Commands

**Files:**
- Create: `cmd/gw/drive.go`, `cmd/gw/drive_upload.go`, `cmd/gw/drive_ls.go`, `cmd/gw/drive_search.go`, `cmd/gw/drive_read.go`, `cmd/gw/drive_url.go`, `cmd/gw/drive_share.go`, `cmd/gw/drive_mkdir.go`, `cmd/gw/drive_cp.go`, `cmd/gw/drive_mv.go`, `cmd/gw/drive_rm.go`

- [ ] **Step 1: Create `cmd/gw/drive.go`**

```go
package main

import "github.com/spf13/cobra"

var driveCmd = &cobra.Command{
	Use:   "drive",
	Short: "Google Drive operations",
}

func init() {
	rootCmd.AddCommand(driveCmd)
}
```

- [ ] **Step 2: Create `cmd/gw/drive_upload.go`**

```go
package main

import (
	"fmt"
	"mime"
	"os"
	"path/filepath"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveUploadCmd = &cobra.Command{
	Use:   "upload <local-file>",
	Short: "Upload a file to Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		folderID, _ := cmd.Flags().GetString("folder")
		mimeType, _ := cmd.Flags().GetString("mime-type")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}

		if mimeType == "" {
			mimeType = mime.TypeByExtension(filepath.Ext(filePath))
			if mimeType == "" {
				mimeType = "application/octet-stream"
			}
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_name", filepath.Base(filePath)).
			Set("content", string(data)).
			Set("mime_type", mimeType).
			SetIfNotEmpty("folder_id", folderID)

		if dryRun {
			return printDryRun(cmd, "create_drive_file", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_drive_file", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveUploadCmd.Flags().String("folder", "", "Target folder ID")
	driveUploadCmd.Flags().String("mime-type", "", "MIME type (auto-detected from extension)")
	driveCmd.AddCommand(driveUploadCmd)
}
```

- [ ] **Step 3: Create remaining drive commands**

Create `cmd/gw/drive_ls.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveLsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List files in Google Drive",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		folderID, _ := cmd.Flags().GetString("folder")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			SetIfNotEmpty("folder_id", folderID)

		if dryRun {
			return printDryRun(cmd, "list_drive_items", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "list_drive_items", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveLsCmd.Flags().String("folder", "", "Folder ID to list")
	driveCmd.AddCommand(driveLsCmd)
}
```

Create `cmd/gw/drive_search.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("query", query)

		if dryRun {
			return printDryRun(cmd, "search_drive_files", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "search_drive_files", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveCmd.AddCommand(driveSearchCmd)
}
```

Create `cmd/gw/drive_read.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveReadCmd = &cobra.Command{
	Use:   "read <file-id>",
	Short: "Read content of a Drive file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("file_id", fileID)

		if dryRun {
			return printDryRun(cmd, "get_drive_file_content", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_drive_file_content", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveCmd.AddCommand(driveReadCmd)
}
```

Create `cmd/gw/drive_url.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveURLCmd = &cobra.Command{
	Use:   "url <file-id>",
	Short: "Get download URL for a Drive file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).Set("file_id", fileID)

		if dryRun {
			return printDryRun(cmd, "get_drive_file_download_url", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_drive_file_download_url", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveCmd.AddCommand(driveURLCmd)
}
```

Create `cmd/gw/drive_share.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveShareCmd = &cobra.Command{
	Use:   "share <file-id>",
	Short: "Get shareable link or grant access",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		email, _ := cmd.Flags().GetString("email")
		role, _ := cmd.Flags().GetString("role")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		if email != "" {
			params := mcp.NewParams(mcpClient.Email()).
				Set("file_id", fileID).
				Set("email", email).
				SetIfNotEmpty("role", role)

			if dryRun {
				return printDryRun(cmd, "manage_drive_access", params)
			}

			result, err := mcpClient.CallTool(cmd.Context(), "manage_drive_access", params)
			if err != nil {
				return err
			}
			return printResult(cmd, result, outputFmt)
		}

		params := mcp.NewParams(mcpClient.Email()).Set("file_id", fileID)

		if dryRun {
			return printDryRun(cmd, "get_drive_shareable_link", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "get_drive_shareable_link", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveShareCmd.Flags().String("email", "", "Email to share with")
	driveShareCmd.Flags().String("role", "reader", "Access role: reader, writer, commenter")
	driveCmd.AddCommand(driveShareCmd)
}
```

Create `cmd/gw/drive_mkdir.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveMkdirCmd = &cobra.Command{
	Use:   "mkdir <name>",
	Short: "Create a folder in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		parentID, _ := cmd.Flags().GetString("parent")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			Set("folder_name", name).
			SetIfNotEmpty("parent_id", parentID)

		if dryRun {
			return printDryRun(cmd, "create_drive_folder", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "create_drive_folder", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveMkdirCmd.Flags().String("parent", "", "Parent folder ID")
	driveCmd.AddCommand(driveMkdirCmd)
}
```

Create `cmd/gw/drive_cp.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveCpCmd = &cobra.Command{
	Use:   "cp <file-id>",
	Short: "Copy a Drive file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		folderID, _ := cmd.Flags().GetString("folder")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			SetIfNotEmpty("folder_id", folderID)

		if dryRun {
			return printDryRun(cmd, "copy_drive_file", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "copy_drive_file", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveCpCmd.Flags().String("folder", "", "Destination folder ID")
	driveCmd.AddCommand(driveCpCmd)
}
```

Create `cmd/gw/drive_mv.go`:

```go
package main

import (
	"fmt"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveMvCmd = &cobra.Command{
	Use:   "mv <file-id>",
	Short: "Move or rename a Drive file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		name, _ := cmd.Flags().GetString("name")
		folderID, _ := cmd.Flags().GetString("folder")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		if name == "" && folderID == "" {
			return fmt.Errorf("%w: at least one of --name or --folder is required", mcp.ErrUsage)
		}

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			SetIfNotEmpty("name", name).
			SetIfNotEmpty("folder_id", folderID)

		if dryRun {
			return printDryRun(cmd, "update_drive_file", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "update_drive_file", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveMvCmd.Flags().String("name", "", "New file name")
	driveMvCmd.Flags().String("folder", "", "Destination folder ID")
	driveCmd.AddCommand(driveMvCmd)
}
```

Create `cmd/gw/drive_rm.go`:

```go
package main

import (
	"github.com/poconnor/gw/internal/mcp"
	"github.com/spf13/cobra"
)

var driveRmCmd = &cobra.Command{
	Use:   "rm <file-id>",
	Short: "Trash a file in Google Drive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fileID := args[0]
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		outputFmt, _ := cmd.Flags().GetString("output")

		params := mcp.NewParams(mcpClient.Email()).
			Set("file_id", fileID).
			Set("trashed", true)

		if dryRun {
			return printDryRun(cmd, "update_drive_file", params)
		}

		result, err := mcpClient.CallTool(cmd.Context(), "update_drive_file", params)
		if err != nil {
			return err
		}
		return printResult(cmd, result, outputFmt)
	},
}

func init() {
	driveCmd.AddCommand(driveRmCmd)
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd ~/ObsidianNotes/code/gw && go build ./cmd/gw
```

- [ ] **Step 5: Commit**

```bash
cd ~/ObsidianNotes/code/gw
git add cmd/gw/drive*.go
git commit -m "feat: add all drive commands (upload, ls, search, read, url, share, mkdir, cp, mv, rm)"
```

---

## Task 12: Build, Install, and Smoke Test

- [ ] **Step 1: Build the binary**

```bash
cd ~/ObsidianNotes/code/gw && make build
```

Expected: `bin/gw` binary created.

- [ ] **Step 2: Verify help output**

```bash
cd ~/ObsidianNotes/code/gw && ./bin/gw --help
./bin/gw doc --help
./bin/gw drive --help
```

Expected: Shows all subcommands and flags.

- [ ] **Step 3: Verify version**

```bash
cd ~/ObsidianNotes/code/gw && ./bin/gw version
```

Expected: `gw dev` or a git tag.

- [ ] **Step 4: Run all tests**

```bash
cd ~/ObsidianNotes/code/gw && make test
```

Expected: All tests pass.

- [ ] **Step 5: Install**

```bash
cd ~/ObsidianNotes/code/gw && make install
```

Expected: Binary copied to `~/.local/bin/gw`.

- [ ] **Step 6: Smoke test against live MCP server**

```bash
export GW_EMAIL=poconnor@stackoverflow.com
gw doctor
gw tools | head -5
gw doc create "gw-smoke-test-delete-me" --dry-run
```

Expected: `doctor` reports OK, `tools` lists tools, dry-run shows JSON-RPC payload.

- [ ] **Step 7: Live test — create and read a doc**

```bash
gw doc create "gw-smoke-test-delete-me"
# Copy the doc ID from output, then:
# gw doc read <doc-id>
# gw drive rm <doc-id>
```

Expected: Doc created, readable, and trashable.

- [ ] **Step 8: Commit any fixes from smoke testing**

```bash
cd ~/ObsidianNotes/code/gw
git add -A
git commit -m "fix: smoke test adjustments"
```

---

## Task Summary

| Task | Description | Est. Steps |
|------|-------------|------------|
| 1 | Project scaffolding (go.mod, main, root, Makefile, CLAUDE.md) | 8 |
| 2 | JSON-RPC types | 5 |
| 3 | SSE parser | 5 |
| 4 | MCP types, errors, params | 7 |
| 5 | MCP client (initialize, session, CallTool, ListTools) | 6 |
| 6 | Version, doctor, tools commands | 5 |
| 7 | Doc parent + doc create | 4 |
| 8 | Doc import, export, read | 5 |
| 9 | Doc append, update (stdin) | 5 |
| 10 | Doc search, list, comments | 5 |
| 11 | All drive commands (10 commands) | 5 |
| 12 | Build, install, smoke test | 8 |
| **Total** | | **68 steps** |
