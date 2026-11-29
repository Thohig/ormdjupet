# Spåren av den andra

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt är byggt.

Det här är steg **6** i [forslag.md](forslag.md). Målet är det förslaget
kallar det mesta av känslan: man vet att den andra har varit här, men
inte när eller hur det gick. Spåren ska kännas hoppfulla, inte hotfulla,
och mötet ska vara en lättnad.

En del finns redan: tagna väggfacklor är borta för båda, en utlöst fälla
syns för båda, skenet från den andras fackla syns på avstånd, och den
dödas packning blir liggande (steg 5b). Det här steget lägger till resten
av förslagets tabell och gör det som redan finns synligt som spår.

Spelkorten, och mötets stora kort, kommer i steg 7. Minikartan och
pergamentet byggs före det här steget, i [pergamentet.md](pergamentet.md). Här står mötet och
spåren i loggen och på kartan.

## Det som syns när steget är klart

- **Fotspår** i den andras färg på golvet där hen har gått, som bleknar
  bort på några minuter. De pekar åt det håll hen gick. Man ser dem bara
  där man ser, alltså i ljus, och aldrig sina egna.
- **Det som blir kvar:** en öppnad kista står kvar öppen och tom, en tagen
  väggfackla lämnar ett tomt fäste, och en fallen varelse ligger kvar där
  den föll. En död vandrare ligger kvar med sin packning.
- **Facklor på väggen:** F vid en mur där ingen fackla sitter sätter upp
  en fackla ur packningen. Den lyser upp runt sig som en väggfackla, för
  båda, tills den har brunnit ut. Den visar vägen och lyser för den andra.
- **Ristade tecken:** R öppnar en kort lista, och det man väljer ristas i
  muren bredvid. Tecknet syns som ett märke på muren, och texten står när
  man är nära eller trycker på det. Listan är fast och ligger i `data/`
  (se Tecknen).
- **Lämnade saker:** L lägger en fackla ur packningen på golvet. Står den
  andra bredvid går den direkt till henom, om hen har plats. Den som lade
  facklan tar inte upp den igen genom att gå på den, bara med F.
- **Ljud genom väggarna:** strid, en fälla som slår till, klockan, ett
  skrik när någon träffas hårt och någon som dör hörs inom några chunks,
  också där man inte ser. Loggen säger vad och åt vilket håll, utan namn
  (”Strid, långt bort åt nordost”), och ett kort ljud spelas. Steg hörs
  inte, eftersom det skulle avslöja för mycket.
- **Den dödas viskning:** den som når en död vandrare får en sista rad i
  loggen, byggd av det som hände: vad som dödade henom och åt vilket håll
  hen kom ifrån eller var på väg.
- **Mötet:** när båda ser varandra står det stort på skärmen en stund för
  båda, och loggen säger det som nu. Den som står bredvid den andra kan ge
  en fackla med L, och två som står nära varandra vilar dubbelt så fort.
  Vid mötet ritar ni av varandras kartor: den andras väg kommer in på det
  egna pergamentet ([pergamentet.md](pergamentet.md)) i hens färg.

## Fotspåren

- **Vad som sparas:** varje steg en vandrare tar lägger ett spår på rutan
  hen lämnar, med takten och riktningen. Ett nytt spår på samma ruta
  ersätter det gamla. Spår äldre än `fotspar_sekunder` tas bort.
- **Det som skickas:** bara den andras spår på rutor man ser nu, och bara
  när de har ändrats, som varelserna. Sidan bleknar dem själv efter
  takten.
- **I minnet** syns inga spår. Ett spår man har sett men inte ser längre
  är borta, så att det som syns alltid är färskt.
- **På kartan:** två små avtryck på golvet i den andras färg, vridna åt
  hållet hen gick, som blir genomskinligare med åldern. De ritas i en
  enda form per chunk, så att de inte kostar många ritningar.

## Tecknen

Förslaget till listan, i `data/sparen.json` och på engelska i
`data/en/sparen.json`:

