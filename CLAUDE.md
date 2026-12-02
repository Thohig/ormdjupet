# Ormdjupet

Ormdjupet är en oändlig dungeon crawler för två spelare, eller
en spelare och en AI, i webbläsaren. Spelet går i realtid på ett rutnät,
och världen genereras i chunks från fröet. Det körs i spelledarens flik
utan server, och den andra ansluter med en länk över WebRTC.

Ormdjupet är fristående. Det är inspirerat av två tidigare projekt,
Ormtornet och Balen, och delar ur dem har kopierats hit och skrivits om,
men inget i Ormdjupet beror på dem. Kod, kommentarer, data, sidorna och
README hänvisar inte till dem, utom README:s rad om inspirationen. Bara
förslaget och planerna i `docs/` säger varifrån något kopierades, så att
det går att följa. `verktyg/kontroll.sh` stoppar namnen utanför `docs/`.

**Namnet** är Ormdjupet (användaren 2026-11-29); arbetsnamnet var Djupet.
Namnet nickar mot Ormtornet, men det är bara namnet. Mappen, Go-modulen
`djupet`, programmet, appens id för reläerna och nycklarna i webbläsaren
heter som förut, och ”djupet” i texterna är världen, inte spelet.

Hela idén står i [docs/forslag.md](docs/forslag.md). README beskriver hur
man startar, provar och bygger.

## Arbetssätt

- Skriv på svenska: i svar, i kod och kommentarer, och i spelets texter.
  Namnen i koden är svenska i både Go och TypeScript, utan å, ä och ö
  (`Plats`, `anslut`, `platsnyckel`). Standardbibliotekets namn står kvar
  som de är.
- Spelet är bara på svenska (användaren 2026-12-02,
  [docs/bara-svenska.md](docs/bara-svenska.md)). Grunden kan fler språk,
  men spelet har inga översättningar.
- Bygg i steg. Skriv en plan för varje steg i `docs/` och vänta på att
  användaren godkänner den. Bygg sedan, gör en commit och stanna, så att
  användaren kan prova innan nästa steg.
- Fråga när något i förslaget eller i planen är oklart, i stället för att
  gissa.
- Kör `verktyg/kontroll.sh` innan varje commit. Den kör gofmt, go vet,
  testerna, kontrollen av datafilerna, tsc, Vite-bygget och
  textkontrollen, och kontrollerar att grunden inte vet något om spelet.
  De långa proven körs **före en push**, inte efter varje steg
  (användaren 2026-12-02, [docs/proven.md](docs/proven.md)):
  `verktyg/vilka-prov.sh` säger vilka det som inte är pushat behöver.
  Robotarna (`verktyg/provspelare.mjs`) och webbläsarprovet
  (`verktyg/webbprov.mjs`, 4 minuter) hör till texterna, sidorna och
  grunden, mötesprovet (`verktyg/motesprov.mjs`, en minut) till mötet,
  gåvorna och krönikan, och provet av samma frö (`verktyg/froprov.mjs`,
  8 minuter) till AI:n, varelserna, striden och slumpen. Under ett steg
  räcker `kontroll.sh` och det prov som hör till det man ändrar, när det
  behövs för att se att det fungerar. Kör proven **ett i taget**, aldrig
  samtidigt i flera sessioner: datorn blir för långsam, och fynden blir
  fel. README säger hur.
- Allt innehåll (texter, namn, siffror, reläerna och senare djupet,
  varelserna, fällorna, klasserna och föremålen) ligger i `data/` och ska
  kunna ändras utan att röra koden. Ingenting i spelet får bygga på att
  något i `data/` är hemligt, eftersom repot ska bli publikt. Variationen
  kommer från fröet.
- Inget byggt checkas in: inte `klient/dist/`, inte `sida/`, inte wasm och
  inte `node_modules/`.
- Klienten är TypeScript i moduler, byggd med Vite. Inget vanligt
  JavaScript och ingen stor fil med allt.
- Det som ritas om varje takt får inte byta ut knappar eller deras
  text i onödan: Safari släpper ett klick om textnoden byts mitt i det.
  Sätt texter med `skriv` (`klient/src/grund/vy.ts`), och bygg om en
  lista med knappar bara när det den visar ändras (`docs/sallskapet.md`,
  Följ i Safari). Webbläsarprovet kör Chromium och märker det inte.
- Undvik långa rader med upprepade tecken i kod och utdata. Bygg ramar och
  mätare med fast bredd i kod.
- Repot är publikt på <https://github.com/Thohig/ormdjupet>, och spelet
  läggs ut på <https://thohig.github.io/ormdjupet/> av GitHub Actions vid
  varje push till `main` (användaren 2026-11-29). Fråga innan du pushar,
  eftersom det syns utåt direkt. Allt provas först med en lokal server.
  TURN väntar (Senare i [docs/grunden.md](docs/grunden.md)); fråga innan
  du börjar på det.
- **Samarbete med egna belöningar.** Var och en har sin egen packning och
  sitt eget djup. Mötet ska vara en lättnad och spåren av den andra
  hoppfulla, inte hotfulla.
