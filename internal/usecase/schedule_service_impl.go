package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type scheduleService struct {
	repo ScheduleRepository
}

func NewScheduleService(repo ScheduleRepository) ScheduleService {
	return &scheduleService{repo: repo}
}

func (s *scheduleService) ConfigureSchedule(schedule domain.SettlementSchedule) error {
	switch schedule.ScheduleType {
	case domain.ScheduleTPlusN, domain.ScheduleWeekly, domain.ScheduleBiweekly:
	default:
		return domain.ErrInvalidScheduleType
	}
	return s.repo.Save(schedule)
}

func (s *scheduleService) GetSchedule(processorName string) (domain.SettlementSchedule, error) {
	return s.repo.FindByProcessor(processorName)
}
