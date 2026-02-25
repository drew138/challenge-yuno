package server

import (
	"net/http"

	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/server/dto"
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
)

type DiscrepancyHandler struct {
	svc usecase.DiscrepancyService
}

func NewDiscrepancyHandler(svc usecase.DiscrepancyService) *DiscrepancyHandler {
	return &DiscrepancyHandler{svc: svc}
}

func (h *DiscrepancyHandler) Detect(w http.ResponseWriter, r *http.Request) {
	report := h.svc.DetectDiscrepancies()
	respondJSON(w, http.StatusOK, dto.FromDiscrepancyReport(report))
}
