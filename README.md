# Settlement Reconciliation Service

A backend service that ingests transaction and settlement data from multiple payment processors, detects discrepancies, and exposes a REST API for Aurora Travel's finance team to monitor settlement health in real-time.

Built with Go, following Clean Architecture and SOLID principles.

## Quick Start

### Prerequisites

- Go 1.25+ installed
- `curl` and optionally `jq` for the demo

### Run the server

```bash
go run .
```

The server starts on `http://localhost:8080`.

### Run the demo

With the server running in another terminal:

```bash
./testdata/demo.sh
```

This seeds 500 transactions across 4 processors, configures settlement schedules, ingests 39 settlement batches (with intentional discrepancies), and queries the discrepancy detection endpoint.

You can also seed data manually:

```bash
go run testdata/seed.go http://localhost:8080
curl -s http://localhost:8080/api/v1/discrepancies | jq .
```

## API Documentation

Base URL: `http://localhost:8080/api/v1`

### POST /transactions

Ingest transaction records from payment processors.

**Request:**

```json
{
  "transactions": [
    {
      "id": "TXN-0001",
      "processor_name": "ProcessorA",
      "amount": 150.00,
      "currency": "USD",
      "capture_timestamp": "2026-02-20T10:30:00Z",
      "expected_settlement_date": "2026-02-22T10:30:00Z"
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | yes | Unique transaction identifier |
| `processor_name` | string | yes | Payment processor that handled this transaction |
| `amount` | number | yes | Captured amount |
| `currency` | string | yes | ISO 4217 currency code (USD, BRL, MXN, etc.) |
| `capture_timestamp` | string | yes | RFC 3339 timestamp when the payment was captured |
| `expected_settlement_date` | string | no | RFC 3339 timestamp; if omitted, calculated from the processor's schedule |

**Response:** `201 Created`

```json
{ "ingested": 5 }
```

**Errors:** `400` if the request body is malformed or a timestamp is invalid.

---

### POST /settlements

Ingest settlement batch records from payment processors.

**Request:**

```json
{
  "settlements": [
    {
      "batch_id": "BATCH-001",
      "processor_name": "ProcessorA",
      "transaction_ids": ["TXN-0001", "TXN-0002"],
      "gross_amount": 300.00,
      "fees_deducted": 9.00,
      "net_amount": 291.00,
      "settlement_date": "2026-02-22T00:00:00Z"
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `batch_id` | string | yes | Unique settlement batch identifier |
| `processor_name` | string | yes | Processor that issued this settlement |
| `transaction_ids` | string[] | yes | Transaction IDs included in this batch |
| `gross_amount` | number | yes | Total amount before fees |
| `fees_deducted` | number | yes | Processor fees deducted |
| `net_amount` | number | yes | Amount transferred to merchant's bank |
| `settlement_date` | string | yes | RFC 3339 timestamp of the settlement |

**Response:** `201 Created`

```json
{ "ingested": 1 }
```

---

### PUT /processors/{processorName}/schedule

Configure or update the settlement schedule for a specific processor.

**Request (T+N schedule):**

```json
{
  "schedule_type": "T_PLUS_N",
  "days_after_capture": 2,
  "cross_border_days_after_capture": 5
}
```

**Request (Weekly schedule):**

```json
{
  "schedule_type": "WEEKLY",
  "settlement_day_of_week": 1
}
```

`settlement_day_of_week` uses Go's `time.Weekday` values: 0 = Sunday, 1 = Monday, ..., 6 = Saturday.

**Request (Biweekly schedule):**

```json
{
  "schedule_type": "BIWEEKLY",
  "settlement_days_of_month": [1, 15]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `schedule_type` | string | yes | One of: `T_PLUS_N`, `WEEKLY`, `BIWEEKLY` |
| `days_after_capture` | int | for T_PLUS_N | Days after capture until settlement |
| `cross_border_days_after_capture` | int | no | Override for cross-border transactions |
| `settlement_day_of_week` | int | for WEEKLY | Day of week (0=Sun, 1=Mon, ..., 6=Sat) |
| `settlement_days_of_month` | int[] | for BIWEEKLY | Days of month when settlements occur |

**Response:** `200 OK` — returns the configured schedule.

---

### GET /discrepancies

Detect and return all discrepancies across ingested data.

**Response:** `200 OK`

```json
{
  "discrepancies": [
    {
      "type": "MISSING_SETTLEMENT",
      "transaction_id": "TXN-0042",
      "processor_name": "ProcessorA",
      "expected_amount": 150.00,
      "actual_amount": 0,
      "details": "transaction captured at ... expected settlement by ... but none found"
    },
    {
      "type": "DUPLICATE",
      "transaction_id": "TXN-0010",
      "batch_ids": ["BATCH-003", "BATCH-035"],
      "processor_name": "ProcessorB",
      "expected_amount": 689.72,
      "actual_amount": 1379.44,
      "details": "transaction settled in 2 batches: [BATCH-003 BATCH-035]"
    },
    {
      "type": "AMOUNT_MISMATCH",
      "batch_ids": ["BATCH-001"],
      "processor_name": "ProcessorA",
      "expected_amount": 7524.30,
      "actual_amount": 7774.30,
      "details": "batch BATCH-001 gross 7774.30 differs from sum of transactions 7524.30 (diff: 250.00)"
    },
    {
      "type": "ORPHANED_SETTLEMENT",
      "transaction_id": "TXN-GHOST-001",
      "batch_ids": ["BATCH-038"],
      "processor_name": "ProcessorA",
      "details": "batch BATCH-038 references transaction TXN-GHOST-001 which does not exist"
    }
  ],
  "summaries": [
    {
      "type": "MISSING_SETTLEMENT",
      "processor_name": "ProcessorA",
      "count": 8,
      "total_impact": 2225.54
    }
  ],
  "generated_at": "2026-02-25T14:18:03Z"
}
```

#### Discrepancy Types

| Type | Description | Impact Calculation |
|------|-------------|-------------------|
| `MISSING_SETTLEMENT` | Transaction captured past its expected settlement date with no matching settlement batch | Expected amount (unsettled funds at risk) |
| `DUPLICATE` | Same transaction ID appears in multiple settlement batches | Amount x (number of extra settlements) |
| `AMOUNT_MISMATCH` | Settlement batch gross amount differs from the sum of its transaction amounts by more than $0.01 | Absolute difference between expected and actual |
| `ORPHANED_SETTLEMENT` | Settlement batch references a transaction ID that does not exist in the system | N/A (data integrity issue) |

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│                       main.go                            │
│                  (composition root)                      │
└──────────┬───────────────┬───────────────┬───────────────┘
           │               │               │
           ▼               ▼               ▼
┌─────────────────┐ ┌────────────┐ ┌──────────────────┐
│  infrastructure/ │ │  usecase/  │ │     domain/      │
│  server/         │ │            │ │                  │
│  ├── router      │ │  Services  │ │  Entities        │
│  ├── handlers    │ │  (impls)   │ │  Value Objects   │
│  ├── dto/        │ │            │ │  Errors          │
│  storage/        │ │  Repo      │ │                  │
│  ├── repos       │ │  interfaces│ │                  │
└─────────────────┘ └────────────┘ └──────────────────┘

Dependencies flow inward:  infrastructure → usecase → domain
```

The codebase follows **Clean Architecture** organized into four layers:

### Domain (`internal/domain/`)

Pure business entities with zero external dependencies. Contains:

- **Transaction** — a captured payment awaiting settlement
- **Settlement** — a batch fund transfer from a processor
- **SettlementSchedule** — processor-specific settlement timing rules, with an `ExpectedSettlementDate()` method that computes when a transaction should settle based on schedule type
- **Discrepancy types** — value objects representing reconciliation issues
- **Sentinel errors** — `ErrTransactionNotFound`, `ErrDuplicateSettlement`, etc.

### Use Case (`internal/usecase/`)

Application business rules. This layer defines:

- **Service interfaces** (`TransactionService`, `SettlementService`, `DiscrepancyService`, `ScheduleService`) consumed by the HTTP layer
- **Repository interfaces** (`TransactionRepository`, `SettlementRepository`, `ScheduleRepository`) consumed by service implementations, following the Go convention of interfaces defined by consumers
- **Service implementations** containing the core logic, notably the discrepancy detection algorithm

### Infrastructure (`internal/infrastructure/`)

Framework and driver layer:

- **`server/`** — HTTP delivery using [chi](https://github.com/go-chi/chi) router, request handlers, DTOs with `ToDomain()`/`FromDomain()` conversion methods, and JSON response helpers
- **`storage/`** — In-memory repository implementations using `sync.RWMutex` for thread-safe concurrent access

### Composition Root (`main.go`)

Wires all dependencies together: creates repositories, injects them into use case services, injects services into handlers, and starts the HTTP server. No business logic lives here.

## How Settlement Schedules Work

Each processor can be configured with one of three schedule types via `PUT /processors/{name}/schedule`:

| Schedule | How Expected Date is Calculated |
|----------|--------------------------------|
| `T_PLUS_N` | Capture date + N days. Supports a separate `cross_border_days_after_capture` override for international transactions. |
| `WEEKLY` | Next occurrence of the configured day of week after capture. |
| `BIWEEKLY` | Next configured day-of-month (e.g., 1st or 15th) after capture. Rolls to the following month if past all configured days. |

When detecting `MISSING_SETTLEMENT` discrepancies, the service:

1. Checks if the transaction has an explicit `expected_settlement_date` set during ingestion
2. If not, looks up the processor's configured schedule and computes it from the capture timestamp
3. Only flags the transaction if the expected date has passed and no settlement batch includes it

This approach was chosen because it supports both explicit dates (from processor data feeds) and computed dates (from schedule configuration), giving Aurora flexibility as they onboard new processors.

## Project Structure

```
.
├── main.go                                    # Composition root
├── internal/
│   ├── domain/                                # Entities, errors, schedule logic
│   │   ├── transaction.go
│   │   ├── settlement.go
│   │   ├── schedule.go
│   │   ├── discrepancy.go
│   │   └── errors.go
│   ├── usecase/                               # Interfaces + implementations
│   │   ├── transaction_service.go             # Interface
│   │   ├── transaction_service_impl.go        # Implementation
│   │   ├── settlement_service.go
│   │   ├── settlement_service_impl.go
│   │   ├── discrepancy_service.go
│   │   ├── discrepancy_service_impl.go
│   │   ├── schedule_service.go
│   │   ├── schedule_service_impl.go
│   │   └── repository.go                     # Repository interfaces
│   └── infrastructure/
│       ├── server/                            # HTTP layer
│       │   ├── router.go
│       │   ├── respond.go
│       │   ├── transaction_handler.go
│       │   ├── settlement_handler.go
│       │   ├── discrepancy_handler.go
│       │   ├── schedule_handler.go
│       │   └── dto/                           # Request/response DTOs
│       └── storage/                           # In-memory repositories
│           ├── transaction_repo.go
│           ├── settlement_repo.go
│           └── schedule_repo.go
├── testdata/
│   ├── seed.go                                # Test data generator
│   └── demo.sh                                # End-to-end demo script
├── CHALLENGE.md
└── go.mod
```

## Design Decisions

- **In-memory storage with `sync.RWMutex`**: Chosen for simplicity and zero external dependencies. The repository interfaces make it straightforward to swap in a database implementation later without touching any business logic.
- **Interfaces defined by consumers**: Repository interfaces live in `usecase/`, not `storage/`. This follows the Go idiom of "accept interfaces, return structs" and ensures the dependency arrow always points inward.
- **On-demand discrepancy detection**: Discrepancies are computed at query time rather than stored, ensuring the report always reflects current data. For production scale, this could be optimized with caching or incremental computation.
- **Upsert semantics for schedules**: `PUT /processors/{name}/schedule` creates or updates, since a processor has exactly one active schedule at a time.
