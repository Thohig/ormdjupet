# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven
(2026-11-29). Det som är nya idéer står i [ideer.md](ideer.md). Det
viktigaste först.

1. **Samma frö ger inte samma vandring** i simuleringen när den kör fler
   än en (`-simulera 2 -ai 2 -fro 2001`), fast en för sig gör det.
   Orsaken är inte hittad. Det stoppar del 3 i Nästa i
   [losa-tradar.md](losa-tradar.md), webbläsarprovet med ett mötesfrö.
2. **Tjuven dör oftare** än de andra: i 93 av 276 i simuleringen, mot
   Magikerns 30 av 225, efter att Ormynglet blev långsammare
   ([losa-tradar.md](losa-tradar.md)).
3. **Ett shaderfel** för ett MeshBasicMaterial syntes en gång i konsolen
   (`objectNormal` saknas, från skuggningens krok i
   `klient/src/grund/stil.ts`) men gick inte att få fram igen
   ([pergamentet.md](pergamentet.md)). Webbläsarprovet räknar shaderfel och
   three.js varningar om shaderprogrammen som fynd, men har inte sett det.
4. **Korsningen och närmast i krönikan** är provade i Go-testerna men inte
   i webbläsaren, eftersom webbläsarprovets vandrare inte kommer nära
   varandra ([slutet.md](slutet.md)).
5. **Mötet, att ge en fackla och viskningen** är provade i Go-testerna men
   inte i webbläsaren, av samma skäl ([sparen.md](sparen.md)). Förslaget
   för 4 och 5 är ett frö där AI-vandrarna möts tidigt (Nästa i planen).
