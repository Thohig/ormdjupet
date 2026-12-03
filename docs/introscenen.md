# Förslag: trappans topp för en vandrare, med en försmak av djupet

Användaren skrev 2026-12-03: ”introscenen är bra. men ge ett förslag om
att anpassa den till en vandrare och att den ger mer försmak av vilka
monster/fällor/miljöer som finns i spelet.”

Med introscenen menas här **trappans topp**, scenen bakom lobbyn
(`klient/src/lobbyscen.ts`, [lobbyn.md](lobbyn.md)), som byggdes för två
(fråga 1). Introt och nedstigningen i [stamningen.md](stamningen.md)
står kvar som de är; de har redan bara en som går ner.

Det här är ett förslag. Inget byggs innan användaren har svarat.

## Hur det är i dag

- Scenen har **två platser** (`PLATSER`) och ritar en figur per plats i
  lobbyn. Med spelet för en står vandraren på den vänstra platsen, en bit
  från mitten, och den högra är tom.
- **Facklan säger läget**: tänd för den som är redo, osande för den som
  väntar och släckt för den som är borta. Det kommer från de två
  spelarnas Redo, som inte finns längre; vandraren har alltid tänd
  fackla, och koden för de andra lägena används inte.
- Figuren är redan vandraren (`M.vandrare("vandraren", …)`), i kappa och
  luva med skölden på ryggen, men i **platsens färg**, som var till för
  att skilja två åt.
- **Kameran** står nedanför i trappan och tittar upp, och trappan går ner
  i ett mörker där inget finns. Djupet syns bara som mörker och damm.

## 1. En vandrare

- **En figur, mitt på avsatsen**, med facklan i vänster hand och skölden
  på ryggen. Platserna, facklans tre lägen och kartan över figurer tas
  bort; scenen får en vandrare och en fackla som alltid brinner.
- **Namnet** (det slumpade, som ”Jorun Lättfot”) står under som i dag,
  i vandrarens egen färg i stället för platsens (fråga 2).
- **Vandraren lever lite** medan man väntar: höjer facklan mot trappan
  då och då, vänder huvudet när något rör sig nere i mörkret (del 2),
  och flyttar vikten. Små rörelser i `modeller.ts`-figuren, inga nya
  modeller.
- **Gå ner:** vandraren går ner för trappan ensam och facklans sken
  följer med ner, så att glimtarna i del 2 lyses upp en sista gång när hen
  går förbi. Sedan nedstigningen som i dag.
- `uppdatera` tar emot en vandrare i stället för en lista, och
  `spelarsida.ts` skickar bara namnet. Webbläsarprovet läser en figur.

## 2. En försmak av djupet

Trappan får något att visa på vägen ner, i stället för bara mörker.
Allt byggs av det som redan finns: varelserna i `modeller.ts`
(`varelse`), fällorna (`falla`), dekoren i `dekor.ts` (`dekorDelar`) och
temanas färger i `data/kartan.json`. Inget nytt ritas för hand.

Stämningen gäller här också: scenen **antyder** och säger inget. Inga
namn på varelserna står i scenen, inga texter förklarar, och det som
finns längst ner (hjärtat, det som lever) syns aldrig, bara anas.

### a. Djupets lager längs trappan

Trappan blir längre och går ner genom **temana i den ordning de kommer**
nivå för nivå (`nivaer.teman` i `data/djupet.json`): överst salarnas
murverk, sedan kryptornas ben och urnor, gruvans stöttor och räls,
grottornas droppsten och kristaller, svampdjupets lysande svampar, och
längst ner i mörkret något som ser ut som revben och kött från det
levande. Varje lager är några trappsteg med temats färger på mur och
golv och två–tre saker ur temats dekor (`teman[].dekor.typer`).

Det nedersta syns bara som skenet från svamparna och kristallerna, och
en kontur. Kameran sjunker sakta längs trappan och stiger igen, en gång
i minuten eller så, så att man ser lagren ett i taget och aldrig hela
vägen ner.

### b. Det som rör sig

Då och då händer **en glimt** i mörkret nedanför facklans sken, en åt
gången, var tjugonde sekund eller så:

- **en varelse**: en blekkrypare som kryper över ett trappsteg och in i
  en springa, en gallgast som glider förbi i sitt gröna sken, en
  fjällvakt som står orörlig i en nisch och syns först när facklan
  fladdrar, eller två ögon som glimmar till och slocknar;
