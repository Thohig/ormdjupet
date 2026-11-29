# Vandraren och varelserna

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt är byggt.

Det här är del **5b** av steg 5 i [forslag.md](forslag.md); del 5a,
sikten, står i [sikten.md](sikten.md). Målet är att djupet blir farligt
och värt att gå ner i: tre klasser att välja mellan, varelser som jagar i
takten, strid genom att gå mot dem, fällor, guld att ta med sig upp, och
att dö.

Innehållet börjar med Ormtornets: de fem varelserna med sina modeller och
sätt att dö, fällorna och striden med bara anfall
(`docs/bara-anfall.md` där). Allt anpassas till realtid och läggs i
Djupets `data/`.

## Det som syns när steget är klart

- **Klassvalet i lobbyn:** tre kort med namn, styrka och svaghet. Var och
  en väljer en klass innan ni går ner; AI-kamraten väljer själv. Figuren
  har klassens form och det klassen bär.
- **Varelserna** syns i facklans sken: Blekkryparen, Ormynglet,
  Fjällvakten, Gallgasten och Benväktaren, med Ormtornets modeller. De
  står eller vandrar tills de ser en vandrare och jagar sedan. Längre från
  ingångarna finns fler, och de farligare.
- **Strid:** man anfaller genom att gå mot en varelse. Ett slag tar en
  stund att ta om, olika länge för olika klasser. Varelsen slår tillbaka i
  sin egen takt. Liven syns som hjärtan bredvid facklans mätare.
- **Att dö:** den som förlorar sitt sista liv faller som i Ormtornet och
  är ute ur vandringen. Packningen, guldet och facklorna, blir liggande
  där, och den andra kan ta den genom att gå dit. Vandringen är slut när
  båda har gått upp eller dött.
- **Guldet:** varelser tappar guld när de dör, och kistor i salarna har
  guld, mer längre bort. Man öppnar en kista genom att stå vid den och
  trycka F. Det man bär när man går upp räknas, och loggen säger i slutet
  hur mycket var och en tog upp.
- **Fällorna** ligger på golvet och syns först när de är inom den egna
  facklans radie, vissa först när man står bredvid. Den som kliver på en
  gömd fälla utlöser den: pilar, ett golv som ger efter, en grop med ormar,
  dimma, en vindpust som släcker facklan, ett galler som håller en fast, en
  klocka som väcker varelserna runt omkring, och ett skinn som klistrar
  fast. En utlöst fälla syns för båda och utlöses inte igen.
- **Att vila:** den som inte har stridit på en stund får tillbaka ett liv
  i taget.
- **Mörkret biter:** när facklan har slocknat träffar varelserna lättare.
- **AI-kamraten** strider, flyr hem när liven tar slut, går runt fällor den
  har sett och tar guld.

## Klasserna

Tre klasser (användaren 2026-11-29): Legoknekten och Tjuven från
Ormtornet, och en ny, Magikern. Värdena står i `data/klasser.json`; alla
börjar med 4 liv.

| Klass | Styrka | Svaghet |
| --- | --- | --- |
| **Legoknekten** | Ett liv extra, slår hårdast och står bäst emot | Hittar bara hälften så mycket guld i kistorna |
| **Tjuven** | Smyger, så att varelserna ser hen två rutor senare; ser gömda fällor innan hen kliver på dem, öppnar kistor fortare och får en fjärdedel mer guld ur dem | Slår svagt (hade först ett liv mindre; ändrat i [losa-tradar.md](losa-tradar.md)) |
| **Magikern** | Slår på avstånd: träffar en varelse som syns inom fyra rutor, med ett tryck på den eller G för den närmaste | Ett liv mindre, svag i närstrid, och längre tid mellan slagen |

Magikern har ingen modell i Ormtornet och får en egen: lång kåpa, spetsig
hatt och en stav med ett ljus i toppen.

## Varelserna

- **Värdena** kommer från Ormtornet: liv, skada, kraft, försvar och guld.
  Lynne och vandrar blir hur gärna de jagar och vandrar, och nya värden
  säger hur fort de går (takter per steg), hur ofta de slår och hur långt
  de ser.
