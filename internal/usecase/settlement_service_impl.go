package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type settlementService struct {
	repo SettlementRepository
}

func NewSettlementService(repo SettlementRepository) SettlementService {
	return &settlementService{repo: repo}
}

func (s *settlementService) IngestSettlements(settlements []domain.Settlement) error {
	for _, settl := range settlements {
		if err := s.repo.Save(settl); err != nil {
			return err
		}
	}
	return nil
}
