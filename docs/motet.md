# Plan: mötet i centrum

> **Ersatt** 2026-12-02 av [ensam.md](ensam.md). Steg 0–2 byggdes, och
> steg 1 och 2 togs bort igen när spelet blev för en; steg 3 och 4
> byggdes aldrig. Planen står kvar som historia.

Användaren valde 2026-12-02 riktning B och sedan A i
[riktningar.md](riktningar.md): först ska mötet bära spelet, och sedan
kommer djupet nedåt med nivåer. Den här planen gäller B. A får en egen
plan när B är byggt och provat.

Tanken är att det ska löna sig att mötas en stund och sedan gå isär. Det
som förslaget lovade vid mötet byggs: att läka varandra och det som kräver
två. Var och en har fortfarande sin egen packning och sitt eget djup, och
ingenting här tvingar fram att man följs åt hela natten.

Planen har fem steg. Varje steg byggs, får en commit och ett stopp så att
användaren kan prova, som förut.

## Steg 0: texterna

Det som var fel i texterna, enligt riktningar.md, rättas innan något nytt
byggs:

- **Förslaget** får ett stycke Hur det blev, överst efter
  sammanfattningen. Där står att natten är klockan och facklan den
  resurs man behöver den andra för, att det finns tre klasser med
  Magikern, att mötesläget bara ger avståndet mellan ingångarna, att
  djupet har en nivå tills A är byggt, och att ett steg tar tre takter,
  ungefär 3,3 rutor i sekunden. Förslaget i övrigt står kvar som det
  skrevs.
- **Att ana den andra** (punkt 4) blir en regel i förslaget i stället för
  "ingen ser den andra på avstånd". Man ser den andra bara i det man själv
  ser, men man får veta att hen finns genom spåren, ljuden, skenet från
  hens fackla, kristallerna, klyftorna och från den som har gått upp.
  Listan står i förslaget och CLAUDE.md; den behöver ingen kod.
- **Orden i CLAUDE.md** (punkt 12, 13): kartan, minikartan, pergamentet
  och krönikans karta skiljs åt, och listan med fönster säger
  minikartan. M döljer minikartan i sitt fönster, inte kolumnen.
- **Namnet** (punkt 8): stycket om spelfönstret i CLAUDE.md skrivs utan
  det tidigare projektets namn.

Två små ändringar på värdsidan hör också hit (Avgjort):

- **Ensam tas bort** (punkt 14). Sällskapen blir Två människor, Med
  AI-kamraten och Två AI-vandrare. En spelledare som hade valt Ensam får
  Med AI-kamraten. Texterna tas bort på båda språken, och
  docs/sallskapet.md och CLAUDE.md säger det.
- **Natten utan gräns** (punkt 1) försvinner från värdsidan men finns
  kvar för simuleringen och proven.

## Steg 1: nära varandra

Det som gör det lönt att stå nära den andra en stund. "Nära" är inom tre
rutor, som vilan tillsammans redan räknar (`tillsammans` i `sparen.go`).

- **Att läka** (punkt 7): den som står bredvid den andra och har fler än
  ett liv kan ge henom ett (`lk`, en ny knapp bland handlingarna och
  tangenten H). Det tar en stund, som dyrkarna, och avbryts av strid.
  AI:n läker den som har ett liv kvar.
- **En fackla för två**: inom tre rutor brinner bara den ena facklan ner,
  den som har mest kvar. Båda lyser.
- **Inget mörker bredvid den andra**: den som har släckt fackla bredvid
  någon med tänd får inte varelsernas övertag (`morker_kraft`).
- **Lägerelden**: generatorn lägger ut **eldstäder**, några per natt,
  i salarna och kryptorna. Lägger två som står vid samma eldstad var sin
  fackla i den (F) får båda alla liv tillbaka, och inga varelser vaknar
  eller kommer inom några rutor en stund. Varje eldstad brinner en gång.
- **Mötets värme**: efter ett möte vilar man fortare och facklan brinner
  långsammare i några minuter, och det bleknar. Det syns som ett litet
  kort och på bågen.

Siffrorna ligger i `data/sparen.json` och `data/strid.json`. Ett spelkort
för läkningen, med ett nytt motiv.

### Hur det blev (steg 1)

Steg 1 är byggt (`nara.go`, siffrorna i `data/sparen.json`,
`data/strid.json` och `data/djupet.json`).

- **Läka** är `lk`, tangenten H och en ny ikon bland handlingarna. Det
  tar `laka_sekunder` och avbryts när någon av dem går, slår, träffas
  eller en varelse står bredvid. Den som läker ger ett liv, och vilan
  börjar om för henom. Båda får ett kort med det nya motivet `lakning`.
  AI:n går till den andra som har ett liv kvar och läker, och står still
  när den själv läks.
