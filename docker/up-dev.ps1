# 仅启动开发后端。网络变化后须再次核对实际 HTTP 对端并验证本机登录。
[CmdletBinding()]
param(
    [ValidateSet('api','identity','device','rhythm','platform','integration')]
    [string]$Service,
    [switch]$CheckOnly
)

$ErrorActionPreference = 'Stop'
$compose = Join-Path $PSScriptRoot 'compose.dev.yaml'
$network = docker network inspect --format '{{json .IPAM.Config}}' iot-szld-mic_default
if ($LASTEXITCODE -ne 0) { throw '请先确认项目中间件和共享网络已就绪' }
$gateways = @()
foreach ($segment in ($network | ConvertFrom-Json)) {
    $ip = $null
    if ([Net.IPAddress]::TryParse($segment.Gateway, [ref]$ip) -and
        $ip.AddressFamily -eq [Net.Sockets.AddressFamily]::InterNetwork) {
        $gateways += $ip
    }
}
if ($gateways.Count -ne 1) { throw '开发网络必须只有一个 IPv4 网关' }
$octets = $gateways[0].GetAddressBytes()
if (-not ($octets[0] -eq 10 -or
    ($octets[0] -eq 172 -and $octets[1] -ge 16 -and $octets[1] -le 31) -or
    ($octets[0] -eq 192 -and $octets[1] -eq 168))) {
    throw '开发网络的 IPv4 网关不属于 RFC1918 私网'
}

# 只向本次 Compose 子进程传递单个地址，不改变调用方环境或写入 .env。
$command = [Diagnostics.ProcessStartInfo]::new('docker')
$command.UseShellExecute = $false
$command.CreateNoWindow = $true
$command.Environment['IOT_DOCKER_HTTP_PEER'] = $gateways[0].ToString()
$arguments = @('compose', '-f', $compose)
if ($CheckOnly) {
    $arguments += @('config', '--quiet')
} else {
    $arguments += @('up', '-d')
    if ($Service) { $arguments += @('--no-deps', $Service.ToLowerInvariant()) }
}
foreach ($argument in $arguments) { $command.ArgumentList.Add($argument) }
$child = [Diagnostics.Process]::Start($command)
try {
    $child.WaitForExit()
    if ($child.ExitCode -ne 0) { throw '开发后端 Compose 命令失败' }
} finally {
    $child.Dispose()
}
if ($CheckOnly) { Write-Output '开发网络单一私网网关及 Compose 配置检查通过，未启动服务' }
