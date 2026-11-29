# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven
(2026-11-29). Det som är nya idéer står i [ideer.md](ideer.md). Det
viktigaste först.

1. **Mötena är för sällsynta.** Två AI-vandrare möts i 0–5 % av
   vandringarna, och när de inte möts är de i mitten 180–220 rutor ifrån
   varandra som närmast (`-simulera 40 -ai 2`, [slutet.md](slutet.md)).
   Mötet är kärnan i spelet. Att prova: fler och öppnare korsningar i
   mötesläget (`data/djupet.json`), ingångarna närmare varandra, att
   vägarna drar ihop sig ([ideer.md](ideer.md)), och att AI:n letar mer
   efter korsningarna.
2. **Tjuven dör oftast.** Hon dör i ungefär hälften av vandringarna i
   simuleringen ([ai.md](ai.md)), oftast som den giriga AI:n. Justera i
   `data/klasser.json`, `data/strid.json` eller `data/ai.json`, och mät
   med simuleringen.
3. **Spelkortet täcker minikartan på telefonen** medan det står uppe
   ([spelkorten.md](spelkorten.md)).
4. **Ett shaderfel** för ett MeshBasicMaterial syntes en gång i konsolen
   (`objectNormal` saknas, från skuggningens krok i
   `klient/src/grund/stil.ts`) men gick inte att få fram igen
   ([pergamentet.md](pergamentet.md)). Webbläsarprovet har inte sett det.
5. **”Sparat” på svenska** står kvar några sekunder på den engelska
   värdsidan efter att man har bytt språk, eftersom texten skrivs innan
   de nya texterna har kommit (`klient/src/vardsida.ts`).
6. **Korsningen och närmast i krönikan** är provade i Go-testerna men inte
   i webbläsaren, eftersom webbläsarprovets vandrare inte kommer nära
   varandra ([slutet.md](slutet.md)).
7. **Mötet, att ge en fackla och viskningen** är provade i Go-testerna men
   inte i webbläsaren, av samma skäl ([sparen.md](sparen.md)).
