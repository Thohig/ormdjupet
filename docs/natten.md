# Plan: vägarna upp och natten

Användaren valde den här riktningen 2026-11-30, bland förslagen om ett
annat mål än att gå hem med guld. Allt är byggt: vägarna upp i
`uppgangar.go` och natten i `natten.go`.

Två saker gör slutet på en vandring tråkigt i dag:

- **Vägen hem växer.** Den enda vägen upp är den egna ingången, och
  efter en timme eller två ligger den långt bort. Det sista man gör är
  att gå tillbaka genom det man redan har sett.
- **Vandringen tar aldrig slut av sig själv.** Den slutar först när båda
  har gått upp eller dött, så det finns ingen final, och inget som drar
  de två mot varandra på slutet.

Planen har två delar. **Vägarna upp** gör att man kan gå upp nära där man
är. **Natten** ger vandringen en längd och ett slut: djupet **dånar**,
och en **sista väg upp** öppnas mellan de två. Guldet man bär upp räknas
som förut, och väckelsen av den andra får en egen plan senare.

## 1. Vägarna upp

En **uppgång** är en ruta där man kan gå upp, som trappan på ingången.
Generatorn lägger ut dem i djupet, och sorten följer temat:

| Sort | Teman | Hur den ser ut |
| --- | --- | --- |
| **Den gamla trappan** | salarna, kryptorna | en smal trappa i sten som vindlar upp i taket |
| **Repet** | gruvan | ett rep som hänger ner i ett schakt, med en hink |
| **Rötterna** | grottorna, svampdjupet | tjocka rötter mot ett hål där det dagas svagt |

- **I datan** (`data/djupet.json`, `uppgangar`): chansen för en uppgång i
  en chunk efter avståndet från närmaste ingång, glesare längre bort; att
  två uppgångar aldrig ligger i grannchunkar; och sorten för varje tema.
  Ingen uppgång läggs i en ingångschunk eller i ett landmärke.
- **Hur tätt:** att två grannar aldrig båda har en uppgång gör att det
  blir högst ungefär en på nio chunks, även när varje chunk lottar en.
  Med chansen 0,9 från två chunks och 0,35 från fem blir det en på nio
  till tio, och den närmaste ligger sällan mer än två chunks bort.
- **Dagsljuset** ner genom en uppgång lyser upp rutorna runt den för
  sikten (`sken` i `uppgangar`), som skenet i `docs/miljoerna-b.md`.
- **Generatorn** lägger uppgången på golvet i ett rum eller en grotta,
  inte i en dörr eller korridor, så att allt i chunken hänger ihop som
  förut. Den byggs från fröet, så den behöver inte sparas i bilden.
- **Båda ingångarna** är uppgångar för båda. Man kan gå upp genom den
  andras trappa.
- **Gå upp** (`upp`) fungerar på alla uppgångar, och knappen visas där.
  Guldet och föremålen man bär upp räknas som förut.
- **Man måste ha sett den.** Det som syns:
  - **Kartan** har en figur för varje sort (`klient/src/dekor.ts`) och ett
    svagt ljus ovanifrån, så att uppgången syns i mörkret som skenet.
  - **Loggen** säger det första gången: ”Ett rep hänger ner ur mörkret.”
  - **Pergamentet** och **minikartan** har ett tecken för uppgångarna.
  - **Pilen hem** pekar mot den närmaste uppgång man har sett, inte mot
    ingången.
- **AI:n** vänder hem mot den närmaste uppgång den har sett, och
  facklorna räknas mot den. `langst_bort` och tecknet ”hem” räknas
  däremot från den egna ingången som förut: räknat från den närmaste
  uppgången gick AI:n allt längre bort i simuleringen (högst 758 rutor i
  stället för 257), dog ungefär dubbelt så ofta och mötte den andra mer
  sällan.
- **Krönikan** säger var man gick upp (”Gick upp längs rötterna i
  svampdjupet.”), och uppgången står på krönikans karta.

## 2. Natten

**Nattens längd** väljs på värdsidan: 30, 60 eller 90 minuter, eller
Ingen gräns (fråga 3). Natten börjar när man går ner, och räknas i takter,
så den står still under **pausen**.

