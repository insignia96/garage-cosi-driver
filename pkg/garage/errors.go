package garage

import (
	"errors"
	"fmt"
	"net/http"
)

// GarageError represents an error from the Garage API.
type GarageError struct {
	StatusCode int
	Code       string
	Message    string
}

// Error implements the error interface.
func (e *GarageError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("garage error (status %d, code %s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("garage error (status %d): %s", e.StatusCode, e.Message)
}

// NewGarageError creates a new GarageError.
func NewGarageError(statusCode int, code, message string) *GarageError {
	return &GarageError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
	}
}

// IsNotFoundError returns true if the error indicates a resource was not found.
func IsNotFoundError(err error) bool {
	var garageErr *GarageError
	if errors.As(err, &garageErr) {
		return garageErr.StatusCode == http.StatusNotFound
	}
	return false
}

// IsConflictError returns true if the error indicates a conflict (resource already exists).
func IsConflictError(err error) bool {
	var garageErr *GarageError
	if errors.As(err, &garageErr) {
		return garageErr.StatusCode == http.StatusConflict
	}
	return false
}

// IsUnauthorizedError returns true if the error indicates unauthorized access.
func IsUnauthorizedError(err error) bool {
	var garageErr *GarageError
	if errors.As(err, &garageErr) {
		return garageErr.StatusCode == http.StatusUnauthorized
	}
	return false
}

// IsBadRequestError returns true if the error indicates a bad request.
func IsBadRequestError(err error) bool {
	var garageErr *GarageError
	if errors.As(err, &garageErr) {
		return garageErr.StatusCode == http.StatusBadRequest
	}
	return false
}

// Common error variables for convenience.
var (
	ErrBucketNotFound = errors.New("bucket not found")
	ErrKeyNotFound    = errors.New("key not found")
	ErrBucketNotEmpty = errors.New("bucket is not empty")
)
