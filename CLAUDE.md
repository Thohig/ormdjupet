# Ormdjupet

Ormdjupet är en dungeon crawler för en spelare i webbläsaren: gå djupt,
ta guld och kom upp innan natten är slut. Spelet går i realtid på ett
rutnät, och världen genereras i chunks från fröet, ny för varje frö:
åtta nivåer som smalnar nedåt mot hjärtat. Det körs i spelarens flik
utan server.

Spelet var först för två, som anade varandra i djupet. Användaren valde
2026-12-02 att göra det till ett spel för en, med nivåer nedåt
([docs/ensam.md](docs/ensam.md)). Planerna före den beskriver spelet för
två, som historia.

Ormdjupet är fristående. Det är inspirerat av två tidigare projekt,
Ormtornet och Balen, och delar ur dem har kopierats hit och skrivits om,
men inget i Ormdjupet beror på dem. Kod, kommentarer, data, sidorna och
README hänvisar inte till dem, utom README:s rad om inspirationen. Bara
förslaget och planerna i `docs/` säger varifrån något kopierades, så att
det går att följa. `verktyg/kontroll.sh` stoppar namnen utanför `docs/`.

**Namnet** är Ormdjupet (användaren 2026-11-29); arbetsnamnet var Djupet.
Namnet nickar mot Ormtornet, men det är bara namnet. Mappen, Go-modulen
`djupet`, programmet, appens id och nycklarna i webbläsaren heter som
förut, och ”djupet” i texterna är världen, inte spelet.

Förslaget står i [docs/forslag.md](docs/forslag.md), och det som gäller nu
i [docs/ensam.md](docs/ensam.md). README beskriver hur man startar, provar
och bygger.

## Arbetssätt

- Skriv på svenska: i svar, i kod och kommentarer, och i spelets texter.
  Namnen i koden är svenska i både Go och TypeScript, utan å, ä och ö
  (`Plats`, `anslut`, `platsnyckel`). Standardbibliotekets namn står kvar
  som de är.
- Spelet är bara på svenska och bara för datorn (användaren 2026-12-02,
  [docs/bara-svenska.md](docs/bara-svenska.md)). Grunden kan fler språk,
  men spelet har inga översättningar. Den som öppnar spelet med en
  telefon får en varning (`klient/src/datorvarning.ts`) och kan spela
  ändå.
- **Ett spel för en** (användaren 2026-12-02, [docs/ensam.md](docs/ensam.md)):
  ingen andra spelare och ingen AI. Nätet står kvar oanvänt i grunden,
  så att två spelare kan komma tillbaka, men spelet visar ingen länk.
- Bygg i steg. Skriv en plan för varje steg i `docs/` och vänta på att
  användaren godkänner den. Bygg sedan, gör en commit och stanna, så att
  användaren kan prova innan nästa steg.
- Fråga när något i förslaget eller i planen är oklart, i stället för att
  gissa.
- Kör `verktyg/kontroll.sh` innan varje commit. Den kör gofmt, go vet,
  testerna, kontrollen av datafilerna, tsc, Vite-bygget och
  textkontrollen, och kontrollerar att grunden inte vet något om spelet.
  Webbläsarprovet (`verktyg/webbprov.mjs`, 3 minuter) körs **före en
  push**, inte efter varje steg (användaren 2026-12-02,
  [docs/proven.md](docs/proven.md)), när `verktyg/vilka-prov.sh` säger
  att det behövs. Kör proven **ett i taget**, aldrig samtidigt i flera
  sessioner. README säger hur.
- Allt innehåll (texter, namn, siffror, djupet, varelserna, fällorna,
  vandraren och föremålen) ligger i `data/` och ska kunna ändras utan att
  röra koden. Ingenting i spelet får bygga på att något i `data/` är
  hemligt, eftersom repot är publikt. Variationen kommer från fröet.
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
- **Spelfönstret och knapparna** (användaren 2026-12-03,
  [docs/granssnittet.md](docs/granssnittet.md)): kameran är nära
  vandraren, och kartan fyller hela webbläsaren. Det andra ligger ovanpå
  utan att dölja den: toppen uppe till vänster, minikartan uppe till
  höger och en rad med ritade knappar nere till höger, som fäller ut
  fönstren ett i taget. Det ersätter kolumnen från 2026-12-02
  ([docs/kolumnen.md](docs/kolumnen.md)).
- **En vandrare utan klass** (användaren 2026-12-03,
  [docs/en-vandrare.md](docs/en-vandrare.md)): ersätter de tre klasserna
  från 2026-11-29. Vandraren står emot som Legoknekten och smyger och
  hugger i ryggen som Tjuven, och Magikerns slag på avstånd är ett
  föremål, trollstaven. Det som skiljer vandringarna åt är det man
  hittar. Mekaniken för klasser står kvar i koden, men inga fler läggs
  till om inte användaren ber om det.

