# Plan: ryggsäcken och dockan

Steg 1 och 2 i förslaget [ryggsacken.md](ryggsacken.md) (användaren
2026-11-29: ”gör ryggsäcken och dockan”). Steg 3 i förslaget (att ge vid
mötet, den dödas hög som en kista, AI:n fullt ut och krönikan) får en egen
plan senare. Varje steg byggs, committas och provas för sig, och jag
stannar mellan dem.

Frågorna sist är besvarade (användaren 2026-11-29): som förslagen, utom
fråga 5, som står kvar som förslag.

## Steg 1: ryggsäcken och föremålen

### Föremålen

`data/foremal.json` och `data/en/foremal.json` (bara texterna):

- `tyngd_grans`: så mycket man bär utan att gå långsammare, och
  `langsammare`: hur många takter till varje steg tar per tyngd över
  gränsen.
- `foremal`: id, namn, kort (texten på kortet), motiv (`kortbilder.ts`),
  modell (`modeller.ts`, för figuren i steg 2), plats på dockan (eller
  ingen), tyngd, vikter (hur ofta det lottas, från så många chunks bort,
  som varelserna), och värden (används först i steg 2).
- `i_kista` och `tappar`: chansen att en kista har ett föremål, och att en
  varelse tappar ett, per varelsetyp i `data/varelser.json`.

Omkring tjugo föremål till att börja med (fråga 5), med alla platser på
dockan, bland dem tabellen i förslaget. Kontrollen av datafilerna stoppar
okända platser, värden, motiv och modeller.

### Var de finns

- **Kistorna** får, utöver guldet, kanske ett föremål, lottat när chunken
  byggs (`lagKista`, `grund.Delslump`), så att samma frö ger samma kista.
- **Varelserna** tappar kanske ett föremål när de dör, i högen med guldet.
- **Högarna** (`hog` i `strid.go`) får en lista med föremål. Den dödas hög
  får hela ryggsäcken.

Ett föremål någon har tagit är borta för båda, som facklorna.

### Kistan som ett fönster

F vid en kista öppnar den som i dag (man står still medan den öppnas).
Sedan står den öppen: guldet och föremålet ligger kvar i kistan tills
någon tar dem, och sidan visar dem i ett litet fönster bredvid
ryggsäcken. Man drar det man vill ha till ryggsäcken, trycker på det,
eller trycker Ta allt. Fönstret stängs när man går därifrån. Samma fönster
används för en hög.

### Ryggsäcken

`vandrare` får `Ryggsack`: föremålen med id, typ och läget i säcken (x och
y mellan 0 och 1). Den sparas i bilden. Facklorna och guldet ligger kvar
som tal (`Facklor`, `Guld`), eftersom spåren, högarna, AI:n och krönikan
redan räknar med dem, men de visas i säcken som högar med ett tal på och
väger.

Nya önskemål:

- `k:id` tar ett föremål ur den öppna kistan eller högen bredvid, `k:guld`
  guldet, `k:alla` allt,
- `p:id,x,y` flyttar ett föremål i säcken (bara läget),
- `s:id` släpper det på golvet, i en hög som den andra kan hitta (spåren).

**Tyngden** (fråga 2): över `tyngd_grans` tar varje steg längre tid, som
`LangsamTill` för fällorna. Gränsen och tyngderna står i datafilen.

**Sidan** (`klient/src/ryggsacken.ts`): ryggsäcken öppnas med **I** eller
en knapp, som ett fönster ovanpå kartan, på pergament som pergamentet.
Föremålens bilder är spelkortens motiv i liten skala. På datorn ligger de
fritt och flyttas genom att dras; på telefonen är säcken ett blad över
nedre halvan med en lista, och ett tryck ger en meny (Släpp). Ett tryck
eller att hålla pekaren över ett föremål visar dess spelkort. Bladet och
fönstret håller sig inom skärmen.

**Spelkortet** ”Du hittade …” kommer när man tar ett föremål, med motivet
och vad det gör.

**AI:n** tar guldet och det föremål som inte gör den för tung, och den
giriga tar allt. Mer får vänta till steg 3.

**Den andra** får inte veta vad som ligger i ens ryggsäck (fråga 4).

## Steg 2: dockan