- **Var de finns:** generatorn lägger ut varelser per chunk, fler och
  farligare längre från ingångarna (vikter efter avstånd, som salar och
  grottor). Ingångsrummen har inga.
- **När de lever:** en chunks varelser vaknar första gången en vandrare
  kommer inom två chunks. Sedan finns de i vandringen och sparas i bilden.
  Varelser längre än två chunks från båda vandrarna står stilla, så att
  det inte kostar något.
- **Hur de rör sig:** en varelse som ser en vandrare (fri sikt inom sitt
  avstånd, och vandraren i ljus eller nära) jagar henom längs kortaste
  vägen; annars vandrar den ibland till en ruta nära. Ser den ingen på en
  stund går den tillbaka.
- **Det som skickas:** en varelse skickas bara när den syns, som den
  andra vandraren.

## Striden

- **Att anfalla:** ett steg mot en ruta där en varelse står blir ett slag,
  om det egna slaget är klart. Träffchansen är som i Ormtornet: `bas +
  per_steg × (kraft − försvar)`, inom gränserna (`data/strid.json`). En
  träff tar ett liv (varelsens skada när den slår).
- **Varelsen slår** när den står bredvid och dess slag är klart.
- **Mörkret:** utan tänd fackla får varelserna `morker_kraft` extra.
- **Att vila:** efter `vila_sekunder` utan strid får man tillbaka ett liv,
  sedan ett i taget med samma tid emellan.
- **Att dö:** liven tar slut, figuren faller, och vandraren är inte längre
  kvar i vandringen. Packningen blir liggande. Två vandrare slåss inte mot
  varandra; att gå mot den andra är att stanna, som nu.

## Guldet och kistorna

- **Varelserna** tappar sitt guld där de dör; man tar det genom att gå dit.
- **Kistorna** står i salarnas rum, oftare och rikare längre bort
  (`data/skatter.json`). Att öppna en tar några sekunder, och man måste
  stå still bredvid den.
- **Det man bär** syns bredvid hjärtana. Bara det man bär upp räknas.
- **Den dödas packning** är guldet och facklorna den döda bar, på rutan
  där hen föll. Förslaget lägger den under spåren i steg 6; den kommer hit
  eftersom döden kommer hit (fråga 4).
- Kistor som har öppnats, guld som har tagits och varelser som har dött
  är ändringar i djupet och sparas i bilden, som facklorna.

## Fällorna

Åtta av Ormtornets tio (fråga 5), med effekter i realtid, i
`data/fallor.json`:

| Fälla | Vad som händer |
| --- | --- |
| Pilar ur väggen | 2 skada |
| Ett golv som ger efter | 1 skada, och man står still en stund |
| En grop full av små ormar | 2 skada |
| En söt, gulgrön dimma | 1 skada, och man går långsammare en stund |
| En varm vindpust | Släcker facklan |
| Ett galler av järnstänger | Håller en fast i några sekunder |
| En väldig klocka | Väcker varelserna inom 15 rutor, som kommer |
| Ett genomskinligt skinn | Klistrar fast en en stund |

Generatorn lägger dem i korridorer och rum, fler längre bort. En fälla
syns när den är inom den egna facklans radie; de gömda syns först när man
står bredvid, och för Tjuven inom två rutor. AI:n går runt fällor den har
sett, och vägsökningen gör det också för människor.

## På kartan

- **Modellerna** för varelserna och fällorna, och klassernas former,
  kopieras från resten av Ormtornets `modeller.ts` till Djupets.
- **Hjärtan och guld** står bredvid facklans mätare, med fast bredd.
- **Ett slag** syns som en kort rörelse mot målet och en blinkning på den
  som träffas; en miss som ett svep. Döden är Ormtornets fall för varje
  varelse, och vandrarens fall framåt.
