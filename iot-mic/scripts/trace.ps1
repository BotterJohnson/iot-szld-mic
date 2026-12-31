# 仓库根目录执行 pwsh -File ./iot-mic/scripts/trace.ps1 -TraceId <完整追踪号>。
param([string]$TraceId)

# Get-TraceCatalog 一次加载北京时区和契约白名单，不采信日志里的任意路径或错误描述。
function Get-TraceCatalog {
    try {
        $zone = [TimeZoneInfo]::FindSystemTimeZoneById('Asia/Shanghai')
    } catch [TimeZoneNotFoundException] {
        # 兼容只提供 Windows 时区标识的运行环境。
        $zone = [TimeZoneInfo]::FindSystemTimeZoneById('China Standard Time')
    }
    $routes = [Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    # 网关对文档和未知路径统一记为 /fallback，不记录真实地址。
    foreach ($method in 'GET','POST','PUT','DELETE','PATCH','HEAD','OPTIONS','TRACE','CONNECT','OTHER') {
        [void]$routes.Add("$method /fallback")
    }
    foreach ($file in Get-ChildItem -LiteralPath "$PSScriptRoot/../api/desc" -Filter '*.api' -File -Recurse) {
        foreach ($line in Get-Content -LiteralPath $file.FullName) {
            if ($line -cmatch '^\s*(get|post|put|patch|delete)\s+(/[a-zA-Z0-9:/_-]+)\s') {
                [void]$routes.Add($Matches[1].ToUpperInvariant() + ' ' + $Matches[2])
            }
        }
    }
    $methods = [Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    foreach ($service in 'identity','device','rhythm','platform','integration') {
        $class = ''
        foreach ($line in Get-Content -LiteralPath "$PSScriptRoot/../rpc/$service/$service.proto") {
            if ($line -cmatch '^\s*service\s+([A-Za-z0-9_]+)\s*\{') { $class = $Matches[1] }
            if ($class -and $line -cmatch '^\s*rpc\s+([A-Za-z0-9_]+)\s*\(') {
                [void]$methods.Add("/$service.$class/$($Matches[1])")
            }
        }
    }
    $reasons = [Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    foreach ($file in Get-ChildItem -LiteralPath "$PSScriptRoot/../internal/errtrace" -Filter '*.go' -File) {
        if ($file.Name -like '*_test.go') { continue }
        foreach ($line in Get-Content -LiteralPath $file.FullName) {
            if ($line -cmatch '^\s*\w+\s+Reason\s*=\s*"([a-z][a-z0-9_]+)"\s*$') {
                [void]$reasons.Add($Matches[1])
            }
        }
    }
    $codes = 'OK','Canceled','Unknown','InvalidArgument','DeadlineExceeded','NotFound','AlreadyExists',
        'PermissionDenied','ResourceExhausted','FailedPrecondition','Aborted','OutOfRange','Unimplemented',
        'Internal','Unavailable','DataLoss','Unauthenticated'
    return @{ Routes = $routes; Methods = $methods; Reasons = $reasons; Codes = $codes; TimeZone = $zone }
}

# Format-TraceEvent 只投影白名单字符串和数值，旧访问日志仅展示已知契约和状态。
function Format-TraceEvent($Row, $Catalog) {
    if ($Row.event -is [string] -and $Row.event -cmatch '\Ahttp_access\z') {
        $parts = @('http_access')
        if ($Row.method -is [string] -and $Row.route -is [string] -and
            $Catalog.Routes.Contains("$($Row.method) $($Row.route)")) {
            $parts += "$($Row.method) $($Row.route)"
        }
        if ($Row.httpStatus -is [long] -and $Row.httpStatus -ge 100 -and $Row.httpStatus -lt 600) {
            $parts += $Row.httpStatus
        }
    } elseif ($Row.content -is [string] -and $Row.content -cmatch '\Arpc_(server|client)\z') {
        $parts = @($Row.content)
    } elseif ($Row.content -is [string] -and $Row.content -cmatch '\A管理端访问\z' -and $Row.audit -is [Collections.IDictionary]) {
        return '管理端审计'
    } elseif ($Row.content -is [string] -and $Row.content -cmatch '\A\[HTTP\] ([A-Z]+ /[a-zA-Z0-9:/_-]+) ([1-5][0-9]{2})\z' -and
        $Catalog.Routes.Contains($Matches[1])) {
        return "旧日志 $($Matches[1]) $($Matches[2])，未记录结构化原因"
    } else {
        return '其他记录，未记录结构化原因'
    }
    if ($Row.rpcMethod -is [string] -and $Catalog.Methods.Contains($Row.rpcMethod)) { $parts += $Row.rpcMethod }
    if ($Row.rpcCode -is [string] -and $Catalog.Codes.Contains($Row.rpcCode)) { $parts += $Row.rpcCode }
    if ($Row.durationMs -is [long] -and $Row.durationMs -ge 0) { $parts += "$($Row.durationMs)ms" }
    if ($Row.reason -is [string] -and $Catalog.Reasons.Contains($Row.reason)) { $parts += "reason=$($Row.reason)" }
    if ($Row.detail -is [Collections.IDictionary]) {
        $format = $Row.detail.format
        if ($format -is [string] -and $format -cmatch '\A(image/)?(jpeg|png|webp)\z') { $parts += "format=$format" }
        foreach ($key in 'contentBytes','width','height','pixels','maxBytes','maxSide','maxPixels','expectedBytes') {
            $value = $Row.detail[$key]
            if ($value -is [long] -and $value -ge 0) { $parts += "$key=$value" }
        }
    }
    return $parts -join ' '
}

# Read-TraceRows 只接受顶层追踪号完全相等的 JSON 对象，不把原文或解析异常传给终端。
function Read-TraceRows([IO.Stream]$Stream, [string]$Service, [string]$TraceId, [switch]$Compressed, $Catalog = (Get-TraceCatalog)) {
    if ($Compressed) {
        $Stream = [IO.Compression.GZipStream]::new($Stream, [IO.Compression.CompressionMode]::Decompress)
    }
    $reader = [IO.StreamReader]::new($Stream)
    try {
        while ($null -ne ($line = $reader.ReadLine())) {
            if (!$line.Contains($TraceId, [StringComparison]::OrdinalIgnoreCase)) { continue }
            try {
                $row = ConvertFrom-Json -InputObject $line -AsHashtable -NoEnumerate -ErrorAction Stop
                if ($row -isnot [Collections.IDictionary] -or $row.trace -isnot [string] -or
                    ![string]::Equals($row.trace, $TraceId, [StringComparison]::OrdinalIgnoreCase)) { continue }
                $time = [DateTimeOffset]$row['@timestamp']
            } catch { continue }
            # 按日志自带的偏移还原瞬间，再统一显示北京时间，避免新日志重复加八小时。
            $beijing = [TimeZoneInfo]::ConvertTime($time, $Catalog.TimeZone)
            [pscustomobject]@{ Time = $beijing; Service = $Service; Summary = Format-TraceEvent $row $Catalog }
        }
    } finally {
        $reader.Dispose()
    }
}

# Find-TraceRows 仅扫描六个服务的本机日志和 go-zero 按大小轮转的备份。
function Find-TraceRows([string]$TraceId) {
    $root = Join-Path $PSScriptRoot '../logs'
    $catalog = Get-TraceCatalog
    foreach ($service in 'gateway','identity','device','rhythm','platform','integration') {
        $dir = Join-Path $root $service
        if (!(Test-Path -LiteralPath $dir -PathType Container)) { continue }
        foreach ($file in Get-ChildItem -LiteralPath $dir -File) {
            if ($file.Name -cnotmatch '^(access|error|slow|severe)(-\d{4}-\d\d-\d\dT[\d:.+Z-]+)?\.log(\.gz)?$' -or $file.LinkType) { continue }
            $stream = [IO.File]::Open($file.FullName, 'Open', 'Read', 'ReadWrite, Delete')
            try {
                Read-TraceRows $stream $service $TraceId -Compressed:($file.Extension -eq '.gz') -Catalog $catalog
            } finally {
                $stream.Dispose()
            }
        }
    }
}

# 测试点载入时仅定义函数，不查询本机日志。
if ($MyInvocation.InvocationName -eq '.') { return }
$ErrorActionPreference = 'Stop'
if ($TraceId -cnotmatch '\A(?!0{32})[a-fA-F0-9]{32}\z') {
    Write-Output '请提供 32 位非全零的十六进制追踪号'
    exit 2
}
try {
    $rows = @(Find-TraceRows $TraceId | Sort-Object Time)
} catch {
    Write-Output '读取追踪日志失败，请检查本机日志目录及权限'
    exit 3
}
if (!$rows.Count) {
    Write-Output '在当前项目已保留的日志中未找到该追踪号'
    exit 1
}
foreach ($row in $rows) {
    Write-Output ("{0:yyyy-MM-dd HH:mm:ss.fff zzz} {1} {2}" -f $row.Time, $row.Service, $row.Summary)
}
exit 0
