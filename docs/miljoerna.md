# Plan: miljöerna, del A

Användaren bad om förslag på mer varierade miljöer 2026-11-30 och om en
plan för den första delen samma dag. Hen sa ja till förslagen samma dag
och bad att det byggs efter det öppna djupet ([oppet-djup.md](oppet-djup.md)).
Del A är byggd (Byggt, sist).

I dag har djupet två sorters chunks, salar med rektangulära rum och
grottor, och två uppsättningar färger. Det enda som skiftar med avståndet
är hur ofta de två lottas, så djupet ser likadant ut överallt. Den här
delen ger djupet **teman** som sträcker sig över flera chunks, fler
**rumsformer** och **dekor**, utan nya regler: inga nya rutor, ingen ny
sikt och inget nytt för AI:n att förstå. Det som kräver nya regler
(vatten, svamp som lyser, spillror, och rämnan som en avgrund man ser
över, om rämnan blir kvar; se [oppet-djup.md](oppet-djup.md))
är del B ([miljoerna-b.md](miljoerna-b.md)), och färdigritade
**landmärken** del C. De får egna planer.

## 1. Temana

Ett **tema** är djupets karaktär i ett område: hur chunkarna byggs, hur
de ser ut och vad som bor där. Temana står i `data/djupet.json` under
`teman`, med namnet i `data/spelarsidan.json` och `data/en/`:

| id | namn | chunks | särdrag |
|---|---|---|---|
| `salarna` | De gamla salarna | salar | som i dag |
| `kryptorna` | Kryptorna | salar | små rum, smala gångar, nischer, få facklor |
| `gruvan` | Gruvan | salar | långa raka gångar och små orter, stöttor |
| `grottorna` | De våta grottorna | grottor | blågrått, droppstenar |
| `svampdjupet` | Svampdjupet | grottor | stora öppna grottor, svamp, nästan inga facklor |

Varje tema har:

- `vikter`: hur ofta det lottas, från så många chunks från närmaste
  ingång och utåt, som varelserna. Nära ingångarna är det mest salarna,
  längre ut kryptorna och gruvan, längst ut grottorna och svampdjupet.
  Det ersätter dagens `vikter` för salar och grottor.
- `chunks`: vikterna för salar och grottor inom temat.
- `salar` och `grottor`: de siffror som skiljer sig från dagens (rummens
  storlek, korridorernas bredd, facklorna, hur öppna grottorna är). Det
  som inte står där tas från dagens `salar` och `grottor`.
- `former`: rumsformerna och hur ofta (2).
- `dekor`: dekoren och hur tätt (3).
- `farger`: golv, mur, murtopp och berg, och `golv_monster`: vilket av
  de målade mönstren golvet har (`plattor` som i dag, `sten`, `jord`).
- `varelser`: en faktor per varelsetyp på dess vikt, så att till
  exempel benväktarna mest finns i kryptorna och ynglen i svampdjupet.
  Saknas en typ är faktorn 1. Inget tema får sakna varelser helt.

**Var temana ligger (fråga 1).** Djupet delas i **trakter** om 3 × 3
chunks. Varje trakt lottar en mittpunkt någonstans i sig och ett tema
med vikterna för avståndet, från `Delslump(fro, delTema, tx, ty)`. En
chunk får temat från den närmaste mittpunkten, räknat med mittpunkterna i
de nio trakterna runt den. Gränserna blir då ojämna fläckar på 4–15
chunks, inte ett rutnät, och det beror bara på fröet och chunkens läge,
så att båda sidor av en kant är överens och ingenting behöver sparas.
Ingångschunkarna har alltid `salarna`.

En ny `delTema` läggs sist bland delarna i `djupet.go`, så att den
slumpen inte rör portarna, ingångarna eller korsningarna. Rumsformerna
och dekoren lottas med chunkens slump, så ett gammalt frö ger ett annat
djup än i dag (fråga 3).

`Chunk` får `Tema`, som sidan och kartbilden läser. `Sort` står kvar.

## 2. Rumsformerna

`salar()` gräver i dag bara rektanglar. Varje rum lottar en form med
temats vikter. Rummets ruta (`x, y, w, h`) är densamma, så kollen mot
krockar och korridorerna mot mitten fungerar som förut; formen avgör
bara vilka rutor i den som grävs:

- `rektangel`: som i dag.
- `rund`: en ellips i rutan, åttkantig när den är liten.
- `kors`: två band genom mitten, minst 7 × 7.
- `pelare`: en rektangel med en murruta varannan ruta en bit in från
  murarna, minst 7 × 7. Pelarna skymmer sikten som murar gör.
- `nischer`: en rektangel med enrutiga nischer i murarna. Kistorna och
  den höga dekoren står gärna där.
- `orter`: för gruvan, ett smalt rum, 2–3 rutor brett och långt.

Mitten av varje rum är alltid golv, så att korridorerna når fram och
allt hänger ihop som i dag. Facklorna sitter på norra och västra muren
där det finns golv framför, som förut. Gruvans långa gångar kommer från
`korridor` och `extra_korridorer` i temat.

Generatorns test att allt i en chunk hänger ihop och att portarna är
nåbara körs för alla teman och former.

## 3. Dekoren

Dekoren gör inget i spelet. Den syns på kartan när man ser rutan, och
står i minnet avfärgad som resten, men inte på minikartan, pergamentet
eller i krönikan. Den lottas av generatorn med chunkens slump och står i
`Chunk.Dekor` (läge, typ och en vridning), som facklorna.

Två slag, i `data/djupet.json` under `dekor` med typerna:

- **låg** dekor ligger på golvet intill en mur och går att gå över: ben,
  spillror, krukskärvor, spindelväv i hörnen, svamp, rötter, räls.
