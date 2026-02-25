package usecase

import (
	"fmt"
	"math"
	"time"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type discrepancyService struct {
	txnRepo   TransactionRepository
	settlRepo SettlementRepository
	schedRepo ScheduleRepository
}

func NewDiscrepancyService(
	txnRepo TransactionRepository,
	settlRepo SettlementRepository,
	schedRepo ScheduleRepository,
) DiscrepancyService {
	return &discrepancyService{
		txnRepo:   txnRepo,
		settlRepo: settlRepo,
		schedRepo: schedRepo,
	}
}

func (s *discrepancyService) DetectDiscrepancies() domain.DiscrepancyReport {
	transactions := s.txnRepo.FindAll()
	settlements := s.settlRepo.FindAll()
	schedules := s.schedRepo.FindAll()

	txnByID := make(map[string]domain.Transaction, len(transactions))
	for _, txn := range transactions {
		txnByID[txn.ID] = txn
	}

	schedByProcessor := make(map[string]domain.SettlementSchedule, len(schedules))
	for _, sch := range schedules {
		schedByProcessor[sch.ProcessorName] = sch
	}

	// settledTxns maps txnID → list of batchIDs that include it
	settledTxns := make(map[string][]string)
	for _, s := range settlements {
		for _, txnID := range s.TransactionIDs {
			settledTxns[txnID] = append(settledTxns[txnID], s.BatchID)
		}
	}

	now := time.Now()
	var discrepancies []domain.Discrepancy

	// 1. MISSING_SETTLEMENT: transactions with no settlement whose expected date has passed
	for _, txn := range transactions {
		if len(settledTxns[txn.ID]) > 0 {
			continue
		}
		expectedDate := txn.ExpectedSettlementDate
		if expectedDate.IsZero() {
			if sch, ok := schedByProcessor[txn.ProcessorName]; ok {
				expectedDate = sch.ExpectedSettlementDate(txn.CaptureTimestamp, false)
			}
		}
		if !expectedDate.IsZero() && now.After(expectedDate) {
			discrepancies = append(discrepancies, domain.Discrepancy{
				Type:           domain.DiscrepancyMissingSettlement,
				TransactionID:  txn.ID,
				ProcessorName:  txn.ProcessorName,
				ExpectedAmount: txn.Amount,
				ActualAmount:   0,
				Details: fmt.Sprintf(
					"transaction captured at %s expected settlement by %s but none found",
					txn.CaptureTimestamp.Format(time.RFC3339),
					expectedDate.Format(time.RFC3339),
				),
			})
		}
	}

	// 2. DUPLICATE: transactions appearing in more than one settlement batch
	for txnID, batchIDs := range settledTxns {
		if len(batchIDs) <= 1 {
			continue
		}
		txn, ok := txnByID[txnID]
		if !ok {
			continue
		}
		discrepancies = append(discrepancies, domain.Discrepancy{
			Type:           domain.DiscrepancyDuplicate,
			TransactionID:  txnID,
			BatchIDs:       batchIDs,
			ProcessorName:  txn.ProcessorName,
			ExpectedAmount: txn.Amount,
			ActualAmount:   txn.Amount * float64(len(batchIDs)),
			Details: fmt.Sprintf(
				"transaction settled in %d batches: %v",
				len(batchIDs), batchIDs,
			),
		})
	}

	// 3. AMOUNT_MISMATCH: settlement gross amount doesn't match sum of transaction amounts
	const amountThreshold = 0.01
	for _, settl := range settlements {
		var sumAmounts float64
		for _, txnID := range settl.TransactionIDs {
			if txn, ok := txnByID[txnID]; ok {
				sumAmounts += txn.Amount
			}
		}
		diff := math.Abs(settl.GrossAmount - sumAmounts)
		if diff > amountThreshold {
			discrepancies = append(discrepancies, domain.Discrepancy{
				Type:           domain.DiscrepancyAmountMismatch,
				BatchIDs:       []string{settl.BatchID},
				ProcessorName:  settl.ProcessorName,
				ExpectedAmount: sumAmounts,
				ActualAmount:   settl.GrossAmount,
				Details: fmt.Sprintf(
					"batch %s gross %.2f differs from sum of transactions %.2f (diff: %.2f)",
					settl.BatchID, settl.GrossAmount, sumAmounts, diff,
				),
			})
		}
	}

	// 4. ORPHANED_SETTLEMENT: settlement references transaction IDs not found in transaction store
	for _, settl := range settlements {
		for _, txnID := range settl.TransactionIDs {
			if _, ok := txnByID[txnID]; !ok {
				discrepancies = append(discrepancies, domain.Discrepancy{
					Type:          domain.DiscrepancyOrphanedSettlement,
					TransactionID: txnID,
					BatchIDs:      []string{settl.BatchID},
					ProcessorName: settl.ProcessorName,
					Details: fmt.Sprintf(
						"batch %s references transaction %s which does not exist",
						settl.BatchID, txnID,
					),
				})
			}
		}
	}

	summaries := buildSummaries(discrepancies)

	return domain.DiscrepancyReport{
		Discrepancies: discrepancies,
		Summaries:     summaries,
		GeneratedAt:   now,
	}
}

func buildSummaries(discrepancies []domain.Discrepancy) []domain.DiscrepancySummary {
	type key struct {
		Type      domain.DiscrepancyType
		Processor string
	}
	agg := make(map[key]*domain.DiscrepancySummary)

	for _, d := range discrepancies {
		k := key{Type: d.Type, Processor: d.ProcessorName}
		s, ok := agg[k]
		if !ok {
			s = &domain.DiscrepancySummary{
				Type:          d.Type,
				ProcessorName: d.ProcessorName,
			}
			agg[k] = s
		}
		s.Count++
		s.TotalImpact += math.Abs(d.ExpectedAmount - d.ActualAmount)
	}

	result := make([]domain.DiscrepancySummary, 0, len(agg))
	for _, s := range agg {
		result = append(result, *s)
	}
	return result
}
