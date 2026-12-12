@echo off
REM Pokretanje na Windowsu.
REM   run.bat          -> pretraga s obavijestima (svaki sat)
REM   run.bat -once    -> jednokratna pretraga, rezultati u konzoli i CSV
cd /d "%~dp0"

where go >nul 2>nul
if errorlevel 1 (
  echo Go nije instaliran. Preuzmi ga sa https://go.dev/dl/ pa pokreni ponovo.
  exit /b 1
)

if not exist config.json (
  copy config.example.json config.json >nul
  echo Napravljen je config.json. Otvori ga i upisi svoj SMTP email i lozinku
  echo ^(ili postavi OLX_SMTP_PASS^), pa pokreni run.bat ponovo.
  exit /b 0
)

go run . %*
