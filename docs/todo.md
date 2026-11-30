# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven
(2026-11-29). Det som är nya idéer står i [ideer.md](ideer.md). Det
viktigaste först.

1. **Tjuven dör oftare** än de andra: i 79 av 276 i simuleringen, mot
   Magikerns 23 av 225, också med föremålen
   ([foremalen.md](foremalen.md)). Del 5 i
   [provspelet.md](provspelet.md) mätte varianter; bara ett liv till
   för Tjuven når målet, och det väntar på användaren.
2. **Ett shaderfel** för ett MeshBasicMaterial syntes en gång i konsolen
   (`objectNormal` saknas, från skuggningens krok i
   `klient/src/grund/stil.ts`) men gick inte att få fram igen
   ([pergamentet.md](pergamentet.md)). Webbläsarprovet räknar shaderfel och
   three.js varningar om shaderprogrammen som fynd, men har inte sett det.
3. **Att ge en fackla och viskningen** är provade i Go-testerna men inte
   i webbläsaren. Mötesprovet provar mötet, att ge ett föremål och guld
   och krönikan, men inte facklan eller viskningen, som kräver att någon
   dör efter mötet.
4. **Simuleringen och en vandring i webbläsaren** kan gå olika med samma
   frö (2026-11-30), eftersom AI:n och varelserna drar ur samma slump som
   resten av spelet (`k.Fro.Slump`). Mötesprovet bygger inte längre på
   det (`-provmote`), men samma frö ger inte alltid samma vandring.
5. **Raden med knapparna kan täcka minikartan på telefonen** (2026-11-30).
   Webbläsarprovet på engelska fastnade en gång av tre när telefonen
   skulle trycka på minikartan, eftersom `#kartrad` låg över den. Raden
   ändrar innehåll efter läget, så det beror på var vandraren står.
6. **Robotarna kan ge en falsk FEL om nålarna** (2026-11-30). En robot
   tar bort nålen ur sin lista innan servern har hunnit ta bort den.
