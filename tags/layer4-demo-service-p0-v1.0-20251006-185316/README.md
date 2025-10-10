# Q-OS SharedBase Demo Service

## 概述

Demo Service 是一个完整的示例服务，展示如何在真实业务场景中使用 Q-OS SharedBase P0 的 **7 件套能力**：

1. **Capabilities** - 能力公告与版本协商
2. **Idempotency** - 幂等性保护
3. **Audit** - 审计事件记录（5W1H 模型）
4. **Budget** - 预算冻结与资金管理
5. **Meter** - 实际用量上报与对账
6. **Policy** - 合规策略检查
7. **Timebase** - 时间基线与时钟信任

### 演示的功能

- ✅ **GET /hello** - 展示 Capabilities + Timebase 集成
- ✅ **POST /charge** - 展示完整的 Idempotency + Budget + Meter 流程
- ✅ **DELETE /admin/users/:id** - 展示 Policy + Audit 合规记录
- ✅ **GET /_health** / **GET /_ready** - 标准健康检查端点
- ✅ **中间件链** - Tracing → Envelope → Idempotency 三层封装

### P0 阶段说明

⚠️ **重要**：当前所有 packs 使用 **Noop 实现**，这意味着：

- Idempotency 永远返回 `accept`（不会真正去重）
- Audit 事件被静默丢弃（不写入 WORM）
- Budget 返回 `mock-hold-id`（不调用真实 Wallet）
- Meter 返回 `pending_settle`（不结算真实账单）
- Policy 返回最严策略（保守模式）
- Timebase 使用系统时钟（`trusted=false`）

尽管如此，代码结构和调用模式**完全符合生产标准**，后续只需替换 Noop 为真实实现即可无缝升级。

---

## 快速启动

### 前置条件

- Go 1.21+
- 已完成 `goqik-os-shared-base` 模块构建

### 运行服务

```bash
cd examples/demo-service
go run main.go
```

服务启动后监听 **http://localhost:8080**

### 查看日志

服务会输出结构化日志，包含以下字段：

```
2025/10/06 10:30:00 [INFO] Server starting on :8080
2025/10/06 10:30:05 [INFO] trace_id=abc123 tenant_id=demo-tenant operation=hello status=success
```

---

## 测试端点

### 1. 健康检查

验证服务是否正常运行：

```bash
# Liveness probe
curl http://localhost:8080/_health

# Readiness probe
curl http://localhost:8080/_ready
```

**预期响应**：

```json
{
  "status": "ok"
}
```

---

### 2. Hello 端点（Capabilities + Timebase）

演示能力查询和时间基线获取：

```bash
curl "http://localhost:8080/hello?name=Alice"
```

**预期响应**：

```json
{
  "data": {
    "greeting": "Hello, Alice!",
    "server_time": "2025-10-06T10:30:00Z",
    "time_trusted": false,
    "enabled_features": [
      "capabilities",
      "idempotency",
      "audit",
      "budget",
      "meter",
      "policy",
      "timebase"
    ]
  },
  "error": null,
  "meta": {
    "version": "3.3",
    "timestamp": "2025-10-06T10:30:00Z"
  }
}
```

**功能说明**：
- 调用 `GetCapabilities()` 获取启用的能力列表
- 调用 `GetTime()` 获取服务器时间和信任状态
- 展示如何在业务逻辑中使用基础设施能力

---

### 3. Charge 端点（Idempotency + Budget + Meter）

演示完整的扣款流程，包含幂等保护、预算冻结和用量上报：

```bash
curl -X POST http://localhost:8080/charge \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100,
    "currency": "USD",
    "description": "Demo charge for testing"
  }'
```

**预期响应（首次调用）**：

```json
{
  "data": {
    "charge_id": "chg_abc123xyz",
    "status": "succeeded",
    "amount": 100,
    "currency": "USD",
    "hold_id": "mock-hold-id",
    "meter_status": "pending_settle",
    "idempotent": false
  },
  "error": null,
  "meta": {
    "version": "3.3",
    "timestamp": "2025-10-06T10:30:00Z"
  }
}
```

**重复调用（相同 Idempotency-Key）**：

```bash
# 使用相同的 Idempotency-Key 再次调用
curl -X POST http://localhost:8080/charge \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "currency": "USD", "description": "Duplicate request"}'
```

**预期响应（幂等重放）**：

```json
{
  "data": {
    "charge_id": "chg_abc123xyz",
    "status": "succeeded",
    "amount": 100,
    "currency": "USD",
    "hold_id": "mock-hold-id",
    "meter_status": "pending_settle",
    "idempotent": true
  },
  "error": null,
  "meta": {
    "version": "3.3",
    "timestamp": "2025-10-06T10:30:00Z"
  }
}
```

