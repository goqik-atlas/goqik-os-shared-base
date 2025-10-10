# ============================================================
# Q-OS Layer 1 代码验证脚本 (PowerShell)
# ============================================================
# 用途：验证 Layer 1 代码生成的正确性
# 兼容：Windows PowerShell 5.1+ / PowerShell Core 7+
# ============================================================

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Q-OS Layer 1 代码验证开始" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""

# 设置错误处理
$ErrorActionPreference = "Stop"

# ============================================================
# 第一步：环境检查
# ============================================================
Write-Host "[1/7] 检查 Go 环境..." -ForegroundColor Yellow

# 检查 Go 是否安装
try {
    $goVersion = go version
    Write-Host "✓ Go 已安装: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ 错误: 未找到 Go 命令，请先安装 Go 1.21+" -ForegroundColor Red
    exit 1
}

# 检查 Go 版本
$goVersionNumber = (go version) -replace '.*go([\d.]+).*', '$1'
if ([version]$goVersionNumber -lt [version]"1.21") {
    Write-Host "✗ 错误: Go 版本过低 ($goVersionNumber)，需要 1.21+" -ForegroundColor Red
    exit 1
}

Write-Host ""

# ============================================================
# 第二步：项目结构检查
# ============================================================
Write-Host "[2/7] 检查项目结构..." -ForegroundColor Yellow

# 检查必需的目录
$requiredDirs = @(
    "core\abi",
    "core\qapi",
    "core\middleware"
)

foreach ($dir in $requiredDirs) {
    if (Test-Path $dir) {
        Write-Host "✓ 目录存在: $dir" -ForegroundColor Green
    } else {
        Write-Host "✗ 缺失目录: $dir" -ForegroundColor Red
        exit 1
    }
}

# 检查 Layer 1 必需文件
$requiredFiles = @(
    "core\qapi\headers.go",
    "core\qapi\meta.go",
    "core\qapi\errors.go",
    "core\qapi\envelope.go",
    "core\middleware\tracing.go",
    "core\middleware\idempotency.go",
    "core\middleware\envelope.go"
)

foreach ($file in $requiredFiles) {
    if (Test-Path $file) {
        Write-Host "✓ 文件存在: $file" -ForegroundColor Green
    } else {
        Write-Host "✗ 缺失文件: $file" -ForegroundColor Red
        exit 1
    }
}

# 检查 Layer 0 (ABI) 文件
$abiFiles = @(
    "core\abi\errors.go",
    "core\abi\capabilities.go",
    "core\abi\audit.go",
    "core\abi\usage.go",
    "core\abi\policy.go"
)

foreach ($file in $abiFiles) {
    if (Test-Path $file) {
        Write-Host "✓ ABI 文件存在: $file" -ForegroundColor Green
    } else {
        Write-Host "✗ 缺失 ABI 文件: $file (需要先生成 Layer 0)" -ForegroundColor Red
        exit 1
    }
}

Write-Host ""

# ============================================================
# 第三步：go.mod 检查
# ============================================================
Write-Host "[3/7] 检查 go.mod 配置..." -ForegroundColor Yellow

if (Test-Path "go.mod") {
    $goModContent = Get-Content "go.mod" -Raw
    
    # 检查模块名
    if ($goModContent -match "module\s+goqik-os-shared-base") {
        Write-Host "✓ 模块名正确: goqik-os-shared-base" -ForegroundColor Green
    } else {
        Write-Host "✗ 错误: go.mod 中模块名不正确" -ForegroundColor Red
        Write-Host "  应该是: module goqik-os-shared-base" -ForegroundColor Yellow
        exit 1
    }
    
    # 检查 Go 版本
    if ($goModContent -match "go\s+1\.2[1-9]") {
        Write-Host "✓ Go 版本声明正确 (1.21+)" -ForegroundColor Green
    } else {
        Write-Host "⚠ 警告: go.mod 中 Go 版本可能过低" -ForegroundColor Yellow
    }
    
    # 检查 UUID 依赖
    if ($goModContent -match "github\.com/google/uuid") {
        Write-Host "✓ UUID 依赖已添加" -ForegroundColor Green
    } else {
        Write-Host "⚠ 警告: 缺少 github.com/google/uuid 依赖" -ForegroundColor Yellow
        Write-Host "  执行: go get github.com/google/uuid" -ForegroundColor Yellow
    }
} else {
    Write-Host "✗ 错误: 未找到 go.mod 文件" -ForegroundColor Red
    Write-Host "  执行: go mod init goqik-os-shared-base" -ForegroundColor Yellow
    exit 1
}

Write-Host ""

# ============================================================
# 第四步：ABI 使用验证
# ============================================================
Write-Host "[4/7] 验证 ABI 类型和常量使用..." -ForegroundColor Yellow

# 检查 errors.go 使用 ABI 常量
$errorsContent = Get-Content "core\qapi\errors.go" -Raw

$abiChecks = @{
    "abi.QapiError" = "使用 abi.QapiError 类型"
    "abi.ErrorCodeUnauthorized" = "使用 ErrorCode 常量"
    "abi.HTTPStatusUnauthorized" = "使用 HTTPStatus 常量"
}

foreach ($pattern in $abiChecks.Keys) {
    if ($errorsContent -match [regex]::Escape($pattern)) {
        Write-Host "✓ $($abiChecks[$pattern]): $pattern" -ForegroundColor Green
    } else {
        Write-Host "✗ 未使用 $pattern" -ForegroundColor Red
        exit 1
    }
}

