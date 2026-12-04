# Nivåer med en storlek

Plan (2026-12-04): varje nivå får en begränsad storlek i chunks, med
berg runt om, i stället för att fortsätta åt alla håll. Godkänd av
användaren 2026-12-04, med svaren under Frågor.

## Hur det är idag

En nivå är ett band av chunks, `nivaer.band` (512) chunkrader högt och
utan slut i öster och väster (`niva` i `nivaer.go`). Chunkarna byggs från
fröet och sitt läge först när vandraren kommer nära, så djupet finns
bara där man har varit, men det tar aldrig slut. I praktiken är varje
nivå oändlig åt alla fyra håll.

Det får de här följderna:

- **Bort är också djupare.** Varelserna, kistorna, fällorna, temana,
  främlingarna och föremålen räknas efter `Avstand`, chunks till
  närmaste ingång plus `avstand` (2) per nivå. Den som går långt åt
  sidan på nivå 1 får det som på nivå 3, så sidledes är en andra väg
  ner som ingen trappa visar.
- **Inget tar slut.** Det finns alltid ett okänt till, och en nivå kan
  aldrig bli utforskad. Det man inte hittar kan man alltid leta efter
  längre bort, och det man flyr från kan man fly från hur långt som
  helst.
- **Allt finns i oändligt många.** En trappa ner i varje kvarter om 4 × 4
  chunks, en nedfart i varje kvarter på nivå 1–3, och på botten ett
  hjärta i varje kvarter. Ingen trappa och inget hjärta är *det*.
- **Ingen kant att orientera sig efter.** Pergamentet och minikartan har
  bara ingången och pilen hem. Man vet inte var på nivån man är,
  bara hur långt man är från där man kom ner.
- **Natten är den enda gränsen** för hur mycket man ser av en nivå.
- Minnet i fliken och bilden växer med hur långt man går, utan tak.

## Vad som blir annorlunda

En nivå blir en rektangel om `bredd × höjd` chunks, och utanför den är
berget. Kanterna mot berget har inga portar, så rummen och grottorna
vid kanten slutar i mur. Det ger:

- **En nivå man kan lära känna.** Den har ett hörn och en mitt, och man
  kan säga ”jag har sett det mesta här”. Pergamentet kan rita ramen, och
  toppen eller krönikan kan säga hur mycket av nivån man har sett.
- **Djupet är bara nedåt.** Inom en liten nivå blir avståndet till
  ingången litet, så rikedomen och faran kommer från nivån. Det gör
  trapporna viktigare: vill man ha mer måste man ner.
- **Färre av allt, och därför mer värt.** Några trappor ner per nivå i
  stället för oändligt många. Ett hjärta på botten, eller några, som är
  vandringens mål. En nivå kan få en handelsresande och ett landmärke
  som man vet finns någonstans.
- **Ingen flykt åt sidan.** Den som jagas kan inte springa ifrån
  varelserna hur långt som helst, och varelserna som hör vandraren hittar
  henom lättare på en liten nivå. Nivån blir tätare, och det är nog
  farligare.
- **Mätbart.** Provspelaren och `-simulera` kan räkna hela nivåer: hur
  många kistor, varelser och trappor varje nivå har, i stället för ett
  snitt per chunk.
- **Djupet är fortfarande oändligt**, men i fröna: varje vandring är ett
  nytt djup, inte en större nivå. Texterna som säger att spelet är en
  ”oändlig dungeon crawler” (CLAUDE.md, README) behöver ändras.

Det som kostar:

- Samma frö ger ett annat djup än förut, så länkar som redan är delade
  ger en annan vandring. De bästa vandringarna står kvar.
- Allt som lägger ut något på en annan nivå måste hålla sig innanför
  ramen där: trappan upp rakt under en trappa ner, ändstationen två eller
  tre nivåer under en nedfart, och dit man hoppar vid en klyfta.
  Ljusschaktet och golvet nära en ruta (`golvNara`) måste också hålla sig
  inom ramen.

## Två former

**A. Samma storlek på alla nivåer.** Varje nivå ligger rakt under den
ovanför, med samma ram. Enklast: allt som går rakt ner hamnar alltid
innanför.

**B. En tratt.** Nivåerna smalnar mot botten, och djupet drar ihop sig
runt hjärtat. Varje nivå ligger mitt under den ovanför. En trappa ner,
en nedfart eller en klyfta får bara stå där rutan under ligger innanför
nästa nivå (eller två, tre nivåer ner för vagnen), så att den yttre ringen
på en bredare nivå inte har några vägar ner. Det passar namnet och
hemligheten: något stort längst ner, och väggarna kommer närmare.

Användaren valde **B**, tratten (2026-12-04), med de här storlekarna som start (`nivaer.storlek`,
bredd och höjd i chunks per nivå):

| Nivå | Storlek | Chunks |
| ---: | :-----: | -----: |
| 1 | 9 × 7 | 63 |
| 2 | 8 × 7 | 56 |
| 3 | 7 × 6 | 42 |
| 4 | 7 × 6 | 42 |
| 5 | 6 × 5 | 30 |
| 6 | 5 × 5 | 25 |
| 7 | 4 × 4 | 16 |
| 8 | 3 × 3 | 9 |

