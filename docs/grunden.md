# Grunden

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt i Stegen är byggt 2026-11-29. Takten (steg 2 i förslaget) får en egen plan. Allt provas lokalt tills vidare.

Det här är steg 1 i [forslag.md](forslag.md), Grunden. Målet är att
Djupet står på samma grund som Balen: spelledaren öppnar sidan och
skickar länken, den andra ansluter, och båda ser varandra i lobbyn. Inget
av själva spelet byggs. Planen säger också hur takten ska läggas in i
grunden i steg 2, eftersom den ändrar grundens hjärta.

Grunden kopieras ur Balen (`../balen`), som har byggt och provat den
hela vägen: nätet över WebRTC, skalet, workern med Go/wasm, platserna med
platsnyckeln, övertagandet, pausen, fröet, språken, datafilerna och
ögonblicksbilden. Balen läggs ner (2026-11-29), så grunden kopieras en
gång och blir sedan Djupets egen. Den ligger ändå i egna mappar och vet
inget om spelet, eftersom det håller isär nätet och spelet.

**Djupet är fristående** (2026-11-29). Det är inspirerat av Ormtornet och
Balen, och README säger det, men det som kopieras skrivs om så att det
står på egna ben: inga hänvisningar till Balen eller Ormtornet i kod,
kommentarer, data, sidorna eller README, utom raden om inspirationen.
Kommentarer som "från Ormtornets takeover.go" eller "Balen bygger på"
skrivs om till vad koden gör. Bara förslaget och planerna i `docs/` säger
varifrån något kom. När steget är klart behövs inte `../balen` och
`../ormtornet` för att bygga eller prova; de behövs bara när något ska
kopieras i ett senare steg.

Allt byggs och provas med en lokal server på din dator, som i Balen.
GitHub och Pages står under Senare.

## Det som syns när steget är klart

- **Värdsidan** i skalet: länken med Kopiera inbjudan, vem som har
  anslutit och är redo, och avsnitten Inför nästa vandring (AI-kamrat,
  Frånvarande vandrare och Språk), Fröet och Kommer någon inte in?.
  Längst ner finns Stäng kvällen och Gå in själv.
- **Spelarsidan:** två prickar med var sitt slumpat namn och knappen
  Redo. Den egna pricken är märkt. Är båda redo står det "Båda är redo.
  Vandringen kommer i nästa steg." Med AI-kamraten på räcker det att
  du är redo.
- **Två flikar ser varandra.** Den ena är spelledaren i skalet som går in
  själv, den andra öppnar länken och kommer in över WebRTC. En omladdning
  av någon av dem ger tillbaka samma plats, och en omladdning av skalet
  stänger inte kvällen.
- Ingen grafik utöver det: ingen karta, inga ljud och ingen vandring.

## Hur delarna hänger ihop

Som i Balen:

```
Den andras webbläsare                 Spelledarens flik (skalet)
---------------------                 -----------------------------
spelarsidan                           skal.ts  ── Worker: arbetare.ts
  natet.ts (fetch + WebSocket)          │                 djupet.wasm (Go)
    ├─ BroadcastChannel ───────────────┤                   grund/ + lobbyn
    └─ WebRTC (Trystero, Nostr) ───────┘
                                       ram (iframe): värdsidan eller
                                       spelarsidan (Gå in själv)
```

Lokalt kör Go-programmet samma lobby som en vanlig server, med
websocketen på `/ws`. Sidorna märker ingen skillnad.

## Mapparna

```
djupet/
  main.go, wasm.go            ingångarna: servern och WebAssembly (tunna)
  lobby.go, vard.go, ...      Djupet: lobbyn och värdsidan ovanpå grunden
  grund/                      Go-grunden, vet inget om Djupet
  data/  data/en/             datafilerna och översättningarna
  klient/
    src/grund/                TypeScript-grunden, vet inget om Djupet
    src/                      Djupets sidor: spelarsidan och värdsidan
    *.html                    sidorna, som Vite bygger
  verktyg/                    kontrollen, bygget, robotarna, webbläsarprovet
  LICENSE, LICENSES/          MIT och tredjepartslicenserna
```

## Det som kopieras ur Balen

### Grunden, som den är

| Ur Balen | Ändring |
| --- | --- |
| `grund/` (alla filer och testerna) | Modulens namn: `balen/grund` blir `djupet/grund`. Kommentarerna som nämner Balen eller Ormtornet skrivs om till vad koden gör, och testernas exempeltexter och mappen för inställningarna säger Djupet |
| `grund/wasm/` | Samma ändring av modulens namn |
| `klient/src/grund/` (`arbetare`, `natet`, `rtc`, `skal`, `texter`, `vy`, `kamera`, `stil`, `ljud`) | Som de är. Kameran, stilen och ljudet används först i steg 4, men följer med nu så att grunden kopieras i ett stycke |

