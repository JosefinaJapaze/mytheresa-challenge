package api

import (
	"encoding/json"
	"net/http"
)

const internalServerErrorMessage = "internal server error"

func OKResponse(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, data)
}

func CreatedResponse(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusCreated, data)
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func InternalServerError(w http.ResponseWriter) {
	ErrorResponse(w, http.StatusInternalServerError, internalServerErrorMessage)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		LogInternalError("write json response", err)
	}
}