- **En fackla för två**: inom `nara` rutor brinner bara den med mest kvar,
  och vid lika den med lägst plats, så att de brinner varannan takt.
- **Inget mörker**: `morker_kraft` gäller inte den som står nära någon
  med tänd fackla.
- **Lägerelden**: generatorn lägger en eldstad (dekoren `lagereld`, eftersom
  `eldstad` redan var gruvans kalla eldstad) mitt i ett rum i ungefär var
  sjunde chunk i salarna och kryptorna, med en egen slump. F inom
  `eld_radie` lägger en fackla ur packningen, eller den som brinner. När
  två har lagt var sin och står vid den tänds elden: båda får alla liv,
  kortet `lagerelden`, och i `lugn_sekunder` vaknar inget inom två chunks
  och ingen varelse jagar eller går inom `lugn_radie` rutor. Elden syns
  med lågor och ljus på kartan, och eldstäderna sparas i bilden. AI:n
  lägger sin fackla när den andra har lagt sin, och lägger den första när
  den andra står nära och någon av dem saknar liv.
- **Mötets värme**: medan de ser varandra och `varme_sekunder` efter
  vilar man fortare och facklan brinner långsammare, och det bleknar. Det
  syns som en varm ring runt minikartan, och ett litet kort när värmen
  kommer tillbaka vid ett senare möte.

Provat på sin gren (`791928f`): testerna, `verktyg/kontroll.sh`,
robotarna på båda språken, webbläsarprovet och provet av samma frö. Hur
det gick ihop med steg 0 och 2 står i Läget nedan.

## Steg 2: det som kräver två

Nya delar i generatorn, som läggs ut så att varje natt har några av dem
mellan ingångarna, med det bästa innehållet bakom sig. Ingen av dem går att
klara ensam, och ingen av dem stänger vägen hem.

- **Tunga gallret**: ett galler med en **platta** bredvid. Gallret står
  öppet så länge någon står på plattan. Bakom ligger en kammare med en
  kista. Den ena står kvar medan den andra går in; sedan byter de, eller
  inte.
- **Dubbla spakar**: två spakar några rutor isär, utom synhåll för
  varandra. Dras båda inom tio sekunder öppnas en **skattkammare** med en
  kista för var och en. Den som drar den ena hör ett ljud genom väggen
  från den andra spaken.
- **Tvillingkistan**: öppnas bara med F när båda står vid den, och ger
  var och en sitt eget innehåll, ur var sin taktslump.
- **Låst från andra sidan** (punkt 5): portarna med galler (`=`) får en
  sida. F från den olåsta sidan öppnar gallret för båda. Den som står på
  fel sida ser vilken sida som går, och kan rista ett tecken om det.

Allt som öppnas sparas i bilden och syns för båda.

### Hur det blev (steg 2)

Byggt i `tva.go`, med siffrorna i `data/tva.json`:

- **Var:** en chunk som ligger högst en chunk från linjen mellan
  ingångarnas chunks får något med chansen 0,3, ur en egen slump, så att
  resten av djupet blir som förut utom i de chunkarna. Det blir ungefär
  fem per natt i Ibland. Ingångarna får inget. `go run . -karta` visar dem
  rosa, med en ram runt kamrarna.
- **Kamrarna** grävs in i berget bakom en mur, med golv framför och en
  ruta mur runt om, så att de aldrig stänger en väg. Öppningen är ett
  **tungt galler** (`+`), som man ser genom men inte går igenom.
  Kistorna där inne har två och en halv gånger så mycket guld och oftast
  ett föremål.
- **Tunga gallret:** plattan ligger två till fyra steg från gallret.
  Gallret står öppet så länge någon står på plattan, i öppningen eller
  i kammaren, så att ingen blir instängd; därför kan båda gå in om den
  andra hinner in innan den första kliver av. Läget räknas om varje takt
  och behöver inte sparas.
- **Dubbla spakar:** spakarna står sex till fjorton steg isär utan fri
  sikt mellan dem. De måste dras inom tio sekunder **av två olika**, annars
  kunde en ensam springa mellan dem. Den som drar hör kedjan från den
  andra spaken, och den andra hör den inom 40 rutor. En dragen spak syns
  nere, och går upp igen när tiden har gått.
- **Tvillingkistan** ställs där det är golv runt om. F öppnar den bara när
  båda står vid den, och var och en får guld och kanske ett föremål ur
  sin egen taktslump, direkt i ryggsäcken.
