package server

import (
	"encoding/json"
	"net/http"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/server/dto"
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
)

type SettlementHandler struct {
	svc usecase.SettlementService
}

func NewSettlementHandler(svc usecase.SettlementService) *SettlementHandler {
	return &SettlementHandler{svc: svc}
}

func (h *SettlementHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	var req dto.IngestSettlementsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	settlements := make([]domain.Settlement, 0, len(req.Settlements))
	for _, s := range req.Settlements {
		d, err := s.ToDomain()
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid settlement data: "+err.Error())
			return
		}
		settlements = append(settlements, d)
	}

	if err := h.svc.IngestSettlements(settlements); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]int{"ingested": len(settlements)})
}