- **en fälla**: pilar som sticker ut ur muren, ett galler som faller med
  ett skrammel, ett trappsteg som rasar ner i mörkret, eller dimma som
  väller upp;
- **djupet självt**: dammet som sipprar från taket, vattnet som krusar
  sig, och sällan ett lågt dån och ett skakande, som raderna i
  `data/stamningen.json`.

Varelserna och fällorna följer sitt djup: de grunda (blekkryparen,
pilarna) syns högt upp och ofta, de djupa (benväktaren, gallgasten) bara
långt ner och sällan. Ormynglet och ormgropen syns aldrig, eller bara
som något långt som drar sig undan (fråga 5), så att hemligheten står
kvar.

Varje glimt har ett eget **ljud** med det som finns i `grund/ljud.ts`:
skrapet av ben, gallret, stenen som rasar. Ljudet följer
ljudinställningen, som droppen och draget i dag.

### c. Fröet

Vilka glimtar och dekorer som kommer, och i vilken ordning, lottas ur
**fröet för vandringen**, så att två kvällar inte ser likadana ut och
samma frö visar samma trappa. Två sätt (fråga 3):

1. **Scenen lottar själv** ur `data/` med fröet: temana i nivåernas
   ordning, varelserna och fällorna efter sina vikter. Enkelt, men det
   man ser säger inget om just den här vandringen.
2. **Spelet säger vad som väntar**: lobbyns vy får en liten **försmak**
   från Go, räknad ur samma djup som vandringen: temat vid ingången och
   på de närmaste nivåerna, en varelse och en fälla som faktiskt finns
   nära ingången. Trappan blir då en verklig försmak av natten. Det
   kräver att fröet och försmaken går med i lobbyns vy och i bilden.

### d. Datan

En ny del `lobbyn.glimtar` i `data/kartan.json` (eller en egen fil,
`data/lobbyn.json`):

- lagren: vilket tema och hur många trappsteg, och vilka dekortyper;
- glimtarna: varelse eller fälla, på vilket lager, hur ofta (vikt), vad
  den gör (kryper förbi, står still, glimmar) och vilket ljud;
- hur ofta en glimt kommer, och hur länge kameran stannar vid ett lager.

Allt kan ändras utan att röra koden, och inget av det är hemligt.

## Stegen

1. **En vandrare.** En figur mitt på avsatsen, utan platserna och
   facklans lägen, med de små rörelserna och nedgången ensam.
   `lobbyscen.ts`, `spelarsida.ts` och webbläsarprovet. En commit.
2. **Lagren.** Trappan genom temana, med dekoren och kameran som sjunker
   och stiger, och datan för lagren. En commit.
3. **Glimtarna.** Varelserna, fällorna och djupets egna rörelser, med
   ljuden och datan, lottade ur fröet. En commit.
4. **Försmaken från spelet** (bara om användaren väljer det i fråga 3):
   fröet och försmaken i lobbyns vy från Go, i bilden, och scenen som
   visar den. En commit.

## Prova

- Kontrollen före varje commit.
- Webbläsarprovet före en push: en figur i lobbyn, bilden ”trappan”, och
  hur lång tid en bildruta tar. Lagren och glimtarna lägger till
  modeller och ljus, så bildrutan får inte bli mycket längre än i dag
  (33 ms). Glimtarna ritas bara medan de syns.
- Att samma frö visar samma trappa, och ett annat en annan.

## Frågor

1. **Vilken scen?** Det här förslaget gäller trappans topp bakom lobbyn.
   Menade du i stället introt, raderna i mörkret första gången, eller
   nedstigningen när man går ner? *Förslag:* trappans topp.
2. **Vandrarens färg:** en egen färg för vandraren (kappans bruna och
   sköldens), eller platsfärgen som i dag? *Förslag:* en egen, i
   `data/kartan.json`.
3. **Fröet:** ska scenen lotta själv ur `data/` (1), eller visa vad som
   faktiskt väntar i vandringens djup (2)? *Förslag:* 1 först, i steg 2
   och 3, och 2 som steg 4 om du vill ha det.
