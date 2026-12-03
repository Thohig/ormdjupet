# Provspelet 6: trappan ner, vagnarna och kistorna

Byggd 2026-12-04, efter svaret på fråga 1 och "gör alla förslag, lös
problem själv" (Hur det blev, längst ner). Användaren spelade 2026-12-03 och sa tre saker:
det verkar svårt att gå ner till nivå 2, hen såg inga vagnar att åka på,
och varje kista hen öppnade hade guld i sig.

Siffrorna nedan kommer från `go run . -simulera 30 -fro 1`.

## Fynd 1: svårt att komma ner till nivå 2

**Hur det är:** det finns en trappa ner i varje kvarter på 4 × 4 chunks
(`kvarter` i `nivaer`). På nivå 1 ligger den närmaste i snitt 2,2 chunks
från ingången, ungefär 70 rutor fågelvägen och mer längs gångarna. Längre
ner ligger den närmare (1,2–1,6 chunks), eftersom man kommer ner mitt i
ett kvarter. Draget hörs inom 3 chunks, så det säger åt vilket håll
trappan ligger redan från ingången, men bara en gång. Vägen dit kan vara
stängd av ett ras eller ett galler, och nivå 1 är den nivå där man har
minst att hjälpa sig med.

**Förslag:**

- **A. En trappa nära ingången.** Nivå 1 får alltid en trappa ner inom
  en chunk från ingången, i ett ingångsrum med öppna portar dit, så att
  den första vägen ner tar under en minut att gå. Längre ner är det som
  nu. Ett nytt tal `forsta_trappan` i `nivaer`.
- **B. Draget kommer igen.** Draget säger åt vilket håll trappan ligger
  varje gång man har gått två chunks utan att komma närmare, inte bara en
  gång, och pilen syns en stund på minikartan.
- **C. Trappan på pergamentet.** Den som börjar en vandring har en
  nål på pergamentet där trappan ner på nivå 1 ligger, som om någon hade
  ritat den. Längre ner får man hitta själv.

**Rekommendation:** A, och B som hjälp längre ner. C gör det för lätt.

## Fynd 2: inga vagnar

**Hur det är:** gruvbanan finns bara i gruvan, på nivå 1–4, med chansen
0,18 i en chunk som har det temat. Gruvan är 22 % av chunkarna, och aldrig
vid ingången. Det blir 3,4 nedfarter per 100 chunks på nivå 1 och
4,3–8,0 på nivå 2–4. Den som utforskar 15–20 chunks på en nivå ser alltså
en vagn ungefär var tredje eller fjärde vandring.

**Förslag:**

- **A. En nedfart i varje kvarter på nivå 1–3**, som trapporna: i den
  chunk med gruvan som ligger närmast kvarterets mitt, och om kvarteret
  saknar gruvan blir den närmaste chunken med salarna en gammal gruvort
  med räls.
- **B. Högre chans:** `chans` från 0,18 till 0,5. Enkelt, men vagnarna
  syns fortfarande bara där gruvan råkar ligga.
- **C. Rälsen syns långt:** rälsen får gå två chunks från nedfarten, så
  att man hittar den genom att följa den. Det går ihop med A eller B.

**Rekommendation:** A och C. Då finns det en vagn nära varje vandring,
och rälsen leder dit.

## Fynd 3: varje kista har guld

**Hur det är:** varje kista har guld, `guld_bas` 15 plus 8 för varje
chunk bort, och 45 % av dem har ett föremål till (`i_kista` i
`data/foremal.json`). Det blir en kista man alltid vet vad den har.

**Förslag:** en kista lottar vad den har, med vikter i
`data/skatter.json` som ändras med nivån och temat:

- **guld**, som i dag,
- **ett föremål utan guld**,
- **tom**, plundrad före en, med en rad om det,
- **facklor**, en eller två,
- **en fälla** i locket, en nål eller en giftig ånga, som en fälla man
  inte såg,
- **en rik kista**, sällsynt, med mer guld och ett föremål.

