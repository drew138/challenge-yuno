package server

import (
	"encoding/json"
	"net/http"

	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/server/dto"
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
	"github.com/go-chi/chi/v5"
)

type ScheduleHandler struct {
	svc usecase.ScheduleService
}

func NewScheduleHandler(svc usecase.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{svc: svc}
}

func (h *ScheduleHandler) Configure(w http.ResponseWriter, r *http.Request) {
	processorName := chi.URLParam(r, "processorName")
	if processorName == "" {
		respondError(w, http.StatusBadRequest, "processor name is required")
		return
	}

	var req dto.ScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	schedule := req.ToDomain(processorName)
	if err := h.svc.ConfigureSchedule(schedule); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, dto.FromSchedule(schedule))
}
