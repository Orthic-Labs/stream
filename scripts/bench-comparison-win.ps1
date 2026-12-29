<#
.SYNOPSIS
Benchmarks standing (idle) and operating (active, muted) RAM & CPU usage of Stream
vs standalone Windows apps (Prime Video, Netflix, SoundCloud) and single-tab browsers
(Microsoft Edge, Google Chrome) for JioHotstar, YouTube, and YouTube Music.

Leaves user's existing browser windows untouched (uses isolated temp --user-data-dir)
and closes every app/browser process it starts before exiting.
#>
param(
    [string]$OutJson = "C:\Users\adrds\.gemini\antigravity\brain\3be2c4a1-33d5-49d8-bce4-8bf3f6120b7e\scratch\bench-win-results.json",
    [int]$SettleSec = 10,
    [int]$SampleSec = 10
)

$ErrorActionPreference = "Stop"

Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;

public static class BenchAudioMute {
    [ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E")] class MMDeviceEnumerator {}
    [Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    interface IMMDeviceEnumerator { int NotImpl1(); [PreserveSig] int GetDefaultAudioEndpoint(int dataFlow, int role, out IMMDevice ppDevice); }
    [Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    interface IMMDevice { [PreserveSig] int Activate(ref Guid iid, int dwClsCtx, IntPtr pActivationParams, [MarshalAs(UnmanagedType.IUnknown)] out object ppInterface); }
    [Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
    interface IAudioEndpointVolume {
        int NotImpl1(); int NotImpl2(); int NotImpl3(); int NotImpl4(); int NotImpl5(); int NotImpl6(); int NotImpl7(); int NotImpl8(); int NotImpl9(); int NotImpl10(); int NotImpl11();
        [PreserveSig] int SetMute([MarshalAs(UnmanagedType.Bool)] bool bMute, ref Guid pguidEventContext);
        [PreserveSig] int GetMute([MarshalAs(UnmanagedType.Bool)] out bool pbMute);
    }
    public static bool EnsureMuted() {
        var enumerator = (IMMDeviceEnumerator)(new MMDeviceEnumerator());
        IMMDevice device; if (enumerator.GetDefaultAudioEndpoint(0, 1, out device) != 0 || device == null) return false;
        Guid iid = typeof(IAudioEndpointVolume).GUID; object volObj;
        if (device.Activate(ref iid, 23, IntPtr.Zero, out volObj) != 0 || volObj == null) return false;
        var vol = (IAudioEndpointVolume)volObj; Guid ctx = Guid.Empty; vol.SetMute(true, ref ctx);
        bool muted = false; vol.GetMute(out muted); return muted;
    }
}
"@

$muted = [BenchAudioMute]::EnsureMuted()
Write-Output "WIN_AUDIO_MUTED=$muted"
if (-not $muted) { throw "Refusing to benchmark without confirmed Windows audio mute" }

$logicalCores = [Environment]::ProcessorCount
$results = [System.Collections.Generic.List[object]]::new()

function Get-MetricsForPids([int[]]$Pids) {
    $ws = 0L; $priv = 0L; $cpu = 0.0; $count = 0
    foreach ($p in $Pids) {
        try {
            $proc = Get-Process -Id $p -ErrorAction Stop
            $ws += $proc.WorkingSet64
            $priv += $proc.PrivateMemorySize64
            $cpu += $proc.TotalProcessorTime.TotalSeconds
            $count++
        } catch {}
    }
    return [pscustomobject]@{
        Count   = $count
        WsMB    = [math]::Round($ws / 1MB, 1)
        PrivMB  = [math]::Round($priv / 1MB, 1)
        CpuSec  = $cpu
    }
}

function Sample-Pids([scriptblock]$GetPids, [int]$Settle, [int]$Duration) {
    Start-Sleep -Seconds $Settle
    $t0 = [Diagnostics.Stopwatch]::StartNew()
    $p0 = & $GetPids
    $m0 = Get-MetricsForPids $p0
    $wsSamples = [System.Collections.Generic.List[double]]::new()
    $privSamples = [System.Collections.Generic.List[double]]::new()
    $cntMax = $m0.Count
    $wsSamples.Add($m0.WsMB)
    $privSamples.Add($m0.PrivMB)

    for ($i = 0; $i -lt $Duration; $i++) {
        Start-Sleep -Seconds 1
        $pi = & $GetPids
        $mi = Get-MetricsForPids $pi
        if ($mi.Count -gt $cntMax) { $cntMax = $mi.Count }
        $wsSamples.Add($mi.WsMB)
        $privSamples.Add($mi.PrivMB)
    }
    $p1 = & $GetPids
    $m1 = Get-MetricsForPids $p1
    $elapsed = [math]::Max(0.1, $t0.Elapsed.TotalSeconds)
    $cpuDelta = [math]::Max(0.0, $m1.CpuSec - $m0.CpuSec)
    $cpuCorePct = [math]::Round(($cpuDelta / $elapsed) * 100.0, 1)
    $cpuSysPct  = [math]::Round(($cpuDelta / ($elapsed * $logicalCores)) * 100.0, 2)

    $avgWs = [math]::Round(($wsSamples | Measure-Object -Average).Average, 1)
    $avgPriv = [math]::Round(($privSamples | Measure-Object -Average).Average, 1)
    return [pscustomobject]@{
        Procs      = $cntMax
        WsMB       = $avgWs
        PrivMB     = $avgPriv
        CpuCorePct = $cpuCorePct
        CpuSysPct  = $cpuSysPct
    }
}

function Measure-IsolatedBrowser([string]$BrowserName, [string]$ExePath, [string]$ServiceName, [string]$Mode, [string]$Url) {
    if (-not (Test-Path $ExePath)) {
        Write-Output "SKIP $BrowserName $ServiceName ($Mode): binary missing"
        return
    }
    $profileDir = Join-Path $env:TEMP ("stream-bench-" + $BrowserName.ToLower() + "-" + [guid]::NewGuid().ToString("N").Substring(0,8))
    New-Item -ItemType Directory -Path $profileDir -Force | Out-Null
    $args = @(
        "--user-data-dir=$profileDir",
        "--no-first-run",
        "--no-default-browser-check",
        "--disable-background-mode",
        "--mute-audio",
        "--window-size=1280,800",
        "--new-window",
        $Url
    )
    $proc = $null
    try {
        $proc = Start-Process -FilePath $ExePath -ArgumentList $args -PassThru
        $escaped = [regex]::Escape($profileDir)
        $getPids = {
            (Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -and $_.CommandLine -match $escaped }).ProcessId
        }
        $m = Sample-Pids $getPids $SettleSec $SampleSec
        Write-Output ("MEASURED win | {0,-8} | {1,-14} | {2,-9} | procs={3,2} | ws={4,6} MB | priv={5,6} MB | cpu={6,5}% (1-core) / {7,4}% sys" -f $BrowserName, $ServiceName, $Mode, $m.Procs, $m.WsMB, $m.PrivMB, $m.CpuCorePct, $m.CpuSysPct)
        $results.Add([pscustomobject]@{
            Platform   = "Windows"
            Target     = $BrowserName
            Service    = $ServiceName
            Mode       = $Mode
            Url        = $Url
            Procs      = $m.Procs
            WsMB       = $m.WsMB
            PrivMB     = $m.PrivMB
            CpuCorePct = $m.CpuCorePct
            CpuSysPct  = $m.CpuSysPct
        })
    } finally {
        $escaped = [regex]::Escape($profileDir)
        $toKill = (Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -and $_.CommandLine -match $escaped }).ProcessId
        foreach ($kp in $toKill) { Stop-Process -Id $kp -Force -ErrorAction SilentlyContinue }
        if ($proc -and -not $proc.HasExited) { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue }
        Start-Sleep -Seconds 2
        Remove-Item -Recurse -Force $profileDir -ErrorAction SilentlyContinue
    }
}

function Measure-StoreApp([string]$Label, [string]$NameMatch, [string[]]$ProcPatterns) {
    $startApp = Get-StartApps | Where-Object { $_.Name -match $NameMatch } | Select-Object -First 1
    if (-not $startApp) {
        Write-Output "SKIP StoreApp ${Label}: not found in StartApps"
        return
    }
    $before = @(Get-Process pwahelper, msedge, msedgewebview2 -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Id)
    foreach ($pat in $ProcPatterns) {
        $before += @(Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match $pat } | Select-Object -ExpandProperty Id)
    }
    $launched = $false
    try {
        Start-Process "explorer.exe" -ArgumentList ("shell:AppsFolder\" + $startApp.AppID)
        $launched = $true
        $getPids = {
            $ids = [System.Collections.Generic.List[int]]::new()
            Get-Process pwahelper, msedge, msedgewebview2 -ErrorAction SilentlyContinue | Where-Object { $before -notcontains $_.Id } | ForEach-Object { $ids.Add($_.Id) }
            foreach ($pat in $ProcPatterns) {
                Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match $pat -and ($before -notcontains $_.Id) } | ForEach-Object { $ids.Add($_.Id) }
            }
            return ($ids | Select-Object -Unique)
        }
        $m = Sample-Pids $getPids $SettleSec $SampleSec
        Write-Output ("MEASURED win | Standalone | {0,-14} | standing  | procs={1,2} | ws={2,6} MB | priv={3,6} MB | cpu={4,5}% (1-core) / {5,4}% sys" -f $Label, $m.Procs, $m.WsMB, $m.PrivMB, $m.CpuCorePct, $m.CpuSysPct)
        $results.Add([pscustomobject]@{
            Platform   = "Windows"
            Target     = "Standalone App"
            Service    = $Label
            Mode       = "standing"
            Url        = $startApp.AppID
            Procs      = $m.Procs
            WsMB       = $m.WsMB
            PrivMB     = $m.PrivMB
            CpuCorePct = $m.CpuCorePct
            CpuSysPct  = $m.CpuSysPct
        })
    } finally {
        if ($launched) {
            Get-Process pwahelper -ErrorAction SilentlyContinue | Where-Object { $before -notcontains $_.Id } | Stop-Process -Force -ErrorAction SilentlyContinue
            foreach ($pat in $ProcPatterns) {
                Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -match $pat -and ($before -notcontains $_.Id) } | Stop-Process -Force -ErrorAction SilentlyContinue
            }
            Start-Sleep -Seconds 2
        }
    }
}

