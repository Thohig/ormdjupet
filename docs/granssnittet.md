# Förslag: ett enklare gränssnitt

Användaren bad 2026-12-03 om förslag på att förenkla gränssnittet:
spelvyn ska åter ta hela webbläsaren, och allt annat ska ligga i vyn utan
att dölja den, kanske som knappar som kan expanderas. Ett frågetecken
ska visa tangenterna och vad de gör när man håller musen över det.

Det ersätter kolumnen till höger från 2026-12-02
([kolumnen.md](kolumnen.md)), som CLAUDE.md säger ska stå där alltid.
Användaren godkände förslaget samma dag och bad om stegen ett i taget.
Frågorna var obesvarade, så allt byggdes som förslaget säger, och alla
fyra stegen är byggda och pushade 2026-12-03 (Hur det blev, nederst).
Användaren tyckte att det såg bra ut.

Så blev frågorna, utan att de besvarades:

1. Dockan och ryggsäcken är **två knappar**, men får stå öppna
   tillsammans, bredvid varandra.
2. Handlingen vid vandraren **ersätter** ikonraden helt; det som inte har
   en knapp görs med tangenterna.
3. Minikartan **syns alltid** (M döljer den, som förut), och växer med
   fönstrets höjd.
4. Fönstren **går att dra**, och ett dubbelklick i huvudet ställer
   tillbaka dem.

## Hur det är nu

Kartan har ungefär två tredjedelar av bredden. Kolumnen tar resten med
minikartan, ryggsäcken, dockan och handlingarna (14 ikoner), och
journalen flyter uppe till vänster över kartan. Allt kan dras, minimeras
och flyttas mellan kolumnen, listen och fritt, med delare för bredden och
höjden. Hjälpen är ett stycke text nere på kartan som tonar bort efter
tio steg.

## Förslaget

Kartan fyller hela fönstret. Det som ligger ovanpå är små och
halvgenomskinliga, och står i hörnen, där kameran aldrig har vandraren.

```text
+--------------------------------------------------------------+
| ♥♥♥♥♥  facklan ▬▬▬▬  guld · nivå          (minikartan, rund) |
|                                            (bågen runt)       |
|                                                              |
|                         vandraren                           |
|                                                              |
| (journalen, tre rader                                        |
|  som tonar bort)                    [säck] [docka] [J] [K] ? |
+--------------------------------------------------------------+
```

1. **Toppen till vänster** som nu: liven, facklan, guldet och nivån, utan
   bakgrund.
2. **Minikartan uppe till höger**, rund och mindre än nu, med bågen och
   pilarna. Ett klick öppnar pergamentet, som nu.
3. **Knapparna nere till höger**, en rad ritade ikoner: ryggsäcken,
   dockan, journalen, pergamentet och frågetecknet. Ett klick
   **expanderar** knappen till sitt fönster ovanför raden, och ett klick
   till, eller Esc, fäller ihop det. Bara ett fönster i taget är öppet,
   så att kartan aldrig döljs mer än av ett.
4. **Handlingarna** (F, T, L, U, N, anfall, zoom) blir ingen egen rad.
   Den handling som går just nu visas som **en knapp vid vandraren**, som
   "Öppna kistan (F)" eller "Ner i klyftan (N)", och försvinner när den
   inte går. Resten gör man med tangenterna eller ett klick på kartan.
5. **Journalen** är tre rader nere till vänster utan ram, som tonar bort
   efter några sekunder. Hela journalen öppnas med J eller knappen.
6. **Korten** står kvar där de står, i raden över kartan och de stora
   mitt på, och **kistans fönster** öppnas vid kistan som nu.
7. **Frågetecknet** nere till höger: håller man musen över det, eller
   trycker ?, visas tangenterna i en ruta, i grupper:

   | Tangent | Vad den gör |
   | --- | --- |
   | Pilarna, WASD, klick | gå |
   | G, klick på en varelse | anfall den närmaste |
   | Esc, mellanslag | stanna |
   | F | öppna en kista, ta eller sätt upp en fackla, dyrka, gräv |
   | T, L | tänd en ny fackla, lägg en på golvet |
   | U, N | gå upp, gå ner (en trappa eller en klyfta) |
   | I, P, J, K, M | säcken, dockan, journalen, pergamentet, minikartan |
   | Z, +, − | kamerans närhet |

   Texten kommer ur `data/spelarsidan.json`, och hjälpstycket som tonar
   bort på kartan tas bort.

