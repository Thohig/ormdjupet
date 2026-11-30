# Plan: de lösa trådarna i todo.md, andra omgången

Användaren bad om att de lösa trådarna i [todo.md](todo.md) rättas,
2026-11-30. Det här är vad jag tänker göra med var och en, i den ordning
de står där. Användaren sa ja till alla förslagen samma dag, och allt är
byggt.

## Hur det blev

- **3:** jag letade inte reda på den första skillnaden genom att skriva ut
  varje dragning. AI:n, varelserna, striden och natten fick en egen slump
  per takt (`taktslump` i `vandring.go`), och ett test visar att en
  vandring blir likadan också när något annat drar ur kvällens slump mitt
  i. Namnen och klassen den som inte har valt får lottas fortfarande ur
  kvällens slump, men före vandringen.
- **4:** jag kunde inte få fram felet. Minikartan står nu i hörnet på
  telefonen och botten slutar före den och spelkortet, så att de inte kan
  ligga på varandra, och webbläsarprovet ser efter i varje bild.
- **6:** provet hittade att korten från vandringens sista takt, som
  gryningen och den sista som går upp, aldrig visades. Nu visas de när
  vandringen just har slutat, men inte efter en omladdning. Provlängden
  blev 2 minuter, och provet väljer Möten Ofta för den, så att
  ljusschaktet ligger nära.
- **7:** en chunk tar ungefär 300 µs i stället för 460, med samma djup.
- **10:** felet kom när maskinen var hårt belastad av simuleringar och
  hann färre takter på 1,5 sekunder. Provet håller nu tangenten tills
  vandraren har gått tre steg, högst åtta sekunder.
- **11:** `dekorbilder.html` ritar alla 38 sorter, också vägarna upp.

## 1. Shaderfelet med `objectNormal`

**Orsaken:** skuggningens krok i `klient/src/grund/stil.ts` läser
`objectNormal` i vertexshadern. three.js sätter den bara i ett
MeshBasicMaterial som har en miljökarta eller skelett, så ett enkelt
MeshBasicMaterial med kroken går inte att kompilera. Därför syntes felet
bara ibland: det beror på vilket material som råkar få kroken.

**Rättelsen:** kroken läser attributet `normal`, som alltid finns, i
stället för `objectNormal`. Webbläsarprovet räknar redan shaderfel som
fynd, och får en egen kontroll som bygger ett MeshBasicMaterial med kroken
och ser att det kompileras.

## 2. Facklan och viskningen i webbläsaren

Mötesprovet (`verktyg/motesprov.mjs`) får två saker till:

- **mote:** efter föremålet och guldet ger den första också en fackla med
  L, och provet ser att den andra har en till i packningen.
- **viskning:** en tredje sort i `-provmote`. Den andra vandraren dör när
  ni går ner, med sin hög, nära den första, som går fram och ska få
  viskningen i loggen och på kortet.

## 3. Samma frö, olika vandring

I dag drar AI:n, varelserna, striden, gåvorna, namnen och natten ur samma
slump (`k.Fro.Slump`). Då ändrar allt som drar en gång till, eller i en
annan ordning, resten av vandringen. Det kan vara en människa som gör
något, en sida som ansluter eller ett namn som lottas.

**Först** letar jag reda på var simuleringen och en vandring i provläget
med samma frö skiljer sig: båda skriver ut varje dragning med var den kom
ifrån, och jag jämför dem.

**Sedan** (fråga 1) får det som ska bete sig likadant varje gång en egen
slump per del och takt, med `grund.Delslump(fro, del, nr, takt)`: AI:n per
plats och varelserna per varelse. Då påverkar en människa inte AI:ns val
eller varelsernas vandrande. Simuleringens siffror blir andra, men samma
frö ger samma vandring i simuleringen och i provläget.

## 4. Raden med knapparna över minikartan

