# Provspelet: önskemålen, skärmen och svaren

Det som provspelet 2026-11-30 hittade, och hur det rättas. Jag spelade
som Magikern mot den giriga AI:n (`-ai 1`, fröet 310562672) på en dator
och i telefonstorlek, och körde kontrollen, webbläsarprovet och
mötesprovet på båda språken och `-simulera 200 -ai 2 -fro 1`. Alla prov
gick igenom; det här syntes bara när man spelade.

Delarna byggs i ordning, med en commit för var och en. Del 1 rör grunden
och är viktigast. Del 5 ändrar bara siffror i `data/` och byggs sist.

## 1. Önskemålen som försvinner

**Vad som händer.** Takten sparar ett önskemål per plats
(`o.onskan[p.Nr] = onskan` i `grund/takt.go`), och kommer två mellan två
takter skriver det andra över det första. Två fel följer:

- **Ett kort tryck på en piltangent ger inget steg.** Tangenten skickar
  `g:s` när den trycks och `sta` när den släpps. Släpps den inom en
  tiondels sekund ser takten bara `sta`. Med tryck på 30 ms kom
  vandraren bara en bit av fyra steg.
- **Vandraren går vidare av sig själv.** Den som släpper piltangenten och
  direkt trycker F skickar `sta` och `ta`. Takten ser bara `ta`, som inte
  rör `v.Hall`, och vandraren går vidare åt samma håll till muren utan att
  någon tangent hålls. Det syntes i webbläsaren.

Samma sak kan hända med alla önskemål som kommer tätt: ett tecken och ett
steg, Ta allt och ett tryck på kartan, och så vidare.

**Grunden: en kö per plats.** `omgang.onskan` blir `map[int][]string`,
och `valjOnskan` lägger önskemålet sist i platsens kö i stället för att
skriva över. AI:ns önskemål läggs sist på samma sätt. Kön töms varje
takt. Högst `onskemal_per_takt` (8, i `data/takt.json`) behålls per plats
och takt; kommer fler släpps de äldsta, så att en sida som skickar för
mycket inte kan sakta ner takten. `Spel.Takt` får `map[int][]string`, och
grundens provspel (`grund/provspel_test.go`) följer med. Grunden vet
fortfarande inget om vad önskemålen betyder.

**Spelet: i ordning.** `lobby.Takt` går igenom platsens önskemål i den
ordning de kom, precis som i dag för ett, och sedan tar vandraren sitt
steg. `sta` och sedan `ta` stannar alltså och tar facklan.

**Ett tryck är ett steg.** En kö räcker inte för det korta trycket:
`g:s` och `sta` i samma takt gör att vandraren stannar innan steget tas.
Vandraren får därför `Minst`, hållet från det senaste `g:`. Det töms när
ett steg åt det hållet har tagits, och av `m:`, `a:` och `upp`, men inte
av `sta`. Står vandraren still med `Minst` kvar tar den ett steg åt det
hållet, och går det inte (en mur, en varelse) töms det. Ett tryck ger
alltså alltid ett steg, och den som håller tangenten stannar när den
släpps, som förut. `Minst` sparas i bilden med vandraren.

**Prova.** Go-tester för kön (två önskemål i samma takt kommer båda
fram, i ordning, och fler än gränsen släpps), för `g:` och `sta` i samma
takt (ett steg), för `sta` och `ta` (vandraren står still efteråt) och
för ett tryck mot en mur (inget steg, `Minst` tömt).
`TestSammaFroSammaVandring` ska fortfarande gå igenom. Robotarna får ett
kort tryck och kontrollerar att pricken flyttar sig en ruta.

## 2. Skärmen på telefonen och raden med knappar

**Vad som händer.**

- På en smal skärm (under 700 px) flyttas loggen upp till `top: 40px`,
  rakt över hjärtana och guldet, som står på `top: 36px`. Det syns på
  webbläsarprovets iPhone 13 och i 375 px.
- Hjälptexten (`.styrning`) står fast 72 px från botten. När raden med
  knappar blir högre, med två rader per knapp på telefonen eller med
  texten bredvid Gå upp på datorn, hamnar texten under knapparna. På
  telefonen ligger den också under minikartan.
- Hos spelledaren på telefonen går ”0 i packningen” in under knappen
  Värdsidan.
- Inuti `@media (max-width: 700px)` i `klient/src/stil.css` står
  `.facklan` och `.status` en gång till, kopierade dit av misstag.

**Rättelsen.**

