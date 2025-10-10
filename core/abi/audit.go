// Code generated from abi-v1.yaml; DO NOT EDIT.
package abi

import "time"

// AuditEvent represents an immutable audit event that will be written to WORM storage.
// All fields follow the 5W1H model: Who, What, When, Where, Why, and trace context.
type AuditEvent struct {
	Who          string    `json:"who"`
	What         string    `json:"what"`
	When         time.Time `json:"when"`
	Where        string    `json:"where"`
	Why          string    `json:"why,omitempty"`
	TraceID      string    `json:"trace_id"`
	SnapshotID   string    `json:"snapshot_id,omitempty"`
	PayloadHash  string    `json:"payload_hash,omitempty"`
	ClockSuspect bool      `json:"clock_suspect"`
}

// AuditEventResponse represents the response after submitting an audit event.
type AuditEventResponse struct {
	Status      string  `json:"status"`
	EventID     string  `json:"event_id"`
	WormReceipt *string `json:"worm_receipt,omitempty"`
}

// OutboxItem represents a buffered audit event that is waiting to be replayed to WORM storage.
// Used when WORM storage is temporarily unavailable (≤12h buffer limit).
type OutboxItem struct {
	EventType   string    `json:"event_type"`
	TraceID     string    `json:"trace_id"`
	CommitState string    `json:"commit_state"`
	PayloadHash string    `json:"payload_hash"`
	CreatedAt   time.Time `json:"created_at"`
	ReplayAfter time.Time `json:"replay_after"`
	Attempts    int       `json:"attempts"`
}

// OutboxItem commit states
const (
	CommitStateOfflineBuffered = "offline_buffered"
	CommitStatePending         = "pending"
	CommitStateCommitted       = "committed"
)