# Kartan

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt i Stegen är byggt 2026-11-29.

Det här är steg 4 i [forslag.md](forslag.md), Kartan: djupet snett
ovanifrån i three.js, med Ormtornets kamera som följer vandraren nära,
murar av enskilda stenar, stengolv och facklor som fladdrar. Kartan fyller
hela fönstret, med loggen och knapparna ovanpå, som den platta kartan gör
nu. Chunkarna byggs när man närmar sig och släpps när man har gått.

Det som hör till steg 5, vandraren och varelserna, väntar: mörkret utanför
facklans sken, facklan som brinner ner, klasserna, varelserna och
fällorna.

## Varifrån det kommer

| Del | Varifrån | I Djupet |
| --- | --- | --- |
| Kamerans beteende: nivåerna, den mjuka zoomen, efterglidningen och rombens hörn som skärs av | Ormtornets `klient/src/karta.ts` (`rita`) och `web/map.js` (nivåerna) | `klient/src/kamera.ts`, med siffrorna i `data/kartan.json` |
| Kameraklassen: ortografisk längs diagonalen, hjulet, två fingrar och tryck på golvet | Grundens `klient/src/grund/kamera.ts` (ur Balen) | Står kvar i grunden och får mjuk följning och zoom, som inte vet något om Djupet |
| Texturerna, den målade ytan och konturerna | Grundens `klient/src/grund/stil.ts` | Som den är, med texturerna lagda efter läget i världen så att chunkarna möts utan skarvar |
| Ljusbilden och de närmaste ljusen som riktiga ljus | Balens `klient/src/karta3d.ts` | En ljusbild per chunk, och de sex facklor som står närmast mitten av bilden som ljus i three.js |
| Vandrarens modell | Ormtornets `klient/src/modeller.ts` | `klient/src/modeller.ts`, Djupets egen kopia. I det här steget bara vandraren med huva; klasserna och varelserna kommer i steg 5 |

Det kopierade skrivs om så att det står på egna ben, som i grunden.

## Det som syns när steget är klart

- **Djupet snett ovanifrån** i hela fönstret, med norr uppåt åt höger som
  i Ormtornet. Golvet är sten; murarna är låga och byggda av enskilda
  stenar, så att inget skyms. Rummen i salarna har murverk, grottorna en
  råare, mörkare sten.
- **Ingången** är en trappa upp mot ett ljus uppifrån, i vandrarens färg.
- **Korsningarna:** en rasad är en stenhög, en låst ett järngaller, en
  gömd ser ut som mur.
- **Facklorna** sitter på murarna i salarna och fladdrar. De sex som står
  närmast mitten av bilden lyser som riktiga ljus; de andra syns i
  ljusbilden. Grottorna har inga facklor och är mörkare.
- **Vandraren** bär en egen fackla, ett varmt ljus som följer figuren.
  Utanför allt ljus är djupet dunkelt men syns, tills mörkret kommer i
  steg 5.
- **Figurerna** är Ormtornets vandrare med huva, i sin färg, med namnet
  under. De går mjukt mellan rutorna i takten och vänder sig åt det håll
  de går.
- **Kameran** följer den egna vandraren och glider efter (160 ms). Nivåerna
  är Nära, Mellan och Långt, och Rummet, en nivå närmare, på telefonen.
  Mellan nivåerna är det en lång mjuk zoom (1,1 s); hjulet och två fingrar
  följer direkt. Knapparna + och − uppe till höger, och tangenterna Z, +
  och −. Nivån sparas i webbläsaren. Ormtornets Allt, "allt du har
  utforskat", blev pergamentet i steg 5c ([pergamentet.md](pergamentet.md)).
- **Ett tryck på golvet** går dit, som nu.
- **Den platta kartan** finns kvar för den som saknar WebGL.
- **Går det trögt** slås konturerna och skuggorna av och upplösningen
  sänks, som i båda spelen.

## Hur kartan byggs

### Chunkarna

- En ruta är en enhet i världen, x åt höger och y som z.
- Varje chunk byggs till en form per material: golvet, murarnas sidor,
  murarnas toppar, trappan och korsningarna. Bara murrutor som gränsar
  till golv byggs; berget bakom dem är ett mörkt plan.
- Chunkar inom två chunks från kamerans mitt byggs, högst en per bildruta
  så att det inte hackar, och de som är längre bort än tre släpps.
- Sidan har redan chunkarna inom två chunks från vandraren (steg 3).

### Facklorna i generatorn

Facklorna är innehåll och läggs av generatorn i Go, så att båda ser samma:

- I salarna sitter 1–3 facklor per rum på murar som vetter mot kameran
  (de norra och västra), aldrig två bredvid varandra. Grottorna har inga.
- Siffrorna står i `data/djupet.json`, och facklorna skickas med chunken
  som en lista med rutor.
- `-karta` ritar dem som gula prickar, och testerna ser att varje fackla
  sitter på en mur bredvid golv.

### Ljuset

- **Ljusbilden:** en bild per chunk med en pixel per ruta: hur mycket
  facklornas sken når dit. Golvet och murarna läser den, så att det går
  lika fort på telefonen.