**Platserna:** huvudet, halsen, kroppen, manteln, vänster hand, höger
hand, fingret, bältet och fötterna. Ett föremål för båda händerna tar
både vänster och höger.

**Önskemål:** `pa:id` tar på (det som satt där hamnar i ryggsäcken),
`av:id` tar av.

**Värdena:** ett nytt `d.varde(v, namn, annars)` lägger ihop klassens
värde och det man har på sig, och ersätter `d.klass(v.Klass).varde(...)`
på de åtta ställen som läser det i dag. Det man har på sig ändrar också
liven (`liv`), kraften och försvaret i striden, och de nya värdena
`radie` (facklans ljus), `brinntid` och `ljud` (hur långt ens steg hörs
genom väggarna). Ett föremål kan ha ett straff för vissa klasser
(Magikern i tung rustning slår svagare på avstånd, Tjuven i ringbrynja
smyger inte).

**Facklan i vänster hand** (fråga 3): den man tänder (T) sitter i vänster
hand. Tar man på en sköld eller ett vapen för båda händerna släcks den
och läggs i ryggsäcken med den tid den hade kvar, och T tänder den igen
(och tar av det som satt i vänster hand). Då lyser bara väggfacklorna.

**Figuren:** det man har på sig syns på ens figur på kartan, för båda
(`modeller.ts` kan redan sätta saker på kroppen). Den andra får veta vad
man har på sig när hen ser en, inte annars.

**Dockan** (`klient/src/dockan.ts`) öppnas med **P** eller en knapp: en
liten three.js-scen med samma figur, som vrider sig sakta, och platserna
runt om. Man drar från ryggsäcken till en plats och tillbaka. På
telefonen är dockan överst i samma blad som ryggsäcken, och menyn får Ta
på och Ta av.

**AI:n** tar på sig det som höjer siffrorna mest för dess klass.

## Prova

- Go-tester: samma frö ger samma kistor och föremål; ta ur en kista, ta
  allt, släppa och hitta igen; tyngden gör stegen långsammare; bilden
  sparar ryggsäcken, dockan och de öppna kistorna; den andra får inte
  ens ryggsäck; ta på och av; värdena når striden, sikten och ljuden;
  facklan och skölden.
- Simuleringen (`-simulera 60 -ai 2`, fröna 1001 och 2001) före och efter
  varje steg: föremålen får inte göra striden för lätt eller mötena
  sällsyntare. Tjuven mäts särskilt.
- `verktyg/kontroll.sh`, robotarna, webbläsarprovet och mötesprovet på
  båda språken. Webbläsarprovet öppnar ryggsäcken och dockan på datorn
  och telefonen.
- I webbläsaren: kistans fönster, att dra, telefonens blad, och figuren.

## Frågor

Besvarade av användaren 2026-11-29:

1. **Fritt eller rutor?** Fritt på datorn, en lista på telefonen.
2. **Tyngd eller antal?** Bara tyngd, och långsammare över gränsen i
   stället för stopp. Högst tre facklor står kvar som i dag i steg 1, så
   att balansen inte ändras på två ställen samtidigt.
3. **Facklan i vänster hand?** Ja: en sköld eller ett vapen för båda
   händerna släcker den, som ovan.
4. **Vad ser den andra?** Bara det man har på sig, på figuren när hen ser
   en. Ryggsäcken syns inte alls, inte heller vid mötet, förrän steg 3
   (att ge). Förslaget sa emot sig självt här.

Kvar:

5. **Hur många föremål?** *Förslag:* omkring tjugo, och förbannade
   föremål och föremål med två sidor senare.

## Byggt: steg 1

Ryggsäcken och föremålen är byggda som planen säger, med de här
avvikelserna:

- **Guldet ur en kista** tas direkt när den öppnas, som förut. Bara
  föremålet ligger kvar i kistan, och kistans fönster visar det. Då
  behöver man inte trycka för guldet mitt i en strid, och AI:n och
  simuleringen räknar guldet som förut.
- **Kistans fönster** tar ett föremål med ett tryck, eller Ta allt. Att
  dra från kistan till säcken finns inte.
- **På telefonen** har varje föremål i listan en knapp Släpp, i stället
  för en meny; ett tryck på namnet visar kortet.
- **Sexton föremål** (fråga 5): alla platser på dockan finns med, och
  värdena står i datafilen men används först i steg 2.

