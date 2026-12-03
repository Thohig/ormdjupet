# Förslag: kolumnen

Kolumnen är ersatt 2026-12-03 av kartan i hela webbläsaren och knappar
som fäller ut fönstren ([granssnittet.md](granssnittet.md)). Det här står
kvar som historia.

Användaren bad om ett förslag 2026-12-02: en kolumn till höger, utanför
själva spelfönstret, där alla knappar finns. Allt i den ska vara ritat,
som dockan och ryggsäcken, och kartan ska också stå där. Det som står i
kolumnen ska gå att dra ut över spelfönstret. Ett dubbelklick på
ryggsäcken gör den större, och då kan man dra runt den i hela fönstret.

Samma dag svarade användaren på frågorna i förslaget:

- Kolumnen står **alltid** där på datorn och går inte att dölja. Den
  ersätter Ormtornets helfönster, och CLAUDE.md säger det nu.
- Loggen blir en **journal** som kan flyttas, expanderas och minimeras.
- **Allt** kan dras ut över spelfönstret, och allt kan minimeras och
  expanderas.
- Telefonen får jag bestämma själv.

Användaren godkände förslaget samma dag. Steg 1–3 är byggda. Steg 4,
finputsen, har två omgångar: den första kom ur ett provspel och den andra
ur det användaren bad om när hen provade, båda samma dag (Hur det blev i
steg 4). Mer finputs kommer när användaren har provat igen.

Förslaget längre ner står som det godkändes. Det som har ändrats sedan
står i Hur det blev, nyast först; framför allt är säcken nu en säck utan
text och knappar som minimeras av ett dubbelklick i stället för att bli
större, guldet ligger i högar och journalen börjar uppe till vänster.

## Hur det blev i steg 4, andra omgången

Användaren provade och bad om det här samma dag (2026-12-02):

- **Spelfönstrets nederkant** gick inte att ta tag i när det inte fanns
  någon list, eftersom delaren låg mot webbläsarens kant. Nu ligger den i
  spelfönstrets nederkant med ett grepp mitt på, och listen syns medan
  man drar, också under sin minsta höjd. Släpps den under 30 punkter är
  den borta; annars blir den minst 90.
- **Säcken har en säcks form**: en rynkad kant överst, en hals som snöret
  drar ihop och en buk som är bredast nedtill, som en mask, med sömmen och
  snöret ritade ovanpå.
- **Ingen text på säcken.** Rubriken, tyngden, remmen, guldet, facklorna
  och hjälpraden är borta på datorn; säckens botten fyller hela säcken.
  Tyngden står när man håller musen över säcken, botten glöder rött när
  den är för tung, och journalen säger när packningen blir för tung och
  när den blir lagom igen (`kannaTyngden` i `foremal.go`). På telefonen
  står allt kvar under listan.
- **Inga knappar på säcken.** Ett dubbelklick knyter ihop den till en
  liten stängd säck (ikonen `sack`), som dras dit man vill, och ett
  dubbelklick på den öppnar den igen (`dubbelMinimerar` i
  `grund/fonster.ts`). Säcken blir alltså inte större av ett dubbelklick
  längre. På datorn stängs den med I eller ikonen.
- **Guldet ligger i högar av mynt**, fler mynt ju mer guld. Håller man
  musen över en hög står hur mycket den är. En hög dras med skift för att
  delas, och halva följer med; en hög som släpps på en annan slås ihop med
  den, och en som dras till Ge till ges bort. Högarna finns bara på sidan
  (sessionStorage): kommer det guld till läggs det i den största, och går
  det åt tas det från de sista.

## Hur det blev i steg 4, första omgången

Ett provspel på en laptopskärm (1440 × 900 och 1300 × 780) och en
telefon hittade det här, och användaren bad att allt skulle rättas
(2026-12-02):

- **Säcken syntes inte.** Kartan, dockan, säcken och handlingarna var
  1291 bildpunkter höga, så på 900 låg säcken helt bakom handlingarna,
  som står kvar nederst. Nu delar dockan och säcken på höjden i kolumnen
  och listen: figuren och säckens botten krymper, dockan först, ner till
  ett minsta mått, och ramarna runt figuren krymper med den (`cqh`).
  Guldet och facklorna står på tyngdens rad, ikonerna står så många i
  bredd som får plats, minikartan är lite mindre på en skärm under 960,
  och hjälpraderna under dockan och säcken står där bara på en skärm över
  1000; annars när man håller musen över. Säcken står före dockan, så att
  det är dockan som hamnar under handlingarna när inte ens det räcker.
  Webbläsarprovet kollar nu att säcken syns, inte bara att den är öppen.