### Under natten

- **Raderna från djupet** blir fler och närmare ju längre natten går, i
  loggen och i spelledarens loggbok. Vid halva natten: ”Något långt nere
  har vänt sig.” Vid tre fjärdedelar: ”Stenen är varm under handen.”
- **Det som återstår av natten** syns som en tunn båge runt minikartan,
  som sakta krymper, utan siffror (fråga 5).

### Dånet

`danet_minuter` före slutet (förslag 10) **dånar djupet**:

- Ett **stort kort** för båda, ett djupt ljud, och kameran skakar en
  stund. Inget säger vad som dånar; det är **djupets hemlighet** som
  rör sig ([stamningen.md](stamningen.md)).
- **Varelserna** blir oroliga: alla inom två chunks vaknar, och de går
  lite fortare (`danet_fart`, förslag 1,25).
- **Den sista vägen upp** öppnas: ett **ljusschakt**, en uppgång som
  bara finns efter dånet. Den ligger mitt på vägen mellan de två, på ett
  golv där båda kan gå (`vandring.go` hittar vägen). Om den ena är uppe
  eller död ligger den några chunks från den som är kvar. Båda ser den på
  minikartan och pergamentet direkt, och pilen pekar dit.
- De andra uppgångarna står kvar (fråga 6). Ljusschaktet är ett
  erbjudande att mötas en sista gång, inte ett tvång.
- **Går båda upp vid ljusschaktet** inom en minut från varandra, står
  ett stort kort för båda: ”Ni gick upp tillsammans.” Krönikan har det
  som en höjdpunkt mitt emellan.

### Gryningen

När natten är slut **gryr det**, och vandringen är slut:

- Den som fortfarande är nere **blir kvar i djupet** (fråga 4). Hen är
  inte död, men guldet och föremålen hen bär räknas inte. Kortet: ”Det
  gryr där uppe. Du blir kvar i djupet.”
- Krönikan byggs som när båda är uppe eller döda, med ”Blev kvar i
  djupet.” under hur det slutade.

### AI:n

- Före dånet vänder AI:n hem tidigare när natten är sen, efter
  personligheten: den försiktiga vid tre fjärdedelar, den giriga sist.
- Efter dånet går den mot ljusschaktet, om det inte ligger mycket
  längre bort än en uppgång den har sett. Den nyfikna går alltid till
  ljusschaktet, den försiktiga till det som är närmast.
- Har den mött den andra går den inte upp vid ljusschaktet förrän den
  andra är där, eller en minut har gått.

### Bilden

Nattens längd, takten då natten började, om djupet har dånat, var
ljusschaktet ligger och vem som har gått upp där sparas i bilden, så att
en omladdning inte flyttar ljusschaktet eller ger natten tillbaka.

### Hur det byggdes

- **Raderna under natten** står i `data/stamningen.json` (`natten`), med
  hur stor del av natten som har gått när de kommer. Det blev tre: vid en
  tredjedel, halva och tre fjärdedelar.
- **Dånet** kommer `danet_minuter` före slutet, men högst en tredjedel
  av natten in från slutet, så att en kort natt (`-natt 2`) också dånar.
- **Varelserna** blir oroliga: de går fortare och vandrar `danet_oro`
  gånger oftare. De vaknar redan inom två chunks, så dånet väcker inga
  fler.
- **Ljusschaktet** syns för båda på minikartan och pergamentet, och som
  en pelare av dagsljus på kartan också genom det okända. Det lyser upp
  `schakt_sken` rutor för sikten. Pilen hem pekar dit efter dånet.
- **AI:n** vänder hem när `natt_hem` av natten har gått, och alltid vid
  dånet; den som har flytt går inte ut igen då. Den går till
  ljusschaktet om det inte ligger mer än `schakt_omvag` gånger längre bort
  än den närmaste väg upp den har sett.
- **Kameran skakar** med CSS på kartan, inte i three.js, så att den
  platta kartan skakar på samma sätt.
- **Webbläsarprovet** provar inte natten än: det kör spelet i skalet, där
  `-natt` inte finns. Go-testerna och robotarna med `-natt 2` provar den.

## Ord

Orden läggs i CLAUDE.md när steget är byggt:

- **uppgången**: en ruta där man kan gå upp: den gamla trappan, repet,
  rötterna, ingångarna och ljusschaktet.
- **natten**: vandringens längd, vald på värdsidan.
- **dånet**: när djupet rör sig, en stund före slutet.
- **ljusschaktet** eller **den sista vägen upp**: uppgången som öppnas
  mellan de två vid dånet.
- **gryningen**: när natten är slut. Den som är nere blir kvar.

”Klockan” är redan en fälla, så natten har ingen klocka.

## Filer

| Fil | Vad |
| --- | --- |
| `data/djupet.json` | `uppgangar`: chanserna, avståndet och sorterna |
| `data/natten.json` | ny: längderna att välja, `danet_minuter`, `danet_fart`, när raderna kommer, hur nära varandra man går upp tillsammans |
| `data/stamningen.json` | raderna under natten |
| `data/spelarsidan.json`, `data/vardsidan.json`, `data/spelkort.json`, `data/kronikan.json` | texterna, korten och krönikans rader, också i `data/en/` |
| `djupet.go` | uppgångarna i chunkarna |
| `natten.go` | ny: natten, dånet, ljusschaktet och gryningen |
| `vandring.go`, `ai.go` | att gå upp på alla uppgångar, pilen hem och AI:n |
| `installningar.go`, `klient/src/vardsida.ts` | nattens längd |
| `klient/src/dekor.ts`, `karta3d.ts`, `minikartan.ts`, `pergamentet.ts` | figurerna, ljuset, tecknen, bågen och pilen |
| `kronika.go`, `klient/src/kronikan.ts` | var man gick upp, tillsammans, och kvar i djupet |

## Prova

- **Go-tester**: uppgångarna ligger på golv och aldrig i en ingångschunk,
  ett landmärke eller två grannar; allt i chunken hänger ihop; man kan gå
  upp på en uppgång och på den andras ingång; pilen hem tar den närmaste
  man har sett; natten står still i pausen; dånet kommer en gång och
  ljusschaktet ligger där båda kan gå; att gå upp tillsammans ger kortet
  och krönikans rad; gryningen gör den som är nere kvar; allt överlever
  bilden.
- **`-simulera`** mäter hur långt det är till den närmaste uppgången
  från där AI:n vänder hem, hur många som går upp tillsammans, hur många
  som blir kvar, och att mötena och dödsfallen inte har blivit sämre. En
  ny flagga `-natt 30` låter simuleringen gå med en natt.
- **`go run . -karta`** ritar uppgångarna.
- **Robotarna, webbläsarprovet** på båda språken och **mötesprovet**,
  eftersom krönikan och AI:n ändras. Webbläsarprovet får en kort natt
  (`-natt 2`) för att se dånet, ljusschaktet och gryningen.

En commit för vägarna upp, och en för natten.

## Frågor

1. **Hur tätt ska uppgångarna ligga?** *Förslag:* ungefär en på sex
   chunks nära ingångarna och en på tio längre bort, så att den närmaste
   sällan ligger mer än två chunks bort. Simuleringen visar det.
2. **Måste man ha sett en uppgång för att pilen ska visa den?**
   *Förslag:* ja. Det gör att utforskandet lönar sig.
3. **Vilka längder ska natten ha?** *Förslag:* 30, 60 och 90 minuter och
   Ingen gräns, med 60 som förval. Med Ingen gräns blir det inget dån.
4. **Vad händer med den som blir kvar?** *Förslag:* hen är inte död, men
   det hen bär räknas inte. Ett mildare alternativ är att hälften av
   guldet räknas.
5. **Ska man se hur mycket som återstår av natten?** *Förslag:* ja, men
   utan siffror: bågen runt minikartan och raderna från djupet.
6. **Ska de andra uppgångarna rasa vid dånet?** *Förslag:* nej. Det
   skulle tvinga fram mötet, men också straffa den som redan står vid en
   uppgång långt från den andra.
7. **Ska det ge något mer att gå upp tillsammans än kortet och
   krönikan?** *Förslag:* nej, inte nu. Guldet räknas som förut, och
   frågan om vad krönikan ska väga in tas med väckelsen.
