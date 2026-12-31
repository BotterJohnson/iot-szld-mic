$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."
$env:GOTOOLCHAIN = 'go1.27.5'
go test -p 4 ./...
go vet -p 4 ./...
$all = Get-Content swagger/internal/swagger.json -Raw | ConvertFrom-Json
$open = Get-Content swagger/open/swagger.json -Raw | ConvertFrom-Json
$publicPath = '/open/v1/health'
if (($open.paths.PSObject.Properties.Name -join ',') -ne $publicPath -or
    ($open.paths.$publicPath.PSObject.Properties.Name -join ',') -ne 'get' -or
    ($open.definitions.PSObject.Properties.Name -join ',') -ne 'OpenStatus' -or
    (($open.definitions.OpenStatus.properties.PSObject.Properties.Name | Sort-Object) -join ',') -ne 'code,message,ready,traceId' -or
    ($open.paths.$publicPath.get | ConvertTo-Json -Depth 60) -ne ($all.paths.$publicPath.get | ConvertTo-Json -Depth 60) -or
    ($open | ConvertTo-Json -Depth 60) -match 'InternalStatus|/health/ready|1810[1-5]') {
    throw '开放文档超出允许范围'
}
$paths = @('/health/live','/health/ready',$publicPath) + @('identity','device','rhythm','platform','integration').ForEach({ "/health/services/$_" })
foreach ($path in $paths) {
    if (!$all.paths.$path.get.tags -or $all.paths.$path.get.schemes[0] -ne 'http') { throw "缺少接口、分组或协议不符 $path" }
    $r = Invoke-RestMethod "http://127.0.0.1:18080$path" -TimeoutSec 6
    if ($r.code -ne 0 -or !$r.ready -or $r.traceId -notmatch '^(?!0{32})[a-f0-9]{32}$') { throw "健康响应异常 $path" }
}
foreach ($prefix in 'swagger','open/swagger') {
    $url = "http://127.0.0.1:18080/$prefix/"
    if ((Invoke-WebRequest $url).Content -notmatch 'SwaggerUIBundle') { throw "页面异常 $prefix" }
    foreach ($asset in 'swagger-ui.css','swagger-ui-bundle.js') {
        if ((Invoke-WebRequest "${url}$asset").RawContentLength -le 0) { throw "缺少资源 $asset" }
    }
    $spec = Invoke-RestMethod "${url}swagger.json"
    $expected = if ($prefix -eq 'swagger') { $all } else { $open }
    if (($spec | ConvertTo-Json -Depth 60) -ne ($expected | ConvertTo-Json -Depth 60)) { throw "契约不一致 $prefix" }
}
'网关、五个 RPC 与两份 Swagger 检查通过'
