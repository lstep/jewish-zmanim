# Install the zmanim binary from the latest GitHub release (Windows).
# Usage:  powershell -ExecutionPolicy Bypass -File install.ps1
$ErrorActionPreference = 'Stop'

$Repo    = 'lstep/jewish-zmanim'
$Binary  = 'zmanim'
$Project = ($Repo -split '/')[-1]

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  'AMD64' { 'amd64' }
  'ARM64' { 'arm64' }
  default { throw "unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
}

$tag = (Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest").tag_name
Write-Host "installing zmanim $tag (windows/$arch)"

$version = $tag -replace '^v',''
$asset  = "${Project}_${version}_windows_${arch}.zip"
$base   = "https://github.com/$Repo/releases/download/$tag"
$tmp    = Join-Path $env:TEMP ("zmanim-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
  Invoke-WebRequest "$base/$asset" -OutFile (Join-Path $tmp $asset)
  Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath $tmp -Force

  $bin = Get-ChildItem -Path $tmp -Recurse -Filter $Binary | Select-Object -First 1
  if (-not $bin) { throw "binary not found in archive" }

  $destDir = if ($env:ZMANIM_INSTALL_DIR) { $env:ZMANIM_INSTALL_DIR } else { Join-Path $env:USERPROFILE 'bin' }
  New-Item -ItemType Directory -Path $destDir -Force | Out-Null
  Move-Item -Force $bin.FullName (Join-Path $destDir "$Binary.exe")

  Write-Host "installed to $(Join-Path $destDir "$Binary.exe")"
  Write-Host "note: add $destDir to your PATH if not already"
} finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