## Grunden

Det som inte handlar om själva spelet ligger i egna mappar, så att nätet,
platserna och skalet hålls isär från spelet:

- `grund/` i Go,
- `klient/src/grund/` i TypeScript.

Grunden får inte importera något från spelet. `verktyg/kontroll.sh`
stoppar en sådan import. Behöver grunden veta något om spelet går det
genom ett gränssnitt som spelet fyller i (`Spel`, och de valfria
`Bildbar` och `KlientTillstand`). Grunden kan flera platser, nätet och
AI-spelare; spelet använder en plats och ingen AI.

## Ord

Så här skiljer vi på sakerna när användaren ger instruktioner.

- **spelaren**: personen som spelar. Spelet körs i hens flik.
- **skalet**: fliken när spelet kommer som en sida. Det kör spelet i en
  Web Worker med WebAssembly och visar spelarsidan i en ram
  (`klient/src/skal.ts`, `utanRum`: inget rum för någon annan). Den
  lokala servern (`go run . -addr`) gör samma sak för att utveckla.
- **spelarsidan**: sidan spelaren ser (`klient/index.html`,
  `klient/src/spelarsida.ts`). Värdsidan är borta.
- **stämningen** (`stamningen.go`, `klient/src/stamning.ts`,
  `data/stamningen.json`, `docs/stamningen.md`): det som antyder
  **djupets hemlighet**, att något stort lever längre ner, utan att säga
  vad. Raderna från djupet kommer i **nedstigningen**, när kameran sjunker
  ner till trappan genom mörkret och facklan tänds sist. **Introt** är
  några rader i mörkret första gången spelarsidan öppnas, och **Berätta
  igen** i lobbyn visar det på nytt.
- **lobbyn**: det som syns innan en vandring börjar: **Gå ner**
  och **de bästa vandringarna** (`klient/src/basta.ts`), de fem bästa
  som är sparade i webbläsaren, de som kom upp först. Bakom står **trappans topp**
  (`klient/src/lobbyscen.ts`, `data/lobbyn.json`, `docs/introscenen.md`):
  vandraren i 3D, i kappa och luva med en sköld på ryggen och en fackla,
  överst i en trappa som går ner genom **lagren**, nivåernas teman.
  **Glimtarna** (`klient/src/lobbyglimtar.ts`) är det som händer i mörkret
  där nere, varelser, fällor och dånet. **Försmaken** (`forsmak.go`) är
  vad spelet säger om vandringen som väntar, ur nästa frö: lagrens teman
  och vilka varelser och fällor glimtarna får visa.
- **platsen** och **platsnyckeln**: kvällens enda plats, och nyckeln som
  ger den tillbaka efter en omladdning. En andra flik får ingen plats.
- **vandraren**: den man spelar i djupet.
- **pausen**: när spelarsidan är borta står takten still.
- **kvällen**: allt som händer så länge skalet är öppet, en eller flera
  vandringar.
- **vandringen**: från Gå ner tills vandraren har gått upp, har dött eller
  det gryr. Grundens "omgången".
- **takten** (`grund/takt.go`): spelet avgör världen tio gånger i
  sekunden. En **takt** är ett sådant avgörande, och allt i spelet räknas
  i takter. Det man vill göra är ett **önskemål** som tas emot mellan
  takterna, i den ordning de kom (`data/takt.json`): gå åt ett håll
  (`g:n`), gå till en ruta (`m:x,y`), stanna (`sta`), gå upp (`upp`),
  gå ner (`ner`) och välja i ett samtal (`t:val`). Ett **steg** tar tre takter, och figuren **glider**
  mellan rutorna.
- **djupet** (`djupet.go`): världen, i **chunks** på 32 × 32 **rutor**,
  byggd från fröet och chunkens läge (`grund.Delslump`). Varje kant mellan
  två chunks har **portar** som båda är överens om. En chunk är **salar**
  (rum och korridorer) eller **grottor**. Några portar är **stängda**:
  **rasade**, **låsta** (ett galler som dyrkarna öppnar) eller **gömda**,
  men bara där kanten har en öppen till. Vandraren börjar vid
  **ingången**, en trappa mitt i **ingångsrummet**. Generatorn lägger
  fortfarande två ingångar, så att samma frö ger samma djup; den andra är
  en väg upp till. Varje nivå har en **ram**, och utanför den är
  **berget** (se ramen nedan).
