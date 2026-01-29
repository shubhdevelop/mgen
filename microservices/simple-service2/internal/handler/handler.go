package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/shubhdevelop/simple-service2/internal/errors"
	"github.com/shubhdevelop/simple-service2/internal/service"
	"github.com/shubhdevelop/simple-service2/internal/types"
)

// UserServiceHandler handles HTTP requests for UserService
type UserServiceHandler struct {
	service service.UserService
	logger  *zap.Logger
}

// NewUserServiceHandler creates a new UserServiceHandler
func NewUserServiceHandler(service service.UserService, logger *zap.Logger) *UserServiceHandler {
	return &UserServiceHandler{
		service: service,
		logger:  logger,
	}
}




// CreateUser handles POST /users
func (h *UserServiceHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	

	
	// Parse request body
	var req types.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, errors.NewBAD_REQUEST("Invalid request body", err))
		return
	}

	// TODO: Add validation
	

	// Call service
	
	result, err := h.service.CreateUser(ctx, &req)
	

	
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 201, result)
	
}


// GetUser handles GET /users/{id}
func (h *UserServiceHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	
	// Extract path parameters
	
	id := chi.URLParam(r, "id")
	if id == "" {
		respondError(w, errors.NewBAD_REQUEST("Missing path parameter: id", nil))
		return
	}
	
	

	

	// Call service
	
	result, err := h.service.GetUser(ctx, id)
	

	
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, result)
	
}


// UpdateUser handles PATCH /users/{id}
func (h *UserServiceHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	
	// Extract path parameters
	
	id := chi.URLParam(r, "id")
	if id == "" {
		respondError(w, errors.NewBAD_REQUEST("Missing path parameter: id", nil))
		return
	}
	
	

	
	// Parse request body
	var req types.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, errors.NewBAD_REQUEST("Invalid request body", err))
		return
	}

	// TODO: Add validation
	

	// Call service
	
	result, err := h.service.UpdateUser(ctx, id, &req)
	

	
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, result)
	
}


// Health handles GET /health
func (h *UserServiceHandler) Health(w http.ResponseWriter, r *http.Request) {
	

	

	

	// Call service
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
	return
	

	
}



// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func respondError(w http.ResponseWriter, err error) {
	appErr, ok := err.(*errors.AppError)
	if !ok {
		appErr = errors.NewINTERNAL("Internal server error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]interface{}{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	})
}
