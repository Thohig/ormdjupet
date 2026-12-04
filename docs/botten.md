# Botten, ljudet och vägarna ner

Användaren bad 2026-12-03 om förslag på idéerna i [ideer.md](ideer.md),
utom händelserna som stänger vägar och ekot och golvet som vrider sig,
som ströks. Sedan bad hen om alla, "testa och lös problem själv". Planen
skrevs och byggdes i samma steg, ett i taget, med en commit för varje.
Allt är byggt (Hur det blev, nederst).

## 1. Varelserna hör vandraren

Värdet `ljud` lästes inte längre någonstans: det gällde hur långt den
andra spelaren hörde stegen genom väggarna. Därför gjorde de mjuka
stövlarna och Tystnaden ingenting, och ringbrynjan, de järnskodda
kängorna och den viskande kronan hade en nackdel som inte fanns.

- En varelse som inte jagar **hör** vandraren när hen tar ett steg inom
  `hor` rutor gånger vandrarens ljud (`data/varelser.json`), genom
  väggarna. Den går dit stegen hördes och ser sig om; ser den vandraren
  kan den jaga, som förut.
- Ljudet är 1 utan något på sig, och föremålen och dryckerna ändrar det
  som förut (faktorer).

## 2. Föremål som ändrar hur man spelar

- **Lockpipan** (en gång): varelserna inom ett antal rutor som inte
  jagar går dit vandraren stod när hen blåste. Man smyger förbi eller
  hugger i ryggen.
- **Rökpulvret** (en gång): varelserna som jagar tappar spåret, och en
  stund ser de vandraren först på nära håll.
- **Spaden**: gräver igenom en rasad port, som dyrkarna öppnar ett galler.
- **Kompassen**: en andra, kall pil på minikartan pekar mot den närmaste
  trappan ner.

## 3. Nivåer med egen karaktär

- Varje nivå får sina teman med vikter i `data/djupet.json`
  (`nivaer.teman`), i stället för att temat lottas efter avståndet:
  salarna och kryptorna överst, gruvan, grottorna, svampdjupet och sist
  **det levande**.
- **Det levande** är ett nytt tema: grottor av kött och revben, med
  väggar som andas (en händelse) och egen dekor i 3D.
- **Färre väggfacklor längre ner** (`nivaer.facklor`, en faktor per nivå).

## 4. Det som lever längst ner

- På den nedersta nivån har varje kvarter en **botten**: ett landmärke,
  **hjärtat**, med något stort som sover och en kista med mycket guld och
  **hjärtstenen**.
- Öppnar man den **vaknar djupet**: dånet kommer genast, men utan
  ljusschakt, så vägen hem är trapporna upp genom alla nivåer.
- Krönikan och de bästa vandringarna säger när man bar upp hjärtstenen.

## 5. Fler vägar ner

- Vid en **klyfta** (gruvans schakt och grottornas sprickor) tar N en ner.
  Utan kroken **hoppar** man: man landar en eller två nivåer ner och
  förlorar ett liv, men inte det sista. Med kroken **klättrar** man ner
  en nivå, och repet sitter kvar som en väg upp.
- Journalen säger åt vilket håll den närmaste trappan upp ligger, och
  pilen hem pekar bara på vägar upp på den nivå man är på.

## 6. Ett tal och en länk

- **Talet**: guldet man bar upp gånger 1 + en halv för varje nivå under
  den första, och dubbelt med hjärtstenen. Det står bredvid de bästa
  vandringarna, som behåller sin ordning.
- **Länken**: krönikan har en knapp som kopierar en länk med fröet och
  vandringen. Den som öppnar den ser vandringen i lobbyn och kan gå ner i
  samma djup.

## 7. Minikort i journalen

En rad i journalen som kom med ett spelkort får kortets lilla motiv
framför sig, som i krönikan, och ett klick visar kortet.

## Hur det blev

**Steg 1.** `horVandrare` i `varelser.go`: en varelse som inte jagar och
hör ett steg i takten går dit, inom `hor` 4 rutor gånger ljudet. Ljudet är
`varde(v, "ljud", 1)`: de mjuka stövlarna hörs inom 2 rutor, ringbrynjan
inom 8 och Tystnaden knappt alls. `TestVarelsenHor`. Med provspelaren
(100 nätter) blev det ingen skillnad, 85 dog med och utan hörseln: den
slåss med allt den ser och smyger aldrig, så det är för en människa
hörseln spelar roll.

**Steg 2.** Fyra föremål i `data/foremal.json`, med motiv i
`kortbilder.ts`:

- **Lockpipan** och **rökpulvret** är drycker som inte dricks: en dryck
  kan nu ha `locka` (rutor), `slappa`, `ord` (Blås, Kasta i stället för
  Drick) och `logg` (raden i journalen). `verkaPaVarelserna` i
  `drycker.go`. Rökpulvret ger också `syn_mot` −6 i tio sekunder.
