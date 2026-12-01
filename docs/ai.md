# AI-kamraten med personligheter

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt är byggt.

Det här är steg **8** i [forslag.md](forslag.md). AI-kamraten ska kännas
som en person där nere, inte som en perfekt spelare. Mycket finns redan:
den ser bara det dess fackla lyser upp (steg 5a), utforskar mot den andras
håll, vänder hem i tid, strider och flyr, öppnar kistor, lämnar och följer
spår (steg 6), tar över en frånvarande plats (steg 1), och två AI-vandrare
är provläget och simuleringen. Det som saknas är **personligheten**, och
att AI:n läser det den andra lämnar efter sig.

## Det som syns när steget är klart

- **Tre personligheter** ur `data/ai.json`: **den försiktiga**, **den
  giriga** och **den nyfikna**. Var och en har sina siffror för hur långt
  den går, när den vänder, hur gärna den strider och flyr, hur mycket den
  bryr sig om guld och hur gärna den letar efter den andra.
- **I lobbyn** står personligheten bredvid AI-kamratens namn och klass
  (”AI · den försiktiga · Legoknekten”). Spelledaren väljer den på
  värdsidan, eller låter slumpen välja (förval).
- **Klassen** väljer AI:n efter personligheten: den försiktiga helst
  Legoknekten, den giriga Tjuven och den nyfikna Magikern, men aldrig
  samma som människan om det går att undvika.
- **Den läser tecknen:** Fara får den att gå runt eller vända, Vänta får
  den att stanna en stund där den står (den nyfikna längst), en pil
  följer den, och Hem får den att tänka på att vända.
- **Den känns som en person:** den står ibland still och ”lyssnar” när den
  hör något, tittar runt i ett nytt rum innan den går vidare, och går
  inte alltid den kortaste vägen. Hur mycket står i datan.
- **Magikern håller avståndet:** en AI-Magiker backar från en varelse som
  kommer nära och slår på avstånd, i stället för att stå kvar. I dag dör
  Magikern oftast i simuleringen av just det.
- **När ni möts** följer AI:n med en stund (den nyfikna längre, den giriga
  kortare) och ger en fackla om den har fler, och skiljs sedan igen.

## Personligheterna

Förslaget till siffrorna, som simuleringen sedan får justera:

| | Försiktig | Girig | Nyfiken |
| --- | --- | --- | --- |
| Längst bort, i rutor | 140 | 220 | 260 |
| Marginal på facklorna hem | 2,0 | 1,4 | 1,6 |
| Flyr vid liv kvar | hälften | en fjärdedel | hälften |
| Går efter kistor och guld | sällan ur vägen | gärna, långt | på vägen |
| Letar efter den andra | lite | lite | mycket |
| Följer spår och ljud | sällan | sällan | ofta |
| Väntar vid Vänta, sekunder | 20 | 10 | 40 |
| Följer med vid mötet, sekunder | 60 | 30 | 120 |

AI-siffrorna som i dag ligger i `data/sikten.json` (`ai_marginal`,
`ai_langst_bort`, `ai_ta_fackla`) och `data/takt.json`
(`ai_vantar_sekunder`) flyttas till `data/ai.json`, så att allt om AI:n
står på ett ställe.

## Det som skickas och sparas

- Personligheten står på vandraren och sparas i bilden. Den syns i
  lobbyns och värdsidans tillstånd för AI-platserna.
- En frånvarande människa som AI:n tar över får ingen personlighet;
  vandraren står kvar som i dag.