| Tecken | Text |
| --- | --- |
| Fara | Fara här |
| Skatt | Skatt i närheten |
| Pil | Jag gick åt det här hållet (pilen pekar dit man gick sist) |
| Vänta | Vänta här |
| Hem | Jag vände hem |
| Facklor | Mina facklor tar slut |
| Hälsning | Jag var här |

Varje tecken har ett eget enkelt märke, ritat i kod. Tecknen finns kvar
hela vandringen, för båda, och sparas i bilden. Man ser sina egna också.

## Ljuden

- **Vad som hörs:** varje sorts ljud har en räckvidd i rutor i
  `data/sparen.json`: strid och skrik 40, en fälla 30, klockan 80 och
  någon som dör 60. Avståndet räknas fågelvägen, genom väggarna.
- **Vem som hör:** den som är inom räckvidden och inte ser det som
  händer. Den som ser det får loggen som nu. Ett ljud av samma sort från
  samma håll hörs högst var tionde sekund, så att en lång strid blir en
  rad.
- **Riktningen** är ett av de åtta väderstrecken, och avståndet ett av
  tre ord: nära, en bit bort och långt bort.
- **Ljudet** spelas med grundens Web Audio (`klient/src/grund/ljud.ts`),
  utan ljudfiler, svagare ju längre bort.
- Varelser hörs inte för sig själva, bara när de strider. Den egna
  striden hörs inte som ljud genom väggen.

## Mötet

- **Att mötas** är som nu: båda ser varandra. Första gången står
  ”Ni har mötts” stort på skärmen i några sekunder, för båda. Senare
  möten får bara en rad i loggen.
- **Att ge:** L bredvid den andra ger henom en fackla, om hen har plats i
  packningen. Guld ger man inte (fråga 4).
- **Att rita av kartorna:** första gången man ser den andra vid ett möte
  får man det hen har utforskat dittills, och hen ens. Det läggs till
  minnet som **avritat**: det syns på pergamentet och minikartan med den
  andras färg på bläcket, men räknas inte som sett, så att kartan i
  three.js fortfarande är svart där. Vid ett senare möte ritar man av det
  nya. Det avritade sparas i bilden och skickas efter en omladdning som
  det utforskade.
- **Att vila tillsammans:** två som står inom tre rutor från varandra
  får tillbaka liv på halva tiden (`vila_tillsammans` i
  `data/sparen.json`).
- **Det som kräver två** (galler, dubbla spakar, skattkammare med två lås)
  väntar till senare (fråga 6).

## AI-kamraten

- **Den lämnar spår** som en människa: den ristar Fara där den blev
  träffad och flydde, Hem när den vänder, och Skatt vid en kista den inte
  hann öppna. Den sätter upp en fackla vid en korsning den går igenom, om
  den har mer än en.
- **Den följer spår:** färska fotspår från den andra drar den åt hållet
  de pekar, och ett ljud av strid drar den dit om den har liv nog. Det gör
  att två AI-vandrare möts oftare, och att AI-kamraten kommer när det
  låter som att man behöver hjälp.
- **Den ger** en fackla när den står bredvid den andra och har fler än
  hen.

## Det som skickas och sparas

- Fotspåren, de uppsatta facklorna, tecknen, de lämnade facklorna, de
  fallna varelserna och viskningen läggs i vandringen och sparas i
  bilden. Fotspåren som är för gamla sparas inte.
- Uppsatta facklor och tecken skickas med chunkarna man ser, fotspåren
  bara på rutor man ser nu, och ljuden som loggrader till den som hör.
