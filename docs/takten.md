# Takten

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt i Stegen är byggt 2026-11-29.

Det här är steg 2 i [forslag.md](forslag.md), Takten. Målet är att
vandrarna går i realtid: spelledarens flik avgör världen tio gånger i
sekunden, och var och en styr sin prick utan att vänta på den andra. Det
finns ingen dungeon än, bara en tom yta att gå på. Djupet kommer i steg 3
och kartan i Ormtornets stil i steg 4.

Hur takten läggs in i grunden bestämdes i [grunden.md](grunden.md)
(Takten i grunden): den ersätter rundorna, tiden räknas i takter, den som
står still tas inte över, och frånvaron räknas i sekunder. Den här planen
gör det konkret och lägger till det som syns.

## Det som syns när steget är klart

- **Lobbyn** som nu. När båda är redo kan spelledaren trycka **Gå ner**,
  på värdsidan eller i lobbyn.
- **Ytan:** en tom yta på 32 × 32 rutor med en kant runt om, ritad platt
  ovanifrån på en canvas. De två **ingångarna** ligger i motsatta hörn.
  Varje vandrare börjar vid sin ingång som en prick i sin färg med namnet
  under. Kameran följer den egna pricken och glider mjukt efter.
- **Att gå:** piltangenterna eller WASD. Man går så länge tangenten hålls,
  en ruta i taget, och pricken glider mellan rutorna. Ett tryck eller
  klick på en ruta går dit. Esc eller mellanslag stannar.
- **Den andra syns** och går samtidigt. Två vandrare kan inte stå på samma
  ruta. (Att bara se det facklan lyser upp kommer i steg 5.)
- **Att gå upp:** står man på sin ingång syns knappen **Gå upp** (och
  tangenten U). Den som har gått upp ser den andra fortsätta. När båda är
  uppe är vandringen slut, och spelledaren tar er tillbaka till lobbyn.
- **AI-kamraten** går mot slumpade rutor och går upp efter en stund.
- **Frånvarande vandrare:** den som tappar anslutningen står still, och
  efter så många sekunder som spelledaren har valt tar AI:n över. Den som
  kommer tillbaka får platsen direkt. Är ingen människa ansluten står
  takten still.
- **Värdsidan:** raden visar Vandringen, hur länge den har pågått och
  takterna i sekunden, och Pausad när ingen människa är ansluten. Vid
  ingången står vem som är nere, uppe, borta eller tagen av AI:n, med
  AI tar över för den som är borta. Avsluta vandringen tar alla till
  slutet direkt.
- En omladdning av skalet mitt i vandringen står still tills någon har
  kommit tillbaka, och fortsätter sedan där den var.

## Takten i grunden

Rundorna tas bort ur `grund/` och takten kommer i stället.

- **`Regler`:** `Takt time.Duration` (100 ms) och `Franvaro
  time.Duration` (0 = aldrig). `Turtid` och `MinstaRunda` försvinner.
- **`Spel`:** `NyttNamn`, `Meddelande`, `Tillstand`, `BorjaOmgang`,
  `ArKvar` och `Handelse` står kvar. `GiltigtDrag`, `AIDrag` och `Avgor`
  blir:
  - `GiltigOnskan(k, p, onskan string) bool`,
  - `AIOnskan(k, p) string`, där tomt betyder att fortsätta som förut,
  - `Takt(k, onskan map[int]string) (slut bool)`, med de nya önskemålen
    sedan förra takten, bara för de platser som har något nytt.
- **Meddelandet** `{"t":"onskan","onskan":"..."}` ersätter `drag`.
  Grunden behåller det senaste per plats till nästa takt. Ett önskemål
  från den som AI:n har tagit över ger tillbaka platsen.
- **Klockan:** en takt i taget med låset taget. Nästa takt planeras från
  när den förra skulle ha börjat, så att takten håller sig till tio i
  sekunden. Ligger den efter börjar nästa direkt, men takter hoppas aldrig
  över; ligger den mer än en sekund efter släpper den det och fortsätter
  därifrån, så att en flik som har sovit inte rusar ikapp.
