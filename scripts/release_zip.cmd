@echo off
setlocal
cd /d "%~dp0\.."
call scripts\build_windows.cmd
if errorlevel 1 exit /b 1
powershell -NoProfile -ExecutionPolicy Bypass -Command "Compress-Archive -Path dist\BilaKey.exe -DestinationPath dist\BilaKey_Windows64_SingleEXE.zip -Force"
echo Release ZIP: dist\BilaKey_Windows64_SingleEXE.zip
endlocal