- **Spaden** har värdet `grava` (sekunder) och gräver igenom en rasad port
  med F, på samma sätt som dyrkarna öppnar ett galler (`borjaDyrka` i
  `verkan.go`). Den är fyra gånger så vanlig i gruvan.
- **Kompassen** har värdet `kompass`: spelarvyn får `ner`, den närmaste
  trappan ner (`narmasteNer`), och minikartan ritar en mindre, kall pil
  dit (färgen `kompass` i `data/kartan.json`).

`TestSpaden` och `TestLockpipanOchRoken`. Provspelaren kastar rökpulver
när den har ett liv kvar och jagas.

**Steg 3.** `nivaer.teman` och `nivaer.facklor` i `data/djupet.json`:

| Nivå | Teman (vikter) | Väggfacklor |
| --- | --- | --- |
| 1 | salarna 3, kryptorna 1, gruvan 1 | alla |
| 2 | salarna 1, kryptorna 2, gruvan 1,5 | alla |
| 3 | kryptorna 1, gruvan 2, grottorna 1 | 0,9 |
| 4 | gruvan 1, grottorna 2, kryptorna 0,5 | 0,8 |
| 5 | grottorna 2, svampdjupet 1 | 0,7 |
| 6 | grottorna 1, svampdjupet 2 | 0,6 |
| 7 | svampdjupet 2, det levande 1 | 0,5 |
| 8 | det levande 3, svampdjupet 1 | 0,5 |

`traktFor` i `teman.go` tar nivåns vikter när den har några; annars
lottar den efter avståndet som förut. Väggfacklorna tas bort med en egen
slump (`delNivaFacklor`), utom i ingångsrummen.

**Det levande** är ett nytt tema: grottor i kött och mörkt rött, med
dekoren `revben`, `kott`, `sena` och `varblasa` (som lyser) i
`dekor.ts`, händelserna "andas" och "pulsen", fler yngel och krypare och
färre benväktare. Det har vikter efter avståndet bara för proven, som
lottar så (`provdata` stänger av nivåernas teman).

`TestNivaernasTeman`. Med provspelaren (100 nätter) gjorde de första
siffrorna, 0,3 väggfacklor på nivå 8 och benväktaren ×1,5 i det levande,
djupet för mörkt och farligt: 6 kom upp, och benväktaren dödade 62. Med
siffrorna i tabellen och benväktaren ×0,5 kom 11 upp, och nivå 8 är ungefär
som förut (0,76 döda per tio minuter mot 0,64).

**Steg 4.** På nivå 8 har varje kvarter en **botten** (`arBotten` i
`nivaer.go`, med en egen slump), inte i chunken med trappan upp. Där
ligger landmärket **hjärtat** (`data/platser.json`, `botten: true`): kött,
revben och varblåsor runt en kista med 400 guld och **hjärtstenen**
(halsen, ett liv till, tyngd 3). Öppnar man kistan **vaknar djupet**
(`djupetVaknar` i `natten.go`): journalen och ett stort kort säger det,
och dånet kommer genast om det inte redan har kommit, men inget
ljusschakt öppnas. Krönikan skriver "Bar upp hjärtstenen" för den som kom
upp med den. `TestBotten`.

Provspelaren går till den närmaste kistan i botten när den har utforskat
nivå 8 en stund (`narmasteBotten`), och vänder hem när djupet har vaknat.
Med 30 nätter på 30 minuter från nivå 8 öppnade den kistan 22 gånger och
kom upp med hjärtstenen 20 gånger; 21 av 30 kom upp. Vägen hem genom sju
nivåer är alltså möjlig, men det är den längsta vandringen i spelet.

**Steg 5.** Vid en klyfta (`vidKlyfta`, en av de åtta rutorna runt
vandraren) tar N en ner (`nerIKlyftan` i `nivaer.go`), och knappen heter
då "Ner i klyftan". Man landar på golvrutan närmast rakt under
(`landning`), aldrig på en kista eller en trappa.

- **Utan kroken** hoppar man en nivå, eller två med samma chans om det
  finns två till (taktslumpen), och förlorar ett liv om man har mer än
  ett.
- **Med kroken** klättrar man ner en nivå. Kroken blir kvar (`tappaKroken`,
  som också den smala klyftan använder), och **repet** hänger kvar:
  `Rep` i vandringen, som sparas i bilden, och en uppgång av sorten
  `repet` i chunken där det hänger. U där tar en upp till kanten man
  klättrade från.
- Efter ett hopp eller en klättring säger journalen åt vilket håll den
  närmaste trappan upp ligger, och den blir en väg hem som man hade sett
  den. `hem` tar nu bara vägar upp på nivån man är på, när den känner
  någon där.

Nedersta nivån har ingen botten under sig: där säger journalen att
klyftan tar slut i berget. `TestKlyftan`. Provspelaren använder inte
klyftorna.

