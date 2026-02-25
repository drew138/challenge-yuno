package main

import (
	"fmt"
	"net/http"

	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/server"
	"github.com/andres-salazar/challenge-yuno/internal/infrastructure/storage"
	"github.com/andres-salazar/challenge-yuno/internal/usecase"
)

func main() {
	txnRepo := storage.NewInMemoryTransactionRepo()
	settlRepo := storage.NewInMemorySettlementRepo()
	schedRepo := storage.NewInMemoryScheduleRepo()

	txnSvc := usecase.NewTransactionService(txnRepo)
	settlSvc := usecase.NewSettlementService(settlRepo)
	discSvc := usecase.NewDiscrepancyService(txnRepo, settlRepo, schedRepo)
	schedSvc := usecase.NewScheduleService(schedRepo)

	router := server.NewRouter(txnSvc, settlSvc, discSvc, schedSvc)

	addr := ":8080"
	fmt.Printf("Starting server on %s\n", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
