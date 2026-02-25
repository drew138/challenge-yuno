package server

import (
	"encoding/json"
	"net/http"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/server/dto"
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
)

type TransactionHandler struct {
	svc usecase.TransactionService
}

func NewTransactionHandler(svc usecase.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

func (h *TransactionHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	var req dto.IngestTransactionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	txns := make([]domain.Transaction, 0, len(req.Transactions))
	for _, t := range req.Transactions {
		d, err := t.ToDomain()
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid transaction data: "+err.Error())
			return
		}
		txns = append(txns, d)
	}

	if err := h.svc.IngestTransactions(txns); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]int{"ingested": len(txns)})
}
