package parameter

import (
	"context"
	"fmt"
)

// Service handles business logic for parameters
type Service struct {
	repo Repository
}

// NewService creates a new parameter service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateInput represents input for creating a parameter
type CreateInput struct {
	Key   string
	Value map[string]interface{}
}

// Create creates a new parameter
func (s *Service) Create(ctx context.Context, input CreateInput) (*Parameter, error) {
	// Check if key already exists
	exists, err := s.repo.ExistsByKey(ctx, input.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to check key existence: %w", err)
	}
	if exists {
		return nil, ErrDuplicateKey
	}

	// Create new parameter
	p := NewParameter(input.Key, input.Value)

	// Validate business rules
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Save to repository
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("failed to create parameter: %w", err)
	}

	return p, nil
}

// GetByKey retrieves a parameter by its key
func (s *Service) GetByKey(ctx context.Context, key string) (*Parameter, error) {
	if key == "" {
		return nil, ErrInvalidKey
	}

	parameter, err := s.repo.FindByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	return parameter, nil
}

// GetAll retrieves all parameters with optional filters
func (s *Service) GetAll(ctx context.Context, filters ParameterFilters) ([]*Parameter, int64, error) {
	// Set default pagination
	if filters.Limit <= 0 {
		filters.Limit = 50
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	parameters, err := s.repo.FindAll(ctx, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find parameters: %w", err)
	}

	total, err := s.repo.Count(ctx, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count parameters: %w", err)
	}

	return parameters, total, nil
}

// UpdateInput represents input for updating a parameter
type UpdateInput struct {
	Key   string
	Value map[string]interface{}
}

// Update updates an existing parameter
func (s *Service) Update(ctx context.Context, input UpdateInput) (*Parameter, error) {
	if input.Key == "" {
		return nil, ErrInvalidKey
	}

	// Validate value is not empty
	if input.Value == nil || len(input.Value) == 0 {
		return nil, fmt.Errorf("value cannot be empty")
	}

	// Update in repository
	p, err := s.repo.Update(ctx, input.Key, input.Value)
	if err != nil {
		return nil, err
	}

	return p, nil
}