- **Låst från andra sidan:** varje kant med galler har en sida med
  regeln, ur fröet. F från den sidan öppnar hela porten för båda. På fel
  sida säger loggen var regeln sitter, och regeln syns i 3D; dyrkarna
  fungerar som förut från båda sidor.
- Spelkort med nya motiv (`tunga_gallret`, `dubbla_spakar`,
  `skattkammare`, `tvillingkista`, `regel`), ny dekor (plattan, spakarna
  och tvillingkistan, också öppen och nere) och ljudet `kedja`.
- AI:n gör inget särskilt än (steg 3). Den går in i en kammare när
  gallret står öppet och tar kistan, och den blir aldrig instängd.

## Steg 3: AI:n som samarbetar

Det svåraste i planen. AI:n ska kännas som en person, inte som en maskin
som väntar.

- AI:n som har sett något som kräver två, och vet var den andra senast
  var, **ristar ett nytt tecken**, ”hjälp mig här”, och går mot den andra
  en stund om hen inte är långt bort.
- AI:n som läser tecknet ”hjälp mig här” går dit om personligheten vill:
  den nyfikna ofta, den giriga om det finns guld, den försiktiga sällan.
- Vid det som kräver två tar AI:n den roll som är kvar: plattan om
  människan går mot gallret, den andra spaken om hen drar i den ena.
- Två AI-vandrare klarar det som kräver två, så att provläget och
  `-simulera` kan mäta det.

Mötesprovet (`verktyg/motesprov.mjs`) mäter också hur ofta det som kräver
två blir öppnat, och hur ofta någon läker den andra.

## Steg 4: krönikan och det som räknas

- **Det man gjorde för varandra** (punkt 9, 10): krönikan får en rad för
  var och en med det hen gav, läkte och öppnade tillsammans, och om de
  gick upp tillsammans. Det står bredvid guldet, inte i stället för det.
- **Ljusschaktet** ger den som går upp tillsammans med den andra en del
  till, som ett föremål ur en egen lista i `data/natten.json`.
- **Den dödas packning** (punkt 6): det man tar ur den andras hög räknas
  som en gåva i krönikan, och bär man upp det räknas det. Den som väcks
  får tillbaka det som ligger kvar i högen.

## Avgjort

Användaren godkände planen 2026-12-02 och svarade på frågorna:

1. **Ensam tas bort** (punkt 14), i steg 0. Den som vill spela själv
   spelar med AI-kamraten.
2. **Natten utan gräns** finns bara för simuleringen och proven, i steg 0.
3. **Ett tal för natten**: användaren svarade inte, så det blir mitt
   förslag: inget tal i B. Krönikan berättar, och talet kommer med
   djupet i A.
4. **Att läka kostar ett eget liv.**
5. **Lägerelden är med** i steg 1.

## Parallellt

Användaren bad 2026-12-02 att steg 0, 1 och 2 byggs samtidigt, i var sin
session med en egen gren. De slås ihop på `main` när användaren har
provat, och sedan byggs steg 3 och sist steg 4. Steg 1 och 2 rör samma
filer (`lobby.go`, texterna, spelkorten, generatorn), så krockarna löses
när de slås ihop.

## Läget 2026-12-02

Användaren bad om en paus, och det här är gjort:

- **Steg 0** är byggt och ihopslaget på `main` (`fd30690`).
- **Steg 2** är byggt och ihopslaget på `main` (`d1ae0ed`, sammanslagen i
  `0718bd7`). Dess webbläsarprov hittade något när telefonen kommer
  tillbaka efter att skalet har laddats om. Jämförelsen med `main`
  avbröts för pausen, så det är inte avgjort om det är nytt eller
  belastningen från tre sessioner som provade samtidigt.
- **Steg 1** är incheckat på `main`, ihopslaget med steg 2. De sju
  krockarna (eldstaden och det som kräver två på samma ställen i
  `djupet.go`, `lobby.go`, `vandring.go`, `kortbilder.ts`, `djupet.json`,
  `kartan.json` och `spelkort.json`) är lösta så att båda står kvar.
- **Provat på helheten** (steg 0, 1 och 2 tillsammans): Go-testerna och
  `verktyg/kontroll.sh`, robotarna (0 fynd), webbläsarprovet på svenska
  och engelska, mötesprovet (50 sekunder) och provet av samma frö (7, 23
  och 101, 8,4 minuter) går igenom. Fyndet med facklan på engelska var
  provet: det väntade bara på att F gick, och F går också vid en
  eldstad. Nu väntar det på att vandraren står vid facklan.

Efter det kommer steg 3, AI:n som samarbetar.
