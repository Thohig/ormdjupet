# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven. Det
som är nya idéer står i [ideer.md](ideer.md). Det viktigaste först.

Spelet blev för en 2026-12-03 ([ensam.md](ensam.md)). Trådarna som bara
gällde två spelare, AI:n, mötesprovet och provet av samma frö är borta
med dem.

1. **Trappan ner ser ut som trappan upp.** Båda är en trappa mitt i ett
   ingångsrum (`<`). Loggen säger "Här går en trappa ner" och knappen N
   blir tänd, men i 3D, på minikartan och pergamentet syns ingen skillnad.
   Trappan ner behöver ett eget utseende, som en trappa som går nedåt i
   ett mörkt hål.
1. **Nivåernas siffror är inte provade i spel.** `ner_chans` 0,06 och
   `avstand` 4 chunks per nivå är gissade. Det behövs ett provspel, och
   kanske `-simulera` som räknar trapporna ner och hur farligt det blir.
1. **Ritkoden för det som är borta.** Sidan har kvar kod för den andras
   tecken, skenet från hens fackla, irrblosset, eldstäderna, åskådaren och
   krönikans mitt (`karta3d.ts`, `platt.ts`, `minne.ts`, `kronikan.ts`,
   `spelarsida.ts`). Den får inget längre och gör inget, men kan tas bort.
1. **Texter som inget använder** i `data/spelarsidan.json` och
   `data/vardsidan.json`: mötet, gåvorna, tecknen, väckelsen, värdsidan
   och de andra som hörde till spelet för två. `verktyg/nycklar.mjs` säger
   bara till när en text saknas, inte när den är över.
1. **Den egna omladdningen i journalen.** När man laddar om sidan står
   ”… har gått” och ”… är tillbaka” om en själv i journalen, och efter
   några omladdningar är det bara det som syns.
2. **Tjuven dog oftast** när två AI-vandrare spelade (2026-12-02). Utan
   AI:n går det inte att mäta på samma sätt; det får ett provspel visa.