Grunden har inget Balen-specifikt inbyggt: spelets namn för Trystero,
reläerna och nycklarna i `localStorage` ligger hos spelet
(`klient/src/installning.ts`, `klient/src/skal.ts`, `wasm.go`) och byts där.

### Spelet ovanpå grunden, förenklat

Det tas ur Balen som det såg ut när grunden var klar (commit `b4e8847`),
alltså lobbyn utan slottet, och skrivs om för Djupet:

| Ur Balen | I Djupet |
| --- | --- |
| `main.go` | Flaggorna `-addr`, `-data`, `-klient`, `-fro`, `-min`, `-ai`, `-sprak`, `-installningar`, `-kontrollera` och `-oppna`. `-ai` är 0 eller 1, `-min` förval 2 |
| `wasm.go` | Samma, med `djupet-installningar` i lagringen |
| `lobby.go` och `lobby_test.go` | Lobbyn med två platser (`MaxPlatser: 2`), namnen, Redo, AI-kamraten som står redo direkt, och bilden. **Utan provomgången** (se fråga 3) |
| `namn.go` | Som den är, med namnen ur Ormtornet (fråga 2) |
| `vard.go`, `installningar.go`, `data.go` | Värdsidans adresser, inställningarna (AI-kamrat, Frånvarande vandrare, Språk) och datafilerna |
| `klient/index.html`, `vardsida.html`, `skal.html`, `src/spelarsida.ts`, `src/vardsida.ts`, `src/skal.ts`, `src/installning.ts`, `src/farger.ts`, `src/stil.css` | Lobbyn och värdsidan utan provomgången. `app = "djupet"`, så att Djupet aldrig hamnar i samma rum som något annat spel på reläerna, och `djupet.wasm` |
| `klient/package.json`, `tsconfig.json`, `vite.config.ts`, `node-fs.d.ts` | Som de är, med paketnamnet `djupet-klient`. Three.js följer med för kameran i grunden |
| `.claude/launch.json` | Djupet på port 8091 och sidan på 8000 |
| `LICENSE`, `LICENSES/` | Som de är (MIT, Three.js, Trystero, noble-secp256k1) |

### Data

| Fil | Innehåll |
| --- | --- |
| `data/spelarsidan.json` | Spelarsidans texter: lobbyn, Redo, när spelledaren inte hittas |
| `data/vardsidan.json` | Värdsidans texter, och besked från servern (`server_...`) |
| `data/namn.json` | Förnamn och tillnamn för vandrarna (fråga 2) |
| `data/natet.json` | Nostr-reläerna, samma som Balens |
| `data/en/` | Samma filer med bara texterna |

Ett test kräver att allt är översatt, och kontrollen körs när programmet
startar och i `verktyg/kontroll.sh`.

### Verktygen

| Ur Balen | Ändring |
| --- | --- |
| `verktyg/kontroll.sh` | Samma steg. Kontrollen av grunden letar efter `"djupet/..."` utanför `djupet/grund`. Ett nytt steg, **Fristående**, stoppar orden Balen och Ormtornet utanför `docs/` och README:s rad om inspirationen |
| `verktyg/bygg-sida.sh`, `servera.sh` | `djupet.wasm` |
| `verktyg/provspelare.mjs` | Som i Balens steg 1: ansluter, trycker Redo, kontrollerar texterna, går och kommer tillbaka med platsnyckeln. Utan slottet |
| `verktyg/textkontroll.mjs`, `.prov.mjs`, `nycklar.mjs` | Som de är |
| `verktyg/webbprov.mjs` | Som i Balens steg 1: skalet, värdsidan, Gå in själv, en spelare med länken över WebRTC på en telefon, Redo, omladdningar av båda och Stäng kvällen. Utan omgången |
| `starta.sh` | Som den är |

### Det som inte kopieras

Allt om slottet: vakterna, ljuset, ljuden, skatterna, leken, gripen,
maskerna, klockan, musiken, klasserna, slutet, reprisen, kartan och
figurerna. Balens provomgång (`data/provomgang.json`) följer inte heller
med. Det Djupet behöver av Balens karta (stilen, ljusbilden) och av
Ormtornets (kameran, modellerna, inredningen, spelkorten) tas i de steg
där det behövs.

## Takten i grunden (steg 2)

Takten byggs i steg 2 och får där en egen plan med det som syns. Här står
hur den läggs in, eftersom den ändrar det grunden är byggd kring.

### Varför rundorna inte räcker