- **Toppen blir en kolumn.** Facklan, hjärtana och guldet och, på
  telefonen, loggens rader står i en flexkolumn uppe till vänster, så att
  loggen alltid hamnar under hjärtana, hur många rader de än blir.
- **Botten blir en kolumn.** Hjälptexten och raden med knappar står i en
  gemensam flexkolumn nere i mitten, så att texten alltid hamnar ovanför
  knapparna. På telefonen slutar den till vänster om minikartan.
- **Toppens kolumn slutar före Värdsidan** och zoomknapparna.
- **Tangenterna i knapparna, (R), (I) och (P), visas inte när pekaren är
  ett finger** (`pointer: coarse`). Då får knapparna plats på en rad.
- Dubbletterna i media-blocket tas bort.

**Hjälptexten tonar bort** (fråga 2): den står kvar tills vandraren har
tagit tio steg, och tonar sedan bort. En liten knapp **?** bredvid
zoomknapparna visar den igen. Valet sparas inte; varje vandring börjar
med texten.

**Prova.** Webbläsarprovet får en ny kontroll: i varje fas jämförs
rutorna för facklan, hjärtana, loggen, hjälptexten, knappraden,
minikartan och Värdsidan, och två som överlappar är ett fynd. Den hade
hittat felen ovan. Provet körs på båda språken, eftersom engelskan ger
andra radlängder.

## 3. Svar när inget händer

**Vad som händer.** Ett tryck på en mur gör ingenting. I en smal korridor
snett ovanifrån träffar man lätt murens krön i stället för golvet, och
då svarar spelet inte alls. F utan något att ta, och U utan att stå på
ingången, gör heller ingenting och säger inte varför.

**Rättelsen.**

- **Ett tryck på en mur går till närmaste golvruta.** Klienten letar runt
  rutan efter den närmaste ruta man kan gå på inom två rutor och skickar
  den i stället. Kartan i klienten vet redan vilka rutor som är golv, så
  inget nytt behöver skickas.
- **En kort rad när F eller U inte gör något.** F: ”Här finns inget att
  ta.” U: ”Du kan bara gå upp på din egen ingång.” och pilen hem på
  minikartan blinkar en gång. Raderna står bara i den egna loggen, högst
  en gång var femte sekund, och finns på båda språken.

**Prova.** Webbläsarprovet trycker på en mur intill vandraren och ser att
den flyttar sig.

## 4. Reläet

`wss://relay.snort.social` svarade inte i något av proven. Det tas bort
ur `data/natet.json`, och ett annat relä som svarar läggs till efter
webbläsarprovet.

## 5. Tjuven och AI:n som ger upp

**Vad simuleringen visar** (200 vandringar per läge, fröet 1):

| Mötesläge | Tjuven dog | Legoknekten dog | Magikern dog | Vände hem för flykt |
| --- | --- | --- | --- | --- |
| Sällan | 54 av 157 | 5 av 121 | 24 av 122 | 399 av 613 |
| Ibland | 38 av 157 | 4 av 121 | 15 av 122 | 312 av 593 |
| Ofta | 33 av 157 | 1 av 121 | 6 av 122 | 287 av 571 |

I provspelet gick den giriga AI:n, en Tjuv med fyra liv, upp efter 3:12
med 0 guld. Med `fly_vid` 0,55 flyr den när den har två liv kvar, och
efter den andra flykten (`ut_igen` 1) går den upp. För den som spelar
ensam ser det ut som att kamraten bara försvinner.

**Förslag, bara siffror i `data/`:**

- `ut_igen` 1 → 3, så att AI:n går ut igen så länge facklorna räcker.
- Den girigas `fly_vid` 0,55 → 0,3, så att den flyr vid ett liv i stället
  för två.
- Tjuven: `syn_mot` −2 → −3, så att varelserna ser henne ännu
  senare och hon oftare kommer förbi utan strid.

Siffrorna väljs med `-simulera 200 -ai 2`, med målet att Tjuven dör högst
dubbelt så ofta som Magikern och att den giriga AI:n sällan går upp utan
guld före fyra minuter. Mötena får inte bli färre än i tabellen i
[losa-tradar.md](losa-tradar.md).

## Prova allt

Efter varje del: `verktyg/kontroll.sh`, robotarna och webbläsarprovet på
båda språken. Efter del 1 också mötesprovet, eftersom takten ändras.
Del 5 mäts med simuleringen före och efter, och tabellen ovan
uppdateras.

## Byggt

