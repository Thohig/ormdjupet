# Förslag: ett djup som lever

Användaren frågade 2026-12-03 hur spelet kan göras mer levande och ville
sedan ha förslag.

Förslaget är samlat med det andra i [djupet-lever.md](djupet-lever.md),
med användarens svar. Det här står kvar som underlag.

## Hur det är i dag

- **Varelserna** vaknar när vandraren kommer inom två chunks
  (`nara` i `varelser.go`). Sedan jagar de den de ser, går dit de hör
  ett steg (`hor`) eller vandrar ibland runt där de vaknade. De har inget
  annat för sig, och utanför sikten märks de inte alls.
- **Hörseln går bara åt ett håll.** Varelserna hör vandraren genom
  väggarna, men vandraren hör aldrig dem. Ljuden i `klient/src/ljuden.ts`
  (strid, skrik, fälla och de andra) gjordes för att höra den andra
  spelaren genom väggarna; med spelet för en hörs bara händelsernas ljud
  (`ljudvy` i `handelser.go`) och vinden och dropparna.
- **Händelserna** sker en gång vid en händelsepunkt. Natten säger tre
  rader (`natten` i `data/stamningen.json`: ”Något långt nere har vänt
  sig.”), men inget i djupet ändras förrän dånet.
- **Inget lever som inte är farligt.** Allt som rör sig vill döda
  vandraren.
- **Hjärtat har inget som sover där** (punkt 4 i [todo.md](todo.md)), och
  **hörseln märks inte** för den som provspelar (punkt 6).

Det som skulle göra mest är att saker händer också när vandraren inte
ser dem, och att hen märker det. Allt nedan sker bara nära vandraren,
inom de två chunks där varelserna redan är vakna, så att inget nytt
behöver räknas i hela djupet. Allt drar ur taktslumpen, så att samma frö
och samma önskemål ger samma vandring, och allt som är nytt i
tillståndet kommer med i bilden.

Stämningen gäller här också: djupet **antyder**. Ljuden och raderna säger
inte vad det är, bara att något finns där.

## 1. Vandraren hör djupet

- En vaken varelse som rör sig, äter eller slåss **hörs** av vandraren
  inom `hors` rutor (varelsernas `hor` åt andra hållet), genom väggarna.
  Ljudet kommer från rätt håll, svagare ju längre bort, med samma
  `ljudvy` som händelserna.
- Varje varelse får ett eget **läte** i `data/varelser.json`: blekkryparen
  krafsar, ormynglet väser, fjällvakten går tungt, gallgasten viskar och
  benväktaren skramlar. Ljuden görs i kod i `ljuden.ts`, som de andra.
- Första gången på en stund kommer också en **rad** i journalen, utan
  namn: ”Något krafsar bakom muren, till vänster.” Raderna står i
  `hors` hos varje varelse, som `dyker_upp`.
- **Den som står still hör längre** (`hors_stilla`, en faktor). Smygandet
  får en motsvarighet: man stannar och lyssnar innan man går runt hörnet.
- Riktningen syns också som en kort **krusning** i kanten av minikartan,
  för den som spelar utan ljud (fråga 5).

Det gör inte varelserna farligare, men det gör mörkret fullt av saker,
och det ger hörseln (`hor`) något att svara mot.

## 2. Varelserna har något för sig

Medan de inte jagar har varelserna en **syssla**, som lottas när de
vaknar och byts ibland (`sysslor` med vikter per varelse i
`data/varelser.json`):

- **Sover:** ligger stilla, hör hälften så långt och ser inget förrän den
  väcks av ett ljud eller ett slag. Ett hugg i ryggen mot en som sover
  gör mer skada (fråga 2).
- **Äter:** står vid en fallen varelse eller en hög och gnager. Den hörs
  längre, ser sämre framåt, och när den är klar ligger där **gnagda ben**
  i stället för den fallna (ett nytt spår i `sparen.go`).
- **Vaktar:** står vid en kista i rummet och går inte därifrån, men
  vänder sig mot varje ljud.
- **Släcker:** gallgasten och kryparna dras till ljus. En uppsatt fackla
  eller en väggfackla i närheten kan **slockna** när en av dem har varit
  där (`sparen.go`). Den som kommer tillbaka samma väg ser att mörkret har
  flyttat sig.
- **Vandrar:** som i dag.

Sysslan syns på figuren (liggande, böjd, stilla med huvudet uppe) och
står i spelkortet när den dyker upp (”Något blekt ligger hopkrupet och
andas.”). Den gör spelet mer levande och ger samtidigt vandraren val:
gå förbi den som sover, hugga den, eller vänta tills den som äter är
klar.

Varelser av olika slag kan **slåss med varandra** (fråga 3): ormynglen
angriper en ensam blekkrypare, och en benväktare slår ormynglen. Det hörs
på håll och lämnar en hög med guld. Det är det som kostar mest att
bygga och prova, så det är ett eget val.

