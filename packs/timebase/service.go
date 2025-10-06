// Code generated for Q-OS Layer 2; DO NOT EDIT manually without reviewing ADR-001.
package timebase

import (
	"context"
	"time"
)

// TimeInfo represents time synchronization information.
type TimeInfo struct {
	// Now is the current trusted timestamp.
	Now time.Time `json:"now"`

	// Trusted indicates whether the time source is reliable.
	// false when NTP is unavailable and falling back to system clock.
	Trusted bool `json:"trusted"`

	// Source describes the time source (e.g., "ntp", "system", "unknown").
	Source string `json:"source"`

	// Offset is the clock offset from NTP server (milliseconds).
	// Only set when Trusted=true and Source="ntp".
	Offset *int64 `json:"offset,omitempty"`
}

// Service defines the interface for time synchronization and clock management.
// Implementations provide trusted timestamps for audit events and time-sensitive operations.
//
// The timebase service ensures consistent timekeeping across distributed systems:
//   - Syncs with NTP servers for trusted time
//   - Falls back to system clock when NTP unavailable
//   - Marks audit events with clock_suspect when untrusted
//   - Detects clock drift and alerts
//
// Example usage:
//
//	svc := timebase.NewNoop()
//	timeInfo, err := svc.GetTime(ctx)
//	if err != nil {
//	    // Timebase unavailable, log error
//	}
//	if !timeInfo.Trusted {
//	    // Mark audit event with clock_suspect=true
//	}
//	// Use timeInfo.Now for timestamps
//
// @stability: stable
type Service interface {
	// GetTime returns the current trusted time.
	//
	// Parameters:
	//   - ctx: Request context (contains trace_id)
	//
	// Returns:
	//   - *TimeInfo: Time information with trust status
	//   - error: nil on success, error if timebase completely unavailable
	//
	// Implementations should:
	//   - Sync with NTP servers (pool.ntp.org, time.google.com)
	//   - Cache last-known-good NTP time (TTL 5 minutes)
	//   - Fall back to system clock if NTP unavailable
	//   - Set Trusted=false when using system clock
	//
	// Failure Modes:
	//   - NTP unreachable: Fall back to system clock, Trusted=false
	//   - System clock suspect: Return error (clock_suspect)
	//   - Never fail silently - always return TimeInfo or error
	//
	// Fail-Open Behavior:
	//   - On NTP failure: Use system clock (mark untrusted)
	//   - On system clock suspect: Return error + mark audit events
	GetTime(ctx context.Context) (*TimeInfo, error)
}