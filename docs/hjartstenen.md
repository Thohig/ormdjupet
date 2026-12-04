# Slutet: kistan i hjärtat och vägen hem

Plan (2026-12-04): vandringens slut, från kistan i hjärtat till ytan,
ska bli en flykt man kan klara och ett val man gör, i stället för en
död som kommer några sekunder efter kistan. Användaren bad 2026-12-04
att alla steg byggs i ett svep, med problemen lösta under vägen; se
Så blev det sist.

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

## Så blev det

Allt byggdes 2026-12-04, i ett svep. Frågorna löstes så här:

1. **Det som sover går att döda**, som förut. Det har 14 liv, och ingen
   ändring.
2. **Sex sekunder** (`vaknar_sekunder`). Den som väcker det med ett slag
   väcker det direkt, som förut, eftersom uppvaknandet bara gäller när
   djupet vaknar.
3. **Raset finns**, men bara med spaden på sig och bara på trappan ner
   man står på när det som sover är vaket längre ner. Det gör jakten
   längre, inte slut: det kommer upp ändå, vid den närmaste andra
   trappan.
4. **Hjärtstenen är tyngre och lyser**: tyngd 6 och `buren`
   `{"syn_mot": 2}`.
5. **Toppen visar vad guldet är värt uppe**, bara när det är mer än
   guldet.

### Steg 1: uppvaknandet

- `vaknar_sekunder` (6) och `sover_avstand` (3) på det som sover i
  `data/varelser.json`. Det läggs minst tre rutor från kistan, med fri
  sikt dit (`friRutaFran` i `lever.go`).
- När djupet vaknar sätts `Fast` och `Reser` (`hjartatVaknar`). Medan det
  reser sig rör det sig inte och slår inte (`foljHjartat` och striden
  ser på `Fast`), och vandraren hör det andas var 1,5 sekund. När det
  står upp skriker det och journalen säger "Det stora står upp och
  vänder sig mot dig." (`loggaReste`).
- Kameran skakar när djupet vaknar, också när det redan har dånat
  (`djupetVaknar` sätter `Danat` igen).
- Ser man det igen efter att det har vaknat kommer raderna i `vaken`, inte
  de om hur det ligger hoprullat.

### Steg 2: jakten upp

- Journalen säger om det kom upp nära eller långt bakom en
  (`foljer_nara`, 15 rutor, och `logg_hjartat_foljer_langt`).
- Minikartan visar en röd fläck (`sovaren` i `data/kartan.json`) där man
  hör det, eller i kanten åt det hållet, när djupet har vaknat och det
  är på samma nivå (`horSovaren` och `sovaren` i vyn).
- **Raset** (`rasaTrappan`, `kanRasa`): med spaden på sig och det som
  sover vaket längre ner blir handlingen "Rasa trappan (F)". Trappan ner
  blir golv (`Rasade` i vandringen, med i bilden), kompassen pekar inte
  dit, och det som sover kommer upp vid den närmaste andra trappan ner
  (`annanTrappa`), `foljer_sekunder` senare än annars. Det tar halva
  spadens grävtid.
- Varelserna blir oroliga när djupet vaknar, eftersom det räknas som
  dånet; det var redan så.
- `jakten_hjartat` i `data/musiken.json`, med en ny trumma som slår som
  ett hjärta (`hjart_trumma`), spelar när djupet har vaknat. Den finns i
  `ljudbilder.html`.

### Steg 3: valet syns

- Toppen: "415 guld · värt 3735 uppe · nivå 8" (`varde` i vyn, med
  `talet` och hjärtstenen).
- Hjärtstenen väger 6 och har `buren`, värden som gäller var man än bär
  föremålet (`varde` i `dockan.go`); kortet säger det.
- Krönikan säger "Väckte det som sov i hjärtat", "… och kom undan, men
  utan hjärtstenen" och "Stod på djupets botten och lät kistan vara"
  (`vackte` och `botten`), och de bästa vandringarna ", väckte djupet".

### Steg 4: provspelaren

- `-vander n`: den vänder hem när guldet är värt `n` uppe, eller på
  botten, och öppnar aldrig kistan i hjärtat. Den kommer ihåg att den har
  vänt.
- Den skriver talet för varje natt, talet i snitt, och hur många som kom
  upp från botten efter kistan och hur fort. Med spaden rasar den
  trappan bakom sig.
- Proven: `TestDetSomSoverReserSig`, `TestHjartatLiggerEnBitBort`,
  `TestRasaTrappan` och `TestHjartstenenLyser` (`hjartstenen_test.go`).
- `hjartat` i `.claude/launch.json` börjar på nivå 8 med spaden, och i
  webbläsaren sågs uppvaknandet, raderna, toppen, raset, fläcken på
  minikartan, jaktmusiken och krönikan.

### Mätningarna

`go run . -provspel 100 -natt 60`, före planen, efter steg 1 och efter
alla steg:

| | Uppe | Öppnade kistan | Kom upp från botten efter den | Upp med hjärtstenen | Dog av det som sover |
| - | -: | -: | -: | -: | -: |
| Före | 21 | 75 | – | 20 | 48 |
| Efter steg 1 | 45 | 75 | – | 44 | 27 |
| Efter alla steg | 33 | 75 | 61 | 32 | 39 |

Steg 3 gjorde det svårare igen: hjärtstenen väger, så man går
långsammare med mycket guld, och varelserna ser en längre. Av dem som
öppnar kistan kommer fyra av fem upp från botten, på 25 sekunder i snitt,
och knappt hälften kommer hela vägen upp med hjärtstenen. Det är målet i
steg 4. Nu dör de på vägen upp, inte vid kistan.

Valet, med samma 100 nätter:

| | Uppe | Djupast i snitt | Talet för dem som kom upp | Talet i snitt för alla |
| - | -: | -: | -: | -: |
| Tar hjärtstenen | 33 | 7,3 | 6502 | 2145 |
| Låter kistan vara (`-vander 1000000`) | 73 | 7,3 | 1986 | 1450 |
| Vänder vid 3000 | 73 | 7,2 | 1908 | 1393 |
| Vänder vid 1000 | 76 | 6,5 | 1325 | 1007 |

Den som tar hjärtstenen får i snitt ett högre tal, men dör dubbelt så
ofta. Den som låter kistan vara tar mer ur kistorna på vägen upp, men
utan stenens dubbla tal. Att vända tidigt är säkrast men ger minst. Det
är valet planen ville ha. Gränsen 3000 nås sällan före botten, så den
är nästan som att låta kistan vara.

### Provspelaren som gick vilse hem

Först tog 100 nätter med `-vander` runt en kvart. När provspelaren skulle
upp från en nivå där den inte kände någon väg upp, för att den kom dit
med gruvbanan eller genom en klyfta, gick den mot ingången överst, på en
annan nivå. Spelets vägsökning letade då igenom allt den kunde i varje
steg, och provspelaren stod kvar tills dånet öppnade ljusschaktet.

Nu väljer den aldrig ett mål på en annan nivå (`vagUpp`). Den går till
en uppgång den har sett, eller tillbaka dit den kom ner på nivån när det
är en trappa upp eller en ändstation med vagnen, och annars utforskar den
tills den ser en. 100 nätter med `-vander` tar nu en halv minut, som
utan. Siffrorna ovan är mätta efter rättelsen.
