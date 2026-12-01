# Plan: det andra provspelet

Jag provspelade 2026-12-01 på användarens begäran: två vandringar med
AI-kamraten i webbläsaren, som Tjuven och som Magikern, på datorns och
telefonens bredd, och `-simulera 60 -ai 2 -natt 30` i alla tre
mötesläget. Det här är de tre fel jag hittade och hur jag tänker rätta
dem. Förslagen som inte är fel står sist och byggs inte nu. Användaren
sa ja till planen samma dag, och allt är byggt.

## Hur det blev

- **1:** som planen sa. Webbläsarprovet kör spelledarens dator med
  `deviceScaleFactor: 2`.
- **2:** testet `TestVagenGarRuntFallanManUpptacker` föll före
  rättelsen och går igenom efter. Provet av samma frö (fröna 7, 23 och
  101) gav samma vandring överallt.
- **3:** spelarsidan hade redan klassen `dockan-oppen` på `body`, för
  telefonen. Pergamentet fick `pergamentet-oppen`, och loggen döljs med
  båda på alla skärmar. Ryggsäcken och kistans fönster krockar inte med
  loggen på telefonen heller, så de fick inget.

## 1. Minikartan är en halv cirkel på en Retina-skärm

**Det som syns:** på en dator med `devicePixelRatio` 2 visar minikartan
bara det som ligger norr om vandraren, och vandraren står i nederkanten
av fältet. Bågen för natten syns bara till hälften.

**Orsaken:** `rita()` i `klient/src/minikartan.ts` sätter canvasens
storlek bara när bredden är fel. Sidan är 150 punkter, och 150 × 2 = 300
är just den bredd en canvas har från början. Då sätts varken höjden (som
blir 150) eller storleken i CSS, och fältet ritas i en ruta på 300 × 150.
På telefonen blir det rätt (104 × 2 = 208), och den som har haft fönstret
smalt en gång får också rätt storlek. Webbläsarprovet kör med
`deviceScaleFactor` 1 och märker det inte.

**Rättelsen:**

- Minikartan sätter storleken när bredden *eller* höjden är fel, och
  alltid storleken i CSS första gången.
- Samma kontroll av bara bredden finns i `klient/src/dockan.ts`
  (figuren) och `klient/src/stamning.ts` (facklans sken). De kontrollerar
  också höjden, som `platt.ts`, `pergamentet.ts` och `lobbyscen.ts`
  redan gör.
- Webbläsarprovet (`verktyg/webbprov.mjs`) öppnar spelledarens sida med
  `deviceScaleFactor: 2` och kontrollerar nere att minikartan är lika
  hög som bred, både i canvasen och på skärmen. Telefonen får stå kvar
  som den är, så att båda storlekarna provas.

## 2. Vandraren går på en fälla hen just har upptäckt

**Det som syns:** den som har tryckt på en ruta långt bort, eller en
AI-vandrare på väg någonstans, går rakt på en gömd fälla som har dykt upp
framför hen. Det drabbar Tjuven mest, som ser gömda fällor två rutor bort.
Min Tjuv gick på två fällor under den första vandringen.

**Orsaken:** `nastaRuta` i `vandring.go` räknar ut vägen runt de fällor
vandraren känner till en gång, och använder den sedan så länge den håller.
När `upptacka` i `fallor.go` lägger till en fälla i `v.Kanda` glöms inte
vägen, så vandraren fortsätter genom fällan. `TestVagenGarRuntKandaFallor`
märker det inte, eftersom fällan är känd innan vandraren väljer målet.

**Rättelsen:** `upptacka` glömmer vägen (`v.vag = nil`) när en ny fälla
blir känd, så att nästa steg söker en ny väg runt den. Målet står kvar.
Att gå med piltangenterna ändras inte: där väljer man själv varje steg.

**Provet:** ett nytt test i `fallor_test.go`, där vandraren först får
målet och fällan upptäcks på vägen dit, efter att vägen är uträknad.
Vandraren ska komma fram utan att fällan slår till. Provet av samma frö
(`verktyg/froprov.mjs`) körs efteråt, eftersom AI:n går andra vägar.

## 3. Loggen ligger ovanpå pergamentet och dockan

**Det som syns:** med pergamentet öppet står loggens vita rader över
papperet och går knappt att läsa, och med dockan öppen täcker loggen
dockans nedersta rad (fingret, bältet och fötterna).

**Orsaken:** `#loggen` ligger utanför `#vandringen` med `z-index: 3`,
medan `#vandringen` har `z-index: 1`. Allt i vandringen, också
pergamentet (`z-index: 6`) och dockan, hamnar därför under loggen.

**Rättelsen:** spelarsidan sätter en klass på `body` när pergamentet eller
dockan är öppen, och loggen döljs då (`visibility: hidden`, så att
höjderna som mäts till `--loggen` står kvar). Ryggsäcken och kistans
fönster står till höger och krockar inte med loggen på datorn; på
telefonen kontrollerar jag dem och lägger till dem om de gör det.
Webbläsarprovet öppnar pergamentet och dockan och ser att loggen inte
syns ovanpå dem.

## Proven

Efter rättelserna kör jag `verktyg/kontroll.sh`, robotarna,
webbläsarprovet på båda språken och provet av samma frö (för 2).
Ingen text ändras, så inget behöver översättas.

## Inte med nu

Det här hittade provspelet också. Det är förslag och inte fel, och varje
del behöver en egen plan om användaren vill ha den:

- **Väckelsen med AI-kamraten.** När AI:n var långt bort visste den inget
  om lågan, gick vidare och gick upp medan lågan brann. Irrblosset hade
  inget att göra och visste inte var lågbäraren var. Simuleringen gav
  2–3 väckta av 6–25 lågor. AI:n kunde gå mot kroppen när den får kortet
  Lågan, låta bli att gå upp medan lågan brinner, och irrblosset kunde se
  åt vilket håll lågbäraren är.
- **Tjuven dör fortfarande oftast:** 18 av 48 mot Legoknektens 2 av 37 i
  Sällan, 6 mot 2 i Ibland och 5 mot 0 i Ofta. Rättelse 2 kan ändra det
  lite, eftersom fällorna drabbar Tjuven mest.
- **Det som nästan aldrig händer:** på 180 vandringar gick de upp
  tillsammans 0 gånger, skålen delades 0–1 gånger och medaljongen blev
  hel 0–1 gånger. Ingen blev kvar när det grydde, eftersom AI:n går hem
  efter ungefär tio minuter.
- **Knapparna i botten flyttar sig** när Sätt upp en fackla eller Lägg en
  fackla kommer och går, så att man kan trycka på fel knapp medan man
  går. Rista, Ryggsäck och Docka kunde stå kvar på samma plats.
- **Krönikan säger ”du” i den andras spalt**, som ”−1 liv. Du har 4
  kvar.” under AI-kamraten, eftersom korttexterna används som de är.
- **Klasskorten i lobbyn har inget namn för en skärmläsare.**
