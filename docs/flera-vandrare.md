# Utredning: andra vandrare genom servern

**Struken** (användaren 2026-12-03): inga idéer om en server byggs.
Det här står kvar som historia.

Användaren bad 2026-12-03 om en utredning av om flera vandringar
automatiskt kan kopplas ihop av servern ([servern.md](servern.md)), så
att man ser andra vandrare. Bara den teoretiska möjligheten; inget kodas.

Det här är en utredning, inte en plan. Väljer användaren en väg blir
den en egen plan.

## Kort svar

Det går, och grunden kan redan det mesta: den är byggd för flera platser
i samma kväll, och den lokala servern kör redan kvällen i Go och tar
emot sidorna över WebSocket. Spelet går fortfarande igenom alla vandrare
i varje takt, fast det bara finns en plats. Det svåra är inte nätet utan
**vad som ska hända när två är i samma djup**: vem som har öppnat
kistan, vem varelsen jagar, vad pausen blir och när natten tar slut.

Fyra sätt, från det som delar mest till det som delar minst:

| | A. Servern kör vandringen | B. En flik är värd | C. Skuggor | D. Spöken |
|---|---|---|---|---|
| Man ser andra | ja, i realtid | ja, i realtid | ja, i realtid | inspelade |
| Samma djup, kistor och varelser | ja | ja | nej, var sitt | nej |
| Fusk | går inte | värden kan | går inte i ens egen värld | går inte |
| Servern | kör spelet | bara ihopkopplingen | förmedlar var man är | lagrar inspelningar |
| Fliken offline | spelar ensam som i dag | spelar ensam som i dag | spelar ensam | spelar ensam |
| Ändring | störst | stor | liten | liten, efter servern.md |

**Rekommendation:** C först, eftersom den är billig, inte rör spelets
regler och passar stämningen: man **anar** de andra. A är vägen om
användaren vill att de ska kunna mötas på riktigt. B rekommenderas inte.
D kommer nästan gratis med inspelningen i [servern.md](servern.md).

## Vad som finns i dag

**I grunden** (`grund/`):

- **Kvällen har platser.** `Regler.MaxPlatser` har förvalet 8, och
  kvällen håller vilka sidor som är anslutna, platsnycklarna som ger
  tillbaka en plats efter en omladdning, och önskemålen per plats i den
  ordning de kom (`grund/kvall.go`, `grund/takt.go`).
- **Två sätt att köra kvällen.** I skalet kör fliken kvällen i en Web
  Worker, och andra ansluter med WebRTC (`klient/src/grund/rtc.ts`) efter
  att ha hittat varandra genom Nostr-reläerna (`data/natet.json`). Med
  den lokala servern (`grund/server.go`, `grund/ws.go`) kör Go-programmet
  kvällen och sidorna ansluter på `/ws`. **Det andra sättet är redan en
  server som kör vandringen**: det som saknas för A är att den kör många
  kvällar samtidigt och lägger dem som kommer i samma.
- **Pausen** (`grund/overtagande.go`): takten står still när ingen
  människa är ansluten. Med flera står den bara still när alla är borta.
- **Övertagandet:** AI:n tog över en plats vars sida var borta för länge.
  Mekaniken står kvar i grunden, men spelet har ingen AI.

**I spelet:**

- `maxPlatser = 1` (`installningar.go`), och skalet öppnar inget rum
  (`utanRum` i `klient/src/skal.ts`).
- **Vandringen har en lista med vandrare** (`vandring.vandrare()` i
  `vandring.go`). Natten, varelserna (`Jagar` är en vandrares nummer),
  sikten, minnet, spelkorten och krönikan går igenom alla. Testerna kör
  fortfarande med två platser (`vandring_test.go`).
- **Generatorn lägger två ingångar** (`djupet.go`), så att samma frö ger
  samma djup. En andra vandrare har alltså redan en plats att börja på.
- **Det som var för två är borttaget** ([ensam.md](ensam.md)): gåvorna,
  mötet, tecknen, viskningen, det som krävde två och AI:n. Vad det
  betyder att mötas måste tänkas om.

**Mätt:** provspelaren spelade tre nätter (`-provspel 3 -natt 10`,
ungefär 21 minuter i djupet) på 0,55 sekunder på en Mac. Det är omkring
**45 mikrosekunder per takt**, med chunkarna som byggs. En vandring i
realtid tar då under en tusendel av en kärna. Det som inte är mätt är vad
det kostar att bygga och skicka det varje sida ser (`TillstandFor` i
`lobby.go`) tio gånger i sekunden.

## A. Servern kör vandringen

Servern kör kvällen, som den lokala servern gör i dag, och flikarna är
bara spelarsidan.

**Så kopplas de ihop:** den som trycker Gå ner hamnar i en **samling** på
servern, och de som kommer inom en kort stund (till exempel 20 sekunder,
högst 4) får samma kväll, samma frö och samma natt. Kommer ingen spelar
man ensam på servern, eller i fliken som i dag.

**Det som går bra:**