**Del 1.** Grunden har en kö per plats (`koa` i `grund/takt.go`), högst
`onskemal_per_takt` (8) i `data/takt.json`, och bilden har version 3.
`lobby.Takt` går igenom kön i ordning. Vandraren har `Minst`, som töms i
`stega` när steget har tagits eller inte gick att ta. Testerna
`TestOnskemalenKommerIOrdning`, `TestKonHallerGransen`,
`TestEttKortTryckArEttSteg`, `TestStaOchTaStannar` och
`TestEttKortTryckMotMuren` går igenom, och robotarna gör korta tryck och
ser att de ger högst ett steg. Kontrollen, robotarna och mötesprovet gav
inga fynd.

**Del 2.** Toppen (`#toppen`) och botten (`#botten`) är kolumner, och
`spelarsida.ts` mäter deras höjd och knappradens till `--toppen`,
`--botten` och `--kartrad`. Loggen står ovanför botten på datorn och
under toppen på telefonen, och minikartan och spelkorten står ovanför
knappraden på telefonen. Knapparnas texter sätts i `spelarsida.ts`, utan
tangenten när pekaren är ett finger. Hjälptexten räknar stegen och tonar
bort efter tio, och knappen ? visar och döljer den. Webbläsarprovet
kontrollerar att facklan, hjärtana, loggen, hjälptexten, knapparna,
minikartan, zoomknapparna och Värdsidan inte ligger på varandra; med den
gamla platsen för loggen och hjälptexten hittar kontrollen tre överlapp,
och med den nya inga, på båda språken.

**Del 3.** Ett tryck på en mur går inte till den närmaste golvrutan
inom två rutor, som planen sa, utan tillbaka mot kameran till den första
golvrutan, högst fyra rutor (`TRYCK_TILLBAKA` i `karta3d.ts`). Ett tryck
på muren träffar nämligen golvet bakom den, och den närmaste golvrutan
kunde ligga på andra sidan muren. F utan något att ta och U utanför
ingången ger raderna `logg_inget_att_ta` och `logg_inte_ingangen` i den
egna loggen, högst en gång var `svar_sekunder` (5, `data/takt.json`), och
U utanför ingången får minikartans kant att lysa upp en gång.
`TestSvarNarIngetHander` provar raderna, och webbläsarprovet trycker på en
mur nära telefonens vandrare och ser att den går till golvet framför.

**Del 4.** `wss://relay.snort.social` är utbytt mot `wss://relay.primal.net`,
som svarade på en förfrågan på under en sekund. Webbläsarprovet har inga
anmärkningar om reläerna på något av språken.

**Del 5, delvis.** Tre varianter mättes med `-simulera 120 -ai 2 -fro 1`
(`-data` med en kopia av datamappen), efter en första mätning med alla
tre förslagen och 200 vandringar:

| Variant | Möttes (Sällan, Ibland, Ofta) | Tjuven dog | Magikern dog |
| --- | --- | --- | --- |
| Förut (200) | 14 %, 47 %, 78 % | 34 %, 24 %, 21 % | 20 %, 12 %, 5 % |
| Alla tre förslagen (200) | 23 %, 56 %, 77 % | 37 %, 27 %, 29 % | 21 %, 11 %, 11 % |
| A: `ut_igen` 3, `syn_mot` −3 | 22 %, 53 %, 78 % | 40 %, 24 %, 24 % | 23 %, 12 %, 9 % |
| B: A och Tjuven ett liv till | 24 %, 55 %, 80 % | 23 %, 16 %, 14 % | 24 %, 18 %, 12 % |
| C: A och `syn_mot` −4 | 23 %, 52 %, 82 % | 37 %, 15 %, 21 % | 27 %, 15 %, 11 % |

Den girigas `fly_vid` 0,3 gjorde att fler dog, eftersom den giriga oftast
väljer Tjuven, så den står kvar på 0,55. Variant A är byggd: AI:n går ut
igen upp till tre gånger efter en flykt, och mötena blir fler i Sällan och
Ibland. Tjuven dör ändå inte mindre. Bara B når målet, men med ett liv
till har Tjuven lika många liv som Legoknekten, vars styrka är ”Ett liv
extra”. Det ändrar klassernas roller och byggdes inte. Användaren valde i stället
undanflykten och hugget i ryggen ([tjuven.md](tjuven.md)).

## Frågor

Besvarade av användaren 2026-11-30, som godkände planen:

1. **Ett tryck är ett steg** (del 1): ja.
2. **Hjälptexten** (del 2): tonar bort efter tio steg, med en ?-knapp.
3. **Raderna när inget händer** (del 3): i loggen.
4. **Del 5**: byggs nu, sist och i en egen commit.
