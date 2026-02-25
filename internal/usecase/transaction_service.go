package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type TransactionService interface {
	IngestTransactions(txns []domain.Transaction) error
}