- **En sanning.** Kistor, högar, varelser och fällor är desamma för alla.
  Två kan slåss mot samma varelse, och en kista är tom för den som kommer
  sist.
- **Inget fusk**, för fliken bestämmer ingenting. Det som
  [servern.md](servern.md) behöver uppspelningen till kommer gratis.
- **Kostnaden** är liten per vandring (se Mätt), och en server i
  Falkenstein eller Helsingfors ligger 20–40 ms från Sverige, väl inom en
  takt på 100 ms.

**Det som är svårt:**

- **Pausen** finns inte längre för en ensam. Den som stänger fliken
  lämnar sin vandrare stående i djupet. Antingen blir hen kvar som vid
  gryningen efter en stund, eller så står hen och kan dö.
- **Natten** är gemensam. Den som kommer upp först väntar på de andra,
  eller går till lobbyn medan de andra fortsätter.
- **Ingångarna** är två. Med fler måste de dela en, eller så ändras
  generatorn, och då ger samma frö inte samma djup som förut.
- **Vad är ett möte?** Det som fanns för två är borta. Kan man ge
  varandra föremål, slå varandra, dela guldet? Varelserna jagar den de ser
  först.
- **Skalet och sidan på Pages:** fliken kör inte längre spelet när den är
  ansluten, och utan servern spelar den ensam som i dag. Båda vägarna
  måste fortsätta fungera.
- **Det som skickas varje takt** måste mätas med flera sidor innan man
  vet hur många kvällar en server klarar.

## B. En flik är värd

Som när spelet var för två: en flik kör kvällen och de andra ansluter
till den med WebRTC. Servern gör bara det reläerna gjorde: lägger ihop
dem som vill gå ner, och förmedlar adresserna.

- **Billigt för servern,** och koden för att ansluta finns redan.
- **Värden kan fuska,** och de andras vandring tar slut när värdens flik
  stängs. Det finns inget som flyttar kvällen till en annan flik.
- **WebRTC** går inte igenom alla nät utan en TURN-server, som då också
  måste köras ([ensam.md](ensam.md) sköt den åt sidan).

Det är svårare att göra pålitligt än A, och ger inget som A inte ger.
Rekommenderas inte.

## C. Skuggor: var sitt djup, och man ser varandra

Alla i samma **frö** (dagens djup i [servern.md](servern.md), eller ett
som servern delar ut) spelar var sin vandring i sin egen flik, som i
dag. Servern tar emot var var och en är, ett par gånger i sekunden, och
skickar vidare var de andra är.

- **De andra är skuggor.** De syns som en vandrare med en fackla, men de
  är inte i ens egen värld: de öppnar inga kistor där, och varelserna
  jagar dem inte. Ens egen vandring påverkas inte av dem alls.
- **Det passar stämningen.** Man ser ett ljus långt bort i en gång,
  hör steg, ser en fackla som slocknar. Spelet började med två som anade
  varandra i djupet, och det här är det, med vem som helst.
- **Inget går sönder:** samma frö och samma önskemål ger fortfarande samma
  vandring, bilden och pausen är som i dag, och uppspelningen mot fusk i
  servern.md fungerar.
- **Det konstiga:** en skugga kan gå genom en kista man själv har
  öppnat, eller slåss mot något man inte ser. Visar man skuggorna bara på
  avstånd, som ett ljus och ett ljud, och låter dem tona bort nära, märks
  det mindre.
- **Servern** gör lite: tar emot och skickar läget, inget spel. Det
  klarar tusentals.
- **Det kan växa:** de kan ge varandra tecken eller lämna en fackla som
  blir kvar i den andras värld, genom servern, utan att dela resten.

## D. Spöken: andras vandringar, inspelade

Med inspelningen i [servern.md](servern.md) (steg 1) kan servern ge
utdraget några vandringar som andra har gått i samma frö. Fliken spelar
upp dem som spöken som går där de gick, när de gick. Inget i realtid, men
djupet känns besökt, och man kan följa någon som kom upp, eller se var
någon dog.

## Det som gäller alla

- **Samma frö.** Man ser bara andra i samma djup, så servern måste
  bestämma fröet: dagens djup, eller ett frö per samling.
- **Namnen.** Bara vandrarnas slumpade namn syns, så inget behöver
  modereras, som i servern.md. Ingen chatt.
- **De bästa vandringarna** och krönikan behöver säga om man var
  ensam eller inte.
- **Spelet för en.** Användaren valde 2026-12-02 att spelet är för en,
  och tog bort det som var för två ([ensam.md](ensam.md)). A och B gör
  det till ett spel för flera igen. C och D gör det inte: man spelar
  fortfarande ensam, med andra i djupet.

## Frågor om användaren går vidare

1. **Vägen.** C, A, båda (C först), eller ingen?
2. **Med C:** ska skuggorna synas nära, eller bara som ett ljus och ett
   ljud på avstånd?
3. **Med A:** vad ska två kunna göra med varandra, och vad händer med den
   som stänger fliken?
4. **Fröet.** Ska man bara se andra i dagens djup, eller ska servern lägga
   alla som går ner samtidigt i ett gemensamt frö?
