# Tjuven: undanflykten och hugget i ryggen

Tjuven dör ungefär dubbelt så ofta som Magikern
([provspelet.md](provspelet.md), del 5). Ett liv till hjälpte, men tog
Legoknektens styrka. Användaren bad 2026-11-30 om en annan fördel, och
valde att mäta två (förslag 1 och 2):

1. **Undanflykt.** I `undanflykt` sekunder efter att hon har blivit
   träffad tar hennes steg en takt mindre (två i stället för tre). Nästan
   alla som dör dör på flykt, när varelsen hinner ifatt. Undanflykten
   gör henne inte bättre i strid, bara snabbare bort.
2. **Hugg i ryggen.** Hennes slag mot en varelse som inte jagar henne
   träffar alltid och tar `ryggstot` liv. Hon vinner de korta strider hon
   själv börjar, och förlorar de långa som förut.

Båda är nya värden i `varden` i `data/klasser.json` (`strid.go` och
`vandring.go`), och gäller bara den som har värdet. Utan värdet är allt
som förut.

## Mätningen

`-simulera 120 -ai 2 -fro 1` med en kopia av datamappen (`-data`), som i
provspelet:

- bara undanflykten, 3 sekunder,
- bara hugget i ryggen, 2 liv,
- båda.

Målet är att Tjuven dör ungefär lika ofta som Magikern, utan att mötena
blir färre. Den variant som når målet med minst förändring byggs in, och
tabellen står här.

## Texterna

Hennes `styrka` på klasskortet får en mening om fördelen, på svenska och
engelska. Spelkortet vid ett hugg i ryggen behöver ingen ny text; det är
ett vanligt slag.

## Prova

Go-tester för båda värdena: ett steg efter en träff tar två takter, och
ett slag mot en varelse som inte jagar henne tar två liv. Sedan
`verktyg/kontroll.sh`, robotarna och webbläsarprovet på båda språken,
eftersom klasskortets text ändras.

## Byggt

Båda är byggda (`undanflykt` 3 sekunder och `ryggstot` 2 liv, 3 sedan
2026-12-03, [ensam.md](ensam.md)), eftersom
bara de tillsammans gjorde att Tjuven dog ungefär lika ofta som Magikern
med båda fröna. Andelen som dog, med `-simulera 120 -ai 2` (Sällan,
Ibland, Ofta):

| Variant | Fröet 1: Tjuven | Fröet 1: Magikern | Fröet 1001: Tjuven | Fröet 1001: Magikern |
| --- | --- | --- | --- | --- |
| Förut | 40, 24, 24 % | 23, 12, 9 % | 35, 29, 23 % | 22, 14, 13 % |
| Undanflykt | 29, 23, 28 % | 26, 14, 11 % | | |
| Hugg i ryggen | 26, 21, 20 % | 20, 18, 14 % | 29, 23, 16 % | 19, 14, 16 % |
| Båda | 23, 17, 18 % | 28, 14, 15 % | 21, 23, 16 % | 14, 13, 22 % |

Mötena blev inte färre (fröet 1: 24, 57, 80 %). `TestHuggetIRyggen` och
`TestUndanflykten` provar värdena, och kontrollen, robotarna och
webbläsarprovet på båda språken gav inga fynd. Tjuvens styrka på
klasskortet säger nu också att hen hugger hårt mot en varelse som inte
jagar hen och springer fortare en stund när hen blir träffad.
