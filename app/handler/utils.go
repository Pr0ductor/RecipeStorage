package handler

import (
	"egorov-recipe-storage/app/errors"
	"encoding/json"
	stdErrors "errors"
	"log"
	"net/http"
	"strconv"
)

func ParseBody(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func SendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func SendError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func ParseRequestBody(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		SendError(w, http.StatusBadRequest, "Invalid request body")
		return false
	}
	return true
}

func GetIDFromURL(r *http.Request) (int, error) {
	idStr := r.PathValue("id")
	if idStr == "" {
		return 0, stdErrors.New("missing id")
	}
	return strconv.Atoi(idStr)
}

func HandleServiceError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(errors.AppError); ok {
		SendError(w, appErr.StatusCode(), appErr.PublicMessage())

		if appErr.StatusCode() >= 500 {
			log.Printf("SERVER ERROR [%d]: %v", appErr.StatusCode(), err)
		}
		return
	}

	log.Printf("UNHANDLED ERROR: %T - %v", err, err)
	SendError(w, http.StatusInternalServerError, "Internal server error")
}
