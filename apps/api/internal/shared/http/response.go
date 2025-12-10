// Package http provides HTTP response utilities and error handling
package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/go-chi/chi/v5/middleware"
)

// APIResponse represents the standardized API response structure
type APIResponse struct {
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Success bool        `json:"success"`
}

// APIError represents error details in the response
type APIError struct {
	Details map[string]interface{} `json:"details,omitempty"`
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
}

// Meta represents metadata in the response
type Meta struct {
	RequestID string `json:"request_id,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// JSON writes a standardized JSON response with metadata
func JSON(w http.ResponseWriter, r *http.Request, statusCode int, data interface{}) {
	response := APIResponse{
		Success: statusCode >= 200 && statusCode < 300,
		Data:    data,
		Meta: &Meta{
			RequestID: middleware.GetReqID(r.Context()),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", response.Meta.RequestID)
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("failed to encode JSON response: %v\n", err)
	}
}

// Error writes a standardized error JSON response with metadata
func Error(w http.ResponseWriter, r *http.Request, statusCode int, code, message string) {
	response := APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
		Meta: &Meta{
			RequestID: middleware.GetReqID(r.Context()),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", response.Meta.RequestID)
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("failed to encode JSON response: %v\n", err)
	}
}

// Success writes a 200 OK success response
func Success(w http.ResponseWriter, r *http.Request, data interface{}) {
	JSON(w, r, http.StatusOK, data)
}

// OK is an alias for Success - writes a 200 OK success response
func OK(w http.ResponseWriter, r *http.Request, data interface{}) {
	Success(w, r, data)
}

// Created writes a 201 Created response
func Created(w http.ResponseWriter, r *http.Request, data interface{}) {
	JSON(w, r, http.StatusCreated, data)
}

// NoContent writes a 204 No Content response
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// BadRequest writes a 400 Bad Request error
func BadRequest(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusBadRequest, "BAD_REQUEST", message)
}

// Unauthorized writes a 401 Unauthorized error
func Unauthorized(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// Forbidden writes a 403 Forbidden error
func Forbidden(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusForbidden, "FORBIDDEN", message)
}

// NotFound writes a 404 Not Found error
func NotFound(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusNotFound, "NOT_FOUND", message)
}

// Conflict writes a 409 Conflict error
func Conflict(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusConflict, "CONFLICT", message)
}

// UnprocessableEntity writes a 422 Unprocessable Entity error
func UnprocessableEntity(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", message)
}

// TooManyRequests writes a 429 Too Many Requests error
func TooManyRequests(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusTooManyRequests, "TOO_MANY_REQUESTS", message)
}

// InternalServerError writes a 500 Internal Server Error
func InternalServerError(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message)
}

// ServiceUnavailable writes a 503 Service Unavailable error
func ServiceUnavailable(w http.ResponseWriter, r *http.Request, message string) {
	Error(w, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message)
}

// RespondWithError writes an error response from an AppError
// This is the new recommended way to handle errors
func RespondWithError(w http.ResponseWriter, r *http.Request, err error) {
	// Try to convert to AppError
	if appErr, ok := errors.AsAppError(err); ok {
		response := APIResponse{
			Success: false,
			Error: &APIError{
				Code:    string(appErr.Code),
				Message: appErr.Message,
				Details: appErr.Details,
			},
			Meta: &Meta{
				RequestID: middleware.GetReqID(r.Context()),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", response.Meta.RequestID)
		w.WriteHeader(appErr.StatusCode)
		if encodeErr := json.NewEncoder(w).Encode(response); encodeErr != nil {
			fmt.Printf("failed to encode JSON response: %v\n", encodeErr)
		}
		return
	}

	// Fallback to generic internal server error
	InternalServerError(w, r, "An unexpected error occurred")
}
