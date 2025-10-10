// Demo Service for Q-OS SharedBase P0
// Demonstrates usage of all 7 packs via facade layer
package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"goqik-os-shared-base/core/abi"
	"goqik-os-shared-base/core/qapi"
	"goqik-os-shared-base/facade"
	"goqik-os-shared-base/packs/idempotency"
)

// ChargeRequest represents the incoming charge request
type ChargeRequest struct {
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Description string  `json:"description"`
}

// ChargeHandler demonstrates complete Idempotency + Budget + Meter flow
//
// This endpoint showcases the full lifecycle of a paid operation:
// 1. CheckIdempotency() - Prevent duplicate charges
// 2. HoldBudget() - Pre-authorize funds before processing
// 3. [Business Logic] - Execute the actual charge
// 4. SubmitMeter() - Report actual usage for billing
//
// Use case: API call billing, resource consumption charges
//
// Endpoint: POST /charge
// Headers (required):
//   - Idempotency-Key: UUID for duplicate detection
//   - Content-Type: application/json
//
// Request Body:
//
//	{
//	  "amount": 100,
//	  "currency": "USD",
//	  "description": "Test charge"
//	}
//
// Example:
//
//	curl -X POST http://localhost:8080/charge \
//	  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
//	  -H "Content-Type: application/json" \
//	  -d '{"amount": 100, "currency": "USD", "description": "Test"}'
func ChargeHandler(sb *facade.SharedBase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept POST method
		if r.Method != http.MethodPost {
			errorResponse := qapi.Fail(qapi.NewError(
				"METHOD_NOT_ALLOWED",
				"Only POST method is allowed for /charge",
				http.StatusMethodNotAllowed,
			))
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse)
			return
		}

		ctx := r.Context()
		traceID := extractTraceID(ctx)

		// Step 1: Validate Idempotency-Key header (required for write operations)
		idempotencyKey := r.Header.Get("Idempotency-Key")
		if idempotencyKey == "" {
			log.Printf("[WARN] trace_id=%s operation=charge error=missing_idempotency_key", traceID)
			errorResponse := qapi.Fail(qapi.NewError(
				"IDEMPOTENCY_KEY_REQUIRED",
				"Idempotency-Key header is required for POST /charge",
				http.StatusBadRequest,
			))
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}

		// Step 2: Parse request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("[ERROR] trace_id=%s operation=charge error=read_body_failed: %v", traceID, err)
			errorResponse := qapi.Fail(qapi.NewError(
				"INVALID_REQUEST",
				"Failed to read request body",
				http.StatusBadRequest,
			))
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		defer r.Body.Close()

		var req ChargeRequest
		if err := json.Unmarshal(body, &req); err != nil {
			log.Printf("[ERROR] trace_id=%s operation=charge error=invalid_json: %v", traceID, err)
			errorResponse := qapi.Fail(qapi.NewError(
				"INVALID_JSON",
				"Request body must be valid JSON",
				http.StatusBadRequest,
			))
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}

		// Validate request fields
		if req.Amount <= 0 {
			errorResponse := qapi.Fail(qapi.NewError(
				"INVALID_AMOUNT",
				"Amount must be greater than zero",
				http.StatusBadRequest,
			))
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		if req.Currency == "" {
			req.Currency = "USD" // Default currency
		}

		log.Printf("[INFO] trace_id=%s operation=charge idempotency_key=%s amount=%.2f currency=%s",
			traceID, idempotencyKey, req.Amount, req.Currency)

		// Step 3: Check idempotency
		// This prevents duplicate charges if client retries with same key
		// P0: Noop always returns DecisionAccept (no real deduplication)
		// P1: Redis-based deduplication with TTL
		decision, err := sb.CheckIdempotency(ctx, idempotencyKey)
		if err != nil {
			log.Printf("[ERROR] trace_id=%s operation=charge error=idempotency_check_failed: %v", traceID, err)
			errorResponse := qapi.Fail(qapi.NewError(
				"IDEMPOTENCY_ERROR",
				"Failed to check idempotency",
				http.StatusInternalServerError,
			))
			writeJSON(w, http.StatusInternalServerError, errorResponse)
			return
		}

		// Handle replayed request (duplicate detected)
		if decision == idempotency.DecisionReplay {
			log.Printf("[INFO] trace_id=%s operation=charge idempotency_key=%s decision=replay",
				traceID, idempotencyKey)

			// Return cached response from previous successful charge
			// P0: Since Noop always returns Accept, this branch won't execute
			// P1: Return actual cached response
			cachedResponse := map[string]interface{}{
				"charge_id":     generateChargeID(),
				"status":        "succeeded",
				"amount":        req.Amount,
				"currency":      req.Currency,
				"hold_id":       "mock-hold-id",
				"meter_status":  "pending_settle",
				"idempotent":    true,
				"cached":        true,
				"processed_at":  time.Now().UTC().Format(time.RFC3339),
			}

			envelope := qapi.OK(cachedResponse)
			writeJSON(w, http.StatusOK, envelope)
			return
		}

		// Step 4: Hold budget (pre-authorize funds)
		// This freezes estimated cost before executing expensive operation
		// P0: Noop returns "mock-hold-id" without calling Wallet
		// P1: Calls Wallet.Hold() to freeze real funds
		requestID := generateRequestID()
		budgetReq := &abi.BudgetRequest{
			RequestID: requestID,
			Estimate: abi.UsageEstimate{
				EstimatedTokens: estimateTokens(req.Amount),
				EstimatedCostUS: req.Amount / 100, // Convert cents to dollars
			},
		}

		holdID, err := sb.HoldBudget(ctx, budgetReq)
		if err != nil {
			log.Printf("[ERROR] trace_id=%s operation=charge error=budget_hold_failed: %v", traceID, err)
			// In production: Block Deep path, allow Quick path only
			errorResponse := qapi.Fail(qapi.NewError(
				"INSUFFICIENT_FUNDS",
				"Unable to hold budget for this operation",
				http.StatusPaymentRequired,
			))
			writeJSON(w, http.StatusPaymentRequired, errorResponse)
			return
		}

		log.Printf("[INFO] trace_id=%s operation=charge hold_id=%s budget_held=true", traceID, holdID)

		// Step 5: Execute business logic (simulate charge processing)
		// In real scenario, this would:
		// - Call payment gateway
		// - Deduct credits
		// - Provision resources
		// - etc.
		chargeID := generateChargeID()
		success := processCharge(chargeID, req.Amount, req.Currency)

		if !success {
			log.Printf("[ERROR] trace_id=%s operation=charge error=charge_processing_failed", traceID)
			// In production: Release hold via Wallet.Rollback()
			errorResponse := qapi.Fail(qapi.NewError(
				"CHARGE_FAILED",
				"Charge processing failed",
				http.StatusInternalServerError,
			))
			writeJSON(w, http.StatusInternalServerError, errorResponse)
			return
		}

		// Step 6: Submit actual usage for billing
		// This reports real consumption and settles the hold
		// P0: Noop returns "pending_settle" without calling UsageBilling
		// P1: Calls Wallet.Settle() and UsageBilling for reconciliation
		actualTokens := calculateActualTokens(req.Amount)
		actualCost := req.Amount / 100 // Convert cents to dollars

		usage := &abi.UsageActual{
			RequestID:    requestID,
			ActualTokens: actualTokens,
			ActualCostUS: actualCost,
			HoldID:       &holdID,
		}

		meterStatus, err := sb.SubmitMeter(ctx, usage)
		if err != nil {
			log.Printf("[WARN] trace_id=%s operation=charge error=meter_submit_failed: %v", traceID, err)
			// Non-fatal: Charge succeeded, but metering failed
			// In production: Queue for retry via compensation mechanism
			meterStatus = "pending_settle"
		}

		log.Printf("[INFO] trace_id=%s operation=charge meter_status=%s actual_tokens=%d actual_cost=%.4f",
			traceID, meterStatus, actualTokens, actualCost)

		// Step 7: Return success response
		responseData := map[string]interface{}{
			"charge_id":     chargeID,
			"status":        "succeeded",
			"amount":        req.Amount,
			"currency":      req.Currency,
			"hold_id":       holdID,
			"meter_status":  meterStatus,
			"idempotent":    false,
			"processed_at":  time.Now().UTC().Format(time.RFC3339),
		}

		envelope := qapi.OK(responseData)
		writeJSON(w, http.StatusOK, envelope)

		log.Printf("[INFO] trace_id=%s operation=charge status=success charge_id=%s duration_ms=%d",
			traceID, chargeID, 0) // Duration tracking omitted for brevity
	}
}

// estimateTokens calculates estimated token usage from amount
// Simple heuristic for demo purposes
func estimateTokens(amount float64) int {
	return int(amount * 10) // 1 cent = 10 tokens
}

// calculateActualTokens calculates actual tokens used
// In practice, this would come from model execution metrics
func calculateActualTokens(amount float64) int {
	// Actual usage might differ from estimate
	return int(amount*10) + 5 // Slight variance
}

// processCharge simulates charge processing
// In production, this would call payment gateway, provision resources, etc.
func processCharge(chargeID string, amount float64, currency string) bool {
	// P0: Always succeed for demo purposes
	// In production: Call payment gateway with retry logic
	log.Printf("[INFO] Processing charge: id=%s amount=%.2f currency=%s", chargeID, amount, currency)
	time.Sleep(10 * time.Millisecond) // Simulate processing delay
	return true
}

// generateChargeID creates a unique charge identifier
func generateChargeID() string {
	// In production: Use UUID or snowflake ID
	return fmt.Sprintf("chg_%d", time.Now().UnixNano())
}

// generateRequestID creates a unique request identifier
func generateRequestID() string {
	// In production: Use UUID
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}