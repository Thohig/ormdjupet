# Djupet och tyngden

Användaren bad 2026-12-03 om förslag på punkt 1 och 3 i [todo.md](todo.md)
och om att utreda fynd 4 och 6 i [provspelet-5.md](provspelet-5.md), och
sedan om en plan. Användaren godkände planen samma dag och bad om alla
fyra stegen, "lös problem själv". Allt är byggt (Hur det blev, nederst).

## Det som utreddes

**Fynd 4, djupet är dödligt.** Varelserna blir inte starkare längre ner,
men fler: `bas` 0,3 plus `per_chunk_bort` 0,15 för varje chunk bort, och
varje nivå räknas som `avstand` 2 chunks längre bort. Nära där man kommer
in (`-simulera 200`):

| Nivå | Varelser per chunk |
| --- | --- |
| 1 | 0,56 |
| 2 | 0,90 |
| 3 | 1,24 |
| 4 | 1,54 |
| 8 | ungefär 2,8 (räknat) |

Från nivå 5 lottas benväktaren oftare, och i kryptorna tre gånger så
ofta. Mot en benväktare som jagar henom vinner vandraren 65 % och förlorar
3,5 av sina 5 liv (`-strid 2000`). Vilan ger ett liv på 20 sekunder, så
det tar 100 sekunder att få alla liv tillbaka, och den som jagas vilar
inte alls.

**Fynd 6, de bästa vandringarna.** `basta.ts` sorterar på nivån, sedan
guldet. En död har alltid 0 guld, så "nivå 4, 0 guld, dog" står före
"nivå 3, 500 guld, uppe". Spelet är att komma upp med guldet, så listan
belönar fel sak.

**Todo 1, ingen har spelat flera nivåer ner.** Det tar lång tid att gå
ner till nivå 5 för att pröva den, och provspelaren ligger bara i en
session.

**Todo 3, säcken blir full.** Säcken har ingen gräns för antalet, bara
tyngden: över `tyngd_grans` 10 tar varje steg `langsammare_per_tyngd`
0,5 takter till per tyngd, avrundat uppåt. Det man har på sig räknas med
(`tyngd` i `foremal.go`). Järnhjälm 3, ringbrynja 5, sköld 3, kortsvärd
2, kängor 2 och mantel 1 väger 16. Det är 6 över gränsen, och ett steg
tar då 6 takter i stället för 3, innan vandraren har tagit något. Redan
1 över gränsen gör steget en tredjedel långsammare.

## Stegen

Varje steg får en commit och ett stopp, som förut.

### 1. Tyngden

- Det man har på sig väger hälften: `tyngd_pa` 0,5 i
  `data/foremal.json`, en faktor på tyngden för det som sitter på dockan.
  Det i säcken väger fullt.
- `tyngd_grans` blir 12.
- Med det väger utrustningen ovan 8, och vandraren har 4 kvar till
  facklorna, guldet och det i säcken.
- Tyngden när man håller musen över säcken och raden för ett föremål
  räknas på samma sätt. Ett test provar tyngden med och utan något på sig.

### 2. De bästa vandringarna

- De som kom upp står först, efter nivån och sedan guldet. Sedan de som
  dog eller blev kvar, efter nivån.
- Listan som redan är sparad sorteras om när den läses, så att den gamla
  ordningen inte står kvar.

### 3. Att pröva djupt

- **`-niva N`** för den lokala servern, som `-natt`: vandringen börjar vid
  trappan upp på nivå N. Den sparas inte bland de bästa, och krönikan
  säger att den började på nivå N. Spelet på GitHub Pages får ingen sådan
  inställning.
- **Provspelaren** checkas in som `go run . -provspel 20`: den spelar så
  många nätter utan webbläsare, som i [provspelet-5.md](provspelet-5.md),
  och skriver hur djupt den kom, hur många som dog och på vilken nivå. Med
  `-niva` börjar den där. Den går efter vägen och inte fågelvägen, så att
  den hittar trapporna (todo 2).

### 4. Varelserna och vilan

Mätt med `-provspel` före och efter, och siffrorna står i Hur det blev.

- **Färre varelser längre ner:** `per_chunk_bort` 0,10 och `hogst` 3 i
  `data/varelser.json`. Nivå 8 får då ungefär 1,9 per chunk i stället
  för 2,8.
- **Vilan vid trappan:** i ett ingångsrum, där inga varelser finns, går
  vilan `vila_ingang` gånger fortare (`data/strid.json`, förslag 3). Trappan
  blir en plats att hämta andan på innan man går ner.
- **Läkedrycken oftare djupt nere:** en vikt till från 6 chunks bort, så
  att den lottas ungefär dubbelt så ofta från nivå 4.

Sedan spelar användaren från nivå 4 eller 5 med `-niva`, och det som
känns fel justeras i `data/`.

## Frågor

1. Ska gränsen vara 12, eller 15 så att mer får plats i säcken?
2. Ska vilan vid trappan vara tre gånger fortare, eller ska trappan ge
   tillbaka alla liv när man kommer ner?
3. Ska `-niva` bara finnas för den lokala servern, eller också bland
   inställningarna på spelarsidan?

## Hur det blev

