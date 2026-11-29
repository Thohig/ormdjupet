#!/bin/sh
# Lämnar ut den byggda sidan (verktyg/bygg-sida.sh) på hela wifit, som
# GitHub Pages gör, för att prova skalet och länken lokalt.
#
#   verktyg/servera.sh              mappen sida/ på port 8000
#   verktyg/servera.sh 8001 ut      mappen ut/ på port 8001
#
# Spelledaren öppnar http://localhost:8000/ på den här datorn, och länken
# under Bjud in fungerar sedan för den andra, var hen än är, så länge
# spelledarens flik är öppen. Den som provar från en telefon på samma
# wifi kan också öppna sidan direkt på datorns adress.
set -e
cd "$(dirname "$0")/.."
port="${1:-8000}"
mapp="${2:-sida}"
if [ ! -f "$mapp/djupet.wasm" ]; then
  echo "Sidan är inte byggd. Kör först: verktyg/bygg-sida.sh $mapp"
  exit 1
fi
echo "Spelledaren öppnar: http://localhost:$port/"
for ip in $(ifconfig 2>/dev/null | awk '/inet / && $2 != "127.0.0.1" {print $2}'); do
  echo "På samma wifi:      http://$ip:$port/"
done
exec python3 -m http.server "$port" --bind 0.0.0.0 -d "$mapp"
