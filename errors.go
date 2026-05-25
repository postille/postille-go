package postille

import "fmt"

// APIError represents an error response from the Postille API.
type APIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("postille: %s (status %d): %s", e.Type, e.Status, e.Message)
}

// IsNotFound returns true if the error is a 404 Not Found response.
func IsNotFound(err error) bool {
	if e, ok := err.(*APIError); ok {
		return e.Status == 404
	}
	return false
}

// IsRateLimited returns true if the error is a 429 Too Many Requests response.
func IsRateLimited(err error) bool {
	if e, ok := err.(*APIError); ok {
		return e.Status == 429
	}
	return false
}

// IsForbidden returns true if the error is a 403 Forbidden response.
func IsForbidden(err error) bool {
	if e, ok := err.(*APIError); ok {
		return e.Status == 403
	}
	return false
}
