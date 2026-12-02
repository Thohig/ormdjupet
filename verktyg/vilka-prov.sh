#!/bin/sh
# Säger vilka prov en ändring behöver (docs/proven.md), efter reglerna i
# CLAUDE.md. Det läser vad som har ändrats sedan en bas, förval det som
# inte är pushat (origin/main), med det som inte är incheckat och nya
# filer, och skriver ett prov per rad med filen som gör att det behövs.
#
#   verktyg/vilka-prov.sh [bas]
#
# kontroll.sh behövs alltid före en commit och står inte med. De långa
# proven körs före en push, ett i taget (CLAUDE.md).
cd "$(dirname "$0")/.."

bas=${1:-origin/main}
if ! git rev-parse --verify -q "$bas" >/dev/null; then
  echo "Basen $bas finns inte." >&2
  exit 2
fi

filer=$( (git diff --name-only "$bas"; git diff --name-only; git ls-files --others --exclude-standard) | sort -u)
if [ -z "$filer" ]; then
  echo "Inget har ändrats sedan $bas."
  exit 0
fi

# forsta ger den första filen som matchar mönstret (grep -E), eller inget.
forsta() { printf '%s\n' "$filer" | grep -E "$1" | head -n 1; }

# Texterna, sidorna och grunden: robotarna och webbläsarprovet.
sidor='^(klient/|grund/|data/(spelarsidan|vardsidan|natet)\.json$|lobby\.go$|vard\.go$|wasm\.go$|main\.go$)'
# Mötet, gåvorna och krönikan: mötesprovet.
motet='^(gavor\.go|kronika\.go|provmote\.go|sparen\.go|nara\.go|tva\.go|klient/src/kronikan\.ts|data/(kronikan|sparen)\.json)$'
# AI:n, varelserna, striden och slumpen: provet av samma frö. Det är
# filerna som drar ur taktslumpen, och takten och fröet i grunden.
fro='^(ai|avtryck|djupet|drycker|gavor|natten|sparen|strid|tva|nara|vackelsen|vandring|varelser|vandringssimulering)\.go$|^grund/(fro|takt|simulering)\.go$|^data/(ai|varelser|strid|takt|djupet|natten)\.json$'

inga=1
visa() {
  f=$(forsta "$2")
  if [ -n "$f" ]; then
    printf '%s, för %s\n' "$1" "$f"
    inga=0
  fi
}
visa "robotarna" "$sidor"
visa "webbläsarprovet" "$sidor"
visa "mötesprovet" "$motet"
visa "provet av samma frö" "$fro"
if [ $inga = 1 ]; then
  echo "Bara kontroll.sh behövs."
fi
