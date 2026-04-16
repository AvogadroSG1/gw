package jsonrpc_test

import (
	"encoding/json"
	"testing"

	"github.com/poconnor/gw/internal/jsonrpc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequest_Marshal(t *testing.T) {
	req := jsonrpc.Request{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]any{
			"name": "gmail_send",
		},
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	var raw map[string]any
	require.NoError(t, json.Unmarshal(data, &raw))

	assert.Equal(t, "2.0", raw["jsonrpc"])
	assert.Equal(t, float64(1), raw["id"])
	assert.Equal(t, "tools/call", raw["method"])
	assert.NotNil(t, raw["params"])
}

func TestResponse_Unmarshal_Success(t *testing.T) {
	body := `{
		"jsonrpc": "2.0",
		"id": 42,
		"result": {"content": [{"type": "text", "text": "hello"}]}
	}`

	var resp jsonrpc.Response
	require.NoError(t, json.Unmarshal([]byte(body), &resp))

	assert.Equal(t, "2.0", resp.JSONRPC)
	assert.Equal(t, 42, resp.ID)
	assert.NotNil(t, resp.Result)
	assert.Nil(t, resp.Error)

	// Verify result can be further unmarshaled.
	var result map[string]any
	require.NoError(t, json.Unmarshal(resp.Result, &result))
	assert.Contains(t, result, "content")
}

func TestResponse_Unmarshal_Error(t *testing.T) {
	body := `{
		"jsonrpc": "2.0",
		"id": 7,
		"error": {
			"code": -32601,
			"message": "Method not found",
			"data": {"detail": "no such tool"}
		}
	}`

	var resp jsonrpc.Response
	require.NoError(t, json.Unmarshal([]byte(body), &resp))

	assert.Equal(t, 7, resp.ID)
	assert.Nil(t, resp.Result)
	require.NotNil(t, resp.Error)
	assert.Equal(t, -32601, resp.Error.Code)
	assert.Equal(t, "Method not found", resp.Error.Message)
	assert.NotNil(t, resp.Error.Data)
}

func TestError_ErrorMethod(t *testing.T) {
	e := &jsonrpc.Error{
		Code:    -32600,
		Message: "Invalid Request",
	}
	assert.Equal(t, "jsonrpc error -32600: Invalid Request", e.Error())
}