Balens rundor väntar: alla väljer drag samtidigt, och rundan avgörs när
alla har valt eller tiden är slut. I Djupet är vandrarna långt isär, och
den ena ska aldrig vänta på den andra. Världen ska gå av sig själv, tio
gånger i sekunden, och det man vill göra tas emot när det kommer.

### Ersätta eller ligga bredvid

Uppdraget sa att takten ska ligga bredvid rundorna, så att Balen inte
påverkas. När Balen läggs ner behövs inte rundorna längre. **Förslaget är
att takten ersätter rundorna** (fråga 1): det blir en väg genom grunden i
stället för två, och övertagandet, pausen och bilden behöver bara provas
i en. Allt nedan gäller båda valen; ligger takten bredvid blir den ett
läge i `Regler` (`Takt > 0`) och rundorna står kvar som de är.

### Hur takten går

- **Klockan.** `Regler.Takt` är längden på en takt, 100 ms. Djupet läser
  den ur `data/` som takter i sekunden (förval 10). Grunden har en klocka
  som avgör en takt i taget med låset taget, och sedan nästa. Tar en takt
  för lång tid börjar nästa direkt, men takter hoppas aldrig över, så att
  världen går lika i en långsam flik, bara långsammare.
- **Önskemålen.** Sidan skickar `{"t":"onskan","onskan":"..."}` när
  vandraren vill något: gå åt ett håll, gå till en ruta, anfalla, stå
  still. Grunden kontrollerar det med spelet och behåller det senaste per
  plats till nästa takt. Det är spelet som minns önskemålet mellan
  takterna (den som håller en piltangent går tills hen släpper), så
  grunden behöver bara lämna över det som är nytt.
- **Ett avgörande.** Varje takt anropar grunden spelet med takten och de
  nya önskemålen: `Takt(k, nr, onskemal map[int]string) (slut bool)`.
  AI:n får sitt önskemål precis före, för de platser den styr:
  `AIOnskan(k, p) string`, där tomt betyder att fortsätta som förut.
- **Tiden räknas i takter.** Spelet räknar allt i takter (en fackla
  brinner i 3000 takter, en varelse slår var åttonde), aldrig i
  väggklocka. Då ger samma frö och samma önskemål i samma takter samma
  vandring, och simuleringen går utan väntan. Takten kommer i sin tur
  från `k.Takt()`.
- **Det som skickas.** Grunden skickar tillståndet till sidorna efter
  varje takt, och sidan får takten och dess längd i grundens vy (`takt`,
  `taktMs`), så att figurerna kan glida mjukt mellan rutorna. Vad varje
  spelare får av djupet bestämmer spelet i `Tillstand`, som i dag. Bara
  det nära och det man ser, som förslaget säger, kommer i steg 3 och 5.
- **Ingen väntan på någon.** Takten avgörs på tiden, inte när alla har
  valt, och en människa som inte önskar något står bara still.

### Övertagandet och pausen

- **Frånvarande vandrare** räknas i sekunder: när sidan har varit borta
  så länge som spelledaren har valt tar AI:n över (grunden räknar om till
  takter). Återkomsten ger platsen tillbaka direkt, som i dag.
- **Att stå still räknas inte** (fråga 4). I rundorna tog AI:n över den
  som lät tiden gå ut, eftersom det höll uppe de andra. I takten hindrar
  ingen någon, och att stå still och lyssna eller vänta vid ett lås är en
  del av spelet.
- **Pausen** är densamma: när ingen människa är ansluten står takten
  still, så att AI-kamraten inte spelar klart vandringen ensam. Den
  börjar gå igen när någon kommer tillbaka.

### Bilden, taket och simuleringen

- **Bilden** sparar takten och önskemålen som inte är avgjorda, i stället
  för rundan, dragen och tiden som var kvar. Den sparas som i dag högst
  var fjärdedels sekund, inte en gång per takt. Efter en omladdning står
  takten pausad tills någon har anslutit, som rundan gör i dag.
  Bildversionen blir 2.
- **Taket** som stoppar en omgång som aldrig tar slut räknas i tid:
  efter 24 timmar i takter stoppas vandringen med ett fel. Facklan gör
  slut på den långt innan.
- **Simuleringen** (`grund.Simulera`) kör takterna direkt efter varandra
  utan klocka när bara AI spelar, med frön i följd. Samma frö ger samma
  utfall.

### Testerna

Ett litet provspel i `grund/`, som provspelet med rundor i Balen men i
takt: prickar som går ett steg per takt mot sitt önskemål. Testerna
provar att takten går utan att vänta på någon, att det senaste önskemålet
gäller, att AI:n tar över efter så många sekunder borta och släpper vid
återkomsten, att den som står still inte tas över, pausen, bilden mitt i
en vandring, och att simuleringen ger samma utfall med samma frö.
Robotarna i steg 2 går runt med önskemål och kommer tillbaka mitt i.

