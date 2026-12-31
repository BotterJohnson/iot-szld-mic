# 仅检查开发后端的编排边界，不创建容器、卷或网络，也不打印凭据。
$ErrorActionPreference = 'Stop'
$startup = Join-Path $PSScriptRoot 'up-dev.ps1'
if (-not (Test-Path -LiteralPath $startup)) { throw '缺少开发启动入口' }
$originalPeer = $env:IOT_DOCKER_HTTP_PEER
& $startup -CheckOnly
if ($env:IOT_DOCKER_HTTP_PEER -cne $originalPeer) { throw '网络核对改变了调用方环境' }
$compose = Join-Path $PSScriptRoot 'compose.dev.yaml'
if (-not (Test-Path -LiteralPath $compose)) { throw '缺少开发后端 Compose 文件' }
docker compose -f $compose config --quiet
if ($LASTEXITCODE -ne 0) { throw '开发环境配置不完整' }
# 关闭插值，避免在解析结果中保留真实凭据。
$raw = docker compose -f $compose config --no-interpolate --format json
if ($LASTEXITCODE -ne 0) { throw '无法解析开发编排' }
$dev = $raw | ConvertFrom-Json -AsHashtable
$ports = @{ api = 18080; identity = 18101; device = 18102; rhythm = 18103; platform = 18104; integration = 18105 }
if ($dev.name -ne 'iot-szld-mic-dev' -or $dev.services.Count -ne 6 -or
    $dev.networks.default.name -ne 'iot-szld-mic_default' -or -not $dev.networks.default.external) {
    throw '项目或开发网络不匹配'
}
foreach ($name in $ports.Keys) {
    $service = $dev.services[$name]
    if ($service.environment.TZ -cne 'Asia/Shanghai') { throw "$name 未使用北京时间" }
    $metric = if ($name -eq 'api') { 19100 } else { $ports[$name]+1000 }
    if ($service.command[0] -ne $name -or $service.ports.Count -ne 2 -or
        $ports[$name] -notin $service.ports.target -or $metric -notin $service.ports.target) {
        throw "$name 启动参数或端口错误"
    }
    foreach ($port in $service.ports) {
        if ($port.host_ip -ne '127.0.0.1' -or [int]$port.published -ne $port.target) { throw "$name 端口未限定在本机" }
    }
    $mounts = @{}
    foreach ($mount in $service.volumes) { $mounts[$mount.target] = $mount }
    if (-not $mounts['/workspace/iot-mic'].read_only -or -not $mounts['/workspace/iot-mic/logs'] -or
        $mounts['/workspace/iot-mic/logs'].read_only -or $mounts['/go/pkg/mod'].source -ne 'gomod' -or
        $mounts['/cache/go-build'].source -ne 'gobuild') { throw "$name 挂载不符合要求" }
    # 身份服务构造地址，API 校验地址，两者仅使用同一网关入口。
    if ($name -in 'api','identity') {
        if ($service.environment.IOT_AVATAR_PUBLIC_URL -cne '${IOT_AVATAR_PUBLIC_URL:-http://127.0.0.1:18080}') {
            throw "$name 缺少可覆盖的头像公开地址或默认地址错误"
        }
    } elseif ($service.environment.ContainsKey('IOT_AVATAR_PUBLIC_URL')) {
        throw "$name 不应接收头像公开地址"
    }
    if ($name -eq 'platform') {
        if ($service.environment.IOT_FILER_URL -cne '${IOT_FILER_URL:-http://seaweedfs:8888}' -or -not $service.environment.S3_BUCKET) {
            throw '平台服务缺少私有 Filer 地址或原桶名'
        }
    } elseif ($service.environment.ContainsKey('IOT_FILER_URL')) {
        throw "$name 不应接收 Filer 地址"
    }
    foreach ($key in $service.environment.Keys) {
        if (($key -like 'POSTGRES_*' -and $name -notin 'identity','device','platform') -or
            ($key -like 'REDIS_*' -and $name -ne 'identity') -or
            ($key -like 'S3_*' -and ($name -ne 'platform' -or $key -ne 'S3_BUCKET')) -or
            ($key -eq 'IOT_S3_PUBLIC_URL') -or
            ($key -eq 'IOT_DOCKER_HTTP_PEER' -and $name -ne 'api')) { throw "$name 额外接收了无关配置" }
    }
}
Write-Output '开发后端六服务、北京时间、网络、端口、源码和缓存挂载、头像与 Filer 地址、凭据范围检查通过'