En chunk är 32 × 32 rutor, och att gå tvärs över en tar ungefär tio
sekunder. Nivå 1 är då drygt en och en halv minut bred att gå rakt
igenom, men tar betydligt längre att utforska; på en natt om en timme
hinner man inte se allt på alla nivåer, och det ska man inte. Siffrorna
mäts med provspelaren i steg 2.

Nivå 1 har plats för båda ingångarna (generatorn lägger fortfarande två,
5–7 chunks isär), och ramen läggs runt dem.

## Stegen

### Steg 1: ramen

- `nivaer.storlek` i `data/djupet.json`, en storlek per nivå, med
  kontrollen. Utan `storlek` är nivåerna oändliga som förut, så att
  provet och simuleringen kan jämföra.
- `Djup.inom(cx, cy)`: om chunken ligger innanför sin nivås ram. En chunk
  utanför byggs som berg, och `kantportar` ger inga portar på en kant där
  den ena chunken ligger utanför.
- Trapporna ner, nedfarterna, klyftorna som tar en ner, hjärtat och
  `trappa_vid_ingangen` får bara stå där det de leder till ligger inom
  ramen på nivån under. `kvarter` gäller som förut, men ett kvarter som
  sticker ut över kanten lottar bara bland sina chunks innanför.
- En kontroll i testerna: för varje nivå, och för några frön, går det att
  nå minst en trappa ner från trappan upp, och från varje chunk går det
  att nå en väg upp (med de stängda portarna öppna).
- `-karta` ritar ramen, och `-simulera` säger hur många trappor ner,
  nedfarter, kistor och varelser varje nivå har.

### Steg 2: det som byggde på avståndet

- `Avstand` räknas inom ramen. Rikedomen och faran ska nu komma från
  nivån: höj `avstand` per nivå, eller räkna en nivå som ett fast
  avstånd plus lite för avståndet inom den, så att kanterna fortfarande
  är lite farligare än trappan.
- Provspelaren mäter nivå för nivå som i `docs/djupet-och-tyngden.md`:
  hur farlig varje nivå är, hur lång tid det tar att hitta trappan ner,
  och hur stor del av en nivå man ser på en natt. Storlekarna och
  siffrorna ändras efter det.
- Ljusschaktet läggs inom ramen.

### Steg 3: det man ser

- Berget utanför ramen ritas som berg på kartan, i minikartan och på
  pergamentet, så att kanten syns när man kommer dit.
- Pergamentet skriver hur mycket av nivån man har sett, och krönikan
  hur mycket av den djupaste nivån.
- Kartritaren kan sälja hela nivåns ram och var trapporna ner ligger.

### Steg 4 (om du vill): det en storlek gör möjligt

- Ett hjärta på botten, mitt i tratten, i stället för ett i varje
  kvarter.
- Varje nivå får ett bestämt antal av något: en handelsresande, ett
  landmärke, en trappa ner per kvarter men minst två.

## Så blev det

Allt byggdes 2026-12-04, i ett svep efter att användaren hade svarat.

- **Ramen** (`ram`, `ramFor`, `inom` i `nivaer.go`): varje nivå är
  centrerad under mitten mellan ingångarna, och den översta växer så att
  båda ingångarna har en chunk innanför kanten. Hörnen lottas bort upp
  till `horn` (2) chunks djupt, men aldrig så att nivån går isär eller en
  ingång hamnar i berget. En chunk utanför är berg (`sortBerg`), och
  `kantportar` ger inga portar mot den.
- **Trapporna ner** (`nerPaNiva`): en i varje kvarter som ramen rör vid,
  där en kan stå, och fler tills nivån har `minst_ner` (2). En trappa ner
  står bara där chunken under ligger innanför nivån under, och aldrig
  ovanför hjärtat. Under nivå 1 behöver den inte längre stå en bit från
  ingången rakt ovanför.
- **Gruvbanan**: en nedfart tar en färre nivåer ner om ändstationen
  annars skulle hamna i berget, och kvarterets nedfart står bara där två
  nivåer ner ligger innanför.
- **Klyftorna**: den som hoppar eller klättrar ner där nivån under är
  smalare landar i den närmaste chunken innanför (`narmastInom`).
- **Ljusschaktet** öppnas innanför ramen (`inomRutor`).
- **Hjärtat** ligger alltid i chunken mitt på botten (`arBotten`).
- **Ett landmärke och en handelsresande per nivå** (`minst_landmarken`,
  `minst_handlare`): får ingen chunk på nivån ett landmärke av sin egen
  slump får en lottad chunk ett (`tvingadPlats` i `platser.go`). Den
  handelsresande står bara i en lottad chunk på varje nivå
  (`handlarChunken` i `framlingar.go`), så att det finns precis en.
  Chunkar i berget lottar inga landmärken, så att de inte tar platsen
  från en granne innanför.
