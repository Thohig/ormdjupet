# Slutet: krönikan och GitHub Pages

Status: allt är byggt. A godkänd 2026-11-29 med förslagen på frågorna; B förberedd och utlagd samma dag (användaren: ”Ja, förbered B” och ”Ja, lägg ut”).

Det här är steg **9**, det sista i [forslag.md](forslag.md): ”krönikan
med båda vägarna, och GitHub Pages”. Det har två delar som inte hänger
ihop, och de byggs och godkänns var för sig:

- **A. Krönikan** berättar vandringen när den är slut: båda vägarna
  bredvid varandra, med var de korsades och var de nästan gjorde det.
  Förslaget säger det så: ”Krönikan berättar sedan båda vägarna bredvid
  varandra, med var de korsades och var de nästan gjorde det.” Den byggs
  först, lokalt som allt annat.
- **B. GitHub och Pages** gör spelet spelbart från en adress utan en
  lokal server. CLAUDE.md säger att jag ska fråga innan jag börjar på
  det, och det är något som syns utåt, så det börjar först när du har
  sagt ja till just det (fråga 7).

Krönikan bygger på Ormtornets berättelse om vandringen
(`docs/berattelsen.md` där), men Djupet har två vägar i stället för en
gemensam runda, så den ser annorlunda ut.

## A. Krönikan

### Det som syns när vandringen är slut

I stället för rutan ”Vandringen är slut” kommer krönikan över hela
spelarsidan, för båda:

- **Kartan över båda vägarna** överst, på pergament som pergamentet:
  allt båda har utforskat, och var sin väg som en linje i sin färg från
  ingången till där vandringen slutade. Märken visar ingångarna, där ni
  möttes, där ni var närmast varandra utan att se varandra, där vägarna
  korsades (samma ruta, med hur långt emellan i tid), där någon dog, och
  tecknen ni ristade.
- **Två spalter** under kartan, en för var och en med namnet i sin färg,
  klassen och personligheten för en AI. I spalten står vandringens
  höjdpunkter i tidsordning, var och en med sitt minikort och tiden:
  ”Efter 2 min: fällde en blek varelse”, ”4 min: öppnade en kista, 31
  guld”, ”6 min: gick upp med 140 guld”. Där vägarna möttes, korsades
  eller nästan möttes står det mitt emellan spalterna, på samma höjd i
  tiden.
- **Resultatet** längst ner: för var och en hur det slutade (uppe eller
  död, och av vad), guldet som kom upp, hur långt bort hen kom och hur
  länge hen var nere.
- **Minikorten** går att trycka upp, som under vandringen.
- **Till lobbyn** som förut, för spelledaren. Krönikan finns kvar tills
  nästa vandring börjar, också efter en omladdning.

### Det som sparas

- **Vägen**: varje vandrares rutor, en gång per steg, med takten för
  varje tionde, så att kartan kan rita vägen och krönikan säga när.
  Vägen ligger i vandringen och sparas i bilden.
- **Höjdpunkterna**: varje spelkort en vandrare får sparas också, med
  takten, så att krönikan kan välja bland dem. Vilka sorter som är
  höjdpunkter, och hur många som tas med, står i
  `data/kronikan.json`.
- **Närmast och korsningarna** räknas när vandringen tar slut, ur båda
  vägarna: den takt de var närmast varandra utan att se varandra, och
  rutorna båda har gått på, med den kortaste tiden emellan.
- **Krönikan** byggs en gång, när vandringen är slut, och skickas och
  sparas som den är, så att den inte ändrar sig.

### Data

| Fil | Innehåll |
| --- | --- |
| `data/kronikan.json` | Vilka kort som är höjdpunkter, hur många per vandrare, hur nära ”nästan” är, och färgerna på kartan |
| `data/spelarsidan.json` | Krönikans rubriker, raderna om tiden, mötet, korsningen och resultatet |
| `data/en/` | Samma texter på engelska |

### Verktygen

- **Go-testerna** provar att vägen sparas och kommer med i bilden, att
  närmast och korsningarna blir rätt för två vägar vi ritar själva, att
  höjdpunkterna väljs och ordnas efter data, och att krönikan inte
  ändras när tillståndet skickas igen.
- **Simuleringen** skriver hur nära två AI-vandrare kom varandra när de
  inte möttes, så att mötesläget går att justera.
- **Webbläsarprovet** spelar till slutet, ser krönikan på datorn och
  telefonen, laddar om och ser den igen, och tar bilder.

### Stegen

1. **Vägen och höjdpunkterna:** det som sparas, närmast och
   korsningarna, och simuleringens rad om hur nära de kom.
2. **Krönikans karta:** båda vägarna och märkena.
3. **Spalterna och resultatet,** med minikorten och det som står mitt
   emellan.
