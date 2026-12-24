// Models
package api

import (
	"encoding/json"
	"net/http"
)

type NoteResponse struct {
	Code int
	Note string
}

type Error struct {
	Code    int
	Message string
}

func writeError(w http.ResponseWriter, code int, message string) {
	resp := Error{
		Code:    code,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	json.NewEncoder(w).Encode(resp)
}

var (
	RequestErrorHandler = func(w http.ResponseWriter, err error) {
		writeError(w, http.StatusBadRequest, err.Error())
	}
	InternalErrorHandler = func(w http.ResponseWriter) {
		writeError(w, http.StatusInternalServerError, "An Unexpected Error Occured")
	}
	CustomErrorHandler = func(w http.ResponseWriter, code int, message string) {
		writeError(w, code, message)
	}
	BadRequestHandler = func(w http.ResponseWriter, message string) {
		writeError(w, http.StatusBadRequest, message)
	}
	UnprocessableContentHandler = func(w http.ResponseWriter) {
		writeError(w, 422, "Unprocessable JSON Content")
	}
	UnprocessableIdentityHandler = func(w http.ResponseWriter, message string) {
		writeError(w, 422, message)
	}
	NotFoundHandler = func(w http.ResponseWriter, message string) {
		writeError(w, http.StatusNotFound, message)
	}
	UnAuthorizedHanlder = func(w http.ResponseWriter) {
		writeError(w, http.StatusUnauthorized, "Invalid auth-key.")
	}
)
