package tools

// Registry manages tool discovery and metadata.
type Registry struct {
	tools       map[string]Tool
	toolOrder   []string // Preserve registration order
	context     *Context
	toolFactory func(*Context) []Tool // Factory function to create tools
}

// NewRegistry creates a registry with the given context.
// Use RegisterAll or Register to add tools.
func NewRegistry(ctx *Context) *Registry {
	return &Registry{
		tools:     make(map[string]Tool),
		toolOrder: make([]string, 0),
		context:   ctx,
	}
}

// NewRegistryWithTools creates a registry and registers tools from the factory.
func NewRegistryWithTools(ctx *Context, factory func(*Context) []Tool) *Registry {
	r := NewRegistry(ctx)
	r.toolFactory = factory

	if factory != nil {
		for _, tool := range factory(ctx) {
			r.Register(tool)
		}
	}

	return r
}

// Register adds a tool to the registry.
func (r *Registry) Register(tool Tool) {
	name := tool.Name()
	r.tools[name] = tool
	r.toolOrder = append(r.toolOrder, name)
}

// Get returns a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// GetMetadata returns metadata for all tools in registration order.
func (r *Registry) GetMetadata() []Metadata {
	metadata := make([]Metadata, 0, len(r.tools))
	for _, name := range r.toolOrder {
		tool := r.tools[name]
		metadata = append(metadata, Metadata{
			Name:        tool.Name(),
			Description: tool.Description(),
			Category:    tool.Category(),
			Dangerous:   isDangerous(tool.Name()),
			Schema:      tool.Schema(),
		})
	}
	return metadata
}

// GetEnabled returns enabled tools for direct use with cogito.WithTools.
func (r *Registry) GetEnabled(enabledNames []string) []Tool {
	enabled := make([]Tool, 0, len(enabledNames))
	for _, name := range enabledNames {
		if tool, ok := r.tools[name]; ok {
			enabled = append(enabled, tool)
		}
	}
	return enabled
}

// GetByCategory returns all tools in a category.
func (r *Registry) GetByCategory(category string) []Tool {
	var tools []Tool
	for _, tool := range r.tools {
		if tool.Category() == category {
			tools = append(tools, tool)
		}
	}
	return tools
}

// GetContext returns the tools context for callback wiring.
func (r *Registry) GetContext() *Context {
	return r.context
}

// GetAll returns all registered tools.
func (r *Registry) GetAll() []Tool {
	tools := make([]Tool, 0, len(r.toolOrder))
	for _, name := range r.toolOrder {
		tools = append(tools, r.tools[name])
	}
	return tools
}

// GetNames returns all tool names in registration order.
func (r *Registry) GetNames() []string {
	names := make([]string, len(r.toolOrder))
	copy(names, r.toolOrder)
	return names
}

// Count returns the number of registered tools.
func (r *Registry) Count() int {
	return len(r.tools)
}

// isDangerous returns true for tools that can cause irreversible actions.
func isDangerous(name string) bool {
	dangerous := map[string]bool{
		// Pair management
		"remove_pair": true,

		// Perpetual trading (leveraged, higher risk)
		"long":  true,
		"short": true,
	}
	return dangerous[name]
}

