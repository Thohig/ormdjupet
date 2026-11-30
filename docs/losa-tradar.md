# Lösa trådar: mötena, Tjuven, kortet på telefonen och ”Sparat”

Punkt 1, 2, 3 och 5 i [todo.md](todo.md) (användaren 2026-11-29). Punkt 4
(shaderfelet), 6 och 7 (proven i webbläsaren) väntar. Rämnan som det
här talar om togs bort 2026-11-30 ([oppet-djup.md](oppet-djup.md)).

## Vad mätningen visar

Utgångsläget med `-simulera 40 -ai 2 -fro 1`, två AI-vandrare:

| Mötesläge | Möttes | Närmast när de inte möttes (median) | Längst bort (median) |
| --- | --- | --- | --- |
| Sällan | 0 av 40 | 183 rutor | 132 rutor |
| Ibland | 0 av 40 | 183 rutor | 127 rutor |
| Ofta | 1 av 40 | 174 rutor | 129 rutor |

Tjuven dog i 15–16 av 32 vandringar, Magikern i 5–8 av 24, Legoknekten i
1 av 24. Den giriga AI:n dog i hälften av sina.

Jag provade att bara ändra siffrorna i en kopia av repot (ingångarna 4–6
chunks isär, en säker korsning inom en rad, fler facklor, mer letande, att
gå längre). Mötena blev inte fler än 0–5 % i något försök. Två saker i
koden förklarar varför:

1. **AI:n flyr efter första slaget.** Av 480 gånger den vände hem var 465
   flykt och 15 för att facklorna inte räckte. Gränsen räknas som
   `int(fly_vid × liv + 0.5)`, så en vandrare med tre liv och `fly_vid`
   0,5–0,6 flyr när den har två kvar. Och den går hem även när vilan har
   gett tillbaka liven. Därför kommer den i mitten bara 100–130 rutor bort,
   oavsett `langst_bort`.
2. **AI:n hittar inte korsningarna.** När den flyr senare och ingångarna
   ligger närmare kommer vandrarna i mitten 49 rutor från varandra, men
   rämnan står emellan. AI:n drar sig åt den andras håll, och när muren tar
   emot letar den inte längs den efter en öppning.

Att Tjuven dör oftast hänger också ihop med flykten: hon flyr efter ett
slag med ryggen mot varelsen, och med kraft 1 och tre liv vinner hon sällan
när hon väl slåss. Flyr AI:n senare dör hon ännu oftare (21 av 32), så hon
behöver också en ändring i klassen.

## 1. Mötena

**AI:n** (`vandring.go`, `ai.go`):

- **Flykten:** gränsen räknas nedåt, `int(fly_vid × liv)` och minst 1. Med
  tre liv flyr den då vid ett kvar, med fem vid två.
- **Ut igen efter vilan:** en AI som flydde vänder ut igen när liven är
  fulla, om facklorna räcker och den inte har nått `langst_bort`. Den som
  vände för facklorna går hem som förut.
- **Längs rämnan:** när AI:n har sett en mur som tar emot åt den andras håll
  och inte går runt, letar den längs muren, norrut eller söderut, innan den
  ger upp. Det är vad en människa gör vid en lång mur. Hur gärna den gör det
  följer `leta`. AI:n vet inte var korsningarna ligger, bara att den andra
  är på andra sidan.

**Djupet** (`data/djupet.json`), efter att AI:n är ändrad och mätt:

- Ingångarna 4–7 chunks isär i stället för 6–10.
- En säker öppen korsning närmare ingångarnas rad i Ibland och Ofta.
- Siffrorna väljs med simuleringen mot målen i fråga 1, och båda gäller
  människor också.

**Simuleringen** (`vandringssimulering.go`) får tre nya rader, så att det
går att se var det stannar: varför AI:n vände (flykt, facklorna, längst
bort), hur ofta den nådde rämnan och hur ofta den hittade en öppen
korsning.

## 2. Tjuven

Hennes roll är guldet och fällorna, och hennes svaghet striden. Det ska hon
behålla, men hon ska inte dö varannan gång. Förslag (fråga 2):
**hon smyger**: varelserna ser henne på kortare avstånd (`syn_mot` −2 i
`data/klasser.json`, ett nytt värde), så att hon oftare kommer förbi utan
strid och hinner undan när hon flyr. Det passar rollen bättre än fler liv
eller mer kraft. Ändringen mäts med simuleringen. Målet är att hon dör
ungefär lika ofta som Magikern.