- **Spelfönstret och kolumnen** (användaren 2026-12-02, i stället för
  att kartan fyller hela fönstret, 2026-11-29): kameran
  är nära vandraren, och kartan fyller spelfönstret med korten ovanpå.
  Till höger står alltid en kolumn med minikartan, dockan, ryggsäcken
  och knapparna som ritade ikoner. Loggen blir en journal. Allt kan dras
  ut över spelfönstret, minimeras och expanderas
  ([docs/kolumnen.md](docs/kolumnen.md)).
- **Bara datorn** (användaren 2026-12-02,
  [docs/bara-svenska.md](docs/bara-svenska.md)): det finns ingen
  mobilversion. Den som ansluter med en telefon får en varning
  (`klient/src/datorvarning.ts`) och kan spela ändå, men kolumnen står
  där också på en smal skärm.
- **Tre genomtänkta klasser hellre än många oklara** (användaren
  2026-11-29): Legoknekten håller fronten, Tjuven hittar guld och fällor,
  Magikern slår på avstånd. Varje klass ska ha en tydlig roll och en
  tydlig svaghet. Fler läggs bara till när användaren ber om det.

## Grunden

Det som inte handlar om själva spelet ligger i egna mappar, så att nätet,
platserna och skalet hålls isär från spelet:

- `grund/` i Go,
- `klient/src/grund/` i TypeScript.

Grunden får inte importera något från spelet. `verktyg/kontroll.sh`
stoppar en sådan import. Behöver grunden veta något om spelet går det
genom ett gränssnitt som spelet fyller i (`Spel`, och de valfria
`Bildbar` och `KlientTillstand`).

## Ord

Så här skiljer vi på sakerna när användaren ger instruktioner. Orden för
senare steg fylls i när stegen byggs.

- **spelledaren**: personen som öppnar sidan, skickar länken och leder
  kvällen. Spelledaren kan också spela själv, och gör det oftast.
- **spelledarens dator**: datorn där skalet, eller den lokala servern,
  körs.
- **värdsidan**: spelledarens sida, med länken, vem som har anslutit och
  inställningarna. Den andra spelaren ser den aldrig. Vid trappan har var
  och en ett kort med klassens motiv och en **fackla** som är tänd, osar
  eller har slocknat, och under vandringen står **loggboken** där, med
  det som har hänt men aldrig var någon är.
- **stämningen** (`stamningen.go`, `klient/src/stamning.ts`,
  `data/stamningen.json`, `docs/stamningen.md`): det som antyder
  **djupets hemlighet**, att något stort lever längre ner, utan att säga
  vad. Hemligheten är inte ormen och bestäms senare. Raderna från djupet
  kommer i loggboken och i **nedstigningen**, när kameran sjunker ner
  till trappan genom mörkret och facklan tänds sist. **Introt** är några
  rader i mörkret första gången spelarsidan öppnas, och **Berätta igen**
  i lobbyn visar det på nytt.
- **skalet**: spelledarens flik när spelet kommer som en sida. Det kör
  spelet i en Web Worker med WebAssembly och visar värdsidan eller
  spelarsidan i en ram. Ramen kan byta sida, men skalet ligger kvar.
- **länken**: adressen med rumskod och nyckel,
  `#rum=<kod>&nyckel=<nyckel>`, som den andra öppnar för att ansluta till
  skalet över WebRTC. Koden och nyckeln står efter `#` och skickas aldrig
  till servern som lämnar ut sidan.
- **spelarsidan**: sidan spelarna ser, och spelledaren när hen går in
  själv.
- **lobbyn**: det som syns innan en vandring börjar. På spelarsidan står
  en **prick** och ett slumpat namn för var och en, och knappen **Redo**.
  Bakom står **trappans topp** (`klient/src/lobbyscen.ts`,
  `docs/lobbyn.md`): de två vandrarna i 3D i sin klass, med en fackla som
  är tänd, osar eller är släckt, och som går ner för trappan när ni går
  ner.
- **platsen**: en av kvällens två platser, som en människa eller
  AI-kamraten sitter på.
- **platsnyckeln**: en slumpad nyckel som bara den spelarens webbläsare
  har. Med den får man tillbaka sin plats efter en omladdning eller när
  man öppnar länken igen.
- **vandraren**: den man spelar i djupet. Två vandrare går ner samma natt.
- **AI-kamraten**: den plats som datorn spelar när man spelar ensam.
- **frånvarande vandrare**: en människa vars sida är borta. Efter så många
  sekunder som spelledaren har valt tar AI:n över platsen och låter
  vandraren stå kvar. Att komma tillbaka, eller ett eget önskemål, ger
  platsen tillbaka. Den som står still tas inte över.
- **pausen**: när ingen människa är ansluten står takten still, så att
  AI:n inte spelar klart vandringen ensam.
- **kvällen**: allt som händer så länge skalet är öppet, en eller flera
  vandringar. Stäng kvällen på värdsidan avslutar den.
