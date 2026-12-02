# Förslag: ett spel för en

Användaren bad 2026-12-02 om ett nytt helhetsgrepp med lägre ambition,
och valde samma dag att Ormdjupet blir ett spel för en spelare, som en
vanlig dungeon crawler (riktning D): **gå djupt, ta guld och kom upp
innan facklan slocknar.** Den här planen ersätter riktning B och A i
[riktningar.md](riktningar.md) och planen för mötet i
[motet.md](motet.md). Inget här är byggt än. Användaren svarade på frågorna
samma dag (Avgjort, sist).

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
