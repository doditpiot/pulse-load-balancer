@echo off
setlocal
cd /d "%~dp0\..\.."

start "backend api-1" cmd /k go run .\examples\backend -addr :9001 -name api-1
start "backend api-2" cmd /k go run .\examples\backend -addr :9002 -name api-2
start "backend api-3" cmd /k go run .\examples\backend -addr :9003 -name api-3

echo Demo backends started on ports 9001, 9002 and 9003.
echo Now run scripts\windows\run-pulse.bat in another terminal.
