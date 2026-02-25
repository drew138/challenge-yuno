// Command seed generates test data and POSTs it to the reconciliation service.
//
// Usage: go run testdata/seed.go [base-url]
// Default base-url: http://localhost:8080
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"
)

var baseURL = "http://localhost:8080"

func main() {
	if len(os.Args) > 1 {
		baseURL = os.Args[1]
	}

	configureSchedules()
	txns := generateTransactions()
	postTransactions(txns)
	settlements := generateSettlements(txns)
	postSettlements(settlements)

	fmt.Println("\nSeed data ingested successfully.")
	fmt.Printf("  Transactions: %d\n", len(txns))
	fmt.Printf("  Settlements:  %d\n", len(settlements))
}

// --- Schedules ---

type scheduleReq struct {
	ScheduleType        string `json:"schedule_type"`
	DaysAfterCapture    int    `json:"days_after_capture,omitempty"`
	SettlementDayOfWeek *int   `json:"settlement_day_of_week,omitempty"`
	SettlementDaysOfMonth []int `json:"settlement_days_of_month,omitempty"`
}

func configureSchedules() {
	wednesday := 3
	schedules := map[string]scheduleReq{
		"ProcessorA": {ScheduleType: "T_PLUS_N", DaysAfterCapture: 2},
		"ProcessorB": {ScheduleType: "T_PLUS_N", DaysAfterCapture: 3},
		"ProcessorC": {ScheduleType: "WEEKLY", SettlementDayOfWeek: &wednesday},
		"ProcessorD": {ScheduleType: "BIWEEKLY", SettlementDaysOfMonth: []int{1, 15}},
	}

	for name, s := range schedules {
		url := fmt.Sprintf("%s/api/v1/processors/%s/schedule", baseURL, name)
		body, _ := json.Marshal(s)
		resp, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
		if err != nil {
			fatal("creating schedule request", err)
		}
		resp.Header.Set("Content-Type", "application/json")
		r, err := http.DefaultClient.Do(resp)
		if err != nil {
			fatal("configuring schedule for "+name, err)
		}
		r.Body.Close()
		if r.StatusCode >= 300 {
			fatal("schedule response", fmt.Errorf("%s returned %d", name, r.StatusCode))
		}
		fmt.Printf("Configured schedule for %s: %s\n", name, s.ScheduleType)
	}
}

// --- Transactions ---

type txnReq struct {
	ID                     string  `json:"id"`
	ProcessorName          string  `json:"processor_name"`
	Amount                 float64 `json:"amount"`
	Currency               string  `json:"currency"`
	CaptureTimestamp       string  `json:"capture_timestamp"`
	ExpectedSettlementDate string  `json:"expected_settlement_date,omitempty"`
}

type ingestTxnReq struct {
	Transactions []txnReq `json:"transactions"`
}

func generateTransactions() []txnReq {
	processors := []string{"ProcessorA", "ProcessorB", "ProcessorC", "ProcessorD"}
	currencies := []string{"USD", "BRL", "MXN"}
	rng := rand.New(rand.NewSource(42))
	now := time.Now()

	var txns []txnReq
	for i := 1; i <= 500; i++ {
		proc := processors[rng.Intn(len(processors))]
		cur := currencies[rng.Intn(len(currencies))]
		daysAgo := rng.Intn(30) + 1
		captureTime := now.AddDate(0, 0, -daysAgo)
		amount := float64(rng.Intn(100000)+100) / 100.0

		txns = append(txns, txnReq{
			ID:               fmt.Sprintf("TXN-%04d", i),
			ProcessorName:    proc,
			Amount:           amount,
			Currency:         cur,
			CaptureTimestamp: captureTime.Format(time.RFC3339),
		})
	}
	return txns
}

func postTransactions(txns []txnReq) {
	// Post in batches of 100
	for i := 0; i < len(txns); i += 100 {
		end := i + 100
		if end > len(txns) {
			end = len(txns)
		}
		batch := ingestTxnReq{Transactions: txns[i:end]}
		body, _ := json.Marshal(batch)
		resp, err := http.Post(baseURL+"/api/v1/transactions", "application/json", bytes.NewReader(body))
		if err != nil {
			fatal("posting transactions", err)
		}
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			fatal("transaction response", fmt.Errorf("status %d for batch starting at %d", resp.StatusCode, i))
		}
		fmt.Printf("Posted transactions %d-%d\n", i+1, end)
	}
}

// --- Settlements ---

type settlReq struct {
	BatchID        string   `json:"batch_id"`
	ProcessorName  string   `json:"processor_name"`
	TransactionIDs []string `json:"transaction_ids"`
	GrossAmount    float64  `json:"gross_amount"`
	FeesDeducted   float64  `json:"fees_deducted"`
	NetAmount      float64  `json:"net_amount"`
	SettlementDate string   `json:"settlement_date"`
}

