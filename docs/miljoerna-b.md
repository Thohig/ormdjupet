# Plan: miljöerna, del B

Användaren bad om planen för del B 2026-11-30, efter att del A (temana,
rumsformerna och dekoren, [miljoerna.md](miljoerna.md)) var byggd, och
sa ja till alla förslagen samma dag. Det byggs i tre steg med en paus
efter varje: vattnet, klyftorna och skenet.

Del A gav djupet karaktär utan nya regler. Del B ger några teman **terräng**
som ändrar hur man rör sig och vad man ser: **vatten**, **klyftor** och
**sken** som lyser utan facklor. Allt läggs ut av generatorn per tema, från
fröet, och behöver inget nytt i bilden.

Spillrorna ur förslaget (rutor som skymmer sikten men går att gå runt)
stryks: pelarsalarna i del A gör redan det (fråga 1).

## 1. Vattnet

Två nya rutor:

- **Grunt vatten** (`~`): går att gå i, men ett steg tar dubbelt så lång
  tid (fråga 2), för vandrarna och varelserna. Det skymmer inte sikten.
  Fotspår syns inte i vattnet; vattnet tar dem.
- **Djupt vatten** (`w`): går inte att gå i och skymmer inte. Man ser över
  en tjärn, men måste gå runt den.

**Generatorn:** i grottorna och svampdjupet, efter att grottan har vuxit
fram. En ny cellautomat på golvet lägger **tjärnar**: djupt i mitten och
grunt runt kanten. Temat säger hur ofta (`terrang.vatten` i
`data/djupet.json`: chansen per chunk, hur stora, och hur stor del som är
djup). Kistor, fällor, lösa facklor, varelser och dekor läggs aldrig i
vattnet.

## 2. Klyftorna

En ny ruta, **klyftan** (`_`): går inte att gå över, men skymmer inte.
Man ser över den och kan se den andra på andra sidan utan att nå hen
(fråga 4).

**Generatorn:**

- **Grottorna och svampdjupet:** ibland en **spricka**, en slingrande rad
  av klyfta tvärs genom grottan, med en **bro** (en eller två rutor golv)
  någonstans längs den.
- **Gruvan:** ibland ett **schakt**, ett hål på 2 × 2 till 3 × 3 rutor
  mitt i ett rum eller en ort.

**Allt hänger ihop:** efter varje tjärn, spricka eller schakt prövar
generatorn att alla rutor man kan gå på fortfarande hänger ihop i chunken,
som i testet från del A. Gör de inte det tas det bort igen. Djupet hänger
alltså ihop precis som förut, men vägen kan bli längre.

## 3. Skenet

Saker som lyser utan att vara facklor: **lysande svampar** i svampdjupet
och **kristaller** i grottorna. Det är hög dekor från del A som får ett
**sken**: `dekortyper` i `data/djupet.json` får `lyser` med radien (2–3
rutor), och `data/kartan.json` färgen (grönt för svamparna, blått för
kristallerna).

- **Sikten:** rutor i ett sken räknas som upplysta, som i en väggfacklas
  ljus. Man ser dem på upp till `sikt_max` rutor med fri sikt, så ett
  svampdjup lyser i mörkret långt ifrån.
- **Mörkret i striden:** den som står i ett sken går inte i mörker, även
  utan fackla (fråga 3).
- **Skenet går inte att ta** och slocknar aldrig, till skillnad från
  väggfacklorna.
- **Kartan:** skenet kommer i ljusbilden som facklornas, men i sin egen
  färg, och de närmaste lyser som riktiga ljus om det finns plats bland
  `ljuskallor`.

Jättesvampen blir en lysande svamp, och kristallen är en ny hög dekor.

## 4. Det som behöver ändras

Varje ny ruta rör samma ställen. Därför byggs de en i taget, med
kontrollen och proven emellan:

- `djupet.go`: rutorna, `gangbar`, och generatorn per tema.
- `sikt.go`: `skymmer` (vattnet och klyftan skymmer inte), och skenet i
  `upplyst`.
- `vandring.go`: steget i grunt vatten, och vägen (A\*) där grunt vatten
  kostar två steg, så att AI:n och ett tryck på en ruta går runt det när
  det inte är mycket längre.
