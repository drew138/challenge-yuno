package dto

import (
	"time"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type DiscrepancyResponse struct {
	Type           string   `json:"type"`
	TransactionID  string   `json:"transaction_id"`
	BatchIDs       []string `json:"batch_ids,omitempty"`
	ProcessorName  string   `json:"processor_name"`
	ExpectedAmount float64  `json:"expected_amount"`
	ActualAmount   float64  `json:"actual_amount"`
	Details        string   `json:"details"`
}

type DiscrepancySummaryResponse struct {
	Type          string  `json:"type"`
	ProcessorName string  `json:"processor_name"`
	Count         int     `json:"count"`
	TotalImpact   float64 `json:"total_impact"`
}

type DiscrepancyReportResponse struct {
	Discrepancies []DiscrepancyResponse        `json:"discrepancies"`
	Summaries     []DiscrepancySummaryResponse `json:"summaries"`
	GeneratedAt   string                       `json:"generated_at"`
}

func FromDiscrepancyReport(r domain.DiscrepancyReport) DiscrepancyReportResponse {
	discs := make([]DiscrepancyResponse, len(r.Discrepancies))
	for i, d := range r.Discrepancies {
		discs[i] = DiscrepancyResponse{
			Type:           string(d.Type),
			TransactionID:  d.TransactionID,
			BatchIDs:       d.BatchIDs,
			ProcessorName:  d.ProcessorName,
			ExpectedAmount: d.ExpectedAmount,
			ActualAmount:   d.ActualAmount,
			Details:        d.Details,
		}
	}
	sums := make([]DiscrepancySummaryResponse, len(r.Summaries))
	for i, s := range r.Summaries {
		sums[i] = DiscrepancySummaryResponse{
			Type:          string(s.Type),
			ProcessorName: s.ProcessorName,
			Count:         s.Count,
			TotalImpact:   s.TotalImpact,
		}
	}
	return DiscrepancyReportResponse{
		Discrepancies: discs,
		Summaries:     sums,
		GeneratedAt:   r.GeneratedAt.Format(time.RFC3339),
	}
}
