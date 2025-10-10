// Code generated from abi-v1.yaml; DO NOT EDIT.
package abi

import "time"

// PolicyBundle represents the compliance policy configuration for a region and tenant.
// Includes rules for output minimization, sensitive content blocking, route allowlist, and retention policies.
type PolicyBundle struct {
	PolicyVersion string            `json:"policy_version"`
	Region        string            `json:"region"`
	TenantID      *string           `json:"tenant_id,omitempty"`
	Rules         PolicyRules       `json:"rules"`
	LoadedAt      time.Time         `json:"loaded_at"`
	KeysetStatus  *KeysetStatus     `json:"keyset_status,omitempty"`
}

// PolicyRules represents the actual policy rules to be enforced.
type PolicyRules struct {
	OutputMinimize  bool     `json:"output_minimize"`
	BlockSensitive  bool     `json:"block_sensitive"`
	AllowRoutes     []string `json:"allow_routes"`
	RetentionDays   int      `json:"retention_days"`
}

// KeysetStatus represents the status of cryptographic keysets used for policy verification.
type KeysetStatus struct {
	ActiveKeyID string     `json:"active_key_id"`
	RevokedKeys []string   `json:"revoked_keys,omitempty"`
	RotatedAt   *time.Time `json:"rotated_at,omitempty"`
}

// Default policy rules (most conservative)
var DefaultPolicyRules = PolicyRules{
	OutputMinimize: true,
	BlockSensitive: true,
	AllowRoutes:    []string{RouteTypeQuick},
	RetentionDays:  90,
}