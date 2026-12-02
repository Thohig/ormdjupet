# Djupet – samlat förslag

Nov 29, 2026 · @Thohig

> **Spelet blev för en** (användaren 2026-12-02, [ensam.md](ensam.md)): en
> spelare, ingen AI, och nivåer nedåt. Förslaget nedan beskriver spelet
> för två, som det var tänkt från början.

## Sammanfattning

Djupet (arbetsnamn) är en oändlig dungeon crawler för två spelare, eller en spelare och en AI, i webbläsaren. De två går in genom olika ingångar långt ifrån varandra. De kan mötas, men det är inte säkert, och det mesta av spelet handlar om att ana den andra: spår, ljud och saker hen lämnat efter sig.

Spelet går i realtid på ett rutnät. Världen genereras i chunks från fröet, så att båda ser samma dungeon utan att den skickas över nätet. Det körs i spelledarens flik utan server, med Balens grund för nätet, och ser ut och känns som Ormtornet: samma murar, facklor, figurer, kamera och spelkort.

## Hur det blev

Förslaget står kvar som det skrevs den 29 november. Det här är det som
blev annorlunda när spelet byggdes, enligt [riktningar.md](riktningar.md)
och steg 0 i [motet.md](motet.md) (2026-12-02):

- **Natten är klockan, och facklan resursen.** Förslaget säger att ingen
  klocka slutar vandringen, bara facklan. Nu har vandringen en natt som
  spelledaren väljer (30, 60 eller 90 minuter), med dånet, ljusschaktet
  och gryningen ([natten.md](natten.md)). Facklan brinner fortfarande
  ner, och den är resursen man behöver den andra för: en fackla hen ger
  en, eller en hen satte upp på väggen. Natten utan gräns
  finns bara för simuleringen och proven.
- **Tre klasser med Magikern**, inte fyra med Lyktbäraren och Lyssnaren:
  Legoknekten håller fronten, Tjuven hittar guld och fällor, Magikern slår
  på avstånd ([varelserna.md](varelserna.md), [tjuven.md](tjuven.md)).
- **Mötesläget ger bara avståndet mellan ingångarna.** Rämnan och
  korsningarna är borttagna, och djupet är öppet
  ([oppet-djup.md](oppet-djup.md)); Sällan, Ibland och Ofta lägger
  ingångarna längre isär eller närmare.
- **En nivå tills riktning A.** Djupet växer utåt men inte nedåt än, och
  ”djupt” betyder i dag långt från ingången. Nivåerna kommer med
  riktning A, efter mötet i centrum.
- **Ett steg tar tre takter**, ungefär 3,3 rutor i sekunden, inte fyra
  (`data/takt.json`).
- **Att ana den andra** är en regel i stället för att ingen ser den andra
  på avstånd; se Två ingångar och mötet.
- **Sällskapet Ensam** är borttaget: den som vill spela själv spelar med
  AI-kamraten, eftersom spelet handlar om den andra.

## Bilden och målet

Under jorden finns ett djup som aldrig tar slut. Två vandrare går ner samma natt, var och en genom sin egen ingång, och vet bara att den andra finns där nere någonstans.

- **Målet:** komma så djupt som möjligt och ta med sig så mycket som möjligt upp igen. Det man bär när man dör går förlorat, eller blir liggande för den andra att hitta.
- **Samarbete med egna belöningar.** Var och en har sin egen packning och sitt eget djup. Ni vinner på att hjälpa varandra, men ingen måste.
- **Mötet är en lättnad.** När ni hittar varandra kan ni dela, läka och ta det som kräver två. Spåren av den andra ska kännas hoppfulla, inte hotfulla.
- **En vandring** slutar när båda har gått upp eller dött. Krönikan berättar sedan båda vägarna bredvid varandra, med var de korsades och var de nästan gjorde det.

## Djupet

Världen delas i chunks på 32 × 32 rutor som genereras deterministiskt från fröet och chunkens koordinater. Samma frö ger samma djup, och bara det som ändrats (öppnade dörrar, döda varelser, tagna saker) behöver sparas och skickas.

