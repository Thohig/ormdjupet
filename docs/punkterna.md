# Förslag: idéerna och todo-punkterna

Byggt 2026-12-04 (Hur det blev, längst ner). Användaren bad 2026-12-03 om förslag på alla
punkter i [ideer.md](ideer.md) och [todo.md](todo.md): fem idéer och tio
lösa trådar. Varje punkt har ett förslag och det jag rekommenderar.
Inget här bygger på att användaren provspelar.

## Idéerna

### I1. Varelserna slåss med varandra

Steg 8 i [djupet-lever.md](djupet-lever.md).

- **Fiender:** varje varelse får en lista `fiender` i
  `data/varelser.json`, till exempel benväktaren och kryparna, fjällvakten
  och ynglen, och gallgasten och allt som lever. Två fiender som är vakna,
  inte jagar vandraren och ser varandra inom några rutor går mot varandra
  och slåss med samma regler som striden (`strid.go`), med taktslumpen så
  att samma frö ger samma slag.
- **Det man hör:** ett slagsmål hörs som `strid` genom väggarna, med en
  rad i journalen om varifrån. Den som vinner har färre liv kvar, och den
  som faller blir ett spår och kan tappa något, som när vandraren fäller
  den.
- **Det man kan göra:** gå runt medan de slåss, vänta och ta den som är
  kvar, eller hugga i ryggen: en varelse som slåss jagar inte. Lockpipan
  kan locka två fiender till samma ställe.
- **Gränser:** en varelse som ser vandraren slutar slåss och jagar
  henom, och ingen slåss i ett ingångsrum eller med det som sover.

**Rekommendation:** bygg. Det gör djupet levande utan något nytt att lära.

### I2. Det levande

Det levande har bara grottor, ingen variant och bara hjärtat som
landmärke.

- **Varianter** under `varianter` i `data/djupet.json`, som de andra
  temana: **magen** (en stor grotta med tjärnar som är grunda och fräter,
  så att facklan brinner fortare där), **strupen** (smala gångar där ett
  drag går upp och ner som ett andetag, med vind i bädden) och **ådrorna**
  (sprickor med broar av sena tvärs genom).
- **Ett landmärke** till, **den slagna ådern**: ett rum där väggen slår,
  med en kista och ett ljud som hörs långt.
- **En egen varelse**, **iglen**: långsam och svag, men den som träffas
  tappar facklans tid i stället för liv. Den finns bara i det levande.
- Dekor, namn och ljud i datan; rumsrollerna står kvar för salarna.

**Rekommendation:** bygg varianterna och iglen; landmärket om det går
lätt.

### I3. Masken till den som lyssnar

Masken är djuret man fångar med håven, inte en ansiktsmask. I dag kan
den bara säljas till den handelsresande.

- Ett nytt val i samtalet med den som lyssnar, **ge masken**, när man har
  en levande mask i säcken. Hen äter den och säger något sant om det som
  sover: åt vilket håll hjärtat på botten ligger från trappan ner närmast
  vandraren, och om det som sover har vaknat. Hållet blir en **nål** på
  pergamentet, som kompassen pekar ut trappan.
- Raderna står i `data/framlingarna.json` under `svar`.

**Rekommendation:** bygg. Det är litet, och det ger håven och den som
lyssnar ett skäl att mötas.

### I4. Facklan och oljan

Fackeloljan finns redan: den dricks som en dryck och ger facklan två
minuter till. En fackla som brinner i nio minuter är nästan samma sak.

**Rekommendation:** stryk idén.

### I5. Repet vid en trappa

Kroken vid klyftorna gör redan repet till en väg upp. Ett rep vid en
trappa ner skulle göra trappan upp under till en väg till ytan, och då
blir trapporna mindre farliga än de ska vara.

**Rekommendation:** stryk idén.

## Todo-punkterna

### T1. Repet är inte sett i webbläsaren

Jag provar det själv: hitta ett frö med en klyfta nära ingången
(`-simulera`), gå ner med kroken och se repet i chunken och på vägen upp.
För att få kroken utan att leta läggs en flagga till, **`-ge`**, som ger
vandraren föremål vid start (`-ge krok,dyrkar`). Den används också i T3
och T9, och sparas inte bland de bästa, som `-niva`.

### T2. De bästa vandringarna ordnas inte efter talet

Bland dem som kom upp avgör **talet** ordningen, eftersom det redan
räknar in nivån, guldet och hjärtstenen. De som inte kom upp ordnas som
nu, efter nivån och guldet. En ändring i `battre` i `klient/src/basta.ts`.