## 3. Kortet på telefonen

På en smal skärm står raden med kort till vänster om minikartan, i samma
höjd. Jag provar först i webbläsaren, 375 punkter bred, med ett kort och
med en rad om tre, för att se när det täcker. Lösningen blir troligen att
raden står ovanför minikartan på telefonen, som på datorn, och att det
stora kortet inte når ner till den. Bilder på före och efter.

## 5. ”Sparat” på värdsidan

När spelledaren byter språk skrivs ”Sparat” innan de nya texterna har
kommit (`sparaInstallningar` i `klient/src/vardsida.ts`). Texten skrivs om
när de nya texterna har laddats, i samma ställe som resten av sidan
(`ta`). Provas i webbläsaren på båda språken.

## Prova

- `go test ./...` med nya tester: flykten räknas nedåt, AI:n går ut igen
  efter vilan, och den letar längs en mur som tar emot.
- `-simulera 40 -ai 2` före och efter, med siffrorna i den här planen när
  den är byggd.
- `verktyg/kontroll.sh`, robotarna och webbläsarprovet på båda språken.
- I webbläsaren: kortet på telefonen och ”Sparat” när språket byts.

En commit för varje del (mötena, Tjuven, kortet, ”Sparat”), och
[todo.md](todo.md) uppdateras.

## Byggt

Punkt 3 och 5 (kortet och ”Sparat”) är byggda och provade i 2a1d32f.
Mötena och Tjuven blev så här, efter mätningar som ändrade planen på
några ställen.

**Det som höll nere mötena.** Simuleringen fick tre nya rader (varför AI:n
vände, hur många som kom fram till rämnan och över den). De visade att
bara 17–28 av 80 AI-vandrare ens kom fram till rämnan: AI:n drog sig lika
gärna norrut och söderut som mot den andra, och nådde `langst_bort` åt
fel håll. Utan varelser alls möttes de bara i 2/32/30 %.

**AI:n** (`vandring.go`, `ai.go`, `data/ai.json`):

- **Kanten den utforskar** (`kantPoang`): framåt mot den andra lönar sig
  och åt sidan från ingångarnas rad kostar, mer ju mer personligheten
  letar (`leta`). Båda gick ner på samma rad, så de letar längs rämnan
  nära raden först och hittar oftast samma korsning. Utan varelser möts
  de då i 10/68/68 %. Det som stod om att leta längs muren behövdes inte
  som egen kod.
- **Flykten** räknas som förut (avrundat). Avrundat nedåt flydde Tjuven
  först vid ett liv och dog nästan alltid (26 av 32). Nästan alla som dör
  dör på flykt, mest för Ormynglet, som är lika snabbt som en vandrare.
- **Ut igen efter vilan:** den som flydde vilar vid ingången och går ut
  igen när liven är tillbaka, högst `ut_igen` gånger (1). Utan gräns
  dog hälften av AI-vandrarna; den som har flytt fler gånger går upp.
- **Vid en öppen korsning** väntar den `vanta_korsning_sekunder` (45–120)
  en gång, men går efter den andras färska spår eller ljud om den ser
  eller hör dem.

**Djupet** (`data/djupet.json`): ingångarna 4–7 chunks isär (förut 6–10),
och en säker öppen korsning inom 2 rader i Sällan (förut ingen), inom 1 i
Ibland (förut 4) och inom 1 i Ofta (förut 2). Fler korsningar i Ofta
(var annan rad, 90 % öppna) gav inte fler möten.

**Tjuven** (`data/klasser.json`): hon smyger (`syn_mot` −2, ett nytt
värde i klassen), men det ändrade nästan ingenting, eftersom murarna
redan håller sikten kort (16–18 av 32 dog). Därför har hon också fått
tillbaka livet hon saknade (4 liv, som grunden); svagheten är att hon slår
svagt. **Det är en avvikelse från planen som användaren får säga ja eller
nej till.**

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001 (120 vandringar per
läge):

