# Förslag: servern och de andras spår

**Struken** (användaren 2026-12-03): inga idéer om en server byggs.
Det här står kvar som historia.

Användaren bad 2026-12-03 om ett förslag på en server till spelet, som
kan köras på Hetzner och som varje vandring ansluter till, så att det
finns spår från andra vandringar i varje vandring: till exempel att man
kan köpa föremål som andra har hittat och sålt till den handelsresande
([djupet-lever.md](djupet-lever.md), B2).

Det här är ett förslag. Inget byggs innan användaren har svarat.

## Hur det är i dag

- **Spelet körs i spelarens flik utan server.** Skalet kör spelet i en
  Web Worker med WebAssembly (`klient/src/skal.ts`), och sidan läggs ut
  på GitHub Pages. Den lokala servern (`go run . -addr`) är bara till för
  att utveckla.
- **Nätet** i grunden (`grund/`, `klient/src/grund/natet.ts`,
  `rtc.ts`, `data/natet.json`) kopplade ihop två spelare direkt med
  WebRTC, och använde publika Nostr-reläer för att hitta varandra. Det
  står kvar oanvänt. Det är till för att spela samtidigt, inte för att
  lämna något efter sig.
- **Inget sparas mellan spelare.** De bästa vandringarna står i
  webbläsaren (`klient/src/basta.ts`), och länken delar bara fröet.
- **Varje vandring har ett eget frö.** Ett ställe i en vandring finns
  inte i en annan, så spår på en plats betyder bara något i samma frö.
- **Önskemålen sparas inte.** Samma frö och samma önskemål ger samma
  vandring, men det finns ingen inspelning av önskemålen som går att
  spela upp igen ([ensam.md](ensam.md), proven).
- **Go-modulen har inga beroenden** utöver standardbiblioteket.

Förslaget ändrar en sak som CLAUDE.md säger om spelet: att det körs
**utan server**. Med det här körs det fortfarande i fliken, och utan
servern går det att spela som i dag, men med servern får det något från
andra (fråga 1).

## Tanken

Servern är **inte** en server där man spelar tillsammans. Ingen ser
någon annan i realtid. Den är ett **minne av andras vandringar**: när
en vandring börjar hämtar fliken ett **utdrag** ur det andra har lämnat,
och när den slutar lämnar den sin **berättelse**. Däremellan spelar man
som i dag, i fliken.

Det passar spelet: djupet var först för två som anade varandra, och de
andras spår var det bästa i det. Nu blir de andra alla som har gått ner
före en, och de syns bara genom det de lämnade.

## Det som delas

### 1. Den handelsresandes packning

- Den som **säljer** ett föremål till den handelsresande lämnar det i
  hans packning, på servern, med vem som hittade det och var: ”Hittad av
  Jorun Lättfot på nivå 6.”
- När en vandring börjar får den ett fåtal föremål ur packningen i
  utdraget, och de står bland det han säljer, tillsammans med det han har
  från fröet. Köper man ett, är det borta för andra (fråga 3).
- Ett föremål som är **förbannat eller har vänt** följer med som det är,
  och det säger han inte. Det man säljer till honom kan alltså bli någon
  annans problem.
- Det som säljs tillbaka på samma vandring stannar i packningen som i dag.

### 2. De kvarblivna är andra spelare

- Den som **blir kvar** vid gryningen (`Kvar` i `natten.go`) lämnar sin
  vandrare: namnet, nivån, vad hen bar och när.
- I en annan vandring sitter de kvarblivna (B3 i
  [djupet-lever.md](djupet-lever.md)) på sin nivå med **sitt eget namn**.
  Ger man dem en fackla visar de vägen, som i förslaget, och ibland ger de
  något av det de bar.
- Det ger gryningen en följd: den som inte kom upp blir en del av djupet
  för andra.

### 3. Dagens djup

Spår på en plats betyder bara något i samma frö. Därför ett **dagens
djup**: ett frö per dygn, samma för alla, som man väljer i lobbyn bredvid
Gå ner (fråga 4). I dagens djup finns också:

