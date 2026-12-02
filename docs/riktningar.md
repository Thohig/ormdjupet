# Förslag: tre riktningar framåt

> **Ersatt** 2026-12-02: spelet blev för en, en fjärde riktning (D), i
> [ensam.md](ensam.md). Analysen och punkterna nedan står kvar som
> historia.

Användaren bad 2026-12-02 om en analys av spelidén, och sedan om tre
förslag på riktningar som tar hänsyn till de femton punkterna i den.
Användaren valde samma dag **B och sedan A**. Planen för B står i
[motet.md](motet.md); A får en egen plan när B är byggt och provat.

## Punkterna

Kort, så att riktningarna kan hänvisa till dem.

1. Förslaget säger att facklan tvingar en upp, inte en klocka. Natten är
   nu en klocka, och natten kan också vara utan gräns.
2. Målet är att komma djupt, men djupet har en nivå, och "djupt" betyder
   långt från ingången.
3. Förslaget säger fyra klasser med Lyktbäraren och Lyssnaren. Spelet har
   tre, och Magikern finns inte i förslaget.
4. "Ingen ser den andra på avstånd" stämmer inte längre: klyftorna,
   skenet, kristallerna och den som har gått upp.
5. Mötesläget ändrar inte längre korsningarna, men "låst från andra
   sidan" finns kvar utan rämnan.
6. Det är oklart vad som räknas av det man bär efter döden, väckelsen och
   gryningen.
7. Förslaget lovar att man läker varandra och öppnar det som kräver två
   vid mötet. Inget av det finns fullt ut.
8. CLAUDE.md nämner det tidigare projektet, fast regeln säger att namnet
   bara står i `docs/`.
9. Det saknas ett beslut om varför man ska mötas och hur mycket det ska
   löna sig.
10. Det finns inget som säger vad det man bär upp räknas mot.
11. Djupets hemlighet ligger "längst ner", men det finns inget längst ner.
12. "Kartan" betyder fyra saker.
13. M döljer minikartan, men kolumnen går inte att dölja.
14. Ensam tar bort den andra, och med det spelets kärna.
15. Förslaget säger fyra rutor i sekunden; takten ger ungefär 3,3.

## Det som rättas i alla tre

Punkterna 3, 8, 12, 13 och 15 är text som inte stämmer med spelet. De
rättas oavsett riktning, i ett litet steg för sig:

- **Förslaget får ett stycke Hur det blev**, som kolumnen.md: tre
  klasser med Magikern (3), en takt på ungefär 3,3 rutor i sekunden eller
  ett steg på två och en halv takt om fyra var meningen (15), mötesläget
  som avstånd mellan ingångarna (5), och natten (1).
- **Orden för kartan** (12): **kartan** är 3D-kartan i spelfönstret,
  **minikartan** är det runda fältet och fönstret i kolumnen,
  **pergamentet** är det man har utforskat, och krönikans karta heter
  **krönikans karta**. Listan med fönster i CLAUDE.md säger minikartan.
- **M** (13): CLAUDE.md säger att M döljer minikartan i fönstret, inte
  kolumnen.
- **Namnet** (8): stycket om spelfönstret i CLAUDE.md skrivs utan namnet,
  eller så säger regeln att CLAUDE.md får nämna det som `docs/`.

Punkt 6 behöver ett beslut i alla tre, men svaret beror på riktningen.

## A. Djupet nedåt

**Idén:** spelet gör det namnet lovar. Det finns trappor ner, och varje
nivå är en ny värld av chunks, mörkare, farligare och rikare. Målet blir
bokstavligt: hur djupt man kom och vad man bar upp därifrån.

**Det här löser det:**

- **Djupt betyder djupt** (2). Nivån är det tal som räknas, och temana
  läggs per nivå i stället för efter avståndet: salarna överst, sedan
  kryptorna och gruvan, grottorna och längst ner svampdjupet och det som
  lever.
- **Hemligheten får en plats** (11). Den ligger på en nivå som är
  längst ner för den här natten, eller så kommer den närmare för varje
  nivå. Stämningen antyder den redan; nu får den ett mål.
