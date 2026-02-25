package dto

import (
	"time"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type SettlementRequest struct {
	BatchID        string   `json:"batch_id"`
	ProcessorName  string   `json:"processor_name"`
	TransactionIDs []string `json:"transaction_ids"`
	GrossAmount    float64  `json:"gross_amount"`
	FeesDeducted   float64  `json:"fees_deducted"`
	NetAmount      float64  `json:"net_amount"`
	SettlementDate string   `json:"settlement_date"`
}

func (r SettlementRequest) ToDomain() (domain.Settlement, error) {
	sd, err := time.Parse(time.RFC3339, r.SettlementDate)
	if err != nil {
		return domain.Settlement{}, err
	}
	return domain.Settlement{
		BatchID:        r.BatchID,
		ProcessorName:  r.ProcessorName,
		TransactionIDs: r.TransactionIDs,
		GrossAmount:    r.GrossAmount,
		FeesDeducted:   r.FeesDeducted,
		NetAmount:      r.NetAmount,
		SettlementDate: sd,
	}, nil
}

type IngestSettlementsRequest struct {
	Settlements []SettlementRequest `json:"settlements"`
}

type SettlementResponse struct {
	BatchID        string   `json:"batch_id"`
	ProcessorName  string   `json:"processor_name"`
	TransactionIDs []string `json:"transaction_ids"`
	GrossAmount    float64  `json:"gross_amount"`
	FeesDeducted   float64  `json:"fees_deducted"`
	NetAmount      float64  `json:"net_amount"`
	SettlementDate string   `json:"settlement_date"`
}

func FromSettlement(s domain.Settlement) SettlementResponse {
	return SettlementResponse{
		BatchID:        s.BatchID,
		ProcessorName:  s.ProcessorName,
		TransactionIDs: s.TransactionIDs,
		GrossAmount:    s.GrossAmount,
		FeesDeducted:   s.FeesDeducted,
		NetAmount:      s.NetAmount,
		SettlementDate: s.SettlementDate.Format(time.RFC3339),
	}
}
