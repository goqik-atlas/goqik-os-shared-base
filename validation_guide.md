# PowerShell 验证指南

## 📋 前置准备

### 1. 确保环境已安装
```powershell
# 检查 Go 版本 (需要 1.21+)
go version

# 检查 PowerShell 版本
$PSVersionTable.PSVersion
```

### 2. 项目结构
确保您的项目目录结构如下：
```
goqik-os-shared-base/
├── go.mod
├── core/
│   ├── abi/           # Layer 0 (必须先存在)
│   │   ├── errors.go
│   │   ├── capabilities.go
│   │   ├── audit.go
│   │   ├── usage.go
│   │   └── policy.go
│   ├── qapi/          # Layer 1 (刚生成的)
│   │   ├── headers.go
│   │   ├── meta.go
│   │   ├── errors.go
│   │   └── envelope.go
│   └── middleware/    # Layer 1 (刚生成的)
│       ├── tracing.go
│       ├── idempotency.go
│       └── envelope.go
```

---

## 🚀 快速验证 (3 分钟)

### 方法 1: 使用验证脚本 (推荐)

1. **保存验证脚本**
   - 从 Artifacts 下载 `PowerShell 验证脚本`
   - 保存为 `validate-layer1.ps1` 在项目根目录

2. **执行脚本**
   ```powershell
   # 如果遇到执行策略限制
   Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass

   # 运行验证
   .\validate-layer1.ps1
   ```

3. **查看结果**
   - 绿色 ✓ 表示通过
   - 红色 ✗ 表示失败
   - 黄色 ⚠ 表示警告

---

### 方法 2: 手动逐步验证

#### Step 1: 初始化模块 (如果还没有 go.mod)
```powershell
# 进入项目根目录
cd goqik-os-shared-base

# 初始化 Go 模块
go mod init goqik-os-shared-base

# 添加 UUID 依赖
go get github.com/google/uuid
```

#### Step 2: 下载依赖
```powershell
go mod download
go mod tidy
```

#### Step 3: 编译检查
```powershell
# 编译 core/qapi
go build .\core\qapi
if ($?) { Write-Host "✓ qapi 编译成功" -ForegroundColor Green }

# 编译 core/middleware
go build .\core\middleware
if ($?) { Write-Host "✓ middleware 编译成功" -ForegroundColor Green }

# 编译整个项目
go build .\...
if ($?) { Write-Host "✓ 全部编译成功" -ForegroundColor Green }
```

#### Step 4: 静态分析
```powershell
# 运行 go vet
go vet .\core\...
if ($?) { Write-Host "✓ go vet 通过" -ForegroundColor Green }

# 检查代码格式
go fmt .\core\...
```

#### Step 5: 查看依赖
```powershell
# 列出所有依赖
go list -m all

# 只看关键依赖
go list -m all | Select-String -Pattern "uuid|goqik"
```

---

## 🔍 详细验证项

### 1. ABI 依赖检查
```powershell
# 检查 errors.go 是否使用 ABI 常量
Select-String -Path "core\qapi\errors.go" -Pattern "abi\.ErrorCode"
Select-String -Path "core\qapi\errors.go" -Pattern "abi\.HTTPStatus"

# 检查 envelope.go 是否使用 ABI 类型
Select-String -Path "core\qapi\envelope.go" -Pattern "abi\.QapiEnvelope"

# 检查 meta.go 是否使用 ABI 类型
Select-String -Path "core\qapi\meta.go" -Pattern "abi\.QapiMeta"
```

### 2. 导入检查
```powershell
# 检查所有文件的导入语句
Get-ChildItem -Path "core\qapi\*.go" | ForEach-Object {
    Write-Host "`n$($_.Name):" -ForegroundColor Cyan
    Select-String -Path $_.FullName -Pattern 'import.*"goqik-os-shared-base/core/abi"'
}
```

### 3. 文件大小检查 (确保不是空文件)
```powershell
Get-ChildItem -Path "core\qapi\*.go","core\middleware\*.go" | ForEach-Object {
    $size = ($_.Length / 1KB).ToString("F2")
    Write-Host "$($_.Name): $size KB" -ForegroundColor $(if ($_.Length -gt 1KB) { "Green" } else { "Yellow" })
}
```

---

## ⚠️ 常见问题排查

### 问题 1: "找不到模块 goqik-os-shared-base/core/abi"
```powershell
# 解决方法：确认 go.mod 中模块名正确
Get-Content go.mod | Select-String "^module"

# 应该显示: module goqik-os-shared-base
# 如果不正确，编辑 go.mod 文件修改第一行
```

### 问题 2: "undefined: uuid"
```powershell
# 解决方法：安装 UUID 包
go get github.com/google/uuid
go mod tidy
```

### 问题 3: 编译错误 "package core/abi is not in GOROOT"
```powershell
# 检查 ABI 文件是否存在
Get-ChildItem -Path "core\abi" -Filter "*.go"

# 如果缺少 ABI 文件，需要先生成 Layer 0
```

### 问题 4: go.mod 不存在
```powershell
# 初始化模块
go mod init goqik-os-shared-base
```

---

## ✅ 验收标准

所有以下项目应该显示绿色 ✓：

- [ ] Go 环境已安装 (1.21+)
- [ ] 项目结构完整 (7 个 Layer 1 文件)
- [ ] ABI 文件存在 (5 个 Layer 0 文件)
- [ ] go.mod 配置正确
- [ ] UUID 依赖已安装
- [ ] 所有文件使用 ABI 类型和常量
- [ ] core/qapi 编译成功
- [ ] core/middleware 编译成功
- [ ] go vet 检查通过
- [ ] 代码格式正确
- [ ] 依赖仅限标准库 + UUID

---

## 🎯 成功输出示例

```
==================================
Q-OS Layer 1 代码验证开始
==================================

[1/7] 检查 Go 环境...
✓ Go 已安装: go version go1.21.5 windows/amd64

[2/7] 检查项目结构...
✓ 目录存在: core\abi
✓ 目录存在: core\qapi
✓ 目录存在: core\middleware
✓ 文件存在: core\qapi\headers.go
✓ 文件存在: core\qapi\meta.go
...

[5/7] 编译检查...
✓ core/qapi 编译成功
✓ core/middleware 编译成功
✓ 整个项目编译成功

[7/7] 分析依赖关系...
✓ 依赖检查通过 (仅标准库 + UUID)

==================================
验证总结
==================================

🎉 Layer 1 代码验证完全通过！
```

---

## 📞 需要帮助？

如果验证过程中遇到任何错误，请：
1. 复制完整的错误信息
2. 检查上面的"常见问题排查"部分
3. 确认 Layer 0 (ABI) 已生成
4. 重新运行验证脚本查看详细信息