- **nivåerna** (`nivaer.go`, `data/djupet.json`, `docs/ensam.md`): djupet
  går nedåt. Varje nivå är ett eget **band** av chunks i samma djup,
  `band` chunkrader söder om nivån ovanför. En **trappa ner** (`>`, ett
  mörkt hål med en kall ring) står mitt i ett ingångsrum, en i varje
  **kvarter** av chunks (minst två per nivå), och nära en känner man **draget** från den
  (`docs/trapporna.md`); **N** tar en ner till **trappan upp** rakt
  under, och **U** där tar en tillbaka. Längre ner räknas djupet som längre bort
  (`avstand` chunks per nivå), så att varelserna, skatterna och temana
  blir farligare och rikare. Repet och rötterna finns bara överst. Nivån
  står i toppen, och den **djupaste** står i krönikan. Varje nivå har sina
  teman (`nivaer.teman`) och färre väggfacklor längre ner
  (`nivaer.facklor`). Vid en **klyfta** tar N en ner: utan kroken
  **hoppar** man en eller två nivåer, med kroken **klättrar** man ner och
  **repet** blir en väg upp (`docs/botten.md`). På nivå 1 har varje
  ingång också en **trappa vid ingången** i en granne till
  ingångschunken (`trappa_vid_ingangen`), och **draget kommer igen**
  när man har gått två chunks utan att komma närmare (`drag_igen`,
  `docs/provspelet-6.md`).
- **ramen** och **berget** (`ram` i `nivaer.go`, `nivaer.storlek`,
  `docs/storleken.md`, användaren 2026-12-04): varje nivå har en
  storlek i chunks, en rektangel med **hörnen** bortlottade, och utanför
  den är berget, utan portar ut. Nivåerna ligger mitt under varandra och
  blir smalare nedåt, som en **tratt** mot hjärtat. En trappa ner, en
  nedfart och en klyfta leder bara till en chunk innanför nivån under.
  Varje nivå har minst två trappor ner (`minst_ner`), ett landmärke och
  en handelsresande. Pergamentet skrafferar berget längs kanten där man
  har varit och säger hur mycket av nivån man har **sett**
  (`andelSedd`), och krönikan hur mycket av den djupaste. Utan
  `storlek` är nivåerna utan slut, som proven av generatorn använder
  (`utanRam`).
- **gruvbanan** (`banan.go`, `gruvbanan` i `data/djupet.json`,
  `docs/vagnen.md`): en genväg ner i gruvan på nivå 1–4. **Rälsen** leder
  till en **nedfart**, ett sluttande hål i muren med en **vagn**, och N
  där tar en två eller tre nivåer ner till **ändstationen** rakt under,
  med ett dån som varelserna hör. Vid båda ändarna står en **vinsch**: F
  **vevar** upp vagnen på en halv minut, med vandraren i från
  ändstationen, så att den är en väg upp. Var vagnarna står och hur långt
  de är vevade kommer med i bilden. På nivå 1–3 har varje kvarter en
  nedfart (`kvarter_nivaer`), i gruvan om kvarteret har den, och nära en
  som man inte har sett hör man **skramlet**, järn mot järn, med en rad
  om varifrån (`docs/provspelet-6.md`).
- **botten** och **hjärtat** (`arBotten` i `nivaer.go`,
  `data/platser.json`, `docs/botten.md`): mitt i den nedersta nivån ligger
  landmärket hjärtat, det enda, med en kista med **hjärtstenen**. Öppnar man
  den **vaknar djupet** (`djupetVaknar` i `natten.go`): dånet kommer
  genast, men inget ljusschakt. Det som sover ligger en bit från kistan
  och **reser sig** några sekunder innan det jagar; man ser vad guldet är
  värt uppe i toppen, och med spaden kan man **rasa** trappan bakom sig
  (`docs/hjartstenen.md`).
- **temana** (`teman.go`, `data/djupet.json`, `docs/miljoerna.md`):
  djupets karaktär i ett område, **de gamla salarna**, **kryptorna**,
  **gruvan**, **de våta grottorna**, **svampdjupet** eller **det
  levande**, med varianterna **magen** (där facklan **fräter** i
  vattnet), **strupen** och **ådrorna**, **iglen** som suger ur facklan
  och landmärket **den slagna ådern** (`docs/punkterna.md`). Djupet delas i
  **trakter**; varje trakt lottar ett tema efter avståndet, och en chunk
  får det från den närmaste. Ingången har alltid salarna. Temat avgör
  sorten, rummens **former**, **dekoren** (`klient/src/dekor.ts`),
  varelserna och hur det ser ut (`data/kartan.json`). Loggen säger när man
  kommer in i ett nytt.
- **vattnet** och **klyftorna** (`terrang.go`, `docs/miljoerna-b.md`):
  **grunt vatten** (`~`) där ett steg tar dubbelt så lång tid, **djupt
  vatten** (`w`) och **klyftor** (`_`) som man ser över men inte kommer
  över, med **broar**.
- **skenet** (`sikt.go`, `docs/miljoerna-b.md`): det som lyser utan
  facklor, **lysande svampar** och **kristaller**. Den som står där utan
  fackla går inte i mörker.