- **högarna** efter de döda, med guldet och föremålen kvar tills någon tar
  dem,
- **uppsatta facklor** som andra har satt upp och som fortfarande
  brinner, eller har brunnit ner,
- **de kvarblivna** där de faktiskt blev kvar,
- **dagens bästa vandringar**, de som kom upp först, för alla som gick
  ner i dagens djup.

I en vanlig vandring med eget frö finns bara det som inte hör till en
plats: packningen och de kvarblivna.

## Samma frö ger fortfarande samma vandring

Utdraget hämtas **en gång, när vandringen börjar**, och följer med i
bilden. Det som kommer från servern under vandringen ändrar inget.
Fröet, utdraget och önskemålen avgör vandringen, så att en omladdning
eller en uppspelning ger samma sak. Berättelsen skickas när vandringen
är slut, och ett köp hos den handelsresande skickas när det sker, så att
ingen annan kan köpa samma föremål.

## Fusk

Spelet körs i spelarens flik, och repot är publikt. Allt fliken säger
kan alltså vara påhittat: ett föremål som aldrig hittades, en hög guld,
en vandring som kom upp först.

- **Steg för steg** löses det med en **uppspelning**: berättelsen har med
  fröet, utdraget och önskemålen, och servern spelar upp vandringen i Go,
  med samma kod som i fliken, utan webbläsare (som provspelaren). Det som
  berättelsen säger att vandraren hittade, sålde och bar upp måste stämma
  med uppspelningen, annars tas inget emot.
- Det kräver att önskemålen spelas in med takten i vandringen och
  sparas i bilden (steg 1). Det ger också tillbaka provet av samma frö.
- Innan uppspelningen finns tar servern emot det fliken säger, med
  gränser: hur många berättelser per timme från samma adress, och bara
  föremål som finns i `data/foremal.json`.
- Ingenting bygger på att något är hemligt. Servern har inga nycklar som
  spelet behöver, och datan är publik som förut.

## Spelarna

- **Inga konton.** Fliken får ett slumpat id i webbläsaren första gången,
  som skickas med berättelserna så att man känner igen sina egna spår.
- **Bara spelets namn.** Det som syns för andra är vandrarens slumpade
  namn ur `data/namn.json`, och inget man skriver själv. Det finns alltså
  inget att moderera (fråga 5).
- Servern sparar inga adresser längre än det tar att räkna gränserna.
  Sidan säger i en rad vad som skickas.

## Servern

- **Samma program:** `go run . -dela :8090` startar servern, i samma
  Go-modul och med samma datafiler, så att den kan spela upp vandringar.
  Ett eget paket, `delning/`, för det spelet delar. Det som inte handlar
  om spelet (att ta emot och svara, gränserna, lagringen) ligger i
  `grund/`, och grunden vet inget om föremål eller kvarblivna.
- **Lagringen** är filer: en mapp per sort, med en fil per dygn där
  berättelserna läggs till rad för rad, och packningen i en fil som
  skrivs om. Inga beroenden (fråga 6).
- **Ett enkelt gränssnitt** över HTTPS, med JSON:
  - `GET /utdrag?fro=…` ger utdraget för en vandring,
  - `POST /kop` säger att ett föremål ur packningen är köpt,
  - `POST /berattelse` lämnar vandringen.
- **Utan servern** fungerar spelet som i dag. Svarar den inte inom ett
  par sekunder börjar vandringen utan utdrag, och den handelsresande har
  bara det han har från fröet. Adressen står i `data/natet.json`, som
  reläerna.
- **Sidan på GitHub Pages** hämtar från servern med CORS. Inget ändras i
  hur sidan läggs ut.

## Hetzner

- **Den minsta molnservern** hos Hetzner räcker gott: ett Go-program, några
  filer och en uppspelning då och då. Debian, och en domän eller en
  underdomän som pekar dit (fråga 7).
- **Caddy** framför programmet ger HTTPS med Let's Encrypt.
  Programmet körs som en tjänst med systemd, som en egen användare utan
  rättigheter.