**Steg 6.** **Talet** räknas i krönikan (`tal` i `kronika.go`, siffrorna i
`talet` i `data/kronikan.json`): guldet gånger 1 + 0,5 för varje nivå
under den första, och gånger 2 med hjärtstenen. 100 guld från nivå 3 ger
200, och kistan i botten med 400 guld från nivå 8 ger 3 600. Krönikan
skriver talet, och de bästa vandringarna har det efter raden, med "med
hjärtstenen" för den som bar upp den. Ordningen är som förut. `TestTalet`.
Sedan 2026-12-04 avgör talet ordningen bland dem som kom upp
([punkterna.md](punkterna.md), T2).

**Länken** (`klient/src/delad.ts`): krönikan har fröet, och knappen
Kopiera länken lägger spelets adress med vandringen efter # i urklippet,
som `#fro=123&niva=3&guld=500&hur=uppe&tal=1000`. Den som öppnar länken
ser vandringen i lobbyn med en knapp, Gå ner i samma djup, som sätter
fröet (`/spelledare/fro`) innan den går ner, och sedan tar bort # ur
adressen. Spelarsidan ligger i skalets ram, så den läser adressen i
fönstret överst, och grunden behåller nu # när den skickar sidan till
skalet. Samma frö ger samma djup; varelserna och slumpen i striden
beror också på vad man gör, så vandringen blir inte likadan.

**Steg 7.** När ett spelkort läggs får den senaste raden i vandrarens
journal från samma takt kortets nummer (`kortTillRad` i `spelkort.go`),
och spelarvyn skickar numren i `loggKort`. Sidan tar kortet ur de senaste
korten när raden kommer och sparar det med raden i journalen, så att en
omladdning har kvar det. Raden visar kortets motiv som ett litet
minikort efter tiden, och ett klick visar kortet stort, som i krönikan.
`TestKortIJournalen`.

## Vägen hem (2026-12-04)

T8 i [punkterna.md](punkterna.md): hur lång är vägen hem från hjärtat?
Provspelaren skriver nu när den väcker djupet (`väckte djupet efter
m:ss`) och hur lång tid vägen hem från hjärtat tog i snitt, för dem som
kom upp med hjärtstenen.

Med `go run . -provspel 30 -natt 60` från nivå 1 kom en upp och 29 dog.
Den kom i snitt ner till nivå 6,9, och 17 dog på nivå 8, 14 av dem av
det som sover. Tiden på nivå 1–7 var ungefär 280 minuter på 30 nätter,
så det tar runt tio minuter att komma ner till botten; natten räcker
alltså. Från nivå 8 (`-niva 8`) dog 29 av 30, 23 av dem av det som
sover.

Provspelaren öppnade aldrig kistan i hjärtat. Det berodde på två fel,
som rättades samma dag (förslag 1 B i todo.md, användaren 2026-12-04):

- **Provspelaren anföll det som sover.** Den anföll allt den såg inom
  tre rutor. Nu låter den det som sover vara, och när det har vaknat
  flyr den hemåt i stället för att slåss eller vila; den är snabbare
  (ett steg på 0,3 sekunder mot 0,75).
- **Vägen till kistan gick genom det som sover.** Ett steg mot en
  varelse är ett slag, också på väg till en annan ruta. Det gällde
  spelaren också: den som klickade på en ruta bortom en sovande varelse
  anföll den. Nu går vägen runt en varelse som inte jagar och inte är
  målet (`nastaRuta` och `stega` i `vandring.go`). Ett steg med
  piltangenterna, ett klick på varelsen och G anfaller som förut.
  `TestGaForbiDetSomSover`.

`-hjartat` (med `-provspel`) börjar på den nedersta nivån och går direkt
till kistan. Med `go run . -provspel 30 -hjartat -natt 60` öppnade
provspelaren kistan 26 gånger av 30 och kom upp med hjärtstenen 10
gånger. **Vägen hem tog 4:42 i snitt**, från nivå 8 till ytan. De flesta
som dog, dog av det som sover alldeles efter kistan, när de redan hade
förlorat liv.

Från nivå 1 (`-provspel 30 -natt 60`) kom provspelaren till hjärtat
efter ungefär tolv minuter, öppnade kistan 19 gånger och kom upp med den
3 gånger; vägen hem tog 5:52 i snitt. Natten på 60 minuter räcker alltså
gott: det svåra är det som sover och varelserna på vägen, inte tiden.
Siffrorna ändrades inte.

Repet, håven och spegeln sågs samma dag i webbläsaren, med ett frö där
en klyfta, djur och en gallgast ligger nära där vandringen börjar
(`-fro 2 -niva 2 -ge haven,spegel,klatterkrok,...`, `prova` i
`.claude/launch.json`). Håven fångade en råtta, kroken och repet tog
vandraren ner till nivå 3 och upp igen, och repet syns som en lina i
ljuset från klyftan. Kortet när man klättrar ner hade mörkrets motiv;
nu har det repets.

## Senare

Med nivåernas storlek ([storleken.md](storleken.md), 2026-12-04) finns
bara ett hjärta, mitt i den nedersta nivån, i stället för ett i varje
kvarter, och den som hoppar eller klättrar ner i en klyfta landar i den
närmaste chunken innanför när nivån under är smalare.
