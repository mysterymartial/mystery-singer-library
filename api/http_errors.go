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