## Stegen

Varje delsteg är en commit, byggda i ett svep med ett stopp när två
flikar ser varandra (fråga 5). Repot är ett lokalt git-repo på `main`.

1. **Repot.** `go.mod` (`module djupet`, Go 1.27), `LICENSE` och
   `LICENSES/`, `klient/` med Vite och TypeScript, `verktyg/kontroll.sh`
   och `docs/andringar.md`. `CLAUDE.md`, README och `.gitignore` finns
   redan. *Prova:* `verktyg/kontroll.sh` går igenom. Byggt 2026-11-29.
2. **Grunden.** `grund/` och `klient/src/grund/` kopierade, med modulens
   nya namn. *Prova:* `go test ./...` med Balens tester. Byggt
   2026-11-29. Kommentarerna som sa varifrån något kom är omskrivna, och
   kontrollen Fristående stoppar namnen på de tidigare projekten.
3. **Lobbyn lokalt.** `lobby.go`, namnen, `main.go`, värdsidan,
   inställningarna, datafilerna på båda språken och de två sidorna.
   Robotarna och textkontrollen. *Prova:* `./starta.sh`, två flikar, Redo,
   och robotarna. Byggt 2026-11-29. AI-kamraten är ett val av eller på,
   och Frånvarande vandrare har valen 15, 30 och 60 sekunder och aldrig;
   valet sparas men gäller först när takten finns. Robotarna trycker
   Redo, går och kommer tillbaka till samma plats.
4. **Skalet, WebAssembly och bilden.** `wasm.go`, `bygg-sida.sh` och
   `servera.sh`. *Prova:* bygg sidan, öppna skalet, öppna länken i en
   annan webbläsare och ladda om båda. Byggt 2026-11-29 och provat i två
   flikar.
5. **Webbläsarprovet och dokumentationen.** `verktyg/webbprov.mjs` på båda
   språken, README med Starta, Spela från en länk och Prova.
   *Prova:* `node verktyg/webbprov.mjs webbprov sv` och `en`. Byggt
   2026-11-29. Provet hittade ett fel i skalet, som rättades: det mindes
   vilken sida ramen visade bara en gång i sekunden, så en omladdning
   strax efter Gå in själv visade värdsidan och spelledaren stod som
   borta. Nu minns skalet sidan så fort ramen har laddat den. Två av
   reläerna i `data/natet.json` svarade inte (`relay.nostr.net` och
   ibland `relay.primal.net`); de andra räckte.

## Senare

- **GitHub och Pages.** Som i Balen läggs de åt sidan tills spelet går
  att spela; förslaget har Pages i steg 9. När det blir dags skapas repot
  `Thohig/djupet`, publikt, med `kontroll.yml` och `sida.yml` som i
  Balens plan (fråga 6).
- **TURN.** Inte nu. Anslutningen i `grund/rtc.ts` tar redan en lista med
  ICE-servrar, så att en reläserver kan läggas till utan att något annat
  ändras.

## Frågor och förslag

1. **Ska takten ersätta rundorna?** Uppdraget sa bredvid, men Balen läggs
   ner och Djupet är fristående. *Förslag:* takten ersätter rundorna i
   steg 2. Grunden blir enklare och det finns bara en väg att prova.
2. **Vandrarnas namn.** *Förslag:* namnen ur Ormtornets `data/namn.json`,
   kopierade som Djupets egna: ett nordiskt förnamn och ett tillnamn som
   Askhand, Nattöga och Lättfot. De passar ett djup bättre än Balens
   1700-talsnamn. Tillnamnen översätts på engelska.
3. **Provomgången.** Balen hade en provomgång med rundor i lobbyn för att
   prova övertagandet innan spelet fanns. *Förslag:* ingen provomgång. I
   steg 2 kommer takten med en prick per spelare som går, och då provas
   övertagandet och pausen på riktigt. Till dess står lobbyn kvar med
   "Båda är redo".
4. **Ska den som står still tas över?** *Förslag:* nej, bara den vars sida
   är borta. Ingen väntar på någon i realtid.
5. **Stopp efter varje delsteg eller ett?** *Förslag:* ett stopp när alla
   fem är byggda, med en commit per delsteg.
6. **GitHub.** Förslaget säger ett nytt repo på GitHub. *Förslag:* lokalt
   tills vidare, som i Balen, och `Thohig/djupet` när du säger till.
7. **Orden.** *Förslag:* orden i `CLAUDE.md`: **vandraren** och
   **vandringen** ur Ormtornet för spelaren och omgången, **AI-kamraten**,
   **kvällen** för allt så länge skalet är öppet, och **takten** och
   **önskemålen**. I koden står grundens ord kvar (`Kvall`, `Plats`,
   omgången).
