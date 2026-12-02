# Plan: bara svenska och bara datorn

Användaren bad 2026-12-02 om att den engelska versionen avvecklas, så att
varje ändring bara behöver provas på ett språk, och sedan om att
mobilversionen avvecklas också. I dag står alla texter
både i `data/` och i `data/en/` (tolv filer), ett test kräver att allt är
översatt, och webbläsarprovet, mötesprovet och robotarna körs på båda
språken.

## Det som tas bort

- **`data/en/`** i sin helhet.
- **Språkvalet** på värdsidan (`klient/vardsida.html`,
  `klient/src/vardsida.ts`, `installningar.go`) och flaggan `-sprak` i
  `main.go`. En sparad inställning med `en` blir svenska utan fel.
- **Testet som kräver översättning**, och de delar av textkontrollen och
  `data.go` som läser `data/en/`.
- **Engelskan i proven**: argumentet `en` i `verktyg/webbprov.mjs` och
  `verktyg/motesprov.mjs`, och `-sprak en` för robotarna.
- **Texterna om engelska** i README, CLAUDE.md (Arbetssätt, språket) och
  i `data/vardsidan.json`.

## Mobilversionen

Användaren bad samma dag om att mobilversionen också avvecklas, och att
den som ansluter med en telefon varnas för att spelet är gjort för en
dator.

- **Varningen:** på en smal skärm eller med en pekskärm utan mus
  (`pointer: coarse`) står en rad överst på spelarsidan och värdsidan:
  ”Ormdjupet är gjort för att spelas på en dator. Det går att ansluta med
  telefonen, men allt får inte plats.” Man kan stänga den och spela
  ändå. Texten ligger i `data/spelarsidan.json`.
- **Det som tas bort:** det smala läget i stilen (raden med ikoner i
  botten, arken från botten, minikartan nere till höger, det som står
  kvar under säcken på telefonen) och kamerans nivå Rummet som bara
  fanns på telefonen. Kolumnen står alltid där, också på en smal skärm.
- **Proven:** den andra spelaren i webbläsarprovet och mötesprovet blir
  en andra dator i stället för en iPhone 13, och det som bara provade
  telefonen (tryck på golvet, arken, skärmen på telefonen) tas bort.
- **Det som står kvar:** kamerans nypa och drag i grunden
  (`klient/src/grund/kamera.ts`), och att ett tryck eller klick på golvet
  går dit. Det kostar inget och fungerar på en pekskärm på en dator.
- **Texterna:** CLAUDE.md (spelfönstret och kolumnen, minikartan,
  fönstren, Safari-regeln står kvar för datorn) och README.

## Det som står kvar

- **Grundens stöd för språk** (`grund/sprak.go`,
  `klient/src/grund/texter.ts`). Grunden vet inget om spelet och klarar
  flera språk; spelet har bara ett. Det gör det lätt att ta tillbaka
  engelskan senare, och grunden behöver inte röras.
- **Texterna i `data/`**, som förut. Allt innehåll ligger fortfarande i
  `data/`.

## Följder

- Spelet på GitHub Pages blir bara svenskt vid nästa push. Den som
  spelar på engelska i dag kan inte längre det.
- Översättningarna finns kvar i Git-historiken om de behövs igen, men de
  blir efter varje gång en text ändras.

## Ordningen

Steg 1 i [motet.md](motet.md) ligger utan commit. Jag föreslår att steg 1
checkas in först, provat bara på svenska, och att engelskan tas bort i en
egen commit efter det. Då behöver fyndet i det engelska webbläsarprovet
inte utredas för steg 1, men den troliga orsaken (knappen F nära en
eldstad, se [todo.md](todo.md)) kan slå till på svenska också, så provet
rättas ändå.

## Avgjort

Användaren godkände planen 2026-12-02 som den står: grundens stöd för
språk står kvar, steg 1 checkas in först och sedan engelskan och
mobilversionen i var sin commit, och varningen går att stänga.

## Frågorna som var

1. Ska grundens stöd för språk stå kvar, som ovan, eller tas bort helt?
2. Steg 1 först, och sedan engelskan och mobilversionen i var sin
   commit?
3. Ska varningen gå att stänga, som ovan, eller stå kvar hela tiden?

## Hur det blev: engelskan

Byggt 2026-12-02. `data/en/` är borttagen, `sprakkoder` har bara svenska,
och en sparad inställning med `en` blir svenska (`TestVardsidan`).
Flaggan `-sprak`, språkvalet på värdsidan, testerna som krävde
översättning och engelskan i webbläsarprovet, mötesprovet och
textkontrollen är borta. Webbläsarprovet tar fortfarande `sv` som andra
argument, så att en adress kan stå efter. Grundens stöd för språk står
kvar. Kontrollen, robotarna (21 sekunder) och webbläsarprovet (4
minuter) går igenom.

## Hur det blev: mobilversionen

Byggt 2026-12-02. Kolumnen står alltid där (`Fonstren` får `() => true`),
och det smala läget är borta ur stilen: raden med ikoner, arken,
minikartan nere till höger och telefonens ryggsäck som en lista. Det som
stod under `min-width: 900px` gäller nu alltid. Kamerans nivå Rummet,
`storlek_smal` för minikartan, spelkortens minikort på telefonen och
dockans hjälprad för telefonen är också borta.

Varningen (`klient/src/datorvarning.ts`) står överst, också över introt, på spelarsidan och
värdsidan när skärmen är smalare än 900 punkter eller pekaren är ett
finger (`pointer: coarse`), med knappen Spela ändå. Att den är stängd
sparas i `localStorage`.

Webbläsarprovet och mötesprovet spelar med två datorer, den andra på
1280 × 800. Klicket på golvet står kvar i stället för trycket. Proven går
igenom: webbläsarprovet på 4,5 minuter och mötesprovet på 50 sekunder.
