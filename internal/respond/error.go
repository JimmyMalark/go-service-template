package respond

import "net/http"

type errorResponse struct {
	Error string `json:"error"`
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, errorResponse{
		Error: message,
	})
}