**Steg 1** är byggt 2026-12-03. Frågorna var obesvarade, så det byggdes
som planen säger: `tyngd_pa` 0,5 och `tyngd_grans` 12. Tyngden räknas på
ett ställe (`tyngd` i `foremal.go`), så säcken, journalen och stegen
följer med. `TestTyngdenGorStegenLangsammare` provar att utrustningen
ovan väger 8 på sig och 16 i säcken, och att den inte gör stegen
långsammare.

**Steg 2** är byggt 2026-12-03. `battre` i `basta.ts` ordnar listan:
uppe först, sedan nivån, guldet och tiden. `lasBasta` sorterar också det
som redan är sparat. En vandring som tidigare föll ur de fem för att en
död stod före kommer inte tillbaka, eftersom bara fem sparas.

**Steg 3** är byggt 2026-12-03. Frågan om `-niva` var obesvarad, så den
finns bara för den lokala servern, som `-natt`.

- **`-niva N`** (`borjaPa` i `nivaer.go`): vandraren går ner genom den
  närmaste trappan ner på varje nivå tills hen är på nivå N, innan den
  första takten. Trapporna upp blir vägen hem, som om hen hade gått ner
  själv. Journalen säger det, krönikan skriver "Började på nivå N", och
  sidan sparar inte vandringen bland de bästa. `TestBorjaPaNiva`.
- **Provspelaren** (`provspel.go`, `go run . -provspel 20`) spelar en
  AI-plats i grunden genom `AIOnskan`, som spelet annars lämnar tom.
  Den behöver ingen webbläsare och ingen anslutning. Vägen hittar spelet
  självt (`m:x,y`), så den går inte vilse. Utöver hur varje natt slutade
  skriver den hur länge den var på varje nivå och hur många gånger den dog
  där per tio minuter, så att nivåerna går att jämföra fast den stannar
  olika länge. `TestProvspelaren`.

Före steg 4, 100 nätter på en timme (`go run . -provspel 100`, innan
provspelaren vände hem vid halva natten):

| Nivå | Minuter där | Dog | Dog per 10 minuter |
| --- | --- | --- | --- |
| 1 | 163 | 1 | 0,06 |
| 2 | 161 | 5 | 0,31 |
| 3 | 151 | 16 | 1,06 |
| 4 | 136 | 9 | 0,66 |
| 5 | 120 | 6 | 0,50 |
| 6 | 121 | 9 | 0,74 |
| 7 | 98 | 8 | 0,81 |
| 8 | 515 | 44 | 0,85 |

98 av 100 dog och 2 kom upp. Benväktaren dödade 47 gånger, ynglet 20,
fjällvakten 19 och gallgasten 12. Det som dödar är inte att nivåerna blir
farligare för varje steg, utan att provspelaren stannar: från nivå 3 är
det ungefär lika farligt per minut, och på nivå 8, den nedersta, går den
runt tills den dör eller djupet dånar. Nivå 3 sticker ut, där kryptorna
börjar och benväktaren lottas tre gånger så ofta.

**Steg 4** är byggt 2026-12-03. Frågan om vilan var obesvarad, så den
går tre gånger fortare, som planen säger.

- **Färre varelser:** `per_chunk_bort` 0,10 och `hogst` 3. Nära där man
  kommer in är det nu 0,46, 0,68, 0,90 och 1,10 varelser per chunk på
  nivå 1–4 (`-simulera 200`), i stället för 0,56, 0,90, 1,24 och 1,54.
- **Vilan vid trappan:** `vila_ingang` 3 i `data/strid.json`. I ett
  ingångsrum (`iIngangsrum` i `djupet.go`) ger vilan ett liv på knappt 7
  sekunder i stället för 20. `TestVilaVidTrappan`.
- **Läkedrycken:** vikten 6 från 6 chunks bort i stället för 3, alltså
  dubbelt så ofta från nivå 4.

Provspelaren vilar nu vid trappan den kom ner för, om den är inom 20
rutor, och vänder hem trappa för trappa när halva natten har gått. Båda
mätningarna nedan är gjorda med den, 100 nätter på en timme. Före är med
datafilerna från steg 3 och `vila_ingang` 1.

| Nivå | Dog per 10 minuter före | Efter |
| --- | --- | --- |
| 1 | 0,06 | 0,05 |
| 2 | 0,30 | 0,11 |
| 3 | 1,00 | 0,39 |
| 4 | 0,64 | 0,32 |
| 5 | 0,56 | 0,76 |
| 6 | 0,70 | 0,53 |
| 7 | 1,01 | 0,68 |
| 8 | 0,92 | 0,64 |

Före kom 6 av 100 upp, efter 15, och den djupaste nivån i snitt gick från
6,0 till 6,6. Nivå 5 blev inte lättare: där börjar benväktaren lottas
oftare även utanför kryptorna, och den dödade 44 av de 85 som dog. De
flesta dör på väg ner, före halva natten, och de som hinner vända kommer
oftast upp.

Provspelaren är enkel. Den slåss med allt som jagar den och flyr först
med ett liv kvar, fast benväktaren och fjällvakten är långsammare än
vandraren och går att springa ifrån. Siffrorna säger hur nivåerna står
sig mot varandra, och att ändringen hjälpte, men inte hur svårt det är
för en människa. Det är nästa sak att pröva, med `-niva 5`.

**Om det fortfarande är för svårt** är benväktaren nästa sak att ändra:
`vikter` i `data/varelser.json`, och faktorn 3 för den i kryptorna i
`data/djupet.json`.
