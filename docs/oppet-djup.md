# Plan: ett öppet djup, utan rämnan

Användaren frågade 2026-11-30 om rämnan verkligen behövs, och bad om en
plan för att ta bort den. Hen sa ja till alla förslagen samma dag (sist)
och bad att det här byggs före miljöerna.

## Varför

Rämnan kom till i steg 3 ([generatorn.md](generatorn.md), fråga 1) för
att mötesläget skulle styra hur ofta man möts: utan den kan man alltid gå
runt. Men den har kostat mer än den har gett:

- **Mötena är för sällsynta** ([todo.md](todo.md)), och rämnan är en av
  två orsaker ([losa-tradar.md](losa-tradar.md)). Bara 49–70 av 120
  AI-vandrare kom över den, och Ibland och Ofta når inte målen (27–30 %
  och 32–42 % mot 35–50 % och 60–75 %).
- **Den syns inte.** Man möter en mur som aldrig tar slut, utan att
  förstå varför. Det är en spärr och inte en plats.
- **Avståndet styr redan.** Mötesläget lottar hur långt isär ingångarna
  ligger, och det räcker för att Sällan och Ofta ska skilja sig.

Vandrarna har redan ett gemensamt djup; det här tar bort muren mitt i
det. Det man förlorar är att spelledaren kan *garantera* att mötena blir
sällsynta: i ett öppet djup kan två som har tur hitta varandra tidigt
även i Sällan. Det är priset, och det passar spelets idé att mötet ska
vara en lättnad.

## 1. Djupet

- `ramna`, `korsning`, `lottaKorsning` och kartan `kors` tas bort ur
  `djupet.go`. Kanten mellan rämnans två chunkkolumner får portar som
  alla andra kanter (`kantportar`).
- `delKorsning` och `delSakerKorsning` blir oanvända platser i listan
  över delar (`_`), så att slumpen för portarna, ingångarna och
  varelserna inte flyttas. Ett frö ger då samma djup som i dag, utom
  längs den gamla rämnan.
- `per_rader`, `oppen` och `saker_inom` försvinner ur mötesläget i
  `data/djupet.json`, och `stangda` med dem (se 3).

## 2. Mötesläget

Mötesläget styr bara var ingångarna ligger:

- `ingangar_avstand`: hur många chunks isär, som i dag.
- `ingangar_rader` (nytt): hur många chunkrader ingångarna får ligga
  isär norr–söder, lottat. I dag ligger de alltid på samma rad, så att
  AI:n och en människa som går rakt mot den andra hittar varandra lätt.
  En förskjutning i Sällan gör att man måste leta.

Startvärdena, som simuleringen sedan justerar mot målen i
[losa-tradar.md](losa-tradar.md) (10–20 %, 35–50 %, 60–75 %):

| Mötesläge | Avstånd i chunks | Rader isär |
| --- | --- | --- |
| Sällan | 6–9 | 0–2 |
| Ibland | 4–6 | 0–1 |
| Ofta | 2–3 | 0 |

`Avstand` (hur långt från närmaste ingång) och allt som läser den
(varelserna, facklorna, skatterna) fungerar som förut.

## 3. De stängda korsningarna

Rutorna för ras (`%`), galler (`=`) och den gömda passagen (`?`) har
modeller, färger och en plats på pergamentet, men ingen regel: de är
murar som ser annorlunda ut. **Förslag (fråga 1):** de stannar som
**stängda portar** på vanliga kanter mellan chunks, med chansen
`stangd_port` (ungefär 0,1) per port, men bara på en kant som har minst
två portar. Då hänger djupet alltid ihop, och rasen och gallren blir
ledtrådar om att det finns något bakom, och en plats att bygga det som
kräver två på senare ([ideer.md](ideer.md)).

## 4. AI:n

- `aiKorsning` och `aiKorsningar` tas bort, och `vanta_korsning_sekunder`
  ur `data/ai.json`. Det fanns bara för att korsningen var den enda vägen
  över.
- `kantPoang` drar redan AI:n mot den andras håll och nära ingångarnas
  rad. Med `ingangar_rader` behöver den hellre dra mot den andras ingång
  än mot raden, och det mäts.
