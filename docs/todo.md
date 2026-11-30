# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven
(2026-11-29). Det som är nya idéer står i [ideer.md](ideer.md). Det
viktigaste först.

1. **Tjuven dör oftare** än de andra: i 79 av 276 i simuleringen, mot
   Magikerns 23 av 225, också med föremålen
   ([foremalen.md](foremalen.md)).
2. **Ett shaderfel** för ett MeshBasicMaterial syntes en gång i konsolen
   (`objectNormal` saknas, från skuggningens krok i
   `klient/src/grund/stil.ts`) men gick inte att få fram igen
   ([pergamentet.md](pergamentet.md)). Webbläsarprovet räknar shaderfel och
   three.js varningar om shaderprogrammen som fynd, men har inte sett det.
3. **Att ge en fackla och viskningen** är provade i Go-testerna men inte
   i webbläsaren. Mötesprovet ([losa-tradar.md](losa-tradar.md)) provar
   mötet och krönikan, men AI:n ger sällan, och viskningen kräver att
   någon dör efter mötet.
4. **Mötesprovet följer inte alltid simuleringen** (2026-11-30). Det
   väljer frön ur simuleringen och väntar på krönikan i webbläsaren, men
   AI:n och varelserna drar ur samma slump som resten av spelet
   (`k.Fro.Slump`), så vandringen i webbläsaren kan gå annorlunda. Då
   kommer krönikan inte i tid och provet säger fynd fast inget är
   trasigt. Det hände två gånger av fyra 2026-11-30, utan något i
   ändringarna som rörde spelet på servern.
5. **Raden med knapparna kan täcka minikartan på telefonen** (2026-11-30).
   Webbläsarprovet på engelska fastnade en gång av tre när telefonen
   skulle trycka på minikartan, eftersom `#kartrad` låg över den. Raden
   ändrar innehåll efter läget, så det beror på var vandraren står.
6. **Robotarna kan ge en falsk FEL om nålarna** (2026-11-30). En robot
   tar bort nålen ur sin lista innan servern har hunnit ta bort den.
