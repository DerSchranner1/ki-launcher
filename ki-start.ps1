<#
  ki-start.ps1 - startet lokale KI fuers Coding mit dem passenden Modell
  Prueft freien RAM (nicht nur verbauten), waehlt Profil, startet Server + OpenCode.

  Aufruf:
    .\ki-start.ps1            # automatisch (Smart, wenn genug RAM frei)
    .\ki-start.ps1 -Profil schnell
    .\ki-start.ps1 -Profil smart
    .\ki-start.ps1 -NurPruefen   # zeigt nur Hardware + Entscheidung
#>
param(
  [ValidateSet('auto','schnell','smart')]
  [string]$Profil = 'auto',
  [switch]$NurPruefen,
  [int]$Kontext = 32768
)

$ErrorActionPreference = 'Stop'

# --- Modellkatalog (Groesse = RAM-Bedarf inkl. etwas Kontext, grob) ---
$Modelle = @(
  @{ Name='Qwen4-35B-A3B (IQ4_XS)'; Profil='smart';   BedarfGB=23; Weg='llama'
     Hf='unsloth/Qwen4-35B-A3B-GGUF:UD-IQ4_XS' },
  @{ Name='gpt-oss-20b';            Profil='schnell'; BedarfGB=15; Weg='ollama'
     Tag='gpt-oss:20b' },
  @{ Name='Qwen3.5-9B';             Profil='notfall'; BedarfGB=8;  Weg='ollama'
     Tag='qwen3.5:9b' }
)
$ReserveGB = 3   # Luft fuer Windows, damit nichts auf die Auslagerungsdatei faellt

function Get-Hardware {
  $os  = Get-CimInstance Win32_OperatingSystem
  $cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
  $gpu = Get-CimInstance Win32_VideoController | Select-Object -ExpandProperty Name
  [pscustomobject]@{
    CPU       = $cpu.Name.Trim()
    RamGesamt = [math]::Round($os.TotalVisibleMemorySize / 1MB, 1)
    RamFrei   = [math]::Round($os.FreePhysicalMemory / 1MB, 1)
    GPU       = ($gpu -join ', ')
  }
}

function Test-Befehl($n) { [bool](Get-Command $n -ErrorAction SilentlyContinue) }

$hw = Get-Hardware
Write-Host ""
Write-Host "CPU : $($hw.CPU)"
Write-Host "GPU : $($hw.GPU)"
Write-Host ("RAM : {0} GB gesamt, {1} GB gerade frei" -f $hw.RamGesamt, $hw.RamFrei)

$verfuegbar = $hw.RamFrei - $ReserveGB
$kandidaten = $Modelle | Where-Object { $_.BedarfGB -le $verfuegbar }

switch ($Profil) {
  'smart'   { $wahl = $Modelle | Where-Object Profil -eq 'smart' }
  'schnell' { $wahl = $Modelle | Where-Object Profil -eq 'schnell' }
  default   { $wahl = $kandidaten | Sort-Object BedarfGB -Descending | Select-Object -First 1 }
}

if (-not $wahl) {
  Write-Host ""
  Write-Warning ("Zu wenig freier RAM ({0} GB). Schliesse Browser/andere Programme und starte neu." -f $hw.RamFrei)
  exit 1
}
if ($wahl.BedarfGB -gt $verfuegbar) {
  Write-Warning ("$($wahl.Name) braucht ca. $($wahl.BedarfGB) GB, frei sind nur $($hw.RamFrei) GB. " +
                 "Windows lagert dann auf die SSD aus - das wird extrem langsam.")
  $antwort = Read-Host "Trotzdem starten? (j/n)"
  if ($antwort -ne 'j') { exit 1 }
}

Write-Host ""
Write-Host "Gewaehlt: $($wahl.Name)  (Profil: $($wahl.Profil), Bedarf ca. $($wahl.BedarfGB) GB)"

# Bessere Modelle fuer diese Hardware anzeigen, falls llmfit installiert ist
if (Test-Befehl 'llmfit') {
  Write-Host ""
  Write-Host "llmfit-Empfehlung zum Vergleich (neue Modelle tauchen hier zuerst auf):"
  llmfit recommend --use-case coding --limit 3
}

if ($NurPruefen) { exit 0 }

if (-not (Test-Befehl 'opencode')) {
  Write-Warning "OpenCode fehlt. Installer: https://opencode.ai"
  exit 1
}

if ($wahl.Weg -eq 'ollama') {
  if (-not (Test-Befehl 'ollama')) { Write-Warning "Ollama fehlt: winget install Ollama.Ollama"; exit 1 }
  ollama pull $wahl.Tag
  ollama launch opencode --model $wahl.Tag
}
else {
  if (-not (Test-Befehl 'llama-server')) { Write-Warning "llama.cpp fehlt: winget install llama.cpp"; exit 1 }

  $cfgDir = Join-Path $env:USERPROFILE '.config\opencode'
  New-Item -ItemType Directory -Force -Path $cfgDir | Out-Null
  $cfg = @{
    '$schema' = 'https://opencode.ai/config.json'
    provider  = @{
      lokal = @{
        npm     = '@ai-sdk/openai-compatible'
        name    = 'Lokal (llama.cpp)'
        options = @{ baseURL = 'http://127.0.0.1:8080/v1' }
        models  = @{ qwen4 = @{ name = $wahl.Name } }
      }
    }
    model = 'lokal/qwen4'
  } | ConvertTo-Json -Depth 6
  Set-Content -Path (Join-Path $cfgDir 'opencode.json') -Value $cfg -Encoding UTF8

  Write-Host "Starte llama-server (erster Start laedt ca. 20 GB herunter) ..."
  $srv = Start-Process llama-server -PassThru -WindowStyle Minimized -ArgumentList @(
    '-hf', $wahl.Hf,
    '--load-mode', 'mmap', '--lazy-mode', 'on',
    '-ot', 'per_layer_token_embd=CPU',
    '-c', $Kontext, '--host', '127.0.0.1', '--port', '8080'
  )

  Write-Host "Warte, bis das Modell geladen ist ..."
  $bereit = $false
  for ($i = 0; $i -lt 900; $i++) {
    try { Invoke-RestMethod 'http://127.0.0.1:8080/health' -TimeoutSec 2 | Out-Null; $bereit = $true; break }
    catch { Start-Sleep 2 }
  }
  if (-not $bereit) { Write-Warning "Server nicht bereit. Fenster von llama-server pruefen."; exit 1 }

  try { opencode }
  finally { Stop-Process -Id $srv.Id -ErrorAction SilentlyContinue }
}