$edgeExe = "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe"
$chromeExe = "$env:ProgramFiles\Google\Chrome\Application\chrome.exe"

# 1. Standalone Windows Store apps (standing)
Measure-StoreApp "Prime Video" "Prime Video" @("PrimeVideo","AmazonVideo","WWAHost")
Measure-StoreApp "Netflix" "^Netflix$" @("Netflix","WWAHost","ApplicationFrameHost")
Measure-StoreApp "SoundCloud" "SoundCloud" @("SoundCloud","WWAHost")

# 2. Single-tab Microsoft Edge (standing + operating)
Measure-IsolatedBrowser "Edge" $edgeExe "JioHotstar" "standing" "https://www.hotstar.com/in/home"
Measure-IsolatedBrowser "Edge" $edgeExe "YouTube" "standing" "https://www.youtube.com/"
Measure-IsolatedBrowser "Edge" $edgeExe "YouTube" "operating" "https://www.youtube.com/watch?v=aqz-KE-bpKQ"
Measure-IsolatedBrowser "Edge" $edgeExe "YouTube Music" "standing" "https://music.youtube.com/"
Measure-IsolatedBrowser "Edge" $edgeExe "YouTube Music" "operating" "https://music.youtube.com/watch?v=aqz-KE-bpKQ"

# 3. Single-tab Google Chrome (standing + operating)
Measure-IsolatedBrowser "Chrome" $chromeExe "JioHotstar" "standing" "https://www.hotstar.com/in/home"
Measure-IsolatedBrowser "Chrome" $chromeExe "YouTube" "standing" "https://www.youtube.com/"
Measure-IsolatedBrowser "Chrome" $chromeExe "YouTube" "operating" "https://www.youtube.com/watch?v=aqz-KE-bpKQ"
Measure-IsolatedBrowser "Chrome" $chromeExe "YouTube Music" "standing" "https://music.youtube.com/"
Measure-IsolatedBrowser "Chrome" $chromeExe "YouTube Music" "operating" "https://music.youtube.com/watch?v=aqz-KE-bpKQ"