- **Packningar, guld och kistor** har egna enkla modeller.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/klasser.json` | De tre klasserna: namn, text, styrka, svaghet, liv, kraft, försvar, slagets tid och värdena för förmågorna |
| `data/varelser.json` | De fem varelserna: värden, fart, syn, hur de jagar och vandrar, vikter efter avstånd, och texterna när de dyker upp och dör |
| `data/fallor.json` | De åtta fällorna: effekt, skada, tid, hur gömda de är, och vikter efter avstånd |
| `data/strid.json` | Träffchansen, mörkrets övertag, vila och liv |
| `data/skatter.json` | Kistorna: hur ofta, hur mycket guld efter avstånd och hur länge de tar att öppna |
| `data/spelarsidan.json` | Klassvalet, hjärtana, guldet, striden, fällorna och döden |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar träffchansen, att ett steg mot en varelse blir
  ett slag, vilan, döden och packningen, att varelser jagar den de ser
  och inte den de inte ser, att fällor utlöses en gång och gömda syns
  rätt, kistorna, guldet som räknas när man går upp, och att samma frö
  ger samma vandring.
- **Simuleringen** med två AI-vandrare räknar också hur många som dör, av
  vad, hur mycket guld som kommer upp och hur länge striderna varar, per
  mötesläge och klass.
- **Robotarna** väljer klass och kontrollerar att varelser bara kommer
  när de syns.
- **Webbläsarprovet** väljer klass, ser en varelse och provar ett slag
  (med ett frö där en varelse står nära), och tar bilder.

## Stegen

Varje delsteg blir en commit, och jag stannar när allt är byggt.

1. **Klasserna:** data, klassvalet i lobbyn, värdena och klassernas
   former på kartan.
2. **Varelserna:** data, utplaceringen, att vakna, jaga och vandra, vad
   som skickas, modellerna.
3. **Striden och döden:** att anfalla, varelsernas slag, mörkret, vilan,
   döden, packningen och vandringens slut.
4. **Guldet:** kistorna, guldet från varelserna, det man bär och det som
   räknas uppe.
5. **Fällorna:** utplaceringen, att upptäcka och utlösa dem, effekterna och
   modellerna.
6. **AI:n, simuleringen, robotarna, webbläsarprovet och dokumentationen.**

### Så blev det

- **Delsteg 2 och 3 blev en commit**, eftersom en varelse som står i
  vägen stoppar en vandrare tills striden finns.
- **Magikern** blev starkare än i tabellen ovan, eftersom hen dog mest i
  simuleringen: kraft 3, räckvidd fem rutor, ett slag i sekunden, men 2
  mindre i kraft på nära håll. Hen dör fortfarande oftast, eftersom AI:n
  inte håller avståndet.
- **Balansen** efter simuleringen: färre varelser nära ingångarna, lägre
  träffchans i grunden, varelser som ger upp 14 rutor hemifrån, och en AI
  som flyr hem vid halva liven och slår tillbaka mot den som står
  bredvid. Med `-simulera 60 -ai 2` dör 19–23 av 60 i varje mötesläge:
  Legoknekten 1–4 av 21, Tjuven 6–7 av 16 och Magikern 11–12 av 23.
  Guldet som kommer upp är i mitten 45–57.
- **F** öppnar en kista före en väggfackla, och generatorn ställer aldrig
  en kista framför en fackla.
- **Webbläsarprovet** provar slaget bara när en varelse syns. Ingångsrummen
  har inga, så det blir oftast en observation; robotarna och Go-testerna
  provar striden.

## Frågor och förslag

1. **Vilka klasser?** *Bestämt 2026-11-29:* Legoknekten, Tjuven och en ny
   Magiker; tre räcker.
2. **Guld och kistor nu?** *Förslag:* ja. Utan något att ta med sig upp
   finns ingen anledning att gå djupt, och döden kostar ingenting.
3. **Läkning.** *Förslag:* vila: ett liv i taget efter 20 sekunder utan
   strid. Inga drycker än.
4. **Den dödas packning nu?** *Förslag:* ja, enkelt: guldet och facklorna
   på rutan där vandraren föll, och den andra tar dem genom att gå dit.
   Viskningen och resten av spåren kommer i steg 6.
5. **Fällorna.** *Förslag:* de åtta i tabellen. Ekot och golvet som vrider
   sig passar sämre i realtid och väntar.
6. **Kan vandrarna skada varandra?** *Förslag:* nej. Spelet är samarbete,
   och att gå mot den andra är att stanna, som nu.
7. **Varelser långt bort.** *Förslag:* de står stilla när ingen vandrare
   är inom två chunks, så att det kostar lite i skalets flik. De rör sig
   igen när någon kommer nära.
