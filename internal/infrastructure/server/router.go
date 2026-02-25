package server

import (
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(
	txnSvc usecase.TransactionService,
	settlSvc usecase.SettlementService,
	discSvc usecase.DiscrepancyService,
	schedSvc usecase.ScheduleService,
) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	txnH := NewTransactionHandler(txnSvc)
	settlH := NewSettlementHandler(settlSvc)
	discH := NewDiscrepancyHandler(discSvc)
	schedH := NewScheduleHandler(schedSvc)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/transactions", txnH.Ingest)
		r.Post("/settlements", settlH.Ingest)
		r.Get("/discrepancies", discH.Detect)
		r.Put("/processors/{processorName}/schedule", schedH.Configure)
	})

	return r
}
