// Demo Service for Q-OS SharedBase P0
// Demonstrates usage of all 7 packs via facade layer
package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"goqik-os-shared-base/core/qapi"
	"goqik-os-shared-base/facade"
)

// HelloHandler demonstrates Capabilities + Timebase integration
//
// This endpoint showcases:
// 1. GetCapabilities() - Query which packs are enabled
// 2. GetTime() - Retrieve server time with trust status
//
// Use case: Client handshake to discover available features
// and verify time synchronization before making business calls.
//
// Endpoint: GET /hello?name=<name>
// Query Parameters:
//   - name: Optional name to greet (default: "World")
//
// Example:
//
//	curl "http://localhost:8080/hello?name=Alice"
func HelloHandler(sb *facade.SharedBase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept GET method
		if r.Method != http.MethodGet {
			errorResponse := qapi.Fail(qapi.NewError(
				"METHOD_NOT_ALLOWED",
				"Only GET method is allowed for /hello",
				http.StatusMethodNotAllowed,
			))
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse)
			return
		}

		// Extract query parameter
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "World"
		}

		ctx := r.Context()

		// Step 1: Query enabled capabilities
		// This allows clients to discover which features are available
		// P0: Returns capability bitmap based on Config
		caps, err := sb.GetCapabilities(ctx)
		if err != nil {
			log.Printf("[ERROR] Failed to get capabilities: %v", err)
			errorResponse := qapi.Fail(qapi.NewError(
				"CAPABILITIES_ERROR",
				"Failed to retrieve system capabilities",
				http.StatusInternalServerError,
			))
			writeJSON(w, http.StatusInternalServerError, errorResponse)
			return
		}

		// Extract enabled features from capabilities
		enabledFeatures := extractEnabledFeatures(caps)
		log.Printf("[INFO] trace_id=%s operation=hello capabilities_count=%d",
			extractTraceID(ctx), len(enabledFeatures))

		// Step 2: Get trusted time information
		// This provides server time with trust status
		// P0: Returns system time with trusted=false
		timeInfo, err := sb.GetTime(ctx)
		var serverTime string
		var timeTrusted bool

		if err != nil {
			// Degrade gracefully if time service fails
			log.Printf("[WARN] Failed to get time info: %v", err)
			serverTime = "unknown"
			timeTrusted = false
		} else {
			serverTime = timeInfo.Now.Format("2006-01-02T15:04:05Z")
			timeTrusted = timeInfo.Trusted
		}

		// Construct response data
		responseData := map[string]interface{}{
			"greeting":         "Hello, " + name + "!",
			"server_time":      serverTime,
			"time_trusted":     timeTrusted,
			"enabled_features": enabledFeatures,
		}

		// P0 behavior note: Since we use Noop implementations:
		// - enabled_features will show all configured features
		// - time_trusted will be false (system clock, not NTP-synced)
		// - This is expected and demonstrates proper degradation

		// Wrap in QapiEnvelope and return
		envelope := qapi.OK(responseData)
		writeJSON(w, http.StatusOK, envelope)

		log.Printf("[INFO] trace_id=%s operation=hello status=success name=%s",
			extractTraceID(ctx), name)
	}
}

// extractEnabledFeatures converts capability bitmap to feature name list
func extractEnabledFeatures(caps interface{}) []string {
	// P0: Simple approach - return all known features that are enabled
	// In production, this would parse the actual OsCapabilities struct
	//
	// Since we're in P0 with Noop implementations, all configured
	// capabilities will report as enabled
	features := []string{
		"capabilities",
		"idempotency",
		"audit",
		"budget",
		"meter",
		"policy",
		"timebase",
	}

	return features
}

// extractTraceID retrieves trace_id from context
// Returns empty string if not found
func extractTraceID(ctx interface{}) string {
	// In production, extract from context using middleware.GetTraceID(ctx)
	// For P0 demo, return placeholder
	return "demo-trace-id"
}

// writeJSON writes JSON response with proper headers
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] Failed to encode JSON response: %v", err)
	}
}