# Förslag: gruvbanan

Användaren frågade 2026-12-03 vad rälsen gör, och den gör ingenting: den
är dekor i gruvan, lagd längs en mur i **orten** (`data/rummen.json`)
bredvid en vagn som inte går att röra. Användaren bad om förslag på en
vagn som går att åka med, och sa sedan att vagnen ska vara **en genväg
till lägre nivåer**, och att det ska gå att få den att åka upp igen.
Det första förslaget, en vagn som åker inom en chunk, är ersatt av det
här.

## Hur det är nu

Det finns tre sätt att komma ner:

- **Trappan ner** (N): en nivå, en trappa i varje kvarter, och nära en
  känner man draget. Trappan upp rakt under är en väg hem.
- **Klyftan** utan kroken: man **hoppar** en eller två nivåer, lottat, och
  förlorar ett liv (`nerIKlyftan` i `nivaer.go`).
- **Klyftan** med kroken: man **klättrar** ner en nivå, och repet blir en
  väg upp.

**Gruvan** är ett tema på nivå 1–4 (`nivaer.teman` i `data/djupet.json`),
med långa gångar, orter, stöttor och schakt.

## Förslaget

Några orter i gruvan har en **nedfart**: en brant ort som går ner i
mörkret, med en **vagn** på rälsen överst. Vagnen tar en **två eller tre
nivåer** ner på en gång, utan att man förlorar ett liv, och med
**vinschen** går den att få upp igen. Det är den snabbaste vägen ner i
djupet och tillbaka, men den finns sällan och bara högt upp.

1. **Rälsen leder dit.** I en chunk med en nedfart går rälsen från orten,
   genom gångarna, till nedfarten. Den som ser räls kan följa den till
   vagnen. Rälsen i de andra orterna är kvar som dekor, men leder inte
   någonstans.
2. **Nedfarten** står där rälsen slutar: ett mörkt sluttande hål i
   muren, med vagnen framför. När man ser den säger journalen det, och
   minikartan och pergamentet ritar den med ett eget tecken.
3. **Kliv i** (N, eller handlingen **Åk ner (N)** under namnet) när man
   står vid vagnen. Kameran följer vagnen en kort bit in i mörkret, och
   man kommer ut på **ändstationen** två eller tre nivåer längre ner, där
   rälsen slutar vid en bock. Hur många nivåer avgörs av nedfarten, från
   fröet, och journalen säger det när man ser den: ”Rälsen går brant ner,
   långt ner.”
4. **Ändstationen** ligger rakt under nedfarten, på golv, som när man
   hoppar i en klyfta (`landning`). Vagnen står kvar där, så nedfarten är
   tom tills vagnen har dragits upp igen. Vagnen står alltid där den
   åkte senast, och det kommer med i bilden.
5. **Det låter.** Vagnen kommer med ett dån, och varelserna som hör
   (`hor` gånger vagnens `ljud`) går mot ändstationen. Man kommer fort
   ner, men alla där vet det.
6. **Vinschen.** Ner rullar vagnen av sig själv, men upp måste den
   **vevas**. Vid båda ändarna står en vinsch. Man står vid den och håller
   F (handlingen **Veva upp (F)**), och en mätare under namnet fylls på
   ungefär en halv minut (`vevning` i takter). Under tiden skramlar
   kedjan, så att varelserna hör det som vagnens dån, fast svagare, gång
   på gång. Den som släpper, går därifrån eller blir anfallen slutar
   veva, men det som är vevat står kvar, så att man kan fortsätta.
   - **Vid ändstationen**, med vagnen där: när mätaren är full åker man
     **upp** med vagnen till nedfarten. Ändstationen räknas då som en
     **väg upp** (`uppgangar.go`), och pilen hem pekar dit när man har
     sett den, som mot trappan upp.
   - **Vid nedfarten**, när vagnen står nere: vinschen drar upp den tom,
     så att man kan åka ner igen. Det händer om man har gått upp på något
     annat sätt.

   Det gör genvägen till ett val åt båda hållen: ner går fort och kostar
   bara ljudet, men upp kostar tid i ett rum där varelserna vet var man
   är. Den som har åkt ner och vill hem kan också leta upp trappan upp i
   stället, och journalen säger åt vilket håll den närmaste ligger, som
   efter ett hopp (`trappaUppHall`).
7. **Kortet** **Gruvbanan** visar nivån man kom till, ner eller upp, och
   krönikan har åkturerna bland höjdpunkterna.
8. **Inte för långt.** Nedfarten tar en aldrig under botten. Där två eller
   tre nivåer inte finns kvar tar den en till den nedersta, och på nivån
   närmast över botten finns inga nedfarter.