- **Rutnätet är fritt:** rum, korridorer, grottor och schakt, inte Ormtornets fasta rum på 9 × 9.
- **Djupet växer nedåt och utåt.** Ju längre från ingången man kommer, desto farligare och rikare blir det. Trappor ner byter till en ny nivå med egna chunks.
- **Nivåerna har karaktär:** murar och facklor överst, sedan valv, grottor, och längst ner det som lever. Ormtornets avslöjande (kritan som andas, revben, väggar av kött) blir hur djupet ser ut längre ner, inte en klocka.
- **Innehållet ligger i `data/`:** rumstyper, varelser, fällor och föremål per nivå, som i Ormtornet och Balen.
- **Ingen sol.** I stället för en klocka som slutar vandringen är det facklan som tar slut: man bär ljus för en viss tid, och ljuset är det som tvingar en upp eller vidare.

## Två ingångar och mötet

Ingångarna läggs långt isär, till exempel 6–10 chunks, och generatorn bestämmer hur vägarna mellan dem ser ut. Därmed kan spelet styra hur ofta man möts utan att bestämma när.

- **Korsningarna:** mellan de två områdena lägger generatorn ett antal förbindelser, var och en med en sannolikhet att vara öppen. En kan vara rasad, låst från andra sidan eller gömd.
- **Mötesläget ställs på värdsidan:** Sällan, Ibland eller Ofta, som ändrar hur många och hur öppna förbindelserna är.
- **Djupet drar ihop vägarna.** På de djupare nivåerna ligger ingångarnas områden närmare, så att den som går djupt förr eller senare hamnar nära den andra.
- **Att ana den andra** (i stället för ”ingen ser den andra på avstånd”, 2026-12-02): man ser den andra bara i det man själv ser, men man får veta att hen finns på några utvalda sätt, och inga andra:
  - **spåren** hen lämnar: fotspåren, facklorna på väggen, tecknen och det som blir kvar,
  - **ljuden genom väggarna**, svaga och med en riktning,
  - **skenet** från hens fackla bakom en vägg,
  - **kristallerna** som klingar mot hen,
  - **klyftorna**, där hen syns på andra sidan och det räknas som ett möte,
  - den som **har gått upp**, som ser den andra,
  - och den dödas **viskning**.
- **När ni möts** får båda ett stort kort. Ni kan ge varandra föremål, läka varandra och öppna det som kräver två (tunga gallergrindar, dubbla spakar, skattkammare med två lås).
- **Ni kan skiljas igen.** Det är inte meningen att man ska gå ihop resten av vandringen; ett lås kan kräva att den ena håller och den andra går.

## Spåren av den andra

Det mesta av känslan kommer härifrån: man vet att den andra har varit här, men inte när eller hur det gick.

| Spår | Vad man ser eller hör | Hur länge det finns kvar |
| --- | --- | --- |
| Fotspår | Spår i den andras färg på golvet, som bleknar | Några minuter |
| Fackla på väggen | En fackla den andra satt upp brinner fortfarande, eller har slocknat | Tills den brunnit ut |
| Öppnade dörrar och tomma kistor | Det den andra redan tagit | Hela vandringen |
| Fallna varelser | Den andra har stridit här | Hela vandringen |
| Ljud genom väggar | Strid, ett skrik eller en spak som dras, svagt, med en riktning | Bara när det händer i närheten |
| Ristade tecken | Ett kort meddelande ur en fast lista (”fara”, ”skatt”, ”vänta här”, ”jag gick ner”) | Hela vandringen |
| Lämnade saker | Ett föremål lagt på golvet till den andra | Tills någon tar det |
| Den dödas packning | Allt den andra bar när hen dog | Hela vandringen |

Ormtornet har redan spåren och ljuden från grannrummen (`docs/synlighet.md`) och den dödas guld (`docs/den-dodes-guld.md`). Tecknen är en fast lista i `data/` och inte fri text, så att de går att översätta och inte kan missbrukas.

