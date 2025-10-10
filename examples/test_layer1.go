// examples/test_layer1.go
package main

import (
	"encoding/json"
	"fmt"

	"goqik-os-shared-base/core/abi"
	"goqik-os-shared-base/core/qapi"
)

func main() {
	fmt.Println("=== Q-OS Layer 1 功能测试 ===\n")

	// 测试 1: 错误工厂函数
	fmt.Println("1. 测试错误工厂函数")
	err := qapi.Unauthorized("Invalid JWT token")
	fmt.Printf("   错误码: %s\n", err.Code)
	fmt.Printf("   HTTP状态: %d\n", err.HTTPStatus)
	fmt.Printf("   详情: %s\n\n", err.Detail)

	// 测试 2: 带 trace_id 的错误
	fmt.Println("2. 测试带 trace_id 的错误")
	errWithTrace := qapi.NewErrorWithTrace(
		abi.ErrorCodeInternal,
		"Database connection timeout",
		"trace-abc-123",
		500,
	)
	fmt.Printf("   错误码: %s\n", errWithTrace.Code)
	fmt.Printf("   Trace ID: %s\n\n", errWithTrace.TraceID)

	// 测试 3: 成功响应信封
	fmt.Println("3. 测试成功响应信封")
	type UserData struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	userData := UserData{ID: "user-123", Name: "Alice"}
	successEnvelope := qapi.OK(userData)
	
	successJSON, _ := json.MarshalIndent(successEnvelope, "", "  ")
	fmt.Printf("   成功响应:\n%s\n\n", string(successJSON))

	// 测试 4: 错误响应信封
	fmt.Println("4. 测试错误响应信封")
	errorEnvelope := qapi.Fail(err)
	
	errorJSON, _ := json.MarshalIndent(errorEnvelope, "", "  ")
	fmt.Printf("   错误响应:\n%s\n\n", string(errorJSON))

	// 测试 5: 带 request_id 的响应
	fmt.Println("5. 测试带 request_id 的响应")
	envelopeWithReqID := qapi.OKWithRequestID(userData, "req-456")
	
	reqIDJSON, _ := json.MarshalIndent(envelopeWithReqID, "", "  ")
	fmt.Printf("   带 request_id 的响应:\n%s\n\n", string(reqIDJSON))

	// 测试 6: 所有错误工厂函数
	fmt.Println("6. 测试所有 11 个错误工厂函数")
	errorFactories := []struct {
		name string
		err  *abi.QapiError
	}{
		{"Unauthorized", qapi.Unauthorized("test")},
		{"Forbidden", qapi.Forbidden("test")},
		{"PolicyDisabled", qapi.PolicyDisabled("test")},
		{"IdempotencyReplay", qapi.IdempotencyReplay("test")},
		{"BillingHoldFailed", qapi.BillingHoldFailed("test")},
		{"BillingSettleFailed", qapi.BillingSettleFailed("test")},
		{"WalletInsufficient", qapi.WalletInsufficient("test")},
		{"RateLimit", qapi.RateLimit("test")},
		{"Internal", qapi.Internal("test")},
		{"AuditWormFailed", qapi.AuditWormFailed("test")},
		{"TimebaseUntrusted", qapi.TimebaseUntrusted("test")},
	}

	for _, factory := range errorFactories {
		fmt.Printf("   %s -> Code: %s, HTTP: %d\n", 
			factory.name, factory.err.Code, factory.err.HTTPStatus)
	}

	fmt.Println("\n=== 所有测试完成 ===")
}