**功能说明**：

1. **幂等检查**：使用 `CheckIdempotency()` 判断是否为重复请求
2. **预算冻结**：调用 `HoldBudget()` 预先冻结估算金额
3. **业务处理**：模拟扣款逻辑
4. **用量上报**：调用 `SubmitMeter()` 提交实际消耗
5. **重放保护**：重复请求返回缓存结果，避免重复扣款

**错误场景（缺少 Idempotency-Key）**：

```bash
curl -X POST http://localhost:8080/charge \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "currency": "USD", "description": "Test"}'
```

**预期响应**：

```json
{
  "data": null,
  "error": {
    "code": "IDEMPOTENCY_KEY_REQUIRED",
    "message": "Idempotency-Key header is required for POST /charge",
    "http_status": 400
  },
  "meta": {
    "version": "3.3",
    "timestamp": "2025-10-06T10:30:00Z"
  }
}
```

---

### 4. Admin 端点（Policy + Audit）

演示管理操作的合规检查和审计记录：

```bash
curl -X DELETE "http://localhost:8080/admin/users/user-123"
```

**预期响应（策略允许）**：

```json
{
  "data": {
    "deleted": true,
    "user_id": "user-123",
    "audit_recorded": true,
    "policy_checked": true
  },
  "error": null,
  "meta": {
    "version": "3.3",
    "timestamp": "2025-10-06T10:30:00Z"
  }
}
```

**功能说明**：

1. **策略检查**：调用 `GetPolicy()` 验证是否允许敏感操作
2. **业务执行**：模拟用户删除逻辑
3. **审计记录**：调用 `SubmitAudit()` 记录 5W1H 审计事件
   - **Who**: 操作者（从上下文提取）
   - **What**: 操作内容（DELETE /admin/users/user-123）
   - **When**: 操作时间（UTC）
   - **Where**: 来源 IP
   - **Why**: 操作原因
   - **How**: 追踪 ID（trace_id）

**P0 行为说明**：
- Policy 返回最严策略（P0 Noop 行为）
- Audit 事件被静默丢弃（P0 不写入 WORM）
- 真实场景中，审计事件会写入 Outbox 并异步同步到 WORM 存储

---

## 架构说明

### 目录结构

```
examples/demo-service/
├── main.go                 # 主程序入口（路由、中间件、启动）
├── config.yaml             # 配置文件示例
├── handlers/
│   ├── hello.go            # GET /hello
│   ├── charge.go           # POST /charge
│   ├── admin.go            # DELETE /admin/users/:id
│   └── health.go           # GET /_health, /_ready
└── README.md               # 本文档
```

### 中间件链

```
HTTP Request
    ↓
Tracing Middleware         # 注入 trace_id, request_id
    ↓
Envelope Middleware        # 统一响应格式（QapiEnvelope）
    ↓
Idempotency Middleware     # 提取 Idempotency-Key 到 context
    ↓
Business Handler           # 业务逻辑
    ↓
HTTP Response
```

### 各 Handler 职责

#### hello.go
- **职责**：展示能力查询和时间基线使用
- **调用**：`GetCapabilities()`, `GetTime()`
- **场景**：服务启动后的健康握手、能力协商

#### charge.go
- **职责**：展示完整的付费操作流程
- **调用**：`CheckIdempotency()`, `HoldBudget()`, `SubmitMeter()`
- **场景**：API 调用计费、资源消耗扣款

#### admin.go
- **职责**：展示管理操作的合规记录
- **调用**：`GetPolicy()`, `SubmitAudit()`
- **场景**：敏感操作（删除、修改权限）的审计追踪

#### health.go
- **职责**：提供 Kubernetes/ECS 健康探针端点
- **调用**：`HealthCheck()`, `ReadinessCheck()`
- **场景**：容器编排、负载均衡健康检查

---

## 配置说明

### config.yaml 示例

```yaml
server:
  port: 8080
  read_timeout: 10s
  write_timeout: 10s
  idle_timeout: 60s

shared_base:
  # P0 阶段所有能力启用（使用 Noop 实现）
  enable_capabilities: true
  enable_idempotency: true
  enable_audit: true
  enable_budget: true
  enable_meter: true
  enable_policy: true
  enable_timebase: true
  
  # 部署上下文
  region: us-east-1
  tenant_id: demo-tenant

logging:
  level: info
  format: json
```

### 环境变量覆盖

可通过环境变量覆盖配置：

```bash
export SERVER_PORT=9090
export SHARED_BASE_REGION=eu-west-1
export SHARED_BASE_TENANT_ID=my-tenant

go run main.go
```

