#!/bin/sh
# Kör alla kontroller innan en commit (docs/grunden.md).
#
#   verktyg/kontroll.sh
#
# Kräver Go och Node 22 eller senare. Klientens paket installeras med
# npm ci första gången.
set -e
cd "$(dirname "$0")/.."

steg() { printf '\n== %s\n' "$1"; }

steg "Formateringen (gofmt)"
fel=$(gofmt -l .)
if [ -n "$fel" ]; then
  echo "Kör gofmt -w på:"
  echo "$fel"
  exit 1
fi

steg "go vet"
go vet ./...

steg "go vet för WebAssembly"
GOOS=js GOARCH=wasm go vet ./...

steg "Go-testerna"
go test -race ./...

# Grunden får inte bero på spelet: inga importer av djupet/... utanför
# djupet/grund i grund/, och inga importer utanför src/grund/ i
# klient/src/grund/.
steg "Grunden vet inget om spelet"
fel=$(grep -rnE '"djupet(/[^"]*)?"' --include='*.go' grund | grep -vE '"djupet/grund(/[^"]*)?"' || true)
fel2=$(grep -rnE "from +['\"]\.\./\.\.|from +['\"]\.\./[^.]" klient/src/grund || true)
if [ -n "$fel$fel2" ]; then
  echo "Grunden importerar något från spelet:"
  [ -n "$fel" ] && echo "$fel"
  [ -n "$fel2" ] && echo "$fel2"
  exit 1
fi
echo "ok"

# Ormdjupet är fristående: de tidigare projekten nämns bara i docs/, i
# CLAUDE.md och på README:s rad om inspirationen. Namnen skrivs i delar
# så att raden här inte hittar sig själv.
steg "Fristående"
namn="$(printf 'ba%s' 'len')|$(printf 'orm%s' 'tornet')"
fel=$(git ls-files --cached --others --exclude-standard \
  | grep -vE '^(docs/|CLAUDE\.md$|klient/package-lock\.json$)' \
  | while read -r f; do [ -f "$f" ] && grep -niHE "$namn" "$f" || true; done \
  | grep -viE '^README\.md:[0-9]+:Ormdjupet är inspirerat av' || true)
if [ -n "$fel" ]; then
  echo "De tidigare projekten nämns här:"
  echo "$fel"
  exit 1
fi
echo "ok"

if [ -f main.go ]; then
  steg "Datafilerna"
  go run . -kontrollera
fi

steg "Klienten (tsc och Vite)"
cd klient
[ -d node_modules ] || npm ci
npm run bygg
cd ..

if [ -f verktyg/textkontroll.prov.mjs ]; then
  steg "Textkontrollen"
  node verktyg/textkontroll.prov.mjs
fi

if [ -f verktyg/nycklar.mjs ]; then
  steg "Textnycklarna"
  node verktyg/nycklar.mjs
fi

if ls verktyg/*.mjs >/dev/null 2>&1; then
  steg "Verktygens skript"
  for f in verktyg/*.mjs; do node --check "$f"; done
  echo ok
fi

printf '\nAllt är i ordning.\n'