- **Facklorna och guldet i säcken gick inte att dra,** och den som
  försökte markerade texten på hela sidan. Nu dras de som föremålen: inne
  i säcken flyttas de (läget sparas i fliken), en fackla som dras ut läggs
  på golvet som med L, och en som dras till dockan tänds som med T. Guldet
  glider tillbaka om det dras ut. Säcken markerar aldrig text.
- **Journalen låg över hjälptexten** nere till vänster. Den börjar nu uppe
  till vänster under facklan och hjärtana. Ett fritt fönster flyttades
  också till hörnet om ytan var dold när läget räknades; nu hålls läget
  inom ytan bara när den syns.
- **Dockan i listen** klipptes av när listen var lägre än dockan; nu
  krymper den.
- **Telefonen**: den tomma säcken har ingen text längre, dockans
  hjälprad säger inte dra och dubbelklicka, och arken går ända ner till
  ikonerna utan en glipa där hjälptexten och minikartan syntes.
- **Hjälptexten** kom tillbaka efter en omladdning mitt i vandringen; nu
  sparas stegen i fliken.
- **Zoomknapparna** är grå när det inte finns någon nivå åt det hållet.

## Hur det blev i steg 3

Den ritade säcken, facklorna och guldet kom redan i steg 1. I steg 3:

- **Dockan** har figuren i mitten och platserna som ramar runt den:
  huvudet överst, manteln, vänster hand och fingret till vänster, halsen,
  höger hand och kroppen till höger, och bältet och fötterna under. En
  tom plats har en svag siluett av det som kan sitta där (`plats_*` i
  `klient/src/ikoner.ts`), och en fylld har föremålets bild med en ljus
  kant. Namnet syns när man håller musen över ramen. Expanderad blir
  dockan och ramarna större.
- **Tyngden** är en läderrem med söm och spänne under tyngdens rad. Den
  hänger slakt när säcken är lätt, blir rak med drag i ändarna nära
  gränsen och röd med glesare söm över den.
- De små facklorna i säcken fick samma ljusa kant som föremålen, så att
  de syns mot lädret.

## Hur det blev i steg 2

- **Fönstren** (`klient/src/grund/fonster.ts`) står i kolumnen, i listen
  eller flyter, och dras i sitt huvud. Ett fönster som släpps över
  kolumnen eller listen fästs där, bland de andra, där det släpptes. −
  minimerar och + visar igen. Ett dubbelklick på huvudet, eller i
  ryggsäcken utanför föremålen, gör fönstret dubbelt så brett, och det
  flyter då; ett nytt ställer tillbaka det dit det stod.
- **Spelfönstrets storlek**: kanten mot kolumnen dras för kolumnens
  bredd (220 punkter till hälften av fönstret), och nederkanten för
  listen (under 90 punkter är den borta, högst hälften). Ett dubbelklick
  på en kant ställer tillbaka den eller ger en list på 200 punkter.
- **Journalen** ersätter loggen på datorn och börjar flytande nere till
  vänster. Kvällen numrerar raderna (`loggN`) och skickar deras sekund i
  vandringen (`loggSek`), så att sidan kan samla hela vandringen och
  spara den i fliken. Nya rader när den är stängd eller minimerad syns
  som en siffra i huvudet och en prick på ikonen.
- **Handlingarna** minimerade visar de fyra ikoner man har använt mest,
  räknade i webbläsaren.
- **Telefonen** (under 900 punkter): dockan, ryggsäcken och journalen är
  ark, ett i taget, och loggens rader överst döljs medan journalen är
  öppen eller ett ark är stort. Ikonen för pergamentet och Ställ
  tillbaka finns inte där; ett tryck på minikartan öppnar pergamentet.
- I, P och J öppnar ett stängt fönster, visar ett minimerat och stänger
  annars.

## Hur det blev i steg 1

Medan steg 1 byggdes ville användaren ha mer, och det kom med:

- **Mörkt:** kolumnen är svart, och dockan och kistans fönster är mörka
  i stället för pergament, också utan kolumn. Journalen blir mörk när den
  byggs i steg 2.
- **Ryggsäcken av mörkbrunt läder**, med en söm, och ytan där föremålen
  ligger är som att titta ner i den öppna säcken. Föremålen ligger direkt
  på läderbotten med sina egna bilder, utan ljusfläcken de har på
  korten, och flyttas som förut. Facklorna i packningen ligger där som små
  facklor och guldet som en hög som växer, men de flyttas inte. En tom
  säck är bara tom, utan text (telefonens lista säger fortfarande att den
  är tom).
- **Säckens ikon** är en hopsnörd lädersäck när ryggsäcken är stängd, och
  en öppen säck sedd uppifrån när den är öppen.

Det som skiljer från planen:

- Dockan och ryggsäcken står öppna i kolumnen när en vandring börjar, och
  I och P stänger och öppnar dem där. Att minimera och dra ut kommer i
  steg 2.
