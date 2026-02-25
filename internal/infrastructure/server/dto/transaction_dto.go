package dto

import (
	"time"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type TransactionRequest struct {
	ID                     string  `json:"id"`
	ProcessorName          string  `json:"processor_name"`
	Amount                 float64 `json:"amount"`
	Currency               string  `json:"currency"`
	CaptureTimestamp       string  `json:"capture_timestamp"`
	ExpectedSettlementDate string  `json:"expected_settlement_date"`
}

func (r TransactionRequest) ToDomain() (domain.Transaction, error) {
	captured, err := time.Parse(time.RFC3339, r.CaptureTimestamp)
	if err != nil {
		return domain.Transaction{}, err
	}
	var expected time.Time
	if r.ExpectedSettlementDate != "" {
		expected, err = time.Parse(time.RFC3339, r.ExpectedSettlementDate)
		if err != nil {
			return domain.Transaction{}, err
		}
	}
	return domain.Transaction{
		ID:                     r.ID,
		ProcessorName:          r.ProcessorName,
		Amount:                 r.Amount,
		Currency:               r.Currency,
		CaptureTimestamp:       captured,
		ExpectedSettlementDate: expected,
	}, nil
}

type IngestTransactionsRequest struct {
	Transactions []TransactionRequest `json:"transactions"`
}

type TransactionResponse struct {
	ID                     string  `json:"id"`
	ProcessorName          string  `json:"processor_name"`
	Amount                 float64 `json:"amount"`
	Currency               string  `json:"currency"`
	CaptureTimestamp       string  `json:"capture_timestamp"`
	ExpectedSettlementDate string  `json:"expected_settlement_date"`
}

func FromTransaction(t domain.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:                     t.ID,
		ProcessorName:          t.ProcessorName,
		Amount:                 t.Amount,
		Currency:               t.Currency,
		CaptureTimestamp:       t.CaptureTimestamp.Format(time.RFC3339),
		ExpectedSettlementDate: t.ExpectedSettlementDate.Format(time.RFC3339),
	}
}
