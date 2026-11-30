# Plan: rumsrollerna och händelserna

Användaren bad om planen 2026-11-30, efter förslagen om mer inredning,
händelser och variation inom varje miljö, och sa ja till alla förslagen
i frågorna samma dag. Allt är byggt: del A i `rummen.go` och
varianterna i `teman.go`, del B i `handelser.go`.

I dag ser två chunkar i samma tema likadana ut. Temat bestämmer rummens
former och dekoren, men dekoren lottas per chunk längs murarna, och ett
rum är bara ett rum. Och djupet är stilla: det enda som händer är det
vandrarna gör, varelserna och fällorna.

Planen har två delar, med en commit var. **Rumsrollerna** ger rummen ett
syfte, och grottorna **varianter**, så att variationen kommer inom
temat. **Händelserna** låter djupet göra något medan man är där, och de
flesta säger något om den andra.

## A. Rumsrollerna och varianterna

### Rumsrollerna

Generatorn kommer ihåg salarnas rum (`rum` i `teman.go`) och lottar en
**roll** för varje, med vikterna i temat. Ingångsrummet, rum i en plats
och rum som är för små får ingen roll. Ett rum utan roll får dekoren som
i dag.

En roll har:

- **inredningen**: dekortyperna och hur de står: längs murarna (som i
  dag), i rader mitt i rummet, eller en sak mitt i eller vid den norra
  muren, som ett altare.
- **reglerna**, små och bara i datan: chansen för en kista och guldet i
  den, en varelse till eller färre, och chansen för en lös fackla.

| Tema | Roll | Inredning | Regler |
| --- | --- | --- | --- |
| Salarna | **Matsalen** | långbord i mitten, bänkar, kärl | ingen |
| | **Biblioteket** | bokhyllor mot murarna, en läspulpet | ingen |
| | **Kapellet** | bänkrader mot ett altare | lös fackla oftare (ljusen) |
| | **Vaktrummet** | vapenställ, en rustning | kista oftare, en varelse till |
| Kryptorna | **Gravkammaren** | stenkistor i rader | ingen |
| | **Benhuset** | ben och skallar längs alla murar | en varelse till |
| | **Den plundrade** | öppna stenkistor, skärvor | inget guld, färre varelser |
| Gruvan | **Orten** | räls genom rummet, en vagn | ingen |
| | **Förrådet** | lådor, verktyg, en lykta | lös fackla oftare |
| | **Lägret** | tält, eldstad | lös fackla oftare, färre varelser |

### Varianterna

Grottorna och svampdjupet har inga rum. I stället lottar varje chunk en
**variant** av temat, med egna siffror som går före temats, som temat går
före djupets i dag (`teman.go`). En variant kan ändra grottornas siffror,
terrängen, dekoren och varelserna.

| Tema | Variant | Hur |
| --- | --- | --- |
| Grottorna | **Sjögrottan** | mer vatten, smala stigar mellan |
| | **Katedralen** | öppnare grotta, fler och högre droppstenar |
| | **Kristallgrottan** | fler kristaller, mer sken |
| Svampdjupet | **Den lysande lunden** | jättesvampar och mycket sken |
| | **Den ruttna** | mörkt, mer mögel, fler yngel |
| | **Rötternas sal** | jätterötter genom taket, fler uppgångar av rötter |

### Ny inredning

Allt bara syns, som dekoren i dag, och ritas i `klient/src/dekor.ts` med
färgerna i `data/kartan.json`: **långbord**, **bänk**, **kärl**,
**bokhylla**, **läspulpet**, **altare**, **vapenställ**, **rustning**,
**stenkista** (stängd och öppen), **skallvägg**, **räls**, **vagn**,
**låda**, **verktyg**, **mögel** och **puffboll**. Det som står i rader
mitt i rummet är nytt; dekoren står i dag bara vid murarna.

### Hur del A byggdes

- **Rollerna** står i `data/rummen.json`, med vikten för ett rum utan
  roll i varje tema (`utan_roll`). Varianterna står i temana i
  `data/djupet.json`, och det en variant ändrar läggs ovanpå temats: ett
  tal eller en lista byts, och en vikt i en tabell läggs till eller byts.
- **Rollen och varianten lottas med egna slumpar**, så att resten av
  chunken byggs som förut. Kistans chans och guld ändras av rollen, så
  det som kommer efter kistorna i ett rum med en annan chans blir annorlunda.