- Gränsen för kolumnen är 900 punkter. Mellan 700 och 900 ligger delarna
  ovanpå kartan som förut, med ikonerna i raden i botten.
- `kortbilder.html` visar ikonerna och det som ligger i säcken.
- En ny rad i `.claude/launch.json`, `foremal`, startar en kväll med två
  människor där plats 0 har ett föremål, en fackla och guld
  (`-provmote mote`), för att se säcken.

## Hur det ser ut

| Spelfönstret, till vänster              | Kolumnen, till höger  |
| --------------------------------------- | --------------------- |
| facklan, hjärtana och guldet uppe       | minikartan            |
| kartan i 3D, som i dag                  | dockan                |
| korten mitt på                          | ryggsäcken            |
| journalen nere till vänster             | ikonerna i ett rutnät |

Kolumnen är ungefär 300 punkter bred och har samma pergamentyta som
ryggsäcken och kistans fönster har i dag. Spelfönstret är resten, och
kartan, kameran och ljuset ritas bara där. Blir kolumnen för hög för
fönstret går den att rulla.

Uppifrån och ner:

1. **Minikartan**, rund som i dag, med bågen för natten och pilen hem.
   Ett tryck öppnar pergamentet över spelfönstret, som i dag.
2. **Dockan**: vandraren i 3D med platserna *ritade runt figuren*, som
   ramar vid huvudet, halsen, händerna och så vidare, i stället för
   knappar med text. Det man har på sig syns som sin bild i ramen. Man
   drar ett föremål från ryggsäcken till en ram eller direkt på figuren.
3. **Ryggsäcken**: en *ritad öppen säck* (en egen SVG, ingen bild från
   något annat spel) där föremålen ligger fritt med sina bilder, som i
   dag. Facklorna och guldet syns också som bilder i säcken, och tyngden
   som en rem som spänns.
4. **Ikonerna**: alla knappar som i dag står i botten blir ritade ikoner
   i ett rutnät, med tangenten i hörnet och namnet när man håller musen
   över dem. Det är Rista (en mejsel), Lägg en fackla, Ta eller sätt upp
   en fackla, Tänd en ny, Gå upp (en trappa, som bara lyser när man står
   vid en väg upp), Pergamentet, Journalen, hjälpen, kamerans nivåer och
   **Ställ tillbaka**, som sätter alla delar på sina platser igen. En
   ikon som inte går att använda just nu står kvar men är grå. Ingen ikon
   flyttar sig, och då försvinner också problemet med knappar som byter
   plats när man går (provspelet-2.md).

Facklans mätare, hjärtana och guldet står kvar uppe till vänster i
spelfönstret. Korten står mitt i spelfönstret. Kistans fönster öppnas
bredvid ryggsäcken, var den än står.

## Journalen

Loggen blir **journalen**: en bok i pergament med det som har hänt under
vandringen, nyast nederst. Den börjar nere till vänster i spelfönstret,
där loggen står i dag.

- **Vanlig:** de senaste fem raderna, som loggen i dag.
- **Expanderad:** hela vandringens journal, med tiden (”12 min”) före
  varje rad, och den går att rulla bakåt. Nya rader rullar bara fram den
  när man redan står längst ner.
- **Minimerad:** bara bokens rygg med namnet. Kommer en ny rad lyser
  ryggen en stund och visar hur många nya rader det är.

Raderna finns redan i spelets läge (`logg`), så inget ändras i spelet.
Åskådaren i provläget läser den följda vandrarens journal, som i dag.

## Fönstren: dra, minimera och expandera

Minikartan, dockan, ryggsäcken, ikonerna och journalen är alla **fönster**
som fungerar på samma sätt:

- **Handtaget** är fönstrets överkant med namnet. Drar man i det lossnar
  fönstret ur kolumnen (eller från sin plats i spelfönstret) och flyter
  där man släpper det, var som helst i webbläsarfönstret. Släpper man det
  över kolumnen fäster det där igen, på sin plats i ordningen.
- **Minimera** (en knapp i handtaget): fönstret blir bara handtaget.
  Minikartan blir en liten rund knapp, och ikonerna blir en rad med de
  fyra man har använt mest.
- **Expandera**: ett dubbelklick på handtaget, eller på ryggsäcken var som
  helst utom på ett föremål, gör fönstret ungefär dubbelt så stort; ett
  nytt dubbelklick ställer tillbaka det. Ett expanderat fönster ur
  kolumnen lossnar och flyter, eftersom det inte får plats där.
- Ett fönster stannar alltid inne i webbläsarfönstret, också när fönstret
  blir mindre, så att det inte kan hamna utom räckhåll. **Ställ
  tillbaka** sätter alla på sina platser i sin vanliga storlek.
