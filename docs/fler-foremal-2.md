# Förslag: fler föremål, och fler sätt att använda dem

Användaren bad 2026-12-03 om förslag på fler föremål och sätt att använda
dem. Det här är ett förslag. Inget byggs innan användaren har svarat på
frågorna längst ner.

## Hur det är i dag

Det finns 37 föremål att hitta i `data/foremal.json`. Nästan alla används på ett av
två sätt:

- **Man har dem på sig** (`pa:id`), och de lägger sina värden till
  vandrarens: försvar, kraft, ljud, radie och så vidare. Några vänder
  eller är förbannade ([fler-foremal.md](fler-foremal.md)).
- **Man dricker dem** (`pa:id` på en dryck): en gång, genast eller en
  stund. Lockpipan och rökpulvret är drycker som inte dricks, men de
  verkar också bara där man står.

Tre föremål gör något med djupet: dyrkarna öppnar ett galler, spaden
gräver igenom ett ras och kroken blir en bro. De verkar när man står vid
gallret, raset eller klyftan och trycker F, och vandraren gör inget val.

Det som saknas är föremål man **riktar**, föremål man **lämnar efter
sig** och föremål som har med det nya i djupet att göra: djuren,
sysslorna, ljuden och väggfacklorna som slocknar
([djupet-lever.md](djupet-lever.md)).

Några namn finns redan som rekvisita i `klient/src/modeller.ts`, som
kastkniven, spegeln, timglaset och benluren. De har ingen regel i
spelet, men modellerna kan användas.

## Det som gäller allt

- Allt innehåll ligger i `data/foremal.json`, med nya egenskaper bredvid
  `dryck`: `kast`, `ut`, `fangar`, `blanda` och `pa_djupet`. Koden kan
  sätten att använda föremålen, och datan säger vilka föremål som kan
  vad.
- Varje nytt sätt att använda ett föremål är ett nytt önskemål.
  Önskemålen tas emot mellan takterna som förut, och samma frö och samma
  önskemål ger samma vandring.
- Det man har lagt ut, kastat eller fångat är med i bilden.
- Gränssnittet följer [granssnittet.md](granssnittet.md): man drar
  föremålen ur säcken som i dag. Det kommer inga nya fönster, men kistans
  fönster och samtalet visar de nya föremålen som vanligt.

## A. Att kasta på en ruta

I dag faller det man drar ut ur säcken på golvet där man står (`s:id`).
Förslaget är att man kan **släppa det på kartan**. Ett föremål med `kast`
som släpps på en ruta man ser, högst `kast.rutor` bort, **kastas** dit
(`kk:id,x,y`). Det flyger i en båge, landar, och gör det det ska där. Allt
annat faller vid fötterna som förut. Lockpipan och rökpulvret får `kast`,
så att man kan locka varelserna till ett annat rum än det man står i.

- **Kastkniven** (3 i ett knippe): slår en varelse på avstånd, som
  trollstaven men med kraften 1. Kniven blir liggande där och får tas upp
  igen. Den är svagare än staven men kan användas med en sköld.
- **Bete**, en bit torkat kött: varelsen som ser eller hör det får
  sysslan **äter** i 30 sekunder och går dit. Den som äter ser sämre och
  vänder ryggen till, så att man kommer förbi eller hugger i ryggen.
- **Brandflaskan**: elden brinner på rutan och de närmaste i 15 sekunder.
  Varelserna går inte igenom den och djuren flyr. En väggfackla i elden
  tänds igen, och det är det enda sättet att tända väggfacklorna när de
  har slocknat i natten.
- **Benluren** (blåses, kastas inte, men verkar på avstånd): alla djur
  inom 12 rutor flyr åt alla håll, och varelserna som sover vaknar. Den
  är bra för att skrämma upp en flock så att man vet var den är, och
  farlig nära det som sover.

## B. Att lägga ut

Föremål med `ut` **läggs ut** på rutan man står på (`u:id`). De blir
kvar, syns som spår på kartan och verkar på det som kommer dit.
Varelserna känner inte till dem, så de är fällor för varelserna.

- **Snubbeltråden**: den första varelsen som går över den faller och
  ligger stilla i 3 sekunder, och det hörs. Tråden är sedan förbrukad.
- **Björnsaxen**: håller den första varelsen fast i 10 sekunder och
  skadar den med 1. Den är tung. Man känner till sina egna fällor och
  går runt dem (fråga 6).
- **Bjällran**: en tråd med en bjällra. Den ringer när något går förbi,
  varelse eller djur, och man hör det med riktning var man än är på
  samma nivå. Den är ett larm vid vägen tillbaka.
- **Saltpåsen**: en linje av salt över gången. Gallgasten och det som
  sover går inte över den. Saltet räcker till tre linjer.
- **Kritan**: en pil på golvet åt det håll man pekar. Den syns på
  kartan och på pergamentet, och man ser den på långt håll i facklans
  sken. Den är till för att hitta tillbaka utan pergamentet, och den tar
  aldrig slut.

## C. Att fånga djur

Djuren i [djupet-lever.md](djupet-lever.md) flyr bara. Med **håven** (i
höger hand) fångar man ett djur man går in i, och det hamnar i säcken
som ett föremål. Varje djur gör något när man släpper det eller ger
bort det:

- **Fladdermusen** man släpper flyger mot närmaste väg upp och syns en
  stund på minikartan. Det är ett sätt att hitta hem utan att ha sett
  vägen.
