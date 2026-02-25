package domain

import "time"

type Settlement struct {
	BatchID        string
	ProcessorName  string
	TransactionIDs []string
	GrossAmount    float64
	FeesDeducted   float64
	NetAmount      float64
	SettlementDate time.Time
}