**Rekommendation:** gör det.

### T3. Kistans fönster i det nya gränssnittet

Med `-ge` och en kista med föremål provar jag kistans fönster i
webbläsaren. Korten i raden flyttas uppåt när ett fönster står öppet nere
till höger, så att de aldrig hamnar under det.

### T4. Krönikans karta efter ett hopp

Linjen bryts där vandraren har flyttat mer än en ruta på en gång (en
trappa, ett hopp, vagnen), och ritas om från nästa ruta, med en liten
pil eller ring där hoppet var. En ändring i `klient/src/kronikan.ts`, med
ett test som ritar en väg med ett hopp.

### T5. Trappans topp på en Retina-skärm

Scenen mäter själv hur lång tid de första bildrutorna tar: under 25 ms
ritas den i full upplösning (upp till 2), annars i 1,25 som nu. Den som
har ett bra grafikkort får en skarp bild, och den utan får samma som i
dag.

### T6. Försmaken med `-niva`

Försmaken räknar lagren från nivån vandringen börjar på, så att `-niva 5`
visar nivå 5 och nedåt. `forsmak` i `forsmak.go` får nivån.

### T7. Lågan och väckelsen ligger kvar i koden

Ta bort lågan ur `data/foremal.json`, `Laga` och `lagan` i Go, `Slocknar`
och `Dod` på föremålen om inget annat använder dem, irrblossen i
`karta3d.ts`, motivet i `kortbilder.ts` och texten `rad_laga`. Testerna
och kontrollen visar att inget annat berodde på det.

### T8. Hur lång är vägen hem från hjärtat?

Provspelaren mäter det: minuterna från kistan i hjärtat till ytan, och
hur ofta den hinner från nivå 1 med en natt på 60 minuter
(`-provspel 100 -natt 60`). Svaren skrivs i [botten.md](botten.md). Om
det sällan går att hinna föreslår jag en ändring av natten eller av
vägarna upp på botten, som en egen plan.

### T9. Bruket är bara delvis sett i webbläsaren

Jag provar resten själv med `-ge`: kastkniven, betet, fällorna, håven,
kanariefågeln, spegeln, oljan, timglaset och repet vid en klyfta, och
skriver vad jag såg. Webbläsarprovet får en kort del till: kasta en
kastkniv och lägga ut en snubbeltråd, så att bruket provas före varje
push.

### T10. Det man lägger ut syns inte överallt

Fällorna, saltet, betena och elden ritas som små tecken på minikartan och
den platta kartan, och kritans pilar ritas med bläck på pergamentet. Det
som har brunnit ut eller är förbrukat försvinner.

## Stegen

Varje steg är en commit att prova.

1. **Det lilla i koden:** T2, T4, T6 och T7.
2. **`-ge` och det jag provar själv:** T1, T3 och T9, med det som rättas
   när jag ser något.
3. **Det man ser:** T5 och T10.
4. **Mätningen:** T8.
5. **Masken till den som lyssnar** (I3).
6. **Varelserna slåss** (I1).
7. **Det levande** (I2).

I4 och I5 stryks ur ideer.md när planen är godkänd.

## Frågor

1. **Stryka I4 och I5?** Förslaget är ja.
2. **Talet i de bästa (T2):** bara bland dem som kom upp, eller för alla?
3. **Varelserna slåss (I1):** vilka är fiender? Förslaget ovan, eller
   färre par?
4. **Det levande (I2):** är magen, strupen, ådrorna och iglen rätt, eller
   finns det något annat du hellre vill se där?
5. **`-ge` (T1):** går det bra med en flagga till för att prova, som
   `-niva`?

**Svar** (användaren 2026-12-04): "gör alla förslag. lös problem själv."
Jag valde det som rekommendationerna säger: I4 och I5 stryks, talet
avgör bara bland dem som kom upp, fienderna är paren ovan, det levande
får magen, strupen, ådrorna och iglen, och `-ge` är en flagga.

## Hur det blev

Byggt 2026-12-04, en commit för varje steg.

**Steg 1.** T2: bland dem som kom upp avgör talet ordningen
(`battre` i `basta.ts`). T4: krönikans väg bryts där vandraren flyttade
mer än en ruta, med en liten ring där den landade (`hopp` i
`kronikan.ts`). Det blev inget test i TypeScript, eftersom klienten inte
har några; `hopp` är en liten funktion för sig. T6: `forsmak` får nivån
vandringen börjar på. T7: lågan, `Laga`, `Slocknar`, `Dod`, irrblossen,
motivet och `rad_laga` är borta.