---

## 开发指南

### 添加新端点

1. 在 `handlers/` 下创建新文件（如 `myhandler.go`）
2. 实现 Handler 函数，接收 `*facade.SharedBase` 参数
3. 在 `main.go` 中注册路由

**示例**：

```go
// handlers/myhandler.go
package handlers

import (
    "net/http"
    "goqik-os-shared-base/core/qapi"
    "goqik-os-shared-base/facade"
)

func MyHandler(sb *facade.SharedBase) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 使用 SharedBase 的能力
        caps, _ := sb.GetCapabilities(r.Context())
        
        // 构造响应
        response := qapi.OK(map[string]interface{}{
            "message": "My custom endpoint",
            "enabled_features": caps.Features,
        })
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(response)
    }
}
```

```go
// main.go
mux.HandleFunc("/my-endpoint", handlers.MyHandler(sb))
```

### 错误处理最佳实践

所有响应必须使用 `qapi.OK()` 或 `qapi.Fail()` 包装：

```go
// 成功响应
response := qapi.OK(data)

// 错误响应
err := qapi.NewError("BUSINESS_ERROR", "Operation failed", 400)
response := qapi.Fail(err)
```

### 日志规范

使用结构化日志记录关键信息：

```go
log.Printf("[INFO] trace_id=%s tenant_id=%s operation=%s status=%s duration=%dms",
    traceID, tenantID, "charge", "success", durationMs)
```

---

## 生产就绪清单

在生产环境部署前，需要完成以下升级：

### ✅ P0 → P1 升级

- [ ] 将 Idempotency 从 Noop 升级到 Redis 实现
- [ ] 将 Audit 从 Noop 升级到 Kafka + WORM 实现
- [ ] 将 Budget 从 Noop 升级到 Wallet 适配器
- [ ] 将 Meter 从 Noop 升级到 UsageBilling 适配器
- [ ] 将 Policy 从 Noop 升级到真实策略模板管理
- [ ] 将 Timebase 从 Noop 升级到 NTP 同步 + KMS 密钥管理

### ✅ 运维配置

- [ ] 配置 Prometheus 指标采集
- [ ] 配置日志聚合（如 ELK）
- [ ] 配置告警规则（延迟、错误率、降级事件）
- [ ] 配置 Kubernetes Probes（使用 `/_health` 和 `/_ready`）

### ✅ 安全加固

- [ ] 启用 TLS（HTTPS）
- [ ] 配置 API 认证（JWT/OAuth2）
- [ ] 启用请求速率限制
- [ ] 配置 CORS 策略

---

## 常见问题

### Q1: 为什么 Idempotency 在 P0 阶段无效？

**A**: P0 使用 Noop 实现，永远返回 `DecisionAccept`。这是为了在 Redis 等依赖未就绪时不阻断开发。代码结构已经为生产就绪，只需在 P1 替换为 Redis 实现即可。

### Q2: Audit 事件去哪了？

**A**: P0 阶段审计事件被静默丢弃（Noop 行为）。真实场景中会写入 Outbox 缓冲，然后异步同步到 WORM 存储（保存 ≥7 年）。

### Q3: Budget 和 Meter 如何结算？

**A**: P0 阶段：
- `HoldBudget()` 返回 `mock-hold-id`，不调用真实 Wallet
- `SubmitMeter()` 返回 `pending_settle`，不结算真实账单

P1 阶段：
- `HoldBudget()` 调用 Wallet.Hold 冻结资金
- `SubmitMeter()` 调用 Wallet.Settle 结算，并写入 UsageBilling 对账

### Q4: 如何验证代码正确性？

**A**: 运行端到端测试：

```bash
# 1. 启动服务
go run main.go

# 2. 在另一个终端运行测试脚本
./test_all_endpoints.sh

# 3. 查看日志，确认所有调用成功
```

### Q5: 如何调试中间件？

**A**: 在 `main.go` 中启用详细日志：

```go
cfg := facade.Config{
    EnableIdempotency: true,
    // ... 其他配置
    LogLevel: "debug",  // 启用 DEBUG 级别日志
}
```

---

## 参考资料

- [ADR-001: Thin Core + Packs 架构设计](../../docs/adr/001-thin-core-plus-packs.md)
- [Q-API 3.3 标准](../../docs/Q-API_3.3_Standard.md)
- [Q-OS ABI v1 规范](../../docs/Q-OS_ABI_v1_Spec.md)
- [Facade API 文档](../../facade/README.md)

---

## 许可证

Apache License 2.0

---

**Demo Service v1.0** - Q-OS SharedBase P0 演示服务