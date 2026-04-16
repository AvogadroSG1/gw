package sse_test

import (
	"strings"
	"testing"

	"github.com/poconnor/gw/internal/sse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_SingleFrame(t *testing.T) {
	input := "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1}\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "message", events[0].Type)
	assert.Equal(t, `{"jsonrpc":"2.0","id":1}`, events[0].Data)
}

func TestParse_MultiLineData(t *testing.T) {
	input := "event: message\ndata: line1\ndata: line2\ndata: line3\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "message", events[0].Type)
	assert.Equal(t, "line1\nline2\nline3", events[0].Data)
}

func TestParse_UnknownEventType(t *testing.T) {
	input := "event: custom_type\ndata: hello\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "custom_type", events[0].Type)
	assert.Equal(t, "hello", events[0].Data)
}

func TestParse_EmptyBody(t *testing.T) {
	events, err := sse.Parse(strings.NewReader(""))
	require.NoError(t, err)
	assert.Empty(t, events)
}

func TestParse_LargePayload(t *testing.T) {
	// 500KB payload — within default 1MB initial buffer.
	payload := strings.Repeat("x", 500*1024)
	input := "event: message\ndata: " + payload + "\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Len(t, events[0].Data, 500*1024)
}

func TestParseWithBuffer_VeryLargePayload(t *testing.T) {
	// 2MB payload — needs bigger buffer than default initial.
	payload := strings.Repeat("y", 2*1024*1024)
	input := "event: message\ndata: " + payload + "\n\n"

	// Default Parse should handle it since max buffer is 64MB.
	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Len(t, events[0].Data, 2*1024*1024)
}

func TestParseWithBuffer_CustomSizes(t *testing.T) {
	// Use explicit buffer sizes.
	payload := strings.Repeat("z", 4*1024*1024) // 4MB
	input := "event: message\ndata: " + payload + "\n\n"

	events, err := sse.ParseWithBuffer(strings.NewReader(input), 8*1024*1024, 16*1024*1024)
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Len(t, events[0].Data, 4*1024*1024)
}

func TestParse_NoEventType(t *testing.T) {
	// No event: line means empty type.
	input := "data: just data\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "", events[0].Type)
	assert.Equal(t, "just data", events[0].Data)
}

func TestParse_MultipleEvents(t *testing.T) {
	input := "event: message\ndata: first\n\nevent: endpoint\ndata: /mcp/sse\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 2)
	assert.Equal(t, "message", events[0].Type)
	assert.Equal(t, "first", events[0].Data)
	assert.Equal(t, "endpoint", events[1].Type)
	assert.Equal(t, "/mcp/sse", events[1].Data)
}

func TestParse_CommentLinesIgnored(t *testing.T) {
	input := ": this is a comment\nevent: message\ndata: hello\n\n"

	events, err := sse.Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, "hello", events[0].Data)
}
