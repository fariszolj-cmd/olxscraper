#!/usr/bin/env bash
# Pokretanje na Linuxu i macOS-u.
#   ./run.sh          -> pokreće pretragu s obavijestima (svaki sat)
#   ./run.sh -once    -> jednokratna pretraga, rezultati u konzoli i CSV
set -e
cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
  echo "Go nije instaliran. Preuzmi ga sa https://go.dev/dl/ pa pokreni ponovo."
  exit 1
fi

if [ ! -f config.json ]; then
  cp config.example.json config.json
  echo "Napravljen je config.json. Otvori ga i upiši svoj SMTP email i lozinku"
  echo "(ili postavi OLX_SMTP_PASS), pa pokreni ./run.sh ponovo."
  exit 0
fi

exec go run . "$@"
