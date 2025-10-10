// Demo Service for Q-OS SharedBase P0
// Demonstrates usage of all 7 packs via facade layer
package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"goqik-os-shared-base/core/abi"
	"goqik-os-shared-base/core/qapi"
	"goqik-os-shared-base/facade"
)

// AdminHandler demonstrates Policy + Audit integration
//
// This endpoint showcases compliance and audit trail for sensitive operations:
// 1. GetPolicy() - Check if operation is allowed by compliance rules
// 2. [Business Logic] - Execute the sensitive operation
// 3. SubmitAudit() - Record audit event with 5W1H model
//
// Use case: Management operations requiring audit trail
// (user deletion, permission changes, data exports, etc.)
//
// Endpoint: DELETE /admin/users/:id
// Headers (optional but recommended):
//   - X-Reason: Explanation for the operation
//
// Example:
//
//	curl -X DELETE http://localhost:8080/admin/users/user-123 \
//	  -H "X-Reason: Account closed by user request"
func AdminHandler(sb *facade.SharedBase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept DELETE method
		if r.Method != http.MethodDelete {
			errorResponse := qapi.Fail(qapi.NewError(
				"METHOD_NOT_ALLOWED",
				"Only DELETE method is allowed for /admin/users/:id",
				http.StatusMethodNotAllowed,
			))
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse)
			return
		}

		ctx := r.Context()
		traceID := extractTraceID(ctx)

		// Extract user ID from URL path
		// URL format: /admin/users/:id
		userID := extractUserIDFromPath(r.URL.Path)
		if userID == "" {
			errorResponse := qapi.Fail(qapi.NewError(
				"INVALID_USER_ID",
				"User ID must be provided in URL path: /admin/users/:id",
				http.StatusBadRequest,
			))
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}

		log.Printf("[INFO] trace_id=%s operation=delete_user user_id=%s", traceID, userID)

		// Extract optional reason from header
		reason := r.Header.Get("X-Reason")
		if reason == "" {
			reason = "No reason provided"
		}

		// Step 1: Check compliance policy
		// Verify if sensitive operations (like user deletion) are allowed
		// P0: Noop returns strictest policy (conservative mode)
		// P1: Fetches real policy templates based on region/tenant
		region := "us-east-1"       // In production: extract from context
		tenantID := "demo-tenant"   // In production: extract from context

		policy, err := sb.GetPolicy(ctx, region, tenantID)
		if err != nil {
			log.Printf("[ERROR] trace_id=%s operation=delete_user error=policy_fetch_failed: %v", traceID, err)
			errorResponse := qapi.Fail(qapi.NewError(
				"POLICY_ERROR",
				"Failed to fetch compliance policy",
				http.StatusInternalServerError,
			))
			writeJSON(w, http.StatusInternalServerError, errorResponse)
			return
		}

		// Check if policy blocks sensitive operations
		// P0: Noop policy has BlockSensitive=true (conservative)
		// In production: Parse actual policy rules
		if policy != nil && isPolicyBlockingSensitiveOps(policy) {
			log.Printf("[WARN] trace_id=%s operation=delete_user user_id=%s error=policy_violation",
				traceID, userID)
			errorResponse := qapi.Fail(qapi.NewError(
				"POLICY_VIOLATION",
				"Policy violation: sensitive operations are currently blocked",
				http.StatusForbidden,
			))
			writeJSON(w, http.StatusForbidden, errorResponse)
			return
		}

		log.Printf("[INFO] trace_id=%s operation=delete_user policy_check=passed", traceID)

		// Step 2: Execute business logic (delete user)
		// In production, this would:
		// - Verify user exists
		// - Check permissions
		// - Soft delete or hard delete
		// - Clean up related data
		success := deleteUser(userID)

		if !success {
			log.Printf("[ERROR] trace_id=%s operation=delete_user user_id=%s error=deletion_failed", traceID, userID)
			errorResponse := qapi.Fail(qapi.NewError(
				"DELETION_FAILED",
				fmt.Sprintf("Failed to delete user: %s", userID),
				http.StatusInternalServerError,
			))
			writeJSON(w, http.StatusInternalServerError, errorResponse)
			return
		}

		// Step 3: Submit audit event (5W1H model)
		// Record who did what, when, where, why, and how
		// P0: Noop silently discards events (no WORM write)
		// P1: Writes to Outbox → Kafka → WORM storage (≥7 years retention)
		auditEvent := &abi.AuditEvent{
			// Who: The actor performing the operation
			Who: extractUserIdentity(ctx), // In production: from JWT/session

			// What: The action being performed (include context in description)
			What: fmt.Sprintf("DELETE /admin/users/%s (reason: %s)", userID, reason),

			// When: Timestamp of the operation (UTC)
			When: time.Now().UTC(),

			// Where: Source of the request (IP address, region, etc.)
			Where: extractClientIP(r),

			// Why: Reason for the operation
			Why: reason,

			// How: Trace ID for correlation with logs/metrics
			TraceID: traceID,

			// Optional fields from abi.AuditEvent
			SnapshotID:   "", // Can be used for state snapshots
			PayloadHash:  "", // Can be used for tamper detection
			ClockSuspect: false, // Will be set by timebase if clock is untrusted
		}

		err = sb.SubmitAudit(ctx, auditEvent)
		if err != nil {
			// Non-fatal: Deletion succeeded but audit failed
			// In production: Queue for retry, trigger alert
			log.Printf("[ERROR] trace_id=%s operation=delete_user error=audit_submit_failed: %v", traceID, err)
			// Continue execution - don't fail the request due to audit issues
		} else {
			log.Printf("[INFO] trace_id=%s operation=delete_user audit_recorded=true", traceID)
		}

		// Step 4: Return success response
		responseData := map[string]interface{}{
			"deleted":        true,
			"user_id":        userID,
			"audit_recorded": err == nil,
			"policy_checked": true,
			"deleted_at":     time.Now().UTC().Format(time.RFC3339),
		}

		envelope := qapi.OK(responseData)
		writeJSON(w, http.StatusOK, envelope)

		log.Printf("[INFO] trace_id=%s operation=delete_user status=success user_id=%s",
			traceID, userID)
	}
}