- **vandringen**: från lobbyn tills båda vandrarna har gått upp eller
  dött, eller det gryr. Grundens "omgången".
- **takten** (`grund/takt.go`): spelledarens flik avgör världen tio
  gånger i sekunden. En **takt** är ett sådant avgörande, och allt i
  spelet räknas i takter. Det man vill göra är ett **önskemål** som tas
  emot mellan takterna, i den ordning de kom (`data/takt.json`): gå åt ett håll (`g:n`), gå till en ruta
  (`m:x,y`), stanna (`sta`) och gå upp (`upp`). Ett **steg** tar tre
  takter (`data/takt.json`), och pricken **glider** mellan rutorna.
- **djupet** (`djupet.go`): världen, i **chunks** på 32 × 32 **rutor**,
  byggd från fröet och chunkens läge (`grund.Delslump`). Varje kant mellan
  två chunks har **portar** som båda är överens om. En chunk är **salar**
  (rum och korridorer) eller **grottor**. Några portar är **stängda**:
  **rasade**, **låsta** från andra sidan eller **gömda**, men bara där
  kanten har en öppen till. Varje vandrare har en **ingång**, en trappa
  mitt i sitt **ingångsrum**, några chunks från den andra.
  **Gå ner** tar båda dit från lobbyn; **gå upp** gör man på en väg upp,
  och vandringen är slut när båda är uppe.
- **temana** (`teman.go`, `data/djupet.json`, `docs/miljoerna.md`):
  djupets karaktär i ett område, **de gamla salarna**, **kryptorna**,
  **gruvan**, **de våta grottorna** eller **svampdjupet**. Djupet delas i
  **trakter**; varje trakt lottar ett tema efter avståndet, och en chunk
  får det från den närmaste. Ingången har alltid salarna. Temat avgör
  sorten, rummens **former** (rektangel, rund, kors, pelare, nischer,
  orter), **dekoren** (`klient/src/dekor.ts`), som bara syns, varelserna
  och hur det ser ut (`data/kartan.json`). Loggen säger när man kommer
  in i ett nytt.
- **vattnet** (`terrang.go`, `docs/miljoerna-b.md`): tjärnar i grottorna
  och svampdjupet. I **grunt vatten** (`~`) tar ett steg dubbelt så lång
  tid och fotspåren syns inte; **djupt vatten** (`w`) går inte att gå i.
  Inget av det skymmer sikten.
- **rumsrollen** (`rummen.go`, `data/rummen.json`, `docs/rummen.md`):
  vad ett rum i salarna är, som **matsalen**, **biblioteket**,
  **gravkammaren** eller **orten**, med sin **inredning** och små regler
  (kistan, guldet, varelserna, en lös fackla). Rollen syns bara på
  inredningen.
- **varianten** (`teman.go`, `data/djupet.json`, `docs/rummen.md`): hur en
  chunk i grottorna eller svampdjupet är, som **sjögrottan** eller **den
  lysande lunden**, med siffror ovanpå temats. Loggen säger den första
  gången.
- **händelserna** (`handelser.go`, `data/handelser.json`,
  `docs/rummen.md`): något djupet gör en gång när en vandrare ser en
  **händelsepunkt** nära: en rad och ett ljud, ett **spår** av den andra
  som gick där nyss, kristallerna som klingar mot den andra
  (**riktningen**), **sporerna** som gör att facklan lyser kortare, eller
  en gömd port som öppnas. Det som ändras syns för båda och sparas i
  bilden.
- **vägarna upp** eller **uppgångarna** (`uppgangar.go`,
  `docs/natten.md`): rutor där man kan gå upp: **den gamla trappan** i
  salarna och kryptorna, **repet** i gruvan, **rötterna** i grottorna och
  svampdjupet, båda **ingångarna** och **ljusschaktet**. Man måste ha sett
  en för att **pilen hem** ska peka dit.
- **natten** (`natten.go`, `data/natten.json`, `docs/natten.md`):
  vandringens längd, vald på värdsidan, räknad i takter så att den står
  still i pausen. Natten är klockan, och facklan resursen. Ingen gräns
  finns bara för simuleringen och proven (`-natt 0`). **Bågen** runt minikartan visar vad som är kvar. En
  stund före slutet **dånar** djupet, och **ljusschaktet**, **den sista
  vägen upp**, öppnas mitt emellan de två. Går båda upp där nära varandra
  gick de upp **tillsammans**. **Gryningen** är när natten är slut: den som
  är nere **blir kvar**, och det hen bär räknas inte.
- **klyftorna** (`terrang.go`, `docs/miljoerna-b.md`): rutor (`_`) som
  man ser över men inte kommer över: **sprickor** tvärs genom grottorna,
  med **broar**, och **schakt** i gruvans rum. Den andra på andra sidan
  syns, och det räknas som ett möte.
- **skenet** (`sikt.go`, `docs/miljoerna-b.md`): det som lyser utan
  facklor, **lysande svampar** i svampdjupet och **kristaller** i
  grottorna (hög dekor med `lyser`). Rutorna i ett sken är upplysta för
  sikten, och den som står där utan fackla går inte i mörker. Skenet
  slocknar aldrig och går inte att ta.