- Spåren, ljuden och tecknen leder den som förut.

## 5. Sidorna och verktygen

- `forkl_mote` på värdsidan (svenska och engelska) säger att Möten
  avgör hur långt isär ingångarna ligger.
- Pergamentet ritar de stängda portarna som det ritar korsningarna nu,
  och kartbilden (`go run . -karta`) tappar det röda strecket.
- `-simulera` tappar raderna om rämnan och korsningarna, och skriver i
  stället hur nära vandrarna kom varandra (som `narmast` i krönikan) och
  efter hur lång tid de möttes.
- ”Era vägar korsades” i krönikan och korsningen i spåren (där tre vägar
  möts) har inget med rämnan att göra och står kvar.
- CLAUDE.md: rämnan och korsningarna tas bort under Ord, och mötesläget
  skrivs om. [generatorn.md](generatorn.md) och
  [losa-tradar.md](losa-tradar.md) får en rad om att rämnan togs bort
  här. I [miljoerna.md](miljoerna.md) försvinner avgrunden vid rämnan ur
  del B.

## Prova

- Go-tester: alla kanter har portar, och en stängd port finns bara där
  kanten har en öppen till; man kan gå från den ena ingången till den
  andra (en sökning inom ett begränsat område) för många frön och alla
  mötesägen; `ingangar_rader` håller sig inom sina gränser; AI:n och
  bilden utan korsningarna. Testerna om rämnan tas bort.
- `-simulera 60 -ai 2` med fröna 1001 och 2001, före och efter, med en
  tabell som den i [losa-tradar.md](losa-tradar.md): hur ofta de möttes,
  hur tidigt, och hur många som dog. Siffrorna i 2 justeras tills målen
  nås, och det skrivs upp.
- `verktyg/kontroll.sh`, robotarna, webbläsarprovet på båda språken och
  mötesprovet.

En commit för steget, och [todo.md](todo.md) uppdateras om mötena.

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Ska rasen och gallren bli kvar** som stängda portar (förslaget),
   eller tas bort helt, med modellerna och rutorna?
2. **Ska ingångarna kunna ligga på olika rader** (`ingangar_rader`),
   eller alltid på samma som i dag? *Förslag:* olika i Sällan och
   Ibland, samma i Ofta.
3. **Är det rätt att Sällan inte längre kan garantera sällsynta möten?**
   *Förslag:* ja; avståndet och raderna gör dem sällsynta nog, och
   simuleringen visar hur ofta.
4. **Före eller efter miljöerna?** *Förslag:* före. Det är mindre, det
   ändrar hur ofta man möts, och mätningarna för miljöerna görs då på
   djupet som det blir.

## Byggt

Allt i planen är byggt 2026-11-30, med svaren på frågorna och de här
ändringarna:

- **`stangda`** står kvar i `data/djupet.json`, som vikterna för de
  stängda portarnas sorter, bredvid den nya `stangd_port` (0,1).
- **AI:n** drar sig mot den andras ingång och håller sig nära linjen
  mellan ingångarna (`kantPoang`), i stället för nära sin egen rad.
- **Simuleringen** skriver hur många som kom halvvägs till den andras
  ingång i stället för raden om rämnan. Hur nära de kom och efter hur
  lång tid de möttes skrev den redan.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001 (120 vandringar per
läge), med startvärdena i 2, som inte behövde ändras:

| Mötesläge | Möttes före | Möttes nu | Målet | Sekunder till mötet (median) | Dog nu (före) |
| --- | --- | --- | --- | --- | --- |
| Sällan | 17–22 % | 13–23 % | 10–20 % | 189–239 (255–297) | 24–25 (24–26) av 120 |
| Ibland | 33–38 % | 40–50 % | 35–50 % | 148–160 (206–270) | 8–13 (15–21) av 120 |
| Ofta | 47–60 % | 72–78 % | 60–75 % | 82–88 (207–217) | 13–21 (9–21) av 120 |

Ibland når nu målet, och Ofta går en aning över det. Mötena kommer
tidigare, och Sällan är som förut. Färre dör i Ibland, eftersom AI-vandrarna finner varandra innan de
går långt.
