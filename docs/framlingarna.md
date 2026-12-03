# Förslag: främlingarna i djupet

Användaren bad 2026-12-03 om förslag på npc:er i djupet, efter förslaget
om ett djup som lever ([levande.md](levande.md)).

Förslaget är samlat med det andra i [djupet-lever.md](djupet-lever.md),
med användarens svar. Det här står kvar som underlag.

## Hur det är i dag

- **Allt som rör sig vill döda vandraren.** Det finns varelser, och inget
  annat. Ingen säger något, och inget går att byta med.
- **AI:n är borta** ([ensam.md](ensam.md), Avgjort 2: ”AI:n tas bort
  helt”). AI-kamraten gick, följde spår och gav gåvor. Det här förslaget
  bygger inget sådant: främlingarna står där de står och gör ingenting
  på egen hand (fråga 1).
- **Kistans fönster** (`klient/src/ryggsacken.ts`) visar det som ligger i
  en kista eller en hög bredvid, och man tar det med `k:id`. Det är
  närmast ett samtal som finns.
- **Den som blir kvar** vid gryningen nämns bara i krönikan. Ingen vet vad
  som händer med henom.

## Främlingarna

**Främlingarna** är de i djupet som inte är varelser: de anfaller inte,
varelserna rör dem inte, och de står på sin plats hela natten. De läggs
ut av generatorn från fröet, som landmärkena, och samma frö ger samma
främlingar på samma ställen.

Stämningen gäller dem också. De säger lite, och inget om vad som lever
längst ner, men de har varit nere längre än vandraren och vet saker.

### Samtalet

- **F** bredvid en främling öppnar **samtalet**, ett fönster som kistans:
  främlingens namn, en rad som hen säger och **ett till tre val** som
  knappar, som ”Ge henom en fackla”, ”Köp en läkedryck (40 guld)” och
  ”Gå”. Handlingen under namnet säger ”Tala med den kvarblivna (F)”.
- Ett val är ett önskemål, `t:id,val`. Det som går att välja beror på vad
  vandraren har (en fackla, guld, ett föremål), och knappar som inte går
  att välja står kvar men är gråa, så att listan inte byggs om i onödan
  (Safari, CLAUDE.md).
- **Första mötet** vänder upp ett spelkort med främlingens motiv, och
  journalen skriver raden. Ett byte som spelar roll blir en höjdpunkt i
  krönikan (”Gav den kvarblivna sin sista fackla”).
- Vad man har bytt med vem kommer med i bilden.

### a. De kvarblivna

De som blev kvar när det grydde, för länge sedan. De sitter vid en släckt
eld i ett ingångsrum, från nivå 2 och nedåt, bleka och nästan stilla.

- **Ge en fackla:** hen tänder den, och berättar i en rad var den
  närmaste trappan ner eller vägen upp ligger. Den syns på pergamentet
  och i minikartan, som om man hade sett den.
- **Fråga om djupet:** en rad om djupet, olika för varje kvarbliven och
  djupare ju längre ner (`data/framlingarna.json`). Raderna antyder
  hemligheten, som raderna i nedstigningen.
- De är spelets svar på vad det betyder att bli kvar. Längre ner är de
  äldre och säger mindre.

### b. Den handelsresande

Användarens idé (2026-12-03): en märklig handelsresande som köper och
säljer föremål. Han står still, dyker upp på en slumpad plats och är
sällsynt, och han besväras aldrig av varelser eller fällor.

- **Han står still** med en kärra eller en packning högre än han själv,
  på en **slumpad plats**: vilken golvruta som helst utanför
  ingångsrummen, i vilket tema som helst. Var han står kommer från fröet.
- **Han är sällsynt:** chansen för honom i en chunk är liten
  (`chans` i `data/framlingarna.json`), så att många vandringar inte
  möter honom alls och den som gör det minns det.
- **Inget besvärar honom.** Varelserna går förbi honom som om han inte
  fanns, och en fälla han står på utlöses inte. Varför står ingenstans.
- **Det är samma handelsresande** varje gång. Han kom inte ner före
  vandraren, men står där ändå, och minns det man köpte och sålde sist.
  Ingen förklarar hur.
- **Han har ingen fackla** och syns först när man är nära, men hörs på
  håll: ett klirr av saker som slår mot varandra (del 1 i
  [levande.md](levande.md)).
- **Säljer** det han har i packningen, olika på varje nivå: läkedryck och
  facklor, men också ovanliga föremål ur de sista vikterna, ibland ett
  som har vänt eller är förbannat, och det säger han inte.
- **Köper** föremål ur säcken, för en del av vad de är värda, så att den
  som har en full säck kan göra sig av med något utan att bara släppa
  det. Det man säljer finns sedan i hans packning och kan dyka upp igen
  längre ner.