- **rumsrollen** och **varianten** (`rummen.go`, `teman.go`,
  `data/rummen.json`, `docs/rummen.md`): vad ett rum i salarna är, som
  **matsalen** eller **gravkammaren**, med sin **inredning**, och hur en
  chunk i grottorna är, som **sjögrottan**.
- **händelserna** (`handelser.go`, `data/handelser.json`,
  `docs/rummen.md`): något djupet gör en gång när vandraren ser en
  **händelsepunkt** nära: en rad och ett ljud, **sporerna** som gör att
  facklan lyser kortare, eller en gömd port som öppnas.
- **platserna** eller **landmärkena** (`platser.go`, `data/platser.json`,
  `docs/miljoerna-c.md`): färdigritade platser med namn, som **den
  sjunkna brunnen**. Loggen säger när man kommer till en, och pergamentet
  skriver namnet.
- **vägarna upp** eller **uppgångarna** (`uppgangar.go`,
  `docs/natten.md`): rutor där man kan gå upp: **den gamla trappan**,
  **repet**, **rötterna**, **ingångarna**, **trappan upp** på en nivå
  längre ner och **ljusschaktet**. Man måste ha sett en för att **pilen
  hem** ska peka dit.
- **natten** (`natten.go`, `data/natten.json`, `docs/natten.md`):
  vandringens längd, räknad i takter så att den står still i pausen.
  Natten är klockan, och facklan resursen. **Bågen** runt minikartan
  visar vad som är kvar. En stund före slutet **dånar** djupet, och
  **ljusschaktet**, den sista vägen upp, öppnas några chunks från
  vandraren. **Gryningen** är när natten är slut: den som är nere **blir
  kvar**, och det hen bär räknas inte.
- **kartan** (`klient/src/karta3d.ts`, `data/kartan.json`): djupet snett
  ovanifrån i three.js i spelfönstret, med **murar**, **berget**,
  **facklorna** och **figurerna** (`klient/src/modeller.ts`). **Kameran**
  följer vandraren med **nivåerna** Nära, Mellan och Långt, och hoppar
  direkt vid en trappa till en annan nivå. ”Kartan” är bara den här; de
  andra heter **minikartan**, **pergamentet** och **krönikans karta**.
- **sikten** (`sikt.go`, `klient/src/minne.ts`, `data/sikten.json`): man
  **ser** det man har fri sikt till inom den egna facklans radie eller i
  en väggfacklas ljus. Det man har sett är **minnet**; resten är **det
  okända**, svart.
- **facklan**: brinner i sex minuter och **slocknar** sakta. Man **tar** en
  **väggfackla** (F), **hittar** släckta facklor på golvet och bär dem i
  **packningen** (högst tre), **tänder** en ny (T), **sätter upp** en på
  en tom mur (F) och **lägger** en på golvet (L).
- **den platta kartan** (`klient/src/platt.ts`): djupet platt ovanifrån,
  bara när WebGL saknas. `go run . -karta` ritar djupet som en bild,
  `-simulera` mäter det och nivåerna, och `-strid` mäter vandraren, med
  och utan trollstaven, mot varelserna (`stridsimulering.go`).
  **Provspelaren** (`provspel.go`, `-provspel`) spelar nätter utan
  webbläsare och mäter hur farlig varje nivå är, och `-niva` låter
  vandringen börja längre ner (`docs/djupet-och-tyngden.md`). `-ge`
  ger vandraren föremål vid start, för att prova dem; som med `-niva`
  sparas vandringen inte bland de bästa (`docs/punkterna.md`), och
  `-hjartat` låter provspelaren gå direkt till kistan i hjärtat och mäta
  vägen hem (`docs/botten.md`, Vägen hem), och med `-vander` vänder den
  tidigare och låter kistan vara (`docs/hjartstenen.md`).
- **vandraren** som klass (`data/klasser.json`, `docs/en-vandrare.md`):
  den enda klassen, som ingen väljer. Hen **smyger**, så att varelserna
  ser henom på närmare håll, och gör ett **hugg i ryggen** mot en varelse
  som inte jagar henom. **Trollstaven** i höger hand slår på avstånd.
- **varelserna** (`varelser.go`, `data/varelser.json`): läggs ut per
  chunk, fler och farligare längre bort och längre ner, **vaknar** när
  vandraren kommer inom två chunks, **jagar** den de ser och ger upp
  `koppel` rutor hemifrån. Aldrig i ett ingångsrum. En varelse som inte
  jagar **hör** vandrarens steg inom `hor` rutor gånger ljudet, genom
  väggarna, och går dit.
