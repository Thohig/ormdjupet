# Ljudet, musiken och pausmenyn

Användaren bad 2026-12-03 om förslag på ljud och musik, och om en
pausmeny med inställningar för bland annat ljudet och musiken. Samma kväll
sa hen ”gör alla steg, lös problem själv”, så frågorna löstes under
bygget (se Frågor och Det som blev). Allt är byggt.

## Det som finns nu

- Allt ljud görs i koden med Web Audio, utan ljudfiler
  (`klient/src/grund/ljud.ts`), och det ska det fortsätta att göra.
- Grunden kan mer än spelet använder: kanaler med egen styrka, filter och
  panorering, drön (`tonslinga`), brus utan slut (`brusslinga`), och en
  `Spelare` som spelar stycken skrivna som noter (`"F#5:2 A5:1 | A5:3"`)
  fras för fras. Den har också ett sparat val för ljud på eller av och en
  huvudvolym, men inget i spelet visar dem.
- Spelets ljud (`klient/src/ljuden.ts`) är ljuden genom väggarna:
  händelserna, varelsernas sysslor, djuren och främlingarna. Till det kommer
  droppar och drag i lobbyn och introt, och mullret i nedstigningen, vid
  dånet och efter vagnen. Recepten står i koden, inte i `data/`.
- Vandraren själv hörs nästan inte. Strid, skrik, fälla, klocka och ropet
  som tystnar är kvar från spelet för två och spelas bara som glimtar.
- Det finns ingen musik, och ingen paus som man väljer själv. Takten står
  bara still när spelarsidan är borta (`kollaPaus` i `grund/overtagande.go`).

## Ljuden

Allt nytt hörs svagare ju längre bort och kommer från sitt håll, som
ljuden genom väggarna gör. Ljuden ska vara korta och torra, så att
de inte tröttar efter en timme.

### Vandraren

- **Stegen**: mjuka steg som låter efter marken, sten i salarna och
  kryptorna, grus i gruvan, plask i det grunda vattnet och något
  blött i det levande. När man smyger hörs de knappt. De ska vara tysta
  nog att glömmas bort, och de följer stegen (tre takter).
- **Facklan**: ett fräs när den tänds, ett knaster som är svagare ju mer
  som har brunnit ner, och ett fräs som dör ut när den slocknar. En
  väggfackla knastrar svagt när man står nära.
- **Striden**: hugget som swischar, en träff som dunsar, en miss, hugget
  i ryggen med en egen skarp ton, trollstavens surr och smäll, och ett
  dovt slag när man förlorar ett hjärta. När det bara är ett hjärta kvar
  hörs hjärtat slå, lågt.
- **Varelserna**: ett kort skrik när en varelse ser en och börjar jaga
  (skriket som redan finns), och ropet som tystnar när den faller.
- **Kistorna och guldet**: ett knarrande lock, mynt som klingar när man
  tar guld, ett prassel när man tar ett föremål och en duns när man
  släpper det.
- **Föremålen**: en klunk när man dricker, ett vin när man kastar och en
  smäll där det landar, ett klick när en fälla läggs ut, dyrkarna som
  skrapar i gallret, spaden i gruset och kroken som tar fäste.
- **Trapporna**: ett eko nedåt när man går ner, och ett drag uppifrån
  när man går upp. Att komma upp ska kännas som luft.
- **Vilan**: ett lugnt andetag när ett hjärta kommer tillbaka.

### Gränssnittet

Ljudet för gränssnittet är lägre än de andra ljuden och har en egen
reglering.

- Spelkortet som vänds upp: ett papper. De stora korten har en djupare ton.
- Fönstren: läder som fälls ut och ihop.
- Pergamentet: ett pergament som rullas upp.
- Samtalet: en kort ton när det öppnas.

### Natten

- **Klockan** (som redan finns) slår långt bort när en tredjedel och två
  tredjedelar av natten har gått, och tre gånger strax före dånet. Då
  hör man tiden utan att titta på bågen.

## Stämningen

Under ljuden ligger en ton som inte tar slut, en **bädd**: ett drön och
brus i en egen kanal, som byts mjukt när man kommer in i ett nytt tema.

| Temat | Bädden |
| --- | --- |
| de gamla salarna | ett ihåligt drag genom valven, svagt |
| kryptorna | ett lågt drön som en orgel långt bort, och tystnad |
| gruvan | ett tungt brum, och då och då metall som slår mot metall |
| de våta grottorna | sorl av vatten, och dropparna som finns |
| svampdjupet | ett mjukt skimmer högt upp, som andas |
| det levande | en puls under golvet, långsam, och ett vått drön |

