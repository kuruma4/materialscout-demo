@echo off
setlocal
cd /d "%~dp0"
if not exist dist\index.html (
  echo First build the offline demo with: npm run build
  pause
  exit /b 1
)
start "" "%~dp0dist\index.html"
