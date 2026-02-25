package storage

import (
	"sync"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type InMemoryTransactionRepo struct {
	mu   sync.RWMutex
	data map[string]domain.Transaction
}

func NewInMemoryTransactionRepo() *InMemoryTransactionRepo {
	return &InMemoryTransactionRepo{
		data: make(map[string]domain.Transaction),
	}
}

func (r *InMemoryTransactionRepo) Save(txn domain.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[txn.ID]; exists {
		return domain.ErrDuplicateTransaction
	}
	r.data[txn.ID] = txn
	return nil
}

func (r *InMemoryTransactionRepo) FindByID(id string) (domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	txn, ok := r.data[id]
	if !ok {
		return domain.Transaction{}, domain.ErrTransactionNotFound
	}
	return txn, nil
}

func (r *InMemoryTransactionRepo) FindAll() []domain.Transaction {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Transaction, 0, len(r.data))
	for _, txn := range r.data {
		result = append(result, txn)
	}
	return result
}

func (r *InMemoryTransactionRepo) ExistsByID(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.data[id]
	return ok
}
