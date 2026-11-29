# Lösa trådar: mötena, Tjuven, kortet på telefonen och ”Sparat”

Punkt 1, 2, 3 och 5 i [todo.md](todo.md) (användaren 2026-11-29). Punkt 4
(shaderfelet), 6 och 7 (proven i webbläsaren) väntar.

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
