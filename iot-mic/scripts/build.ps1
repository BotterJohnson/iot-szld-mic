$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."
$env:GOTOOLCHAIN = 'go1.27.5'
New-Item -Force -ItemType Directory bin | Out-Null
go build -p 4 -o bin/ ./api ./rpc/identity ./rpc/device ./rpc/rhythm ./rpc/platform ./rpc/integration
