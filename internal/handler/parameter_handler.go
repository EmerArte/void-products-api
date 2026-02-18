package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/emerarteaga/products-api/internal/domain/parameter"
	"github.com/emerarteaga/products-api/internal/dto"
	"github.com/emerarteaga/products-api/internal/infra/logger"
	"github.com/emerarteaga/products-api/internal/response"
	"github.com/gin-gonic/gin"
)

// ParameterHandler handles HTTP requests for parameters
type ParameterHandler struct {
	service *parameter.Service
}

// NewParameterHandler creates a new parameter handler
func NewParameterHandler(service *parameter.Service) *ParameterHandler {
	return &ParameterHandler{service: service}
}

// Create handles POST /api/v1/parameters
func (h *ParameterHandler) Create(c *gin.Context) {
	var req dto.CreateParameterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("invalid request body", "error", err)
		// Format validation errors for user-friendly response
		errorMsg, details := FormatValidationErrors(err)
		if details != nil {
			responseDetails := make([]response.ValidationErrorDetail, len(details))
			for i, d := range details {
				responseDetails[i] = response.ValidationErrorDetail{
					Field:   d.Field,
					Message: d.Message,
				}
			}
			response.ValidationError(c, http.StatusBadRequest, errorMsg, "Validation failed", responseDetails)
			return
		}
		response.Error(c, http.StatusBadRequest, err, "Invalid request body")
		return
	}

	// Convert DTO to service input
	input := req.ToCreateInput()

	p, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, parameter.ErrDuplicateKey) {
			response.Error(c, http.StatusConflict, err, "Parameter with this key already exists")
			return
		}
		logger.Error("failed to create parameter", "error", err)
		response.Error(c, http.StatusInternalServerError, err, "Failed to create parameter")
		return
	}

	logger.Info("parameter created", "parameter_id", p.ID, "key", p.Key)
	response.Success(c, http.StatusCreated, dto.ToParameterResponse(p), "Parameter created successfully")
}

// GetAll handles GET /api/v1/parameters
func (h *ParameterHandler) GetAll(c *gin.Context) {
	// Parse filters from query parameters
	filters := h.parseFilters(c)

	parameters, total, err := h.service.GetAll(c.Request.Context(), filters)
	if err != nil {
		logger.Error("failed to get parameters", "error", err)
		response.Error(c, http.StatusInternalServerError, err, "Failed to get parameters")
		return
	}

	// Convert to response DTOs
	responses := dto.ToParameterResponses(parameters)
	response.Paginated(c, http.StatusOK, responses, total, filters.Limit, filters.Offset)
}

// GetByKey handles GET /api/v1/parameters/:key
func (h *ParameterHandler) GetByKey(c *gin.Context) {
	key := c.Param("key")

	p, err := h.service.GetByKey(c.Request.Context(), key)
	if err != nil {
		if errors.Is(err, parameter.ErrParameterNotFound) {
			response.Error(c, http.StatusNotFound, err, "Parameter not found")
			return
		}
		logger.Error("failed to get parameter", "error", err, "key", key)
		response.Error(c, http.StatusInternalServerError, err, "Failed to get parameter")
		return
	}

	response.Success(c, http.StatusOK, dto.ToParameterResponse(p), "")
}

// Update handles PUT /api/v1/parameters/:key
func (h *ParameterHandler) Update(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		response.Error(c, http.StatusBadRequest, nil, "Parameter key is required")
		return
	}

	var req dto.UpdateParameterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("invalid request body", "error", err)
		errorMsg, details := FormatValidationErrors(err)
		if details != nil {
			responseDetails := make([]response.ValidationErrorDetail, len(details))
			for i, d := range details {
				responseDetails[i] = response.ValidationErrorDetail{
					Field:   d.Field,
					Message: d.Message,
				}
			}
			response.ValidationError(c, http.StatusBadRequest, errorMsg, "Validation failed", responseDetails)
			return
		}
		response.Error(c, http.StatusBadRequest, err, "Invalid request body")
		return
	}

	// Convert DTO to service input
	input := req.ToUpdateInput(key)

	p, err := h.service.Update(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, parameter.ErrParameterNotFound) {
			response.Error(c, http.StatusNotFound, err, "Parameter not found")
			return
		}
		logger.Error("failed to update parameter", "error", err, "key", key)
		response.Error(c, http.StatusInternalServerError, err, "Failed to update parameter")
		return
	}

	logger.Info("parameter updated", "parameter_id", p.ID, "key", p.Key)
	response.Success(c, http.StatusOK, dto.ToParameterResponse(p), "Parameter updated successfully")
}

// parseFilters parses query parameters into ParameterFilters
func (h *ParameterHandler) parseFilters(c *gin.Context) parameter.ParameterFilters {
	filters := parameter.ParameterFilters{}

	// Parse key filter
	if key := c.Query("key"); key != "" {
		filters.Key = &key
	}

	// Parse pagination with defaults
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filters.Limit = limit
	filters.Offset = offset

	return filters
}
