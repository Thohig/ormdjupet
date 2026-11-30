# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven
(2026-11-29). Det som är nya idéer står i [ideer.md](ideer.md). Det
viktigaste först.

1. **Ett shaderfel** för ett MeshBasicMaterial syntes en gång i konsolen
   (`objectNormal` saknas, från skuggningens krok i
   `klient/src/grund/stil.ts`) men gick inte att få fram igen
   ([pergamentet.md](pergamentet.md)). Webbläsarprovet räknar shaderfel och
   three.js varningar om shaderprogrammen som fynd, men har inte sett det.
2. **Att ge en fackla och viskningen** är provade i Go-testerna men inte
   i webbläsaren. Mötesprovet provar mötet, att ge ett föremål och guld
   och krönikan, men inte facklan eller viskningen, som kräver att någon
   dör efter mötet.
3. **Simuleringen och en vandring i webbläsaren** kan gå olika med samma
   frö (2026-11-30), eftersom AI:n och varelserna drar ur samma slump som
   resten av spelet (`k.Fro.Slump`). Mötesprovet bygger inte längre på
   det (`-provmote`), men samma frö ger inte alltid samma vandring.
4. **Raden med knapparna kan täcka minikartan på telefonen** (2026-11-30).
   Webbläsarprovet på engelska fastnade en gång av tre när telefonen
   skulle trycka på minikartan, eftersom `#kartrad` låg över den. Raden
   ändrar innehåll efter läget, så det beror på var vandraren står.
5. **Robotarna kan ge en falsk FEL om nålarna** (2026-11-30). En robot
   tar bort nålen ur sin lista innan servern har hunnit ta bort den.
6. **Webbläsarprovet provar inte natten** (2026-11-30). Det kör spelet i
   skalet, där `-natt` inte finns, så dånet, skakningen, bågen och
   ljusschaktet på telefonen har bara Go-testerna och robotarna med
   `-natt` sett. Ett sätt vore en dold kort natt i skalet för provet.
7. **En chunk tar ungefär en tredjedel längre att bygga** (2026-11-30),
   mest för sjögrottans tjärnar ([rummen.md](rummen.md)). Det är inte
   mätt i webbläsaren, där WebAssembly är långsammare.
8. **De gömda portarna öppnas sällan** (2026-11-30): 1–5 gånger på 100
   vandringar per läge, eftersom gömda portar är få. Fler gömda portar
   (`stangda` i `data/djupet.json`) eller en port i fler teman skulle ge
   fler.
9. **”Came 1 squares”** (2026-11-30): krönikans rad `kronika_langst` har
   ingen singular, och syns så på engelska när någon bara kom en ruta.
10. **Webbläsarprovet på engelska** fastnade en gång på ”gick inte uppåt”
    med piltangenten (2026-11-30), och gick igenom när det kördes igen.
11. **Inredningen i 3D** är bara sedd i några rum i provläget
    (2026-11-30), inte varje sort; `kortbilder.html` visar spelkorten men
    det finns ingen sida som visar inredningen.
