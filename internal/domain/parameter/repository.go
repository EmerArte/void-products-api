package parameter

import "context"

// ParameterFilters represents filters for querying parameters
type ParameterFilters struct {
	Key    *string
	Limit  int
	Offset int
}

// Repository defines the contract for parameter data operations
type Repository interface {
	// Create creates a new parameter
	Create(ctx context.Context, parameter *Parameter) error

	// Update updates an existing parameter by key
	Update(ctx context.Context, key string, value map[string]interface{}) (*Parameter, error)

	// FindByKey retrieves a parameter by its key
	FindByKey(ctx context.Context, key string) (*Parameter, error)

	// FindAll retrieves all parameters with optional filters
	FindAll(ctx context.Context, filters ParameterFilters) ([]*Parameter, error)

	// Count returns the total number of parameters matching the filters
	Count(ctx context.Context, filters ParameterFilters) (int64, error)

	// ExistsByKey checks if a parameter with the given key exists
	ExistsByKey(ctx context.Context, key string) (bool, error)
}
