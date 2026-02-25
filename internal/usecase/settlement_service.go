package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type SettlementService interface {
	IngestSettlements(settlements []domain.Settlement) error
}
