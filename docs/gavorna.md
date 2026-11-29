# Plan: gåvorna, den dödas hög och krönikan

Steg 3 i förslaget [ryggsacken.md](ryggsacken.md), det sista om
föremålen, efter ryggsäcken och dockan i [foremalen.md](foremalen.md).
Användaren bad om planen 2026-11-29 och svarade på frågorna samma dag
(sist). Inget är byggt än.

Det här steget handlar om det som sker mellan de två: att ge varandra
det man har hittat, att hitta den andras saker efter en död, och att
krönikan berättar vad var och en bar upp. Det passar spelets idé:
mötet ska vara en lättnad, och spåren av den andra hoppfulla.

## Det som redan finns

- **Den dödas hög** är redan som en kista: föremålen i den, också det
  hen hade på sig, syns i kistans fönster för den som står bredvid, och
  guldet och facklorna plockas upp som förut. Kvar är bara att fönstret
  säger vems det var (”Ebbes packning”) i stället för ”Här ligger”.
- **Att ge en fackla** till den andra bredvid finns redan (L), och AI:n
  gör det när den andra har färre.

## 1. Att ge ett föremål

Ett nytt önskemål `ge:id` ger ett föremål ur ryggsäcken till den andra,
som måste vara nere och stå bredvid (en ruta bort), som för facklorna.
Det hamnar i den andras ryggsäck, och båda får en rad i loggen och ett
kort: ”Du gav … till Ebbe” och ”Ebbe gav dig …”, med föremålets motiv.
Den som får kan inte säga nej, men kan släppa det (fråga 3). Det spelar
ingen roll om det gör den andra för tung.

**Sidan:** när den andra står bredvid får ryggsäcken ett fält ”Ge till
Ebbe” nederst. På datorn drar man ett föremål dit; på telefonen får
listan en knapp Ge. Fältet syns bara när det går att ge (fråga 1).

**Guldet** går också att ge (fråga 2): `gg:n` ger n guld till den
andra bredvid, högst det man bär. I ryggsäcken står guldet med ett litet
fält för hur mycket (förval 10) och en knapp Ge, när den andra står
bredvid. Kortet och loggen säger hur mycket, och krönikan räknar det som
en gåva. Guldet man fick räknas som ens eget när man bär upp det.

## 2. AI:n ger

När den andra står bredvid ger AI:n ett föremål som är bättre för den
andras klass än för sin egen (`aiPoang` i `ai.go`), så fort det passar,
utan gräns per möte (fråga 4). Hur gärna följer en ny siffra per
personlighet i `data/ai.json`, `ge` (0–1): den nyfikna ger oftast, den
giriga sällan. Den ger aldrig tillbaka något den har fått, så att två
AI-vandrare inte skickar samma sak fram och tillbaka. AI:n tar på sig
det den får, om det är bättre, som med det den hittar.

AI:n ger inget guld (fråga 5).

## 3. Den dödas hög

Kistans fönster får rubriken ”{namn}s packning” när högen är en död
vandrares (`hog.Dod`), och viskningen (sparen.go) står kvar som förut.

## 4. Krönikan

- **Vad var och en bar upp:** under ”hur det slutade” i var sin spalt
  står föremålen den bar upp, i ryggsäcken och på sig, som små motiv med
  namnet när man håller pekaren över eller trycker. Den som dog bar inget
  upp, och det står inget.
- **Gåvorna** blir höjdpunkter: kortet ”Ebbe gav dig …” kommer alltid med
  (`alltid` i `data/kronikan.json`), och står också mitt emellan, som
  mötet och korsningen, med båda namnen.

`kronvandrare` i `kronika.go` får `Foremal` (motiv och namn), och
`kronhandelse` en ny typ `gava`.

## Prova

- Go-tester: ge ett föremål bredvid och inte två rutor bort, inte till
  den som är uppe eller död; korten och loggen för båda; AI:n ger det som
  är bättre för den andra och högst ett per möte; den dödas hög i
  fönstret med namnet; krönikan med föremålen och gåvan; allt i bilden.
- Simuleringen räknar gåvorna (”AI:n gav … föremål”), och mötena och
  dödsfallen mäts så att inget har blivit sämre.
- Mötesprovet (`verktyg/motesprov.mjs`) letar efter en gåva i krönikan
  när AI:n har gett något, som en observation när den inte har det.
- `verktyg/kontroll.sh`, robotarna, webbläsarprovet och mötesprovet på
  båda språken.

En commit för steget, och [todo.md](todo.md) och CLAUDE.md uppdateras.

## Frågor

Besvarade av användaren 2026-11-29:

1. **Hur ger man?** Ett fält ”Ge till …” i ryggsäcken när den andra står
   bredvid, att dra till på datorn och en knapp Ge på telefonen.
2. **Ska guldet gå att ge?** Ja, guldet också (inte förslaget).
3. **Kan man säga nej till en gåva?** Nej, den hamnar i ryggsäcken, och
   man kan släppa den.
4. **Hur ofta ger AI:n?** När det passar, utan gräns per möte (inte
   förslaget).

Kvar:

5. **Ger AI:n guld?** *Förslag:* nej. Det vore konstigt att en AI delade
   med sig av guldet, och guldet är den andras poäng.

## Byggt

Allt i planen är byggt (`gavor.go`, `klient/src/ryggsacken.ts`,
`klient/src/kronikan.ts`), med svaren på frågorna och de här
ändringarna:

- **Vad AI:n ger:** inte det som är bättre för den andras klass än för
  dess egen, för nästan alla värden väger lika för alla klasser, och då
  gav den aldrig något. Den ger i stället ett föremål ur ryggsäcken (som
  den alltså inte har på sig) som den andra blir bättre av än av det hen
  har på sig där (`aiVinst` i `ai.go`), men aldrig något som släcker
  facklan. AI:n ger inget guld (fråga 5, som förslaget).
- **Det man gav** blir inte en höjdpunkt i ens egen spalt i krönikan,
  bara kortet under vandringen: gåvan står mitt emellan med båda namnen,
  och den som fick har sitt kort med vad det gör.
- **Guldet** man ger tas med ett fält för hur mycket och knappen Ge guld,
  på datorn och telefonen.

Provat i webbläsaren med två spelare i två flikar: Ge-fältet syns när den
andra står bredvid, ett föremål som dras dit och guld med knappen kommer
fram med kort och loggrader för båda, och krönikan visar båda gåvorna
mitt emellan och det den andra bar upp. Den dödas packning är provad i
Go-testerna.

**Mätt** med `-simulera 60 -ai 2`, fröna 1001 och 2001: AI-vandrarna gav
varandra 0–8 föremål per 60 vandringar i varje mötesläge, oftast i Ofta.
Mötena (17–22, 33–38 och 47–60 %) och dödsfallen är som i steg 2.
