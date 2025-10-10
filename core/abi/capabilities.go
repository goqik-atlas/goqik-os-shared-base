// Code generated from abi-v1.yaml; DO NOT EDIT.
package abi

// OsCapabilities represents the Q-OS capability bitmap returned by the /os/hk/capabilities endpoint.
// It indicates which features are enabled in the current deployment region and tenant context.
type OsCapabilities struct {
	ABIVersion string                      `json:"abi_version"`
	Region     string                      `json:"region"`
	TenantID   string                      `json:"tenant_id"`
	Features   map[string]CapabilityStatus `json:"features"`
}

// CapabilityStatus represents the status of a single capability.
type CapabilityStatus struct {
	Enabled   bool                 `json:"enabled"`
	Stability CapabilityStability  `json:"stability"`
	Version   string               `json:"version"`
}

// CapabilityStability represents the stability level of a capability.
type CapabilityStability string

const (
	// StabilityStable indicates the capability is production-ready and its API is stable.
	StabilityStable CapabilityStability = "stable"

	// StabilityPreview indicates the capability is in preview mode and may change.
	StabilityPreview CapabilityStability = "preview"

	// StabilityExperimental indicates the capability is experimental and not recommended for production.
	StabilityExperimental CapabilityStability = "experimental"
)
