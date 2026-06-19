@echo off
setlocal
cd /d "%~dp0\..\.."

if not exist bin mkdir bin

go build -trimpath -o bin\pulse.exe .\cmd\pulse
if errorlevel 1 (
    echo Build failed.
    exit /b 1
)

echo Built bin\pulse.exe
