package utils

import (
	"encoding/json"
	"net/http"
)

// APIResponse defines a consistent shape for all API responses.
type APIResponse struct {
	Status  string `json:"status"`            // "success" or "error"
	Message string `json:"message,omitempty"` // General message (e.g. "Post created successfully")
	Data    any    `json:"data,omitempty"`    // The actual payload
	Error   string `json:"error,omitempty"`   // Detailed error message if something went wrong
}

// respond maps the data into JSON and sends it over the wire.
func respond(w http.ResponseWriter, statusCode int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(response)
}

// RespondSuccess writes a successful formatted JSON response.
func RespondSuccess(w http.ResponseWriter, statusCode int, message string, data any) {
	respond(w, statusCode, APIResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	})
}

// RespondError writes an error formatted JSON response.
func RespondError(w http.ResponseWriter, statusCode int, message string, err error) {
	errString := ""
	if err != nil {
		errString = err.Error()
	}

	respond(w, statusCode, APIResponse{
		Status:  "error",
		Message: message,
		Error:   errString,
	})
}
