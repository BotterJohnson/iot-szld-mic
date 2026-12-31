# 仅使用内存合成日志和随机不存在的编号，不改动本机日志或启动任何服务。
$ErrorActionPreference = 'Stop'
$entry = Join-Path $PSScriptRoot 'trace.ps1'

# Test-TraceInput 通过脚本入口检查非法编号的拒绝、未匹配提示及退出码。
function Test-TraceInput {
    $id = [guid]::NewGuid().ToString('N')
    foreach ($invalid in @('', ('0' * 32), $id.Substring(0, 31), "g$id", "$id`n", "secret;$id")) {
        $result = & $entry -TraceId $invalid 2>&1
        if ($LASTEXITCODE -ne 2 -or ($result -join '') -match 'secret') {
            throw '非法编号必须直接拒绝且不得回显输入'
        }
    }
    $result = & $entry -TraceId $id.ToUpperInvariant() 2>&1
    if ($LASTEXITCODE -ne 1 -or ($result -join '') -notmatch '未找到') {
        throw '有效编号未命中时必须明确说明'
    }
}

# Test-TraceHistory 旧日志只允许识别固定 HTTP 模板和状态，不据此猜测具体原因。
function Test-TraceHistory {
    $id = 'f00df00df00df00df00df00df00df00d'
    $lines = @'
{"trace":"f00df00df00df00df00df00df00df00d","content":"secret
{"@timestamp":"2026-01-02T03:04:05Z","trace":"f00df00df00df00df00df00df00df00d0","content":"secret"}
{"@timestamp":"2026-01-02T03:04:06Z","other":{"trace":"f00df00df00df00df00df00df00df00d"}}
{"@timestamp":"2026-01-02T03:04:07Z","trace":"F00DF00DF00DF00DF00DF00DF00DF00D","content":"[HTTP] POST /api/v1/account/avatar 400","password":"secret","request":"secret"}
{"@timestamp":"2026-01-02T03:04:08Z","trace":"f00df00df00df00df00df00df00df00d","content":"[HTTP] GET /api/v1/account/me?secret 200","reason":"secret"}
{"@timestamp":"2026-01-02T03:04:09Z","trace":"f00df00df00df00df00df00df00df00d","content":"管理端访问","audit":{"actorId":"secret","target":"secret"}}
'@
    $stream = [IO.MemoryStream]::new([Text.Encoding]::UTF8.GetBytes($lines))
    $rows = @(Read-TraceRows $stream 'gateway' $id)
    $output = $rows | ConvertTo-Json -Depth 5
    if ($rows.Count -ne 3 -or $output -match 'secret' -or $output -notmatch 'POST /api/v1/account/avatar 400' -or
        $output -notmatch '旧日志' -or $rows[2].Summary -ne '管理端审计') {
        throw '坏行、嵌套字段、旧日志脱敏或精确追踪匹配不符合预期'
    }
}

# Test-TraceEvents 用内存压缩日志验证跨服务事件、字段白名单和混入请求值的拒绝。
function Test-TraceEvents {
    $id = '0123456789abcdef0123456789abcdef'
    $lines = @'
{"@timestamp":"2026-01-02T03:04:07Z","trace":"0123456789abcdef0123456789abcdef","content":"[HTTP] POST /api/v1/account/avatar 400","event":"http_access","service":"secret","method":"POST","route":"/api/v1/account/avatar","httpStatus":400,"durationMs":15,"reason":"avatar_side_limit","request":"secret","cookie":"secret","error":"secret"}
{"@timestamp":"2026-01-02T03:04:06Z","trace":"0123456789abcdef0123456789abcdef","content":"rpc_client","rpcMethod":"/platform.Platform/StoreAvatar","rpcCode":"InvalidArgument","reason":"rpc_invalid_argument","durationMs":3,"password":"secret"}
{"@timestamp":"2026-01-02T03:04:05Z","trace":"0123456789abcdef0123456789abcdef","content":"rpc_server","rpcMethod":"/platform.Platform/StoreAvatar","rpcCode":"InvalidArgument","reason":"avatar_side_limit","detail":{"width":5000,"height":512,"maxSide":4096,"format":"jpeg","contentBytes":40000,"token":"secret","filename":"secret"}}
{"@timestamp":"2026-01-02T03:04:04Z","trace":"0123456789abcdef0123456789abcdef","content":"secret","event":"http_access","route":"/api/v1/secret","method":"POST","httpStatus":"secret","reason":"secret","rpcMethod":"/platform.Platform/Secret","rpcCode":"secret","durationMs":"secret","detail":{"format":"secret","width":"secret","pixels":["secret"]}}
{"@timestamp":"2026-01-02T03:04:08Z","trace":"0123456789abcdef0123456789abcdef","event":"http_access","route":"/fallback","method":"OTHER","httpStatus":404,"reason":"gateway_not_found"}
'@
    $stream = [IO.MemoryStream]::new()
    $gzip = [IO.Compression.GZipStream]::new($stream, [IO.Compression.CompressionMode]::Compress, $true)
    $gzip.Write([Text.Encoding]::UTF8.GetBytes($lines))
    $gzip.Dispose()
    $stream.Position = 0
    $rows = @(Read-TraceRows $stream 'platform' $id -Compressed | Sort-Object Time)
    $output = $rows | ConvertTo-Json -Depth 5
    if ($output -match 'secret' -or $rows.Count -ne 5 -or
        $rows[1].Summary -notmatch 'rpc_server.*avatar_side_limit.*width=5000.*maxSide=4096' -or
        $rows[1].Summary -notmatch 'format=jpeg' -or $rows[1].Summary -notmatch 'contentBytes=40000' -or
        $rows[2].Summary -notmatch 'rpc_client.*/platform.Platform/StoreAvatar.*InvalidArgument' -or
        $rows[3].Summary -notmatch 'http_access.*POST /api/v1/account/avatar.*400.*15ms' -or
        $rows[4].Summary -notmatch 'OTHER /fallback 404.*gateway_not_found') {
        throw '压缩日志事件未正确筛选、排序或脱敏'
    }
}

# Test-TraceBeijingTime 验证同一时刻的 UTC 旧日志和东八区新日志跨年后都只转换一次。
function Test-TraceBeijingTime {
    $id = '0123456789abcdef0123456789abcdef'
    $lines = @'
{"@timestamp":"2026-12-31T16:00:00.123Z","trace":"0123456789abcdef0123456789abcdef","content":"rpc_server"}
{"@timestamp":"2027-01-01T00:00:00.123+08:00","trace":"0123456789abcdef0123456789abcdef","content":"rpc_client"}
'@
    $stream = [IO.MemoryStream]::new([Text.Encoding]::UTF8.GetBytes($lines))
    $rows = @(Read-TraceRows $stream 'gateway' $id)
    if ($rows.Count -ne 2) { throw '新旧时区日志必须同时命中' }
    foreach ($row in $rows) {
        if ($row.Time.ToString('yyyy-MM-dd HH:mm:ss.fff zzz') -cne '2027-01-01 00:00:00.123 +08:00') {
            throw '追踪时间未正确跨日转换为北京时间或发生了重复转换'
        }
    }
}

. $entry
Test-TraceInput
Test-TraceHistory
Test-TraceEvents
Test-TraceBeijingTime
Write-Output '追踪查询入口、旧日志、结构化事件、压缩日志和北京时间检查通过'
