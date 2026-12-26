$ErrorActionPreference = "Stop"

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$envFile = Join-Path $projectRoot ".env.sv"
if (-not (Test-Path -LiteralPath $envFile -PathType Leaf)) {
    throw "File .env.sv tidak ditemukan di root project backend."
}

$settings = @{}
foreach ($line in Get-Content -LiteralPath $envFile) {
    if ($line -match '^\s*([^#=\s]+)\s*=\s*(.*?)\s*$') {
        $key = $Matches[1]
        $value = $Matches[2].Trim()
        if (($value.StartsWith('"') -and $value.EndsWith('"')) -or
            ($value.StartsWith("'") -and $value.EndsWith("'"))) {
            $value = $value.Substring(1, $value.Length - 2)
        }
        $settings[$key] = $value
    }
}

foreach ($key in @("GOOS", "GOARCH", "CGO_ENABLED", "BUILD_OUTPUT")) {
    if ([string]::IsNullOrWhiteSpace($settings[$key])) {
        throw "Variabel $key wajib diatur di .env.sv."
    }
}

$outputPath = Join-Path $projectRoot $settings["BUILD_OUTPUT"]
$outputDirectory = Split-Path -Parent $outputPath
New-Item -ItemType Directory -Force -Path $outputDirectory | Out-Null

$previousGoos = [Environment]::GetEnvironmentVariable("GOOS", "Process")
$previousGoarch = [Environment]::GetEnvironmentVariable("GOARCH", "Process")
$previousCgo = [Environment]::GetEnvironmentVariable("CGO_ENABLED", "Process")
try {
    $env:GOOS = $settings["GOOS"]
    $env:GOARCH = $settings["GOARCH"]
    $env:CGO_ENABLED = $settings["CGO_ENABLED"]

    Push-Location $projectRoot
    try {
        go build -buildvcs=false -trimpath -ldflags="-s -w" -o $outputPath .
        if ($LASTEXITCODE -ne 0) {
            throw "Build backend gagal dengan exit code $LASTEXITCODE."
        }
    }
    finally {
        Pop-Location
    }
    Write-Host "Binary server berhasil dibuat: $outputPath"
}
finally {
    [Environment]::SetEnvironmentVariable("GOOS", $previousGoos, "Process")
    [Environment]::SetEnvironmentVariable("GOARCH", $previousGoarch, "Process")
    [Environment]::SetEnvironmentVariable("CGO_ENABLED", $previousCgo, "Process")
}
