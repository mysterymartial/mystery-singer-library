package api

import (
	"encoding/json"
	"net/http"
)

type apiError struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id,omitempty"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, code, message, requestID string) {
	var resp apiError
	resp.Error.Code = code
	resp.Error.Message = message
	resp.Error.RequestID = requestID
	writeJSON(w, status, resp)
}

// writeError is a convenience function that uses writeAPIError with request ID from context
func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeAPIError(w, status, code, message, getRequestID(r))
}

// writeBadRequest writes a 400 Bad Request error
func writeBadRequest(w http.ResponseWriter, r *http.Request, message string) {
	writeError(w, r, http.StatusBadRequest, "invalid_request", message)
}

// writeInternalError writes a 500 Internal Server Error without exposing details
func writeInternalError(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, http.StatusInternalServerError, "internal_error", "an internal error occurred")
}

// writeMethodNotAllowed writes a 405 Method Not Allowed error
func writeMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
}





