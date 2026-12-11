package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// SuccessPayload represents the uniform JSON structure for successful responses.
type SuccessPayload struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// ErrorPayload represents the uniform JSON structure for error responses.
type ErrorPayload struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Errors  []string `json:"errors,omitempty"`
}

// Success writes a uniform JSON success response.
func Success(w http.ResponseWriter, statusCode int, message string, data any) {
	writeJSON(w, statusCode, SuccessPayload{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error writes a uniform JSON error response with optional detail messages.
func Error(w http.ResponseWriter, statusCode int, message string, errors ...string) {
	writeJSON(w, statusCode, ErrorPayload{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}

// InternalError logs the underlying error server-side and returns a generic 500 response.
func InternalError(w http.ResponseWriter, err error) {
	if err != nil {
		log.Printf("internal error: %v", err)
	}
	Error(w, http.StatusInternalServerError, "internal server error")
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to write json response: %v", err)
	}
}