| Mötesläge | Möttes | Målet | Kom över rämnan | Dog |
| --- | --- | --- | --- | --- |
| Sällan | 15–18 % | 10–20 % | 49–55 av 120 | 34–39 av 120 |
| Ibland | 27–30 % | 35–50 % | 58–64 av 120 | 24–31 av 120 |
| Ofta | 32–42 % | 60–75 % | 66–70 av 120 | 25–33 av 120 |

Tjuven dog i 12–24 av 44–48, Magikern i 9–13 av 33–42 och Legoknekten i
0–3 av 34–39. AI:n går längre än förut (i mitten 140–160 rutor bort) och
därför dör fler än i utgångsläget (20 av 80), men nu dör Tjuven och
Magikern ungefär lika ofta.

**Kvar:** Ibland och Ofta når inte målen. Utan varelser når båda 68 %, så
det som skiljer är striden: AI:n flyr i snitt mer än en gång per
vandring, och var fjärde dör. Se frågorna nedan.

## Frågor

1. **Hur ofta ska man mötas?** *Förslag:* med två AI-vandrare ungefär
   10–20 % i Sällan, 35–50 % i Ibland och 60–75 % i Ofta. En människa som
   letar möts oftare än så.
2. **Tjuven:** smyga (förslaget), eller hellre ett liv till eller mer
   kraft?
3. **Ska djupet ändras för människor också** (ingångarna närmare och en
   säker korsning närmare), eller bara AI:n? *Förslag:* båda, eftersom
   mötena är för sällsynta för människor av samma skäl: rämnan och
   avståndet.

Frågor efter bygget:

4. **Tjuvens liv:** behålla de fyra liven (förslaget), eller bara
   smygandet och ett liv mindre som förut?
5. **Ibland och Ofta:** målen nås inte med AI:n och korsningarna. Det som
   finns kvar att vrida på är (a) att mötesläget också styr hur långt
   isär ingångarna ligger (Ofta närmare), (b) färre varelser nära
   ingångarnas rad i Ofta, eller (c) lägre mål för två AI-vandrare.

## Nästa

Förslag på frågorna ovan, inskrivna på användarens begäran
(2026-11-29). Inget av det är byggt eller mätt än, och det byggs först
när användaren har sagt ja.

**Svar på frågorna:**

- Fråga 1: målen står kvar (10–20, 35–50 och 60–75 %).
- Fråga 3: djupet gäller människor också, som det redan är byggt.
- Fråga 2 och 4: Tjuven behåller de fyra liven och smygandet. Hon ändras
  inte mer förrän Ormynglet nedan är mätt.
- Fråga 5: (a) och ynglet nedan, inte (b). (c) bara om målen ändå inte
  nås.

**1. Mötesläget styr avståndet mellan ingångarna.** `ingangar_avstand`
flyttas från `djupet` in i varje läge i `motet` (`data/djupet.json`), och
`nyttDjup` i `djupet.go` läser det från läget:

| Mötesläge | Ingångarna isär |
| --- | --- |
| Sällan | 5–8 chunks |
| Ibland | 4–6 chunks |
| Ofta | 3–5 chunks |

Det är vad man väntar sig av Ofta, och det rör bara data. Kortare väg ger
färre varelser på vägen och därmed färre flykter. Kontrollen av
datafilerna och testet av avståndet i `djupet_test.go` följer med.

**2. Ormynglet blir långsammare** (`steg_sekunder` 0,33 → 0,40 i
`data/varelser.json`). En vandrare tar ett steg på 0,3 sekunder, så ynglet
hinner i dag nästan alltid ifatt den som flyr, och nästan alla som dör
dör på flykt. Ändringen gäller både mötena och Tjuven. Ynglet slår lika
hårt som förut när det väl hinner fram.

**Inte (b).** Färre varelser nära ingångarnas rad i Ofta skulle låta
mötesläget styra hur farligt djupet är, och de två valen ska hållas isär.

**(c) om det inte räcker.** Når Ofta ändå inte 60 % sänks målen för två
AI-vandrare till ungefär 30–45 % (Ibland) och 50–65 % (Ofta). En människa
som letar möts oftare.