- **striden** (`strid.go`, `data/strid.json`): man **anfaller** genom att
  gå mot en varelse, med ett klick på den eller G (`a:ID`); med
  trollstaven på avstånd. På väg till en annan ruta går man runt en
  varelse som inte jagar, i stället för att slå den. **Liven** är hjärtan; **vilan** ger tillbaka ett i taget, fortare i
  ett ingångsrum, och
  **mörkret** ger varelserna övertag. Den som **dör** lämnar en **hög**
  med guldet och facklorna.
- **kistorna** och **guldet** (`skatter.go`, `data/skatter.json`): F
  öppnar en kista man står vid, och bara guldet man bär upp räknas. En
  kista lottar sitt **innehåll** (`innehall`): guld, ett föremål, tom,
  facklor, en nål i locket eller rik (`docs/provspelet-6.md`).
- **ryggsäcken** och **föremålen** (`foremal.go`, `data/foremal.json`,
  `klient/src/ryggsacken.ts`): det man hittar i kistorna, hos varelserna
  och i högarna. **Kistans fönster** visar det som ligger i en öppen kista
  eller en hög bredvid; man **tar** det (`k:id`, `k:alla`). I öppnar
  ryggsäcken, en säck utan text. Föremålen ligger fritt på botten
  (`p:id,x,y`) och dras ut för att **släppas** (`s:id`); facklorna ligger
  där som små facklor och guldet som **högar** av mynt. **Tyngden** står
  när man håller musen över säcken, och över gränsen går man långsammare.
  Det man har på sig väger hälften.
- **dockan** (`dockan.go`, `klient/src/dockan.ts`): figuren med
  platserna som **ramar** runt sig, och det man **har på sig**
  (`pa:id`, `av:id`), öppnad med P. Det lägger sina **värden** till
  vandrarens. **Facklan sitter i vänster
  hand**: en sköld eller ett vapen för båda händerna **släcker** den.
  Värdena under `buren` gäller var man än bär föremålet, också i
  säcken, som hjärtstenens sken (`docs/hjartstenen.md`).
- **dryckerna** och föremålens egna regler (`drycker.go`, `verkan.go`,
  `docs/fler-foremal.md`): en **dryck** dricks med `pa:id` och kan
  **verka** en stund. Ett föremål kan **vända** (efter dånet, djupt nere
  eller efter en stund på sig) och vara **förbannat**: det sitter kvar
  tills man är uppe. **Dyrkarna** öppnar ett galler och **kroken** blir en
  bro över en klyfta. **Spaden** gräver igenom ett ras, **kompassen**
  pekar mot trappan ner, och **lockpipan** och **rökpulvret** är drycker
  som inte dricks: de lockar varelserna eller får dem att tappa spåret.
- **djupet lever** (`lever.go`, `docs/djupet-lever.md`): vandraren
  **hör** varelserna, djuren och främlingarna genom väggarna, med en rad
  i journalen om varifrån. Varelserna har **sysslor** medan de inte
  jagar (`sysslor` i `data/varelser.json`): de **sover**, **äter**,
  **vaktar** eller **släcker** väggfacklor. Efter halva natten slocknar
  väggfacklorna och fler varelser vaknar. **Det som sover** (`sovaren`)
  ligger vid kistan i hjärtat och följer efter uppåt när djupet har
  vaknat; journalen säger hur långt efter det är, och minikartan visar
  åt vilket håll man hör det. **Fienderna** (`fiender`, `slagsmal.go`) **slåss** med
  varandra när de ser varandra, och vandraren hör det genom väggarna.
- **bruket** (`bruket.go`, `docs/fler-foremal-2.md`): de andra sätten
  att använda föremålen. Man **kastar** ett föremål med `kast` genom att
  dra det ur säcken till en ruta på kartan (`kk:id,x,y`), **lägger ut**
  ett med `ut` (snubbeltråden, björnsaxen, bjällran, saltet och kritan)
  som fällor för varelserna, **fångar** djur med **håven** så att de
  ligger i säcken en stund, och **blandar** två föremål genom att dra det
  ena på det andra (`b:id,id`, recepten under `blanda`). F gör något med
  föremål som har `pa_djupet`: oljan tänder en släckt väggfackla och
  spegeln skrämmer gallgasten. **Kanariefågeln** tystnar när något vaket
  är nära.
- **djuren** (`djuren.go`, `data/djuren.json`): råttor, fladdermöss,
  kräftor och maskar i flockar efter temat, som flyr från facklan och
  varelserna. Ingen strid.
- **främlingarna** (`framlingar.go`, `data/framlingarna.json`,
  `klient/src/samtalet.ts`): de i djupet som inte är varelser, **den
  handelsresande**, **de kvarblivna**, **kartritaren**, **fången** och
  **den som lyssnar**. De står still och i vägen, och varelserna rör dem
  inte. F bredvid öppnar **samtalet**, med valen som önskemålet `t:val`;
  man betalar med guld, och den handelsresande köper också facklans
  minuter och ett hjärta. Den som lyssnar äter en **mask** och säger åt
  vilket håll hjärtat ligger, med en nål (`docs/punkterna.md`). Varje
  nivå har precis en handelsresande (`handlarChunken`), och kartritarens
  karta visar också var trapporna ner är (`docs/storleken.md`).