4. **Hur mycket ska synas?** Lagren hela vägen ner till det levande, eller
   bara de tre översta nivåernas teman, så att resten blir en
   överraskning? *Förslag:* alla lager, men de djupaste bara som sken och
   konturer.
5. **Ormarna:** stämningen nämner aldrig ormar. Ska ormynglet och
   ormgropen synas i trappan? *Förslag:* nej, bara något långt som drar
   sig undan i mörkret.
6. **Hur ofta:** en glimt var tjugonde sekund, eller sällan nog att man
   blir glad när man ser en? *Förslag:* 15–30 sekunder, lottat.

## Hur det blev

Användaren sa 2026-12-03 ”gör alla fyra steg. lös problem själv”, alltså
med förslagen i Frågor: trappans topp, en egen färg för vandraren i datan,
fröet först i scenen och sedan från spelet, alla lager med de djupaste
bara som sken, ormarna aldrig som ormar, och en glimt var 15–30 sekund.
Allt är byggt.

- **En vandrare** (`f74c484`): en figur på avsatsen med facklan som alltid
  brinner, och små rörelser medan hen väntar. Färgen står i
  `data/lobbyn.json` och är samma som på kartan, så att vandraren ser
  likadan ut i lobbyn och nere. Platserna och facklans tre lägen är borta.
- **Lagren** (`9c8307b`): kameran står nu bakom vandraren och tittar ner
  i trappan, i stället för nedanför och upp, för att man ska se djupet.
  Trappan går ner genom ett lager för nivå 1, 2, 3, 5, 6 och 8, med
  temats murar, golv, fem till åtta saker ur temats dekor och en
  väggfackla eller skenet från det som lyser. Det som lyser syns genom
  dimman, så de djupaste lagren syns bara som sken. Scenen har en egen
  dimma, längre än kartans. Mellan 800 och 1100 punkter skjuts scenen
  uppåt, som den skjuts åt vänster på en bred skärm, så att vandraren och
  lagren står ovanför lobbyn.
- **Glimtarna** (`43c8a3c`, `klient/src/lobbyglimtar.ts`): tolv sorter,
  med varelserna och fällorna ur `modeller.ts`. Kameran sjunker till
  lagret där det händer och stannar medan det pågår; i det översta lagret
  syns det utan att kameran rör sig. Var tredje gång sjunker kameran utan
  att något händer. Glimten hörs med ljuden genom väggarna
  (`Ljuden.glimt`), svagare längre ner, och gallret, raset och dånet
  skakar kameran. Ormynglet är bara något långt och mörkt som drar sig
  undan, och ormgropen är inte med.
- **Försmaken** (`986e1fb`, `forsmak.go`): i lobbyn räknar spelet
  försmaken ur nästa vandrings frö (`Fro.Nasta`): temat som är vanligast
  runt trappan på varje lagers nivå, och varelserna och fällorna i chunkarna
  runt den. Den tar några millisekunder och räknas en gång per frö.
  Scenen bygger lagren efter den och visar bara glimtar med varelser och
  fällor som finns där. Go läser och kontrollerar nu `data/lobbyn.json`.
- **Webbläsarprovet** ser att lagren följer försmaken, att en glimt kommer,
  och tar bilden ”trappan-glimt”.
- **Bildrutan.** Webbläsarprovet ritar utan grafikkort, 2880 × 1800
  bildpunkter, och där tog en bildruta 100–117 ms mot 33 ms för den gamla
  scenen. Det är bildpunkterna som kostar, inte trianglarna (5 400) eller
  anropen: murarna och lagren fyller hela bilden. Scenen ritas därför i
  högst 1,25 bildpunkter per punkt (67 ms i provet; sedan 2026-12-04
  går den upp till 2 när de första bildrutorna är snabba, `skarpa` i
  `data/lobbyn.json`), och den har bara
  fyra punktljus: tre som de lager som är närmast kameran lånar, och ett
  som glimtarna lånar, så att inget nytt ljus bygger om shadrarna mitt i
  en glimt. Varje lager slås ihop till ett nät per material. Med ett
  grafikkort hinner den med varje skärmuppdatering.

Mobilen provades bara så långt att scenen inte går sönder där, eftersom
mobilversionen är nedlagd.

Det som är kvar, upplösningen på en Retina-skärm och försmaken med
`-niva`, står i [todo.md](todo.md) (10 och 11).
