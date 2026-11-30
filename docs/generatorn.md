# Generatorn

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt i Stegen är byggt 2026-11-29.
Rämnan och korsningarna togs bort 2026-11-30 ([oppet-djup.md](oppet-djup.md)).

Det här är steg 3 i [forslag.md](forslag.md), Generatorn. Målet är att
den tomma ytan blir ett djup som aldrig tar slut: chunks på 32 × 32 rutor
som byggs från fröet och chunkens läge, med två ingångar långt isär och
korsningar mellan deras områden som spelledaren styr hur ofta de är
öppna. Det provas med en platt karta och med simulering. Murarna,
facklorna och Ormtornets kamera kommer i steg 4.

## Det som syns när steget är klart

- **Djupet på spelarsidan,** platt ovanifrån som ytan nu, men med golv,
  murar, rum, korridorer och grottor. Kartan fyller hela fönstret, med
  loggen, Gå upp och raden om läget ovanpå (fråga 4). Kameran följer den
  egna pricken som nu.
- **Väggarna stoppar.** Ett tryck på en ruta går dit runt väggarna, och
  piltangenterna stannar mot en vägg.
- **Ingångarna:** var och en börjar i ett eget ingångsrum med en trappa
  upp, 6–10 chunks från den andra. Gå upp fungerar som nu.
- **Rämnan och korsningarna:** mellan de två områdena går en rämna som
  inte går att ta sig över, utom vid korsningarna. En korsning är öppen,
  rasad, låst från andra sidan eller gömd. I det här steget går bara de
  öppna att gå igenom; att röja, låsa upp och hitta de andra hör till
  mötet i steg 6. De rasade och låsta syns, de gömda ser ut som vägg.
- **Mötesläget** på värdsidan under Inför nästa vandring: Sällan, Ibland
  eller Ofta. Det gäller från nästa vandring.
- **AI-kamraten** vandrar till slumpade rutor den kan nå, och går upp
  som nu.
- **Kartverktyget:** `go run . -karta karta.png -fro 4711` ritar djupet
  runt ingångarna som en bild, med korsningarna märkta, så att det går att
  se vad ett frö ger utan att spela.
- **Simuleringen:** `go run . -simulera 500 -mote ibland` bygger djupet
  för många frön och skriver hur långt det är mellan ingångarna, hur
  nära den närmaste öppna korsningen ligger, hur mycket som är golv, och
  hur lång tid en chunk tar att bygga.

Vandrarna ser fortfarande allt och varandra. Mörkret och facklan kommer i
steg 5.

## Hur djupet byggs

### Chunks och fröet

- En **chunk** har 32 × 32 rutor och ett läge (cx, cy), som kan vara
  negativt; djupet tar inte slut åt något håll. En **ruta** har ett läge i
  hela djupet, och chunken den hör till räknas fram.
- Varje chunk byggs med en egen slump från fröet, nivån och läget, så att
  samma chunk blir likadan vilken ordning de byggs i och vem som bygger
  den. Det läggs i grunden: `Fro.Delslump(delar ...int64)`, som inte vet
  vad delarna betyder.
- En chunk byggs första gången någon kommer nära och sparas sedan i
  minnet så länge kvällen är öppen. Bara det som ändras ska sparas och
  skickas, som förslaget säger; i det här steget ändras ingenting.

### Portarna mellan chunks

Varje kant mellan två chunks har 1–3 **portar**, öppningar som båda
chunkarna är överens om eftersom de lottas från kanten själv. Inuti en
chunk binds alla portar och rum ihop, så att man alltid kan gå från en
port till alla andra. Därmed hänger hela djupet ihop, utom över rämnan.

### Chunkens sort

Varje chunk har en **sort**, lottad med vikter ur `data/djupet.json`:

- **Salar:** rektangulära rum med murade väggar, bundna med korridorer.
  Det är Ormtornets murar och facklor och det förslaget kallar överst.
