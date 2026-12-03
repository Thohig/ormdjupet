# Det femte provspelet

Användaren bad 2026-12-03 om ett provspel och att leta efter buggar,
efter en vandrare utan klass ([en-vandrare.md](en-vandrare.md)) och
trapporna ner ([trapporna.md](trapporna.md)). Användaren godkände
rättelserna av fynd 1, 2, 3 och 5 samma dag, och de är byggda (Hur det
blev, nederst). Fynd 4 och 6 byggdes samma dag i
[djupet-och-tyngden.md](djupet-och-tyngden.md).

## Hur det provades

- **En provspelare i Go**, utan webbläsare (ett test i sessionen, inte i
  repot). Den spelar genom samma anslutning som sidan, med önskemålen,
  och ser det sidan ser. Den utforskar en stund på varje nivå, går mot en
  trappa ner, slåss med det den ser, flyr och vilar med halva liven,
  dricker en läkedryck, tar ur kistor och tar på sig det den hittar, och
  går till ljusschaktet efter dånet. En natt på 60 minuter tar ett par
  sekunder, så den spelade fler än 60 nätter. Varje takt prövar den att
  vandraren står på golv, att nivån, liven, facklan och guldet är rimliga
  och att den inte står fast.
- **Bilden** (`grund/bild.go`): på en takt sparar provspelaren kvällen,
  läser in den i en ny kväll som efter en omladdning, och ger sedan båda
  samma önskemål. Vandringen jämförs takt för takt i 3 000 takter, med
  tolv frön och bilden på fyra olika takter.
- **Hem genom trapporna**: provspelaren går ner till nivå 8 och sedan upp
  igen, trappa för trappa, och **gryningen** djupt nere, med en vandrare
  som inte kan dö och inte går hem.
- **Två vandringar i Chromium**, med en natt på 9 minuter, som en spelare:
  tangenterna, klick på kartan, Ta allt i kistans fönster, dubbelklick i
  säcken, pergamentet på varje nivå, fönstren, en omladdning på nivå 2,
  krönikan och lobbyn efteråt, och fel i konsolen och trasiga texter.

Inga skriptfel, inga fel i konsolen och inga trasiga texter. Vandraren
stod aldrig i en mur, nivån stämde, och ingen väg fastnade.

## Hur det gick

I Go med 20 frön och en natt på 60 minuter dog provspelaren alla 20
gångerna. Den kom i snitt till nivå 5, och fem gånger till nivå 8. I
Chromium dog den första på nivå 4 efter 5 minuter, för en benväktare. Den
andra dök snabbare, kom till nivå 6 med 149 guld, gick till ljusschaktet
när djupet dånade och kom upp, och krönikan och de bästa vandringarna
visade det rätt.

| | Antal |
| --- | --- |
| nätter i Go | 20 |
| dog | 20 |
| djupast | 2–8, nivå 8 fem gånger |
| hem genom 8 trappor | 200 sekunder |
| gryningen på nivå 8 | 3 av 3 blev kvar, med krönikan |

## Fynd

1. **En omladdning bygger om chunken med en öppnad gömd port fel.** När
   en händelse har öppnat en gömd port och skalet laddas om, byggs
   chunken med porten om innan fällorna och föremålen finns
   (`byggDjupet` i `vandring.go` öppnar portarna först). Chunken blir
   då utan fällor och utan föremål i kistorna, och eftersom fällorna drar
   ur samma slump blir varelserna och dekoren där andra. Bildprovet
   hittade det med frö 8: porten på 128,32881 på nivå 3. Efter
   omladdningen var fällan i chunken borta, ett ormyngel hade blivit en
   blekkrypare och kristallerna stod på andra ställen.
   Samma frö ger då inte samma vandring.
   *Förslag:* öppna portarna sist i `byggDjupet`, och ett test som
   jämför chunken före och efter bilden. Med det rättat hittade
   bildprovet inget mer.
