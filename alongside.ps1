# Alongside local DEV launcher.
# Starts LocalDB, migrations, API, catalogue bridge, admin dashboard, and Expo.
# Closing this window (or Ctrl+C) stops every child process.

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$Server = Join-Path $Root 'backend'
$Client = Join-Path $Root 'mobile'
$Dashboard = if ($env:ALONGSIDE_DASHBOARD_PATH) { $env:ALONGSIDE_DASHBOARD_PATH } else { Join-Path $Root 'admin' }
$PidFile = Join-Path $env:TEMP 'alongside-dev-pids.txt'

function Write-Banner {
  Write-Host ''
  Write-Host '========================================' -ForegroundColor Cyan
  Write-Host ' Alongside — local DEV' -ForegroundColor Cyan
  Write-Host '========================================' -ForegroundColor Cyan
  Write-Host ' API (Go)            http://localhost:8080'
  Write-Host ' Catalogue bridge    http://127.0.0.1:8090  (LocalDB helper)'
  Write-Host ' Admin dashboard     http://localhost:3000'
  Write-Host ' Expo / mobile       http://localhost:8081'
  Write-Host ' Database            (localdb)\MSSQLLocalDB / alongside-db'
  Write-Host ' Close this window or Ctrl+C to stop everything.'
  Write-Host '========================================' -ForegroundColor Cyan
  Write-Host ''
}

function Stop-PortListeners {
  param([int[]]$Ports)
  foreach ($port in $Ports) {
    Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue |
      ForEach-Object {
        try { & taskkill.exe /PID $_.OwningProcess /T /F 2>$null | Out-Null } catch {}
      }
  }
}

function Stop-Tracked {
  if (Test-Path $PidFile) {
    Get-Content $PidFile -ErrorAction SilentlyContinue | Where-Object { $_ -match '^\d+$' } |
      ForEach-Object { try { & taskkill.exe /PID $_ /T /F 2>$null | Out-Null } catch {} }
    Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
  }
  Stop-PortListeners -Ports @(8080, 8090, 3000, 8081)
}

function Start-TrackedProcess {
  param(
    [string]$Name,
    [string]$WorkingDirectory,
    [string]$FilePath,
    [string[]]$ArgumentList,
    [hashtable]$Environment = @{}
  )
  $envBlock = ($Environment.Keys | ForEach-Object {
      $val = $Environment[$_] -replace "'", "''"
      "`$env:$_ = '$val'; "
    }) -join ''
  $argString = ($ArgumentList | ForEach-Object {
      if ($_ -match '\s') { '"' + ($_ -replace '"', '\"') + '"' } else { $_ }
    }) -join ' '
  $command = @"
Set-Location '$WorkingDirectory'
$envBlock
Write-Host '[alongside] starting $Name' -ForegroundColor DarkGray
& '$FilePath' $argString
"@
  $p = Start-Process -FilePath 'powershell.exe' -ArgumentList @(
    '-NoProfile', '-ExecutionPolicy', 'Bypass', '-Command', $command
  ) -PassThru -WindowStyle Minimized
  Add-Content -Path $PidFile -Value $p.Id
  Write-Host "Started $Name (pid $($p.Id))" -ForegroundColor Green
}

Stop-Tracked
New-Item -Path $PidFile -ItemType File -Force | Out-Null
try {
  Write-Banner
  & sqllocaldb start MSSQLLocalDB | Out-Null
  & sqlcmd -S '(localdb)\MSSQLLocalDB' -E -Q "IF DB_ID(N'alongside-db') IS NULL CREATE DATABASE [alongside-db];" | Out-Null

  Push-Location $Server
  try {
    if (Test-Path .\.env) {
      Get-Content .\.env | ForEach-Object {
        if ($_ -match '^\s*#' -or $_ -notmatch '=') { return }
        $k, $v = $_.Split('=', 2)
        Set-Item -Path "Env:$($k.Trim())" -Value $v
      }
    }
    $env:APP_ENV = 'development'
    & go run ./cmd/migrate
    if ($LASTEXITCODE -ne 0) { throw "migrate failed ($LASTEXITCODE)" }
  } finally { Pop-Location }

  # Point admin at the local catalogue bridge for LocalDB.
  if (Test-Path $Dashboard) {
    $dashEnvPath = Join-Path $Dashboard '.env'
    if (Test-Path $dashEnvPath) {
      $lines = Get-Content $dashEnvPath | Where-Object {
        $_ -notmatch '^\s*CATALOGUE_BRIDGE_URL=' -and $_ -notmatch '^\s*ALONGSIDE_ENV='
      }
      $lines += 'ALONGSIDE_ENV=dev'
      $lines += 'CATALOGUE_BRIDGE_URL=http://127.0.0.1:8090'
      Set-Content -Path $dashEnvPath -Value ($lines -join "`n") -Encoding utf8
    }
  }

  Start-TrackedProcess -Name 'API' -WorkingDirectory $Server -FilePath 'go' -ArgumentList @('run', './cmd/api') -Environment @{
    APP_ENV = 'development'
  }
  Start-TrackedProcess -Name 'CatalogueBridge' -WorkingDirectory $Server -FilePath 'go' -ArgumentList @('run', './cmd/cataloguebridge') -Environment @{
    APP_ENV               = 'development'
    CATALOGUE_BRIDGE_ADDR = '127.0.0.1:8090'
  }

  if (Test-Path $Dashboard) {
    Start-TrackedProcess -Name 'Admin' -WorkingDirectory $Dashboard -FilePath 'npx' -ArgumentList @('next', 'dev', '-p', '3000')
  } else {
    Write-Host "Admin package missing at $Dashboard — skipping." -ForegroundColor DarkYellow
  }

  Start-TrackedProcess -Name 'Expo' -WorkingDirectory $Client -FilePath 'npx' -ArgumentList @('expo', 'start', '--port', '8081')

  Write-Banner
  while ($true) { Start-Sleep -Seconds 2 }
}
finally {
  Write-Host 'Stopping Alongside processes…' -ForegroundColor Yellow
  Stop-Tracked
}
