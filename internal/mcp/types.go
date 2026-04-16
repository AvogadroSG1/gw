// Package mcp provides types, error sentinels, and a client for the Model Context Protocol.
package mcp

import (
	"encoding/json"
	"strings"
)

// ToolResult is the result of a tools/call MCP method.
type ToolResult struct {
	Content           []ContentBlock  `json:"content"`
	IsError           bool            `json:"isError"`
	StructuredContent json.RawMessage `json:"structuredContent,omitempty"`
	Meta              json.RawMessage `json:"_meta,omitempty"`
}

// TextContent concatenates all text-type content blocks, separated by newlines.
func (r *ToolResult) TextContent() string {
	var parts []string
	for _, block := range r.Content {
		if block.Type == "text" {
			parts = append(parts, block.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// ContentBlock is a single content item within a ToolResult.
type ContentBlock struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	MIMEType string `json:"mimeType,omitempty"`
	Data     string `json:"data,omitempty"`
}

// Tool describes an available MCP tool.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}
