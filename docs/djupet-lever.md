# Djupet lever, med främlingarna

Användaren bad 2026-12-03 om förslag på hur spelet kan göras mer levande
([levande.md](levande.md)) och om npc:er i djupet
([framlingarna.md](framlingarna.md)), och svarade sedan på två frågor
och bad om ett samlat förslag. Det här är det; de två står kvar som
underlag.

Användaren bad samma dag att allt skulle byggas i ett svep och att
frågorna skulle lösas utan att fråga. Svaren och hur det byggdes står
längst ner. Allt är byggt utom steg 8, varelserna som slåss med
varandra.

## Avgjort

Användaren svarade 2026-12-03:

1. **Främlingarna går ihop med beslutet att ta bort AI:n**
   ([ensam.md](ensam.md), Avgjort 2). De står still och gör inget på egen
   hand.
2. **Man kan betala med guld.** Det man betalar räknas inte i talet.
3. **Den handelsresande** (användarens idé): märklig, köper och säljer
   föremål, **står still**, dyker upp på en **slumpad plats**, är
   **sällsynt** och **besväras aldrig av varelser eller fällor**.

## Hur det är i dag

- **Allt som rör sig vill döda vandraren.** Det finns varelser och inget
  annat; ingen säger något och inget går att byta med.
- **Varelserna** vaknar inom två chunks (`nara` i `varelser.go`), jagar
  den de ser, går dit de hör ett steg (`hor`) eller vandrar runt där de
  vaknade. Utanför sikten märks de inte.
- **Hörseln går bara åt ett håll.** Varelserna hör vandraren, men
  vandraren hör inte dem. Ljuden i `klient/src/ljuden.ts` gjordes för den
  andra spelaren; nu hörs bara händelserna (`ljudvy` i `handelser.go`),
  vinden och dropparna.
- **Natten** säger tre rader (`natten` i `data/stamningen.json`), men
  inget i djupet ändras förrän dånet.
- **Den som blir kvar** vid gryningen nämns bara i krönikan.
- **Hjärtat har inget som sover där** och **hörseln märks inte** i
  provspelaren (punkt 4 och 6 i [todo.md](todo.md)).

Två saker gör djupet levande: att det händer saker där vandraren inte
ser, och att det finns någon där nere som inte vill döda henom.

## Det som gäller allt

- Allt sker nära vandraren, inom de två chunks där varelserna redan är
  vakna. Inget nytt räknas i hela djupet.
- Allt kommer från fröet och taktslumpen: samma frö och samma önskemål
  ger samma vandring.
- Allt nytt i tillståndet kommer med i bilden.
- Allt innehåll står i `data/`: läten, sysslor, djuren, främlingarna,
  priserna och raderna.
- **Stämningen:** djupet antyder. Ljuden säger inte vad det är, och
  främlingarna säger aldrig vad som lever längst ner.

## A. Djupet lever

### A1. Vandraren hör djupet

- En vaken varelse som rör sig, äter eller slåss **hörs** inom `hors`
  rutor genom väggarna, från rätt håll och svagare ju längre bort, med
  samma `ljudvy` som händelserna.
- Varje varelse får ett **läte** (`late` i `data/varelser.json`):
  blekkryparen krafsar, ormynglet väser, fjällvakten går tungt,
  gallgasten viskar och benväktaren skramlar. Ljuden görs i kod i
  `ljuden.ts`.
- Första gången på en stund kommer en **rad** utan namn: ”Något krafsar
  bakom muren, till vänster.”
- **Den som står still hör längre** (`hors_stilla`): man stannar och
  lyssnar innan man går runt hörnet.
- Främlingarna hörs också: den handelsresandes klirr, en kvarbliven som
  hostar.

### A2. Varelserna har något för sig

Medan de inte jagar har varelserna en **syssla** (`sysslor` med vikter
per varelse):

- **Sover:** stilla, hör hälften så långt och ser inget förrän den väcks.
- **Äter:** gnager vid en fallen varelse eller en hög, hörs längre och
  ser sämre. Efter ligger **gnagda ben** där (ett nytt spår).
- **Vaktar:** står vid en kista och vänder sig mot varje ljud.
- **Släcker:** gallgasten och kryparna dras till ljus, och en uppsatt
  fackla eller väggfackla nära dem kan slockna.
- **Vandrar:** som i dag.

Sysslan syns på figuren och i spelkortet (”Något blekt ligger hopkrupet
och andas.”). Vandraren får välja: smyga förbi, hugga den som sover
eller vänta tills den som äter är klar.

### A3. Djuren

Små djur som inte är farliga, i `data/djuren.json`: **råttor** i
salarna, kryptorna och gruvan, **fladdermöss** i grottorna och
svampdjupet, **blinda kräftor** i grunt vatten och **maskar** i det
levande. De **flyr från facklan och från varelserna**, så att en flock
fladdermöss som kommer emot en är en varning. Ingen strid och inga
spelkort.

### A4. Natten ändrar djupet

- **Väggfacklorna slocknar** en efter en efter halva natten
  (`facklor_slocknar` i `data/natten.json`).
- **Fler varelser vaknar** i chunks som vaknar sent.
- **Det levande andas oftare:** `andas` och `pulsen` kan ske igen, och
  efter dånet också på nivå 6 och 7.

### A5. Det som sover i hjärtat

Punkt 4 i [todo.md](todo.md): något stort ligger vid hjärtats kista och
andas, hörbart på hela nivån. När djupet vaknar **vaknar det** också och
**följer efter** uppåt genom trapporna, en nivå efter vandraren. Det är
en varelse, inte en främling. Det får en egen modell och ett eget stort
spelkort.

## B. Främlingarna

**Främlingarna** är de i djupet som inte är varelser. De anfaller inte,
varelserna rör dem inte, och de står på sin plats. Generatorn lägger ut
dem från fröet, som landmärkena.

### B1. Samtalet

- **F** bredvid en främling öppnar **samtalet**, ett fönster som kistans:
  namnet, en rad och **ett till tre val** som knappar, som ”Ge henom en
  fackla”, ”Köp en läkedryck (40 guld)” och ”Gå”. Handlingen under namnet
  säger ”Tala med den kvarblivna (F)”.
- Ett val är ett önskemål, `t:id,val`. Val man inte har råd med står kvar
  men är gråa, så att listan inte byggs om i onödan (Safari).
- **Första mötet** vänder upp ett spelkort och skriver raden i journalen.
  Ett byte som spelar roll blir en höjdpunkt i krönikan.

### B2. Den handelsresande

- **Står still** med en packning högre än han själv, på en **slumpad
  plats**: vilken golvruta som helst utanför ingångsrummen, i vilket tema
  som helst.
- **Sällsynt:** en liten `chans` per chunk, så att många vandringar inte
  möter honom alls (fråga 4).
- **Inget besvärar honom:** varelserna går förbi honom, och en fälla han
  står på utlöses inte. Varför står ingenstans.
- **Samma handelsresande** varje gång, och han minns vad man köpte och
  sålde (fråga 5). Ingen förklarar hur han kom dit.
- **Ingen fackla:** syns först när man är nära, men hörs på håll (A1).
- **Säljer** för guld: läkedryck och facklor, men också ovanliga föremål,
  ibland ett som har vänt eller är förbannat, utan att säga det.
- **Köper** föremål ur säcken, för en del av vad de är värda. Det man
  säljer kan dyka upp i hans packning igen.
- **Det märkliga:** han köper kanske också sådant som inte är föremål
  (fråga 6): minuter av facklan, ett hjärta, minnet av en nivå eller en
  bit av natten. Han betalar bra för det.
- Guldet man betalar räknas inte i talet. Priserna stiger längre ner.

### B3. De kvarblivna

De som blev kvar när det grydde, för länge sedan. De sitter vid en släckt
eld i ett ingångsrum, från nivå 2 och nedåt.

- **Ge en fackla:** hen tänder den och säger var närmaste trappa ner
  eller väg upp ligger. Den syns på pergamentet, som om man hade sett den.
- **Fråga om djupet:** en rad som antyder hemligheten, djupare ju längre
  ner. Längre ner är de äldre och säger mindre.

### B4. Kartritaren

En eremit i salarna eller kryptorna, ungefär på var tredje nivå. **Ritar
in** ett landmärke eller ett kvarter på pergamentet för guld eller ett
föremål, mer om man ger henom kompassen. På nivå 7 och 8 kan hen visa åt
vilket håll hjärtat ligger, men inte vägen dit.

### B5. Fången

Någon bakom ett galler i kryptorna. Med **dyrkarna** kommer hen loss,
ger ett ovanligt föremål och **går upp själv**, in i mörkret (fråga 7).
Kommer man tillbaka efter dånet är gallret tomt.

### B6. Den som lyssnar

En enda på nivå 6–8, med örat mot väggen. Säger nästan ingenting. **Byter**
ett förbannat eller vänt föremål mot hjärtstenen eller något som har
varit nere länge. Hen hör **det som sover** (A5) och säger till när det
har vaknat.

## Datan

- `data/varelser.json`: `hors`, `hors_stilla`, `late`, raderna,
  `sysslor` och det som sover.
- `data/djuren.json` (ny): djuren.
- `data/framlingarna.json` (ny): främlingarna, var de läggs ut och hur
  ofta, raderna, valen och priserna.
- `data/natten.json`: `facklor_slocknar` och varelserna som vaknar sent.
- `data/handelser.json`: att `andas` och `pulsen` kan ske igen.
- `data/spelarsidan.json`, `data/spelkort.json` och `data/kronikan.json`:
  samtalet, raderna, korten och höjdpunkterna.
- Nya ljud i `ljuden.ts` och figurer i `modeller.ts`, byggda av det som
  finns.

Allt kontrolleras i Go, som de andra filerna.

## Stegen

Varje steg är en egen commit, och användaren provar mellan dem. Ordningen
blandar A och B, så att varje steg ger något att prova och bygger på det
förra.

1. **Vandraren hör djupet** (A1). Grunden för ljuden i resten.
2. **Samtalet och den handelsresande** (B1, B2): fönstret, önskemålet,
   `data/framlingarna.json` och generatorn, och att köpa och sälja. Det
   märkliga han köper kommer sist, om användaren vill.
3. **Varelsernas sysslor** (A2).
4. **De kvarblivna och kartritaren** (B3, B4): fler främlingar i samma
   samtal, mest data.
5. **Djuren** (A3).
6. **Natten ändrar djupet** (A4) och **fången** (B5), som har med dånet
   att göra.
7. **Det som sover och den som lyssnar** (A5, B6): botten.
8. **Varelserna slåss med varandra**, om användaren vill (fråga 2).

## Prova

- Tester i Go för varje steg: att ljuden hörs inom `hors` och inte
  längre, att sysslorna, djuren och främlingarna blir likadana med samma
  frö, att ett val kostar och ger det det ska och att ett man inte har
  råd med inte går igenom, att varelserna går förbi den handelsresande och
  att fällorna inte utlöses av honom, att en fackla slocknar och att det
  som sover följer efter. Allt nytt med i bilden, som `TestNattenIBilden`
  gör för natten.
- `-simulera` säger hur många främlingar det blir per nivå och hur ofta
  den handelsresande dyker upp.
- `-provspel` före och efter steg 2, 3, 6 och 7: hur mycket den
  handelsresande gör spelet lättare (provspelaren köper läkedrycker),
  hur sysslorna och natten ändrar hur farligt det är, och hur ofta man
  kommer upp med hjärtstenen (i dag 20 av 30, [botten.md](botten.md)).
- Webbläsarprovet hör ett läte, öppnar ett samtal och gör ett val. Hur
  ljuden låter och hur det känns får användaren pröva.

## Frågor

1. **Ordningen.** Är stegen rätt ordnade, och ska alla med?
2. **Varelserna mot varandra.** Ska de slåss med varandra (steg 8)?
3. **Den som sover.** Ska ett hugg i ryggen mot en sovande varelse göra
   mer skada, eller bara vara lättare att få till?
4. **Hur sällsynt** ska den handelsresande vara: ungefär en gång på var
   tredje vandring, en gång per vandring, eller något annat?
5. **Vad han minns.** Ska han minnas det man köpte och sålde bara under
   vandringen, eller också från förra vandringen (sparat i webbläsaren,
   som de bästa vandringarna)?
6. **Det märkliga.** Ska han köpa sådant som inte är föremål (facklans
   minuter, ett hjärta, minnet av en nivå, en bit av natten), och i så
   fall vilka?
7. **Fången.** Ska hen gå upp själv, eller följa med vandraren upp mot en
   belöning? Att följa med är mer som AI-kamraten.
8. **Djuren.** Ska man kunna döda dem, eller ska de bara fly?
9. **Det som sover.** Ska det följa efter uppåt, eller bara vakta botten?
10. **Utan ljud.** Ska det man hör också synas, som en krusning i kanten
    av minikartan?
11. **Namnet.** Heter de främlingarna?

## Svaren

Användaren lät frågorna vara öppna och bad att de skulle lösas utan att
fråga (2026-12-03). Så här blev de; allt går att ändra i `data/`.

1. **Ordningen.** Stegen 1–7 byggdes i ett svep, i en commit.
2. **Varelserna mot varandra.** Nej, inte nu. Steg 8 står kvar i
   [ideer.md](ideer.md).
3. **Den som sover.** Inget extra: en sovande varelse jagar inte, så
   hugget i ryggen gäller som förut, och slaget väcker den.
4. **Hur sällsynt.** `chans` 0,015 per chunk på nivå 1–8. `-simulera`
   ger 1,2–1,6 handelsresande per 100 chunks på varje nivå, ungefär ett
   möte på varannan vandring.
5. **Vad han minns.** Bara under vandringen. Det man säljer hamnar i hans
   packning och går att köpa tillbaka, och packningen är med i bilden.
   Att dela den mellan vandringar kräver servern ([servern.md](servern.md)).
6. **Det märkliga.** Ja: han köper två minuter av facklan och ett av
   hjärtana, som inte kommer tillbaka förrän man är uppe. Minnet av en
   nivå är inte med, eftersom pergamentet inte glömmer något i dag.
7. **Fången** går upp själv och ger ett föremål. Att följa med skulle
   vara en AI-kamrat, som togs bort.
8. **Djuren** bara flyr. Ingen strid och inga kort.
9. **Det som sover** följer efter uppåt, `foljer_sekunder` efter att
   vandraren har bytt nivå.
10. **Utan ljud.** Det man hör står också i journalen, med varifrån, men
    ingen krusning i kanten. Den kan komma senare.
11. **Namnet.** Främlingarna.

## Hur det byggdes

- **Ljuden** (`lever.go`): `horDjupet` låter vandraren höra varelserna
  som rör sig inom `hors` rutor, längre när hen har stått still, och
  djuren och främlingarna. Raden i journalen säger åt vilket håll
  (`hors_*`), sett från skärmen, och kommer högst var
  `hors_rad_sekunder`. Ljuden är nya fall i `klient/src/ljuden.ts`.
- **Sysslorna** (`varelser.go`, `lever.go`): en varelse lottar en
  syssla när den vaknar, med vikterna i typen. Den som sover ser inget,
  den som äter ser och hör sämre, vakten står kvar och hör bättre, och
  den som släcker går till en väggfackla och släcker den. Kartan lägger
  ner den som sover och låter den som äter nicka.
- **Djuren** (`djuren.go`, `data/djuren.json`): råttor, fladdermöss,
  kräftor och maskar i flockar efter temat, med en egen slump. De flyr
  från facklan och från varelserna som är vakna.
- **Natten** (`natten.go`, `lever.go`): efter `facklor_slocknar` av
  natten slocknar väggfacklorna en efter en, utom i ingångsrummen, och
  efter `sena_fran` vaknar fler varelser när man kommer till en ny chunk.
- **Det som sover** (`sovaren` i `data/varelser.json`): ligger vid
  kistan i hjärtat och hörs långt, vaknar när djupet vaknar, och följer
  efter till en annan nivå.
- **Främlingarna** (`framlingar.go`, `data/framlingarna.json`): högst en
  i en chunk, med en egen slump, aldrig där de stänger en gång. De står
  i vägen som en vägg men varelserna bryr sig inte om dem. F bredvid
  öppnar samtalet (`klient/src/samtalet.ts`), valen är önskemålet `t:val`,
  och Esc eller ett steg bort stänger det. Modellerna står i
  `klient/src/modeller.ts` och motiven i `kortbilder.ts`.
- **Prov:** `lever_test.go` prövar djuren och främlingarna ur fröet, den
  handelsresande, fången, ljuden, den som sover, det som följer, facklorna
  som slocknar och bilden. `-provspel` med fyra nätter från nivå 4 kom
  upp alla fyra. Samtalet med den handelsresande är provat i webbläsaren,
  med en främling som ställdes vid starten för provet; webbläsarprovet
  har inget eget steg för det än.
