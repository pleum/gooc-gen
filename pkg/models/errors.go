// Package models defines error types for the generated client.
package models

import (
	"fmt"
	"net/http"
)

// APIError represents an error returned by the API.
type APIError struct {
	StatusCode int
	Status     string
	Body       []byte
	RequestID  string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if len(e.Body) > 0 {
		return fmt.Sprintf("API error %d %s: %s", e.StatusCode, e.Status, string(e.Body))
	}
	return fmt.Sprintf("API error %d %s", e.StatusCode, e.Status)
}

// IsStatusCode returns true if the error is an APIError with the given status code.
func IsStatusCode(err error, code int) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == code
	}
	return false
}

// IsNotFound returns true if the error is a 404 Not Found.
func IsNotFound(err error) bool {
	return IsStatusCode(err, http.StatusNotFound)
}

// IsUnauthorized returns true if the error is a 401 Unauthorized.
func IsUnauthorized(err error) bool {
	return IsStatusCode(err, http.StatusUnauthorized)
}

// IsBadRequest returns true if the error is a 400 Bad Request.
func IsBadRequest(err error) bool {
	return IsStatusCode(err, http.StatusBadRequest)
}

// ValidationError represents a validation error with field-level details.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s (code: %s)", e.Field, e.Message, e.Code)
}
