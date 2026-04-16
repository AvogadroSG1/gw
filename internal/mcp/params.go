package mcp

// Params holds the arguments for an MCP tool call.
type Params map[string]any

// NewParams creates a Params instance with the required user_google_email set.
func NewParams(email string) Params {
	return Params{
		"user_google_email": email,
	}
}

// Set adds or overwrites a key-value pair in the params. It always sets
// the value, including zero values like 0, false, or empty string.
//
// Set mutates the receiver; do not branch from a shared instance.
func (p Params) Set(key string, value any) Params {
	p[key] = value
	return p
}

// SetIfNotEmpty adds a key-value pair only if the value is not an empty string.
// Use Set for non-string values or when zero values must be preserved.
func (p Params) SetIfNotEmpty(key, value string) Params {
	if value != "" {
		p[key] = value
	}
	return p
}