- **platserna** eller **landmärkena** (`platser.go`, `data/platser.json`,
  `docs/miljoerna-c.md`): färdigritade platser med namn, som **den
  sjunkna brunnen** eller **den tomma tronen**, ungefär en på tjugo
  chunks. Loggen säger när man kommer till en, pergamentet skriver namnet,
  krönikan säger var man möttes, och AI:n väntar en stund vid en plats
  innan den har mött den andra.
- **mötesläget** (Möten på värdsidan: Sällan, Ibland, Ofta): hur långt
  isär ingångarna ligger, och hur många chunkrader isär norr–söder. Djupet
  är öppet; **rämnan** som delade det är borttagen
  ([docs/oppet-djup.md](docs/oppet-djup.md)).
- **kartan** (`klient/src/karta3d.ts`, `data/kartan.json`): djupet snett
  ovanifrån i three.js i spelfönstret, med **murar**, **berget** bakom
  dem, **facklorna** (lagda av generatorn) och **figurerna**
  (`klient/src/modeller.ts`). **Ljusbilden** har facklornas sken för
  området runt kameran; de närmaste facklorna och vandrarnas egna facklor
  är riktiga ljus, och **månljuset** gör att allt syns tills mörkret kommer.
  **Kameran** följer den egna vandraren med **nivåerna** Nära, Mellan
  och Långt. Sidan får chunkarna två chunks runt den egna
  vandraren, var och en en gång. ”Kartan” är bara den här; de andra
  heter **minikartan**, **pergamentet** och **krönikans karta**.
- **sikten** (`sikt.go`, `klient/src/minne.ts`, `data/sikten.json`): man
  **ser** det man har fri sikt till (skuggkastning) inom den egna
  facklans radie eller i en väggfacklas ljus, högst `sikt_max` rutor bort.
  Det man har sett är **minnet**, mörkt och avfärgat; resten är **det
  okända**, svart. Den andra skickas bara när hen syns. Ett **möte** är
  när båda ser varandra.
- **att ana den andra** (`docs/forslag.md`): man ser den andra bara i
  det man själv ser, men man får veta att hen finns på andra sätt, och
  vart och ett är valt: **spåren** hen lämnar (fotspåren, facklorna,
  tecknen, det som blir kvar), **ljuden genom väggarna**, **skenet** från
  hens fackla bakom en vägg, **kristallerna** som klingar mot hen,
  **klyftorna**, där hen syns på andra sidan, och den som **har gått
  upp**, som ser den andra. Den dödas **viskning** hör också hit.
- **facklan**: brinner i sex minuter och **slocknar** sakta. Man **tar** en
  **väggfackla** (F), **hittar** släckta facklor på golvet och bär dem i
  **packningen** (högst tre), och **tänder** en ny (T). Tagna facklor är
  borta för båda och sparas i bilden.
- **sällskapet** (Sällskap på värdsidan, `docs/sallskapet.md`): **Två
  människor**, **Med AI-kamraten** eller **Två AI-vandrare**. Det gäller
  direkt i lobbyn och mitt i en vandring från nästa. Ensam är borttaget
  (`docs/motet.md`), och ett sparat Ensam blir Med AI-kamraten; att gå
  ner ensam går bara med `-min 1` på den lokala servern.
- **provläget** (Två AI-vandrare, eller `-ai 2`): båda platserna är
  AI-vandrare (`Regler.BaraAI`, `Kvall.SattBaraAI`), och värdsidans
  **Titta** öppnar spelarsidan som **åskådare** (`?titta=0`) med den
  vandrarens sikt. Den som öppnar spelarsidan utan plats följer dem av
  sig själv, och människorna i lobbyn kliver av och tittar. **AI:n utforskar**
  kanten av det den har sett, åt den andras ingång och nära linjen
  mellan ingångarna (`kantPoang`), och vänder hem när
  facklorna inte räcker eller efter personlighetens `langst_bort` rutor.
  Den som **flyr** går ut igen efter vilan, högst `ut_igen` gånger.
  Den följer inte den andras spår strax efter att ha sett henom, och när
  två AI-vandrare möts går den med lägst plats först och den andra följer.
  `-simulera 200 -ai 2` mäter hur ofta två AI-vandrare möts.
- **den platta kartan** (`klient/src/platt.ts`): djupet platt ovanifrån,
  bara när WebGL saknas. `go run . -karta` ritar djupet som en bild och
  `-simulera` mäter det.
- **klassen** (`data/klasser.json`): **Legoknekten**, **Tjuven** eller
  **Magikern**, vald på kortet i lobbyn. AI:n väljer själv. Tjuven
  **smyger** (`syn_mot`): varelserna ser hen på kortare håll. Hen gör ett
  **hugg i ryggen** (`ryggstot`) mot en varelse som inte jagar hen, och
  har **undanflykt** (`undanflykt`): en stund efter en träff går hen
  fortare (`docs/tjuven.md`).