- **Avståndet** räknas som förut. Inom en liten nivå blir det kort, så
  rikedomen och faran kommer mest från nivån. Provspelaren visar att
  nivåerna är ungefär lika farliga som förut (se Mätningarna), så
  `avstand` står kvar på 2.
- **Pergamentet** skrafferar berget `berg_rutor` (3) rutor in från kanten
  mot en chunk där man har sett något, så att nivåns kant syns där man
  har varit, och skriver överst hur många procent av nivåns golv man har
  sett (`andelSedd`, `sedd` i vyn). Kartan i 3D och minikartan ritar
  berget som det okända, svart.
- **Krönikan** säger hur mycket man såg av den djupaste nivån.
- **Kartritarens karta** håller sig innanför nivån och ritar också in var
  trapporna ner på nivån är, med rummet runt dem.
- **`-simulera`** skriver vad varje hel nivå har, och **provspelaren**
  hur mycket av varje nivå den såg.
- **Proven**: `TestRamen`, `TestTratten` och `TestNivanHangerIhop`
  (`storleken_test.go`) provar kanten, att allt som leder ner landar
  innanför, att varje nivå har sina trappor, landmärket, den
  handelsresande och hjärtat, och att man når varje golvruta på varje
  nivå från där man kommer in. Proven av generatorn långt från
  ingångarna använder nivåer utan slut (`utanRam`).

### Mätningarna

`go run . -simulera 30`, hela nivåer i snitt:

| Nivå | Chunkar | Trappor ner | Nedfarter | Kistor | Varelser | Landmärken |
| ---: | ------: | ----------: | --------: | -----: | -------: | ---------: |
| 1 | 60,0 | 6,9 | 4,5 | 65,2 | 25,7 | 2,3 |
| 2 | 49,5 | 4,0 | 5,2 | 76,7 | 25,6 | 1,8 |
| 3 | 36,5 | 4,0 | 4,8 | 54,9 | 24,3 | 1,4 |
| 4 | 36,9 | 4,0 | 0,7 | 51,6 | 30,3 | 1,5 |
| 5 | 25,6 | 3,4 | 0,0 | 15,9 | 23,5 | 1,2 |
| 6 | 19,3 | 3,7 | 0,0 | 13,8 | 17,8 | 1,0 |
| 7 | 14,1 | 2,0 | 0,0 | 12,3 | 14,4 | 1,0 |
| 8 | 7,1 | 0,0 | 0,0 | 5,0 | 9,8 | 1,0 (hjärtat) |

`go run . -provspel 30 -natt 60`, före och efter ramen:

| | Uppe | Dog | Djupast i snitt | Kistan i hjärtat | Vägen hem från hjärtat |
| - | -: | -: | -: | -: | -: |
| Före | 5 | 25 | 7,2 | 19 | 5:52 |
| Efter | 6 | 24 | 7,2 | 22 | 4:31 |

Döda per tio minuter på nivå 1–7 är ungefär som förut, men nivå 8 är
farligare (4,1 mot 1,9), eftersom det som sover alltid ligger mitt i den
lilla nivån där man kommer ner. Provspelaren går nästan raka vägen ner
och ser 3–7 % av nivå 1–5 och 11–22 % av nivå 6–8; den som utforskar ser
mer.

### Är botten farligare? (2026-12-04)

Det stod i todo.md att botten är farligare med ramen. Mätt igen med
`go run . -provspel 100 -natt 60`, med och utan `storlek`:

| | Uppe | Dog på nivå 8 | Av det som sover | Kistan i hjärtat |
| - | -: | -: | -: | -: |
| Med ramen | 21 | 48 | 48 | 75 |
| Utan ramen | 22 | 39 | 36 | 56 |

Med 30 nätter dog provspelaren 16 gånger på nivå 8 både med och utan
ramen, men var där 33 minuter mot 83. Botten är alltså inte farligare.
Med ramen hittar man hjärtat fortare, så man är där kortare tid, och
döda per tio minuter blir fler fast lika många dör. Av dem som öppnar
kistan dör ungefär lika många med och utan ramen (64 % mot 70 %), nästan
alla av det som sover alldeles efteråt, som i [botten.md](botten.md),
Vägen hem. Lika många kommer upp. Därför ändrades inget.

## Frågor

1. Tratten (B) eller samma storlek på alla nivåer (A)? **Tratten**
   (användaren 2026-12-04).
2. Är storlekarna ovan rätt storleksordning? **Som förslaget**, och
   provspelaren justerar.
3. Ett hjärta på botten, eller ett per kvarter som idag? **Ett, mitt i.**
4. Ska kanten vara rak, eller ska hörnen vara bortlottade? **Bortlottade
   hörn**, så att nivån liknar en grotta mer än en rektangel.
5. Är det i sin ordning att länkar som redan är delade ger ett annat djup?
   **Ja.**
6. Ska CLAUDE.md och README sluta säga att spelet är oändligt? **Ja**:
   djupet är nytt för varje frö i stället.

Användaren svarade 2026-12-04 och bad att alla steg byggs i ett svep,
med problemen lösta under vägen.
