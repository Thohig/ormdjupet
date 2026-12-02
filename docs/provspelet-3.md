# Plan: det tredje provspelet

Jag provspelade 2026-12-02 på användarens begäran: `verktyg/kontroll.sh`,
robotarna, webbläsarprovet tre gånger på svenska och en gång på
engelska, `-simulera 60 -ai 2` i Sällan och Ibland, och en egen robot i
Chromium som spelade ensam med AI-kamraten, slogs, tog föremål och
provade säcken. Kontrollen och robotarna hittade inget. Det här är de tre
fel jag hittade och hur jag tänker rätta dem. Det som inte är fel, eller
som jag inte förstår än, står sist och läggs i `todo.md`. Användaren sa
ja till planen samma dag, och allt är byggt.

## Hur det blev

- **1:** som planen sa. Sidorna fick ingen ikon, eftersom användaren inte
  bad om det.
- **2:** som planen sa. Inga fler varningar från three.js kom fram när
  provet började räkna dem alla.
- **3:** som planen sa. Spelledaren har oftast inget i säcken när provet
  kommer dit, så provet klickar bara om något ligger där och skriver
  annars en rad med `OBS`. Min egen robot tog ett par stövlar och såg att
  knappen stod kvar efter klicket (förut var den utbytt direkt), och
  dubbelklicket tog på dem 12 gånger av 12.
- **Dånet och ljusschaktet:** fyra körningar till med läget utskrivet
  visade vad som händer. Anslutningarna var uppe och natten gick hela
  tiden. Ljusschaktet hamnar mitt på vägen mellan de två, och spelledaren
  har bara den sista tredjedelen av den korta natten, 40 sekunder, att gå
  dit. En gång dödades hen av ett ormyngel på vägen, och en gång gick hen
  102 rutor utan att hinna fram. Det är provet, inte spelet, och det står
  i `todo.md`.

## 1. Webbläsarprovet underkänner varje körning på favicon

**Det som syns:** `verktyg/webbprov.mjs` slutar med 1 varje gång, med
`FYND … konsolen: Failed to load resource: … 404 (Not Found)` hos både
spelledaren och telefonen.

**Orsaken:** sidorna har ingen ikon, så webbläsaren hämtar
`/favicon.ico` och får 404. Provet hoppar redan över favicon bland
svaren (`page.on("response")`), men inte i konsolen, där samma 404 står
som ett fel utan adress. Chromium i den här miljön skriver det i
konsolen; den version provet var skrivet mot gjorde det kanske inte.

**Rättelsen:**

- Konsolens fel jämförs med `m.location().url`, och ett fel från
  `favicon.ico` hoppas över, som bland svaren. Samma i
  `verktyg/motesprov.mjs`, som har samma två lyssnare.
- Allt annat som är 404 är fortfarande ett fynd.

**Att fråga:** sidorna kunde också få en egen ikon, en liten fackla ur
`klient/src/ikoner.ts`, så att fliken inte är tom och Pages inte svarar
404. Det är ett val om utseendet, och jag gör det bara om användaren vill.

## 2. Varningar från three.js om skuggorna och geometrin

**Det som syns:** konsolen säger på varje sida med kartan
`THREE.WebGLShadowMap: PCFSoftShadowMap has been removed. Using
PCFShadowMap instead.` och flera gånger `THREE.BufferGeometry.toNonIndexed():
BufferGeometry is already non-indexed.`

**Orsaken:**

- `klient/src/karta3d.ts` sätter `shadowMap.type = THREE.PCFSoftShadowMap`,
  som three.js 0.187 har tagit bort. Skuggorna blir `PCFShadowMap` ändå,
  så inget ändras på skärmen, men inställningen gör ingenting.
- Stenarna i `karta3d.ts` (`DodecahedronGeometry`, som redan är utan
  index) går genom `toNonIndexed()`. `klient/src/dekor.ts` kollar
  `g.index` först; det gör inte stenarna.

**Rättelsen:**

- `karta3d.ts` sätter `THREE.PCFShadowMap`, som är det som används.
- Stenarna gör som dekoren: `g.index ? g.toNonIndexed() : g`.
- Webbläsarprovet räknar varje varning som börjar med `THREE.` som ett
  fynd, inte bara `THREE.WebGLProgram`, så att nästa sådan märks.

## 3. Säcken bygger om föremålen efter varje klick

**Det som syns:** inget i Chromium. Ett klick på ett föremål i säcken, utan
att dra, gör att alla föremål, facklor och högar byts mot nya element vid
nästa takt. Min robot såg att knappen var borta direkt efter klicket.
Dubbelklick för att ta på något gick ändå 12 gånger av 12 med 60–180 ms
mellan klicken.

**Orsaken:** `dra` i `klient/src/ryggsacken.ts` sätter `this.senast = ""`
på `pointerup` och `pointercancel` före kollen om något drogs. Då ritas
säcken om vid nästa `uppdatera`, fast inget har ändrats. CLAUDE.md säger
att en lista med knappar bara ska byggas om när det den visar ändras,
eftersom Safari släpper ett klick om elementet byts mitt i det. Ett
dubbelklick i Safari kan då hamna mellan två olika knappar.

**Rättelsen:**

- `senast` töms bara när något verkligen drogs, så att ett klick lämnar
  knapparna som de är. Ett drag ritas om som nu, så att föremålet hamnar
  där kvällen säger.
- Webbläsarprovet klickar en gång på något i säcken (en fackla, eller
  guldet, som finns utan föremål) och kontrollerar att elementet finns kvar
  efter en halv sekund.

## Till todo.md, inte nu

- **Dånet kom inte i webbläsarprovet, en gång av tre.** Vid den korta
  natten väntade provet förgäves på dånet hos båda, fast bågen krympte.
  Två körningar till, med läget utskrivet var femte sekund, gav dånet i
  rätt takt (800 av 1200) med kort och ljusschakt hos båda. Orsaken är inte
  hittad. Nästa gång bör provet skriva ut natten när det ger upp.
- **Tjuven dör oftast.** `-simulera 60 -ai 2` från fröet 1000: i Sällan
  dog Tjuven 11 av 45, Magikern 6 av 42 och Legoknekten 2 av 33; i Ibland
  6 av 45, 5 av 42 och 0 av 33. Åtta av 120 AI-vandrare bar för mycket i
  slutet, och skålen dracks aldrig. Det hör ihop med AI-kamraten som dör
  tidigt, som redan står i todo.md.
- **Reläet `wss://nos.lol/`** svarade inte i tre körningar av fyra, och en
  gång kom takten inte igång på telefonen efter att spelledaren laddade om.
  Det bör bytas i `data/natet.json`.

## Så provas det

`verktyg/kontroll.sh`, webbläsarprovet på båda språken (det ska gå
igenom utan fynd när reläerna svarar) och robotarna, eftersom det rör
sidorna.