Det som försvinner: kolumnen, listen, delarna, att dra fönster mellan
platser och att minimera dem, och Ställ tillbaka. Fönstren går fortfarande
att flytta i huvudet, och var de står sparas som nu. Det gör
`klient/src/grund/fonster.ts`, `klient/index.html`, `stil.css` och
spelarsidan mycket enklare.

## Stegen

1. **Kartan i hela fönstret**: kolumnen, listen och delarna bort,
   toppen och minikartan i hörnen, knappraden nere till höger med
   fönstren som expanderar ett i taget. CLAUDE.md och kolumnen.md säger
   att kolumnen är ersatt.
2. **Handlingen vid vandraren** och journalen som tonar bort.
3. **Frågetecknet** med tangenterna, och hjälpstycket bort.
4. **Provspel** i webbläsaren på en laptopskärm och en stor skärm, och
   webbläsarprovet rättas efter de nya knapparna.

## Frågor

1. Ska **dockan och ryggsäcken** vara ett fönster ("det du bär") med
   dockan överst och säcken under, eller två knappar som nu?
2. Ska **handlingen vid vandraren** ersätta ikonraden helt, eller ska
   det finnas en liten rad med handlingarna också, gråa när de inte går?
3. Ska **minikartan** alltid synas, eller också vara en knapp som
   expanderar?
4. Ska man fortfarande kunna **dra fönstren** dit man vill, eller ska de
   alltid öppnas på samma ställe?

## Hur det blev

**Steg 1** är byggt 2026-12-03.

- **Kartan i hela fönstret**: kolumnen, listen och delarna är borta.
  Toppen står uppe till vänster som förut, och minikartan uppe till
  höger, utan ram och något mindre (`skala` 0,9).
- **Knappraden** nere till höger (`#knappraden`) har ryggsäcken (I),
  dockan (P), journalen (J), pergamentet (K), handlingarna (H) och
  hjälpen. Ett klick fäller ut fönstret ovanför raden, och ett klick till,
  eller Esc, fäller ihop det. Pergamentet stänger fönstren, och raden
  står över pergamentet (webbläsarprovet hittade att den låg under).
- **Ett fönster i taget**, utom dockan och säcken: de får stå öppna
  tillsammans, bredvid varandra, eftersom man drar föremål från säcken
  till dockan (fråga 1). Journalen står öppen när en vandring börjar.
- **Handlingarna** (F, T, L, U, N och zoomen) är ett fönster till steg 2,
  med en egen knapp och tangenten H.
- **Fönstren** (`klient/src/grund/fonster.ts`, skriven om och mycket
  kortare) flyter bara över kartan. De dras i huvudet, ett dubbelklick där
  ställer tillbaka dem ovanför knapparna, och läget sparas under en ny
  nyckel, så att de gamla lägena i kolumnen glöms. Att minimera, göra
  större, listen, delarna, Ställ tillbaka och de ikoner man använde
  oftast är borta.
- Loggens senaste rader över kartan är dolda som förut; de kommer i
  steg 2.
- **Webbläsarprovet** kontrollerar att spelfönstret fyller fönstret och
  att knapparna syns utan att något ligger över dem, öppnar handlingarna
  med H för att ta facklan, och provar att säcken och dockan står öppna
  tillsammans och att journalen stänger dem.

Provat i webbläsaren på 1024 × 768: fönstren fälls ut och ihop, säcken
och dockan står bredvid varandra, ett fönster går att dra och står kvar
efter en omladdning, och Esc fäller ihop. Korten i raden står där de
stod, nere till höger, och kan hamna under ett öppet fönster.
Webbläsarprovet går igenom utan fynd.

**Steg 2** är byggt 2026-12-03. Fråga 2 var obesvarad, så handlingen vid
vandraren ersätter ikonraden helt, som förslaget säger.