- **varelserna** (`varelser.go`, `data/varelser.json`): läggs ut per
  chunk, fler och farligare längre bort, **vaknar** när en vandrare kommer
  inom två chunks, **jagar** den de ser och ger upp `koppel` rutor
  hemifrån. De skickas bara när de syns.
- **striden** (`strid.go`, `data/strid.json`): man **anfaller** genom att
  gå mot en varelse, med ett tryck på den eller G (`a:ID`); Magikern på
  avstånd. **Liven** är hjärtan; **vilan** ger tillbaka ett i taget, och
  **mörkret** ger varelserna övertag. Den som **dör** lämnar en **hög**
  med guldet och facklorna, som varelsernas guld.
- **kistorna** och **guldet** (`skatter.go`, `data/skatter.json`): F
  öppnar en kista man står vid, och bara guldet man bär upp räknas.
- **ryggsäcken** och **föremålen** (`foremal.go`, `data/foremal.json`,
  `klient/src/ryggsacken.ts`): det man hittar i kistorna, hos varelserna
  och i högarna. **Kistans fönster** visar det som ligger i en öppen kista
  eller en hög bredvid; man **tar** det (`k:id`, `k:alla`). I öppnar
  ryggsäcken, en säck av mörkbrunt läder med en säcks form, utan text,
  där man tittar ner i den öppna säcken. Ett dubbelklick knyter ihop den
  till en **liten säck** som kan flyttas, och ett till öppnar den.
  Föremålen ligger fritt på botten (`p:id,x,y`), som sina egna bilder,
  och dras ut för att **släppas** på golvet (`s:id`); facklorna ligger
  där som små facklor och guldet som **högar** av mynt, som också dras:
  en fackla ut läggs på golvet (`l`), till dockan tänds den (`tand`), och
  en hög delas med skift och ges bort på Ge till (`gg:n`). Högarna finns
  bara på sidan. **Tyngden** är föremålen, facklorna och guldet; den står
  när man håller musen över säcken, och över gränsen går man långsammare
  och journalen säger det. Den andra ser aldrig ens ryggsäck.
- **dockan** (`dockan.go`, `klient/src/dockan.ts`): figuren med
  platserna som **ramar** runt sig, och det man **har på sig**
  (`pa:id`, `av:id`), öppnad med P, på **platserna** huvudet, halsen,
  axlarna (manteln), kroppen, vänster och höger hand (eller båda),
  fingret, bältet och fötterna. Det lägger sina **värden** till klassens
  (`d.varde`), med **straff** för vissa klasser, och syns på figuren för
  båda. **Facklan sitter i vänster hand**: en sköld eller ett vapen för
  båda händerna **släcker** den, och T tänder den igen och tar av det.
- **gåvorna** (`gavor.go`, `docs/gavorna.md`): den som står bredvid den
  andra kan **ge** ett föremål (`ge:id`, fältet Ge till … i ryggsäcken)
  eller guld (`gg:n`). AI:n ger det den andra blir bättre av. Den dödas
  hög visas som hens **packning** i kistans fönster, och krönikan säger
  vad var och en gav och **bar upp**.
- **dryckerna** och föremålens egna regler (`drycker.go`, `verkan.go`,
  `docs/fler-foremal.md`): en **dryck** dricks med `pa:id` och kan
  **verka** en stund; **skålen** delas med den som står bredvid. Ett
  föremål kan **vända** (efter dånet, djupt nere, efter en stund på sig,
  medan man ser den andra, eller **hel** vid ett möte), vara
  **förbannat** så att bara den andra kan **lyfta** av det, och ger +1
  när det var en **gåva**. **Dyrkarna** öppnar ett galler och **kroken**
  blir en bro över en klyfta.
- **de delade händelserna** (`delade.go`, `docs/delade.md`): en
  **spak**, **klocka**, **sluss**, **eldskål**, **brunn** eller **spegel**
  som man trycker F vid, och som hjälper den andra långt bort.
- **nära varandra** (`nara.go`, `docs/motet.md`): inom tre rutor från
  den andra. Man kan **läka** henom (H, `lk`) med ett av sina egna liv,
  bara den ena facklan brinner ner, och mörket ger inte varelserna
  övertag bredvid någon med tänd fackla. Efter ett möte ger **mötets
  värme** snabbare vila och en fackla som brinner långsammare en stund.
  Två som lägger var sin fackla i en **eldstad** tänder **lägerelden**:
  alla liv tillbaka, och varelserna håller sig borta en stund.
- **det som kräver två** (`tva.go`, `data/tva.json`, `docs/motet.md`):
  delar nära linjen mellan ingångarna som ingen klarar ensam: det
  **tunga gallret** (`+`) som står öppet medan någon står på **plattan**,
  de **dubbla spakarna** som öppnar en **skattkammare** när två drar dem
  inom tio sekunder, och **tvillingkistan** som öppnas när båda står vid
  den. **Kamrarna** grävs in i berget och stänger aldrig en väg. Portarna
  med galler har en sida med **regeln**, där F öppnar dem för båda.