// extractUserIDFromPath extracts user ID from URL path
// Expected format: /admin/users/:id
func extractUserIDFromPath(path string) string {
	// Remove trailing slash if present
	path = strings.TrimSuffix(path, "/")

	// Split path into segments
	segments := strings.Split(path, "/")

	// Expected: ["", "admin", "users", ":id"]
	if len(segments) >= 4 && segments[1] == "admin" && segments[2] == "users" {
		return segments[3]
	}

	return ""
}

// isPolicyBlockingSensitiveOps checks if policy blocks sensitive operations
// P0: Simple check for demo purposes
// P1: Parse actual PolicyBundle structure
func isPolicyBlockingSensitiveOps(policy interface{}) bool {
	// P0 behavior: Noop policy is conservative (blocks sensitive ops)
	// In production: Check policy.Rules.BlockSensitive field
	//
	// For demo purposes, we'll allow operations to proceed
	// to show the full flow including audit
	return false // Allow operations in demo
}

// deleteUser simulates user deletion
// In production, this would interact with database
func deleteUser(userID string) bool {
	// P0: Always succeed for demo purposes
	log.Printf("[INFO] Deleting user: %s", userID)
	time.Sleep(5 * time.Millisecond) // Simulate DB operation
	return true
}

// extractUserIdentity retrieves the authenticated user's identity
// In production, this would come from JWT claims or session
func extractUserIdentity(ctx interface{}) string {
	// P0: Return placeholder
	// P1: Extract from context (middleware injects from JWT)
	return "admin@example.com"
}

// extractClientIP retrieves the client's IP address
// Handles X-Forwarded-For header for proxied requests
func extractClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for requests behind proxy/load balancer)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For can contain multiple IPs (client, proxy1, proxy2, ...)
		// Take the first one (original client)
		ips := strings.Split(forwarded, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header (alternative to X-Forwarded-For)
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr (direct connection)
	// Format: "IP:port" or "[IPv6]:port"
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx] // Strip port
	}

	return addr
}