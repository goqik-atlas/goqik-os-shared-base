<#
.SYNOPSIS
    验证 Q-OS ABI OpenAPI 契约文件是否符合 P0 规范

.DESCRIPTION
    检查 OpenAPI 3.1 契约文件是否满足以下要求：
    1. x-qapi-profile == "3.3"
    2. X-QAPI-Version 头部存在
    3. 所有 POST 端点标记 x-qapi-write.status == "disabled"
    4. 必需的请求头定义完整
    5. 时间字段使用 RFC3339 格式
    6. 所有端点包含 x-qapi-domain

.PARAMETER AbiFile
    OpenAPI YAML 文件路径

.PARAMETER Strict
    启用严格模式（检查更多可选项）

.EXAMPLE
    .\validate-abi.ps1 -AbiFile docs/api/abi-v1.yaml

.EXAMPLE
    .\validate-abi.ps1 -AbiFile docs/api/abi-v1.yaml -Strict

.NOTES
    依赖：powershell-yaml 模块
    安装：Install-Module -Name powershell-yaml -Scope CurrentUser
#>

[CmdletBinding()]
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [ValidateScript({ Test-Path $_ -PathType Leaf })]
    [string]$AbiFile,

    [Parameter(Mandatory = $false)]
    [switch]$Strict
)

# 设置错误处理
$ErrorActionPreference = "Stop"
$script:ExitCode = 0
$script:ErrorCount = 0
$script:WarningCount = 0

# ========================================
# 辅助函数
# ========================================

function Write-ColorOutput {
    param(
        [string]$Message,
        [string]$Type = "Info"
    )
    
    $color = switch ($Type) {
        "Success" { "Green" }
        "Error"   { "Red" }
        "Warning" { "Yellow" }
        "Info"    { "Cyan" }
        default   { "White" }
    }
    
    $prefix = switch ($Type) {
        "Success" { "✅" }
        "Error"   { "❌" }
        "Warning" { "⚠️ " }
        "Info"    { "ℹ️ " }
        default   { "" }
    }
    
    Write-Host "$prefix $Message" -ForegroundColor $color
}

function Add-Error {
    param([string]$Message)
    $script:ErrorCount++
    Write-ColorOutput -Message $Message -Type "Error"
}

function Add-Warning {
    param([string]$Message)
    $script:WarningCount++
    Write-ColorOutput -Message $Message -Type "Warning"
}

function Get-YamlValue {
    param(
        [object]$Document,
        [string]$Path
    )
    
    $parts = $Path -split '\.'
    $current = $Document
    
    foreach ($part in $parts) {
        if ($null -eq $current) { return $null }
        
        if ($current -is [hashtable] -or $current -is [System.Collections.Specialized.OrderedDictionary]) {
            $current = $current[$part]
        } elseif ($current -is [PSCustomObject]) {
            $current = $current.$part
        } else {
            return $null
        }
    }
    
    return $current
}

# ========================================
# 主验证逻辑
# ========================================

Write-ColorOutput "🚀 开始验证 ABI 契约文件: $AbiFile" -Type "Info"
Write-Host ""

# 检查 powershell-yaml 模块
if (-not (Get-Module -ListAvailable -Name powershell-yaml)) {
    Add-Error "缺少 powershell-yaml 模块"
    Write-Host "请运行: Install-Module -Name powershell-yaml -Scope CurrentUser"
    exit 1
}

Import-Module powershell-yaml

