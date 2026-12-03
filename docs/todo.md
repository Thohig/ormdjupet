# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven. Det
som är nya idéer står i [ideer.md](ideer.md). Det viktigaste först.

Spelet blev för en 2026-12-02 ([ensam.md](ensam.md)). Trådarna från då
rättades dagen efter (Hur det blev, lösa trådar, i ensam.md): trappan ner
har ett eget utseende, nivåernas och Tjuvens siffror är mätta och
justerade, ritkoden och texterna för det som är borta är borttagna, och
journalen säger inte längre när man själv laddar om.

Trappan ner som syns dåligt under figuren och trapporna som är svåra att
hitta är rättade 2026-12-03 ([trapporna.md](trapporna.md)): en trappa i
varje kvarter, det kalla draget och en ring runt hålet.

Fynd 4 och 6 i [provspelet-5.md](provspelet-5.md) och provspelaren som
utforskade dåligt är byggda i [djupet-och-tyngden.md](djupet-och-tyngden.md):
tyngden, de bästa vandringarna, `-niva` och provspelaren (`-provspel`,
som går efter vägen), och färre varelser med vilan vid trappan.

Hur nivå 3–8 känns står inte här: användaren provspelar när hen bedömer
det lämpligt (2026-12-03).

1. **Nivå 5 och benväktaren.** Med provspelaren blev de flesta nivåerna
   ungefär hälften så farliga per minut, men inte nivå 5 (0,56 före och
   0,76 efter, döda per tio minuter). Där börjar benväktaren lottas oftare
   även utanför kryptorna, och den dödade 44 av de 85 gånger provspelaren
   dog. Om provspelet med en människa säger samma sak är det `vikter` för
   benväktaren i `data/varelser.json` och faktorn 3 för den i kryptorna i
   `data/djupet.json` att ändra. Mät med `go run . -provspel 100` före och
   efter.
2. **Säcken blir full** (fynd 8 i [provspelet-4.md](provspelet-4.md)): säcken
   fylls fort för den som tar allt. Vandraren tog 106–120 guld och var
   långt från gränsen, så det väntar på fler provspel. Sedan steg 1 i
   [djupet-och-tyngden.md](djupet-och-tyngden.md) väger det man har på
   sig hälften, och gränsen är 12.
3. **Repet är inte sett i webbläsaren.** Hoppet ner i en klyfta är provat
   där, och klättringen med kroken och repet upp är provade i
   `TestKlyftan`, men repet som syns i chunken har ingen sett.
4. **Hörseln märks inte i provspelaren** ([botten.md](botten.md), steg 1):
   den slåss med allt den ser och smyger aldrig. Om varelserna hör för
   långt eller för kort vet bara den som spelar; `hor` står i
   `data/varelser.json`.
5. **De bästa vandringarna ordnas inte efter talet.** Talet står efter
   raden, men ordningen är som förut: uppe först, sedan nivån och guldet.
   Ska talet avgöra ordningen bland dem som kom upp?
6. **Kistans fönster i det nya gränssnittet** ([granssnittet.md](granssnittet.md)):
   i provspelet i steg 4 hade kistan bara guld, så fönstret med föremålen
   syns inte där. Korten i raden kan också hamna under ett öppet fönster
   nere till höger.
7. **Krönikans karta efter ett hopp.** Vägen ritas som en rak linje
   mellan rutorna, så efter ett hopp ner i en klyfta eller en trappa kan
   den gå tvärs genom berget. Ingen har sett det i webbläsaren än.
8. **Trappans topp på en Retina-skärm** ([introscenen.md](introscenen.md)):
   scenen ritas i högst 1,25 bildpunkter per punkt, för att den tog
   100 ms per bildruta utan grafikkort. Om den ser suddig ut kan taket
   höjas i `klient/src/lobbyscen.ts`, på bekostnad av datorer utan bra
   grafikkort.
9. **Försmaken med `-niva`** ([introscenen.md](introscenen.md)): den
   räknar alltid lagren från nivå 1, också när vandringen börjar längre
   ner. Det märks bara när man provar.
10. **Lågan och väckelsen är kvar i koden** (sett 2026-12-03): lågan står
    bland föremålen i `data/foremal.json` med vikten 0, så att den aldrig
    går att få, sedan `vackelsen.go` togs bort med spelet för två
    (`35926b0`). Kvar är också `Laga` i `foremal.go`, `dockan.go` och
    `varelser.go`, `Slocknar` och `Dod` på föremålen, irrblossen i
    `karta3d.ts`, motivet i `kortbilder.ts` och texten `rad_laga`. Det
    kan tas bort: främlingarna i [djupet-lever.md](djupet-lever.md)
    behövde det inte.
11. **Hur lång är vägen hem från hjärtat?** Provspelaren kom upp med
    hjärtstenen 20 gånger av 30 ([botten.md](botten.md)), men nätterna
    började på nivå 8 och vägen upp tog en okänd tid. Den som börjar på
    nivå 1 har använt det mesta av natten innan hen kommer dit. Mät hur
    många minuter vägen från hjärtat till ytan tar med `-provspel`, och
    om det går att hinna från nivå 1 med en natt på 60 minuter.
12. **Bruket är bara delvis sett i webbläsaren** ([fler-foremal-2.md](fler-foremal-2.md),
    2026-12-03): att blanda en brandflaska, att kasta den och kritans pil
    är provade där. Kastkniven, betet mot varelser, fällorna, håven,
    kanariefågeln, spegeln, oljan, timglaset och repet vid en klyfta är
    bara provade i `bruket_test.go`. Webbläsarprovet och provspelaren
    använder inga föremål.
13. **Det utlagda syns inte överallt.** Fällorna, saltet, kritans pilar,
    betena och elden ritas på kartan i 3D, men inte på minikartan,
    pergamentet eller den platta kartan. Kritan skulle hjälpa mest på
    pergamentet.
14. **Siffrorna i bruket är gissade**: kastknivens kraft, hur länge betet
    håller varelserna, björnsaxens tio sekunder, kanariefågelns åtta rutor,
    att den dör en gång av fyra och vikterna i kistorna. De står i
    `data/foremal.json` och behöver ett provspel.
15. **Djupet lever är inte provspelat** ([djupet-lever.md](djupet-lever.md),
    2026-12-03): hur ofta man hör något, om väggfacklorna slocknar för
    fort efter halva natten, och om främlingarna står i vägen för ofta.
