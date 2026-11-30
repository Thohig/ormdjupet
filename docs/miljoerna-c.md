# Plan: miljöerna, del C: landmärkena

Användaren bad om del C 2026-11-30, efter att del A
([miljoerna.md](miljoerna.md)) och del B ([miljoerna-b.md](miljoerna-b.md))
var byggda, och sa ja till alla förslagen samma dag. Allt är byggt
(Byggt, sist).

Temana och terrängen gör att djupet skiftar, men inget ställe är *ett
ställe*. Ett **landmärke** är en färdigritad plats med ett namn, som
dyker upp sällan: den sjunkna brunnen, det gamla lägret, den tomma
tronen. Det ger spelarna något att säga till varandra (”vi möts vid
brunnen”), något att sätta en nål vid, och något för krönikan att minnas.

## 1. Platserna i datan

En ny fil, `data/platser.json`, med namnen i `data/en/platser.json`. Varje
plats har:

- `id` och `namn` (”den sjunkna brunnen”).
- `teman`: temana den kan ligga i, och `fran`: hur många chunks från
  närmaste ingång den tidigast kommer.
- `vikt`: hur ofta den lottas bland de platser som passar.
- `ritning`: platsen som rader av tecken, högst 18 × 18:
  - `#` mur, `.` golv, `~` grunt och `w` djupt vatten, `_` klyfta,
  - `+` en **öppning**, som generatorn binder ihop med resten av chunken,
  - `k` en kista, `l` en lös fackla, `F` en väggfackla,
  - och bokstäver ur platsens egen `dekor`, till exempel `"s": "staty"`.

`chans` överst i filen är hur ofta en chunk får en plats (förslag 0,05,
ungefär en på tjugo chunks), och aldrig två grannar.

## 2. De första platserna

| Plats | Teman | Vad den är |
| --- | --- | --- |
| Den sjunkna brunnen | salarna, kryptorna | ett runt rum med djupt vatten i mitten och fyra pelare |
| Det gamla lägret | gruvan, grottorna | en öppen plats med en kall eldstad, tält och en kista |
| Den tomma tronen | kryptorna | en lång sal med pelarrader, statyer och en tron längst in |
| Den underjordiska sjön | grottorna, svampdjupet | en stor grotta med djupt vatten och en smal udde ut i det |
| Den långa bron | gruvan, grottorna | en klyfta tvärs över, med en bro på en ruta |
| Svampkatedralen | svampdjupet | en hög grotta full av lysande jättesvampar |
| Det tomma boet | svampdjupet | ett runt rum med benhögar och djupa märken i stenen (fråga 4) |

Nya dekortyper: **eldstaden**, **tältet** och **tronen**, med figurer i
`klient/src/dekor.ts`.

## 3. Generatorn

När chunkens salar eller grottor är byggda, och innan vattnet, klyftorna,
kistorna, varelserna och dekoren läggs ut:

1. Chunken lottar om den får en plats (`chans`, temat, avståndet, ingen
   plats i en granne och aldrig i en ingångschunk).
2. Platsen vrids ett lottat kvarts varv och kanske speglas, och läggs mitt
   i chunken, minst tre rutor från kanten.
3. Ritningen skriver över rutorna, och öppningarna binds ihop med chunkens
   punkter med korridorer, som rummen i dag.
4. Resten av generatorn lägger inget eget innanför platsens ruta: ingen
   tjärn, klyfta, slumpad kista, fälla eller dekor där.

Testet från del A, att allt i chunken hänger ihop, gäller också med
platserna. `Chunk.Plats` säger vilken plats och var, så att sidan och
krönikan vet.

## 4. Det man märker

- **Loggen:** första gången man ser platsen står ”Du har kommit till den
  sjunkna brunnen.”, som när man kommer in i ett nytt tema.
- **Pergamentet:** platsens namn står i bläck vid platsen, när man har
  sett den eller ritat av den från den andra.
- **Krönikan:** möttes de vid en plats står det ”Ni möttes vid den
  sjunkna brunnen.”, och platserna står på krönikans karta.
- **AI:n** (fråga 3): en AI som letar efter den andra och har sett en
  plats går dit och väntar en stund, en gång, som en människa skulle
  göra.

## Prova

- Go-tester: ritningarna i datan är giltiga (bara kända tecken, minst en
  öppning, inte för stora); en plats hänger ihop med chunken i alla
  vridningar; ingen plats i en ingångschunk eller två grannar; inget
  slumpat ligger innanför en plats; loggraden kommer en gång; krönikan
  säger var de möttes.
- `go run . -karta` med några frön, och `-simulera` räknar platserna och
  mäter att mötena och dödsfallen inte har blivit sämre.
- Robotarna, webbläsarprovet på båda språken och, eftersom krönikan och
  AI:n ändras, mötesprovet.

En commit för generatorn och platserna, och en för loggen, pergamentet,
krönikan och AI:n.

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Är platserna rätt?** *Förslag:* de sju i tabellen. Fler kan läggas
   till i datan utan att röra koden.
2. **Hur sällsynta?** *Förslag:* ungefär en på tjugo chunks, så att man
   hittar en eller två under en vandring.
3. **Ska AI:n vänta vid en plats?** *Förslag:* ja, en gång och en kort
   stund, när den letar efter den andra. Det gör mötena lite vanligare,
   och simuleringen visar hur mycket.
4. **Ska en plats antyda djupets hemlighet?** *Förslag:* ja, det tomma
   boet, långt bort och sällsynt: något mycket stort har legat där, men
   inget säger vad. Inga ormar.
5. **Ska platsen ge ett spelkort?** *Förslag:* nej, bara loggraden, som
   för temana; korten är för det som ändrar vandraren.

## Byggt

Allt är byggt 2026-11-30 (`platser.go`, `data/platser.json`), med de här
ändringarna:

- **Ritningens bokstäver:** en stor bokstav står i en mur (hög dekor),
  en liten på golvet. En hög sak som efter vridningen inte har en mur mot
  kameran ställs på golvet bredvid; en väggfackla utan en sådan mur
  försvinner.
- **Öppningarna** binds till närmaste golv utanför platsen, och sedan
  gräver generatorn gångar tills allt i chunken hänger ihop igen, utanför
  platsen. Testet att allt hänger ihop gäller också med platserna.
- **Dekoren:** fyra nya typer, **eldstaden**, **tältet**, **tronen** och
  **fårorna**. Jättesvampen kan stå på golvet, och lyser då från sin egen
  ruta.
- **Pergamentet** skriver namnet i bläck med en kant i papperets färg,
  så att det går att läsa över murarna.
- **AI:n** väntar `vanta_plats_sekunder` (20–75 efter personligheten)
  vid en plats den har sett, en gång vid varje, så länge den inte har
  mött den andra.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001: Sällan 18–20 %,
Ibland 27–50 %, Ofta 72–75 %, och 22–29, 21–25 och 17–19 döda av 120.
Det är ungefär som med skenet; fröna spretar. `-simulera 200 -mote
ibland` ger 5,6 platser per frö inom sex rader, ungefär en på tjugo
chunks.

**Mötesprovet** byttes 2026-11-30 mot ett som inte hänger på slumpen:
servern startas med `-provmote` (`provmote.go`), som ställer den andra
vandraren nära den första bakom en mur när de går ner, och en dator och
en telefon spelar var sin vandrare. Det provar det stora kortet, att ge
ett föremål och guld, och krönikans möte, gåvor och närmast, på ungefär
en minut i stället för 10–15. Det gamla gav falska fynd när vandringen i
webbläsaren gick annorlunda än i simuleringen.
