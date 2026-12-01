# Fler föremål och drycker

Det här är idéerna ur [ideer.md](ideer.md) om föremål och drycker, som
användaren bad om att få byggda (2026-12-01: ”gör alla förslag, lös
problem själv”). Frågorna har jag därför avgjort själv. Svaren står sist,
under Avgjort. Delade händelser står i [delade.md](delade.md) och
väckelsen i [vackelsen.md](vackelsen.md).

Allt innehåll ligger i `data/foremal.json` och `data/en/foremal.json`.
Koden kan några nya värden och tre nya egenskaper: att ett föremål
**vänder**, att det är **förbannat**, och att det är en **dryck**.

## A. Föremålen

### Nya värden

| Värde | Vad det gör |
|---|---|
| `vatten` | faktor på hur mycket längre ett steg i grunt vatten tar (1 som förut, 0,5 halverar) |
| `morker` | rutor till som man ser när facklan är släckt |
| `dyrka` | man kan dyrka upp ett galler (en port låst från andra sidan) med F; talet är sekunderna det tar |
| `klinga` | sekunder mellan gångerna splittret klingar mot den andra |
| `klattra` | man kommer över en smal klyfta, och kroken blir kvar som en bro för båda |

### Nya föremål

- **Vadarstövlar** (fötterna): vatten ×0,5.
- **Dyrkar** (bältet): dyrka 4 sekunder, Tjuven 2 (straff blir bonus,
  `straff` för klassen).
- **Fackelsköld** (vänster hand): försvar +1, och facklan sitter kvar
  (`lagan: true`, som lyktan).
- **Ugglemask** (huvudet): radie −1, mörker +2.
- **Klätterkrok** (bältet): klättra. Den förbrukas när den används.
- **Kristallsplitter** (halsen): klinga var 45:e sekund. Splittret klingar
  med riktningen mot den andra om hen är nere, inte syns och är inom sex
  chunks.
- **Månsten** (fingret): vila ×0,75; efter dånet kraft +1 i stället.
- **Djupjärn** (höger hand): kraft +1; tre chunks eller mer från den egna
  ingången kraft +3.
- **Den sovande ringen** (fingret): ingenting; efter fem minuter på
  fingret liv, kraft och försvar +1.
- **Den viskande kronan** (huvudet): kistguld +50 %, ljud ×1,5.
  **Förbannad**.
- **Blyhandsken** (höger hand): kraft +2, tung. **Förbannad**.
- **Halva medaljongen** (halsen): ingenting; vid ett möte blir den hel,
  den andra får den andra halvan i ryggsäcken, och en hel medaljong ger
  liv +1.
- **Tvillinglyktan** (vänster hand): brinntid ×1,2; så länge den andra
  syns brinner den nästan inte alls (×10).

### Att vända

Ett föremål med `vander` har andra värden när något har hänt:

- `danet`: efter dånet.
- `djup`: när man är `fran` chunks eller mer från sin ingång.
- `buren`: när man har burit det `fran` sekunder (det sitter kvar så).
- `ser_andra`: medan man ser den andra.
- `hel`: vid ett möte (medaljongen, som sitter kvar så).

Det vända står på kortet som en egen rad, och loggen och ett kort säger
när ett föremål vänder. Hur långt man har burit något räknas i takter
och sparas i bilden (`foremal.buren`).

### Förbannelserna

Ett förbannat föremål går inte att ta av själv (`av:` svarar med en
rad). Den andra lyfter av det när ni står bredvid varandra en stund
(`lyft_sekunder`, 3 sekunder), och då hamnar det i ryggsäcken. Mötet
blir en lättnad. Är ingen annan nere, eller är det Ensam, går det att
ta av som vanligt. AI:n tar aldrig på sig något förbannat.

### Gåvans värde

Ett föremål man har fått av den andra (`fick`) ger +1 på sitt största
värde som läggs till (inte en faktor), och kortet säger det på en rad.
Det gör gåvorna mer värda än saken.

## B. Dryckerna

En dryck har `dryck` i stället för en plats på dockan. Man dricker med
dubbelklick eller genom att dra den till dockan, som när man tar på
något (`pa:id`), och på telefonen med knappen **Drick**. Att dricka tar
ett steg.

| Dryck | Verkan |
|---|---|
| Läkedryck | ett liv tillbaka |
| Fackelolja | facklan brinner två minuter till |
| Ugglebrygd | mörker +2 i en minut |
| Tystnadens dryck | syn_mot −3 och ljud ×0,2 i 40 sekunder |
| Svampbrygd | en av flera verkningar, lottad ur taktslumpen: liv, mörker, eller syner (sikt −3) |
| Bitter rot | tar bort sporerna och skyddar mot dem i två minuter |
| Vandrarnas skål | bara bredvid den andra, och båda dricker ur den: två liv var, och vilan går dubbelt så fort en minut |

Den tillfälliga verkan sparas på vandraren (`Verkan`, med takten den tar
slut) och läggs till värdena som det man har på sig. Föremålen får
`teman` med en faktor på vikten, så att svampbrygden mest finns i
svampdjupet, oljan i gruvan och roten i grottorna.

AI:n dricker läkedrycken vid ett liv, oljan när facklan börjar ta slut
och inga finns i packningen, roten i sporerna, och skålen när den står
bredvid den andra och någon av dem saknar liv.

## Avgjort

1. **Förbannelsen syns på kortet från början.** Inget i `data/` får vara
   hemligt, och den som tar på sig kronan väljer guldet medvetet.
2. **Medaljongens andra halva** skapas vid mötet, i stället för att båda
   ska hitta var sin. Annars händer det nästan aldrig.
3. **Skålen delas ur en flaska.** Att båda ska ha var sin skulle nästan
   aldrig hända; den som har den dricker med den som står bredvid. Utan
   någon bredvid behåller man flaskan.
4. **Motiven**: varje nytt föremål får ett eget motiv i
   `klient/src/kortbilder.ts`, som de gamla.
