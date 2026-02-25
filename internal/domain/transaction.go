package domain

import "time"

type Transaction struct {
	ID                     string
	ProcessorName          string
	Amount                 float64
	Currency               string
	CaptureTimestamp       time.Time
	ExpectedSettlementDate time.Time
}
