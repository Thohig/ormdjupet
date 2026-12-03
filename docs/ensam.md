# Förslag: ett spel för en

Användaren bad 2026-12-02 om ett nytt helhetsgrepp med lägre ambition,
och valde samma dag att Ormdjupet blir ett spel för en spelare, som en
vanlig dungeon crawler (riktning D): **gå djupt, ta guld och kom upp
innan facklan slocknar.** Den här planen ersätter riktning B och A i
[riktningar.md](riktningar.md) och planen för mötet i
[motet.md](motet.md). Inget här är byggt än. Användaren svarade på frågorna
samma dag (Avgjort, sist).

## Vägen hit

Allt hände 2026-12-02 och natten mot 2026-12-03, i samma session:

1. **Analysen.** Användaren bad om en analys av spelidén. Den hittade
   femton oklarheter och motsägelser; den största var varför man ska
   mötas, när mötet var det spelet skulle handla om.
2. **Tre riktningar** ([riktningar.md](riktningar.md)). Användaren valde B,
   mötet i centrum, och sedan A, nivåerna. Planen för B blev
   [motet.md](motet.md).
3. **Tre sessioner samtidigt.** Steg 0, 1 och 2 i motet.md byggdes
   parallellt och slogs ihop. Proven som kördes samtidigt gav fynd som
   inte var fel, och användaren tog paus.
4. **Bara svenska och bara datorn** ([bara-svenska.md](bara-svenska.md)),
   för att slippa prova två språk och telefonen.
5. **Färre prov** ([proven.md](proven.md)): de långa proven före en push,
   `vilka-prov.sh` och inga prov samtidigt.
6. **Ett nytt helhetsgrepp.** Användaren var inte nöjd med spelet, ville
   sänka ambitionen och funderade på att radera det. Förslag på att
   förenkla det, och på ett spel för en (A: den andra är AI:n, B: den som
   gick före, C: räddningen, D: en vanlig dungeon crawler), ledde till att
   användaren valde D.
7. **Den här planen**, med användarens svar (Avgjort), byggdes i alla steg
   utan stopp, och lades ut på GitHub Pages 2026-12-03.

## Spelet i en mening

> Du går ner i ett djup som aldrig tar slut, nivå för nivå, tar det du
> hittar och försöker komma upp med det innan ljuset tar slut.

Det som bär den meningen står kvar. Det som handlar om den andra
spelaren tas bort.

## Det som står kvar

- **Djupet** i chunks från fröet, med temana, rumsformerna, dekoren,
  vattnet, klyftorna, skenet, rumsrollerna och landmärkena.
- **Sikten, minnet och facklan**, som är spelets tryck.
- **Varelserna, striden, fällorna och döden.**
- **De tre klasserna**, med sina roller och svagheter.
- **Kistorna, guldet, föremålen, dryckerna, ryggsäcken och dockan.**
- **Kartan i 3D, kameran, minikartan, pergamentet och nålarna.**
- **Spelkorten och stämningen**, med introt och nedstigningen.
- **Takten och realtiden**, som redan fungerar.
- **Natten**, med bågen, dånet och gryningen. Ljusschaktet öppnas nära
  den som är nere, som i dag när en är kvar ensam (`schakt_ensam`).
- **Grundens nät**, oanvänt: länken, WebRTC, reläerna, platserna och
  övertagandet står kvar i `grund/` och `klient/src/grund/`, så att två
  spelare kan komma tillbaka. Spelet visar ingen länk och tar inte emot
  någon som ansluter.

## Det som tas bort

**Den andra spelaren:**

- värdsidan och länken i spelet (`vardsida.html`, `vardsida.ts`,
  `vard.go`), med frånvaron och pausen som spelet ställer in,
- sällskapet, mötesläget och de två ingångarna.

Spelet körs i sidan: Go som WebAssembly i en worker, som i dag, men utan
någon som ansluter. Den lokala servern (`-addr`) står kvar för att
utveckla och prova. Det som tas bort är spelets egna delar, inte
grunden.

**Det som handlar om den andra:**

- spåren av den andra: fotspåren, ljuden från den andra, viskningen och
  tecknen som den andra läser (`sparen.go` delvis),
- mötet och kartorna som ritas av, gåvorna, de delade händelserna,
  väckelsen, det som kräver två och nära varandra (`gavor.go`,
  `delade.go`, `vackelsen.go`, `tva.go`, `nara.go`),
- ljusschaktet mitt emellan och att gå upp tillsammans,
- krönikans två vägar, korsningen och närmast,
- händelserna som pekar på den andra (spåret, kristallerna som klingar
  mot den andra),