- **Grottor:** öppna, ojämna gångar som växer fram ur slumpen
  (cellautomat), med portarna bundna ihop.

Vikterna beror på avståndet från närmaste ingång, i chunks: nära
ingångarna är det mest salar, längre bort mer grottor. Det är förslagets
"murar och facklor överst, sedan valv och grottor" för en enda nivå; valv
och fler nivåer kommer senare. Alla siffror (antal rum, storlekar,
korridorernas bredd, grottornas täthet och vikterna efter avstånd) står i
`data/djupet.json`.

### Ingångarna

- Ingångarna ligger på samma chunkrad, på var sin sida om rämnan, så
  långt från den att avståndet mellan dem blir 6–10 chunks (lottat ur
  `data/djupet.json`).
- En ingångschunk är alltid salar och har ett **ingångsrum** i mitten med
  trappan upp. Den första platsen får ingången till vänster, den andra
  till höger.

### Rämnan och korsningarna

Förslaget vill att spelet styr hur ofta man möts utan att bestämma när.
Därför delas djupet av en **rämna**: en kant mellan två chunkkolumner,
mitt mellan ingångarna, som går hela vägen norrut och söderut. Kanterna
där har inga portar, så den enda vägen över är en **korsning** (fråga 1).

- För varje chunkrad lottas om kanten där har en korsning, och i så fall
  vilken sort: öppen, rasad, låst från andra sidan eller gömd.
- **Mötesläget** bestämmer hur ofta det finns en korsning och hur ofta
  den är öppen:

| Mötesläge | En korsning per | Öppen | Säkert öppen nära |
| --- | --- | --- | --- |
| Sällan | 10 chunkrader | 30 % | nej |
| Ibland | 6 chunkrader | 50 % | inom 4 rader från ingångarna |
| Ofta | 3 chunkrader | 80 % | inom 2 rader från ingångarna |

  Siffrorna står i `data/djupet.json` (fråga 2). "Säkert öppen nära"
  betyder att generatorn lägger en öppen korsning där om slumpen inte
  redan gjorde det, så att Ibland och Ofta aldrig blir ensamma av otur.
- Att områdena drar ihop sig på djupet kommer med nivåerna.

### Djupet i rutor

Varje ruta är en av: **vägg**, **golv**, **trappa upp** (ingången), och
vid korsningarna **ras**, **galler** (låst) och **dold** (gömd, ritas som
vägg). Bara golv och trappa går att gå på i det här steget. Avståndet
från ingången i chunks räknas också ut, så att steg 5 kan göra djupet
farligare och rikare längre bort.

## Vandringen i djupet

- **Ytan** och `data/ytan.json` tas bort. Vandrarna börjar på sin trappa.
- **Att gå åt ett håll** stannar mot en vägg, som mot kanten nu.
- **Att gå till en ruta** letar upp vägen runt väggarna (A*, högst några
  tusen rutor bort). Finns ingen väg stannar vandraren.
- **AI-kamraten** väljer slumpade golvrutor den kan nå, inom några
  chunks.
- **Det som skickas:** varje sida får chunkarna inom två chunks från den
  egna vandraren, var och en en gång, som 1024 tecken med en bokstav per
  ruta. Den andra vandraren ritas när den står i en chunk som sidan har.
