# Sällskapet: ensam, med AI-kamraten eller två AI-vandrare

> **Ensam är borttaget** (steg 0 i [motet.md](motet.md), 2026-12-02):
> Ensam tog bort den andra, och med det spelets kärna. Sällskapen är nu
> Två människor, Med AI-kamraten och Två AI-vandrare, och en sparad
> inställning med `ensam` blir `ai`. Att gå ner ensam går bara med
> `-min 1` på den lokala servern, som förut, och lobbyn och krönikan
> klarar det. Planen nedan står kvar som den byggdes.

Användaren bad 2026-12-01 om två saker från värdsidan:

1. att låta två AI-vandrare spela, utan att starta om med `-ai 2`,
2. att spela ensam, utan AI-kamraten.

I dag väljer spelledaren AI-kamraten **av** eller **på**. Med av behövs
två människor (`-min 2`), och att gå ner ensam går bara med `-min 1` på
den lokala servern. Provläget med två AI-vandrare finns bara med `-ai 2`
på den lokala servern, och kan inte slås av eller på under kvällen.

## Valet

Raden **AI-kamrat** under Innan ni går ner blir **Sällskap**, med fyra
val:

| Val | Platserna | Går ner när |
| --- | --- | --- |
| **Två människor** (i dag: av) | två människor | båda är redo |
| **Med AI-kamraten** (i dag: på) | en människa och AI:n | människan är redo |
| **Ensam** | en människa, ingen AI | människan är redo |
| **Två AI-vandrare** (provläget) | två AI-vandrare | spelledaren trycker Gå ner |

Valet gäller direkt i lobbyn och, mitt i en vandring, från nästa, som
AI-kamraten gör i dag. Det sparas med de andra inställningarna, både med
den lokala servern och i skalet.

`Installningar` får fältet `sallskap` (`tva`, `ai`, `ensam`, `tvaai`) i
stället för `ai`. En sparad fil med `ai: 1` blir `ai`, och `ai: 0` blir
`tva`, så att ingen tappar sitt val. `-ai 0/1/2` på den lokala servern
står kvar och sätter valet för den här gången, och `-min` likaså.

## Ensam

Ensam betyder att lobbyn bara behöver en redo människa (`min` blir 1 i
stället för 2) och att ingen AI fylls i. Ensam är **inte** ett lås:
kommer en andra människa i lobbyn får hen den lediga platsen, och då går
ni ner när båda är redo, som med Två människor.

Vandringen med en vandrare: djupet lägger två ingångar som förut, men
bara en används. Mötet, gåvorna, spåren av den andra och krönikans andra
spalt blir tomma. Det fungerar redan med `-min 1`, men jag provar det
särskilt: loggboken på värdsidan, krönikan med en spalt, och att
vandringen slutar när den enda är uppe eller död. Det som ser trasigt ut
lagas, men inget nytt byggs för den som går ensam.

## Två AI-vandrare

Provläget blir ett val i stället för en flagga:

- `grund.Regler.BaraAI` blir något kvällen kan ändra i lobbyn
  (`Kvall.SattBaraAI`), eftersom grunden i dag bara läser den när
  kvällen startar. Det är fortfarande grundens ord, utan något om spelet.
- `lobby.provlage` följer valet, och `Titta` på värdsidan finns som i
  dag. Den följer vandraren i ramen i skalet, och i en ny flik med den
  lokala servern.
- Lobbyn är redo när båda AI-vandrarna är där, och spelledaren går ner
  med knappen **Gå ner** på värdsidan, som i provläget i dag.
- Pausen gäller inte: takten går fast ingen människa är ansluten, som
  med `-ai 2`.

**Människor i lobbyn** när spelledaren väljer två AI-vandrare förlorar
sin plats och blir åskådare: spelarsidan säger att spelledaren låter två
AI-vandrare gå ner, och följer den första av dem när vandringen börjar,
med knappen för att följa den andra. Den som öppnar spelarsidan medan de
går gör likadant. Väljer spelledaren något annat igen får de en ny plats
(grunden kommer ihåg vilka sidor som bara tittar, med `?titta`, och ger
dem ingen).

## Texterna

Nya texter i `data/vardsidan.json` och `data/en/vardsidan.json`: valet
Sällskap och dess fyra val, och förklaringen under Vad inställningarna
gör. I `data/spelarsidan.json` och `data/en/spelarsidan.json`: raden för
den som har blivit åskådare. README och `docs/andringar.md` säger att
`-ai 2` och `-min 1` inte längre behövs för att prova.