- **Vägarna drar ihop sig** (5, 9). Ingångarna ligger långt isär på
  nivå 1, närmare på nivå 2 och så vidare, tills den som går djupt hamnar
  nära den andra. Mötesläget säger hur fort det drar ihop sig. Mötet blir
  något man får av att gå djupt, inte något man letar efter.
- **Trycket** (1). Natten står kvar som klockan, men det tar längre tid
  att gå upp ju djupare man är, så att man måste vända i tid. Facklorna
  blir sällsyntare längre ner. Natten utan gräns tas bort, eller så
  slutar den när båda har gått upp.
- **Resultatet** (10): djupaste nivån och guldet man bar upp, i
  krönikan. Det kan bli ett rekord i webbläsaren för fröet.

**Det som ändras:**

- Generatorn får nivån i `grund.Delslump`, och trapporna ner blir en ny
  sort av ruta, som vägarna upp. Allt som sparas i bilden (tagna
  facklor, öppna kistor, händelser) får nivån i sin nyckel.
- Sikten, minnet, pergamentet och minikartan blir per nivå, och sidan
  måste byta nivå utan att tappa det den har sett.
- Vägarna upp leder bara upp en nivå, eller ända upp från några
  särskilda platser, som ljusschaktet.
- AI:n måste kunna välja när den går ner, och personligheten avgör hur
  djupt.
- Krönikan visar nivåerna, och var de två var på samma nivå.

**Punkt 6:** det man bär när man dör ligger kvar på den nivån. Den som
väcks får sin hög tillbaka där. Bara det som bärs upp till ytan räknas.

**Punkt 14:** Ensam blir en ren nedstigning mot rekordet, och det är
tydligt att det är ett annat spel.

**Kostnaden:** störst av de tre. Det rör generatorn, bilden, sidan och
AI:n, och samma frö och avtrycken måste provas om.

## B. Mötet i centrum

**Idén:** spelet är två som anar varandra, och allt annat är bakgrund. Det
som förslaget lovade vid mötet byggs, och det lönar sig att mötas en stund
och sedan gå isär. Djupet förblir en nivå.

**Det här löser det:**

- **Det som kräver två** (7, 9): galler den ena håller, dubbla spakar,
  tvillingkistan och lyftet från ideer.md. De läggs ut så att varje natt
  har några som bara går att öppna tillsammans, med det bästa innehållet.
- **Att läka varandra** (7): den som står bredvid den andra kan ge ett
  liv, och vilan tillsammans ger tillbaka mer. Lägerelden och mötets värme
  från ideer.md byggs.
- **Att ana den andra blir en regel** (4). I stället för "ingen ser den
  andra på avstånd" säger förslaget vad man får veta om den andra och
  hur: spåren, ljuden, skenet över en klyfta, kristallerna. Varje sätt är
  ett medvetet val, och listan står i `data/`.
- **Resultatet** (10): var och en har sitt eget guld, men krönikan räknar
  också det de gjorde för varandra: det de gav, det de öppnade
  tillsammans och om de gick upp tillsammans. Ljusschaktet ger något till
  den som går upp tillsammans.
- **Trycket** (1): natten är klockan, och facklan är det som gör att man
  behöver den andra. En fackla för två gör att facklorna räcker längre
  tillsammans. Förslaget säger att det är natten, inte facklan.
- **Mötesläget** (5): "låst från andra sidan" blir en del av det som
  kräver två. Galler som den andra öppnar från sin sida, så att en port
  bara öppnas när båda har varit där.

**Det som ändras:**

- Generatorn lägger ut det som kräver två, och nya delar i varelserna och
  striden för flanken och att ta smällen.
- AI:n måste förstå det som kräver två: gå dit, vänta en stund och kalla
  på den andra med ett tecken.
- Mötesprovet mäter inte bara hur ofta man möts, utan hur ofta det som
  kräver två blir öppnat.