- **Bilden** sparar mötesläget, som påverkar djupet; själva djupet byggs
  igen från fröet efter en omladdning.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/djupet.json` | Chunkens storlek, portarna per kant, sorterna med sina siffror och vikter efter avstånd, ingångarnas avstånd och mötesläget |
| `data/ytan.json` | Tas bort |
| `data/vardsidan.json`, `data/spelarsidan.json` | Mötesläget och dess förklaring |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Testerna** provar att samma frö ger samma chunk oavsett ordning, att
  två grannar har samma portar på sin gemensamma kant, att alla portar i
  en chunk når varandra, att rämnan bara går att korsa vid öppna
  korsningar, att ingångarna ligger 6–10 chunks isär och att Ibland och
  Ofta har en öppen korsning nära.
- **`-karta`** ritar en PNG med Go:s standardbibliotek.
- **`-simulera`** bygger djupet för många frön och skriver siffrorna
  ovan, och letar upp kortaste vägen mellan ingångarna.
- **Robotarna** går till slumpade rutor och kontrollerar att de aldrig
  står på en vägg.
- **Webbläsarprovet** ser att kartan fyller fönstret på dator och
  telefon, att en vandrare går runt en vägg till en ruta, och att skalet
  kan laddas om med samma djup.

## Stegen

Varje delsteg är en commit, och jag stannar när allt är byggt.

1. **En slump per chunk i grunden.** `Fro.Delslump` med test. Byggt
   2026-11-29, med `grund.Delslump(fro, …)` för kartverktyget, som inte
   har någon kväll.
2. **Generatorn.** `djupet.go`: chunks, portar, salar, grottor,
   ingångarna, rämnan och korsningarna, med `data/djupet.json`, testerna,
   `-karta` och `-simulera`. *Prova:* `go run . -karta karta.png` och
   `go run . -simulera 500`. Byggt 2026-11-29. Den första kartbilden
   blev mest korridorer med små rum, så portarna blev 1–2 per kant och
   rummen större (5–11 × 4–9). Med 200 frön och Ibland finns alltid en väg
   mellan ingångarna, 270–630 rutor lång, och en öppen korsning högst 4
   rader bort; 38 % av rutorna är golv, 35 % av chunkarna grottor, och en
   chunk tar runt 50 µs att bygga.
3. **Vandringen i djupet.** Väggarna, vägen runt dem, AI-kamraten,
   chunkarna till sidorna och mötesläget på värdsidan. Byggt 2026-11-29.
   Vägen till ett mål söks en gång (A*, högst 20 000 rutor) och följs steg
   för steg, och söks igen om den bryts. AI-kamraten väljer rutor inom 40
   rutor från sin ingång, så att vägen hem alltid går att hitta.
4. **Den platta kartan i hela fönstret,** robotarna, webbläsarprovet och
   dokumentationen. *Prova:* `./starta.sh` och två flikar. Byggt
   2026-11-29. Under vandringen fyller kartan fönstret, med loggens
   senaste rader, Gå upp och styrningen ovanpå och Värdsidan uppe till
   höger. Webbläsarprovet ser att kartan fyller fönstret på dator och
   telefon, går uppåt med piltangenten och två rutor åt höger med ett
   tryck, och går hem runt väggarna. Inga fynd på båda språken.

## Frågor och förslag

1. **Hur hålls områdena isär?** *Förslag:* en rämna mitt mellan
   ingångarna som går oändligt långt norrut och söderut, med korsningar
   som enda väg över. Utan den kan man alltid gå runt, och då styr
   mötesläget ingenting. Det andra sättet vore att bara lägga ingångarna
   långt isär, men då blir det slumpen och inte spelledaren som avgör.
2. **Mötesläget.** *Förslag:* siffrorna i tabellen ovan, med en säkert
   öppen korsning nära ingångarna i Ibland och Ofta men inte i Sällan.
3. **Sorterna.** *Förslag:* salar och grottor i det här steget, med fler
   salar nära ingångarna och fler grottor längre bort. Valv, schakt och
   trappor ner kommer med fler nivåer, som förslaget lägger efter första
   versionen.
4. **Ska den platta kartan fylla fönstret redan nu?** *Förslag:* ja, så
   att sidans upplägg (kartan i hela fönstret och resten ovanpå) är på
   plats när three.js kommer i steg 4.
5. **Hur långt skickas djupet?** *Förslag:* två chunks åt varje håll
   från den egna vandraren, 5 × 5 chunks. Det täcker skärmen med marginal
   på Ormtornets närmaste kamera, och är 25 kB första gången.