- **hög** dekor står i en murruta mot golvet, i en nisch eller ett hörn:
  en staty, en urna, en stötta, en droppsten, en stor svamp. Den tar
  ingen plats man kan gå på.

Temat säger vilka typer och hur många per rum eller per grotta. Ingen
dekor ligger på en kista, en fälla, en fackla, en trappa, en port eller
en lös fackla. Figurerna ritas i `klient/src/modeller.ts`, små och med få
trianglar, och samlas per chunk som murarna så att det inte blir
långsammare.

## 4. Sidan

- `karta3d.ts`: materialen hämtas per tema i stället för per sort
  (`K.farger` får temana, med `salar` och `grottor` som reserv), och
  golvets mönster med `golv_monster`. `stil.ts` får mönstren `sten` och
  `jord` bredvid dagens.
- `platt.ts` och `go run . -karta`: färgerna per tema.
- **När man kommer in i ett nytt tema (fråga 2)** står en rad i loggen
  första gången under vandringen: ”Du kommer in i Kryptorna.” Det blir
  inget kort.
- `-simulera` skriver hur stor del av de chunks vandrarna gick i som var
  av varje tema.

## Prova

- Go-tester: temat för en chunk är detsamma från båda sidor och med samma
  frö; ingångarna har salarna; vikterna följer avståndet; alla former och
  teman hänger ihop och når portarna; dekoren ligger aldrig på något
  annat och aldrig på en ruta man inte kan gå på (den låga) eller en mur
  utan golv framför (den höga); varelsernas faktorer; kontrollen av
  datan (temana, formerna, dekoren och översättningarna).
- `go run . -karta` med några frön, som bilder att titta på.
- `-simulera 200 -ai 2` före och efter, så att mötena, dödsfallen och
  hur långt AI:n går inte har blivit sämre. Pelarsalarna och de smalare
  gångarna kan ändra det.
- Robotarna, webbläsarprovet på båda språken (en skärmbild per tema) och
  mötesprovet, eftersom AI:n går i det nya djupet.
- Att det inte blir trögare på telefonen med dekoren.

En commit för delen, och CLAUDE.md får temana under Ord.

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Ska temana följa avståndet eller ligga i fläckar?** *Förslag:* båda.
   Fläckar på några chunks, men med vikter efter avståndet, så att det
   blir främmande längre bort utan att vara samma ring runt ingångarna.
2. **Ska man få veta att man kommer in i ett nytt tema?** *Förslag:* en
   rad i loggen första gången, inget kort. Ett kort ändrar inte
   vandraren, och spelkorten är för det som gör det.
3. **Får ett gammalt frö ge ett annat djup?** *Förslag:* ja. Samma frö
   och samma önskemål ger fortfarande samma vandring efter det här, men
   inte samma som före. Inga frön sparas mellan kvällarna.
4. **Är de fem temana rätt?** *Förslag:* de fem i tabellen. Fler kan
   läggas till i datan utan att röra koden, så länge de använder
   formerna, dekoren och mönstren som finns.
5. **Ska varelserna skilja sig per tema redan nu?** *Förslag:* ja, med
   en faktor på vikterna, men inga nya varelser. Nya varelser för temana
   blir en egen plan.

## Byggt

Del A är byggd 2026-11-30 (`teman.go`, `klient/src/dekor.ts`), med svaren
på frågorna och de här ändringarna:

- **Utseendet** står i `data/kartan.json` (`farger.teman` och
  `farger.dekor`), inte i `djupet.json`, eftersom sidan läser kartan.json
  och resten av kartans färger står där. Golvets mönster heter `plattor`,
  `kullersten` och `jord`, och murarna har ett eget, `murverk` eller
  `berg`. Kullerstenen och jorden är nya i `klient/src/grund/stil.ts`.
- **Sorten** följer temat helt: salarna, kryptorna och gruvan är salar,
  grottorna och svampdjupet grottor. Djupets gamla `vikter` för salar och
  grottor är borta.
- **Nära ingångarna:** bara själva ingångschunken har alltid salarna.
  Med salarna i hela området runt ingångarna tog AI-vandrarna 70–93 % av
  stegen där, och temana märktes knappt. Kryptorna och gruvan kan nu
  komma redan en chunk bort.
- **Pelarna** står var tredje ruta, mitt i rummet; varannan var för tätt.
- **Dekoren** är tolv typer: ben, spillror, krukskärvor, spindelväv,
  svamp, rötter och malm ligger lågt; urnor, statyer, stöttor,
  droppstenar och jättesvampar står mot en mur som vetter mot kameran.
  Kartan slår ihop dem per färg och chunk, och de syns efter sikten som
  murarna.
- **Den platta kartan** (`platt.ts`), som bara används när WebGL saknas,
  har inte fått temanas färger.
- **Mötesläget:** med temana möttes AI-vandrarna lite oftare, så
  ingångarna ligger nu 7–10 chunks isär i Sällan (förut 6–9) och 5–7 i
  Ibland (förut 4–6).

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001:

| Mötesläge | Möttes | Målet | Steg utanför salarna | Dog |
| --- | --- | --- | --- | --- |
| Sällan | 13–17 % | 10–20 % | 53–61 % | 23–32 av 120 |
| Ibland | 40–45 % | 35–50 % | 45–47 % | 14–16 av 120 |
| Ofta | 77–78 % | 60–75 % | 38–40 % | 16–18 av 120 |

`-simulera 100 -mote ibland` ger salarna 22 %, kryptorna 18 %, gruvan
19 %, grottorna 27 % och svampdjupet 13 % av chunkarna inom sex rader.
Svampdjupet ligger längst bort och nås sällan av AI:n.
