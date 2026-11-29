# Förslag: ryggsäcken och dockan

Ett förslag (användaren 2026-11-29), inte en plan än. Användaren vill ha
en ryggsäck i stil med Ultima Online, där det man hittar hamnar, och en
påklädningsdocka där föremål och kläder sätts på vandraren. Det bygger på
Föremål i [ideer.md](ideer.md) och i [forslag.md](forslag.md). Ormdjupet
tar idén, inte utseendet: inga bilder, namn eller ramar från Ultima
Online. Ryggsäcken och dockan ritas i spelets egen stil, som pergamentet
och spelkorten.

Det som är kvar från Ultima Online är känslan: en säck man öppnar och
ser i, där sakerna ligger huller om buller där man släppte dem, och en
docka man drar saker till. Det som är spelets eget är att allt sker i
realtid, mitt i mörkret, och att facklan också är ett föremål i handen.

## Ord

- **ryggsäcken**: det man bär, som ett fönster ovanpå kartan. Föremålen
  ligger fritt där man har släppt dem, och man flyttar dem genom att dra.
  Ersätter ”packningen” i dag.
- **föremålen** (`data/foremal.json`, `foremal.go`): allt man kan bära.
  Facklorna och guldet blir föremål i ryggsäcken.
- **dockan**: vandraren med det hen bär på sig, i ett eget fönster, med
  **platserna** runt om: huvudet, halsen, kroppen, manteln, händerna
  (vänster och höger), fingret, bältet och fötterna.
- **att ta på** och **att ta av**: att dra ett föremål från ryggsäcken
  till dockan och tillbaka.
- **tyngden**: varje föremål väger något. Över gränsen går man
  långsammare.

## Hur det känns att spela

1. Man öppnar en kista (F). I stället för att guldet bara räknas upp
   öppnas kistan som ett litet fönster bredvid ryggsäcken, med det som
   ligger i den. Man drar det man vill ha till ryggsäcken, eller trycker
   ”Ta allt”. Varelserna väntar inte under tiden.
2. Man öppnar ryggsäcken med **I** (eller knappen). Där ligger facklorna,
   guldet i en hög med ett tal på, och det man har hittat. Ett föremål man
   håller pekaren över, eller trycker på, visar ett litet spelkort med
   namnet, texten och siffrorna.
3. Man öppnar dockan med **P**. Vandraren står där i 3D, samma figur som
   på kartan (`vandrare` i `klient/src/modeller.ts`, som redan kan sätta
   föremål på kroppen). Man drar en hjälm till huvudet, och den syns
   genast både på dockan och på kartan, för en själv och för den andra.
4. **Facklan sitter i vänster hand.** Den man tänder (T) hamnar där. Ett
   vapen för två händer eller en sköld tar den platsen, och då lyser bara
   väggfacklorna. Det blir ett verkligt val i mörkret.
5. Det man inte vill ha drar man ut ur fönstret och släpper på golvet.
   Det ligger kvar som **lämnade saker** (spåren, [sparen.md](sparen.md)),
   så att den andra kan hitta det. Vid mötet kan man dra ett föremål till
   den andras figur och ge det.
6. Den som dör lämnar hela ryggsäcken, och det hen bar på sig, i högen.
   Den andra kan öppna den som en kista.

På telefonen går det inte att dra med precision i ett litet fönster.
Där är ryggsäcken och dockan ett blad som fyller nedre halvan av
skärmen, och ett tryck på ett föremål ger en meny: Ta på, Ta av, Släpp,
Ge.

## Föremålen

Varje föremål står i `data/foremal.json` och översätts i `data/en/`. Ett
föremål har id, namn, text, plats på dockan (eller ingen), tyngd, vilka
djup det hittas på (vikter som varelserna), och värden som läggs till
klassens, med samma namn som i `data/klasser.json`: `liv`, `kraft`,
`forsvar`, `syn_mot`, `avstand` och nya som `radie` (facklans ljus),
`brinntid` och `ljud` (hur långt ens steg hörs). Allt syns på kortet.

Några att börja med, för att visa bredden:

| Föremål | Plats | Gör |
| --- | --- | --- |
| Läderhuva | huvudet | +1 försvar |
| Järnhjälm | huvudet | +2 försvar, men ser en ruta kortare |
| Ringbrynja | kroppen | +2 försvar, tung, och stegen hörs längre |
| Mörk mantel | manteln | varelserna ser en två rutor senare |
| Kortsvärd | höger hand | +1 kraft |
| Stridsyxa | båda händerna | +3 kraft, ingen fackla i handen |
| Rund sköld | vänster hand | +2 försvar, ingen fackla i handen |
| Oljelykta | vänster hand | lyser som en fackla men brinner dubbelt så länge |
| Benamulett | halsen | ett liv till |
| Mjuka stövlar | fötterna | stegen hörs bara halva vägen |
| Kopparring | fingret | vilan går en fjärdedel fortare |