Spår som hänger ihop med varandra kan också hjälpa den andra: en spak på din sida som öppnar ett galler på hens sida, eller en bro du sänker utan att veta vem som behöver den.

## Vandraren

Spelet går i realtid på rutnätet, eftersom samtidiga drag skulle låta den ena vänta på den andra fast de är långt isär.

- **Rörelse:** ett steg per ruta, ungefär fyra rutor i sekunden, med piltangenterna, WASD eller ett tryck på golvet. Figuren går mjukt mellan rutorna, som i Ormtornet.
- **Takten:** spelledarens flik avgör världen tio gånger i sekunden. Varelserna, fällorna och facklorna lever i den takten.
- **Strid:** man anfaller genom att gå mot en varelse, med en kort väntan mellan slagen som klassen och vapnet bestämmer. Ormtornet har bara anfall sedan 2026-11-24 (`docs/bara-anfall.md`), och det håller striden lätt att läsa också i realtid.
- **Facklan** lyser upp en radie runt vandraren och brinner ner. Nya facklor hittas eller tas från väggarna. I mörker ser man bara det närmaste, och varelserna får ett övertag.
- **Att gå upp:** man kan vända tillbaka mot sin ingång, eller hitta en schakt uppåt. Det man bär upp är det som räknas.
- **Döden:** den som dör faller och blir liggande med sin packning. Den andra kan hitta den, ta det den bar och kanske få en sista viskning. En vandring kan sluta med att en går upp med bådas byte.

## Varelser, fällor, klasser och föremål

Innehållet börjar med det Ormtornet redan har, flyttat in i Djupets `data/` och anpassat till realtid.

| Innehåll | Från Ormtornet | Det som ändras |
| --- | --- | --- |
| Varelser | 5 med egna modeller och sätt att dö: `krypare`, `yngel`, `fjallvakt`, `gallgast`, `benvaktare` | De rör sig och anfaller i takten, och fler kommer per nivå |
| Fällor | 10, med kort och nedtonat kort när man klev förbi | Utlöses när man kliver på rutan; vissa syns först i facklans sken |
| Klasser | 11, från `legoknekt` och `tjuv` till `lyktbarare` och `lyssnare` | Börja med 4. Lyktbäraren (ljuset) och Lyssnaren (ljuden genom väggarna) passar extra bra här |
| Föremål | Passiva föremål, förbannelser och föremål med två sidor (`docs/tva-sidor.md`) | ”Två sidor” vänder efter djup eller tid i stället för solen |

Ormen, tornets hemlighet och namnet som viskas följer inte med i första versionen. De hör till ett torn med ett slut. Djupet kan senare få en egen hemlighet längst ner.

## AI-kamraten

När man spelar ensam fyller en AI den andra platsen. Den ska kännas som en person där nere, inte som en perfekt spelare.

- **Samma vy som en människa,** som Ormtornets datorspelare (`ai.go`): den ser bara det dess fackla lyser upp och vet inte var du är.
- **En personlighet** ur `data/ai.json`: försiktig, girig eller nyfiken. Den bestämmer hur djupt den går och när den vänder.
- **Den lämnar spår** som en människa gör: tecken i väggen, facklor, saker den inte vill ha.
- **Den kan hamna i trubbel.** Ett ljud av strid du kan gå mot, eller dess packning du hittar längre fram.
- **Den tar över en plats** när en människa tappar anslutningen och släpper den när hen kommer tillbaka, med grundens regler (`grund/overtagande.go`). I realtid räknas frånvaron i sekunder i stället för rundor.
- **Den är också provspelaren.** Två AI-vandrare i samma djup är sättet att prova mötena och balansen utan människor, som robotarna i `verktyg/provspelare.mjs`.

## Spelkorten

