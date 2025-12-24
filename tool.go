package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool represents an action the agent can take.
type Tool interface {
	// Name returns the tool's identifier for the LLM.
	Name() string

	// Description returns a short description for UI display.
	Description() string

	// Prompt returns the full instruction text for the LLM.
	Prompt() string

	// Category returns the tool's category (trading, strategy, pairs).
	Category() string

	// Execute runs the tool with the given arguments.
	Execute(ctx context.Context, args interface{}) (string, error)

	// Schema returns the JSON schema for arguments (for Cogito).
	Schema() interface{}
}

// Metadata describes a tool for UI display.
type Metadata struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Category    string      `json:"category"`
	Dangerous   bool        `json:"dangerous"`
	Schema      interface{} `json:"schema"`
}

// ConvertArgs converts cogito's map[string]interface{} args to a typed struct.
// This handles the case where cogito passes args as a map instead of the struct type.
func ConvertArgs(args interface{}, target interface{}) error {
	switch v := args.(type) {
	case map[string]interface{}:
		// Convert map to struct via JSON
		jsonData, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to marshal args: %w", err)
		}
		if err := json.Unmarshal(jsonData, target); err != nil {
			return fmt.Errorf("failed to unmarshal args: %w", err)
		}
		return nil
	default:
		// Args is already the correct type, nothing to do
		return nil
	}
}

// ParseArgs parses tool arguments with type conversion support.
// Handles both direct struct assignment and map conversion.
func ParseArgs[T any](args interface{}) (*T, error) {
	var result T

	switch v := args.(type) {
	case *T:
		return v, nil
	case T:
		return &v, nil
	case map[string]interface{}:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal args: %w", err)
		}
		if err := json.Unmarshal(jsonData, &result); err != nil {
			return nil, fmt.Errorf("failed to unmarshal args: %w", err)
		}
		return &result, nil
	default:
		// Try JSON round-trip for other types
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal args: %w", err)
		}
		if err := json.Unmarshal(jsonData, &result); err != nil {
			return nil, fmt.Errorf("failed to unmarshal args: %w", err)
		}
		return &result, nil
	}
}

// ParseArgsWithDirect parses tool arguments into the target struct.
// This is the legacy function for compatibility.
func ParseArgsWithDirect(args interface{}, target interface{}) error {
	return ConvertArgs(args, target)
}