- **Längre ner** blir bädden lägre och mörkare: filtret stängs lite för
  varje nivå.
- **Facklan**: när den nästan har brunnit ut sluter sig ljudet runt en,
  som om mörkret kom närmare.
- **Efter dånet** ligger mullret kvar svagt under resten av natten.
- **I hjärtat** tystnar allt utom ett andetag, och efter att djupet har
  vaknat slår något, långt nere, fortare och fortare.

Siffrorna (toner, filter, styrka) läggs per tema i `data/kartan.json` eller
en ny fil (se Datan).

## Musiken

Musiken görs också i kod, med `Spelare` och noter i `data/`. Den ska vara
sparsam: djupet är tyst, och musiken är något man märker när den kommer.

- **Trappans visa** i lobbyn: en långsam melodi i moll, en luta eller en
  harpa ovanpå ett drön, som spelas fras för fras i slumpad ordning medan
  dropparna faller. Den tonar bort i nedstigningen.
- **I djupet**: ingen melodi hela tiden. En kort fras ur visan kommer då
  och då, ibland långt bort och filtrerad som om den hördes genom väggen,
  och oftare ju längre ner man är, men lägre och mer sönder.
- **Jakten**: när en varelse jagar en växer en låg puls och en dov trumma
  in under bädden, och de tonar bort när den ger upp eller faller. Det är
  musik, så den följer musikens reglage.
- **Den handelsresande** nynnar på en egen visa, som hörs genom väggarna
  när man kommer nära, med grundens kanal för musik från ett annat rum.
- **Korta fraser** (två till fyra sekunder) för det som ändrar vandringen:
  en ny djupaste nivå (en fras som går ner), hjärtstenen, att komma upp
  (visan i dur), döden (en fras som tystnar mitt i) och gryningen.

## Pausmenyn

### Att pausa

- **Esc** öppnar pausmenyn när inget annat är öppet. Är ett fönster,
  pergamentet eller samtalet öppet stänger Esc det först, som i dag. Esc
  igen, eller **Fortsätt**, stänger menyn.
- En sjätte ikon i knappraden, ett **kugghjul**, öppnar menyn också.
- **Takten står still** medan menyn är öppen, på samma sätt som när
  spelarsidan är borta. Grunden får ett sätt för en plats att be om paus
  (`kollaPaus` tar med det), och spelarsidan ber om den genom skalet. En
  paus ändrar inte vad som räknas i takter, så samma frö och samma
  önskemål ger fortfarande samma vandring. En omladdning tar bort pausen.
- Kartan står kvar bakom menyn, mörkare. Effekterna tystnar, och bädden
  och musiken spelar lågt.
- I lobbyn finns menyns inställningar bakom en knapp **Inställningar**
  under Gå ner, utan Fortsätt och utan det som gäller vandringen.

### Det som står i menyn

**Fortsätt**

**Ljudet**
- **Allt ljud**: ett reglage, och en ruta för att stänga av allt.
- **Musiken**: visan, jakten och de korta fraserna.
- **Stämningen**: bädden och ljuden genom väggarna.
- **Ljuden**: vandrarens ljud, striden och det man gör.
- **Gränssnittet**: korten, fönstren och pergamentet.

Varje reglage spelar ett prov när man släpper det, så att man hör vad det
gäller.

**Spelet**
- **Kameran**: Nära, Mellan eller Långt när vandringen börjar (i dag
  sparas den senaste).
- **Skakningar**: kameran skakar vid dånet, eller inte. Av från början
  för den som har valt mindre rörelse i datorn.
- **Minikartan** syns eller döljs (samma som M).
- **De nya raderna** på kartan, eller bara i journalen.
- **Spelkorten**: alla, bara de stora, eller inga (de står kvar i
  journalen).

**Tangenterna**: samma lista som frågetecknet visar.

**Berätta igen**: introt, som i lobbyn.

**Lämna vandringen** (se Frågor), med en fråga om man är säker.

Allt sparas i webbläsaren, i en nyckel för inställningarna, och gäller
direkt. Texterna står i `data/spelarsidan.json`.

## Datan

- **`data/ljuden.json`**: recepten för alla ljud, de som finns och de nya.
  Ett ljud är en lista med delar, var och en ett brus, en glidande ton
  eller en klocka med sina siffror, när den börjar och hur många gånger
  den upprepas. `klient/src/ljuden.ts` läser den i stället för att ha
  recepten i koden. Där står också vilken kanal varje ljud går till.