**3. Webbläsarprovet når mötet** (punkt 4 och 5 i [todo.md](todo.md)).
`-simulera` letar upp ett frö där två AI-vandrare möts tidigt i Ofta, och
webbläsarprovet startar provläget med det fröet. Då provas mötet, att ge
en fackla, viskningen och korsningen och närmast i krönikan i
webbläsaren, utan något särskilt i spelet för provet.

**4. Shaderfelet** (punkt 3 i [todo.md](todo.md)): webbläsarprovet
stoppar vid varje shaderfel i konsolen, så att det fångas nästa gång det
syns. Ingen ändring i `stil.ts` förrän felet går att få fram.

**Prova:** `-simulera 60 -ai 2` med fröna 1001 och 2001 före och efter
varje del, och tabellen ovan uppdateras. Sedan `verktyg/kontroll.sh`,
robotarna och webbläsarprovet på båda språken. En commit för varje del.

### Byggt i Nästa

**1 och 2** (db82ad9, 8f7c3af). Mötesläget styr avståndet mellan
ingångarna, och Ormynglet tar ett steg på 0,4 sekunder. Efter mätningen
blev avstånden Sällan 4–7 (5–8 gav 5–7 % möten med ynglet), Ibland 4–6
och Ofta 3–4 (3–5 gav 47–55 %). Mätt med `-simulera 60 -ai 2`, fröna 1001
och 2001:

| Mötesläge | Möttes | Målet | Dog |
| --- | --- | --- | --- |
| Sällan | 17–22 % | 10–20 % | 23–28 av 120 |
| Ibland | 30–40 % | 35–50 % | 21 av 120 |
| Ofta | 52–60 % | 60–75 % | 17 av 120 |

(Mätt igen efter att samma frö ger samma vandring, se nedan. Siffrorna
ändras nu bara när något i spelet ändras.)

Alla tre ligger vid målen, och (c) behövdes inte. Ynglet gjorde att färre
dör, men bara Magikern: hon dog i 31 av 225 (förut 68), Tjuven i 83 av 276
(förut 93). Skillnaden mellan dem är alltså större nu. Tjuven ändras inte
utan att användaren säger till.

**4** (abbf93c). three.js skriver shaderfel med `console.error`, som
webbläsarprovet redan räknar som fynd, så felet hade synts. Provet räknar
nu också three.js varningar om shaderprogrammen. Inget fynd på svenska
eller engelska.

**Samma frö ger samma vandring.** Simuleringen gav inte samma resultat två
gånger med samma frö. Vandrarna ligger i en map (`vandring.V`), och spelet
gick igenom den direkt, i slumpad ordning, på ett trettiotal ställen. Redan
i första takten vaknade varelserna i olika ordning och fick olika nummer,
och sedan gick de i olika ordning. Nu går spelet igenom vandrarna med
`w.vandrare()`, i platsernas ordning, och `TestSammaFroSammaVandring`
spelar samma frö fem gånger och jämför varje takt. Simuleringen ger samma
svar varje gång.

**3: mötesprovet** (`verktyg/motesprov.mjs`). Webbläsarprovet går genom
skalet och Nostr, och dess vandrare kommer aldrig nära varandra, så
mötesprovet är ett eget prov med den lokala servern i provläget.
Simuleringen skriver nu för varje mötesläge den kortaste vandringen där
de möttes och den kortaste där de var nära utan att mötas. Provet tar de
två fröna, startar var sin server, trycker Gå ner och tittar med en dator
och en telefon tills krönikan står där. Servern spelar samma vandring som
simuleringen. Det provar det stora kortet vid mötet, och mötet,
korsningen och närmast i krönikan, och letar efter fel och trasiga
texter som webbläsarprovet. Det tar 10–15 minuter.

Att ge en fackla och viskningen provas inte: AI:n ger sällan, och
viskningen kräver att någon dör efter mötet. De är provade i
Go-testerna.

Provet hittade två fel, som är rättade:

- **Närmast räknades efter döden.** Krönikan sa ”Ni var bara 0 rutor
  ifrån varandra” när den ena gick förbi där den andra hade dött.
  `narmast` räknar nu bara så länge båda är nere.
- **”−1 lives”** på engelska. Texten är nu ”Lives −1. You have 3 left.”,
  eftersom spelet inte har plural i texterna.

På telefonen syns sidans knappar och hjärtan svagt genom krönikan. Det
är inte nytt.
