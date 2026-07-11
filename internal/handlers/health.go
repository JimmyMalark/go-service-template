package handlers

import (
	"net/http"

	"github.com/jimmymalark/go-service-template/internal/respond"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, HealthResponse{
		Status: "ok",
	})
}