2. **Spelkortens nummer börjar om efter en omladdning.** Numret står
   inte i bilden (`kortNr` i `lobby.go`), så det första kortet efter en
   omladdning får nummer 1 igen. Sidan laddas om samtidigt och märker
   inget, men höjdpunkterna i krönikan får samma nummer två gånger.
   *Förslag:* ta numret från höjdpunkterna när bilden läses in.
3. **Mätningen av striden räknar alltid med hugget i ryggen.** `-strid`
   låter vandraren hugga först i varje duell, så den säger 100 % och 0
   liv mot gallgasten. Men gallgasten jagar nästan alltid (0,8) och ser
   långt (8), så i spelet ser den vandraren först. Utan hugget:

   | Varelse | Vinner | Liv förlorade |
   | --- | --- | --- |
   | krypare | 100 % | 0,18 |
   | yngel | 100 % | 0,87 |
   | fjällvakt | 92 % | 2,07 |
   | gallgast | 100 % | 0,46 |
   | benväktare | 66 % | 3,48 |

   *Förslag:* `-strid` skriver båda, med och utan hugget.
4. **Djupet är dödligt för provspelaren.** 20 av 20 dog. Varelserna blir
   inte starkare längre ner, men fler (2–3 per chunk på nivå 8), de
   jagar i flock, och vilan ger ett liv på 20 sekunder. Provspelaren är
   enkel och slåss med allt den ser, så det säger mer om hur många
   varelserna är än om hur svårt det är för en människa. Det är inget fel,
   men det svarar en del på punkt 1 i [todo.md](todo.md): nivå 3–8 är
   farliga, och en människa behöver pröva. Att ändra siffrorna är ett
   eget beslut.
5. **Trappan upp längre ner har dagsljus.** Trappan upp på nivå 2–8
   ritas som ingången, med en pelare av ljus uppifrån i vandrarens färg
   (`trappa` i `karta3d.ts`). Där nere finns ingen himmel, och färgen är
   kvar från spelet för två. *Förslag:* ingen pelare, eller en svag och
   kall, på trappan upp längre ner.
6. **De bästa vandringarna sätter en död djupt nere före en hel resa.**
   Listan sorterar på nivån först, så "nivå 4, 0 guld, dog" står före
   "nivå 3, 500 guld, uppe". Det står så i `basta.ts`, men det belönar
   att dö djupt. En fråga, inget fel.

Det som fungerade utan anmärkning: lobbyn, nedstigningen, trapporna ner
och upp, draget, nivån i toppen, pergamentet på varje nivå, kistorna och
Ta allt, säcken och dockan, striden, flykten, vilan, facklorna, dånet och
ljusschaktet från nivå 8, gryningen djupt nere, omladdningen på nivå 2,
krönikan med vägen på den sista nivån, och de bästa vandringarna.

## Förslag till rättelser

Fynd 1 och 2 är små och tydliga, att bygga i ett steg med ett test för
bilden. Fynd 3 och 5 är också små. Fynd 4 och 6 behöver ett beslut.

## Hur det blev

Fynd 1, 2, 3 och 5 är rättade 2026-12-03:

- **Chunken med en öppnad port:** `byggDjupet` öppnar portarna sist,
  efter fällorna och föremålen. `TestPortenOppnas` jämför chunken med
  porten före och efter bilden.
- **Kortens nummer** står i bilden (`kortNr`), och
  `TestKortnumretIBilden` provar att det första kortet efter en
  omladdning får nästa nummer.
- **`-strid`** skriver också raderna "jagad", utan hugget i ryggen.
- **Trappan upp längre ner** har inget dagsljus; bara ingångarna på den
  översta nivån har pelaren av ljus.

Fynd 4 och 6 byggdes samma dag i [djupet-och-tyngden.md](djupet-och-tyngden.md):

- **Djupet är dödligt** (fynd 4): färre varelser längre ner, vilan tre
  gånger fortare vid trappan och läkedrycken oftare djupt nere.
  Provspelaren från det här provspelet är nu incheckad som `-provspel`,
  och med den dör vandraren ungefär hälften så ofta per minut på de flesta
  nivåerna. Nivå 5 och benväktaren är kvar att se över.
- **De bästa vandringarna** (fynd 6): de som kom upp står först.
