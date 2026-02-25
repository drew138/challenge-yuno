# The Settlement Time Bomb: Build Aurora Travel's Multi-Processor Reconciliation API

## The Scenario

Aurora Travel is a fast-growing online travel agency operating across Southeast Asia and Latin America. They sell flight tickets, hotel bookings, and tour packages in 8 countries. To maximize approval rates and reduce costs, they route payments through 4 different payment processors depending on the customer's location, payment method, and transaction amount.

Last month, Aurora's finance team discovered a nightmare: $2.3M in revenue was missing from their bank accounts. After weeks of manual investigation, they found the root cause: each payment processor settles funds on different schedules (some daily, some weekly, some batched by currency), and Aurora had no automated way to verify that settled funds matched their transaction records. Transactions were marked as "successful" in their system, but some were never actually settled, some were settled twice due to retries, and others had mysterious deductions (processor fees, chargebacks, currency conversion losses) that weren't tracked.

Their current "solution" is a finance analyst spending 40 hours per week downloading CSV files from 4 different processor dashboards, copy-pasting data into Excel, and manually flagging discrepancies. This doesn't scale, and it's costing them money and trust with their payment processors.

**Your mission:** Build a settlement reconciliation service that ingests transaction and settlement data from multiple payment processors, identifies discrepancies, and exposes an API that the finance team (and eventually, automated alerting systems) can query to understand their settlement health in real-time.

## Domain Background

If you're new to payment settlements, here's what you need to know:

### What is Settlement?

When a customer makes a payment, the money doesn't instantly appear in the merchant's bank account. The flow typically looks like this:

1. **Authorization:** The payment processor (e.g., a company like Yuno, Stripe, Adyen) checks with the customer's bank/card network to confirm funds are available and "holds" the money. This happens in seconds.
2. **Capture:** The merchant confirms they want to actually collect the money (e.g., after shipping a product). Sometimes authorization and capture happen simultaneously.
3. **Settlement:** The payment processor batches up captured transactions and transfers the actual funds to the merchant's bank account. This happens on a schedule (daily, weekly, etc.) and is NOT instant.

### Settlement File

Payment processors send merchants a settlement file (often CSV or JSON) listing all the transactions that were settled in a given batch. This file includes:

- Which transactions were settled
- The net amount transferred to the merchant's bank (after fees, chargebacks, refunds, etc.)
- Processor fees deducted
- Currency conversion rates applied (if transactions were in multiple currencies but settled in one)

### Settlement Discrepancies

Common problems merchants face:

- **Missing settlements:** Transaction shows as "captured" but never appears in a settlement file
- **Duplicate settlements:** Same transaction settled twice due to processor retries/errors
- **Amount mismatches:** Settlement amount doesn't match expected amount (due to hidden fees, FX fluctuations, chargebacks)
- **Settlement delays:** Expected settlement didn't arrive on schedule

### Key Terms

- **Chargeback:** A customer disputes a transaction with their bank, and the funds are forcibly reversed from the merchant
- **Settlement Lag:** Time between capture and actual fund transfer to the merchant's bank
- **Net Settlement Amount:** Total funds transferred = (transaction amounts) - (fees) - (chargebacks) - (refunds)

## Functional Requirements

Build a backend service that handles settlement reconciliation. It should:

### Requirement 1: Ingest Transaction and Settlement Data

Your service needs to accept two types of data:

**Transaction Records:** These represent payments that were successfully captured and should eventually be settled. Each transaction has:

- Unique transaction ID
- Processor name (e.g., "ProcessorA", "ProcessorB")
- Amount and currency
- Capture timestamp
- Expected settlement date (based on processor's schedule)

**Settlement Records:** These represent actual fund transfers from processors. Each settlement record has:

- Settlement batch ID
- Processor name
- List of transaction IDs included in this settlement
- Gross amount (sum of transactions)
- Fees deducted
- Net amount (what was actually transferred to Aurora's bank)
- Settlement date

Your service should expose API endpoints (REST or GraphQL) that allow Aurora's systems to submit both types of records. The data should be persisted so it can be queried later.

**What "done" looks like:** A reviewer can POST transaction records and settlement records via API, and the system stores them reliably. The reviewer should be able to submit data for multiple processors and currencies.

### Requirement 2: Detect and Expose Discrepancies

Your service must automatically identify the following discrepancy types:

1. **Unsettled Transactions:** Transactions that were captured more than X days ago (X depends on the processor's schedule) but haven't appeared in any settlement batch yet
2. **Duplicate Settlements:** Transaction IDs that appear in multiple settlement batches
3. **Amount Mismatches:** Transactions where the settled amount differs from the captured amount by more than a small threshold (to account for rounding)
4. **Orphaned Settlements:** Settlement records referencing transaction IDs that don't exist in your transaction records

Your service should expose an API endpoint that returns:

- A summary of discrepancies by type and processor
- Detailed lists of affected transactions
- Total financial impact (e.g., "3 duplicate settlements totaling $15,000")

**What "done" looks like:** A reviewer can query your API and immediately see which transactions have problems, grouped by discrepancy type. The response should clearly indicate the financial risk/impact.

### Requirement 3: Processor-Specific Settlement Schedules

Different processors settle on different schedules:

- **ProcessorA:** Daily (T+1, meaning captured today, settled tomorrow)
- **ProcessorB:** Weekly (every Monday)
- **ProcessorC:** Bi-weekly (1st and 15th of the month)
- **ProcessorD:** T+2 for local currency, T+5 for cross-border transactions

Your service must account for these different schedules when flagging "unsettled" transactions. A transaction captured yesterday shouldn't be flagged as problematic if it's only been 1 day and the processor operates on a T+5 schedule.

Expose an API endpoint to configure/update settlement schedules per processor (so Aurora can adjust them as contracts change).

**What "done" looks like:** The unsettled transaction detection respects each processor's schedule. A reviewer can configure a new processor with a custom schedule via API, and the system correctly applies that schedule when detecting discrepancies.

## Stretch Goals (Partial completion expected and welcomed!)

- **Settlement Forecasting:** Expose an endpoint that predicts how much Aurora should expect to receive in the next settlement from each processor, based on recently captured transactions.
- **Chargeback Tracking:** Extend the data model and API to handle chargeback records (separate from settlements). Flag transactions that were settled but later charged back, creating a negative balance.
- **Currency Normalization:** If transactions are captured in multiple currencies but settled in a single currency (e.g., all settled in USD), provide a way to normalize amounts and detect FX-related discrepancies.
- **Batch Import:** Create an endpoint that accepts a CSV/JSON file upload containing hundreds of transaction or settlement records at once (Aurora's processors provide historical data this way).

## Test Data

You'll need synthetic data to develop and demonstrate your solution. Your test dataset should include:

- At least 500 transaction records across 4 different processors, spanning the last 30 days
- A mix of currencies (at least 3: USD, BRL, MXN recommended)
- At least 20 settlement batches from the 4 processors, covering different date ranges
- Intentional discrepancies:
  - 5-10 transactions that should be settled by now but aren't in any settlement batch
  - 2-3 transactions that appear in multiple settlement batches (duplicates)
  - 3-5 transactions where the settlement amount differs from the captured amount
  - 1-2 settlement batches referencing transaction IDs that don't exist in your transaction data
- Varying settlement schedules to test your schedule-aware logic

You can generate this data using AI tools, scripts, or libraries. Make it realistic enough to demonstrate your reconciliation logic.

## Acceptance Criteria

Your solution is complete when:

- ✅ A reviewer can submit transaction and settlement data via your API
- ✅ The system persists this data and can be queried
- ✅ The discrepancy detection API returns accurate results for all 4 discrepancy types
- ✅ Unsettled transaction detection respects processor-specific settlement schedules
- ✅ The solution includes a README with setup instructions, API documentation, and a brief explanation of your architecture
- ✅ The reviewer can run your service locally, submit test data, and query discrepancies without errors
- ✅ You include a short demo script or API call examples showing the system working with your test data

## Constraints & Guidance

- **Time:** This challenge is designed for ~2 hours. Focus on getting the core requirements working first. Stretch goals are optional and meant to showcase your ambition—partial implementations are valued.
- **Tech stack:** You choose entirely. Use whatever backend language, framework, and data storage you're most comfortable with. The only requirement is that it's runnable locally and exposes an API.
- **No UI required:** This is a backend challenge. API-only is perfectly acceptable. If you want to add a simple UI or admin panel as a stretch goal, that's welcomed but not expected.
- **AI tools encouraged:** This challenge is scoped assuming you'll use Claude, Cursor, Copilot, or similar tools to accelerate development.
- **Focus on correctness:** Aurora's finance team needs to trust this system. Accuracy in discrepancy detection is more important than fancy features.

Good luck, and welcome to the wild world of payment reconciliation! 🚀

## Deliverables

- A working backend service with API endpoints for ingesting transactions, ingesting settlements, and querying discrepancies
- A README with setup instructions, API documentation, and architectural explanation
- Test data (generated or provided as a script/file) demonstrating all discrepancy types
- A demo script or collection of API call examples showing the system correctly identifying discrepancies
- Brief written explanation (in README or separate doc) of how you handled processor-specific settlement schedules and why you chose your approach

## Evaluation Criteria

| Criteria | Points |
|----------|--------|
| Core Functionality: Transaction and settlement data ingestion works correctly via API | 15pts |
| Core Functionality: Discrepancy detection logic accurately identifies all 4 discrepancy types (unsettled, duplicates, mismatches, orphaned) | 25pts |
| Core Functionality: Processor-specific settlement schedules are correctly implemented and respected | 15pts |
| API Design: Endpoints are well-designed, RESTful/idiomatic, and easy to use (clear request/response formats) | 10pts |
| Code Quality: Clean, readable, well-organized code with appropriate separation of concerns | 10pts |
| Data Modeling: Appropriate data structures/schema for transactions, settlements, and discrepancies | 10pts |
| Documentation: Clear README, setup instructions, and API documentation that allows easy evaluation | 8pts |
| Test Data & Demo: Realistic test data and working demo that proves all requirements function correctly | 7pts |
| **Total** | **100pts** |
