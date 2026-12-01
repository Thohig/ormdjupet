# Samma frö i simuleringen och i webbläsaren

Tråd 1 i [todo.md](todo.md). Simuleringen ska spela samma vandring som
provläget i webbläsaren när ingen människa spelar, men det är bara provat
i Go (`TestSammaFroSammaVandring`, som spelar samma frö fem gånger i
samma program). Ingen har jämfört en simulering med en vandring i
webbläsaren tur för tur.

## Det som kan skilja

Det jag har sett i koden och vill prova, inte gissa:

- **Fröet i skalet.** Skalet (`wasm.go`) startar alltid kvällen med ett
  slumpat frö. Den lokala servern tar `-fro`, men skalet har inget sätt
  att få ett bestämt frö, så det går inte att jämföra i dag.
- **Takten i realtid.** Simuleringen kör takterna utan klocka
  (`UtanKlocka`). I webbläsaren går takten tio gånger i sekunden, med
  pausen, lobbyn före och sidor som ansluter och tittar. Taktslumpen tar
  vandringens taktnummer (`taktslump` i `vandring.go`), som börjar om för
  varje vandring, så det bör stämma, men åskådaren och pausen är inte
  provade.
- **WebAssembly mot arm64.** Go slår ihop `x*y + z` till en instruktion
  (FMA) på arm64, men inte i WebAssembly. Det ger ibland en annan sista
  bit i ett flyttal, och då kan en jämförelse i AI:n eller sikten gå åt
  andra hållet. Simuleringen på en Mac och skalet i webbläsaren kan alltså
  skilja sig även när allt annat är rätt.

## Bygget

1. **Ett avtryck per takt.** Spelet räknar ett kort avtryck av varje takt
   i vandringen: var vandrarna står, liven, facklan och varelserna, som
   `spelaAI` i testerna gör, hashat till ett tal. Kvällen håller listan i
   minnet under vandringen. Den kommer inte med i bilden och skickas inte
   till sidorna.
2. **Simuleringen skriver avtrycken.** `-simulera 1 -ai 2 -fro N -avtryck
   fil` skriver ett avtryck per takt, och hela läget var tionde takt, så
   att man ser vad som skilde.
3. **Webbläsaren ger avtrycken.** Den lokala servern och skalet svarar på
   `/spelledare/avtryck`, bara för spelledarens egen webbläsare (`lokal`),
   med samma lista.
4. **Fröet i skalet.** Värdsidans adress tar `?fro=N`, som skalet ger
   kvällen. Det är bara till för proven och syns inte på sidan.
5. **Provet** (`verktyg/froprov.mjs`): kör simuleringen med några frön,
   startar den lokala servern med `-ai 2 -fro N`, och bygger sidan och
   öppnar skalet med `?fro=N`. Det trycker Gå ner, låter en åskådare titta
   som i mötesprovet, väntar tills krönikan står där, hämtar avtrycken och
   jämför dem med simuleringens. Vid den första takt som skiljer skriver
   det taktnumret och båda lägena. Det kör med en kort natt (`-natt 2`)
   så att det tar några minuter, inte en kvart.
6. **Rätta** det provet hittar, och skriv vad det var här och i todo.md.

Om FMA är det som skiljer rättas det med en explicit omvandling,
`float64(x*y) + z`, på de ställen där det spelar roll, så att Go inte slår
ihop dem. Ett test kan då jämföra med en uträkning som inte får slås
ihop.

## Prova

- `verktyg/kontroll.sh`.
- `verktyg/froprov.mjs` med tre frön, mot både servern och skalet.
- `TestSammaFroSammaVandring` som i dag, och ett nytt test att avtrycken
  är desamma med och utan klocka.
- Webbläsarprovet på båda språken, eftersom skalet och värdsidan ändras.

## Svaren

Användaren godkände planen med förslagen (2026-12-01): provet går mot
både servern och skalet, och körs som mötesprovet, inte i `kontroll.sh`.

## Byggt

- `avtryck.go`: ett avtryck per takt, och hela läget var tionde takt.
  `-simulera 1 -ai 2 -avtryck fil` skriver dem, och värdsidan hämtar dem
  på `/spelledare/avtryck` (bara spelledarens egen webbläsare), genom
  `window.djupetVard` i `klient/src/vardsida.ts` så att det går genom
  skalet också.
- `?fro=N` behövdes inte. Värdsidan har redan fältet för nästa frö
  (`/spelledare/fro`), och provet skriver i det.
- `verktyg/froprov.mjs`, som planen säger.
- `TestAvtryckMedOchUtanKlocka` jämför de första två sekunderna med
  klockan med simuleringen. Takten måste ha sin vanliga längd, eftersom
  AI:n räknar om sekunder till takter med den (`Kvall.Takter`).
- `TestAskadarenAndrarInget` spelar samma frö med och utan en åskådare.

## Det provet hittade

**Servern och skalet var lika varandra** takt för takt, så WebAssembly och
FMA på arm64 gav ingen skillnad i de frön som provades.

**Men båda skilde sig från simuleringen redan i första takten**, med 821
takter mot 803 för fröet 7. Det var åskådaren: sidans vy räknar
vandrarens sikt (`sikten`) när den byggs. Utan någon sida räknades sikten
bara mitt i takten, efter steget men innan varelserna gick och ljuset
ändrades, och före den första takten inte alls. AI:n bestämmer sig efter
sikten och det utforskade, så den såg olika beroende på om någon tittade.
Det gäller också en vanlig vandring, där spelarnas egna sidor räknade om
sikten.

Nu räknar spelet sikten för alla när vandringen börjar och i slutet av
varje takt, så att sidan aldrig räknar om något. Simuleringens siffror
blir lite andra en gång.

Testet med klockan skilde sig först i takt 6, men det var testet: det
gjorde takten en millisekund lång, och AI:n räknar om sekunder till
takter med taktens längd. Med den vanliga längden är de lika.

## Provat

- Fröna 7, 23 och 101 med mötesläget Ofta och provnatten på två
  minuter: simuleringen, servern och skalet ger samma avtryck i alla
  takter (843, 805 och 812 takter).
- `verktyg/kontroll.sh`, Go-testerna, robotarna och webbläsarprovet på
  svenska och engelska, utan fynd.

Vandringarna i provet var korta, eftersom båda AI-vandrarna gick upp
innan natten tog slut. Dånet, ljusschaktet och gryningen är inte
jämförda med avtrycken (todo.md).

## Frågorna

1. Ska provet gå mot både den lokala servern och skalet med WebAssembly,
   eller räcker servern? Jag föreslår båda, eftersom det är skalet
   spelarna använder och FMA bara syns där.
2. Går det bra att `?fro=N` fungerar på den publika sidan också? Det
   avslöjar inget, men någon kan spela samma natt igen med samma adress.
3. Provet tar några minuter. Ska det köras som mötesprovet, efter
   ändringar i AI:n, varelserna eller slumpen, och inte i `kontroll.sh`?