Spelkorten följer med som de är: loggen berättar vad som hände, och kortet visar vad det gjorde med dig (`docs/spelkort.md`). Ormtornets 64 motiv ritas som SVG i kod (`web/kort.js`) och kopplas till innehållet med fältet `bild` i `data/`.

- **De görs om till en TypeScript-modul,** enligt Balens regel att klienten är TypeScript i moduler. Balens `klient/src/spelkort.ts` är en början.
- **I realtid** kommer ett kort när något ändrar dig, inte en gång per runda. Flera saker inom några sekunder blir minikort i raden bredvid, som i dag.
- **Nya motiv för spåren:** fotspår i den andras färg, en fackla som brinner, ett ristat tecken, ljud genom väggen, den dödas packning. Mötet får ett stort kort för båda.
- **Krönikan** visar båda vandringarna med minikort framför raderna, och markerar där vägarna korsades.

## Grafiken och kameran

Djupet ska se ut och kännas som Ormtornet: mörkt och varmt, murar av enskilda stenar, stengolv, facklor som fladdrar, målade figurer med tunn kontur, och en kamera som är nära vandraren.

**Kameran tas från Ormtornet** (`klient/src/karta.ts` och `web/map.js`), eftersom en crawler handlar om att vara nära och se lite:

- Den följer den egna vandraren, och mitten glider efter mjukt (tidskonstant cirka 160 ms).
- Nivåerna Nära, Mellan och Långt, med en lång mjuk zoom på 1,1 s mellan dem, 0,4 s när bara platsen byts, och direkt följning med hjulet och fingrarna. Rummet, en nivå närmare, på telefonen.
- Rombens hörn skärs av när den följer någon, så att det närmaste blir större.
- Facklan, mörkrets radie och skuggkameran följer med kameran.
- Bilden centreras i den del som syns när loggen eller kortet täcker en del av skärmen.
- Ormtornets nivå Allt finns inte i en oändlig värld. Den blir ”allt du har utforskat på den här nivån”, med ett tak.

**Det praktiska tas från Balens `grund/kamera.ts`:** att nypa, dra och knappa på golvet, och att kameran är skild från spelet.

**Stilen tas från Balens `grund/stil.ts`,** som redan är Ormtornets texturer, målade yta och konturer utan något om tornet. Texturerna läggs efter läget i världen, så att stenarna är lika stora överallt och chunks möts utan skarvar.

**Ljuset** är Balens: en ljusbild med en pixel per ruta för mörkret och det utforskade, och bara de facklor som står närmast mitten av bilden som riktiga ljus i three.js (Balen använder sex). Ormtornets enda fackla räcker inte för ett djup fullt av facklor.

**Chunks byggs och kastas** medan man går: varje chunk slås ihop till en form per material, som Ormtornets torn, och chunks längre bort än två från kameran släpps. Det tunga (konturer, skuggor) slås av när det går trögt, som i båda spelen.

**Modellerna** för klasserna och varelserna, och inredningen, kommer från Ormtornets `modeller.ts` och `inredning.ts`. Balens figurer är maskeradgäster och passar inte.

## Tekniken och det som återanvänds

Djupet byggs som Balen: Go som WebAssembly i en worker i spelledarens flik, TypeScript-klient byggd med Vite, och spelaren ansluter med en länk över WebRTC. Allt innehåll ligger i `data/` på svenska och engelska.