- **Handlingen** (`#handlingen`, `valjHandling` i `spelarsida.ts`) är en
  knapp under vandrarens namn, med en ikon och texten med tangenten. Den
  visar det första som går: Öppna kistan (F), Ta facklan (F), Gå ner (N),
  Ner i klyftan (N), Gå upp (U), och Tänd en ny (T) när facklan har
  slocknat och det finns en i packningen. Annars syns den inte. Kartan
  flyttar den med figuren (`foljer` i `karta3d.ts`); på den platta
  kartan står den mitt på. Den byggs om bara när handlingen byts.
- Att sätta upp en fackla (F) och lägga en (L) har ingen knapp längre,
  eftersom F vid en mur går nästan jämt; de görs med tangenterna.
- **Handlingarnas fönster**, knappen H och zoomknapparna är borta. Kamerans
  nivå står en stund under minikartan när den byts med Z, + eller −.
- **Journalens nya rader** (`#nyaRader`) står nere till vänster på kartan
  utan ram, högst tre, och tonar bort efter nio sekunder. De syns inte
  när hela journalen är öppen, och journalen öppnas inte längre av sig
  själv när vandringen börjar.
- **Webbläsarprovet** tar facklan med handlingen, väntar på trappan ner
  tills handlingen syns, och ser att de första raderna står nere till vänster när vandringen
  börjar.

Provat i webbläsaren: vid trappan upp på nivå 8 stod Gå upp (U) under
namnet, ett klick tog vandraren till nivå 7, och där stod Gå ner (N) och
raden om nivå 7 med sitt minikort nere till vänster.

**Steg 3** är byggt 2026-12-03.

- **Frågetecknet** sist i knappraden visar **tangenterna** (`#tangenterna`)
  i en ruta ovanför raden när musen står över det, eller när man trycker
  ?. Ett klick på frågetecknet, eller ?, låter rutan stå kvar tills man
  klickar eller trycker igen, och Esc fäller ihop den som fönstren.
- Raderna kommer ur `tangent_*` och `tangent_*_gor` i
  `data/spelarsidan.json`, i den ordning `TANGENTER` i `spelarsida.ts`
  säger, och byggs första gången rutan visas.
- **Hjälpstycket** på kartan, som räknade stegen och tonade bort, är
  borta, med sina texter.
- **Webbläsarprovet** trycker ?, granskar rutan och tar en bild av den,
  och ser att den syns när musen står över frågetecknet.

Provat i webbläsaren: ? visar rutan med tio rader, Esc fäller ihop den,
och den syns när musen står över frågetecknet och försvinner när musen
går därifrån.

**Steg 4** är gjort 2026-12-03: provspel i webbläsaren på 1366 × 768 och
2560 × 1440, med fönstren, pergamentet, tangenterna, handlingen vid en
kista och kamerans nivåer.

- **Knapparna tog fokus** efter ett klick. Då såg pergamentets knapp ut
  att stå öppen sedan Esc hade stängt det, och Enter kunde trycka på en
  knapp igen. Knapparna i raden och handlingen tar nu inte fokus från
  musen, men går fortfarande att nå med Tab.
- **Minikartan blev liten** på en stor skärm, eftersom allt annat har
  samma storlek i punkter. Den växer nu med fönstrets höjd, från 0,9 på en
  laptop till 1,4 (`minikartansSkala` i `spelarsida.ts`), och kamerans
  nivå står under den hur stor den än är.
- Raden för G i tangenterna slutade med ”eller den”; den säger nu ”eller
  den du klickar på”.
- **Webbläsarprovet** var rättat efter knapparna i steg 1–3. Det klickar nu
  också på journalens knapp och ser att journalen fälls ihop och att
  knappen inte har fokus efteråt.

Det som fungerade utan ändring: säcken och dockan bredvid varandra utan
att täcka vandraren, journalen ovanför knapparna, pergamentet under
knapparna, rutan med tangenterna, Öppna kistan (F) under namnet och
raden med minikortet nere till vänster när kistan var öppnad.