**Punkt 6:** den dödas packning är den andras att ta, men det den tar
från den döda räknas som en gåva i krönikan. Den som väcks får det som
ligger kvar.

**Punkt 14:** Ensam tas bort eller blir ett provläge, eftersom spelet inte
finns utan den andra. Med AI-kamraten är det enda sättet att spela själv.

**Kostnaden:** mellan de andra. Det mesta bygger på det som finns, men AI:n
måste lära sig samarbeta, och det är svårt att få det att kännas mänskligt.

## C. En stram natt

**Idén:** det som finns är nästan ett helt spel. I stället för en ny stor
del renodlas det: en natt, en nivå, en tydlig klocka och ett tydligt mål.
Ordet djupt betyder långt bort, och det står så.

**Det här löser det:**

- **Ett tryck** (1): natten är klockan, facklan är resursen. Förslagets
  "Ingen sol" skrivs om. Natten utan gräns tas bort, eller blir ett eget
  läge för att prova.
- **Djupt betyder långt bort** (2): texterna, stämningen och krönikan
  säger "längre bort" eller "längre in" där de säger djupare, och
  avståndet från ingången visas, till exempel i krönikan och på bågen.
- **Hemligheten** (11) kommer inte längst ner utan i dånet: något stort
  rör sig när natten tar slut, och det kommer närmare den som är längst
  bort. Den behöver inget längst ner.
- **Resultatet** (10): guldet man bar upp, gånger hur långt bort man var.
  Natten får ett tydligt tal i krönikan för var och en.
- **Mötet** (9): det lönar sig lite och syns tydligt, med det som redan
  finns: vila tillsammans, av ritade kartor, gåvorna och ljusschaktet.
  Förslaget lovar inte mer än det (7): läkning och det som kräver två
  stryks ur förslaget och står kvar i ideer.md.
- **Sikten** (4) skrivs om som i B, men utan nya delar.
- **Låst från andra sidan** (5) byts mot ett galler som dyrkarna öppnar,
  eftersom det inte finns någon andra sida.

**Det som ändras:**

- Mest texter, `data/` och förslaget. Krönikan och bågen får avståndet.
- Dånet får något stort som rör sig, och det behöver ljud, en rad och
  kanske ett spår på kartan.
- Det som provspelen och todo.md har hittat rättas först, som Tjuven och
  AI:n som dör tidigt.

**Punkt 6:** bara guldet man bär upp innan det gryr räknas. Den som väcks
har det den hittar på vägen tillbaka.

**Punkt 14:** Ensam står kvar som en kortare natt mot avståndet, och
introt säger att den andra inte är där.

**Kostnaden:** minst av de tre. Spelet blir klart snabbare, men det blir
inte större.

## Jämförelse

| Punkt | A. Djupet nedåt | B. Mötet i centrum | C. En stram natt |
| --- | --- | --- | --- |
| 1 trycket | natten och vägen upp | natten, facklan för två | natten, facklan som resurs |
| 2 djupt | nivåerna | en nivå, ordet står | betyder långt bort |
| 4 sikten | som nu | regel i `data/` | skrivs om |
| 5 låst | per nivå | det som kräver två | dyrkarna |
| 6 det man bär | ligger på nivån | gåva i krönikan | bara före gryningen |
| 7 läka, två | senare | byggs | stryks ur förslaget |
| 9 mötet | kommer på djupet | kärnan | lite, tydligt |
| 10 resultatet | nivå och guld | guld och det man gav | guld gånger avstånd |
| 11 hemligheten | längst ner | senare | i dånet |
| 14 ensam | rekord | tas bort | kortare natt |
| Kostnad | störst | mellan | minst |

A och B går att kombinera senare: B först, eftersom det är det spelet
handlar om, och nivåerna när mötet håller. C passar om spelet ska vara
klart och provat av fler innan det växer.

## Frågor

1. Vilken riktning, eller vilken ordning?
2. Ska natten utan gräns finnas kvar?
3. Ska resultatet vara ett tal, och ska det sparas mellan nätter?
4. Ska Ensam finnas kvar?
