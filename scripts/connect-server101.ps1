[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [ValidatePattern('^[a-z_][a-z0-9_-]*$')]
    [string]$UserName
)

$ErrorActionPreference = 'Stop'
$status = tailscale status --json | ConvertFrom-Json
if ($LASTEXITCODE -ne 0 -or $status.BackendState -ne 'Running') {
    throw 'Sign in to Tailscale before connecting.'
}
$servers = @($status.Peer.PSObject.Properties.Value | Where-Object HostName -eq 'server101')
if ($servers.Count -ne 1 -or -not $servers[0].Online) {
    throw 'Expected one online server101 in Tailscale.'
}
$address = $servers[0].TailscaleIPs | Where-Object { $_ -match '^100\.\d+\.\d+\.\d+$' } | Select-Object -First 1
if (-not $address) { throw 'No Tailscale IPv4 address for server101.' }

Write-Host 'Complete the Tailscale SSH check if prompted. Keep this window open.'
Write-Host 'Grafana     http://127.0.0.1:13000/d/overview'
Write-Host 'Prometheus  http://127.0.0.1:19090'
ssh -F none -N -T -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes `
    -o ServerAliveInterval=30 -o ServerAliveCountMax=3 `
    -L 127.0.0.1:13000:127.0.0.1:13000 -L 127.0.0.1:19090:127.0.0.1:19090 `
    "$UserName@$address"
if ($LASTEXITCODE -ne 0) { throw "SSH exited with code $LASTEXITCODE." }
