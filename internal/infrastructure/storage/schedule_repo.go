package storage

import (
	"sync"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type InMemoryScheduleRepo struct {
	mu   sync.RWMutex
	data map[string]domain.SettlementSchedule
}

func NewInMemoryScheduleRepo() *InMemoryScheduleRepo {
	return &InMemoryScheduleRepo{
		data: make(map[string]domain.SettlementSchedule),
	}
}

func (r *InMemoryScheduleRepo) Save(s domain.SettlementSchedule) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[s.ProcessorName] = s
	return nil
}

func (r *InMemoryScheduleRepo) FindByProcessor(name string) (domain.SettlementSchedule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s, ok := r.data[name]
	if !ok {
		return domain.SettlementSchedule{}, domain.ErrScheduleNotFound
	}
	return s, nil
}

func (r *InMemoryScheduleRepo) FindAll() []domain.SettlementSchedule {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.SettlementSchedule, 0, len(r.data))
	for _, s := range r.data {
		result = append(result, s)
	}
	return result
}
