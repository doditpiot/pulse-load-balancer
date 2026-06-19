@echo off
setlocal
cd /d "%~dp0\..\.."

if not exist bin\pulse.exe call scripts\windows\build.bat
bin\pulse.exe -config config.json