4. **Webbläsarprovet och dokumentationen.** Sedan stannar jag, så att du
   kan prova krönikan innan något läggs ut.

### Så blev det

- **Kartan** pressar ihop det tomma mellan vägarna till en smal remsa,
  märkt med två vågiga streck, när de ligger mer än 40 rutor isär. Annars
  blev båda vägarna små i var sin kant.
- **Krönikan byggs också** när spelledaren avslutar vandringen; den som
  var kvar nere står som ”Var kvar nere när vandringen avslutades.”
- **Loggen** döljs medan krönikan står uppe.
- **Simuleringen** visar varför AI-vandrarna så sällan möts: när de inte
  möttes var de i mitten 180–220 rutor ifrån varandra som närmast
  (`-simulera 20 -ai 2 -fro 1`).
- **Webbläsarprovet** ser krönikan på datorn och telefonen och efter att
  telefonen har laddat om.

## B. GitHub och Pages

Det här börjar först när du har sagt ja (fråga 7), och när namnet är
bestämt (fråga 6), eftersom repot, adressen och sidans titel bär namnet.

- **Repot** skapas publikt på GitHub, som `docs/grunden.md` säger
  (`Thohig/ormdjupet`), och historiken pushas dit.
  Inget byggt checkas in, och inget i `data/` är hemligt.
- **Två arbetsflöden** i `.github/workflows/`:
  - `kontroll.yml` kör `verktyg/kontroll.sh` vid varje push och pull
    request.
  - `sida.yml` bygger sidan med `verktyg/bygg-sida.sh` och lägger ut den
    på Pages vid varje push till `main`.
- **Pages** slås på med GitHub Actions som källa.
- **README** får adressen överst, och hur man spelar från den: spelledaren
  öppnar adressen, skickar länken, och den andra öppnar den.
- **Provet:** webbläsarprovet körs mot Pages-adressen i stället för den
  lokala sidan, en gång, och ser att skalet, WebRTC över reläerna och en
  hel vandring fungerar därifrån.
- **TURN** väntar fortfarande. Utan den kommer vissa mobil- och jobbnät
  inte fram, som i Ormtornet; README säger det.

### Så blev det

- **Repot** <https://github.com/Thohig/ormdjupet> är publikt, och
  spelet ligger på <https://thohig.github.io/ormdjupet/>. Båda
  arbetsflödena gick igenom första gången (Kontroll på 1 min 20 s, Sida
  på 57 s).
- **Webbläsarprovet** tar en adress som tredje argument och provade hela
  kedjan mot Pages på båda språken utan fynd: skalet, länken över
  reläerna, en vandring, omladdningen och krönikan.
- **Reläet** `wss://relay.primal.net/` svarade inte under provet. Det
  fungerade från en vanlig webbläsare men stängde ute Chromium utan
  fönster, som `relay.damus.io`, så det byttes mot `wss://nos.lol` i
  `data/natet.json`.
- **Raden med ett namn** överst i `docs/forslag.md` och
  `.claude/launch.json` följde med, eftersom inget annat sades före
  första push.

## Frågor och förslag

1. **Krönikans form.** *Förslag:* kartan överst, två spalter med
   höjdpunkter och minikort, och resultatet sist, som ovan.
2. **Vad är ”nästan”?** *Förslag:* två saker: när de var närmast
   varandra utan att se varandra (om det var inom `nara_rutor`, 12), och
   rutor båda har gått på, med den kortaste tiden emellan. Båda står på
   kartan och mitt emellan spalterna.
3. **Hur många höjdpunkter?** *Förslag:* högst åtta per vandrare, de
   viktigaste efter spelkortens ordning, och alltid mötet, döden och att
   gå upp.
4. **Minikort framför loggens rader under vandringen** (som väntade från
   steg 7). *Förslag:* nej; de kommer i krönikan, där det finns plats.
5. **Värdsidan.** *Förslag:* den visar bara resultatet (uppe eller död,
   och guldet), inte krönikan, eftersom spelledaren ser den på
   spelarsidan när hen spelar med.
6. **Namnet.** *Förslag:* bestäm namnet innan B, så att repot och
   adressen inte behöver byta namn efteråt. *Bestämt 2026-11-29:*
   Ormdjupet. Det byttes i titlarna, texterna på båda språken, README och
   CLAUDE.md, men inte i koden (modulen `djupet` och mappen heter som
   förut).
7. **Får jag skapa repot, pusha och slå på Pages?** Det är publikt och
   syns utåt, så jag gör det bara när du säger ja till det, och frågar
   vilket konto det ska ligga på. *Förslag:* `Thohig`, som i
   `docs/grunden.md`.
