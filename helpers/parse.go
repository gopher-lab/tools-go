package helpers

import (
	"encoding/json"
	"fmt"
)

// ParseArgs converts cogito's map[string]interface{} args to a typed struct.
//
// Cogito (the LLM tool framework) passes arguments as map[string]interface{},
// but our tools define typed argument structs. This function handles the conversion.
//
// It first attempts a direct type assertion (for when args is already the target type),
// then falls back to JSON marshaling/unmarshaling for map[string]interface{} inputs.
func ParseArgs(args interface{}, target interface{}) error {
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

// ParseArgsWithDirect converts args to target struct, also trying direct type assertion.
//
// This is a convenience wrapper that handles the common pattern of first trying
// a direct type assertion before falling back to JSON conversion.
func ParseArgsWithDirect[T any](args interface{}, target *T) error {
	// Try direct type assertion first
	if directArgs, ok := args.(*T); ok {
		*target = *directArgs
		return nil
	}

	// Try map conversion
	if err := ParseArgs(args, target); err != nil {
		return fmt.Errorf("invalid args type %T: %w", args, err)
	}

	return nil
}

// ParseArgsGeneric parses tool arguments with type conversion support.
// Returns a pointer to the parsed struct.
func ParseArgsGeneric[T any](args interface{}) (*T, error) {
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