Allt som går att ändra ligger i `data/djupet.json` under `gruvbanan`: på
vilka nivåer nedfarterna finns, hur ofta en ort får en, hur många nivåer
den tar en (vikter för 2 och 3), vagnens ljud, och vinschens
`vevning` och ljud. Texterna ligger i
`data/spelarsidan.json`, `data/handelser.json` och `data/spelkort.json`,
och tecknen i `data/kartan.json`. Var vagnarna står och hur långt
vinscharna är vevade kommer med i bilden.

Nedfarten byggs av chunken själv, från fröet och chunkens läge, som
resten av djupet. Samma frö ger samma nedfarter, och `go run . -karta`
ritar dem. Provspelaren får använda vagnen, så att `-provspel` mäter hur
farligt det är att komma ner fort.

## Stegen

1. **Nedfarten och rälsen i djupet**: generatorn lägger nedfarter i
   gruvans orter, med räls genom gångarna dit och en ändstation under, och
   kartan ritar rälsen, nedfarten, vagnen och bocken. Ett test att
   rälsen hänger ihop och går på golv, att ändstationen finns, och att det
   blir samma med samma frö. `-simulera` säger hur många nedfarter det
   finns per nivå.
2. **Åkturen ner**: att kliva i och komma ut längre ner, ljudet, var
   vagnen står, bilden, journalen och kortet, och ett test som åker.
3. **Vinschen**: att veva vid båda ändarna, mätaren, kedjans ljud, att
   sluta och fortsätta, åkturen upp, ändstationen som väg upp, och ett
   test som åker ner och upp igen.
4. **I webbläsaren**: handlingarna och mätaren, kameran som följer vagnen
   in i mörkret, tecknen på minikartan och pergamentet, och
   webbläsarprovet som letar upp en vagn, åker ner och vevar upp. Sedan ett provspel, och provspelaren mäter.

Varje steg får en commit och väntar på att användaren provar.

## Frågor

1. Är **en halv minut** vid vinschen lagom, eller ska upp gå fortare
   eller ta längre?
2. **Två eller tre nivåer**, eller ska man kunna komma ännu längre, ända
   till botten, med en sällsynt lång bana?
3. Ska nedfarterna bara finnas **i gruvan** (nivå 1–4), eller också
   djupare, där gruvan inte finns, som en gammal övergiven bana?
4. Ska **kompassen** peka mot den närmaste nedfarten också, eller bara mot
   trappan ner som nu?

## Hur det blev

Användaren bad 2026-12-03 om alla fyra stegen, och att jag löser
problemen själv. Frågorna var obesvarade, så det byggdes som förslaget
säger: en halv minut vid vinschen, två eller tre nivåer, bara i gruvan på
nivå 1–4, och kompassen pekar bara mot trappan ner.

**Steg 1**, nedfarterna och rälsen i djupet (`banan.go`):

- En chunk i gruvan på nivå 1–4 får en nedfart med chansen `chans`
  (0,18) i `gruvbanan` i `data/djupet.json`, och den tar en två eller tre
  nivåer ner (`steg`), aldrig under botten. Ingångarnas chunkar får ingen.
- **Nedfarten** står på en golvruta med mur åt ena hållet och golv åt
  det andra. **Rälsen** söks bakåt därifrån, 5–22 rutor, till rutan
  närmast mitten i en ort, annars i ett annat rum, annars så långt bort
  den når. Den går runt det som redan ligger på golvet, så att rummens
  inredning står kvar, och aldrig närmare kanten än dekoren.
- **Vinschen** står bredvid nedfarten när det finns golv där.
- **Ändstationen** räknas fram från chunken ovanför när den behövs
  (`stationer`), på golv rakt under nedfarten där inget annat ligger
  (`landningDar` i `nivaer.go`), med **bocken** mot en mur, upp till två
  rutor räls bakom och en vinsch bredvid. En chunk får inte bygga en
  annan medan den byggs, så ändstationen kan inte vara en del av chunken
  under; den skickas med som dekor (`stationsDekor`).
- Rälsen ritas med raka bitar och kurvor (`ralskurva` i
  `klient/src/dekor.ts`), och nedfarten som ett mörkt hål under en ram av
  stöttor. Alla fyra syns på `dekorbilder.html`.
- `go run . -karta` ritar rälsen brun och nedfarten svart, och
  `-simulera` säger hur många nedfarter det finns per 100 chunks på varje
  nivå: med 30 frön 3,6–7,7, flest på nivå 3 där gruvan är vanligast.
- `TestNedfarterna` och `TestRalsBitarna`.

**Steg 2**, åkturen ner:

- **N vid nedfarten** (`akNer` i `banan.go`), när vagnen står där, tar
  vandraren till ändstationen två eller tre nivåer ner. Vagnen står sedan
  nere (`Banor` i vandringen, efter chunken med nedfarten, som kommer med
  i bilden), och ändstationen läggs bland vägarna upp, så att pilen hem
  pekar dit. Utan vagn säger journalen att den står nere och att vinschen
  kan dra upp den.
- **Dånet**: varelserna som inte jagar och som är inom `ljud` (12) rutor
  från ändstationen går dit (`skramla`), efter att de nära har vaknat,
  som när de hör ett steg.
- Första gången man ser en nedfart säger journalen det, och hur långt ner
  draget kommer ifrån (`logg_nedfart_2` och `_3`).
- Kortet **Gruvbanan** med motivet `vagn`, en vagn som rusar ner längs
  rälsen, och nivån. Det är av sorten uppe, så det är alltid en höjdpunkt
  i krönikan.
- Sidan får vad man kan göra där man står (`paBana`) och vagnarna nära
  (`vagnar`), som steg 4 ritar.
- `TestAkturenNer`.

**Steg 3**, vinschen och åkturen upp:

- **F vid vinschen** (`borjaVeva` i `banan.go`) börjar veva: vid
  ändstationen med vagnen, där också U gör det, och vid nedfarten när
  vagnen står nere. Man håller inte F; man vevar tills mätaren är full
  (`vevning`, 30 sekunder), tills man går därifrån, trycker Esc, anfaller
  eller blir träffad. Det som är vevat står kvar i vagnens läge, så att
  man kan fortsätta.
- **Kedjan skramlar** var tredje sekund (`vevljud_var`), och varelserna
  inom `vevljud` (9) rutor som inte jagar går dit.
- När vinschen är klar vid ändstationen åker man upp med vagnen till
  nedfarten, med kortet **Uppför banan**. Vid nedfarten kommer den tomma
  vagnen upp.
- **F vid ändstationen** när vagnen står överst lossar bromsen, och efter
  `slapp` (4) sekunder kommer den ner med ett dån som varelserna hör.
- Sidan får hur långt vinschen har kommit (`vevar`, 0–1).
- `TestVinschen` vevar, avbryter med Esc, fortsätter med U, åker upp,
  drar upp den tomma vagnen och släpper ner den igen.

**Steg 4**, i webbläsaren:

- **Handlingen** under namnet säger vad man kan göra vid vagnen: **Åk ner
  (N)**, **Veva upp (F)**, **Veva upp vagnen (F)** eller **Släpp ner
  vagnen (F)**, med ikonerna `vagn` och `vinsch` (`klient/src/ikoner.ts`).
  Medan man vevar står **Du vevar … 40 %** nere på kartan, som när en
  kista öppnas, och ingen handling.
- **Vagnen** ritas på kartan där den står, överst eller nere, vriden längs
  rälsen (`ritaVagnar` i `klient/src/karta3d.ts`), när man har sett rutan.
- **Kameran in i mörkret** blev enklare än förslaget: kameran hoppar direkt
  till ändstationen, som vid en trappa, och kartan tonar fram ur svart
  (klassen `akte` i `stil.css`) medan djupet mullrar. Det händer både ner
  och upp.
- **Tecknen**: minikartan ritar en nedfart eller en ändstation som en
  svart ruta med en brun ram (`bana` i `data/kartan.json`), och
  pergamentet som en ruta med två räls genom.
- **Provspelaren** (`provspel.go`) tar en nedfart den har sett hellre än
  en trappa som inte är mycket närmare, och vevar sig upp vid
  ändstationen när den vänder hem. `-provspel` säger hur många gånger den
  åkte och hur många som dog efter en åktur ner. Med 30 nätter från frö 1
  åkte den ner 10 gånger och upp 5, och 5 av dem som åkte ner dog;
  utan vagnen kom 11 av 30 upp och med den 10. Vagnen gör inte djupet
  farligare i stort, men den som åker ner hamnar fort där varelserna är
  starkare.
- **Webbläsarprovet** öppnar en egen flik med länken `#fro=5` och
  inställningen `niva` 2 (`Installningar.Niva`, som bara proven sätter och
  sidan inte visar), går till den närmaste vagnen, åker ner med N, ser att
  kartan tonar in och börjar veva med F.
- Provspelet i webbläsaren: att åka ner till nivå 4 och veva gick, men en
  fjällvakt som hörde vagnen hann fram innan vinschen var klar. Därför
  sänktes vagnens `ljud` från 16 till 12 rutor. Åkturen upp provas av
  `TestVinschen`.
