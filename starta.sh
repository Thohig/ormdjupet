#!/bin/sh
# Startar Ormdjupet med den lokala servern: bygger klienten om källkoden är
# nyare än bygget, bygger Go-programmet och öppnar värdsidan.
#
#   ./starta.sh            vanliga inställningar
#   ./starta.sh -ai 1      med AI-kamraten
#
# Alla flaggor som programmet förstår går att skicka med (README).
# Stäng kvällen med Ctrl+C eller knappen på värdsidan.
set -e
cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
	echo "Go saknas. Installera det med: brew install go"
	exit 1
fi
if ! command -v npm >/dev/null 2>&1; then
	echo "Node saknas. Installera det med: brew install node"
	exit 1
fi

[ -d klient/node_modules ] || npm ci --prefix klient
if [ ! -f klient/dist/index.html ] || [ -n "$(find klient/src klient/*.html klient/package.json klient/vite.config.ts -newer klient/dist/index.html 2>/dev/null)" ]; then
	echo "Bygger klienten ..."
	npm run --silent --prefix klient bygg
fi

echo "Bygger Ormdjupet ..."
go build -o djupet .
exec ./djupet -oppna "$@"
