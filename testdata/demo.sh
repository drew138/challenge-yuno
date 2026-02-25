#!/usr/bin/env bash
# demo.sh — seeds the reconciliation service and queries discrepancies.
# Usage: ./testdata/demo.sh [base-url]
# Assumes the server is already running on the given URL (default: http://localhost:8080).

set -euo pipefail

BASE_URL="${1:-http://localhost:8080}"

echo "=== Settlement Reconciliation Demo ==="
echo "Server: $BASE_URL"
echo ""

# Step 1: Seed data (schedules + transactions + settlements)
echo "--- Seeding data ---"
go run testdata/seed.go "$BASE_URL"
echo ""

# Step 2: Detect discrepancies
echo "--- Detecting Discrepancies ---"
echo "GET $BASE_URL/api/v1/discrepancies"
echo ""

RESPONSE=$(curl -s "$BASE_URL/api/v1/discrepancies")

# Pretty-print if jq is available
if command -v jq &> /dev/null; then
    echo "$RESPONSE" | jq .
else
    echo "$RESPONSE"
fi

echo ""
echo "--- Summary ---"
if command -v jq &> /dev/null; then
    echo "Total discrepancies found: $(echo "$RESPONSE" | jq '.discrepancies | length')"
    echo ""
    echo "By type:"
    echo "$RESPONSE" | jq -r '.summaries[] | "  \(.type): \(.count) issues, impact $\(.total_impact | tostring)"'
fi

echo ""
echo "=== Expected Discrepancy Types ==="
echo "  MISSING_SETTLEMENT  — transactions captured >T+N days ago with no settlement"
echo "  DUPLICATE           — same transaction ID in multiple settlement batches"
echo "  AMOUNT_MISMATCH     — settlement gross != sum of transaction amounts"
echo "  ORPHANED_SETTLEMENT — settlement references non-existent transaction IDs"
echo ""
echo "Demo complete."