# 加载 YAML 文件
try {
    $yamlContent = Get-Content -Path $AbiFile -Raw
    $abi = ConvertFrom-Yaml -Yaml $yamlContent -Ordered
    Write-ColorOutput "YAML 文件加载成功" -Type "Success"
} catch {
    Add-Error "YAML 文件解析失败: $_"
    exit 1
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 1: 基础信息" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# 检查 1.1: openapi 版本
$openapiVersion = Get-YamlValue -Document $abi -Path "openapi"
if ($openapiVersion -ne "3.1.0") {
    Add-Error "openapi 版本必须为 3.1.0，当前为: $openapiVersion"
} else {
    Write-ColorOutput "openapi: $openapiVersion" -Type "Success"
}

# 检查 1.2: x-qapi-profile
$qapiProfile = Get-YamlValue -Document $abi -Path "info.x-qapi-profile"
if ($qapiProfile -ne "3.3") {
    Add-Error "info.x-qapi-profile 必须为 '3.3'，当前为: $qapiProfile"
} else {
    Write-ColorOutput "info.x-qapi-profile: $qapiProfile" -Type "Success"
}

# 检查 1.3: info.version
$abiVersion = Get-YamlValue -Document $abi -Path "info.version"
if ([string]::IsNullOrEmpty($abiVersion)) {
    Add-Error "info.version 缺失"
} else {
    Write-ColorOutput "info.version: $abiVersion" -Type "Success"
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 2: 必需请求头" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$requiredHeaders = @(
    "X-QAPI-Version",
    "X-Request-ID",
    "X-Trace-ID",
    "X-Tenant-ID"
)

$headers = Get-YamlValue -Document $abi -Path "components.headers"

foreach ($headerName in $requiredHeaders) {
    if ($null -eq $headers -or -not $headers.ContainsKey($headerName)) {
        Add-Error "缺少必需请求头: components.headers.$headerName"
    } else {
        Write-ColorOutput "找到请求头: $headerName" -Type "Success"
    }
}

# 检查 X-QAPI-Version 的 enum 值
$xQapiVersion = Get-YamlValue -Document $abi -Path "components.headers.X-QAPI-Version.schema.enum"
if ($null -eq $xQapiVersion -or $xQapiVersion -notcontains "3.3") {
    Add-Error "X-QAPI-Version.schema.enum 必须包含 '3.3'"
} else {
    Write-ColorOutput "X-QAPI-Version.schema.enum 包含 '3.3'" -Type "Success"
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 3: P0 写操作禁用标记" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$paths = Get-YamlValue -Document $abi -Path "paths"
$postEndpoints = @()

if ($null -ne $paths) {
    foreach ($pathKey in $paths.Keys) {
        $pathItem = $paths[$pathKey]
        
        if ($null -ne $pathItem -and $pathItem.ContainsKey("post")) {
            $postEndpoints += @{
                Path = $pathKey
                Operation = $pathItem["post"]
            }
        }
    }
}

Write-ColorOutput "找到 $($postEndpoints.Count) 个 POST 端点" -Type "Info"

foreach ($endpoint in $postEndpoints) {
    $path = $endpoint.Path
    $operation = $endpoint.Operation
    
    $writeStatus = Get-YamlValue -Document $operation -Path "x-qapi-write.status"
    
    if ($writeStatus -ne "disabled") {
        Add-Error "POST $path 缺少 x-qapi-write.status='disabled' 标记"
    } else {
        Write-ColorOutput "POST $path 已标记为 disabled" -Type "Success"
    }
    
    # 检查是否有 403 响应
    $responses = Get-YamlValue -Document $operation -Path "responses"
    if ($null -eq $responses -or -not $responses.ContainsKey("403")) {
        Add-Error "POST $path 缺少 403 响应定义"
    } else {
        Write-ColorOutput "POST $path 包含 403 响应" -Type "Success"
    }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 4: x-qapi-domain 标记" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$allEndpoints = @()

if ($null -ne $paths) {
    foreach ($pathKey in $paths.Keys) {
        $pathItem = $paths[$pathKey]
        
        foreach ($method in @("get", "post", "put", "delete", "patch")) {
            if ($null -ne $pathItem -and $pathItem.ContainsKey($method)) {
                $allEndpoints += @{
                    Path = $pathKey
                    Method = $method.ToUpper()
                    Operation = $pathItem[$method]
                }
            }
        }
    }
}

Write-ColorOutput "检查 $($allEndpoints.Count) 个端点" -Type "Info"

foreach ($endpoint in $allEndpoints) {
    $path = $endpoint.Path
    $method = $endpoint.Method
    $operation = $endpoint.Operation
    
    # 跳过健康检查端点
    if ($path -match "^/_health|^/_ready") {
        continue
    }
    
    $domain = Get-YamlValue -Document $operation -Path "x-qapi-domain"
    
    if ([string]::IsNullOrEmpty($domain)) {
        Add-Error "$method $path 缺少 x-qapi-domain 标记"
    } else {
        if ($domain -notmatch "^os\.") {
            Add-Warning "$method $path 的 x-qapi-domain 不以 'os.' 开头: $domain"
        } else {
            Write-ColorOutput "$method $path → $domain" -Type "Success"
        }
    }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 5: 时间字段格式（严格模式）" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

if ($Strict) {
    $schemas = Get-YamlValue -Document $abi -Path "components.schemas"
    $dateTimeFields = @()
    
    if ($null -ne $schemas) {
        foreach ($schemaName in $schemas.Keys) {
            $schema = $schemas[$schemaName]
            
            if ($null -ne $schema -and $schema.ContainsKey("properties")) {
                $properties = $schema["properties"]
                
                foreach ($propName in $properties.Keys) {
                    $prop = $properties[$propName]
                    
                    if ($null -ne $prop -and $prop.ContainsKey("format") -and $prop["format"] -eq "date-time") {
                        $dateTimeFields += @{
                            Schema = $schemaName
                            Field = $propName
                            Type = $prop["type"]
                        }
                        
                        # 检查 description 是否提到 RFC3339
                        $description = $prop["description"]
                        if ([string]::IsNullOrEmpty($description) -or $description -notmatch "RFC3339") {
                            Add-Warning "$schemaName.$propName 的 description 未提及 RFC3339 格式"
                        }
                    }
                }
            }
        }
    }
    
    Write-ColorOutput "找到 $($dateTimeFields.Count) 个时间字段" -Type "Info"
    
    foreach ($field in $dateTimeFields) {
        if ($field.Type -ne "string") {
            Add-Error "$($field.Schema).$($field.Field) 的 type 应为 'string'，当前为: $($field.Type)"
        } else {
            Write-ColorOutput "$($field.Schema).$($field.Field) 格式正确" -Type "Success"
        }
    }
} else {
    Write-ColorOutput "跳过（使用 -Strict 启用）" -Type "Info"
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 6: QapiEnvelope 结构" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$qapiEnvelope = Get-YamlValue -Document $abi -Path "components.schemas.QapiEnvelope"

if ($null -eq $qapiEnvelope) {
    Add-Error "缺少 components.schemas.QapiEnvelope 定义"
} else {
    $required = $qapiEnvelope["required"]
    
    if ($null -eq $required -or $required -notcontains "data" -or $required -notcontains "meta") {
        Add-Error "QapiEnvelope.required 必须包含 'data' 和 'meta'"
    } else {
        Write-ColorOutput "QapiEnvelope 结构正确" -Type "Success"
    }
}

# 检查 QapiError
$qapiError = Get-YamlValue -Document $abi -Path "components.schemas.QapiError"

if ($null -eq $qapiError) {
    Add-Error "缺少 components.schemas.QapiError 定义"
} else {
    $required = $qapiError["required"]
    $expectedFields = @("code", "message_key", "http_status")
    
    $missing = $expectedFields | Where-Object { $required -notcontains $_ }
    
    if ($missing.Count -gt 0) {
        Add-Error "QapiError.required 缺少字段: $($missing -join ', ')"
    } else {
        Write-ColorOutput "QapiError 结构正确" -Type "Success"
    }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "检查 7: 核心端点存在性" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$coreEndpoints = @(
    @{ Path = "/hk/capabilities"; Method = "get" },
    @{ Path = "/idempotency/check"; Method = "post" },
    @{ Path = "/audit/events"; Method = "post" },
    @{ Path = "/budget/hold"; Method = "post" },
    @{ Path = "/meter/submit"; Method = "post" },
    @{ Path = "/policy/bundle"; Method = "get" },
    @{ Path = "/timebase/now"; Method = "get" }
)

foreach ($coreEndpoint in $coreEndpoints) {
    $path = $coreEndpoint.Path
    $method = $coreEndpoint.Method
    
    $pathItem = Get-YamlValue -Document $abi -Path "paths.$path"
    
    if ($null -eq $pathItem -or -not $pathItem.ContainsKey($method)) {
        Add-Error "缺少核心端点: $($method.ToUpper()) $path"
    } else {
        Write-ColorOutput "找到核心端点: $($method.ToUpper()) $path" -Type "Success"
    }
}

# ========================================
# 输出总结
# ========================================

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "验证总结" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

Write-Host "文件: $AbiFile" -ForegroundColor White
Write-Host "错误: $script:ErrorCount" -ForegroundColor $(if ($script:ErrorCount -eq 0) { "Green" } else { "Red" })
Write-Host "警告: $script:WarningCount" -ForegroundColor $(if ($script:WarningCount -eq 0) { "Green" } else { "Yellow" })

Write-Host ""

if ($script:ErrorCount -eq 0) {
    Write-ColorOutput "✅ ABI 契约校验通过！" -Type "Success"
    exit 0
} else {
    Write-ColorOutput "❌ ABI 契约校验失败，请修复上述错误" -Type "Error"
    exit 1
}