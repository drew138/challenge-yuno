package storage

import (
	"sync"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type InMemorySettlementRepo struct {
	mu   sync.RWMutex
	data map[string]domain.Settlement
}

func NewInMemorySettlementRepo() *InMemorySettlementRepo {
	return &InMemorySettlementRepo{
		data: make(map[string]domain.Settlement),
	}
}

func (r *InMemorySettlementRepo) Save(s domain.Settlement) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[s.BatchID]; exists {
		return domain.ErrDuplicateSettlement
	}
	r.data[s.BatchID] = s
	return nil
}

func (r *InMemorySettlementRepo) FindByBatchID(batchID string) (domain.Settlement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s, ok := r.data[batchID]
	if !ok {
		return domain.Settlement{}, domain.ErrSettlementNotFound
	}
	return s, nil
}

func (r *InMemorySettlementRepo) FindAll() []domain.Settlement {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Settlement, 0, len(r.data))
	for _, s := range r.data {
		result = append(result, s)
	}
	return result
}

func (r *InMemorySettlementRepo) ExistsByBatchID(batchID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.data[batchID]
	return ok
}
