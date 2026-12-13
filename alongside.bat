@echo off
setlocal
cd /d "%~dp0"
title Alongside local DEV
echo Starting Alongside (API + bridge + admin + Expo)… close this window to stop services.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0alongside.ps1"
echo.
echo Alongside services stopped.
pause