# 4. Stream installed app (standing)
$streamExe = "$env:LOCALAPPDATA\Stream\stream.exe"
if (Test-Path $streamExe) {
    $beforeWv2 = @(Get-Process msedgewebview2 -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Id)
    $sp = Start-Process -FilePath $streamExe -PassThru
    try {
        $getStreamPids = {
            $ids = [System.Collections.Generic.List[int]]::new()
            Get-Process stream, stream-engine, stream-server -ErrorAction SilentlyContinue | ForEach-Object { $ids.Add($_.Id) }
            Get-Process msedgewebview2 -ErrorAction SilentlyContinue | Where-Object { $beforeWv2 -notcontains $_.Id } | ForEach-Object { $ids.Add($_.Id) }
            return ($ids | Select-Object -Unique)
        }
        $m = Sample-Pids $getStreamPids $SettleSec $SampleSec
        Write-Output ("MEASURED win | Stream     | {0,-14} | standing  | procs={1,2} | ws={2,6} MB | priv={3,6} MB | cpu={4,5}% (1-core) / {5,4}% sys" -f "Home (idle)", $m.Procs, $m.WsMB, $m.PrivMB, $m.CpuCorePct, $m.CpuSysPct)
        $results.Add([pscustomobject]@{
            Platform   = "Windows"
            Target     = "Stream"
            Service    = "Home (idle)"
            Mode       = "standing"
            Url        = $streamExe
            Procs      = $m.Procs
            WsMB       = $m.WsMB
            PrivMB     = $m.PrivMB
            CpuCorePct = $m.CpuCorePct
            CpuSysPct  = $m.CpuSysPct
        })
    } finally {
        Get-Process stream, stream-engine, stream-server -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
        Get-Process msedgewebview2 -ErrorAction SilentlyContinue | Where-Object { $beforeWv2 -notcontains $_.Id } | Stop-Process -Force -ErrorAction SilentlyContinue
        Start-Sleep -Seconds 2
    }
}

$results | ConvertTo-Json -Depth 4 | Set-Content -Path $OutJson -Encoding UTF8
Write-Output "BENCH_WIN_DONE count=$($results.Count) out=$OutJson"
