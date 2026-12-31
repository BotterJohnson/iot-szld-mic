param([ValidateSet('identity','device','rhythm','platform','integration','api')][string[]]$Service = @('api','identity','device','rhythm','platform','integration'))
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/.."
foreach ($name in $Service) {
    $state = ".run/$name.pid"
    if (!(Test-Path $state)) { continue }
    $proc = Get-Process -Id ([int](Get-Content $state)) -ErrorAction SilentlyContinue
    if ($proc) {
        # PID 可能已被复用，必须同时核实可执行文件路径。
        if ($proc.Path -ne (Join-Path $PWD "bin/$name.exe")) { throw "$name 进程路径不符，已跳过" }
        Stop-Process -InputObject $proc
        $proc.WaitForExit()
    }
    Remove-Item -LiteralPath $state
}
