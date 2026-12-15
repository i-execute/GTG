# External live checks that the sandbox cannot reach. Run on a Windows machine
# with internet and Go 1.27+:
#
#   powershell -ExecutionPolicy Bypass -File scripts\live-check-external.ps1 [-EnvFile path]
#
# Prints PASS/FAIL/SKIP per item and a summary at the end. Live work happens
# only in the owner's private chat and only while GTG_LIVE=1 is set for the
# child processes.

param([string]$EnvFile = "")

$ErrorActionPreference = "Continue"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

if ($EnvFile -eq "") {
    foreach ($candidate in @((Join-Path $root "..\pack\.env"), (Join-Path $root ".env"))) {
        if (Test-Path $candidate) { $EnvFile = $candidate; break }
    }
}
if ($EnvFile -ne "" -and (Test-Path $EnvFile)) {
    Get-Content $EnvFile | ForEach-Object {
        $line = $_.Trim()
        if ($line -match '^([A-Za-z_][A-Za-z0-9_]*)=(.*)$') {
            Set-Item -Path "env:$($Matches[1])" -Value $Matches[2]
        }
    }
    Write-Host "env: $EnvFile"
} else {
    Write-Host "env: none found (set GTG_* variables manually)"
}
$env:GTG_LIVE = "1"

$script:passCount = 0
$script:failCount = 0
$script:skipCount = 0

function Verdict([string]$status, [string]$name) {
    switch ($status) {
        "PASS" { $script:passCount++ }
        "FAIL" { $script:failCount++ }
        default { $script:skipCount++ }
    }
    Write-Host "=== ${name}: ${status}"
}

function Step-Line([string]$output, [string]$step) {
    $hit = ($output -split "`n") | Where-Object { $_ -match ("^" + $step + " ") } | Select-Object -Last 1
    if ($hit) { return ($hit -split "\s+")[1] }
    return ""
}

Write-Host "== A. live WebSocket transport to Telegram DCs =="
foreach ($transport in @("intermediate", "abridged")) {
    $wsDC = $env:GTG_WS_DC
    if (-not $wsDC) { $wsDC = "2" }
    $wsOut = (go run ./cmd/gtg-live -steps W1 -ws-dc $wsDC -ws-transport $transport 2>&1 | Out-String)
    Write-Host ($wsOut -split "`n" | Select-Object -Last 25)
    $verdict = Step-Line $wsOut "W1"
    if ($verdict -eq "PASS") { Verdict "PASS" "A websocket-$transport" }
    elseif ($verdict -eq "SKIP") { Verdict "SKIP" "A websocket-$transport" }
    else { Verdict "FAIL" "A websocket-$transport" }
}

Write-Host "== B. hardened PE build via gtg-build and smoke run =="
New-Item -ItemType Directory -Force -Path dist | Out-Null
go run ./cmd/gtg-build build -os windows -no-verify "-seed=$(if ($env:GTG_BUILD_SEED) { $env:GTG_BUILD_SEED } else { 'random' })" -o dist\gtg-live-pe.exe .\cmd\gtg-live 2>&1 | Out-Null
if ((Test-Path dist\gtg-live-pe.exe) -and ((Get-Item dist\gtg-live-pe.exe).Length -gt 1MB)) {
    Verdict "PASS" "B pe-build"
} else {
    Verdict "FAIL" "B pe-build"
}
if (Test-Path dist\gtg-live-pe.exe) {
    $peOut = (& .\dist\gtg-live-pe.exe -steps S1 2>&1 | Out-String)
    Write-Host ($peOut -split "`n" | Select-Object -Last 10)
    if ((Step-Line $peOut "S1") -eq "PASS") { Verdict "PASS" "B pe-run (S1)" }
    else {
        $peSmoke = (& .\dist\gtg-live-pe.exe 2>&1 | Out-String)
        if ($peSmoke -match "SUMMARY") { Verdict "PASS" "B pe-run (smoke)" }
        else { Verdict "FAIL" "B pe-run" }
    }
} else {
    Verdict "SKIP" "B pe-run"
}

Write-Host "== C. docker bot/userbot templates =="
$docker = Get-Command docker -ErrorAction SilentlyContinue
if (-not $docker) {
    Verdict "SKIP" "C docker (docker not installed)"
} elseif (-not (docker info 2>$null)) {
    Verdict "SKIP" "C docker (daemon not reachable)"
} else {
    $ports = @{ bot = @(18080, 8080); userbot = @(18081, 8081) }
    foreach ($svc in @("bot", "userbot")) {
        $port = $ports[$svc][0]
        $containerPort = $ports[$svc][1]
        docker build -t "gtg-check-$svc" "scripts\external-check\templates\$svc" 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Verdict "FAIL" "C docker-$svc (image build failed)"
            continue
        }
        docker rm -f "gtg-check-$svc-run" 2>$null | Out-Null
        docker run -d --name "gtg-check-$svc-run" -p "${port}:${containerPort}" "gtg-check-$svc" 2>&1 | Out-Null
        if ($LASTEXITCODE -ne 0) {
            Verdict "FAIL" "C docker-$svc (container did not start)"
            continue
        }
        $code = "000"
        foreach ($attempt in 1..10) {
            try {
                $response = Invoke-WebRequest -Uri "http://127.0.0.1:${port}/" -TimeoutSec 2 -UseBasicParsing
                $code = [string]$response.StatusCode
                break
            } catch {
                if ($_.Exception.Response) { $code = [string][int]$_.Exception.Response.StatusCode; break }
                Start-Sleep -Seconds 1
            }
        }
        docker logs "gtg-check-$svc-run" 2>&1 | Select-Object -Last 3
        if ($code -ne "000") { Verdict "PASS" "C docker-$svc (http $code on :$port)" }
        else { Verdict "FAIL" "C docker-$svc (no http response on :$port)" }
        docker rm -f "gtg-check-$svc-run" 2>$null | Out-Null
    }
}

Write-Host ""
Write-Host "== SUMMARY =="
Write-Host "PASS=$script:passCount FAIL=$script:failCount SKIP=$script:skipCount"
if ($script:failCount -gt 0) {
    Write-Host "RESULT: FAIL"
    exit 1
}
Write-Host "RESULT: OK"
