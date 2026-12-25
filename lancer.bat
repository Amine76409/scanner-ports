@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo.
echo   Scanner de ports. Entree = ton PC.
set CIBLE=127.0.0.1
set /p CIBLE=  Adresse de la machine (ou de ta VM) : 
set PORTS=connus
set /p PORTS=  Ports (connus, tous, ou 1-1000) : 
go run . -cible "%CIBLE%" -ports "%PORTS%"
pause
