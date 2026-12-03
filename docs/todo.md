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

1. **Ingen har spelat flera nivåer ner.** Provspelaren mäter nu
   nivåerna (steg 4 i [djupet-och-tyngden.md](djupet-och-tyngden.md)),
   men hur nivå 3–8 känns, och om varelserna där är för svåra eller för
   lätta, vet bara den som spelar. Pröva med
   `go run . -niva 5 -natt 30 -oppna`.
2. **Nivå 5 och benväktaren.** Med provspelaren blev de flesta nivåerna
   ungefär hälften så farliga per minut, men inte nivå 5 (0,56 före och
   0,76 efter, döda per tio minuter). Där börjar benväktaren lottas oftare
   även utanför kryptorna, och den dödade 44 av de 85 gånger provspelaren
   dog. Om provspelet med en människa säger samma sak är det `vikter` för
   benväktaren i `data/varelser.json` och faktorn 3 för den i kryptorna i
   `data/djupet.json` att ändra. Mät med `go run . -provspel 100` före och
   efter.
3. **Säcken blir full** (fynd 8 i [provspelet-4.md](provspelet-4.md)): säcken
   fylls fort för den som tar allt. Vandraren tog 106–120 guld och var
   långt från gränsen, så det väntar på fler provspel. Sedan steg 1 i
   [djupet-och-tyngden.md](djupet-och-tyngden.md) väger det man har på
   sig hälften, och gränsen är 12.