- **Inredningen** spärrar inget, som dekoren. Hög inredning står bara mot
  de norra och västra murarna, som vetter mot kameran, så ett vaktrum har
  också lådor på golvet. Får rader inte plats står de längs murarna.
- **En plats** som lägger sig över ett rum tar dess roll.
- **En varelse till** i vaktrummet och benhuset är en av chunkens
  varelser som flyttas in i rummet. När den var en ny dog AI-vandrarna i
  simuleringen nästan dubbelt så ofta (22 av 80 mot 13 med Sällan), för
  rummen är många.
- **Sjögrottans** tjärnar blev 30–60 rutor, för att bygget inte skulle
  ta för lång tid; en chunk tar ändå ungefär en tredjedel längre att
  bygga än förut, mest för vattnet.
- **Rötternas sal** har dubbelt så stor chans för en väg upp.
- **`go run . -karta`** ritar rummen med en roll med en ram i rollens
  färg, och `-simulera` räknar rollerna och varianterna.

### Det som syns

- **Kartan** visar inredningen.
- **Pergamentet** ritar inget nytt (fråga 1).
- **Loggen** säger inget om rollen (fråga 1), men varianten säger det
  första gången, som temat: ”Du kommer in i en sjögrotta.”
- **Krönikan** säger inget nytt.

## B. Händelserna

En **händelse** är något djupet gör en gång medan en vandrare är nära.
Generatorn lägger ut **händelsepunkter** i chunkarna från fröet, som
fällorna, och en händelse **sker** när en vandrare som är nere ser punkten
inom `radie` rutor. Varje punkt sker en gång per vandring, och det den
ändrar syns för båda och sparas i bilden, som de tagna facklorna.

Händelserna lottas efter temat och rollen, och några bara när
förutsättningen finns (den andra har varit här, den andra är nära). Det
blir ungefär en händelsepunkt på tre chunks, och högst en händelse i
minuten per vandrare (fråga 4).

### Sorterna

Koden kan en handfull sorter. Allt annat, texterna, ljuden och siffrorna,
står i `data/handelser.json`.

| Sort | Vad som händer | Exempel |
| --- | --- | --- |
| **rad** | en rad i loggen och ett ljud | dammet rasar från taket; ett eko av steg som inte är den andras; vagnen som rullar av sig själv |
| **spår** | en rad om den andra, om hen har varit här under de senaste minuterna | ljusstumparna i kryptan är varma; mycelet lyser där hen gick |
| **riktning** | en rad och ett ljud från hållet där den andra är, om hen är inom några chunks men inte syns | kristallerna klingar åt hens håll; rötterna darrar |
| **sikt** | facklans radie blir mindre en stund | sporerna puffar i svampdjupet |
| **port** | en gömd port i chunken blir öppen (fråga 3) | bonaden faller och visar en dörr; en ruttnad stötta ger vika |

**Den gömda porten** är den enda som ändrar djupet. I dag går en gömd
port aldrig att öppna. Händelsen gör den till golv för båda, sparar det i
bilden och skickar chunken på nytt till den som har fått den.

### Per tema

| Tema | Händelserna |
| --- | --- |
| Salarna | bonaden faller (port), damm från taket (rad), ett eko av steg (rad) |
| Kryptorna | kistlocket står på glänt (rad), ljusstumparna är varma (spår) |
| Gruvan | vagnen rullar (rad), stöttan ger vika (port), en lykta som svänger (rad) |
| Grottorna | droppen ekar (rad), kristallerna klingar (riktning) |
| Svampdjupet | sporerna (sikt), mycelet minns (spår), svamparna slocknar i en våg (rad) |

Raderna antyder djupets hemlighet som stämningen gör, utan att säga vad
den är, och ingen händelse skadar. De ska göra djupet levande, och de
flesta säger något om den andra.

### Natten

När natten är sen, och efter dånet, blir händelserna fler: chansen att en
punkt finns ändras inte, men det som sker sker på längre håll
(`natt_radie`), och raderna under natten och raderna från händelserna
kan bli mörkare (`text_sen`).

### AI:n

- Den ser inte raderna, men den får det som ändras: en öppnad port går
  den genom, och sporerna gör dess sikt kortare.
- **Riktningen** följer den som ett ljud genom väggen, efter
  personlighetens `folja`, så att den nyfikna går dit.

### Hur del B byggdes