- AI:n helt: AI-kamraten, personligheterna, provläget med två
  AI-vandrare och simuleringen av vandringar (`ai.go`, `data/ai.json`,
  `vandringssimulering.go`),
- tecknen man ristar (R).

Det är ungefär en tredjedel av spelets kod. Grunden står kvar.

## Det som är nytt

- **Nivåerna** (riktning A): en trappa ner tar en till nästa nivå, med
  egna chunks från fröet och nivån. Djupare är mörkare, farligare och
  rikare. Temana läggs per nivå: salarna överst, sedan kryptorna och
  gruvan, grottorna och längst ner svampdjupet.
- **Vägen upp** går genom nivåerna: trappan upp på varje nivå, eller
  repet och rötterna som tar en upp en nivå. Ju djupare man är, desto
  längre är det hem, och det är det som gör att man måste vända i tid.
- **Resultatet:** den djupaste nivån och guldet man bar upp. Krönikan
  berättar en väg, och sidan sparar de bästa vandringarna i webbläsaren.

## Stegen

Varje steg får en commit och ett stopp, som förut.

1. **Ensam i lobbyn.** En plats, klassvalet och Gå ner. Sällskapet,
   mötesläget och AI-kamraten tas bort från lobbyn, och värdsidan ersätts
   av några inställningar på spelarsidan (fröet, och natten om den står
   kvar). Proven spelar med en webbläsare.
2. **Utan den andra.** Spåren av den andra, mötet, gåvorna, de delade
   händelserna, väckelsen, det som kräver två, nära varandra och
   ljusschaktet tas bort, och krönikan berättar en väg.
3. **Utan AI:n.** AI-kamraten, personligheterna, provläget och
   simuleringen av vandringar tas bort, och med dem provet av samma frö
   och mötesprovet (se Proven).
4. **Nivåerna.** Trappor ner och upp, temana per nivå och farligare
   längre ner.
5. **Resultatet.** Djupaste nivån och guldet, krönikan och de bästa
   vandringarna.

Steg 1–3 tar bort och gör spelet mindre. Det går att spela efter varje
steg. Steg 4 och 5 är det enda som är nytt.

## Proven

- **Webbläsarprovet** spelar med en webbläsare: lobbyn, att gå ner,
  sikten, facklan, ryggsäcken, dockan, nivåerna, natten och krönikan.
- **Robotarna** blir en spelare, eller tas bort om webbläsarprovet räcker.
- **Mötesprovet** tas bort, eftersom det inte finns något möte.
- **Provet av samma frö** tas bort, eftersom det spelar med två
  AI-vandrare. Att samma frö ger samma djup provas fortfarande av
  Go-testerna och `-karta`. Kommer det tillbaka får det spela upp
  inspelade önskemål i stället för AI:n.
- `-simulera` mäter bara djupet, inte vandringar.

## Det som ändras i dokumenten

- CLAUDE.md skrivs om: sammanfattningen, grundidéerna om samarbete och
  mötet, ordlistan och planerna.
- README beskriver ett spel för en.
- [forslag.md](forslag.md) får ett stycke om att spelet blev för en.
- [ideer.md](ideer.md) och [todo.md](todo.md) rensas från det som handlar
  om den andra och AI:n. TURN, reläet och servern flyttas till ett eget
  avsnitt för om två spelare kommer tillbaka.
- Planerna i `docs/` står kvar som de är, som historia.

## Avgjort

Användaren svarade 2026-12-02:

1. **Natten står kvar** som en klocka bredvid facklan.
2. **AI:n tas bort helt**, också som provspelare.
3. **Nätet står kvar oanvänt** i grunden.
4. **Tecknen man ristar tas bort.**
5. **Det som byggdes i dag tas bort:** lägerelden, det som kräver två och
   nära varandra.

## Hur det blev

Användaren sa 2026-12-02 att alla steg skulle byggas utan stopp, och att
jag skulle lösa problemen själv. Det här är byggt, med en commit per steg:

1. **Ensam i lobbyn** (`93a5d6e`). Skalet visar spelarsidan direkt och
   öppnar inget rum (`utanRum` i `klient/src/grund/skal.ts`). Värdsidan
   är borta, och Gå ner går när klassen är vald; Redo finns inte längre.
