# Djupet

En oändlig dungeon crawler för två spelare, eller en spelare och en AI, i
webbläsaren. Två vandrare går ner samma natt, var och en genom sin egen
ingång, och vet bara att den andra finns där nere någonstans. Spelet går
i realtid på ett rutnät, och världen genereras från fröet.

Djupet är ett arbetsnamn. Idén står i [docs/forslag.md](docs/forslag.md),
och varje steg får en egen plan i `docs/`. Inget är byggt än: planen för
första steget, grunden, står i [docs/grunden.md](docs/grunden.md) och
väntar på godkännande.

Djupet är inspirerat av två tidigare projekt, Ormtornet och Balen.

## Vad som behövs

- Go 1.27 eller senare
- Node 22 eller senare, för klienten och robotarna

## Starta

Kommer med steg 1:

```bash
./starta.sh
```

Skriptet bygger klienten och Go-programmet och öppnar värdsidan på
<http://localhost:8080/vardsida.html>.

## Struktur

- `grund/` grunden i Go: nätet, platserna, fröet, språken, datafilerna och
  ögonblicksbilden, som inte vet något om spelet
- `klient/` klienten i TypeScript, byggd med Vite (inget byggt checkas in)
  - `klient/src/grund/` grunden i TypeScript: skalet, workern och WebRTC
- `data/` och `data/en/` allt innehåll, på svenska och engelska
- `verktyg/` kontrollerna, robotarna och webbläsarprovet
- `docs/` förslaget och planerna

## Licens

MIT. Licensfilerna kommer med steg 1.
