# 仅在项目目录准备固定版本的 Windows x64 编译器与离线 Swagger UI。
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."
New-Item -ItemType Directory -Force .tools,swagger/ui | Out-Null

# 下载后或使用缓存前检查摘要，校验不符时禁止解压。
function Get-VerifiedArchive([string]$Url,[string]$Path,[string]$Digest) {
    if (!(Test-Path -LiteralPath $Path)) {
        Invoke-WebRequest -Uri $Url -OutFile $Path
    }
    if ((Get-FileHash -LiteralPath $Path).Hash -ne $Digest) { throw "请核实文件来源，摘要不符 $Path" }
}

Get-VerifiedArchive 'https://github.com/protocolbuffers/protobuf/releases/download/v37.1/protoc-37.1-win64.zip' '.tools/protoc.zip' '45C8BA4BD45CEE831504DA9A1BD410E5C50E3A48BF658553DE5586071E7640C0'
Expand-Archive .tools/protoc.zip .tools/protoc -Force
Get-VerifiedArchive 'https://registry.npmjs.org/swagger-ui-dist/-/swagger-ui-dist-5.36.0.tgz' '.tools/ui.tgz' '685A2B38B5D6EAB2DBC096A8596DB11CC7409CDB671D2E3BEC8F9B017D0D566B'
tar -xzf .tools/ui.tgz -C swagger/ui --strip-components 1 package/swagger-ui.css package/swagger-ui-bundle.js package/LICENSE
$env:GOTOOLCHAIN = 'go1.27.5'
go version
go mod download