| Del | Varifrån | Ändring |
| --- | --- | --- |
| Nätet, skalet, workern, platserna, språken, datafilerna, ögonblicksbilden | Balens `grund/` och `klient/src/grund/` | Som de är |
| Fröet | Balens `grund/fro.go` | Plus en slump per chunk: frö, nivå och koordinater |
| Rundorna | Balens `grund/rundor.go` | Ersätts av en takt: tio avgöranden i sekunden, och spelarens önskemål (gå hit, anfall) tas emot mellan dem |
| Övertagandet | Balens `grund/overtagande.go` | Frånvaro räknas i sekunder i stället för rundor |
| Det som skickas | Ormtornets `stateFor` | Bara chunks och händelser nära varje spelare, och bara det den kan se |
| Ögonblicksbilden | Balens `grund/bild.go` | Sparar fröet och det som ändrats, aldrig hela djupet |
| Stilen och kameraklassen | Balens `stil.ts` och `kamera.ts` | Kamerans beteende från Ormtornet (se Grafiken) |
| Ljusbilden | Balens `karta3d.ts` | Byggs per chunk |
| Modellerna och inredningen | Ormtornets `modeller.ts` och `inredning.ts` | Som spelets egna filer |
| Spelkorten | Ormtornets `web/kort.js` och `spelkort.go` | Till TypeScript, nya motiv |
| AI:n | Ormtornets `ai.go` | Ny, för realtid och oändlig värld |
| Robotarna och webbläsarprovet | Balens `verktyg/` | Anpassas |

Grunden ska fortfarande inte veta något om spelet. Takten blir ett nytt alternativ i grunden bredvid rundorna, så att Balen inte påverkas.

För två spelare räcker WebRTC utan relä. Det finns fortfarande ingen TURN-server, så vissa mobil- och jobbnät stoppar anslutningen, som i Ormtornet.

## Första versionen och stegen

Första versionen har en nivå som aldrig tar slut, två ingångar, fyra klasser, Ormtornets fem varelser och tio fällor, spåren och AI-kamraten. Varje steg får en egen plan i `docs/`, en commit och ett stopp för att prova, som i Balen.

1. **Grunden:** nytt repo med Balens grund kopierad, lobbyn och länken. Två flikar ser varandra.
2. **Takten:** takten i grunden bredvid rundorna, med test och robotar. En prick per spelare som går i realtid på en tom yta.
3. **Generatorn:** chunks från frö och koordinater, två ingångar långt isär och korsningar med inställbar sannolikhet. Provas med en platt karta och simulering.
4. **Kartan:** Three.js med Ormtornets kamera, Balens stil och ljusbild, chunks som byggs och släpps. Murar, golv och facklor.
5. **Vandraren och varelserna:** Ormtornets modeller, strid med anfall, fällorna, facklan som brinner ner, att dö och att gå upp.
6. **Spåren:** fotspår, ljud genom väggar, ristade tecken, lämnade saker, den dödas packning, och mötet.
7. **Spelkorten:** till TypeScript, med de nya motiven.
8. **AI-kamraten** med personligheter, och två AI:er som provspelare.
9. **Slutet:** krönikan med båda vägarna, och GitHub Pages.

Senare: fler nivåer med egen karaktär, fler klasser ur Ormtornet, föremål med två sidor, och en hemlighet längst ner.

## Frågor och förslag

1. **Vad ska spelet heta?** *Förslag:* Djupet tills ni bestämt.
   *Bestämt 2026-11-29:* Ormdjupet.
2. **Realtid eller samtidiga drag?** *Förslag:* realtid på rutnät, eftersom drag skulle låta den ena vänta på den andra.
3. **Samarbete eller tävling?** *Förslag:* samarbete med egna belöningar, så att mötet blir en lättnad.
4. **Vad tvingar en upp?** *Förslag:* facklan som brinner ner, i stället för Ormtornets sol.
5. **Hur ofta möts man?** *Förslag:* ett val på värdsidan, Sällan, Ibland eller Ofta, och vägarna drar ihop sig på djupet.
6. **Fri text i tecknen?** *Förslag:* nej, en fast lista i `data/`, så att de går att översätta.
7. **Fler än två spelare?** *Förslag:* nej i första versionen. Grunden klarar 2–8, så det går att lägga till senare.
8. **Ska takten in i grunden eller ligga i spelet?** *Förslag:* i grunden, bredvid rundorna, så att Balen och Djupet kan dela grunden när den bryts ut.
9. **Nytt repo, och var?** *Förslag:* `~/code/djupet` på datorn och ett nytt repo på GitHub, med Ormtornet och Balen klonade bredvid.
