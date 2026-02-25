package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type transactionService struct {
	repo TransactionRepository
}

func NewTransactionService(repo TransactionRepository) TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) IngestTransactions(txns []domain.Transaction) error {
	for _, txn := range txns {
		if err := s.repo.Save(txn); err != nil {
			return err
		}
	}
	return nil
}