- **fällorna** (`fallor.go`, `data/fallor.json`): man **känner till** en
  fälla när den syns inom facklans radie, en **gömd** först bredvid. Den
  **utlöses** en gång.
- **spelfönstret** och **knappraden** (`klient/index.html`, `stil.css`,
  `docs/granssnittet.md`): spelfönstret är kartan i hela webbläsaren med
  toppen, botten, korten, kistan och minikartan, och knappraden nere till
  höger har **ikonerna** (`klient/src/ikoner.ts`), ritade knappar för
  ryggsäcken (I), dockan (P), journalen (J), pergamentet (K) och
  **frågetecknet**, som visar **tangenterna** och vad de gör när musen står
  över det eller man trycker ? (`tangent_*` i `data/spelarsidan.json`).
  **Handlingen** är en knapp under vandrarens namn med det som går att
  göra just nu, som "Öppna kistan (F)"; resten görs med tangenterna.
- **fönstren** (`klient/src/grund/fonster.ts`): dockan, ryggsäcken och
  journalen, som **fälls ut** ovanför knappraden, ett i taget; dockan och
  säcken får stå öppna tillsammans. Esc fäller ihop dem. Man drar dem i
  **huvudet**, ett dubbelklick där ställer tillbaka dem, och var de står
  sparas i webbläsaren.
- **pausmenyn** (`klient/src/pausmenyn.ts`, `docs/ljudet.md`): Esc
  eller **kugghjulet** i knappraden pausar och öppnar den, med Fortsätt,
  reglagen för ljudet, spelets inställningar, tangenterna, Berätta igen
  och **Lämna vandringen** (`lamna`), som räknas som att bli kvar. I
  lobbyn heter den Inställningar. **Inställningarna** sparas i
  webbläsaren (`klient/src/installningar.ts`).
- **ljuden** (`klient/src/ljuden.ts`, `data/ljuden.json`, `ljuden.go`):
  allt ljud görs i kod, efter recept, i fyra **grupper** med var sitt
  reglage: **musiken**, **stämningen**, **ljuden** och
  **gränssnittet**. Det spelet avgör, som ett hugg, säger Go med
  `vandrare.later`; stegen, knastret och hjärtat hör sidan själv
  (`klient/src/vandrarljud.ts`). Alla ljud och all musik går att lyssna
  på i `ljudbilder.html`.
- **bädden** (`klient/src/badden.ts`, `baddar` i `data/ljuden.json`):
  stämningen under ljuden, ett drön och ett brus per tema och för
  hjärtat, mörkare längre ner och när facklan nästan har brunnit ut.
- **musiken** (`klient/src/musiken.ts`, `data/musiken.json`,
  `musiken.go`): **visan** på trappans topp, som också hörs långt bort i
  djupet ibland, den handelsresandes visa, **jakten** när något jagar
  (`jakten_hjartat`, tyngre, när djupet har vaknat) och **fraserna** för
  de stora korten och en ny djupaste nivå.
- **journalen**: allt som har hänt under vandringen, med tiden (J). En
  rad som kom med ett spelkort har kortets minikort framför sig. De **nya
  raderna** står också nere till vänster på kartan, högst tre, och tonar
  bort.
- **minikartan** (`klient/src/minikartan.ts`): det runda fältet uppe
  till höger, med det man har sett runt vandraren, **pilen hem**,
  **bågen** och, när djupet har vaknat, en röd fläck där man hör det som
  sov i hjärtat. M döljer och visar den.
- **pergamentet** (`klient/src/pergamentet.ts`, `pergamentet.go`): allt
  man har utforskat med bläck på papper, öppnat med K eller ett klick på
  minikartan, med **nålarna** man sätter med ett högerklick. Överst står
  hur mycket av nivån man har **sett**, och berget utanför nivåns ram är
  skrafferat där man har varit (`docs/storleken.md`).
- **spåren** (`sparen.go`, `data/sparen.json`): det man lämnar efter sig:
  **uppsatta facklor**, facklor på golvet, tomma fästen, öppna kistor och
  fallna varelser.
- **spelkortet** (`spelkort.go`, `klient/src/spelkort.ts`,
  `data/spelkort.json`): kortet som vänds upp när något ändrar vandraren,
  med **motivet** (`klient/src/kortbilder.ts`), rubriken och siffrorna.
  Kort nära varandra hamnar i **raden**; de **stora korten** (döden, uppe,
  dånet och gryningen) står mitt på kartan. Alla motiv syns på `kortbilder.html`, och all dekor i 3D på
  `dekorbilder.html`.