# 检查 envelope.go 使用 ABI 类型
$envelopeContent = Get-Content "core\qapi\envelope.go" -Raw
if ($envelopeContent -match "abi\.QapiEnvelope") {
    Write-Host "✓ envelope.go 使用 abi.QapiEnvelope" -ForegroundColor Green
} else {
    Write-Host "✗ envelope.go 未使用 abi.QapiEnvelope" -ForegroundColor Red
    exit 1
}

# 检查 meta.go 使用 ABI 类型
$metaContent = Get-Content "core\qapi\meta.go" -Raw
if ($metaContent -match "abi\.QapiMeta") {
    Write-Host "✓ meta.go 使用 abi.QapiMeta" -ForegroundColor Green
} else {
    Write-Host "✗ meta.go 未使用 abi.QapiMeta" -ForegroundColor Red
    exit 1
}

Write-Host ""

# ============================================================
# 第五步：编译检查
# ============================================================
Write-Host "[5/7] 编译检查..." -ForegroundColor Yellow

# 下载依赖
Write-Host "正在下载依赖..." -ForegroundColor Cyan
go mod download
if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ 依赖下载失败" -ForegroundColor Red
    exit 1
}
Write-Host "✓ 依赖下载完成" -ForegroundColor Green

# 编译 core/qapi
Write-Host "正在编译 core/qapi..." -ForegroundColor Cyan
go build .\core\qapi
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ core/qapi 编译成功" -ForegroundColor Green
} else {
    Write-Host "✗ core/qapi 编译失败" -ForegroundColor Red
    exit 1
}

# 编译 core/middleware
Write-Host "正在编译 core/middleware..." -ForegroundColor Cyan
go build .\core\middleware
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ core/middleware 编译成功" -ForegroundColor Green
} else {
    Write-Host "✗ core/middleware 编译失败" -ForegroundColor Red
    exit 1
}

# 编译整个项目
Write-Host "正在编译整个项目..." -ForegroundColor Cyan
go build .\...
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ 整个项目编译成功" -ForegroundColor Green
} else {
    Write-Host "✗ 项目编译失败" -ForegroundColor Red
    exit 1
}

Write-Host ""

# ============================================================
# 第六步：静态分析
# ============================================================
Write-Host "[6/7] 运行静态分析..." -ForegroundColor Yellow

# go vet
Write-Host "正在运行 go vet..." -ForegroundColor Cyan
go vet .\core\...
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ go vet 检查通过" -ForegroundColor Green
} else {
    Write-Host "✗ go vet 发现问题" -ForegroundColor Red
    exit 1
}

# go fmt 检查
Write-Host "正在检查代码格式..." -ForegroundColor Cyan
$unformattedFiles = go fmt .\core\...
if ($unformattedFiles) {
    Write-Host "⚠ 以下文件需要格式化:" -ForegroundColor Yellow
    $unformattedFiles | ForEach-Object { Write-Host "  $_" -ForegroundColor Yellow }
} else {
    Write-Host "✓ 代码格式检查通过" -ForegroundColor Green
}

Write-Host ""

# ============================================================
# 第七步：依赖分析
# ============================================================
Write-Host "[7/7] 分析依赖关系..." -ForegroundColor Yellow

# 列出所有依赖
Write-Host "项目依赖列表:" -ForegroundColor Cyan
go list -m all | Select-String -Pattern "goqik|uuid" | ForEach-Object {
    Write-Host "  $_" -ForegroundColor Gray
}

# 检查是否有意外的第三方依赖
$allDeps = go list -m all
$unexpectedDeps = $allDeps | Where-Object { 
    $_ -notmatch "goqik-os-shared-base" -and 
    $_ -notmatch "github.com/google/uuid" -and
    $_ -notmatch "^std" -and
    $_ -ne ""
}

if ($unexpectedDeps) {
    Write-Host "⚠ 警告: 发现意外的第三方依赖:" -ForegroundColor Yellow
    $unexpectedDeps | ForEach-Object { 
        Write-Host "  $_" -ForegroundColor Yellow 
    }
} else {
    Write-Host "✓ 依赖检查通过 (仅标准库 + UUID)" -ForegroundColor Green
}

Write-Host ""

# ============================================================
# 验证总结
# ============================================================
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "验证总结" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "✓ 环境检查通过" -ForegroundColor Green
Write-Host "✓ 项目结构正确" -ForegroundColor Green
Write-Host "✓ ABI 依赖正确" -ForegroundColor Green
Write-Host "✓ 编译成功" -ForegroundColor Green
Write-Host "✓ 静态分析通过" -ForegroundColor Green
Write-Host "✓ 依赖关系正确" -ForegroundColor Green
Write-Host ""
Write-Host "🎉 Layer 1 代码验证完全通过！" -ForegroundColor Green
Write-Host ""

# ============================================================
# 额外信息
# ============================================================
Write-Host "下一步建议:" -ForegroundColor Cyan
Write-Host "1. 运行测试: go test .\core\... -v" -ForegroundColor White
Write-Host "2. 生成 Packs: packs/idempotency, packs/audit, 等" -ForegroundColor White
Write-Host "3. 生成 Facade: facade/base.go" -ForegroundColor White
Write-Host "4. 创建示例: examples/min-server" -ForegroundColor White
Write-Host ""