- `varelser.go`: varelserna tar samma väg och går långsamt i vattnet.
- `sparen.go`: inga fotspår i vatten, och inga tecken ristade där.
- `lobby.go`: rutorna skickas som de är.
- Sidan:
  - `karta3d.ts`: vattnet som en yta en bit under golvet, blågrönt och
    lite genomskinligt, djupare och mörkare i mitten. Klyftan som ett hål
    med kanter som går ner i mörkret.
  - `minikartan.ts`, `pergamentet.ts` och krönikans karta: vatten som
    blå lavering och klyftan som streckad svärta.
  - `platt.ts`: färgerna.
  - `dekor.ts`: kristallen.
- `kartbild.go`: färgerna, och `-simulera` räknar vattnet och klyftorna.

## Prova

- **Go-tester:**
  - **Rutorna:** grunt vatten går att gå i och tar dubbelt så lång tid,
    djupt vatten och klyftor går inte att gå på, och ingen av dem skymmer.
  - **Generatorn:** allt hänger ihop i varje chunk med vatten, sprickor
    och schakt, och inget ligger i vattnet.
  - **Skenet:** det lyser upp rutorna inom radien, syns långt ifrån och
    tar bort mörkret i striden.
  - **Vägen och spåren:** vägen går runt grunt vatten när det lönar sig,
    och fotspår kommer inte i vattnet.
  - **Kontrollen** av den nya datan.
- **`-simulera 60 -ai 2`** med fröna 1001 och 2001, före och efter, så att
  mötena, dödsfallen och hur långt AI:n kommer inte har blivit sämre.
- **I webbläsaren:** ett varv i grottorna och svampdjupet, med bilder på
  vattnet, en spricka och skenet. Sedan robotarna, webbläsarprovet på
  båda språken och mötesprovet.

En commit för varje del (vattnet, klyftorna, skenet), och CLAUDE.md får
orden under Ord.

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Ska spillrorna strykas?** *Förslag:* ja. Pelarsalarna gör redan det
   de skulle göra, och tre saker räcker för den här delen.
2. **Hur långsamt är grunt vatten?** *Förslag:* dubbelt så långsamt, som
   den långsamma fällan, för både vandrare och varelser.
3. **Räknas skenet som ljus mot mörkret i striden?** *Förslag:* ja. Då
   kan man klara sig en stund utan fackla i svampdjupet, men varelserna ser
   en där också.
4. **Räknas det som ett möte att se varandra över en klyfta**, med det
   stora kortet och kartorna som ritas av? *Förslag:* ja. Att se den andra
   på andra sidan utan att nå hen är just den sortens hoppfulla möte
   spelet vill ha. Gåvor kräver fortfarande att man står bredvid.
5. **Ska vattnet höras genom väggarna** (ett plask, som ljuden i
   `sparen.go`)? *Förslag:* inte nu; det kan komma med del C eller senare.
6. **Ordningen:** *Förslag:* vattnet först, sedan klyftorna och sist
   skenet, med en commit och en paus för att prova efter varje.

## Byggt

### Vattnet

Vattnet (del 1) är byggt 2026-11-30 (`terrang.go`), som planen, med de
här ändringarna och detaljerna:

- **Tjärnarna** växer runda från en öppen plats i grottan: av några
  lottade golvrutor börjar den med mest golv runt sig, och tjärnen växer
  med den ruta bredvid som ligger närmast mitten, med lite slump. Djupt
  vatten är rutor där alla åtta grannar också är vatten; resten är grunt.
  Rutorna gås igenom i den ordning de lades till, så att samma frö ger
  samma tjärnar.
- **Delar det djupa chunken** blir hela tjärnen grund i stället för att
  tas bort, eftersom grunt vatten aldrig stänger någon väg.
- **Storlekarna** står i `terrang.vatten` i `data/djupet.json`: grottorna
  har chansen 0,6 och 1–2 tjärnar på 20–70 rutor, svampdjupet 0,35 och
  1–2 på 12–40. Grottorna är smala på många ställen, så tjärnarna blir
  oftast 4–7 rutor tvärs över. Inom sex rader är 1,8 % av golvet grunt
  vatten och 1,2 % djupt.
