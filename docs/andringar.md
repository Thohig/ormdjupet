# Ändringar

Nyast först.

## 2026-11-29

- **Grunden, steg 5: webbläsarprovet.** `verktyg/webbprov.mjs` bygger
  sidan och provar hela kedjan i Chromium, med spelledaren på en dator och
  den andra på en telefon som kommer med länken: skalet, lobbyn, Gå in
  själv, Redo, omladdningar av båda och Stäng kvällen, på båda språken.
  Skalet minns nu vilken sida ramen visar så fort den har laddats, så att
  spelledaren som laddar om strax efter Gå in själv är kvar på sin plats.
  README beskriver hur man startar, spelar från en länk och provar.
- **Grunden, steg 4: skalet och WebAssembly.** `verktyg/bygg-sida.sh`
  bygger Djupet som en sida, med kvällen i `djupet.wasm`, och
  `verktyg/servera.sh` lämnar ut den på hela wifit. Spelledaren öppnar
  sidan och kommer till skalet, som visar värdsidan. Den andra ansluter
  med länken `#rum=<kod>&nyckel=<nyckel>`. Kvällen sparas i fliken, så att
  en omladdning av skalet ger tillbaka lobbyn med samma platser och Redo.
- **Grunden, steg 3: lobbyn lokalt.** `./starta.sh` öppnar värdsidan,
  och två flikar ser varandra i lobbyn med var sin prick, ett slumpat
  namn och Redo. Kvällen har två platser, och AI-kamraten kan ta den
  andra. Värdsidan har Bjud in, Vid ingången, Inför nästa vandring
  (AI-kamrat, Frånvarande vandrare i sekunder och Språk), Fröet, Kommer
  någon inte in? och Stäng kvällen. Texterna finns på svenska och
  engelska, och vandrarna får nordiska namn som Agnes Askhand. Robotarna
  trycker Redo, går och kommer tillbaka till samma plats.
- **Grunden, steg 2: grunden.** `grund/` och `klient/src/grund/` är
  kopierade med sina tester: kvällen med platserna och platsnyckeln,
  rundorna, övertagandet och pausen, fröet, simuleringen, datafilerna med
  språk och kontroll, inställningarna, ögonblicksbilden, den lokala
  servern med websocketen och bryggan till WebAssembly, och i
  TypeScript skalet, workern, WebRTC, vägen till kvällen, texterna,
  kameran, stilen och ljudet. Modulen heter `djupet/grund`, och inget i
  grunden hänvisar längre till de tidigare projekten. Rundorna ersätts
  av takten i steg 2 i förslaget.
- **Grunden, steg 1: repot.** `go.mod` med paketet `grund/`, klienten i
  `klient/` med Vite och TypeScript och en tom spelarsida, MIT-licensen
  med licenstexterna för Three.js, Trystero och noble-secp256k1 i
  `LICENSES/`, och `verktyg/kontroll.sh` med alla kontroller, bland dem
  att grunden inte importerar något från spelet och att Djupet är
  fristående.
- **Planen för grunden** i [grunden.md](grunden.md), godkänd med
  förslagen på frågorna. Allt provas lokalt tills vidare.