## 3. Djuren

Små djur som inte är farliga och som inte går att slåss med (fråga 4):

- **råttor** i salarna, kryptorna och gruvan,
- **fladdermöss** i grottorna och svampdjupet,
- **blinda kräftor** i grunt vatten,
- **maskar** i det levande, som kryper in i väggen.

De **flyr från facklan** och **från varelserna**, så att en flock
fladdermöss som kommer emot en är en varning om att något är på väg. I
mörkret, när facklan har slocknat, kommer råttorna närmare.

De står i en egen fil, `data/djuren.json`, med tema, hur många per chunk,
fart och ljud, och läggs ut per chunk av generatorn som varelserna. De
rör sig bara nära vandraren, ritas som små figurer i `modeller.ts` och
hörs i `ljuden.ts`. Ingen strid och inga spelkort.

## 4. Natten ändrar djupet

Natten gör i dag ingenting förrän dånet. Raderna i `natten` i
`data/stamningen.json` får något som händer samtidigt:

- **Väggfacklorna slocknar** en efter en. Efter halva natten brinner
  färre och färre (`facklor_slocknar` i `data/natten.json`, en andel vid
  varje rad). Den som kommer tillbaka samma väg går i mörkare gångar.
- **Varelserna vaknar fler** mot slutet: `per_chunk` ökar en del i
  chunks som vaknar sent, så att det är farligare att gå ner sent än
  tidigt.
- **Det levande andas oftare**: händelserna `andas` och `pulsen` kan ske
  igen, oftare ju senare det är, och efter dånet hörs de också på nivå 6
  och 7.

Allt räknas från takten och fröet, så att det inte behöver sparas mer än
att natten har kommit så långt.

## 5. Det som sover i hjärtat

Punkt 4 i [todo.md](todo.md): på botten ligger något stort vid hjärtats
kista, **det som sover**. Det rör sig inte och går inte att slåss med så
länge djupet sover. Det andas, och det hörs på hela nivån (del 1).

När vandraren öppnar kistan och djupet vaknar, **vaknar det** också och
**följer efter** uppåt (fråga 6): långsamt, men utan koppel och genom
trapporna, en nivå efter vandraren. Ljudet av det kommer närmare. Det är
det som gör vägen hem från hjärtat till den svåraste i spelet.

Det får en egen modell i `modeller.ts` (något stort som mest syns som
kött och andning i mörkret) och ett eget stort spelkort.

## Datan

- `data/varelser.json`: `hors`, `hors_stilla`, `late` och raderna `hors`
  hos varje varelse, `sysslor` med vikter, och ”det som sover”.
- `data/djuren.json`: djuren (ny fil, med kontroll i Go).
- `data/natten.json`: `facklor_slocknar` och hur många fler varelser som
  vaknar sent.
- `data/handelser.json`: att `andas` och `pulsen` kan ske igen.
- `data/spelarsidan.json` och `data/spelkort.json`: raderna och korten.

## Stegen

Varje steg är en egen commit, och användaren provar mellan dem.

1. **Hörseln åt båda hållen** (del 1). Minst kod, och märks genast.
2. **Sysslorna** (del 2), utan varelser som slåss med varandra.
3. **Djuren** (del 3).
4. **Natten** (del 4).
5. **Det som sover i hjärtat** (del 5).
6. **Varelserna slåss med varandra** (del 2), om användaren vill.

## Prova

- Tester i Go för varje del: att ljuden hörs inom `hors` och inte längre,
  att sysslorna och djuren blir likadana med samma frö, att en fackla
  slocknar och att det som sover följer efter. Allt nytt med i bilden,
  som `TestNattenIBilden` gör för natten.
- `-provspel` före och efter steg 2, 4 och 5: sysslorna och natten ändrar
  hur farligt det är, och det som sover ändrar hur ofta man kommer upp
  med hjärtstenen (i dag 20 av 30, [botten.md](botten.md)).
- Webbläsarprovet läser ljuden och djuren. Ljuden och hur det känns får
  användaren pröva.

## Frågor

1. **Ordningen.** Är stegen rätt ordnade, och ska alla med?
2. **Den som sover.** Ska ett hugg i ryggen mot en sovande varelse göra
   mer skada, eller bara vara lättare att få till?
3. **Varelserna mot varandra.** Ska de slåss med varandra (steg 6), eller
   är det för mycket?
4. **Djuren.** Ska man kunna döda dem, eller ska de bara fly?
5. **Utan ljud.** Ska det man hör också synas, med krusningen vid
   minikartan, eller bara höras och stå i journalen?
6. **Det som sover.** Ska det följa efter vandraren uppåt, eller bara
   vakna och vakta botten, så att vägen hem är som i dag?
