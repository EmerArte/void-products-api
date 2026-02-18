package dto

import (
	"github.com/emerarteaga/products-api/internal/domain/parameter"
)

// CreateParameterRequest represents the request to create a parameter
type CreateParameterRequest struct {
	Key   string                 `json:"key" binding:"required,min=1,max=100"`
	Value map[string]interface{} `json:"value" binding:"required"`
}

// UpdateParameterRequest represents the request to update a parameter
type UpdateParameterRequest struct {
	Value map[string]interface{} `json:"value" binding:"required"`
}

// ToUpdateInput converts DTO to service input
func (r *UpdateParameterRequest) ToUpdateInput(key string) parameter.UpdateInput {
	return parameter.UpdateInput{
		Key:   key,
		Value: r.Value,
	}
}

// ParameterResponse represents the response for a parameter
type ParameterResponse struct {
	ID        string                 `json:"id"`
	Key       string                 `json:"key"`
	Value     map[string]interface{} `json:"value"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
}

// ToCreateInput converts DTO to service input
func (r *CreateParameterRequest) ToCreateInput() parameter.CreateInput {
	return parameter.CreateInput{
		Key:   r.Key,
		Value: r.Value,
	}
}

// ToParameterResponse converts a parameter entity to response DTO
func ToParameterResponse(p *parameter.Parameter) ParameterResponse {
	return ParameterResponse{
		ID:        p.ID,
		Key:       p.Key,
		Value:     p.Value,
		CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// ToParameterResponses converts a slice of parameter entities to response DTOs
func ToParameterResponses(parameters []*parameter.Parameter) []ParameterResponse {
	responses := make([]ParameterResponse, len(parameters))
	for i, p := range parameters {
		responses[i] = ToParameterResponse(p)
	}
	return responses
}