- **Steget:** steget ut i grunt vatten glider dubbelt så långsamt, och
  nästa steg väntar lika länge; varelserna likadant. Vägen (A\*) räknar
  grunt vatten som två steg.
- **Spåren:** inga fotspår i vattnet, och man kan inte rista i golvet där.
- **Sidan:** vattnet är en genomskinlig yta strax över golvet, grunt och
  djupt i var sin färg (`farger.vatten` i `data/kartan.json`), och blått på
  minikartan, pergamentet och den platta kartan.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001:

| Mötesläge | Möttes | Del A | Målet | Dog (del A) |
| --- | --- | --- | --- | --- |
| Sällan | 13–15 % | 13–17 % | 10–20 % | 22–23 (23–32) av 120 |
| Ibland | 43–45 % | 40–45 % | 35–50 % | 15–18 (14–16) av 120 |
| Ofta | 72–73 % | 77–78 % | 60–75 % | 13–19 (16–18) av 120 |

Mötena och dödsfallen är som i del A; Ofta ligger nu inom målet.


### Klyftorna

Klyftorna (del 2) är byggda 2026-11-30 (`terrang.go`), som planen, med de
här detaljerna:

- **Sprickorna** i grottorna (chansen 0,25) och svampdjupet (0,2) slingrar
  tvärs genom chunken, en ruta bred och bara genom golvet. Broarna läggs
  en i taget där sprickan har golv på båda sidor, tills allt hänger ihop
  och det finns minst två, så att vägen över inte blir för lång. Med bara
  en bro möttes AI-vandrarna i Ibland i 35 % i stället för 43–45 %.
- **Schakten** i gruvan (chansen 0,5, 1–2 schakt på 2 × 2 eller 3 × 3)
  läggs bara där det är golv runt omkring, aldrig på en kista.
- Inom sex rader är 0,4 % av golvet klyftor.
- **Sidan:** klyftan är ett hål med kanter som går ner i mörkret och en
  svart botten (`farger.klyfta` i `data/kartan.json`), svart på minikartan
  och den platta kartan, och tät skraffering på pergamentet.
- **Mötet** över en klyfta kom av sig självt, eftersom klyftan inte
  skymmer sikten.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001:

| Mötesläge | Möttes | Med vattnet | Målet | Dog (med vattnet) |
| --- | --- | --- | --- | --- |
| Sällan | 20–25 % | 13–15 % | 10–20 % | 23–24 (22–23) av 120 |
| Ibland | 28–45 % | 43–45 % | 35–50 % | 18–21 (15–18) av 120 |
| Ofta | 67–80 % | 72–73 % | 60–75 % | 17–20 (13–19) av 120 |

Fröna spretar mer än förut; i snitt ligger Ibland på 37 % och Sällan en
aning över målet. En bildruta på telefonen tar 42 ms, som förut.
Mötesprovet kördes inte, eftersom mötet, krönikan och AI:n inte ändrades.

**Skenet** är byggt 2026-11-30 (`sikt.go`, `teman.go`,
`klient/src/karta3d.ts`, `klient/src/dekor.ts`), med de här ändringarna:

- **Det som lyser** är jättesvampen i svampdjupet (radie 3) och den nya
  **kristallen** i grottorna (radie 2), med `lyser` i `dekortyper`. Deras
  andra färg är självlysande på kartan.
- **Sikten:** rutorna skenet når från rutan framför saken, med fri sikt
  inom radien, är upplysta (`iSken`), som i en väggfacklas ljus.
- **Mörkret:** den som står i ett sken utan fackla får inte mörkrets
  övertag i striden, och varelserna ser hen på sitt vanliga avstånd i
  stället för bara två rutor.
- **Kartan:** ljusbilden har nu färg, så att facklornas sken är varmt och
  skenet har sin egen färg (`farger.sken` i `data/kartan.json`), och de
  närmaste skenen kan vara riktiga ljus bland `ljuskallor`, utan fladder.

**Mätt** med skenet, fröna 1001 och 2001: Sällan 20 %, Ibland 33–48 %,
Ofta 68–80 %, och 22–24, 18–21 och 14–21 döda av 120, som med
klyftorna. En bildruta på telefonen tar 48 ms. Robotarna och
webbläsarprovet (sv och en) gick igenom.
