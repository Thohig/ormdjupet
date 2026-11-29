# Minikartan och pergamentet

Status: godkänd 2026-11-29. Allt är byggt.

Det här är ett litet steg, **5c**, före spåren i steg 6
([sparen.md](sparen.md)). Användaren bad om en kartfunktion, som ett
pergament eller en minikarta eller båda (2026-11-29), och valde båda. Det
gör djupet lättare att hitta i, och det gör spåren i steg 6 lättare att
förstå. Att rita av varandras kartor när man möts byggs i steg 6,
tillsammans med resten av mötet.

Båda kartorna ritas bara från **minnet**: det den egna vandraren har sett.
Det okända syns inte.

## Det som syns när steget är klart

- **Minikartan:** ett runt fält i ett hörn, ungefär 140 bildpunkter på
  datorn och 100 på telefonen, som inte täcker loggen eller knapparna. Den
  visar ungefär 40 rutor runt vandraren med norr uppåt:
  - golvet man har sett ljust och murarna mörka; det okända syns inte,
  - den egna vandraren som en prick med en pil åt det håll hen går,
  - den andra bara när hen syns, och skenet från hens fackla som ett
    svagt sken vid kanten,
  - små märken för kända fällor, kistor och den egna ingången.
- **Pilen hem:** ligger ingången utanför minikartan visar en pil i kanten
  åt vilket håll den är, alltid.
- **M** döljer och visar minikartan, och valet sparas i webbläsaren. Ett
  tryck på den, eller **K**, öppnar pergamentet.
- **Pergamentet:** gulnat papper över hela skärmen, ritat i kod med
  fläckar och mörka kanter, och allt man har utforskat under vandringen
  ritat med bläck. Murarna är lite darriga streck och det okända tomt
  papper. Det visar:
  - ingången och var man står,
  - rämnan och de korsningar man har sett, med hur de var: öppna, rasade
    eller låsta,
  - öppnade och oöppnade kistor, kända fällor,
  - var man såg den andra senast, med hur länge sedan (”för 2 minuter
    sedan”).
  Man drar för att flytta det och nyper, rullar eller trycker + och − för
  att zooma. Esc, K eller ett tryck på krysset stänger det.
- **Spelet går vidare** medan pergamentet är öppet. Det blir halvt
  genomskinligt när en varelse syns eller man blir träffad, och stängs om
  man går med piltangenterna.
- **Nålar:** ett långt tryck (eller högerklick) på pergamentet sätter en
  nål ur en kort fast lista: Fråga, Fara, Skatt och Mål. Ett tryck på en
  nål tar bort den. Nålarna är bara ens egna och syns också på
  minikartan.

## Det som skickas och sparas

- **Minnet finns redan** på sidan för chunkarna nära vandraren. Sidan
  behåller varje chunk den har fått under vandringen, inte bara de nära,
  så att pergamentet har allt man har gått igenom.
- **Efter en omladdning** har sidan bara chunkarna nära. Kvällen skickar
  då de andra chunkarna man har utforskat, några per takt, utan
  föremålen, så att pergamentet blir helt igen utan att det blir en stor
  sändning på en gång.
- **Var man såg den andra senast** sparas i vandringen per vandrare och
  skickas med tillståndet.
- **Nålarna** är önskemål (`nal:x,y,typ` och `nal:x,y,-`), sparas i
  vandringen och i bilden, och skickas bara till den som satte dem. Högst
  `nalar_max` per vandrare.

## Hur det ritas

- **Minikartan** är en egen canvas i 2D ovanpå kartan, ritad om när
  minnet ändras eller vandraren går, högst tio gånger i sekunden. Den
  läser samma minne och chunkar som kartan.
- **Pergamentet** är en canvas i 2D över hela fönstret. Papperet (färgen,
  fläckarna och kanterna) ritas en gång i kod från fröet, och bläcket per
  chunk till en egen bild som återanvänds tills chunken ändras. Darret i
  murarna kommer från fröet och läget, så att samma mur ser likadan ut
  varje gång.
- **Den platta kartan** (`platt.ts`) och pergamentet delar det som går,
  så att det finns ett sätt att läsa chunkarna och minnet, inte två.
- **Nivån Allt** i kameran (`zoom_allt` i `data/kartan.json`) tas bort,
  eftersom pergamentet visar allt man har utforskat bättre.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/kartan.json` | Minikartans storlek, radie och färger, pergamentets färger och hur mycket murarna darrar, nålarna och `nalar_max` |
| `data/spelarsidan.json` | Tangenterna M och K, nålarnas namn, ”såg senast” och krysset |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar nålarna (sätta, ta bort, taket, bilden, att de
  bara skickas till den som satte dem), att var man såg den andra senast
  sparas, och att kvällen skickar de utforskade chunkarna efter en
  omladdning, bara de man har sett.
- **Robotarna** sätter och tar bort nålar och kontrollerar att de inte
  syns för den andra.
- **Webbläsarprovet** ser minikartan, öppnar och stänger pergamentet med
  K och ett tryck, laddar om och ser att pergamentet fortfarande har det
  man gick igenom, och tar bilder av båda på datorn och telefonen.

## Stegen

Varje delsteg blir en commit, och jag stannar när allt är byggt.

1. **Minikartan:** canvasen, minnet, märkena, pilen hem och M.
2. **Pergamentet:** papperet, bläcket per chunk, att dra och zooma, K,
   och att sidan behåller chunkarna.
3. **Det som kommer efter en omladdning, var man såg den andra och
   nålarna.**
4. **Robotarna, webbläsarprovet och dokumentationen,** och nivån Allt tas
   bort.

## Så blev det

- **Minikartan** ligger nere till höger, på telefonen ovanför raden med
  knapparna. Den ritas högst tio gånger i sekunden.
- **Kistorna:** kvällen skickar nu alla kistor med chunken, också de
  öppnade, så att kartorna kan visa de öppnade för sig.
- **Efter en omladdning** kommer de utforskade chunkarna, tre i taget,
  närmast först, som vanliga chunkar.
- **Ett kort tryck på en nål** tar bort den, ett långt tryck på en annan
  ruta sätter en ny, och en ny nål på samma ruta ersätter den gamla.
- **Stängknappen** sitter under Värdsidan, så att de inte täcker varandra.
- **Loggen** syns ovanpå pergamentet, som ovanpå kartan.

## Frågor och förslag

1. **Pilen hem.** *Bestämt:* syns alltid.
2. **Rita av varandras kartor vid mötet.** *Bestämt:* ja, i steg 6 med
   resten av mötet.
3. **Eget steg eller en del av steg 6?** *Bestämt:* ett eget litet steg
   före steg 6.