- **`data/musiken.json`**: visan, jaktens puls, den handelsresandes visa
  och de korta fraserna, som noter och ackord för `Spelare`, och
  bäddarna per tema.
- `verktyg/kontroll.sh` kontrollerar att varje ljud som spelet eller datan
  nämner finns i `ljuden.json`.
- En sida **`ljudbilder.html`**, som `kortbilder.html`, spelar alla ljud,
  bäddar och stycken med en knapp var, så att man kan lyssna och ändra.

## Stegen

Varje steg är en commit att prova.

1. **Pausmenyn och inställningarna.** Pausen i grunden, Esc och
   kugghjulet, menyn med Fortsätt, Tangenterna, Berätta igen och Spelet,
   och reglagen för ljudet med kanalerna, så att de styr de ljud som finns
   redan. Knappen Inställningar i lobbyn.
2. **Ljuden i datan.** Recepten flyttas till `data/ljuden.json`, och sidan
   `ljudbilder.html`. Inget låter annorlunda än förut.
3. **Vandrarens ljud.** Stegen, facklan, striden, kistorna, föremålen,
   trapporna, gränssnittet och klockan.
4. **Stämningen.** Bäddarna per tema och nivå, facklan som sluter sig,
   och mullret efter dånet.
5. **Musiken.** Trappans visa, fraserna i djupet, jakten, den
   handelsresandes visa och de korta fraserna.

## Frågor

Svaren, som bestämdes under bygget:

1. **Lämna vandringen** finns och räknas som att bli kvar. Krönikan säger
   att man lämnade vandringen.
2. **Musiken i djupet** är sparsam, som ovan.
3. **Stegen** hörs, med en ruta Stegen i menyn för den som tröttnar.
4. **Grafiken** får inga inställningar (struket av användaren samma kväll).
5. **Ingen tangent för tyst**: Allt ljud av finns bara i menyn.

Frågorna som de ställdes:

1. **Lämna vandringen**: ska den finnas? Förslaget är att den räknas som
   att bli kvar, som vid gryningen, och att krönikan säger att man gick
   därifrån. Eller ska man bara kunna lämna vandringen i lobbyn innan den
   har börjat?
2. **Musiken i djupet**: sparsamt som ovan, eller helt tyst med bara
   stämningen, så att musiken bara hörs i lobbyn och i de korta fraserna?
3. **Stegen**: ska vandrarens egna steg höras alls? De gör djupet levande
   men kan bli tjatiga, och de skulle få ett eget reglage eller en ruta.
4. **Grafiken** i menyn: ska den också ha inställningar för hur fint
   kartan ritas (skuggor, upplösning), för datorer som går trögt? Det är
   inte ljud, men menyn är rätt plats för det.
5. **En tangent för tyst**, som en genväg till Allt ljud av? M är upptagen
   av minikartan; förslaget är ingen tangent, bara menyn.

## Det som blev

- **Pausen** är grundens: en klient som har pausat räknas som borta
  (`pausa` i `grund/overtagande.go`), så takten står still som när fliken
  är dold, och samma frö ger samma vandring.
- **Lämna vandringen** är önskemålet `lamna`, som sätter `Lamnade`.
- **Ljudens grupper** heter musiken, stämningen, ljuden och gränssnittet,
  med var sitt reglage (`klient/src/installningar.ts`). Under pausen
  tystnar ljuden, och musiken och stämningen spelar lågt.
- **Vandrarens ljud** som spelet avgör (ett hugg, en klunk) kommer från Go
  med `vandrare.later`, i samma lista som ljuden genom väggarna; stegen,
  facklans knaster, hjärtat och klockan hör sidan själv
  (`klient/src/vandrarljud.ts`). `ljuden.go` ser att varje ljud som spelet
  och datan nämner finns.
- **Bädden** (`klient/src/badden.ts`) är stämningen per tema och för
  hjärtat, under `baddar` i `data/ljuden.json`.
- **Musiken** (`klient/src/musiken.ts`, `data/musiken.json`, kontrollen i
  `musiken.go`): visan i lobbyn, visan långt bort i djupet ungefär var
  annan minut överst och oftare längre ner, den handelsresandes visa inom
  `handlaren_rutor` rutor, jakten när en varelse jagar (`jagar` i
  varelsens vy) och fraserna för de stora korten: uppe, döden, gryningen
  och hjärtstenen, och en fras när man kommer djupare än förut.
