package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type ScheduleService interface {
	ConfigureSchedule(schedule domain.SettlementSchedule) error
	GetSchedule(processorName string) (domain.SettlementSchedule, error)
}
