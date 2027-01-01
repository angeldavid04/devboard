// Package handler contains the HTTP handlers and response helpers.
package handler

import (
	"encoding/json"
	"net/http"
)

// HealthHandler handles health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// healthResponse is the payload returned by the health check endpoint.
type healthResponse struct {
	Status  string `json:"status"` // JSON serialization
	Version string `json:"version"`
}

// ServeHTTP verifies that the server is working.
//
// @Summary Health check
// @Description verifies that the server is running and responding to requests
// @Tags  system
// @Produce json
// @Success 200 {object} healthResponse
// @Router /health [get]
func (handle *HealthHandler) ServeHTTP(writer http.ResponseWriter, _ *http.Request) {
	resp := healthResponse{
		Status:  "ok",
		Version: "1.0.0",
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(writer).Encode(resp); err != nil {
		return
	}
}
