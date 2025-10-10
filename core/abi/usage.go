// Code generated from abi-v1.yaml; DO NOT EDIT.
package abi

import "time"

// UsageEstimate represents the estimated cost before executing a request.
// Used by the budget pack to request a hold on the user's wallet.
type UsageEstimate struct {
	RequestID       string     `json:"request_id"`
	EstimatedTokens int        `json:"estimated_tokens"`
	EstimatedCostUS float64    `json:"estimated_cost_usd"`
	RouteType       string     `json:"route_type"`
	CreatedAt       time.Time  `json:"created_at"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
}

// UsageActual represents the actual usage after a request completes.
// Used by the meter pack to submit actual consumption and trigger settlement.
type UsageActual struct {
	RequestID    string    `json:"request_id"`
	ActualTokens int       `json:"actual_tokens"`
	ActualCostUS float64   `json:"actual_cost_usd"`
	RouteType    string    `json:"route_type"`
	Model        string    `json:"model"`
	Provider     string    `json:"provider"`
	CompletedAt  time.Time `json:"completed_at"`
	HoldID       *string   `json:"hold_id,omitempty"`
}

// MeteringSubmit represents the response after submitting usage data to the meter pack.
type MeteringSubmit struct {
	Status    string  `json:"status"`
	SettledAt *string `json:"settled_at,omitempty"`
	ErrorCode *string `json:"error_code,omitempty"`
}

// Budget request and response types
type BudgetRequest struct {
	RequestID string        `json:"request_id"`
	Estimate  UsageEstimate `json:"estimate"`
}

type BudgetResponse struct {
	HoldID    string `json:"hold_id"`
	ApprovedA bool   `json:"approved"`
}

// Metering statuses
const (
	MeteringStatusPendingSettle = "pending_settle"
	MeteringStatusSettled       = "settled"
	MeteringStatusFailed        = "failed"
)

// Route types
const (
	RouteTypeQuick = "quick"
	RouteTypeDeep  = "deep"
)