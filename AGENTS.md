# CLAUDE.md - gw CLI

## What

`gw` is a Go CLI that replaces a broken bash wrapper for Google Workspace. It speaks MCP JSON-RPC directly to a Python daemon over HTTP+SSE.

## Architecture

```
cmd/gw/           Entry point + Cobra commands (one file per command)
internal/jsonrpc/  JSON-RPC 2.0 types and serialization
internal/sse/      Server-Sent Events parser
internal/mcp/      MCP client, types, errors, params
```

## Rules

- **Never use os.Stdout directly** - use `cmd.OutOrStdout()` and `cmd.ErrOrStderr()` in command handlers
- **One file per command** - each Cobra command lives in its own file under `cmd/gw/`
- **Use testify** - `assert` for non-fatal, `require` for fatal assertions
- **TDD** - write tests first (red), implement (green), refactor
- **No secrets in code** - configuration via environment variables and flags

## Build and Test

```bash
make build    # Build binary with version ldflags
make test     # Run tests with race detector
make install  # Install to ~/.local/bin/gw
make lint     # Run golangci-lint
```

## Environment Variables

| Variable | Alias | Description |
|----------|-------|-------------|
| `GW_EMAIL` | `USER_GOOGLE_EMAIL` | Google email (required) |
| `GW_MCP_URL` | `WORKSPACE_MCP_URL` | MCP server URL (required) |
| `GW_TIMEOUT` | - | Request timeout (default: 30s) |

## Commit Convention

All commits must include co-authors:
```
Co-Authored-By: Peter O'Connor <poconnor@stackoverflow.com>
Co-Authored-By: Claude <noreply@anthropic.com>
```
