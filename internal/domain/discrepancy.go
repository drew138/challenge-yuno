package domain

import "time"

type DiscrepancyType string

const (
	DiscrepancyMissingSettlement  DiscrepancyType = "MISSING_SETTLEMENT"
	DiscrepancyAmountMismatch     DiscrepancyType = "AMOUNT_MISMATCH"
	DiscrepancyDuplicate          DiscrepancyType = "DUPLICATE"
	DiscrepancyLateFunding        DiscrepancyType = "LATE_FUNDING"
	DiscrepancyOrphanedSettlement DiscrepancyType = "ORPHANED_SETTLEMENT"
)

type Discrepancy struct {
	Type           DiscrepancyType
	TransactionID  string
	BatchIDs       []string
	ProcessorName  string
	ExpectedAmount float64
	ActualAmount   float64
	Details        string
}

type DiscrepancySummary struct {
	Type          DiscrepancyType
	ProcessorName string
	Count         int
	TotalImpact   float64
}

type DiscrepancyReport struct {
	Discrepancies []Discrepancy
	Summaries     []DiscrepancySummary
	GeneratedAt   time.Time
}
