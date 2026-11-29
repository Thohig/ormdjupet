# Sikten

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt i Stegen är byggt 2026-11-29.

Steg 5 i [forslag.md](forslag.md), Vandraren och varelserna, är stort och
delas i två. Det här är den första delen, **5a: sikten**: att bara se det
facklan lyser upp, att minnas det man har sett, facklan som brinner ner,
och ett provläge med två AI-vandrare som utforskar djupet, för att se hur
ofta de möts. Den andra delen, 5b, får en egen plan: de fyra klasserna,
varelserna, fällorna, striden, att dö och den dödas packning.

Förslagen om sikten godkändes 2026-11-29: mjuk kant mot mörkret, upplysta
rum syns på avstånd när man har fri sikt dit, den andras fackla syns som
ett sken men inte figuren, och provläget finns bara på den lokala
servern.

## Det som syns när steget är klart

- **Mörkret.** Månljuset är borta. Runt den egna vandraren syns det som
  facklan lyser upp, så långt det finns fri sikt: murar och hörn skymmer.
  Kanten mot mörkret är mjuk, och det man ser tonar in och ut.
- **Upplysta rum på avstånd.** Ett rum som en väggfackla lyser upp syns
  om du har fri sikt dit, även långt bort, så att ljuset i änden av en
  korridor lockar.
- **Minnet.** Det du har sett finns kvar, mörkt och avfärgat, med murarna
  men utan något som rör sig. Det du aldrig har sett är svart.
- **Den andra** syns bara när hen står där du ser, i din egen fackla eller
  i ett upplyst rum. Har du fri sikt till hennes eller hans fackla längre
  bort syns ett varmt sken där, men inte figuren.
- **Facklan brinner ner.** En mätare visar hur mycket som är kvar. Den
  sista tiden krymper skenet, och när den har slocknat ser man bara rutan
  bredvid sig. Den som står vid en väggfackla kan ta den (tangenten F eller
  ett tryck på facklan) och får en ny; väggen blir mörk, för båda. Det är
  den första ändringen i djupet som sparas och skickas.
- **Allt** blir en nivå till på kameran: allt du har utforskat, med ett
  tak.
- **Provläget** på den lokala servern: `./starta.sh -ai 2` låter båda
  platserna vara AI-vandrare. Värdsidan får knappen **Titta**, som visar
  vandringen och följer den ena eller den andra, med sikten som den har.
- **AI:n utforskar.** Den går mot kanten av det den har sett, hellre bort
  från sin ingång, tar facklor när den behöver och vänder hem när facklan
  börjar ta slut.
- **Simuleringen av vandringar:** `go run . -simulera 200 -ai 2` spelar
  hela vandringar med två AI-vandrare utan klocka och skriver hur ofta de
  möts, efter hur lång tid, hur långt de kommer och hur de går upp, för
  varje mötesläge.

## Sikten i Go

- **Vad man ser** räknas i Go för varje vandrare när den har tagit ett
  steg, eller när ljuset ändras: rutor med fri sikt (skuggkastning på
  rutnätet, åtta oktanter) som antingen ligger inom den egna facklans
  radie eller är upplysta av en väggfackla. Ingen ser längre än
  `sikt_max` rutor, så att sökningen har ett slut.
- **Upplysta rutor:** varje väggfackla lyser upp rutorna den har fri sikt
  till inom sin radie. Det räknas en gång per chunk och igen när en fackla
  tas.
- **Det utforskade** är en bitmask per chunk och vandrare, som växer med
  det man ser. Den sparas i bilden.
- **Det som skickas:** sidan får det den ser nu som en bitmask kring
  vandraren (runt 60 byte) när det ändras, och chunkarnas utforskade
  rutor när chunken skickas, så att minnet finns kvar efter en omladdning.
  Den andra skickas bara när hen syns; annars bara skenet, om det syns.
  Planritningen skickas som nu men ritas bara där man har sett.
- **AI:n** använder samma sikt och vet bara det den har utforskat.

## Facklan

- Var och en går ner med en tänd fackla som brinner i `brinntid` sekunder
  (förslag: 6 minuter). Den sista fjärdedelen krymper radien från
  `radie` (6) till 2, och sedan ser man bara rutan bredvid sig.
- **Att ta en väggfackla:** önskemålet `ta` när man står framför en
  väggfackla. Den egna facklan blir full igen och väggfacklan försvinner;
  rummet blir mörkt för båda. De tagna facklorna sparas i vandringen, i
  bilden, och skickas till sidorna, som tar bort dem från kartan och
  ljusbilden.
- **Att hitta facklor** (användaren 2026-11-29): generatorn lägger ut
  släckta facklor på golvet, några per chunk och oftare längre från
  ingångarna (`data/djupet.json`). Den som går på en tar upp den om
  packningen har plats; man bär högst tre (`facklor_max`). När den tända
  facklan slocknar tänds nästa ur packningen av sig själv, och med T, eller
  knappen bredvid mätaren, tänds en ny tidigare. En upplockad fackla är
  borta för båda, som en tagen väggfackla.
- Siffrorna står i `data/sikten.json`.

## Sikten på kartan

- En **siktbild** bredvid ljusbilden, med en pixel per ruta för det man
  ser nu och det man har sett. Shadern ritar det man ser i facklans och
  väggfacklornas ljus, minnet mörkt och avfärgat utan ljus, och kastar
  bort det okända så att bakgrunden syns. Den gamla och den nya siktbilden
  blandas under en femtedels sekund, så att kanten tonar mjukt.
- Murar och golv där man aldrig har sett något byggs inte.
- **Skenet från den andras fackla** är en ljusglob där facklan är, när den
  syns på avstånd.
