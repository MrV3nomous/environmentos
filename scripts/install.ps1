param(
  [string]$Repository = "MrV3nomous/environment-os",
  [string]$InstallDirectory = (Join-Path $env:LOCALAPPDATA "EnvironmentOS\bin")
)
$ErrorActionPreference = "Stop"
$api = "https://api.github.com/repos/$Repository/releases/latest"
Write-Host "Environment OS installer" -ForegroundColor Cyan
$release = Invoke-RestMethod -Uri $api -Headers @{ "User-Agent" = "EnvironmentOS-Installer" }
$asset = $release.assets | Where-Object { $_.name -match "environment-os-cli-windows-amd64" } | Select-Object -First 1
if (-not $asset) { throw "No Windows CLI release asset found. Check the GitHub Releases page." }
New-Item -ItemType Directory -Force -Path $InstallDirectory | Out-Null
$temp = Join-Path $env:TEMP ([guid]::NewGuid().ToString()); New-Item -ItemType Directory -Force -Path $temp | Out-Null
try {
  $archive = Join-Path $temp $asset.name
  Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $archive
  $checksums = $release.assets | Where-Object { $_.name -eq "SHA256SUMS.txt" } | Select-Object -First 1
  if (-not $checksums) { throw "Release is missing SHA256SUMS.txt; refusing an unverified install." }
  $checksumFile = Join-Path $temp "SHA256SUMS.txt"
  Invoke-WebRequest -Uri $checksums.browser_download_url -OutFile $checksumFile
  $line = Get-Content $checksumFile | Where-Object { $_ -match "\s+$([regex]::Escape($asset.name))$" } | Select-Object -First 1
  if (-not $line) { throw "No checksum found for $($asset.name)." }
  $expectedHash = (($line -split "\s+")[0]).ToLowerInvariant()
  $actualHash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($actualHash -ne $expectedHash) { throw "SHA-256 verification failed for $($asset.name)." }
  Expand-Archive -LiteralPath $archive -DestinationPath $temp -Force
  $binary = Get-ChildItem -Path $temp -Filter "environment-os.exe" -Recurse | Select-Object -First 1
  if (-not $binary) { throw "Release archive did not contain environment-os.exe." }
  Copy-Item $binary.FullName (Join-Path $InstallDirectory "environment-os.exe") -Force
  $parts = @([Environment]::GetEnvironmentVariable("Path", "User") -split ";" | Where-Object { $_ })
  if ($parts -notcontains $InstallDirectory) { [Environment]::SetEnvironmentVariable("Path", (($parts + $InstallDirectory) -join ";"), "User") }
  Write-Host "Installed to $InstallDirectory" -ForegroundColor Green
  Write-Host "Open a new PowerShell window and run: environment-os doctor"
} finally { Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue }
