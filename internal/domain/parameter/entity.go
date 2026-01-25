package parameter

import (
	"time"

	"github.com/google/uuid"
)

// Parameter represents a configuration parameter in the system
// It stores key-value pairs where the value can be any JSON object
type Parameter struct {
	ID        string                 `json:"id" bson:"_id"`
	Key       string                 `json:"key" bson:"key"`
	Value     map[string]interface{} `json:"value" bson:"value"`
	CreatedAt time.Time              `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" bson:"updated_at"`
}

// NewParameter creates a new Parameter with generated UUID and timestamps
func NewParameter(key string, value map[string]interface{}) *Parameter {
	now := time.Now()
	return &Parameter{
		ID:        uuid.New().String(),
		Key:       key,
		Value:     value,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Validate validates the parameter entity
func (p *Parameter) Validate() error {
	if p.Key == "" {
		return ErrInvalidKey
	}
	if p.Value == nil {
		return ErrInvalidValue
	}
	return nil
}