- **Händelserna** står i `data/handelser.json`, texterna också i
  `data/en/handelser.json`. Det blev tretton: bonaden, dammet och ekot i
  salarna, kistlocket och ljusstumparna i kryptorna, vagnen, stöttan och
  lyktan i gruvan, dropparna och kristallerna i grottorna, och sporerna,
  mycelet och vågen i svampdjupet. Fem har en egen text när natten är sen.
- **De gömda portarna är få**, ungefär en kant på hundra. En chunk med en
  gömd port får därför alltid en port när den får en händelse och temat
  har en; annars kom de nästan aldrig.
- **Punkten** sker när vandraren ser den inom radien. Ett spår eller en
  riktning som inte har sin förutsättning än väntar, så att den kan ske
  senare, för den andra eller när den andra har gått där.
- **Ljuden** görs i `klient/src/ljuden.ts` som ljuden genom väggarna,
  från hållet där det händer; kristallernas klang kommer från den andras
  håll, och AI:n följer den som ljudet av strid.
- **Den öppnade porten** blir golv i chunken, ljuset och sikten räknas
  om, och sidorna får chunken igen.
- **Inga kort**: händelserna har bara en rad och ett ljud, så att de
  inte tar över skärmen.

## Ord

Orden läggs i CLAUDE.md när delarna är byggda:

- **rumsrollen**: vad ett rum i salarna är, som matsalen eller
  gravkammaren, med sin inredning och sina små regler.
- **varianten**: hur en chunk i grottorna eller svampdjupet är, som
  sjögrottan eller den lysande lunden.
- **inredningen**: dekoren som hör till en rumsroll.
- **händelsen** och **händelsepunkten**: något djupet gör en gång när en
  vandrare är nära, och var.

## Filer

| Fil | Vad |
| --- | --- |
| `data/djupet.json` | `roller` och `varianter` i temana, och de nya dekortyperna |
| `data/rummen.json` | ny: rollerna, deras inredning och regler, och varianterna |
| `data/handelser.json` | ny: händelserna, sorterna, temana, chanserna, radierna, ljuden och texterna |
| `data/en/rummen.json`, `data/en/handelser.json` | namnen och texterna på engelska |
| `data/kartan.json` | inredningens färger |
| `teman.go`, `djupet.go` | rummen som kommer ihåg sig, rollerna och varianterna |
| `rummen.go` | ny: inredningen och reglerna |
| `handelser.go` | ny: händelsepunkterna, när de sker och vad de gör |
| `sikt.go`, `sparen.go` | sikten för sporerna, och spåret och riktningen |
| `klient/src/dekor.ts`, `karta3d.ts`, `ljuden.ts` | figurerna, och ljuden för raderna |

## Prova

- **Go-tester**: varje roll och variant kommer, inredningen står på golv
  och spärrar ingen väg, chunken hänger ihop, reglerna ändrar kistorna och
  varelserna som de ska; varje händelse sker en gång, bara när
  förutsättningen finns, och den öppnade porten är golv för båda och
  efter en omladdning.
- **`go run . -karta`** ritar rollerna i olika färger.
- **`-simulera`** räknar rollerna och händelserna och ser att mötena och
  dödsfallen inte blir sämre.
- **Robotarna, webbläsarprovet** på båda språken, och en bild av varje
  roll och variant att se på.

## Frågor

1. **Ska rollen synas i loggen eller på pergamentet?** *Förslag:* nej,
   den syns på inredningen, och loggen skulle bli full. Varianterna säger
   det i loggen, som temana.
2. **Ska rollerna ändra reglerna?** *Förslag:* ja, lite, som i tabellen:
   en kista oftare, en varelse till eller färre. Det gör att det lönar sig
   att se in i ett vaktrum.
3. **Ska en händelse få öppna en gömd port?** *Förslag:* ja. Det är den
   enda som ändrar djupet. Ras bakom en och vatten som stiger skjuts till
   `docs/ideer.md`; de stänger vägar och behöver mer.
4. **Hur ofta?** *Förslag:* ungefär en händelsepunkt på tre chunks, och
   högst en händelse i minuten per vandrare, så att de inte blir brus.
5. **Får kristallerna säga åt vilket håll den andra är?** *Förslag:* ja,
   bara inom fyra chunks och bara när hen inte syns. Det är en hoppfull
   ledtråd, som ljuden genom väggarna.
6. **Händelser som den ena sätter igång hos den andra**, som en spak som
   öppnar ett galler långt bort? *Förslag:* inte nu; de skjuts till
   `docs/ideer.md` och får en egen plan.