På en smal skärm får raden med knapparna (`.kartrad` i
`klient/src/stil.css`) en högermarginal lika bred som minikartan, så att
de aldrig ligger på varandra. Webbläsarprovet ser efter, på telefonen, att
minikartan och raden inte överlappar, i alla lägen den kommer till.

## 5. Robotarnas falska FEL om nålarna

Roboten (`verktyg/provspelare.mjs`) tar bort nålen ur sin egen lista först
när kvällen har skickat en lista utan den, i stället för direkt när den
ber om det. Då jämför den bara det kvällen har bekräftat.

## 6. Natten i webbläsarprovet

`data/natten.json` får en **provlängd** (`prov_minuter`, förslag 1,5) som
skalet tar emot men som värdsidan inte visar. Webbläsarprovet lägger den i
spelledarens inställningar innan sidan laddas, och provar då:

- att bågen runt minikartan krymper,
- att dånet ger det stora kortet och att kartan skakar,
- att ljusschaktet syns på minikartan, pergamentet och kartan,
- att den som går upp vid schaktet kommer upp,
- och att gryningen gör den som är kvar nere kvar, med krönikans rad.

Provet blir ungefär en och en halv minut längre.

## 7. En chunk tar längre tid att bygga

`lagVatten` och `hangerIhop` (`terrang.go`) slår upp rutorna i tabeller
(map) för varje försök. De får i stället listor med en plats per ruta i
chunken. Målet är att en chunk inte tar längre tid än före rumsrollerna
(ungefär 340 µs i `-simulera`).

## 8. De gömda portarna öppnas sällan

Fler teman får en händelse som öppnar en port: **gravstenen glider
undan** i kryptorna, och **rötterna drar sig undan** i grottorna och
svampdjupet (fråga 2). Med salarnas bonad och gruvans stötta har då alla
teman en, så att varje gömd port i en chunk med en händelse kan öppnas.

## 9. ”Came 1 squares”

Krönikans rad får en egen text när det bara är en ruta:
`kronika_langst_en` på båda språken. `verktyg/textkontroll` får se efter
samma sak i de andra raderna med `{n}`, och de som kan bli ett får samma
sak.

## 10. Webbläsarprovet som inte gick uppåt

Jag kör det engelska provet flera gånger och ser vad som händer när det
fastnar: kameran som inte har stannat när provet klickar mitt på kartan,
eller tangenten som släpps för tidigt. Sedan rättar jag provet eller
spelet, efter vad det är, och säger vilket.

## 11. Inredningen i 3D

En sida `dekorbilder.html`, som `kortbilder.html`: varje sorts dekor och
inredning i 3D på en ruta golv, med namnet under, byggd med samma kod som
kartan (`klient/src/dekor.ts`). Webbläsarprovet tar en bild av den, och
ser att varje typ i `data/djupet.json` finns på den.

## Prova

- **`verktyg/kontroll.sh`**, robotarna och webbläsarprovet på båda
  språken, och mötesprovet med den nya sorten.
- **`-simulera`** före och efter 3 och 7: tiden per chunk, och mötena och
  dödsfallen.

En commit per tråd, eller några små tillsammans, och todo.md stryker det
som är rättat.

## Frågor

1. **Ska AI:n och varelserna få en egen slump (3)?** *Förslag:* ja. Det
   ändrar simuleringens siffror en gång, men sedan ger samma frö samma
   vandring. Ett alternativ är att bara leta reda på var de skiljer sig och
   rätta det, och låta slumpen vara gemensam.
2. **Fler portar (8)?** *Förslag:* en port-händelse i kryptorna, grottorna
   och svampdjupet, som ovan. Ett alternativ är att höja chansen för gömda
   portar, men det gör också fler återvändsgränder.
3. **Provlängden (6)** syns inte på värdsidan, men den finns i datan och
   kan väljas av den som ändrar i webbläsarens lagring. *Förslag:* det är
   bra så.