- **`k.Takt()`** ger taktens nummer från 1. Allt i spelet räknas i takter.
- **Det som skickas:** grunden skickar tillståndet till sidorna efter
  varje takt. Grundens vy får `takt` och `taktMs` i stället för `runda`,
  `kvar` och `valt`.
- **Övertagandet:** den vars sida har varit borta i `Franvaro` tar AI:n
  över. Att stå still räknas inte. `TaOverNu` står kvar för spelledaren.
- **Pausen:** som förut. Takten står still när ingen människa är ansluten
  men någon människa är kvar i vandringen.
- **Bilden:** takten, önskemålen som inte är avgjorda och när varje
  frånvarande gick, i takter. Bildversionen blir 2, och en bild av
  version 1 läses inte.
- **Taket:** 24 timmar i takter, sedan stoppas vandringen med ett fel.
- **Simuleringen:** `grund.Simulera` kör takterna direkt efter varandra
  utan klocka när bara AI spelar.
- **Testerna:** provspelet i `grund/provspel_test.go` blir prickar som går
  ett steg per takt mot sitt önskemål. Testerna provar att takten går utan
  att vänta på någon, att det senaste önskemålet gäller, övertagandet
  efter så många sekunder borta, att den som står still inte tas över,
  att ett eget önskemål ger tillbaka platsen, pausen, bilden mitt i en
  vandring och att simuleringen ger samma utfall med samma frö.

## Vandringen på ytan

`vandring.go` i spelet, ovanpå grunden:

- **Ytan** och ingångarna läses ur `data/ytan.json`. Den är tillfällig
  och ersätts av djupet i steg 3.
- **Önskemålen** är `g:n`, `g:o`, `g:s` och `g:v` (gå åt ett håll tills
  något annat önskas), `m:x,y` (gå till en ruta), `sta` (stanna) och `upp`
  (gå upp, bara på den egna ingången).
- **Rörelsen:** ett steg var tredje takt, alltså drygt tre rutor i
  sekunden (`takter_per_steg` i `data/takt.json`). Mot en ruta går
  vandraren den kortaste vägen, ett steg i taget i fyra riktningar. Ett
  steg mot kanten eller den andra vandraren blir inte av, och vandraren
  väntar.
- **AI-kamraten** väljer en slumpad ruta när den har nått den förra, och
  går tillbaka och upp efter en slumpad tid (`ai` i `data/takt.json`).
  Den som AI:n har tagit över går inte upp av sig själv; den står kvar
  och väntar tills människan är tillbaka eller vandringen slutar.
- **Tillståndet** till sidan: ytan, båda vandrarnas ruta, håll och om de
  är uppe, och den egna ingången.
- **Bilden** får vandrarnas rutor, önskemål och vem som är uppe.
- **Loggen** säger när någon går ner, går upp, är borta och tillbaka, och
  när AI:n tar över.

## Sidorna

- **Spelarsidan:** `klient/src/ytan.ts` ritar ytan på en canvas. Rutorna,
  kanten och ingångarna, och prickarna som glider från förra rutan till
  nästa på takterna mellan steget och nästa (`taktMs` och
  `takter_per_steg`). Kameran följer den egna pricken med samma mjuka
  efterglidning som Ormtornet (tidskonstant 160 ms). Det är en enkel
  kamera för en platt karta; Ormtornets kamera med nivåerna kommer i
  steg 4. Tangenterna och tryck skickar önskemål. Under ytan står loggen
  och Gå upp.