- **väckelsen** (`vackelsen.go`, `data/vackelsen.json`,
  `docs/vackelsen.md`): den dödas **låga** bärs bort av en
  **lågbärare**; den döda är ett **irrbloss** medan den brinner, och den
  som bär lågan till **kroppen** väcker henom, en gång per natt.
- **fällorna** (`fallor.go`, `data/fallor.json`): man **känner till** en
  fälla när den syns inom facklans radie, en **gömd** först bredvid. Den
  **utlöses** en gång och syns sedan för båda.
- **spelfönstret** och **kolumnen** (`klient/index.html`, `stil.css`,
  `docs/kolumnen.md`): spelfönstret är kartan med
  toppen, botten, korten och kistan, och kolumnen till höger, svart, har
  minikartan, ryggsäcken, dockan och **ikonerna** (`klient/src/ikoner.ts`),
  ritade knappar som står kvar och är grå när de inte går att använda.
- **fönstren** (`klient/src/grund/fonster.ts`): minikartan, dockan,
  ryggsäcken, journalen och ikonerna (**handlingarna**), som står i
  kolumnen, i **listen** under spelfönstret eller **flyter**. Man drar dem
  i **huvudet**, **minimerar** dem och **expanderar** dem med ett
  dubbelklick (säcken minimeras av ett dubbelklick), och drar i
  **delarna** (kanterna) för att ändra kolumnens bredd och listens höjd;
  utan list ligger delaren med ett grepp i spelfönstrets nederkant. Allt sparas i webbläsaren; **Ställ tillbaka**
  ställer tillbaka det.
- **journalen**: allt som har hänt under vandringen, med tiden, i stället
  för loggen på datorn (J). Kvällen skickar de senaste raderna med deras
  **nummer** (`loggN`) och sekund (`loggSek`), och sidan samlar dem och
  sparar dem i fliken.
- **minikartan** (`klient/src/minikartan.ts`): det runda fältet i
  kolumnen, med det man har sett
  runt vandraren, norr uppåt, **pilen hem** i kanten mot den närmaste väg
  upp man har sett, och **bågen** som visar vad som är kvar av natten. M
  döljer och visar minikartan i sitt fönster; fönstret och kolumnen står
  kvar. Fönstret heter `kartan` i koden.
- **pergamentet** (`klient/src/pergamentet.ts`, `pergamentet.go`): allt
  man har utforskat under vandringen med bläck på papper, öppnat med K
  eller ett tryck på minikartan. Det visar också var man **senast såg**
  den andra. **Nålarna** (`nal:x,y,typ`) sätts med ett långt tryck eller
  högerklick och är bara ens egna. Kameran har inte längre nivån Allt.
- **spåren** (`sparen.go`, `data/sparen.json`): **fotspåren** i den andras
  färg, som bleknar; **uppsatta facklor** (F vid en tom mur); **tomma
  fästen**, öppna kistor och fallna varelser som ligger kvar; **tecknen**
  man ristar med R (`r:typ`); facklor man **lägger** eller **ger** med L
  (`l`); **ljuden genom väggarna**; och den dödas **viskning**.
- **mötet**: när båda ser varandra. Första gången står det stort på
  skärmen, och vid varje möte **ritar** de **av** varandras kartor till
  pergamentet. Två som står nära varandra **vilar tillsammans**, fortare.
- **spelkortet** (`spelkort.go`, `klient/src/spelkort.ts`,
  `data/spelkort.json`): kortet som vänds upp när något ändrar vandraren,
  med **motivet** (`klient/src/kortbilder.ts`), rubriken och siffrorna.
  Kort nära varandra hamnar i **raden**; de **stora korten** (mötet,
  döden, uppe, dånet, tillsammans och gryningen) står mitt på kartan, och **minikorten** visar sig stora vid
  ett tryck. **Klasskorten** i lobbyn är spelkort. Alla motiv syns på
  `kortbilder.html`, och all dekor och inredning i 3D på
  `dekorbilder.html`.
- **personligheten** (`ai.go`, `data/ai.json`): AI-kamratens sätt, **den
  försiktiga**, **den giriga** eller **den nyfikna**, som spelledaren
  väljer på värdsidan eller slumpen. Den avgör hur långt AI:n går, när den
  vänder och flyr, guldet, hur den letar efter den andra och följer spår,
  och klassen den väljer. AI:n **läser tecknen** och **följer med** en
  stund vid mötet.
- **krönikan** (`kronika.go`, `klient/src/kronikan.ts`,
  `data/kronikan.json`): det som står över spelarsidan när vandringen är
  slut: **krönikans karta** med båda **vägarna**, **höjdpunkterna** i var sin spalt
  med minikort, mötet, **korsningen** och **närmast** mitt emellan, och
  hur det slutade. Den byggs en gång och sparas i bilden.
- **fröet**: talet som avgör vandringen. Samma frö och samma önskemål ger
  samma vandring. Under vandringen drar AI:n, varelserna, striden och
  natten ur **taktslumpen** (`taktslump` i `vandring.go`), en egen per
  takt och per plats eller varelse, inte ur kvällens gemensamma slump.
  Det en sida får räknar aldrig om något i spelet: sikten räknas när
  vandringen börjar och efter varje takt.