- **Det märkliga:** han köper också sådant som inte är föremål (fråga 7).
  Minuter av facklan, ett av hjärtana, minnet av en nivå (pergamentet
  blir tomt där) eller en bit av natten, så att gryningen kommer
  tidigare. Han betalar bra för det.
- Guldet man betalar räknas inte i talet längre. Det är valet: guld nu
  mot ett bättre liv på vägen ner (fråga 2).
- Priserna står i `data/framlingarna.json` och stiger längre ner. Hans
  namn och raderna står där också.

### c. Kartritaren

En eremit med bläck och pergament, i salarna eller kryptorna, en på var
tredje nivå ungefär.

- **Visar vägen** för guld eller ett föremål: ritar in ett landmärke eller
  ett kvarter på pergamentet, med murarna, som om man hade sett det.
- På nivå 7 och 8 kan hen visa **åt vilket håll hjärtat ligger**, men
  aldrig hur man kommer dit.
- Man kan ge henom **kompassen**, och då ritar hen mer.

### d. Fången

Någon som sitter bakom ett galler i kryptorna, en låst port
(`stangda` i `data/djupet.json`).

- Med **dyrkarna** öppnar man gallret. Fången ger det hen har gömt, ett
  föremål ur de ovanligare, och **går upp själv**: hen försvinner in i
  mörket mot närmaste väg upp och syns inte mer (fråga 3).
- Lämnar man henom sitter hen kvar. Kommer man tillbaka efter dånet är
  gallret tomt.

### e. Den som lyssnar

En enda på nivå 6–8, i svampdjupet eller det levande, som sitter med
örat mot väggen.

- Säger nästan ingenting. Hen **byter** gärna: ger ett förbannat eller
  vänt föremål (den viskande kronan, blyhandsken) mot hjärtstenen eller
  mot något som har varit nere länge.
- Hen vet vad som lever längst ner och säger det inte. Med förslaget om
  ett djup som lever (del 5, det som sover) kan hen säga när det vaknar.

## Datan

- `data/framlingarna.json` (ny): främlingarna med namn, kort, var de
  läggs ut (teman, nivåer, rum eller landmärke, chans), deras rader och
  valen, med vad varje val kostar och ger. Kontroll i Go, som de andra
  filerna.
- `data/spelarsidan.json`: samtalets fönster och handlingen.
- `data/spelkort.json`: korten för första mötet.
- `data/kronikan.json`: höjdpunkterna.
- Figurerna i `modeller.ts`, av det som finns: vandrarens figur i andra
  kläder och andra färger, sittande eller stående.

## Stegen

Varje steg är en egen commit, och användaren provar mellan dem.

1. **Samtalet och de kvarblivna** (a): fönstret, önskemålet, datan och
   generatorn, så att de andra bara blir fler rader i datan.
2. **Den handelsresande** (b): att köpa och sälja, och att han minns en
   från gång till gång. Det märkliga hen köper kommer sist i steget, om
   användaren vill.
3. **Kartritaren** (c).
4. **Fången** (d).
5. **Den som lyssnar** (e).

## Prova

- Tester i Go: att främlingarna läggs ut likadant med samma frö, att ett
  val kostar och ger det det ska, att ett val man inte har råd med inte
  går igenom, och att bytena kommer med i bilden.
- `-simulera` säger hur många främlingar det blir per nivå.
- `-provspel` före och efter steg 2: provspelaren köper läkedrycker när
  den möter den handelsresande och har guld, så att det syns hur mycket
  han gör spelet lättare, och `-simulera` hur sällsynt han är.
- Tester att den handelsresande står på samma ställen med samma frö, att
  varelserna går förbi honom och fällorna inte utlöses, och att det man
  har sålt finns i hans packning efter en omladdning.
- Webbläsarprovet öppnar ett samtal och gör ett val.

## Frågor

1. **Ingen AI.** Främlingarna står still och gör inget själva. Går det
   ihop med beslutet att ta bort AI:n?
2. **Den handelsresande och talet.** Ska man betala med guld som annars hade
   räknats, eller bara byta föremål mot föremål?
3. **Fången.** Ska hen gå upp själv, eller följa med vandraren upp mot en
   belöning? Att följa med är mer som AI-kamraten.
4. **Hur många.** Ungefär en eller två främlingar per nivå, eller fler?
5. **Varelserna.** Ska främlingarna vara orörda, eller kan en varelse
   döda dem, så att man ibland hittar en tom plats och en hög?
6. **Namnet.** Heter de främlingarna?
7. **Det märkliga.** Ska den handelsresande köpa sådant som inte är
   föremål (facklans minuter, ett hjärta, minnet av en nivå, en bit av
   natten), och i så fall vilka?
