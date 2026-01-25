package parameter

import "errors"

// Domain errors for Parameter entity
var (
	// Validation errors
	ErrInvalidKey   = errors.New("key is required")
	ErrInvalidValue = errors.New("value is required")

	// Repository errors
	ErrParameterNotFound  = errors.New("parameter not found")
	ErrDuplicateKey       = errors.New("parameter with this key already exists")
)