- **avtrycket** (`avtryck.go`, `docs/samma-fro.md`): ett tal för varje
  takt i vandringen, av vandrarna och varelserna, med hela läget var
  tionde takt. Simuleringen skriver dem (`-avtryck`), och spelledarens
  webbläsare hämtar dem (`/spelledare/avtryck`, `window.djupetVard`).
  **Provet av samma frö** (`verktyg/froprov.mjs`) jämför dem från
  simuleringen, servern och skalet.
- **tillståndet i fliken** eller **bilden**: en ögonblicksbild av
  kvällen som skalet sparar i `sessionStorage`, så att en omladdning inte
  stänger den (`grund/bild.go`). Det spelet självt vill spara lägger det i
  bilden genom `grund.Bildbar`. Nytt i spelets tillstånd ska med i bilden.
- **reläerna**: de publika Nostr-reläerna som skalet och spelarna hittar
  varandra genom, i `data/natet.json`. De ser aldrig spelet.
- **språket**: svenska. Engelskan togs bort 2026-12-02; grunden kan
  fler språk om det kommer tillbaka.
- **sidornas texter**: spelarsidans och värdsidans egna texter i
  `data/spelarsidan.json` och `data/vardsidan.json`. En
  text med `{n}` har en egen text med `_en` efter nyckeln när den blir fel
  med talet 1, och sidorna och Go tar den då.

Spelarna ser ordet "spelledare" i spelets texter, aldrig "värdsidan".

## Idéer och att göra

- [docs/ideer.md](docs/ideer.md): det förslaget och planerna har skjutit
  till senare, som det som kräver två, fler nivåer, föremål och TURN.
  Varje idé får en egen plan innan den byggs.
- [docs/todo.md](docs/todo.md): lösa trådar i det som redan finns, det
  viktigaste först.

## Planerat

- [docs/forslag.md](docs/forslag.md): hela förslaget, med stegen från
  grunden till slutet.
- [docs/grunden.md](docs/grunden.md): steg 1 i förslaget, grunden, och hur
  takten läggs in i steg 2. Allt i Stegen är byggt.
- [docs/takten.md](docs/takten.md): steg 2 i förslaget, takten i grunden
  och en prick per vandrare som går i realtid på en tom yta. Allt är
  byggt.
- [docs/generatorn.md](docs/generatorn.md): steg 3 i förslaget, djupet i
  chunks från fröet, ingångarna, rämnan och korsningarna, med en platt
  karta och simulering. Allt är byggt.
- [docs/kartan.md](docs/kartan.md): steg 4 i förslaget, kartan snett
  ovanifrån i three.js med kameran som följer vandraren nära, murarna,
  golvet och facklorna. Allt är byggt.
- [docs/sikten.md](docs/sikten.md): steg 5a, den första delen av steg 5
  i förslaget: sikten, minnet, facklan som brinner ner och provläget med
  två AI-vandrare. Allt är byggt.
- [docs/varelserna.md](docs/varelserna.md): steg 5b, resten av steg 5:
  de tre klasserna, varelserna, striden, döden, guldet och fällorna.
  Allt är byggt.
- [docs/pergamentet.md](docs/pergamentet.md): steg 5c, minikartan och
  pergamentet, byggda från minnet, med pilen hem och nålar. Allt är
  byggt.
- [docs/sparen.md](docs/sparen.md): steg 6 i förslaget, spåren av den
  andra: fotspåren, det som blir kvar, facklor på väggen, tecknen, ljuden
  genom väggarna, viskningen och mötet med kartorna som ritas av. Allt är
  byggt.
- [docs/spelkorten.md](docs/spelkorten.md): steg 7 i förslaget,
  spelkorten: ett kort när något ändrar dig, i realtid, med ramen
  och motiv i TypeScript och nya motiv för spåren och mötet. Allt är
  byggt.
- [docs/ai.md](docs/ai.md): steg 8 i förslaget, AI-kamraten med
  personligheter (försiktig, girig, nyfiken) i `data/ai.json`, som läser
  tecknen, följer med vid mötet och känns som en person. Allt är byggt.
- [docs/slutet.md](docs/slutet.md): steg 9 i förslaget, det sista:
  krönikan med båda vägarna (A), och GitHub och Pages (B), som börjar
  först när användaren har sagt ja och namnet är bestämt. Allt är byggt,
  och spelet ligger ute.
- [docs/losa-tradar.md](docs/losa-tradar.md): lösa trådar ur todo.md:
  mötena, Tjuven, kortet på telefonen och ”Sparat”, och samma frö som
  ger samma vandring och mötesprovet. Allt är byggt.
- [docs/ryggsacken.md](docs/ryggsacken.md): förslaget om ryggsäcken och
  dockan i Ultima Onlines anda, i tre steg.
- [docs/foremalen.md](docs/foremalen.md): steg 1 och 2 i förslaget,
  ryggsäcken med föremålen och dockan. Allt är byggt.