- **Råttan** man släpper springer bort, och varelserna som äter går
  efter den. Den är levande bete.
- **Kräftan** kan ätas: ett liv tillbaka, men bara när man står i ett
  ingångsrum och vilar.
- **Masken** säljs till den handelsresande för guld, eller ges till den
  som lyssnar, som säger något om det som sover.

Ett djur i säcken lever i fem minuter. Sedan är det dött och ingenting
värt.

**Kanariefågeln i bur** (gruvan, kistorna) fångas inte, den hittas. Den
sjunger så länge ingen vaken varelse är inom 8 rutor och tystnar annars,
också bakom väggarna. Den är en varning, som i gruvorna. Om man blir
slagen när man bär den kan den dö.

## D. Att blanda

Två föremål kan bli ett nytt. Man drar det ena på det andra i säcken
(`b:id,id`). Recepten står i `data/foremal.json` under `blanda`:

| Det ena | Det andra | Blir |
| --- | --- | --- |
| fackelolja | en trasa | brandflaska |
| bitter rot | svampbrygd | en svampbrygd som alltid blir värmen |
| salt | en tom flaska | vigt vatten, som skadar gallgasten när man kastar det |
| kött | lockpipan | bete som hörs (varelserna hör det på dubbelt så långt håll) |
| en släckt fackla | fackelolja | en fackla som brinner i nio minuter |

Ett recept man inte känner till står inte någonstans. Man får prova, och
journalen skriver en rad när det blir något. Det som inte går ihop
händer ingenting med.

**Trasan** och **den tomma flaskan** är nya, vanliga och lätta, och
duger inte till något annat. Den tomma flaskan blir kvar när man har
druckit en dryck, och det gör att man har något att blanda i.

## E. Att använda på djupet

F gör i dag det som går att göra där man står. Några föremål ger F mer
att göra, när man har dem i säcken eller i handen:

- **Fackelolja på en släckt väggfackla** tänder den igen i tre minuter.
- **Spegeln**, i vänster hand: håller man den mot gallgasten flyr den.
  Står man vid en dörröppning visar den rummet bakom hörnet, som om man
  såg dit, i en sekund. Spegeln spricker efter fem gånger.
- **Timglaset**: vänder man det står natten still i 30 sekunder medan
  allt annat går. Det går en gång per vandring. Efter dånet går det inte
  att vända.
- **Repet** (inte kroken): knutet vid en trappa ner gör det trappan upp
  under till en väg man kan gå upp genom samma natt, också om man inte
  har sett den. Repet blir kvar där.

## Datan

`data/foremal.json` får nya egenskaper på föremålen:

- `kast`: `{ "rutor": 5, "verkan": "kniv" | "bete" | "eld" | "locka" | "rok", ... }`
- `ut`: `{ "verkan": "snubbla" | "sax" | "bjallra" | "salt" | "krita", "ganger": 3 }`
- `fangar`: på håven; djuren får `foremal` i `data/djuren.json`, som säger
  vilket föremål de blir.
- `blanda`: en lista med recept, `{ "av": ["fackelolja", "trasa"], "blir": "brandflaska" }`.
- `pa_djupet`: vad F gör med föremålet, `{ "pa": "vaggfackla" | "gallgast" | "trappa", ... }`.

Varelserna får `fruktar` (salt, spegel) och `ater` (bete), så att det går
att ändra vilka som bryr sig om vad.

## Stegen

1. **Att kasta** (A): att släppa på kartan, kastkniven, betet och
   brandflaskan, och lockpipan och rökpulvret på avstånd. Det ger mest
   nytt med minst kod.
2. **Att lägga ut** (B): snubbeltråden, björnsaxen, bjällran, saltet och
   kritan.
3. **Att fånga djur** (C): håven, djuren i säcken och kanariefågeln.
4. **Att blanda** (D): recepten, trasan och den tomma flaskan.
5. **Att använda på djupet** (E): oljan, spegeln, timglaset och repet.

Varje steg är en egen commit, och användaren provar mellan dem.

## Prova

- Tester i Go: att ett kast bara går till en ruta man ser och inte
  längre än `rutor`, att betet ändrar sysslan, att en fälla bara slår
  till en gång, att ett recept bara blir det det ska, och att allt nytt
  överlever bilden.
- `-strid` med kastkniven och björnsaxen, mot varelserna på varje nivå.
- `-provspel` före och efter steg 1 och 2. Provspelaren använder inte
  föremålen själv, så det säger mest om att inget har gått sönder.
- Hur det känns att sikta och lägga ut får användaren pröva.

## Frågor

1. **Vilka steg**, och i vilken ordning? Ska alla fem med?
2. **Att sikta.** Är det rätt att släppa föremålet på kartan, eller ska
   det vara en tangent och ett klick?
3. **Att blanda.** Ska recepten vara hemliga tills man har provat, eller
   stå i journalen eller hos kartritaren? Repot är publikt, så den som
   vill kan läsa dem i `data/`.
4. **Djuren som föremål.** Är det rätt att de dör efter fem minuter i
   säcken? Ska kanariefågeln kunna dö?
5. **Timglaset och repet** gör natten och vägen upp lättare. Ska de vara
   med, eller bara längre ner?
6. **Fällorna.** Ska man kunna gå i sina egna fällor?
7. **Hur många** av de nya ska finnas i kistorna? Ett förslag är att de
   tar en fjärdedel av det man hittar, och att den handelsresande säljer
   dem.