Guldet per chunk ska vara ungefär detsamma som i dag, så att talet och
de bästa vandringarna inte ändras mycket: de rika kistorna och fler
kistor längre bort tar igen det som de tomma tar bort. `-simulera` mäter
det före och efter.

**Rekommendation:** bygg allt, med guld i ungefär hälften av kistorna.

## Stegen

1. **Trappan nära ingången** (fynd 1 A och B).
2. **Vagnarna** (fynd 2 A och C).
3. **Kistorna** (fynd 3).

Varje steg mäts med `-simulera` och provas i webbläsaren med en vandring
från nivå 1. Samma frö ger ett annat djup efter steg 1 och 2.

## Frågor

1. **Vad var svårt med nivå 2?** Att hitta trappan, att komma fram till
   den (ras, galler, varelser), eller något annat? Förslaget ovan gäller
   att hitta den och komma fram.
   **Svar** (användaren 2026-12-03): att hitta trappan. Det är vad
   fynd 1 A och B gäller.
2. **Vagnarna:** en i varje kvarter (A), eller bara oftare (B)?
3. **Kistorna:** är listan rätt, och ska fällan i locket vara med?
4. **Guldet:** ska det man får av kistorna vara ungefär som i dag, eller
   får det bli mindre?

**Svar på resten** (användaren 2026-12-04): "gör alla förslag. lös
problem själv." Jag valde det som rekommendationerna säger.

## Hur det blev

Byggt 2026-12-04, i tre commits.

**Fynd 1, trappan nära ingången** (A och B). Varje ingång på nivå 1 får
en trappa ner i en granne till ingångschunken (`lottaNerVidIngang` i
`nivaer.go`, `trappa_vid_ingangen` i `nivaer`), utöver den i kvarteret.
Den närmaste trappan ligger nu i snitt 1,0 chunks bort på nivå 1, mot
2,2 förut. Draget kommer igen (`drag_igen`): när man har gått två chunks
utan att komma närmare säger journalen åt vilket håll det drar, kallare,
och pilen på minikartan syns i `drag_sek` sekunder, också utan kompass.
Det blev inte ett tal `forsta_trappan`, utan en trappa i ingångens granne,
eftersom trapporna står mitt i ett ingångsrum och ingångschunken redan
har sitt. Samma frö ger ett annat djup än förut.

**Fynd 2, vagnarna** (A, och C på annat sätt). Varje kvarter på nivå 1–3
(`kvarter_nivaer` i `gruvbanan`) har en nedfart (`arKvarterBana` i
`banan.go`): i en chunk med gruvan om kvarteret har en, annars i en annan
chunk som inte är en ingång, som en gammal gruvort. Nedfarterna per 100
chunks på nivå 1–3 blev 8,9, 10,7 och 13,2, mot 3,4, 5,5 och 8,0.
Rälsen går inte över chunkgränsen, för en chunk kan inte bygga en annan
medan den byggs. I stället hör man **skramlet** (`horSkrammel`,
`skrammel` i `gruvbanan`): järn som skramlar från den närmaste nedfarten
man inte har sett, inom två chunks, med en rad i journalen om varifrån.

**Fynd 3, kistorna.** En kista lottar vad den har (`lottaKistorna` i
`skatter.go`, `innehall` i `data/skatter.json`): guld (5), ett föremål
utan guld (1,5), tom (1), en eller två facklor (1), en nål i locket som
tar ett liv om man har fler än ett (1), och rik, med tre gånger guldet
och ett föremål (1). Giftig ånga kom inte med; nålen räcker som fälla.
Kistan i hjärtat har alltid guld. För att guldet ska bli ungefär
detsamma blev det fler kistor längre bort (`kista` 0,17 och
`kista_per_chunk_bort` 0,057): guld per chunk på nivå 1–4 blev 33, 66,
111 och 92, mot 35, 71, 114 och 99 förut.

Allt provades i webbläsaren med en vandring från nivå 1 (`-fro 3`):
trappan ner nära ingången, draget som kommer igen, skramlet (som först
kom från tre vagnar på en gång och nu kommer från en i taget) och
kistorna.