- **Mätaren** för facklan står ovanpå kartan, med fast bredd.
- **Allt:** kameran visar det utforskade runt vandraren, högst
  `allt_max` rutor tvärs över.
- Den platta kartan får samma tre lager.

## Provläget och AI:n

- **Grunden** får `Regler.BaraAI`: alla platser får vara AI, och lobbyn är
  redo utan människor. Den sätts bara av `-ai 2` med den lokala servern.
- **Titta:** en sida utan plats, öppnad med `?titta=0` eller `?titta=1`,
  får det den vandraren ser. Grundens `Tillstand` får då veta vilken sida
  den skriver till, och inte bara platsen, så att chunkarna kan skickas en
  gång per sida. Det är en ändring i grundens gränssnitt.
- **AI:n utforskar** i stället för att gå runt sin ingång: den väljer den
  närmaste rutan på kanten av det utforskade, med en dragning bort från
  ingången, tar en väggfackla när den egna är under hälften och en finns
  nära, och vänder hem i tid för att hinna upp. Den som AI:n har tagit
  över åt en människa står fortfarande still.
- **Ett möte** räknas när båda ser varandra. Loggen säger det, och
  simuleringen räknar det.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/sikten.json` | Facklans brinntid och radie, radien när den håller på att slockna och när den har slocknat, väggfacklornas radie, `sikt_max`, och AI:ns marginal för att hinna hem |
| `data/kartan.json` | Nivån Allt med `allt_max`, minnets färg och hur fort kanten tonar; `manljus` tas bort |
| `data/spelarsidan.json` | Facklans mätare, att ta en fackla, mötet och Titta |
| `data/vardsidan.json` | Titta och provläget |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar skuggkastningen (en mur skymmer, ett hörn skymmer
  halvt), att ett upplyst rum syns på avstånd men inte ett mörkt, att den
  andra skickas bara när hen syns, facklan som brinner ner och att ta en
  fackla, det utforskade i bilden, och att två AI:er med samma frö går
  samma vandring.
- **Robotarna** kontrollerar att de aldrig får den andra när hen inte syns
  enligt sikten de får.
- **Webbläsarprovet** ser att det okända är svart och minnet mörkt, tar en
  fackla, och provar Titta i provläget.

## Stegen

Varje delsteg är en commit, och jag stannar när allt är byggt.

1. **Sikten i Go:** skuggkastningen, väggfacklornas ljus, det man ser och
   det utforskade, vad som skickas, bilden och testerna. Byggt 2026-11-29.
   Den som har gått upp ser den andra, så att den kan följa resten av
   vandringen.
2. **Facklan:** brinntiden, radien som krymper, att ta en väggfackla och
   mätaren. Byggt 2026-11-29, med de släckta facklorna att hitta.
3. **Sikten på kartan:** siktbilden, minnet, det okända, den mjuka kanten,
   skenet från den andra och nivån Allt, också på den platta kartan.
   Byggt 2026-11-29. Utan månljuset blev det för mörkt, så den egna
   facklan blev starkare och månljuset svagt i stället för borta.
   Grundens shader fick kroken `sist`.
4. **Provläget:** `Regler.BaraAI`, Titta, AI:n som utforskar och
   `-simulera` med två AI:er. Byggt 2026-11-29. Tre saker blev
   annorlunda än planen:
   - Grundens `Tillstand` fick inte en ny signatur. I stället finns
     `KlientTillstand`, som spelet kan fylla i, så att det som skickas
     hålls per sida.
   - Med `BaraAI` kan en människa inte ta en AI:s plats.
   - AI:n hittade så många facklor att den aldrig vände, så den vänder
     också efter `ai_langst_bort` rutor (220). Den drar sig åt den andras
     håll, två som möts i en smal gång tränger sig förbi varandra, och ett
     mål för långt bort för sökningen går man mot.

   Med 50 vandringar per mötesläge möttes AI-vandrarna aldrig i Sällan
   och i 6 % i Ibland och Ofta, efter 1–2 minuter. De kommer sällan fram
   till en korsning innan de vänder. Det är siffror att ställa in.
5. **Robotarna, webbläsarprovet och dokumentationen.** Byggt 2026-11-29.
   Robotarna kontrollerar att den andra bara skickas när den syns.
   Webbläsarprovet ser att det okända är svart, tar en fackla från
   väggen och ser att telefonen inte får spelledaren på avstånd; Titta
   provas inte där, eftersom provläget bara finns med den lokala servern,
   utan provades för hand. Bildrutan på den emulerade telefonen (44–50 ms
   i programritad WebGL) är en observation och inte ett fynd.

## Frågor och förslag

1. **Facklans tid.** *Förslag:* 6 minuter med full radie de första
   fyra och en halv, sedan krymper den, och utan fackla ser man en ruta.
   Väggfacklorna räcker för att gå långt, men bara den som tar dem.
2. **Siktens längd.** *Förslag:* den egna facklan lyser 6 rutor, en
   väggfackla 5, och ingen ser längre än 24 rutor, också till upplysta
   rum.
3. **Delas minnet när ni möts?** *Förslag:* nej, inte i 5a. Att dela kartan
   vid mötet hör till mötet i steg 6.
4. **Titta och fusk.** Titta visar sikten för den vandrare man följer,
   inte hela djupet. *Förslag:* så, och en knapp för att byta vandrare.
   Bara i provläget.
5. **Vad simuleringen mäter.** *Förslag:* andelen vandringar där de möts,
   tiden till mötet, hur långt från ingången de kom som längst, hur många
   facklor de tog, och om de hann upp innan facklan slocknade, för
   Sällan, Ibland och Ofta.
