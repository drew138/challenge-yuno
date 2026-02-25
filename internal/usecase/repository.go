package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type TransactionRepository interface {
	Save(txn domain.Transaction) error
	FindByID(id string) (domain.Transaction, error)
	FindAll() []domain.Transaction
	ExistsByID(id string) bool
}

type SettlementRepository interface {
	Save(s domain.Settlement) error
	FindByBatchID(batchID string) (domain.Settlement, error)
	FindAll() []domain.Settlement
	ExistsByBatchID(batchID string) bool
}

type ScheduleRepository interface {
	Save(s domain.SettlementSchedule) error
	FindByProcessor(name string) (domain.SettlementSchedule, error)
	FindAll() []domain.SettlementSchedule
}