- **krönikan** (`kronika.go`, `klient/src/kronikan.ts`,
  `data/kronikan.json`): det som står över spelarsidan när vandringen är
  slut: **krönikans karta** med vägen på nivån man var på sist,
  **höjdpunkterna** med minikort, den djupaste nivån, hur mycket av den
  man såg och hur det slutade, och om man väckte djupet eller lät kistan
  i hjärtat vara.
  Den byggs en gång och sparas i bilden. Den som kom upp får **talet**
  (guldet, mer värt längre ner och dubbelt med hjärtstenen), och
  **länken** (`klient/src/delad.ts`) delar vandringen med fröet, så att
  den som öppnar den kan gå ner i samma djup.
- **fröet**: talet som avgör vandringen. Samma frö och samma önskemål ger
  samma vandring. Varelserna, striden och natten drar ur **taktslumpen**
  (`taktslump` i `vandring.go`), en egen per takt och varelse.
- **tillståndet i fliken** eller **bilden**: en ögonblicksbild av
  kvällen som skalet sparar i `sessionStorage`, så att en omladdning inte
  stänger den (`grund/bild.go`). Nytt i spelets tillstånd ska med i
  bilden.
- **språket**: svenska.
- **sidornas texter**: spelarsidans texter i `data/spelarsidan.json`, och
  skalets och kvällens besked i `data/vardsidan.json`. En text med `{n}`
  har en egen text med `_en` efter nyckeln när den blir fel med talet 1.

## Idéer och att göra

- [docs/ideer.md](docs/ideer.md): det som är skjutet till senare. Varje
  idé får en egen plan innan den byggs.
- [docs/todo.md](docs/todo.md): lösa trådar i det som redan finns, det
  viktigaste först.

## Planerat

Planerna före [docs/ensam.md](docs/ensam.md) beskriver spelet för två, och står
kvar som historia.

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
  de två vandrarna och deras facklor. Allt är byggt, och scenen ersattes
  av [docs/introscenen.md](docs/introscenen.md).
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
- [docs/granssnittet.md](docs/granssnittet.md): ett enklare gränssnitt,
  med kartan i hela webbläsaren, knappar som fäller ut fönstren och ett
  frågetecken med tangenterna, i fyra steg. Allt är byggt.
- [docs/vagnen.md](docs/vagnen.md): förslaget om gruvbanan, en vagn i
  gruvan som tar en två eller tre nivåer ner och som vinschen får upp
  igen, i fyra steg. Frågorna lämnades obesvarade, och det byggdes som
  förslaget säger. Allt är byggt.
- [docs/kolumnen.md](docs/kolumnen.md): förslaget om en kolumn till
  höger med minikartan, dockan, ryggsäcken och ritade ikoner, journalen,
  och fönster som kan dras ut, minimeras och expanderas. Steg 1–3 och
  två omgångar av steg 4 (finputsen) byggdes, med säcken som en säck och
  guldets högar. Kolumnen ersattes 2026-12-03 av
  [docs/granssnittet.md](docs/granssnittet.md); säcken, dockan och
  ikonerna står kvar.
- [docs/riktningar.md](docs/riktningar.md): analysen av spelidén och tre
  riktningar framåt. Användaren valde 2026-12-02 B, mötet i centrum, och
  sedan A, djupet nedåt med nivåer.
- [docs/motet.md](docs/motet.md): planen för riktning B, i fem steg:
  texterna, nära varandra, det som kräver två, AI:n som samarbetar och
  krönikan. Steg 0–2 byggdes; steg 3 och 4 ersattes av
  [docs/ensam.md](docs/ensam.md).
- [docs/bara-svenska.md](docs/bara-svenska.md): engelskan och
  mobilversionen tas bort, med en varning för den som ansluter med en
  telefon. Allt är byggt.
- [docs/proven.md](docs/proven.md): hur lång tid proven tar och förslag
  på färre. De långa proven före en push, `verktyg/vilka-prov.sh` och
  inga prov samtidigt är byggda. Med spelet för en är mötesprovet,
  provet av samma frö och robotarna borta.
- [docs/ensam.md](docs/ensam.md): ett spel för en, med nivåer nedåt och
  de bästa vandringarna. Ersätter riktning B och A och planen för mötet.
  Allt är byggt.
- [docs/provspelet-4.md](docs/provspelet-4.md): det fjärde provspelet,
  med spelet för en: trapporna som är svåra att hitta, texter om två,
  lobbyn och dockan på små skärmar. Fynd 1–6 är rättade.
- [docs/trapporna.md](docs/trapporna.md): en trappa ner i varje kvarter,
  det kalla draget och ringen runt hålet. Allt är byggt, och provspelet
  gjordes med vandraren. Med ramen i storleken.md har varje nivå också
  minst två.
