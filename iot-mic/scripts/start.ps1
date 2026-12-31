param([ValidateSet('identity','device','rhythm','platform','integration','api')][string[]]$Service = @('identity','device','rhythm','platform','integration','api'))
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/.."
New-Item -ItemType Directory -Force .run | Out-Null
if ('api' -in $Service) {
    foreach ($asset in 'ui/swagger-ui-bundle.js','ui/swagger-ui.css','internal/swagger.json','open/swagger.json') {
        if (!(Test-Path "swagger/$asset")) { throw "缺少 $asset，请先执行 setup 和 generate" }
    }
}
foreach ($name in $Service) {
    $exe = (Resolve-Path "bin/$name.exe").Path
    $state = ".run/$name.pid"
    if (Test-Path $state) {
        $old = Get-Process -Id ([int](Get-Content $state)) -ErrorAction SilentlyContinue
        if ($old -and $old.Path -eq $exe) { continue }
    }
    $config = if ($name -eq 'api') { 'api/etc/gateway-api.yaml' } else { "rpc/$name/etc/$name.yaml" }
    $proc = Start-Process -FilePath $exe -WorkingDirectory $PWD.Path -ArgumentList '-f',$config -WindowStyle Hidden -PassThru -RedirectStandardOutput ".run/$name.out" -RedirectStandardError ".run/$name.err"
    Set-Content -LiteralPath $state -Value $proc.Id
    if ($proc.WaitForExit(450)) { throw "$name 启动失败，请查看 .run/$name.err 和 logs/$name" }
    Write-Host "$name 已启动，PID $($proc.Id)"
}
if ('api' -in $Service) {
    foreach ($try in 1..25) {
        try { if ((Invoke-RestMethod http://127.0.0.1:18080/health/ready -TimeoutSec 4).ready) { return } }
        catch { Start-Sleep -Milliseconds 500 }
    }
    throw '网关未就绪，请检查五个 RPC 的日志'
}
