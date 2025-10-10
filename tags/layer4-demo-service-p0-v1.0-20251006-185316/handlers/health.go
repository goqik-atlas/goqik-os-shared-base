// Demo Service for Q-OS SharedBase P0
// Demonstrates usage of all 7 packs via facade layer
package handlers

import (
	"net/http"

	"goqik-os-shared-base/facade"
)

// HealthHandler provides liveness probe endpoint
//
// This endpoint is used by Kubernetes, ECS, and other orchestrators
// to determine if the service is alive and should receive traffic.
//
// Liveness probe checks:
// - Is the process running?
// - Is the HTTP server responsive?
//
// This does NOT check external dependencies (DB, Redis, etc.)
// For dependency checks, use ReadinessHandler.
//
// Endpoint: GET /_health
// Returns: 200 OK if service is alive
//
// Example:
//
//	curl http://localhost:8080/_health
//
// Kubernetes liveness probe configuration:
//
//	livenessProbe:
//	  httpGet:
//	    path: /_health
//	    port: 8080
//	  initialDelaySeconds: 10
//	  periodSeconds: 10
//	  timeoutSeconds: 5
//	  failureThreshold: 3
func HealthHandler(sb *facade.SharedBase) http.HandlerFunc {
	// Delegate to facade's built-in health check
	// This ensures consistency across all services using SharedBase
	return sb.HealthCheck()
}

// ReadinessHandler provides readiness probe endpoint
//
// This endpoint is used by Kubernetes, ECS, and other orchestrators
// to determine if the service is ready to accept traffic.
//
// Readiness probe checks:
// - Is the process running? (like liveness)
// - Are all dependencies available?
// - Is the service fully initialized?
//
// The facade's ReadinessCheck() verifies:
// - All enabled packs are initialized
// - Critical dependencies are reachable (P1+)
// - Configuration is valid
//
// Endpoint: GET /_ready
// Returns: 200 OK if service is ready, 503 Service Unavailable otherwise
//
// Example:
//
//	curl http://localhost:8080/_ready
//
// Kubernetes readiness probe configuration:
//
//	readinessProbe:
//	  httpGet:
//	    path: /_ready
//	    port: 8080
//	  initialDelaySeconds: 5
//	  periodSeconds: 5
//	  timeoutSeconds: 3
//	  failureThreshold: 3
//
// Note: In P0 phase with Noop implementations, this will always return 200
// because there are no real external dependencies to check.
// In P1+, it will verify Redis, Kafka, Wallet, etc. are reachable.
func ReadinessHandler(sb *facade.SharedBase) http.HandlerFunc {
	// Delegate to facade's built-in readiness check
	// This ensures consistency across all services using SharedBase
	return sb.ReadinessCheck()
}

// Common health check response format (for reference)
//
// Both /_health and /_ready return a simple JSON response:
//
//	{
//	  "status": "ok"
//	}
//
// Or on failure (readiness only):
//
//	{
//	  "status": "unavailable",
//	  "details": {
//	    "redis": "connection refused",
//	    "kafka": "ok",
//	    "wallet": "timeout"
//	  }
//	}
//
// P0 Phase Behavior:
// - /_health: Always returns 200 OK (process is running)
// - /_ready: Always returns 200 OK (no real dependencies to check)
//
// P1+ Phase Behavior:
// - /_health: Always returns 200 OK (process is running)
// - /_ready: Returns 503 if any critical dependency is unavailable
//
// Best Practices:
// 1. Set shorter intervals for readiness (5s) than liveness (10s)
// 2. Use higher failure threshold for liveness (3) than readiness (2)
// 3. Don't check expensive operations in health checks
// 4. Keep health check response time < 1s
// 5. Don't return 5xx for liveness (will cause restart loop)
//
// Load Balancer Integration:
// Most load balancers use readiness checks to decide traffic routing:
// - AWS ALB: Target health checks use /_ready
// - GCP Load Balancer: Health checks use /_ready
// - NGINX: upstream health_check uses /_ready
// - HAProxy: httpchk uses /_ready
//
// Monitoring Integration:
// Health checks should be monitored separately from business metrics:
// - Prometheus: probe_success{endpoint="/_health"}
// - DataDog: service_check.http_check
// - CloudWatch: HealthCheckStatus
//
// Example Prometheus scrape config:
//
//	- job_name: 'demo-service-health'
//	  metrics_path: /_health
//	  static_configs:
//	    - targets: ['localhost:8080']
//	  metric_relabel_configs:
//	    - source_labels: [__name__]
//	      target_label: health_check
//	      replacement: liveness
//
// Example alert rule:
//
//	- alert: ServiceUnhealthy
//	  expr: probe_success{job="demo-service-health"} == 0
//	  for: 1m
//	  labels:
//	    severity: critical
//	  annotations:
//	    summary: "Service {{ $labels.instance }} is unhealthy"