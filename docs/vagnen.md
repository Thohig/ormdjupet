# Förslag: gruvvagnen

Användaren frågade 2026-12-03 vad rälsen gör, och den gör ingenting: den
är dekor i gruvan, lagd längs en mur i **orten** (`data/rummen.json`)
bredvid en vagn som inte går att röra. Användaren bad sedan om förslag på
en vagn som går att åka med.

## Hur det är nu

- **Gruvan** är ett tema på nivå 1–4 (`nivaer.teman` i
  `data/djupet.json`), med långa raka gångar, små orter, stöttor och
  schakt.
- **Rälsen** och **vagnen** är dekortyper (`rals`, `vagn`), låga, så att
  de inte skymmer sikten. Rälsen följer en mur i orten och slutar där
  rummet slutar.
- Ett steg tar tre takter, i grunt vatten sex.

## Förslaget

**Ett spår** är rälsen som en väg: en rad rutor genom gruvans gångar,
från en ort till ett annat rum i samma chunk, med kurvor där gången
svänger. I ena änden står **vagnen**.

1. **Kliv i** (F, eller handlingen **Kliv i vagnen (F)** under namnet)
   när man står vid vagnen. Vagnen rullar då längs spåret till andra
   änden, **en ruta per takt**, tre gånger så fort som att gå, och
   vandraren kliver ur där. Vagnen står kvar i den änden, så att man kan
   åka tillbaka.
2. **Det låter.** Vagnen skramlar: varelserna hör den som steg med mycket
   högre ljud (`ljud` för vagnen i datan), så att de kommer till änden där
   man kliver ur. Det är priset för farten: man kommer fort fram, men inte
   tyst. Att smyga hjälper inte i vagnen.
3. **Sikten och facklan** går som när man går: man ser det facklan når
   från varje ruta, och minnet, minikartan och pergamentet fylls i på
   vägen. Natten och facklan räknas i takter, så en åktur kostar mindre
   av båda än att gå.
4. **Något på spåret.** En varelse på rälsen stoppar vagnen rutan före,
   och man kliver ur där (fråga 2). En fälla på spåret utlöses inte,
   eftersom vagnen rullar över den.
5. **I vagnen** kan man inte anfalla, ta något eller tända en fackla.
   Fönstren går att öppna. Den som tar skada kliver inte ur.
6. **Hur det ser ut**: rälsen ritas längs spåret med raka bitar och
   kurvor, vandraren sitter i vagnen och glider med den, och
   minikartan och pergamentet ritar spåret som en tunn streckad linje,
   så att man kan se var det går.
7. **Första åkturen** ger ett spelkort, **Vagnen**, och en rad i
   journalen. Krönikan räknar åkturerna bland höjdpunkterna.

Allt som går att ändra ligger i `data/djupet.json` under `vagnar`: hur
ofta en gruvchunk får ett spår, hur långt det minst ska vara, takterna
per ruta och ljudet. Texterna ligger i `data/spelarsidan.json` och
`data/spelkort.json`. Vagnens läge kommer med i bilden, så att en
omladdning inte flyttar den.

Spåret byggs bara av chunken själv, från fröet och chunkens läge, som
resten av djupet. Samma frö ger samma spår, och `go run . -karta` ritar
dem.

## Stegen

1. **Spåren i djupet**: generatorn lägger ett spår genom gruvans gångar
   från en ort, med vagnen i ena änden (`vagnar.go`), och kartan ritar
   rälsen med kurvor. Rälsen längs muren i orten blir början på spåret.
   Ett test att spåren hänger ihop, går på golv och är desamma med samma
   frö, och `-simulera` säger hur många det blir och hur långa.
2. **Åkturen**: att kliva i, rulla och kliva ur, ljudet, det som stoppar
   vagnen, vagnens läge i bilden, och ett test som åker fram och tillbaka.
3. **I webbläsaren**: vandraren i vagnen, handlingen, kortet, journalen,
   spåret på minikartan och pergamentet, och webbläsarprovet som letar
   upp en vagn och åker.

Varje steg får en commit och väntar på att användaren provar.

## Frågor

1. Ska vagnen alltid **rulla hela vägen**, eller ska man kunna **bromsa**
   med Esc och kliva ur mitt på spåret?
2. Ska en varelse på spåret **stoppa** vagnen, eller ska vagnen **köra
   på** den, så att den tar skada och man själv blir stoppad?
3. Ska spåren bara gå **inom en chunk** först, eller också **mellan
   chunks** genom portarna, så att en lång gång kan åkas genom flera?
   Mellan chunks är svårare, eftersom båda chunkarna måste vara överens
   om spåret, som de är om portarna.
4. Ska några spår vara **farliga**, med ett ras eller ett schakt i änden
   där vagnen välter och man förlorar ett liv, om man inte har sett det
   förut?
5. Ska vagnen bara finnas i **gruvan**, eller också i något annat tema,
   som ett gammalt spår genom kryptorna?
