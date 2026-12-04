# Slutet: kistan i hjärtat och vägen hem

Plan (2026-12-04): vandringens slut, från kistan i hjärtat till ytan,
ska bli en flykt man kan klara och ett val man gör, i stället för en
död som kommer några sekunder efter kistan. Väntar på användaren.

## Hur det är idag

Kistan med hjärtstenen ligger mitt på den nedersta nivån
([botten.md](botten.md), [storleken.md](storleken.md)). Bredvid den
ligger det som sover (`vaknaHjartat` i `lever.go`), högst fyra rutor
bort, för det mesta bara en. Öppnar man kistan vaknar djupet
(`djupetVaknar` i `natten.go`), och det som sover vaknar samma takt
(`hjartatVaknar`). Det jagar en var man än är på nivån, och kommer upp
efter en till nästa nivå efter `foljer_sekunder` (25).

Det som sover har 14 liv, skadar 3 och slår var 1,6 sekund. Vandraren
har 4 liv. Det står redan bredvid, så det hinner slå två gånger innan
man har kommit undan.

`go run . -provspel 100 -natt 60` öppnade kistan 75 gånger. 48 dog sedan
av det som sover, och 20 kom upp med hjärtstenen. Så här många sekunder
efter kistan dog de:

| Sekunder | Döda |
| -------: | ---: |
| 1–5 | 26 |
| 6–10 | 13 |
| 11–30 | 3 |
| över 2 minuter | 6 |

Fyrtio av de 48 dog inom tio sekunder, alltså innan de hade kommit ur
rummet. Det är inte en flykt utan ett straff för att man öppnade kistan.
De sex som dog efter mer än två minuter dog på vägen upp, när det som
sover kom ikapp. Det är den jakten som borde vara slutet.

Dessutom:

- **Valet syns inte.** Talet växer med hur djupt man har varit (`talet` i
  `data/kronikan.json`: guldet gånger 1 + 0,5 för varje nivå under den
  första, och dubbelt med hjärtstenen). Det syns bara i krönikan efteråt. Den som
  står på nivå 5 med fickorna fulla vet inte vad det hen bär är värt uppe,
  eller vad det skulle vara värt en nivå längre ner.
- **Hjärtstenen är bara mer värd.** Den väger 3, ger ett liv och dubblar
  talet. Det finns inget som gör den till ett val mer än guldet.
- **Vägen hem är vägen ner baklänges.** Det enda som är annorlunda när
  djupet har vaknat är dånet och det som sover bakom en.
- **Provspelaren kan inte mäta valet.** Den vänder hem efter halva natten
  eller när djupet har vaknat, och den öppnar alltid kistan.

## Vad som blir annorlunda

### Steg 1: uppvaknandet

Det som sover vaknar långsamt. Man ska ha tid att springa, men inte att
stå kvar.

- **Kistan väcker det, men det reser sig under `vaknar_sekunder`** (förslag:
  6). Under tiden rör det sig inte och slår inte. Man ser och hör det:
  andetagen blir snabbare, marken skakar (kameran), och raden "Vid kistan
  reser sig något stort" kommer när det börjar, inte när det redan står
  upp.
- **Det ligger längre från kistan**, minst `sover_avstand` rutor bort
  (förslag: 3), runt kistan som texten säger, så att man inte står med
  det inom räckhåll när man öppnar.
- **Det första det gör är att gå**, inte att slå. Det som sover är
  långsammare än vandraren (0,75 sekunder per steg mot 0,3), så den som
  springer direkt kommer undan, och den som stannar för att ta guldet ur
  kistan hinner det inte.
- Hjärtstenen tas som förut, med kistans fönster. Det tar tid, och den
  tiden är det man betalar.

### Steg 2: jakten upp

Vägen hem ska kännas som en flykt, inte som vägen ner baklänges.

- **Man vet hur långt efter det är.** Det som sover hörs redan inom 40
  rutor. När djupet har vaknat säger journalen också när det kommer upp
  på en nivå, och hur långt bort: "något stort kommer upp för trappan,
  långt bakom dig" eller "nära". Minikartan visar en mörk fläck åt det
  hållet när man hör det.
- **Det går att hejda.** Saltet och det vigda (`fruktar`) fungerar redan.
  Dessutom kan man med spaden få trappan upp man just har gått igenom
  att **rasa** (F), så att det som sover måste ta en annan trappa och
  kommer upp `foljer_sekunder` senare än annars.
- **Djupet vaknar med det.** Varelserna på nivån man är på blir oroliga
  (som vid dånet), så vägen man kom ner är inte lika säker upp.
- Jakten och musiken: jaktmusiken (`jakten` i `data/musiken.json`) får
  en egen variant, långsammare och tyngre, medan det som sover är
  efter en.

### Steg 3: valet syns

Man ska kunna se vad det man bär är värt, och vad hjärtstenen kostar.

- **Toppen visar vad guldet är värt uppe**, med talet för nivån man är
  på: "120 guld · värt 300 uppe". Det ändras när man går ner, så att man
  ser vad nästa nivå ger.
- **Hjärtstenen är tung och lyser.** `tyngd` 6 i stället för 3, så att
  den som bär mycket guld måste välja, och den lyser svagt
  (`sken`), så att varelserna ser en på längre håll. Den som vill ha den
  måste lämna något.
- **Krönikan och de bästa vandringarna** säger om man vände med fulla
  fickor, om man öppnade kistan och kom undan, eller om man lät bli.

### Steg 4: provspelaren mäter valet

- `-provspel` får ett läge `-vander n`: provspelaren vänder hem när den
  bär guld värt `n` uppe, eller vid kistan utan att öppna den. Så går det
  att jämföra talet för den som vänder tidigt, den som går ner men låter
  bli kistan, och den som tar hjärtstenen.
- Den skriver hur många sekunder det tog från kistan till trappan upp på
  nivå 8, och hur många som kom upp den.
- Målet: av dem som öppnar kistan når ungefär två av tre trappan upp på
  nivå 8, och ungefär hälften kommer upp med hjärtstenen. Den som tar
  hjärtstenen ska i snitt få ett högre tal än den som låter bli, men inte
  alltid.

Stegen kan byggas ett i taget, med en commit efter varje, så att du kan
prova. Steg 1 ensamt gör mest.

## Frågor

1. Ska det som sover gå att döda? Idag har det 14 liv, och ingen har
   dödat det. Förslaget låter det vara som det är: svårt, inte omöjligt.
2. Är sex sekunder rätt för uppvaknandet, eller ska det kännas längre och
   mer högtidligt? Och ska det vara kortare om man väcker det med ett slag?
3. Ska man kunna rasa en trappa bakom sig (steg 2), eller är det för
   starkt och tar bort jakten?
4. Ska hjärtstenen bli tyngre och lysa (steg 3)? Det gör den till ett val,
   men också till en börda för den som bara vill se botten.
5. "Värt 300 uppe" i toppen: rätt sätt att visa valet, eller räcker det
   att talet står när man håller musen över guldet?
