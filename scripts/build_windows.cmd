@echo off
setlocal enabledelayedexpansion
cd /d "%~dp0\.."

echo [BilaKey] Building Windows 64-bit single EXE...
where go >nul 2>nul
if errorlevel 1 (
  echo ERROR: Go is not installed. Install Go 1.22+ from https://go.dev/dl/
  exit /b 1
)

if not exist dist mkdir dist
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist\BilaKey.exe .\cmd\bilakey
if errorlevel 1 (
  echo ERROR: Build failed.
  exit /b 1
)

echo.
echo Build OK: dist\BilaKey.exe
for %%F in (dist\BilaKey.exe) do echo Size: %%~zF bytes
certutil -hashfile dist\BilaKey.exe SHA256
endlocal
