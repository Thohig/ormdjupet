# Delade händelser

Idén ur [ideer.md](ideer.md): något den ena gör i sitt djup hjälper den
andra långt bort, utan att man vet om det. Krönikan berättar det i
slutet. Användaren bad om att få den byggd 2026-12-01 och sa åt mig att
avgöra frågorna själv; de står under Avgjort.

## Hur det fungerar

Händelserna i `data/handelser.json` får en ny sort, **delad**, med en
**verkan** och en **dekor** som syns i djupet. Generatorn lägger dem som
de andra händelsepunkterna, och dekoren står på punkten. Till skillnad
från de andra sker en delad händelse inte när man ser den: man går fram
och trycker F. Då sker den en gång, för båda, och sparas i bilden.

Är ingen annan nere händer ingenting, och punkten finns kvar.

## Verkningarna

| Verkan | Dekor | Hos den som gör det | Hos den andra |
|---|---|---|---|
| `galler` | spaken | en kedja rasslar | det närmaste gallret, rasade eller gömda porten inom två chunks öppnas, och chunken skickas igen |
| `klocka` | klockan | varelserna inom åtta rutor kommer | klockan hörs med riktningen, och var den ringde blir hens ”senast sett” |
| `sluss` | slussen | vattnet forsar | grunt vatten i hens chunk blir golv och djupt blir grunt |
| `eldskal` | eldskålen | skålen brinner | hens fackla flammar upp: två minuter till |
| `brunn` | brunnen | det man har i ryggsäcken överst släpps ner | det kommer upp i hens ryggsäck, som en gåva |
| `spegel` | spegeln | man ser hens karta | båda ritar av varandras kartor, som vid ett möte |

Loggen hos den andra säger att något hände långt bort, aldrig vem. Ett
spelkort kommer för båda.

## Krönikan

Krönikan får en rad mitt emellan för varje delad händelse: vem som gjorde
vad, och vad det gjorde för den andra, som ”Hjalmar drog i en spak, och
långt bort öppnades ett galler för Ingrid”.

## AI:n

AI:n går till en delad punkt den ser inom tolv steg och trycker F, en
gång per punkt, om den inte är på väg hem.

## Avgjort

1. **F i stället för att se punkten.** Det man gör ska vara ett val.
2. **Brunnen tar det man har tagit senast** i ryggsäcken, inte ett val i
   ett fönster, så att det blir ett önskemål (`ta`) som de andra.
3. **Galler i stället för ett nytt galler i generatorn.** Låsta, rasade
   och gömda portar finns redan; spaken öppnar en sådan nära den andra.
4. **Ensam**: punkterna finns, men inget händer.