- **De närmaste facklorna** som riktiga ljus i three.js, högst sex, och
  vandrarens egen fackla som ett sjunde. De fladdrar.
- **Månljuset** från Ormtornet blir ett svagt, kallt ljus uppifrån, så
  att djupet syns där inga facklor brinner. Steg 5 tar bort det och gör
  mörkret.

### Kameran

- Grundens `Kamera` får två saker som inte handlar om spelet: att följa
  en punkt med en efterglidning (`folj(p, ms)`) och att zooma mjukt till
  en höjd på en viss tid (`zoomaTill(halv, ms)`). Att dra för att flytta
  kartan slås av, eftersom kameran alltid följer vandraren.
- Djupets `kamera.ts` har nivåerna och rombens hörn: när kameran följer
  någon skärs utsnittets hörn av, så att det närmaste blir större, och på
  en smal skärm går den närmare.
- Nivåernas spann står i `data/kartan.json` i rutor tvärs över bilden:
  Rummet 9, Nära 13, Mellan 21, Långt 35 (fråga 2).

## Data

| Fil | Innehåll |
| --- | --- |
| `data/kartan.json` | Kamerans nivåer, tiderna för zoomen och efterglidningen, murarnas höjd, färgerna, facklornas och månens ljus och gränsen för när kartan går lättare |
| `data/djupet.json` | Facklorna per rum i salarna |
| `data/spelarsidan.json` | Nivåernas namn och knapparna |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar facklornas platser.
- **Robotarna** märker ingen skillnad; de läser tillståndet och inte
  kartan.
- **Webbläsarprovet** ser att kartan ritas i WebGL på dator och telefon,
  går med ett tryck på golvet (genom kameran, `skarmpunkt`), byter nivå
  med knapparna och tangenten Z, mäter bildrutan på telefonen, och tar
  bilder av kartan på båda.

## Stegen

Varje delsteg är en commit, och jag stannar när allt är byggt.

1. **Facklorna i generatorn,** med data, tester och `-karta`. Byggt
   2026-11-29.
2. **Kameran i grunden:** mjuk följning och zoom, och dragen av. Byggt
   2026-11-29: `glid`, `zoomaTill` med `steg`, `vidZoom` och
   `dragning`.
3. **Kartan:** `klient/src/karta3d.ts` med chunkarna, murarna, golvet,
   trappan, korsningarna, ljuset, facklorna och figurerna, och
   `kamera.ts` med nivåerna. *Prova:* `./starta.sh` och två flikar. Byggt
   2026-11-29. Två saker blev annorlunda än planen: nivåerna ligger i
   `karta3d.ts` och inte i en egen `kamera.ts`, eftersom de är få rader;
   och ljusbilden är en för området runt kameran (fem gånger fem chunks)
   i stället för en per chunk, så att skenet går över chunkarnas kanter
   utan skarvar. Rombens hörn skärs inte av; nivåernas spann gör samma
   sak i en värld utan rum.
4. **Lättare när det går trögt, den platta kartan utan WebGL,
   webbläsarprovet och dokumentationen.** Byggt 2026-11-29. Kartan går
   lättare när medianen av 40 bildrutor är över 40 ms. Webbläsarprovet
   ser att kartan ritas i WebGL och fyller fönstret på dator och telefon,
   trycker på en ruta genom kameran, byter nivå med Z och knappen +, och
   mäter bildrutan på telefonen: runt 32 ms i Chromiums programritade
   WebGL, som är långsammare än en riktig telefon. Inga fynd på båda
   språken.

## Frågor och förslag

1. **Murarnas höjd.** Murarna i Djupet är hela rutor, inte tunna väggar
   som i Ormtornet, så höga murar skulle skymma golvet bakom dem.
   *Förslag:* alla murar låga, ungefär en halv ruta, med en ljusare topp,
   och bara murrutor som gränsar till golv byggs. Det liknar Ormtornets
   låga murar och Balens låga innerväggar.
2. **Nivåerna.** *Förslag:* Rummet 9 rutor tvärs över (bara på
   telefonen), Nära 13, Mellan 21, Långt 35. Nära är förvalt på datorn
   och Rummet på telefonen. Allt kommer i steg 5.
3. **Vandrarens modell.** *Förslag:* Ormtornets vandrare med huva för
   båda tills klasserna kommer i steg 5, med namnet under figuren.
4. **Facklorna.** *Förslag:* 1–3 per rum i salarna, på norra och västra
   murarna, inga i grottorna, och de sex närmaste som riktiga ljus.
5. **Dra för att flytta kartan.** *Förslag:* nej, kameran följer alltid
   den egna vandraren, som i Ormtornet. Hjulet, två fingrar och knapparna
   zoomar.
6. **Ljuset utanför facklorna.** *Förslag:* ett svagt månljus så att
   djupet syns överallt i det här steget. Mörkret och att bara se det
   facklan lyser upp kommer i steg 5.
7. **Den platta kartan.** *Förslag:* den står kvar bara för den som saknar
   WebGL, utan någon knapp för att byta.