- Sikten räknar de uppsatta facklorna som väggfacklor, så att deras ljus
  syns för båda. Ljuset byggs om när en tänds eller slocknar, som när en
  tas.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/sparen.json` | Fotspårens tid, tecknen, ljudens räckvidd och hur ofta de hörs, avståndsorden, viskningarna, vila tillsammans och hur länge en uppsatt fackla brinner |
| `data/spelarsidan.json` | Tangenterna R och L, tecknens lista, mötet, väderstrecken och ljudens rader |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar att spår läggs, bleknar och bara skickas där man
  ser, att tecken och uppsatta facklor syns för båda och sparas i bilden,
  att en uppsatt fackla lyser och slocknar, att L ger till den bredvid och
  annars lägger på golvet, att ljud hörs inom räckvidden och inte av den
  som ser, viskningen, vila tillsammans och att samma frö ger samma
  vandring.
- **Simuleringen** räknar också hur många tecken och facklor AI:n lämnar,
  hur ofta den följer spår, och hur ofta de möts med och utan spåren.
- **Robotarna** kontrollerar att spåren och tecknen bara kommer där de
  syns, och att ljuden inte avslöjar var den andra står.
- **Webbläsarprovet** ristar ett tecken, sätter upp en fackla och tar
  bilder av dem.

## Stegen

Varje delsteg blir en commit, och jag stannar när allt är byggt.

1. **Fotspåren:** data, spåren i vandringen, det som skickas, bilden och
   avtrycken på kartan.
2. **Det som blir kvar:** öppna kistor, tomma fästen, fallna varelser och
   den döda vandraren, och facklorna man sätter upp.
3. **Tecknen och de lämnade facklorna:** R med listan, märkena, L.
4. **Ljuden genom väggarna:** vem som hör, loggraderna och ljudet.
5. **Mötet och viskningen:** texten på skärmen, att ge, att rita av
   kartorna, vila tillsammans och den dödas sista rad.
6. **AI:n, simuleringen, robotarna, webbläsarprovet och dokumentationen.**

## Så blev det

- **Fotspåren** skickas varje takt där man ser, inte bara när de har
  ändrats; de är få.
- **Uppsatta facklor** sitter på muren norr eller väster om vandraren, där
  kartan kan visa dem. F gör i tur och ordning: öppnar en kista, tar en
  väggfackla, tar tillbaka en fackla man själv har lagt, och sätter upp
  en. En uppsatt fackla går inte att ta.
- **Tecknen** ristas i muren norr eller väster om vandraren, annars i
  golvet. Den andra får ett tecken först när hen har sett det, och loggen
  säger vad det står. Högst `tecken_max` per vandrare.
- **Skriket** hörs när någon har ett liv kvar efter en träff.
- **AI:n** ristar Fara eller Hem när den vänder, sätter upp en fackla i en
  korsning som inte är upplyst (högst en i minuten), ger en fackla till
  den andra bredvid, och följer färska fotspår och ljudet av strid högst
  var tredje sekund och högst 30 gånger per vandring. Utan gränsen följde
  två AI-vandrare varandras spår i en ring i stället för att gå hem.
- **Simuleringen** (`-simulera 40 -ai 2 -fro 1`): mötena är fortfarande
  sällsynta, 0, 2 och 8 % i Sällan, Ibland och Ofta, mot 0, 5 och 5 % när
  AI:n inte följer spår. Spåren gör alltså liten skillnad för hur ofta två
  AI-vandrare möts; det styrs mest av korsningarna.

## Frågor och förslag

1. **Hur länge finns fotspåren?** *Förslag:* tre minuter, och bara i
   ljus. Längre gör dem till en karta över den andras väg, kortare gör dem
   sällsynta.
2. **Tecknen.** *Förslag:* de sju i tabellen. Ingen fri text, som
   förslaget säger.
3. **Sätta upp facklor?** *Förslag:* ja, med F vid en tom mur. Det kostar
   en fackla ur packningen och lyser för båda, så det är ett spår som
   hjälper.
4. **Vad kan man lämna och ge?** *Förslag:* bara facklor. Guldet är var
   och ens egen belöning, och det enda sättet att få den andras guld är
   den dödas packning, som nu.
5. **Viskningen.** *Förslag:* en rad byggd av det som hände (vad som
   dödade, åt vilket håll), inte något den döda väljer. Den döda kan inte
   göra något medan hen faller.
6. **Det som kräver två.** *Förslag:* senare. Galler och dubbla spakar
   behöver nya delar i generatorn och en plan för hur de låses, och passar
   bättre när djupet får fler nivåer.
7. **Ljud nu?** *Förslag:* ja, enkla ljud gjorda i kod, som grunden
   redan kan. Utan ljud blir det bara en rad i loggen, och den missar man
   lätt i realtid.