- **Värdsidan:** Gå ner, Avsluta vandringen, Till lobbyn, AI tar över
  och raden. Frånvarande vandrare gäller nu.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/takt.json` | Takter i sekunden, takter per steg, och AI-kamratens tid nere och hur länge den väntar innan den väljer en ny ruta |
| `data/ytan.json` | Den tillfälliga ytan: bredd, höjd och de två ingångarna |
| `data/spelarsidan.json`, `data/vardsidan.json` | Texterna för vandringen, Gå ner, Gå upp och raden |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Robotarna** går ner, skickar slumpade önskemål, går en gång mitt i
  och kommer tillbaka med sin platsnyckel, och går upp till slut. De
  räknar takterna de får och skriver `FEL` om det kommer färre än åtta i
  sekunden, eller om deras prick hoppar mer än ett steg.
- **Webbläsarprovet** går ner, går med piltangenterna på datorn och med
  ett tryck på telefonen, ser att båda prickarna rör sig på båda
  skärmarna, laddar om skalet mitt i vandringen och ser att båda står
  kvar och att takten fortsätter, går upp med båda och kommer till
  lobbyn. Det mäter också hur lång tid en bildruta tar på telefonen.

## Stegen

Varje delsteg är en commit, och jag stannar när allt är byggt.

1. **Takten i grunden.** Rundorna ut, takten in, provspelet och testerna.
   Lobbyn följer det nya gränssnittet. *Prova:* `go test ./...`. Byggt
   2026-11-29. Klockan i grunden har `Regler.UtanKlocka` för testerna och
   simuleringen, där takterna bara kommer med `TaktNu`.
2. **Vandringen på ytan.** `vandring.go`, datafilerna, Gå ner och Gå upp,
   rörelsen, AI-kamraten, bilden och värdsidans knappar. *Prova:* Go-
   testerna, och två robotar som går ner och upp. Byggt 2026-11-29.
   Robotarna kom med redan här, så att delsteget gick att prova: de fick
   10,0 takter i sekunden och inga fynd. Med bara två platser kan
   simuleringen ha en AI-kamrat, inte två, eftersom en plats alltid står
   kvar åt en människa.
3. **Ytan på spelarsidan.** Canvasen, kameran, glidningen och styrningen
   med tangenter och tryck. *Prova:* `./starta.sh`, två flikar som går
   samtidigt, och en flik som laddas om mitt i. Byggt 2026-11-29 och
   provat i två flikar och på värdsidan.
4. **Robotarna, webbläsarprovet och dokumentationen.** *Prova:*
   `node verktyg/webbprov.mjs webbprov sv` och `en`. Byggt 2026-11-29,
   inga fynd på båda språken; en bildruta tar 16,5 ms på telefonen.
   Sidan har `window.djupet` med tillståndet och `onska`, så att provet
   kan läsa var vandrarna står och gå till ingången utan att räkna rutor.

## Frågor och förslag

1. **Ser vandrarna varandra på ytan?** *Förslag:* ja, i det här steget,
   så att det syns att de går samtidigt. Att bara se det facklan lyser
   upp kommer med vandraren i steg 5.
2. **Hur slutar vandringen?** *Förslag:* var och en går tillbaka till sin
   ingång och trycker Gå upp; vandringen är slut när båda är uppe. Ingen
   tidsgräns, eftersom facklan kommer i steg 5. Spelledaren kan avsluta
   den från värdsidan.
3. **Hur fort går man?** Förslaget säger ungefär fyra rutor i sekunden.
   Med tio takter i sekunden blir det jämnt bara med ett steg varannan
   eller var tredje takt. *Förslag:* var tredje takt, drygt tre rutor i
   sekunden, så att det går att se var man går. Det står i `data/`.
4. **Fyra riktningar eller åtta?** *Förslag:* fyra, som rutnätet och
   Ormtornets dörrar. Hålls två tangenter gäller den senaste.
5. **Kan två vandrare stå på samma ruta?** *Förslag:* nej. Den som går mot
   den andra väntar, som mot en vägg. Det blir likadant för varelserna
   senare.
6. **Ytans storlek.** *Förslag:* 32 × 32, en chunk, med ingångarna i
   motsatta hörn. Det räcker för att kameran ska behöva följa.