## Prova

- Go-tester: att `ai: 0/1` i en sparad fil blir rätt val; att Ensam går
  ner med en redo människa; att Två AI-vandrare går ner utan människor
  och står kvar när en människa ansluter; att byte tillbaka ger
  människorna platserna igen; att valet följer med i bilden.
- `verktyg/kontroll.sh`, robotarna (`verktyg/provspelare.mjs`) och
  webbläsarprovet (`verktyg/webbprov.mjs`, på båda språken).
- För hand med den lokala servern och i skalet (`vite preview`): alla
  fyra val, Titta i ramen, och en vandring ensam till krönikan.

## Besluten

Användaren godkände planen 2026-12-01 med förslagen: människorna i
lobbyn blir åskådare, en andra människa får gå med när spelledaren har
valt Ensam, och namnen är som ovan. Användaren lade till att man ska
kunna titta på AI-vandrarna, vilket Titta och spelarsidan gör.

## Det som också ändrades

- Lobbyn säger ”du” i stället för ”ni två” när man går ensam, och loggen
  ”Du går ner ensam genom din ingång.”
- Krönikan för den som gick ensam har bara sin spalt.
- Valet i bilden: `BaraAI` och det som gäller från nästa omgång sparas i
  ögonblicksbilden, så att en omladdning mitt i en vandring inte byter.

## Det provet hittade

Användaren bad 2026-12-01 om ett prov med två AI-vandrare, och att laga
det som provet hittade hos åskådaren:

- Åskådaren fick knapparna och tangenterna för den följdas önskemål,
  som Tänd en ny och Sätt upp en fackla. Nu skickar en sida utan plats
  inga önskemål, och knapparna syns inte.
- Spelledarens egen flik tappade Värdsidan, Gå ner och Till lobbyn när
  den tittade. En åskådare från spelledarens dator är nu spelledare.
- Loggen sa ”du” utan att säga vem. Åskådaren ser nu ”Loggen för …”
  över den följdas logg.
- En omladdning började om med den första vandraren. Den som följs
  sparas nu i fliken.
- Lobbyn var en rad text. Åskådaren ser nu trappan med de två
  AI-vandrarna och deras klasser, utan klassval och Redo, och följer dem
  ner för trappan.

## Följ i Safari

Allt är byggt och provat i Safari (2026-12-01).

Användaren såg 2026-12-01 i Safari, på den utlagda sidan med Titta i en
ny flik, att ett tryck på Följ … inte bytte till den andra vandraren.
Det gick inte att få fram i Chromium, där bytet tar en tiondels sekund,
men knappen hade en svaghet som stämmer med det:

- Knappen växlade ett eget tal mellan 0 och 1 och glömde kartan direkt.
  Försvann ett byte på vägen, till exempel när skalets flik ligger i
  bakgrunden, blev sidan och kvällen oense om vem man följer, och varje
  tryck bad om den vandrare man redan följde.
- Nu ber knappen om den vandrare den visar namnet på, den andra än den
  kvällen säger att man följer (`spel.tittar`).
- Säger kvällen en annan vandrare än sidan vill följa frågar sidan igen,
  högst en gång i sekunden.
- Kartan och minnet glöms först när kvällen har bytt, i samma tillstånd
  som den nya vandrarens chunkar kommer, och korten som följer med
  bytet vänds inte upp.

Det räckte inte: Följ fungerade i Safari bara efter många tryck. Felet
var att klicket aldrig kom fram. Spelarsidan ritas om varje takt, tio
gånger i sekunden, och satte då om texten i knapparna. Byts textnoden i
en knapp mellan att musknappen trycks ner och släpps släpper Safari
klicket, så bara de tryck som hann mellan två takter gick fram.

- `skriv` i `klient/src/grund/vy.ts` sätter en text bara när den
  ändras, och spelarsidan använder den för knapparna och raderna den
  ritar om, som Följ, Ta facklan, Rista, Ryggsäcken och Redo.
- Klasskorten i lobbyn och listan på värdsidan med Titta och Ta över
  (som ritas om varje sekund) byggs bara om när det de visar ändras.

Användaren provade den utlagda sidan i Safari samma kväll: Följ byter
nu på första trycket. Felet hittades inte i Chromium, där klicket går
fram även om texten byts; det som ritas om ofta behöver provas i
Safari.
