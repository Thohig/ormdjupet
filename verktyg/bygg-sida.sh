#!/bin/sh
# Bygger Ormdjupet som en sida, som på GitHub Pages (docs/grunden.md): sidorna
# från klient/ med Vite i läget sida, spelet byggt till WebAssembly
# (djupet.wasm) och Go:s wasm_exec.js, i en mapp. Kvällen körs då i
# spelledarens flik, skalet, och den andra ansluter med länken över WebRTC.
#
#   verktyg/bygg-sida.sh            till mappen sida/
#   verktyg/bygg-sida.sh ut         till mappen ut/
#
# Prova med verktyg/servera.sh, som lämnar ut mappen på hela wifit.
set -e
cd "$(dirname "$0")/.."
mapp="${1:-sida}"
mkdir -p "$mapp"
mapp=$(cd "$mapp" && pwd) # hela sökvägen, eftersom Vite bygger från klient/

[ -d klient/node_modules ] || npm ci --prefix klient
(cd klient && npx tsc --noEmit && npx vite build --mode sida --outDir "$mapp" --emptyOutDir)
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$mapp/djupet.wasm" .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$mapp/"
echo "Ormdjupet är byggt i $mapp/ ($(du -h "$mapp/djupet.wasm" | cut -f1) för djupet.wasm)."
