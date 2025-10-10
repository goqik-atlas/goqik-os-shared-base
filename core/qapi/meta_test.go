// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import (
	"testing"
	"time"
)

func TestNewMeta(t *testing.T) {
	requestID := "550e8400-e29b-41d4-a716-446655440000"
	
	before := time.Now().UTC()
	meta := NewMeta(requestID)
	after := time.Now().UTC()

	// Test version
	if meta.Version != QAPIVersion {
		t.Errorf("Version: expected %q, got %q", QAPIVersion, meta.Version)
	}

	// Test timestamp is within range
	if meta.Timestamp.Before(before) || meta.Timestamp.After(after) {
		t.Errorf("Timestamp %v is not within range [%v, %v]", meta.Timestamp, before, after)
	}

	// Test request ID
	if meta.RequestID == nil {
		t.Fatal("RequestID should not be nil")
	}
	if *meta.RequestID != requestID {
		t.Errorf("RequestID: expected %q, got %q", requestID, *meta.RequestID)
	}
}

func TestNewMetaWithEmptyRequestID(t *testing.T) {
	meta := NewMeta("")

	// Version should still be set
	if meta.Version != QAPIVersion {
		t.Errorf("Version: expected %q, got %q", QAPIVersion, meta.Version)
	}

	// Timestamp should still be set
	if meta.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}

	// RequestID should be nil for empty string
	if meta.RequestID != nil {
		t.Errorf("RequestID should be nil for empty string, got %v", *meta.RequestID)
	}
}

func TestNewMetaTimestampUTC(t *testing.T) {
	meta := NewMeta("test-id")

	// Timestamp should be in UTC
	if meta.Timestamp.Location() != time.UTC {
		t.Errorf("Timestamp should be in UTC, got %v", meta.Timestamp.Location())
	}
}

func TestNewMetaMultipleCalls(t *testing.T) {
	// Create multiple metas and ensure timestamps are different
	meta1 := NewMeta("id-1")
	time.Sleep(1 * time.Millisecond)
	meta2 := NewMeta("id-2")

	if !meta2.Timestamp.After(meta1.Timestamp) {
		t.Error("Second meta timestamp should be after first")
	}

	if meta1.RequestID == nil || meta2.RequestID == nil {
		t.Fatal("RequestIDs should not be nil")
	}
	if *meta1.RequestID == *meta2.RequestID {
		t.Error("RequestIDs should be different")
	}
}