type ingestSettlReq struct {
	Settlements []settlReq `json:"settlements"`
}

func generateSettlements(txns []txnReq) []settlReq {
	rng := rand.New(rand.NewSource(99))

	// Group transactions by processor
	byProcessor := make(map[string][]txnReq)
	for _, t := range txns {
		byProcessor[t.ProcessorName] = append(byProcessor[t.ProcessorName], t)
	}

	var settlements []settlReq
	batchNum := 0

	// Track which txn IDs we've settled to leave some unsettled
	settledIDs := make(map[string]bool)

	for proc, procTxns := range byProcessor {
		// Leave ~8 transactions unsettled per processor (for MISSING_SETTLEMENT)
		cutoff := len(procTxns) - 8
		if cutoff < 0 {
			cutoff = 0
		}
		toSettle := procTxns[:cutoff]

		// Create batches of ~15 transactions
		for i := 0; i < len(toSettle); i += 15 {
			end := i + 15
			if end > len(toSettle) {
				end = len(toSettle)
			}
			batch := toSettle[i:end]
			batchNum++

			var ids []string
			var sum float64
			for _, t := range batch {
				ids = append(ids, t.ID)
				sum += t.Amount
				settledIDs[t.ID] = true
			}

			fees := float64(int(sum*0.03*100)) / 100.0
			settlements = append(settlements, settlReq{
				BatchID:        fmt.Sprintf("BATCH-%03d", batchNum),
				ProcessorName:  proc,
				TransactionIDs: ids,
				GrossAmount:    sum,
				FeesDeducted:   fees,
				NetAmount:      sum - fees,
				SettlementDate: time.Now().AddDate(0, 0, -rng.Intn(5)).Format(time.RFC3339),
			})
		}
	}

	// Inject DUPLICATE discrepancies: pick 3 already-settled txns and include them in new batches
	duplicateTxns := []string{"TXN-0010", "TXN-0020", "TXN-0030"}
	for i, txnID := range duplicateTxns {
		batchNum++
		settlements = append(settlements, settlReq{
			BatchID:        fmt.Sprintf("BATCH-%03d", batchNum),
			ProcessorName:  findProcessor(txns, txnID),
			TransactionIDs: []string{txnID},
			GrossAmount:    findAmount(txns, txnID),
			FeesDeducted:   0.50,
			NetAmount:      findAmount(txns, txnID) - 0.50,
			SettlementDate: time.Now().AddDate(0, 0, -i).Format(time.RFC3339),
		})
	}

	// Inject AMOUNT_MISMATCH discrepancies: modify gross amount on a few existing batches
	for i := 0; i < 4 && i < len(settlements); i++ {
		settlements[i].GrossAmount += float64(rng.Intn(500)+100) / 100.0
		settlements[i].NetAmount = settlements[i].GrossAmount - settlements[i].FeesDeducted
	}

	// Inject ORPHANED_SETTLEMENT: batch referencing non-existent transaction IDs
	batchNum++
	settlements = append(settlements, settlReq{
		BatchID:        fmt.Sprintf("BATCH-%03d", batchNum),
		ProcessorName:  "ProcessorA",
		TransactionIDs: []string{"TXN-GHOST-001", "TXN-GHOST-002"},
		GrossAmount:    250.00,
		FeesDeducted:   7.50,
		NetAmount:      242.50,
		SettlementDate: time.Now().AddDate(0, 0, -1).Format(time.RFC3339),
	})

	batchNum++
	settlements = append(settlements, settlReq{
		BatchID:        fmt.Sprintf("BATCH-%03d", batchNum),
		ProcessorName:  "ProcessorB",
		TransactionIDs: []string{"TXN-GHOST-003"},
		GrossAmount:    100.00,
		FeesDeducted:   3.00,
		NetAmount:      97.00,
		SettlementDate: time.Now().AddDate(0, 0, -2).Format(time.RFC3339),
	})

	return settlements
}

func postSettlements(settlements []settlReq) {
	body, _ := json.Marshal(ingestSettlReq{Settlements: settlements})
	resp, err := http.Post(baseURL+"/api/v1/settlements", "application/json", bytes.NewReader(body))
	if err != nil {
		fatal("posting settlements", err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		fatal("settlement response", fmt.Errorf("status %d", resp.StatusCode))
	}
	fmt.Printf("Posted %d settlements\n", len(settlements))
}

func findProcessor(txns []txnReq, id string) string {
	for _, t := range txns {
		if t.ID == id {
			return t.ProcessorName
		}
	}
	return "ProcessorA"
}

func findAmount(txns []txnReq, id string) float64 {
	for _, t := range txns {
		if t.ID == id {
			return t.Amount
		}
	}
	return 100.00
}

func fatal(context string, err error) {
	fmt.Fprintf(os.Stderr, "ERROR %s: %v\n", context, err)
	os.Exit(1)
}