Föremålen i kistorna lottas med en egen slump per chunk (`delForemal`),
så att djupet i övrigt blir som förut, och det en varelse tappar med en
slump per varelse (`delTappar`). Ett föremål på golvet ritas som ett
litet knyte. Sidan får hur många takter vandrarens senaste steg tog
(`tid`), så att figuren glider lika länge när den bär för mycket.

**AI:n** tar ett föremål bredvid om det inte gör den tyngre än gränsen
och personlighetens `tyngd_over` (den försiktiga 0, den nyfikna 1, den
giriga 4). Den som flyr tar ingenting.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001:

| Mötesläge | Möttes | Dog | Föremål upp | Bar för mycket |
| --- | --- | --- | --- | --- |
| Sällan | 17–18 % | 22–36 av 120 | 140–144 | 2–6 av 120 |
| Ibland | 35–37 % | 22–25 av 120 | 109–164 | 2–3 av 120 |
| Ofta | 47–58 % | 22–24 av 120 | 130–139 | 2–5 av 120 |

Mötena ligger kvar vid målen. Fler dog än förut (21–28 per läge), mest
Tjuven: 104 av 276 mot 83 förut. AI:n stannar nu vid kistorna och
högarna, så vandringarna blir andra än förut, och skillnaden kan vara
slumpen; den mäts igen i steg 2, när föremålen gör något.

## Byggt: steg 2

Dockan är byggd som planen säger (`dockan.go`, `klient/src/dockan.ts`),
med de här avvikelserna och tilläggen:

- **Ljudet** (`ljud`): spelet har inga ljud från stegen, så värdet ändrar
  hur långt de ljud man själv orsakar hörs genom väggarna (strid och
  skrik). Mjuka stövlar halverar det, ringbrynjan dubblar det.
- **Sikten** (`sikt`) ändrar hur långt man högst ser, och **radien**
  (`radie`) facklans ljus.
- **Räckvidden** (`avstand`) gäller bara en klass som slår på avstånd:
  trollstaven ger inte Legoknekten ett anfall på avstånd.
- **Straffen** står i `data/foremal.json` (`straff`): ringbrynjan tar
  Tjuvens smygande och två rutor av Magikerns räckvidd, och järnhjälmen
  en ruta.
- **Facklan:** ett föremål i vänster hand eller i båda händerna som inte
  själv har `brinntid` släcker den, och den läggs undan med tiden den
  hade kvar (`Slackt`). T och att ta en väggfackla (F) tar av det och
  tänder facklan igen. Ingen ny fackla tänds av sig själv medan handen är
  upptagen. Oljelyktan sitter i vänster hand och bär lågan: facklan
  brinner dubbelt så länge med den.
- **Det man har på sig väger**, som det i ryggsäcken.
- **Korten** för föremålen säger nu platsen, vad det gör, straffet och om
  det släcker facklan, och kontrollen av datafilerna ser att texterna
  finns.
- **På telefonen** ligger dockan överst och ryggsäcken nederst, var för
  sig, i stället för i samma blad; listan i ryggsäcken har Ta på. På
  datorn tar man på genom att dra till dockan eller dubbelklicka, och ett
  klick på en plats tar av.
- **Den andras släckta fackla** lyser inte längre på kartan (`slocknad`
  för den man ser), så den som bär en sköld syns gå i mörker.

**AI:n** tar på sig det som höjer siffrorna mest för dess klass
(`aiPoang` i `ai.go`), men aldrig något som släcker facklan.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001:

| Mötesläge | Möttes | Dog | Föremål upp, av dem på sig | Bar för mycket |
| --- | --- | --- | --- | --- |
| Sällan | 17–22 % | 23–26 av 120 | 143–175, 113–137 | 3–14 av 120 |
| Ibland | 33–38 % | 15–20 av 120 | 136–161, 114–136 | 5–9 av 120 |
| Ofta | 47–60 % | 7–21 av 120 | 140–174, 111–137 | 4–9 av 120 |

Mötena ligger kvar vid målen. Färre dör än i steg 1 (112 av 720 mot 151),
och färre än innan föremålen (125): de hjälper, men inte så mycket att
striden blir lätt. Tjuven dog i 79 av 276 och Magikern i 23 av 225, så
Tjuven dör fortfarande oftast.
