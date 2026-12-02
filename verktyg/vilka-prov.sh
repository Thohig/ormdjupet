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

# Webbläsarprovet spelar en hel vandring, så det behövs för allt utom
# dokumenten, testerna och verktygen själva (docs/ensam.md, där
# mötesprovet, provet av samma frö och robotarna togs bort).
spelet='^(klient/|grund/|data/|[a-z]+\.go$|verktyg/(webbprov|bygg-sida|servera)\.)'

inga=1
visa() {
  f=$(printf '%s\n' "$filer" | grep -E "$2" | grep -v '_test\.go$' | head -n 1)
  if [ -n "$f" ]; then
    printf '%s, för %s\n' "$1" "$f"
    inga=0
  fi
}
visa "webbläsarprovet" "$spelet"
if [ $inga = 1 ]; then
  echo "Bara kontroll.sh behövs."
fi
