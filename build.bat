@echo off
REM Build del Administrador de Podman para Windows.
REM Genera build\bin\podman-launcher.exe junto con la carpeta templates\.
REM
REM Requisitos:
REM   - Go 1.22 o superior:           https://go.dev/dl/
REM   - Wails v2:                      go install github.com/wailsapp/wails/v2/cmd/wails@latest
REM   - WebView2 Runtime (preinstalado en Windows 11):
REM                                    https://developer.microsoft.com/microsoft-edge/webview2/

setlocal
set ROOT=%~dp0
cd /d "%ROOT%"

where wails >nul 2>nul
if errorlevel 1 (
  echo [error] No encuentro la herramienta `wails` en el PATH.
  echo Instalala con: go install github.com/wailsapp/wails/v2/cmd/wails@latest
  exit /b 1
)

echo === wails build -platform windows/amd64 ===
wails build -platform windows/amd64 -clean -trimpath
if errorlevel 1 (
  echo [error] wails build fallo.
  exit /b 1
)

echo === Copiando carpeta templates\ junto al ejecutable ===
if not exist "build\bin\templates" mkdir "build\bin\templates"
xcopy /E /I /Y "templates\*" "build\bin\templates\" >nul

echo.
echo Build OK -> build\bin\podman-launcher.exe
echo Recuerda colocar los .zip de plantillas en build\bin\templates\ junto al .exe.
endlocal