- [docs/gavorna.md](docs/gavorna.md): steg 3 i förslaget, att ge
  föremål och guld, den dödas packning och krönikan. Allt är byggt.
- [docs/oppet-djup.md](docs/oppet-djup.md): ett öppet djup utan rämnan,
  där mötesläget bara styr var ingångarna ligger. Allt är byggt.
- [docs/miljoerna.md](docs/miljoerna.md): miljöerna, del A: temana,
  rumsformerna och dekoren. Allt är byggt; del B och C väntar.
- [docs/miljoerna-b.md](docs/miljoerna-b.md): miljöerna, del B: vattnet,
  klyftorna och skenet, terräng med egna regler. Allt är byggt.
- [docs/stamningen.md](docs/stamningen.md): stämningen: värdsidan,
  nedstigningen och introt, som antyder djupets hemlighet. Allt är byggt.
- [docs/miljoerna-c.md](docs/miljoerna-c.md): miljöerna, del C:
  landmärkena, färdigritade platser med namn. Allt är byggt.
- [docs/lobbyn.md](docs/lobbyn.md): lobbyn som trappans topp i 3D, med
  de två vandrarna och deras facklor. Allt är byggt.
- [docs/provspelet.md](docs/provspelet.md): det provspelet hittade:
  önskemålen som försvinner mellan takterna, skärmen på telefonen,
  svar när inget händer, reläet, och Tjuven och AI:n som ger upp.
  Allt är byggt; Tjuven fick i stället det i tjuven.md.
- [docs/tjuven.md](docs/tjuven.md): Tjuvens undanflykt och hugg i
  ryggen, så att hen inte dör oftare än de andra. Allt är byggt.
- [docs/natten.md](docs/natten.md): vägarna upp i djupet och natten
  som tar slut, med dånet, ljusschaktet och gryningen. Allt är byggt.
- [docs/rummen.md](docs/rummen.md): rumsrollerna och varianterna inom
  temana, med ny inredning (A), och händelserna i djupet (B). Allt är
  byggt.
- [docs/losa-tradar-2.md](docs/losa-tradar-2.md): de lösa trådarna i
  todo.md, andra omgången: shaderfelet, facklan och viskningen i
  webbläsaren, samma frö, telefonen, robotarna, natten i webbläsarprovet,
  tiden för en chunk, portarna, en ruta, provet som inte gick uppåt och
  inredningen. Allt är byggt.
- [docs/sallskapet.md](docs/sallskapet.md): Sällskap på värdsidan, med
  två människor, AI-kamraten eller två AI-vandrare att titta på.
  Allt är byggt; Ensam togs bort i steg 0 i motet.md.
- [docs/fler-foremal.md](docs/fler-foremal.md): fler föremål och
  drycker, med vändningar, förbannelser och gåvans värde. Allt är byggt.
- [docs/delade.md](docs/delade.md): delade händelser som hjälper den
  andra långt bort. Allt är byggt.
- [docs/vackelsen.md](docs/vackelsen.md): väckelsen, lågan och
  irrblosset. Allt är byggt.
- [docs/samma-fro.md](docs/samma-fro.md): samma frö i simuleringen,
  med servern och i skalet, jämfört takt för takt med avtrycken och
  `verktyg/froprov.mjs`. Allt är byggt.
- [docs/provspelet-2.md](docs/provspelet-2.md): det andra provspelet:
  minikartan på en Retina-skärm, fällan man just har upptäckt och loggen
  ovanpå pergamentet och dockan, och förslag till senare. Allt är
  byggt.
- [docs/provspelet-3.md](docs/provspelet-3.md): det tredje provspelet:
  favicon i webbläsarprovet, varningarna från three.js och säcken som
  byggs om efter ett klick. Allt är byggt.
- [docs/kolumnen.md](docs/kolumnen.md): förslaget om en kolumn till
  höger med minikartan, dockan, ryggsäcken och ritade ikoner, journalen,
  och fönster som kan dras ut, minimeras och expanderas. Steg 1–3 och
  två omgångar av steg 4 (finputsen) är byggda, med säcken som en säck
  och guldets högar; mer finputs kommer när användaren har provat igen.
- [docs/riktningar.md](docs/riktningar.md): analysen av spelidén och tre
  riktningar framåt. Användaren valde 2026-12-02 B, mötet i centrum, och
  sedan A, djupet nedåt med nivåer.
- [docs/motet.md](docs/motet.md): planen för riktning B, i fem steg:
  texterna, nära varandra, det som kräver två, AI:n som samarbetar och
  krönikan. Godkänd 2026-12-02. Steg 0–2 är på `main`; steg 3 och
  4 väntar (Läget i planen).
- [docs/bara-svenska.md](docs/bara-svenska.md): engelskan och
  mobilversionen tas bort, med en varning för den som ansluter med en
  telefon. Allt är byggt.
- [docs/proven.md](docs/proven.md): hur lång tid proven tar och förslag
  på färre. De långa proven före en push, `verktyg/vilka-prov.sh` och
  inga prov samtidigt är byggda.
