// Code generated for Q-OS Layer 1; DO NOT EDIT manually without reviewing ADR-001.
package qapi

import (
	"testing"
)

func TestOK(t *testing.T) {
	data := map[string]string{"id": "123", "name": "test"}
	envelope := OK(data)

	if envelope.Data == nil {
		t.Fatal("Data should not be nil")
	}
	if envelope.Error != nil {
		t.Errorf("Error should be nil, got %v", envelope.Error)
	}
	if envelope.Meta.Version != QAPIVersion {
		t.Errorf("Version: expected %q, got %q", QAPIVersion, envelope.Meta.Version)
	}
	if envelope.Meta.RequestID != nil {
		t.Errorf("RequestID should be nil when not provided")
	}
}

func TestOKWithRequestID(t *testing.T) {
	data := map[string]string{"id": "123"}
	requestID := "req-456"
	envelope := OKWithRequestID(data, requestID)

	if envelope.Data == nil {
		t.Fatal("Data should not be nil")
	}
	if envelope.Error != nil {
		t.Errorf("Error should be nil, got %v", envelope.Error)
	}
	if envelope.Meta.RequestID == nil {
		t.Fatal("RequestID should not be nil")
	}
	if *envelope.Meta.RequestID != requestID {
		t.Errorf("RequestID: expected %q, got %q", requestID, *envelope.Meta.RequestID)
	}
}

func TestFail(t *testing.T) {
	err := Unauthorized("test error")
	envelope := Fail(err)

	if envelope.Data != nil {
		t.Errorf("Data should be nil, got %v", envelope.Data)
	}
	if envelope.Error == nil {
		t.Fatal("Error should not be nil")
	}
	if envelope.Error.Code != err.Code {
		t.Errorf("Error code mismatch")
	}
	if envelope.Meta.RequestID != nil {
		t.Errorf("RequestID should be nil when not provided")
	}
}

func TestFailWithRequestID(t *testing.T) {
	err := Internal("test error")
	requestID := "req-789"
	envelope := FailWithRequestID(err, requestID)

	if envelope.Data != nil {
		t.Errorf("Data should be nil, got %v", envelope.Data)
	}
	if envelope.Error == nil {
		t.Fatal("Error should not be nil")
	}
	if envelope.Meta.RequestID == nil {
		t.Fatal("RequestID should not be nil")
	}
	if *envelope.Meta.RequestID != requestID {
		t.Errorf("RequestID: expected %q, got %q", requestID, *envelope.Meta.RequestID)
	}
}

func TestEnvelopeDataTypes(t *testing.T) {
	tests := []struct {
		name string
		data interface{}
	}{
		{"String", "test"},
		{"Int", 123},
		{"Float", 45.67},
		{"Bool", true},
		{"Struct", struct{ Name string }{Name: "test"}},
		{"Nil", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envelope := OK(tt.data)
			// Just verify envelope was created, don't compare uncomparable types
			if envelope.Data == nil && tt.data != nil {
				t.Errorf("Data should not be nil")
			}
			if envelope.Error != nil {
				t.Errorf("Error should be nil for success envelope")
			}
		})
	}
}

func TestSuccessAndErrorMutualExclusion(t *testing.T) {
	// Success envelope should have data, no error
	successEnv := OK("test")
	if successEnv.Data == nil {
		t.Error("Success envelope should have data")
	}
	if successEnv.Error != nil {
		t.Error("Success envelope should not have error")
	}

	// Error envelope should have error, no data
	errorEnv := Fail(Internal("test"))
	if errorEnv.Data != nil {
		t.Error("Error envelope should not have data")
	}
	if errorEnv.Error == nil {
		t.Error("Error envelope should have error")
	}
}