- [docs/en-vandrare.md](docs/en-vandrare.md): en vandrare utan klass, med
  Legoknektens styrka, Tjuvens smygande och Magikerns stav som ett
  föremål. Allt är byggt.
- [docs/provspelet-5.md](docs/provspelet-5.md): det femte provspelet, med
  bilden efter en omladdning och djupet nivå för nivå. Fynd 1, 2, 3 och 5
  är rättade, och fynd 4 och 6 byggdes i djupet-och-tyngden.md.
- [docs/botten.md](docs/botten.md): idéerna som var kvar: varelserna som
  hör, fyra föremål, nivåernas teman och det levande, hjärtat längst ner,
  klyftorna som väg ner, talet och länken, och minikorten i journalen.
  Allt är byggt. Hjärtat i varje kvarter blev ett, mitt på botten, i
  storleken.md.
- [docs/djupet-och-tyngden.md](docs/djupet-och-tyngden.md): varelserna och
  vilan längre ner, de bästa vandringarna, tyngden av det man har på sig,
  och `-niva` och provspelaren för att pröva djupt. Allt är byggt, och
  mätningarna med provspelaren står där.
- [docs/introscenen.md](docs/introscenen.md): trappans topp för en
  vandrare, med lagren ner genom temana, glimtarna av varelserna och
  fällorna, och försmaken av vandringen ur fröet. Allt är byggt.
- [docs/levande.md](docs/levande.md) och
  [docs/framlingarna.md](docs/framlingarna.md): förslagen om ett djup som
  lever och om främlingarna, de i djupet som inte är varelser, samlade i
  djupet-lever.md.
- [docs/djupet-lever.md](docs/djupet-lever.md): djupet lever, med
  främlingarna: vandraren som hör djupet, varelsernas sysslor, djuren,
  natten, det som sover i hjärtat, och främlingarna med samtalet, den
  handelsresande, de kvarblivna, kartritaren, fången och den som lyssnar.
  Byggt i ett svep 2026-12-03, med frågorna lösta där; bara varelserna
  som slåss med varandra är kvar (docs/ideer.md).
- [docs/fler-foremal-2.md](docs/fler-foremal-2.md): fler föremål och sätt
  att använda dem: att kasta på en ruta, att lägga ut fällor, att fånga
  djur, att blanda och att använda föremål på djupet. Byggt i ett svep
  2026-12-03, med frågorna lösta där.
- [docs/ljudet.md](docs/ljudet.md): förslaget om ljudet, musiken och
  pausmenyn: vandrarens ljud, stämningen per tema, musiken i kod, en
  paus som man väljer själv och inställningarna, i fem steg. Byggt i ett
  svep 2026-12-03, med frågorna lösta där.
- [docs/provspelet-6.md](docs/provspelet-6.md): användarens provspel:
  trappan ner som är svår att nå, vagnarna som inte syns och kistorna som
  alltid har guld, i tre steg. Allt är byggt 2026-12-04: en trappa ner
  vid ingången, draget som kommer igen, en vagn i varje kvarter med
  skramlet, och kistor som lottar vad de har.
- [docs/punkterna.md](docs/punkterna.md): förslag på alla punkter i
  ideer.md och todo.md, fem idéer och tio lösa trådar, i sju steg. Allt
  är byggt 2026-12-04. Vägen hem från hjärtat mättes sedan med
  `-hjartat`, och repet, håven och spegeln sågs i webbläsaren
  (docs/botten.md, Vägen hem).
- [docs/storleken.md](docs/storleken.md): varje nivå med en storlek,
  berg runt om och en tratt mot det enda hjärtat, med kanten och hur
  mycket man har sett på pergamentet. Användaren valde tratten
  2026-12-04, och allt byggdes i ett svep samma dag.
- [docs/hjartstenen.md](docs/hjartstenen.md): slutet på vandringen,
  med det som sover som vaknar långsamt, jakten upp, valet som syns
  och provspelaren som mäter det, i fyra steg. Byggt i ett svep
  2026-12-04, med frågorna lösta där, och samma dag rättades
  provspelaren som gick vilse hem med `-vander`. Mätningarna av valet
  står där.
- [docs/servern.md](docs/servern.md): förslaget om en server på Hetzner
  som minns andras vandringar: den handelsresandes packning, de
  kvarblivna från andra spelare och dagens djup, med inspelade önskemål
  och uppspelning mot fusk. Struket 2026-12-03, som historia.
- [docs/flera-vandrare.md](docs/flera-vandrare.md): utredningen om att
  servern kopplar ihop vandringar så att man ser andra vandrare: servern
  kör vandringen, en flik är värd, skuggor eller spöken. Bara utredd,
  och struken 2026-12-03, som historia.
