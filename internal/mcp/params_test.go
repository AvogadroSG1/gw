package mcp_test

import (
	"testing"

	"github.com/poconnor/gw/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewParams_SetsEmail(t *testing.T) {
	p := mcp.NewParams("user@example.com")

	require.Contains(t, p, "user_google_email")
	assert.Equal(t, "user@example.com", p["user_google_email"])
}

func TestParams_Set(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	result := p.Set("subject", "Hello World")

	assert.Equal(t, "Hello World", p["subject"])
	// Maps share backing storage, so mutations via returned value are visible on the original.
	assert.Equal(t, "Hello World", result["subject"], "Set should return the same map for chaining")
}

func TestParams_Set_PreservesZeroInt(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	p.Set("max_results", 0)

	assert.Equal(t, 0, p["max_results"])
}

func TestParams_Set_PreservesFalseBool(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	p.Set("include_drafts", false)

	assert.Equal(t, false, p["include_drafts"])
}

func TestParams_SetIfNotEmpty_SetsNonEmpty(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	p.SetIfNotEmpty("query", "search term")

	assert.Equal(t, "search term", p["query"])
}

func TestParams_SetIfNotEmpty_SkipsEmpty(t *testing.T) {
	p := mcp.NewParams("user@example.com")
	p.SetIfNotEmpty("query", "")

	_, exists := p["query"]
	assert.False(t, exists, "SetIfNotEmpty should not set empty string values")
}

func TestParams_Chaining(t *testing.T) {
	p := mcp.NewParams("user@example.com").
		Set("subject", "Test").
		SetIfNotEmpty("body", "content").
		SetIfNotEmpty("cc", "")

	assert.Equal(t, "user@example.com", p["user_google_email"])
	assert.Equal(t, "Test", p["subject"])
	assert.Equal(t, "content", p["body"])
	_, hasCc := p["cc"]
	assert.False(t, hasCc)
}
