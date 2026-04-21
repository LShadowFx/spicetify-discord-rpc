# ==============================================================
# Spicetify Discord RPC - Instalador
# ==============================================================

Write-Host ""
Write-Host "  =====================================" -ForegroundColor Magenta
Write-Host "  Spicetify Discord RPC - Instalador" -ForegroundColor Cyan
Write-Host "  =====================================" -ForegroundColor Magenta
Write-Host ""

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

# 1. Verificar que Spicetify existe
$SpicetifyDir = "$env:APPDATA\spicetify\Extensions"
if (-Not (Test-Path $SpicetifyDir)) {
    Write-Host "[ERROR] Spicetify no encontrado. Instala Spicetify primero: https://spicetify.app" -ForegroundColor Red
    Pause
    Exit
}

# 2. Verificar que el exe existe
$ExePath = "$ScriptDir\sidecar\spicetify-rpc.exe"
if (-Not (Test-Path $ExePath)) {
    Write-Host "[ERROR] No se encontro spicetify-rpc.exe en sidecar/. Descarga el release completo." -ForegroundColor Red
    Pause
    Exit
}

# 3. Copiar extension JS a Spicetify
Write-Host "[1/3] Instalando extension en Spicetify..." -ForegroundColor Yellow
Copy-Item "$ScriptDir\extension\rpc.js" -Destination "$SpicetifyDir\rpc.js" -Force
Invoke-Expression "spicetify config extensions rpc.js"
Invoke-Expression "spicetify apply"
Write-Host "  OK" -ForegroundColor Green

# 4. Crear config.json si no existe
Write-Host "[2/3] Verificando configuracion..." -ForegroundColor Yellow
$ConfigPath = "$ScriptDir\sidecar\config.json"
if (-Not (Test-Path $ConfigPath)) {
    $defaultConfig = @"
{
  "client_id": "1495982264666816563",
  "state_format": "{bar}",
  "details_format": "{title} - {artist}",
  "large_image": "{image}",
  "small_image": "",
  "button_text": ""
}
"@
    Set-Content -Path $ConfigPath -Value $defaultConfig
    Write-Host "  config.json creado" -ForegroundColor Green
} else {
    Write-Host "  config.json ya existe, se mantiene" -ForegroundColor Green
}

# 5. Crear acceso directo en Startup para autoarranque
Write-Host "[3/3] Configurando inicio automatico..." -ForegroundColor Yellow
$WshShell = New-Object -comObject WScript.Shell
$ShortcutPath = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\SpicetifyRPC.lnk"
$Shortcut = $WshShell.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = $ExePath
$Shortcut.WorkingDirectory = "$ScriptDir\sidecar"
$Shortcut.WindowStyle = 7
$Shortcut.Save()
Write-Host "  OK" -ForegroundColor Green

# 6. Iniciar ahora
Write-Host ""
Write-Host "  Instalacion completada." -ForegroundColor Green
Write-Host "  Iniciando servicio RPC..." -ForegroundColor Cyan
Start-Process $ExePath
Write-Host "  Abre Spotify y reproduce algo. Listo." -ForegroundColor White
Write-Host ""
Pause
