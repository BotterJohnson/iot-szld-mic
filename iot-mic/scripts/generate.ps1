param(
    [ValidateSet('gen','contracts','model','api','rpc','swagger')]
    [string]$Target = 'contracts',
    [string]$Service,
    [string]$Table
)
$ErrorActionPreference = 'Stop'
$arguments = @('-B', "$PSScriptRoot/generate.py", $Target)
if ($Service) { $arguments += @('--service', $Service) }
if ($Table) { $arguments += @('--table', $Table) }
python @arguments
exit $LASTEXITCODE