Det finns redan modeller för några små saker som hängs på kroppen (rep,
amulett, vaska, kompass, spegel, timglas och fler i `modeller.ts`). De kan
bli föremål direkt.

**Klasserna** får behålla sina roller. Föremål kan ha `klasser` som får
bära dem utan straff: Magikern slår svagare på avstånd i tung rustning,
och Tjuvens smygande försvinner i ringbrynja. Legoknekten bär allt men
hittar fortfarande bara halva guldet.

**Där de hittas:** i kistorna (som då har guld och ibland ett föremål),
hos varelserna som tappar dem, i den dödas hög och i det den andra har
lämnat. Fler och bättre längre bort, som varelserna.

## Tyngden

Ultima Online räknar både tyngd och antal. Här föreslår jag bara tyngd:
upp till en gräns går man som vanligt, och över den tar varje steg längre
tid (`LangsamTill` finns redan för fällorna). Ingen hård gräns som säger
nej, utan ett val: bär man ringbrynjan hem, eller springer man? Gränsen
och tyngderna står i `data/foremal.json`.

## Hur det byggs

**Servern** äger allt, som förut: ryggsäcken och dockan ligger i
`vandrare` och sparas i bilden. Nya önskemål:

- `p:id,x,y` flytta i ryggsäcken (bara läget, för att det ska se ut som
  man lämnade det),
- `pa:id` och `av:id` ta på och av,
- `s:id` släppa på golvet, `ge:id` ge till den andra bredvid,
- `k:id` ta ur en öppen kista eller hög, `k:alla` ta allt.

Dockans värden läggs ihop med klassens där spelet i dag läser
`klass.varde(...)`, så att striden, sikten och smygandet inte behöver
veta var värdet kom ifrån. Den andra får veta vad man bär på sig, för att
figuren ska se rätt ut, men inte vad som ligger i ryggsäcken.

**Sidan** får två fönster (`klient/src/ryggsacken.ts`,
`klient/src/dockan.ts`) som går att flytta och stänga, ovanpå kartan som
pergamentet. Föremålens bilder ritas i kod som motiven på korten
(`kortbilder.ts`), och dockan är en liten three.js-scen med figuren.

**AI:n** tar det den hittar efter personligheten (den giriga tar allt,
den försiktiga lämnar det tunga), tar på sig det som höjer siffrorna mest
för dess klass, och ger den andra något vid mötet ibland.

**Krönikan** visar vad var och en bar upp, och spelkorten får ett kort
när man hittar något.

## Stegen

1. **Ryggsäcken och föremålen:** `data/foremal.json`, föremål i kistorna
   och hos varelserna, kistan som ett fönster, ryggsäcken med facklorna
   och guldet som föremål, tyngden, släppa på golvet. Inga platser på
   kroppen än.
2. **Dockan:** platserna, att ta på och av, värdena i striden och sikten,
   facklan i handen, figuren på dockan och på kartan.
3. **Mellan de två:** att ge vid mötet, den dödas hög som en kista, AI:n
   och krönikan.

Varje steg får en egen plan i `docs/` när förslaget är godkänt, och
simuleringen får mäta att föremålen inte gör striden för lätt eller
mötena mer sällsynta.

## Frågor

1. **Fritt eller rutor?** I Ultima Online ligger sakerna fritt i säcken.
   *Förslag:* fritt på datorn, och en lista på telefonen.
2. **Tyngd eller antal?** *Förslag:* bara tyngd, och långsammare över
   gränsen i stället för stopp.
3. **Facklan i handen:** ska facklan bli ett föremål i vänster hand, så
   att en sköld eller ett tvåhandsvapen betyder mörker? *Förslag:* ja.
4. **Ska man se det den andra bär?** *Förslag:* ja, på figuren, men
   inte vad som ligger i hens ryggsäck förrän man möts.
5. **Hur många föremål i början?** *Förslag:* omkring tjugo, med alla
   platser representerade, och förbannade föremål och föremål med två
   sidor ([ideer.md](ideer.md)) senare.
6. **Ordningen:** före eller efter att mötena i [losa-tradar.md](losa-tradar.md)
   är klara? Föremålen ändrar striden, så siffrorna där behöver mätas om.
