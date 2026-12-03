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

Det som väntar på att användaren provspelar står inte här: hen
provspelar när hen bedömer det lämpligt (2026-12-03). Då ströks hur nivå
3–8 känns, nivå 5 och benväktaren, säcken som blir full, hörseln,
siffrorna i bruket och om djupet lever känns rätt.

1. **Repet är inte sett i webbläsaren.** Hoppet ner i en klyfta är provat
   där, och klättringen med kroken och repet upp är provade i
   `TestKlyftan`, men repet som syns i chunken har ingen sett.
2. **De bästa vandringarna ordnas inte efter talet.** Talet står efter
   raden, men ordningen är som förut: uppe först, sedan nivån och guldet.
   Ska talet avgöra ordningen bland dem som kom upp?
3. **Kistans fönster i det nya gränssnittet** ([granssnittet.md](granssnittet.md)):
   i provspelet i steg 4 hade kistan bara guld, så fönstret med föremålen
   syns inte där. Korten i raden kan också hamna under ett öppet fönster
   nere till höger.
4. **Krönikans karta efter ett hopp.** Vägen ritas som en rak linje
   mellan rutorna, så efter ett hopp ner i en klyfta eller en trappa kan
   den gå tvärs genom berget. Ingen har sett det i webbläsaren än.
5. **Trappans topp på en Retina-skärm** ([introscenen.md](introscenen.md)):
   scenen ritas i högst 1,25 bildpunkter per punkt, för att den tog
   100 ms per bildruta utan grafikkort. Om den ser suddig ut kan taket
   höjas i `klient/src/lobbyscen.ts`, på bekostnad av datorer utan bra
   grafikkort.
6. **Försmaken med `-niva`** ([introscenen.md](introscenen.md)): den
   räknar alltid lagren från nivå 1, också när vandringen börjar längre
   ner. Det märks bara när man provar.
7. **Lågan och väckelsen är kvar i koden** (sett 2026-12-03): lågan står
   bland föremålen i `data/foremal.json` med vikten 0, så att den aldrig
   går att få, sedan `vackelsen.go` togs bort med spelet för två
   (`35926b0`). Kvar är också `Laga` i `foremal.go`, `dockan.go` och
   `varelser.go`, `Slocknar` och `Dod` på föremålen, irrblossen i
   `karta3d.ts`, motivet i `kortbilder.ts` och texten `rad_laga`. Det
   kan tas bort: främlingarna i [djupet-lever.md](djupet-lever.md)
   behövde det inte.
8. **Hur lång är vägen hem från hjärtat?** Provspelaren kom upp med
   hjärtstenen 20 gånger av 30 ([botten.md](botten.md)), men nätterna
   började på nivå 8 och vägen upp tog en okänd tid. Den som börjar på
   nivå 1 har använt det mesta av natten innan hen kommer dit. Mät hur
   många minuter vägen från hjärtat till ytan tar med `-provspel`, och
   om det går att hinna från nivå 1 med en natt på 60 minuter.
9. **Bruket är bara delvis sett i webbläsaren** ([fler-foremal-2.md](fler-foremal-2.md),
   2026-12-03): att blanda en brandflaska, att kasta den och kritans pil
   är provade där. Kastkniven, betet mot varelser, fällorna, håven,
   kanariefågeln, spegeln, oljan, timglaset och repet vid en klyfta är
   bara provade i `bruket_test.go`. Webbläsarprovet och provspelaren
   använder inga föremål.
10. **Det utlagda syns inte överallt.** Fällorna, saltet, kritans pilar,
    betena och elden ritas på kartan i 3D, men inte på minikartan,
    pergamentet eller den platta kartan. Kritan skulle hjälpa mest på
    pergamentet.