- Valet på värdsidan sparas i spelledarens inställningar som de andra
  valen.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/ai.json` | Personligheterna med sina siffror och sin klass, och det som gäller alla AI-vandrare (väntan, facklan) |
| `data/vardsidan.json` | Valet av personlighet |
| `data/spelarsidan.json`, `data/vardsidan.json` | Personligheternas namn |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar att personligheten väljs och sparas, att
  siffrorna styr när AI:n vänder, att den läser Fara och Vänta, att
  Magikern backar, att den följer med vid mötet och skiljs igen, och att
  samma frö ger samma vandring.
- **Simuleringen** (`-simulera 100 -ai 2`) skriver dödsfall, guld,
  djup, tid och möten per personlighet och klass, och kan köra en
  personlighet mot en annan (`-personlighet girig,nyfiken`).
- **Robotarna** och **webbläsarprovet** ser personligheten i lobbyn och
  på värdsidan, och att valet sparas.

## Stegen

Varje delsteg blir en commit, och jag stannar när allt är byggt.

1. **Personligheterna:** `data/ai.json`, siffrorna som flyttas dit,
   valet på värdsidan, klassen och namnet i lobbyn.
2. **Siffrorna i AI:n:** att vända, fly, gå efter guld, leta efter den
   andra och följa spår efter personligheten, och simuleringen per
   personlighet.
3. **Tecknen och mötet:** Fara, Vänta, pilen och Hem, och att följa med en
   stund och skiljas.
4. **Som en person:** att stanna och lyssna, titta runt och inte alltid gå
   kortaste vägen, och Magikern som håller avståndet.
5. **Robotarna, webbläsarprovet och dokumentationen.**

## Så blev det

- **Siffrorna** justerades efter simuleringen: den försiktiga går 160
  rutor, den giriga flyr vid drygt hälften av liven och den nyfikna vid
  sex tiondelar, och letar lite mindre (`leta` 0,8).
- **Simuleringen** (`-simulera 40 -ai 2 -fro 1`) efter steget: ungefär var
  fjärde dör (20–25 av 80). Den försiktiga dör nästan aldrig men tar upp
  minst guld (median 15–24), den giriga dör oftast (13–15 av 28) och tar
  upp mest, och den nyfikna ligger mellan. Det följer mest klassen:
  Tjuven dör oftast (16–17 av 32), Magikern nu sällan (3–7 av 24) sedan
  den backar, och Legoknekten nästan aldrig. Mötena mellan två
  AI-vandrare är fortfarande sällsynta (0–2 %), så att följa med vid
  mötet syns nästan bara med en människa.
- **Vandringarna** blev längre, median runt fyra minuter, eftersom AI:n
  stannar, lyssnar och ser sig om.
- **Hem** får AI:n att vända om den har gått mer än halva sin väg.
- **AI:n som tar över** en frånvarande människa står kvar, som förut.
- **Senare (2026-12-01).** Två AI-vandrare nära varandra jagade varandras
  färska fotspår i ring, så AI:n följer nu inte spåren eller
  kristallernas klang de första tjugo sekunderna efter att den såg den
  andra (`aiSparEfterMote` i `sparen.go`). Vid mötet följde båda med
  varandra och bytte ruta om och om igen; nu går den med lägst plats
  först, den som följer står kvar när den är inom två rutor och går
  annars till rutan bredvid den andra. Med 30 nätter per mötesläge
  möttes de i 54 av 90 nätter, mot 46 före.

## Frågor och förslag

1. **De tre personligheterna?** *Förslag:* försiktig, girig och nyfiken,
   som förslaget säger. Fler kan läggas till i `data/ai.json` utan kod.
2. **Vem väljer personligheten?** *Förslag:* spelledaren på värdsidan,
   med slumpen som förval. I provläget får var AI-vandrare sin egen.
3. **Syns personligheten för den som spelar?** *Förslag:* ja, i lobbyn
   bredvid namnet. Det gör det lättare att förstå vad AI:n gör.
4. **Ska AI:n välja klass efter personligheten?** *Förslag:* ja, men inte
   samma som människan när det går att undvika, så att ni är olika.
5. **Ska AI:n läsa tecknen?** *Förslag:* ja, de fyra som betyder något
   för den: Fara, Vänta, pilen och Hem. Skatt, Facklor och Hälsning går
   den förbi.
6. **Hur länge följer AI:n med vid mötet?** *Förslag:* en stund efter
   personligheten, och sedan går den sin väg, som förslaget säger: ”Ni kan
   skiljas igen.”
7. **Ska AI:n som tar över en frånvarande människa få en personlighet?**
   *Förslag:* nej. Vandraren står kvar som i dag, så att människan inte
   kommer tillbaka till något hen inte valde.
