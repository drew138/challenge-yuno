package usecase

import "github.com/andres-salazar/challenge-yuno/internal/domain"

type DiscrepancyService interface {
	DetectDiscrepancies() domain.DiscrepancyReport
}
