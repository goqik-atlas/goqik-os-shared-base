// Demo Service for Q-OS SharedBase P0
// Demonstrates usage of all 7 packs via facade layer
//
// This service showcases how business services should integrate with
// the SharedBase facade in real-world scenarios:
// - Capabilities negotiation
// - Idempotency protection for write operations
// - Audit trail for compliance
// - Budget holds before expensive operations
// - Meter reporting for actual usage
// - Policy checks for sensitive operations
// - Timebase for trusted time
//
// P0 Phase: All packs use Noop implementations
// P1 Phase: Replace with real implementations without changing this code
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"goqik-os-shared-base/examples/demo-service/handlers"
	"goqik-os-shared-base/facade"
)

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

func main() {
	log.Println("[INFO] Starting Q-OS SharedBase Demo Service...")

	// Initialize SharedBase with all capabilities enabled for demo
	// P0 Phase: All use Noop implementations
	cfg := facade.Config{
		EnableCapabilities: true,
		EnableIdempotency:  true,
		EnableAudit:        true,
		EnableBudget:       true,
		EnableMeter:        true,
		EnablePolicy:       true,
		EnableTimebase:     true,
		Region:             getEnv("SHARED_BASE_REGION", "us-east-1"),
		TenantID:           getEnv("SHARED_BASE_TENANT_ID", "demo-tenant"),
	}

	sb := facade.NewSharedBase(cfg)
	log.Printf("[INFO] SharedBase initialized with region=%s tenant_id=%s", cfg.Region, cfg.TenantID)

	// Setup HTTP server
	serverCfg := ServerConfig{
		Port:            getEnv("SERVER_PORT", "8080"),
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 30 * time.Second,
	}

	// Create HTTP router
	mux := http.NewServeMux()

	// Register health check endpoints
	// These are used by Kubernetes/ECS for liveness and readiness probes
	mux.HandleFunc("/_health", handlers.HealthHandler(sb))
	mux.HandleFunc("/_ready", handlers.ReadinessHandler(sb))
	log.Println("[INFO] Registered health probes: /_health, /_ready")

	// Register business endpoints
	// GET /hello - Demonstrates Capabilities + Timebase
	mux.HandleFunc("/hello", handlers.HelloHandler(sb))
	log.Println("[INFO] Registered endpoint: GET /hello (Capabilities + Timebase demo)")

	// POST /charge - Demonstrates Idempotency + Budget + Meter
	mux.HandleFunc("/charge", handlers.ChargeHandler(sb))
	log.Println("[INFO] Registered endpoint: POST /charge (Idempotency + Budget + Meter demo)")

	// DELETE /admin/users/:id - Demonstrates Policy + Audit
	mux.HandleFunc("/admin/users/", handlers.AdminHandler(sb))
	log.Println("[INFO] Registered endpoint: DELETE /admin/users/:id (Policy + Audit demo)")

	// Apply middleware chain in reverse order of execution
	// Execution order: Tracing → Envelope → Idempotency → Handler
	//
	// 1. Tracing: Injects trace_id and request_id into context
	// 2. Envelope: Wraps all responses in QapiEnvelope format
	// 3. Idempotency: Extracts Idempotency-Key header and stores in context
	handler := sb.Tracing(sb.Envelope(sb.Idempotency(mux)))
	log.Println("[INFO] Middleware chain applied: Tracing → Envelope → Idempotency")

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + serverCfg.Port,
		Handler:      handler,
		ReadTimeout:  serverCfg.ReadTimeout,
		WriteTimeout: serverCfg.WriteTimeout,
		IdleTimeout:  serverCfg.IdleTimeout,
	}

	// Channel to listen for errors from the server
	serverErrors := make(chan error, 1)

	// Start HTTP server in a goroutine
	go func() {
		log.Printf("[INFO] Server listening on http://0.0.0.0:%s", serverCfg.Port)
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for interrupt signals for graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		log.Fatalf("[ERROR] Server failed to start: %v", err)

	case sig := <-shutdown:
		log.Printf("[INFO] Received shutdown signal: %v", sig)
		log.Println("[INFO] Starting graceful shutdown...")

		// Create context with timeout for graceful shutdown
		ctx, cancel := context.WithTimeout(context.Background(), serverCfg.ShutdownTimeout)
		defer cancel()

		// Attempt graceful shutdown
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("[ERROR] Graceful shutdown failed: %v", err)
			// Force shutdown
			server.Close()
			log.Println("[WARN] Server forced to close")
		} else {
			log.Println("[INFO] Server gracefully stopped")
		}
	}

	log.Println("[INFO] Demo Service shutdown complete")
}

// getEnv retrieves environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// writeJSON is a helper to write JSON responses with proper headers
// Note: In production, use a proper JSON encoder with error handling
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] Failed to encode JSON response: %v", err)
	}
}