2. **och 3. Utan den andra och utan AI:n** (`35926b0`), i en commit,
   eftersom AI:n läste tecknen, följde spåren och gav gåvor, så att de
   inte gick att ta bort var för sig. Ungefär 8 500 rader är borta.
   - Generatorn lägger fortfarande två ingångar och samma portar, så att
     samma frö ger samma djup; den andra ingången är en väg upp till.
   - De delade händelserna, spåret och kristallerna är borta ur
     händelserna, och så är föremålen som hörde ihop med den andra:
     kristallsplittret, halva medaljongen, tvillinglyktan och skålen.
   - **Förbannade föremål** sitter kvar tills man är uppe, eftersom ingen
     annan kan lyfta av dem.
   - Ljuden från händelserna står kvar.
   - Go-testerna har kvar två vandrare (`provvandring`, `provregler`),
     som prövar var sin sak i samma djup, och ett eget prov av samma frö
     utan AI:n, där vandrarna går åt fasta håll.
4. **Nivåerna** (`ad14cf5`, `nivaer.go`). Varje nivå är ett band av
   chunks, `band` (512) chunkrader söder om nivån ovanför, i samma djup,
   så att allt som sparas efter läget fungerar som förut och bilden inte
   behöver något nytt. En chunk med en trappa ner lottas med `ner_chans`
   (0,06) och byggs som ett ingångsrum; chunken rakt under blir
   ingångsrummet med trappan upp. Avståndet, som avgör varelserna,
   skatterna och temana, räknas från ingångarna rakt ovanför och ökar med
   `avstand` (4) chunks per nivå. Det finns `max` (8) nivåer. Repet och
   rötterna finns bara överst; längre ner är trappan upp och ljusschaktet
   vägarna upp. Kameran hoppar vid ett nivåbyte, och krönikans karta visar
   nivån man var på sist.
   - Trappan ner ser ut som trappan upp. Loggen säger "Här går en trappa
     ner" första gången man ser en, och knappen Gå ner (N) går bara att
     trycka på när man står på den.
5. **Resultatet** (`02c36f4`). Kortet när man kommer upp och krönikan
   säger den djupaste nivån, och `klient/src/basta.ts` sparar de fem
   bästa vandringarna i `localStorage` och visar dem i lobbyn.

**Proven.** Mötesprovet, provet av samma frö (`froprov.mjs`), avtrycken
och robotarna (`provspelare.mjs`) är borta. Webbläsarprovet är omskrivet
för en spelare (`9f7331d`) och tar ungefär tre minuter: det går ner för
en trappa när det finns en nära ingången, laddar om skalet, och spelar en
kort natt till krönikan och de bästa vandringarna. `vilka-prov.sh` säger
bara om webbläsarprovet behövs.

### Lösa trådar (2026-12-03)

Användaren bad samma natt om alla sex trådarna i todo.md:

1. **Trappan ner** har en egen ruta, `>` (`rutaNer`), och ritas som ett
   mörkt hål med steg nedåt och en kant i 3D, som en fylld ruta på
   pergamentet och den platta kartan, och som ett svart hål med ljus kant
   på minikartan.
2. **Nivåernas siffror.** `-simulera` mäter nu också nivåerna
   (`simuleraNivaer`). Med `ner_chans` 0,06 och `avstand` 4 låg trappan
   ner bara 2–2,4 chunks bort, och nivå 4 hade fyra gånger så många
   varelser. Nu är det 0,03 och 2: trappan ligger cirka tre chunks bort,
   ungefär en halv minuts gång, och nivå 4 har tre gånger så många
   varelser (1,8 per chunk) och 2,6 gånger så mycket guld som nivå 1.
   `ner_chans` ersattes senare av kvarteren och draget
   ([trapporna.md](trapporna.md)).
3. **Ritkoden för det som är borta** är borttagen: tecknen, skenet från
   den andras fackla, irrblosset, eldstäderna, det avritade, var man
   senast såg den andra, krönikans mitt, åskådaren, ge-fältet, det tunga
   gallret och regeln, dekoren för de delade händelserna och lägerelden,
   lågbäraren, 20 spelkort och 21 motiv.
4. **Texterna som inget använde**, 238 stycken, är borta ur
   `data/spelarsidan.json` och `data/vardsidan.json`.
5. **Den egna omladdningen** står inte i journalen: att sidan försvinner,
   kommer tillbaka eller tas över loggas inte längre (bara en annan flik).
6. **Tjuven.** Utan AI:n mäter `-strid` dueller mellan varje klass och
   varelse (`stridsimulering.go`). Tjuven vann 32 % mot benväktaren och
   73 % mot fjällvakten, som Magikern. Med `ryggstot` 3 i stället för 2
   vinner hon 57 % och 92 %, mellan Magikern och Legoknekten, och hennes
   svaghet i långa strider står kvar.