- **Säkerhetskopior** med Hetzners ögonblicksbilder varje dygn, och
  mappen med filerna kopieras.
- **Att lägga ut** en ny version: GitHub Actions bygger programmet och
  lägger det på servern vid en push till `main`, med en nyckel som står
  som hemlighet i GitHub (fråga 8). Till dess `verktyg/lagg-ut-server.sh`,
  som användaren kör själv.
- **Brandväggen** släpper bara in 22, 80 och 443.
- Allt som behövs för att sätta upp servern står i en ny del av README,
  steg för steg, så att det går att göra om.

## Datan

- `data/natet.json`: serverns adress, och hur länge fliken väntar på den.
- `data/delningen.json` (ny): hur många föremål ur packningen ett utdrag
  ger, hur länge ett föremål ligger kvar, hur många kvarblivna per nivå,
  gränserna och dagens djup.
- `data/spelarsidan.json`: raderna, som ”Hittad av {namn} på nivå {n}”,
  dagens djup i lobbyn och raden om vad som skickas.
- `data/framlingarna.json` (från [djupet-lever.md](djupet-lever.md)):
  vad de kvarblivna från andra säger.

## Stegen

Steg 2 i [djupet-lever.md](djupet-lever.md), den handelsresande, och B3,
de kvarblivna, byggs före steg 3 och 4 här.

1. **Inspelningen:** önskemålen sparas med takten i vandringen och i
   bilden, och `-spela-upp` spelar upp en vandring ur en fil. Provet av
   samma frö kommer tillbaka, med inspelade önskemål.
2. **Servern lokalt:** `-dela`, lagringen, de tre anropen och utdraget i
   vandringen och i bilden. Fliken hämtar och lämnar mot en server på den
   egna datorn.
3. **Den handelsresandes packning** delad mellan vandringar.
4. **På Hetzner:** servern sätts upp, README får delen om det, och sidan
   på Pages hämtar därifrån. Användaren gör det som kräver ett konto och
   en domän.
5. **De kvarblivna** från andra spelare.
6. **Uppspelningen på servern:** berättelserna kontrolleras innan de tas
   emot.
7. **Dagens djup**, med högarna, facklorna, de kvarblivna där de satt och
   dagens bästa.

## Prova

- Go-tester för inspelningen (en vandring spelas upp och blir likadan),
  för utdraget i bilden, för lagringen och för de tre anropen, mot en
  server i testet.
- Ett test att spelet går som i dag när servern inte svarar.
- Ett test att en berättelse som inte stämmer med uppspelningen inte tas
  emot.
- Webbläsarprovet mot en lokal server: sälja ett föremål i en vandring
  och se det hos den handelsresande i nästa.
- På Hetzner provar användaren med två webbläsare innan något läggs ut.

## Frågor

1. **Utan server.** CLAUDE.md säger att spelet körs utan server. Är det
   rätt att spelet ska gå att spela som i dag när servern inte svarar,
   och att servern bara lägger till?
2. **Nätet.** Ska nätet för två (WebRTC och reläerna) stå kvar oanvänt
   bredvid servern, eller tas bort när servern finns?
3. **Packningen.** Ska ett föremål ur packningen vara borta för andra när
   någon har köpt det, eller kunna köpas av flera, så att inget behöver
   skickas under vandringen?
4. **Dagens djup.** Ska det finnas ett frö per dygn, och ska spåren på en
   plats bara finnas där?
5. **Namnen.** Ska det bara vara vandrarens slumpade namn, så att inget
   behöver modereras, eller ska man kunna skriva ett eget?
6. **Lagringen.** Räcker filer, eller ska det vara SQLite, vilket ger
   modulen ett beroende?
7. **Domänen.** Vilken adress ska servern ha, och har du redan ett konto
   hos Hetzner?
8. **Att lägga ut.** Ska GitHub Actions lägga ut servern vid varje push,
   med en nyckel i GitHub, eller vill du göra det själv?
