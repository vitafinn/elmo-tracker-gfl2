param(
 [Parameter(Mandatory=$true)][ValidatePattern('^v?[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?$')][string]$Version,
 [string]$Executable = 'build/bin/ElmoTracker.exe'
)
$ErrorActionPreference='Stop'
$repoRoot=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Set-Location -LiteralPath $repoRoot
$releaseRoot=Join-Path $repoRoot "build/release/$Version"
if (Test-Path -LiteralPath $releaseRoot) { throw 'This release folder already exists. Choose a new version; no files were replaced.' }
$exePath=(Resolve-Path -LiteralPath $Executable).Path
node scripts/release-preflight.mjs
if ($LASTEXITCODE -ne 0) { throw 'Release preflight failed.' }
New-Item -ItemType Directory -Path $releaseRoot | Out-Null
$package=Join-Path $releaseRoot 'ElmoTracker'
New-Item -ItemType Directory -Path $package | Out-Null
Copy-Item -LiteralPath $exePath -Destination (Join-Path $package 'ElmoTracker.exe')
Copy-Item -LiteralPath LICENSE,README.md,SECURITY.md -Destination $package
$packageDocs=Join-Path $package 'docs'
New-Item -ItemType Directory -Path $packageDocs | Out-Null
Copy-Item -LiteralPath docs/GUIDE.md,docs/README.zh-CN.md -Destination $packageDocs
$images = Join-Path $packageDocs 'images'
New-Item -ItemType Directory -Path $images | Out-Null
Get-ChildItem -LiteralPath docs/images -File | Where-Object { $_.Extension -in @('.png', '.jpg', '.webp') } | ForEach-Object {
 Copy-Item -LiteralPath $_.FullName -Destination $images
}
$zipName="ElmoTracker-$Version-windows-x64.zip"
$zipPath=Join-Path $releaseRoot $zipName
Compress-Archive -LiteralPath $package -DestinationPath $zipPath
$hash=Get-FileHash -LiteralPath $zipPath -Algorithm SHA256
[System.IO.File]::WriteAllText((Join-Path $releaseRoot 'SHA256SUMS.txt'), "$($hash.Hash.ToLowerInvariant())  $zipName`n", [System.Text.Encoding]::ASCII)
Write-Output "Release candidate ready: $releaseRoot"