- Fönstret man senast rörde ligger överst.
- Var varje fönster står, hur stort det är och om det är minimerat
  sparas i webbläsaren, som kamerans nivå, så att det står kvar efter en
  omladdning och nästa vandring.
- Föremålens plats i säcken (`p:id,x,y`) räknas som i dag, i säckens
  egna mått, så att en större säck bara ritar allt större. Spelet och
  önskemålen ändras inte; det här är bara sidan.

Fönstren byggs av en modul som inte vet något om spelet
(`klient/src/grund/fonster.ts`): dra, fästa i en kolumn, minimera,
expandera, hålla inne i fönstret och spara. Spelet säger bara vilka
fönster som finns och vad som står i dem.

## Telefonen

En kolumn på 300 punkter får inte plats på en telefon, och att dra
fönster med precision går inte med ett finger på en liten skärm. Under
900 punkters bredd blir det därför så här:

- **Kartan fyller skärmen**, som i dag, med facklan, hjärtana och guldet
  uppe till vänster och minikartan i hörnet nere till höger.
- **Ikonerna står i en fast rad i botten**, samma ritade ikoner som på
  datorn, och de som inte går att använda just nu är grå. Den raden går
  inte att flytta. Ryggsäcken, dockan och journalen är ikoner i raden.
- **Ryggsäcken, dockan och journalen öppnas som ark** som glider upp från
  botten och täcker den nedre halvan av skärmen, ett i taget, så att man
  ser sin vandrare ovanför. Att dra arket uppåt **expanderar** det till
  hela skärmen, och att dra det neråt eller trycka på ikonen igen
  **minimerar** det, alltså stänger det.
- **Journalen** visar också de senaste två raderna under toppen medan man
  går, som loggen gör i dag, så att man inte missar något.
- Ryggsäcken blir listan den är på telefonen i dag, med de ritade
  bilderna.

Ett fönster som var utdraget på datorn står på sin vanliga plats om samma
webbläsare blir smal, och kommer tillbaka där det var när den blir bred
igen.

## Hur det byggs

I fyra steg, med en commit efter varje så att användaren kan prova:

1. **Kolumnen och ikonerna.** Spelfönstret blir smalare, kolumnen kommer
   med minikartan, dockan, ryggsäcken och ikonerna på fasta platser,
   ikonerna ritas (`klient/src/ikoner.ts`, i samma stil som
   `kortbilder.ts`), och telefonen får raden i botten.
2. **Fönstren och journalen.** `grund/fonster.ts` med att dra, fästa,
   minimera, expandera och spara; journalen; och arken på telefonen.
   Användaren bad under steg 1 (2026-12-02) om att också **spelfönstret**
   ska gå att ändra i storlek, både på bredden och på höjden inom rimliga
   gränser, så att var och en kan ordna sin egen layout: hur stort
   spelfönstret är och var minikartan och ryggsäcken ligger. Det blir
   två handtag, ett i spelfönstrets högra kant (kolumnen blir bredare
   eller smalare) och ett i dess nederkant, där det som blir över under
   spelfönstret blir en **list** som fönster kan fästas i, som i kolumnen.
   Spelfönstret är minst ungefär hälften av fönstret åt båda hållen, och
   kolumnen minst 220 punkter. Storleken sparas som resten.
3. **Dockan och ryggsäcken ritade.** Platserna som ramar runt figuren,
   den ritade säcken, facklorna och guldet som bilder och tyngden som en
   rem.
4. **Finputs efter att användaren har provat**, som vilka ikoner ett
   minimerat rutnät visar och storlekarna.

Det som behöver ändras eller provas:

- Kartan i 3D, pergamentet och den platta kartan ritas i spelfönstret och
  inte i hela fönstret; `skarmpunkt` och tryck på kartan räknas därifrån.
- Tangenterna (I, P, K, M och de andra) fungerar som i dag och öppnar
  eller minimerar sitt fönster.
- Webbläsarprovet ser att kolumnen och spelfönstret inte ligger på
  varandra, drar ut ryggsäcken, dubbelklickar på den, minimerar och
  expanderar journalen, laddar om och ser att allt står kvar, och tar
  bilder. Det körs på båda språken, och telefonen öppnar arken.
- Safari: ikonerna och fönstren byggs en gång och byts aldrig ut, och
  journalens rader läggs till i stället för att byggas om, så att inga
  klick släpps (CLAUDE.md).
- Nya texter, som Journalen, Minimera, Expandera och Ställ tillbaka, ska
  in i både `data/` och `data/en/`.
- `kortbilder.html` får visa ikonerna, så att de syns på ett ställe.
- Kontrollen ser att `grund/fonster.ts` inte importerar något från spelet.