**Steg 2.** `-ge` ger föremål när vandringen börjar (`main.go`,
`lobby.go`), och vandringen sparas då inte bland de bästa (`gavs`). T3:
korten i raden flyttar upp över ett öppet fönster nere till höger
(`placeraKorten` i `spelarsida.ts`). T9 och T1 provades med
`.claude/launch.json` (`prova`, port 8097, med `-ge`): kastkniven,
snubbeltråden, kritan, betet, timglaset, oljan och kanariefågeln
fungerar i webbläsaren. Kanariefågeln sa "gör ingenting på egen hand";
nu säger den vad den gör i säcken (`logg_gor_i_sacken`). Håven, spegeln,
betet mot en varelse och repet i en klyfta behöver ett djur, en
gallgast eller en klyfta nära, och var då bara provade i Go-testerna.
Repet, håven och spegeln sågs i webbläsaren dagen efter, med ett frö där
de ligger nära ([botten.md](botten.md), Vägen hem). Webbläsarprovet fick ingen del med bruket:
det kör spelet som en sida i skalet, och där finns inget sätt att få
föremål utan en genväg i spelet, som inte ska finnas.

**Steg 3.** T5: trappans topp börjar i 1,25 bildpunkter per punkt, mäter
de första bildrutorna och går upp till 2 om de är snabba (`skarpa` i
`data/lobbyn.json`). T10: det man lägger ut ritas som små tecken på
minikartan, pergamentet och den platta kartan (`klient/src/utlagda.ts`).

**Steg 4.** T8 mättes; det står i [botten.md](botten.md), Vägen hem.
Provspelaren dör av det som sover och öppnar aldrig kistan, så vägen hem
gick inte att mäta då. Det rättades samma dag: provspelaren anföll det
som sover, och vägen till kistan gick genom det. Med `-hjartat` tar vägen
hem knappt fem minuter ([botten.md](botten.md), Vägen hem).

**Steg 5.** Masken: valet "Ge hen masken" hos den som lyssnar, när man
har en levande mask i säcken (`maskensSvar` i `framlingar.go`). Hen säger
åt vilket håll hjärtat ligger och om det som sover har vaknat, och sätter
en nål (×) två chunks bort åt det hållet. `TestMaskenTillDenSomLyssnar`.

**Steg 6.** Varelserna slåss (`slagsmal.go`, `fiender` och `slagsmal` i
`data/varelser.json`): benväktaren och blekkryparen, fjällvakten och
ormynglet, och gallgasten mot blekkryparen, ormynglet, fjällvakten och
iglen. Två fiender som är vakna, inte jagar och ser varandra inom sex
rutor slåss med stridens regler och taktslumpen. Den som faller lämnar
sin hög. Vandraren ser det med en rad i journalen, eller hör det genom
väggarna inom 18 rutor (`strid`). Den som slåss vänder sig mot fienden på
kartan. En varelse som ser vandraren lämnar slagsmålet och jagar henom;
ingen slåss i ett ingångsrum, och det som sover har inga fiender.
`TestSlagsmalet`, `TestIngetSlagsmal`. Med `-provspel 10 -natt 30` blev
det ungefär som förut.

**Steg 7.** Det levande fick tre varianter i `data/djupet.json`: **magen**
med stora tjärnar, där facklan brinner fyra gånger fortare i det grunda
vattnet (`frater`), **strupen** med trånga gångar och händelsen
**andetaget**, ett drag med ljudet `vind` som bara sker där (händelserna
fick `varianter`), och **ådrorna** med sprickor i varje chunk och senor
som dekor. Broarna ser ut som de andra broarna, inte som senor; det
hade krävt egen ritkod. **Iglen** (`igel`) finns bara där ett tema nämner
den (`bara_teman`), i det levande och mest i magen, och dess slag tar 25
sekunder av facklan i stället för ett liv så länge facklan brinner
(`fackla`), med en modell och ett motiv. **Den slagna ådern** är ett
landmärke i det levande, åtta chunks eller mer från ingången, en sal med en kista på en ö i en
tjärn och senor i väggarna; ljudet som hörs långt är pulsen, som redan
finns i hela det levande. `TestIglenBaraIDetLevande`,
`TestIglenTarFacklan`, `TestAndetagetBaraIStrupen`, `TestMagenFrater`.
