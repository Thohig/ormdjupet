# Det fjärde provspelet

Användaren bad 2026-12-03 om ett provspel och ett prov av gränssnittet,
efter att spelet blev för en med nivåer ([ensam.md](ensam.md)).
Användaren godkände rättelserna av fynd 2–6 samma dag, och de är byggda
(Hur det blev, nederst). Fynd 1, 7 och 8 väntar.

## Hur det provades

- **Fyra provspel** med en enkel provspelare i Chromium (ett skript i
  sessionen, inte i repot): den utforskar kanten av det den har sett,
  tar facklor och kistor, slåss med G, dricker en läkedryck med ett liv
  kvar, tar på det den hittar, går mot en trappa ner efter en stund på
  nivån, och går hem när natten är sen. En natt på 6–12 minuter, med
  Legoknekten (frö 11), Magikern (37) och Tjuven (23).
- **Gränssnittet** på 1024 × 700, 1280 × 720, 1366 × 768, 1920 × 1080 och
  2560 × 1440: lobbyn och nere, vad som går utanför fönstret, knappar vars
  text inte får plats och ikoner som täcks. Och på 1440 × 900 det man gör:
  K, M, J, I, P, Z, + och −, hjälpen, pergamentet med hjulet, att dra och
  sätta en nål, Esc, att dra journalen, minimera kartan, dra delaren,
  Ställ tillbaka, N utan trappa och Esc som stannar.

Inga skriptfel och inga fel i konsolen i något av proven. En bildruta tog
ungefär 35 ms i Chromium utan grafikkort.

## Hur det gick

| Klass | Frö | Natt | Slut | Guld | Nivå |
| --- | --- | --- | --- | --- | --- |
| Legoknekten | 11 | 6 min | gick upp | 30 | 1 |
| Magikern | 37 | 6 min | dog för benväktaren efter 4 min | 0 | 1 |
| Tjuven | 23 | 12 min | gick upp | 285, nästan för tungt (9,85 av 10) | 1 |

Ingen av dem hittade en trappa ner (fynd 1).

## Fynd

1. **Trapporna ner är svåra att hitta.** Den närmaste låg två till fyra
   chunks bort, men 100–274 rutor genom gångarna, och provspelarna gick åt
   andra håll i 5–8 minuter utan att se någon. Tjuven utforskade ett stort
   område. Med ett frö där trappan låg nära gick det att gå dit på en halv
   minut, så de går att nå. Men spelet ger ingen ledtråd om var de är, och
   en människa kan leta lika länge. *Förslag:* ett kallt luftdrag eller ett
   ljud från en trappa ner inom ett par chunks, med en rad i journalen
   ("Ett kallt drag kommer underifrån, åt norr"), och kanske en trappa ner
   som alltid finns inom två chunks från ingången.
2. **Texter som fortfarande talar om två:**
   - dånet: "Djupet dånar. Någonstans mellan er faller ljus ner genom
     stenen." och kortet "Mellan er faller ljus ner genom stenen.",
   - "Du har gått upp. Den andra är kvar där nere." (när man är uppe),
   - "Båda är uppe. Vandringen är slut." (journalen i slutet),
   - och tre som inget visar längre: `varde_klinga`, `varde_klinga_en`
     och `rad_vander_ser_andra`.
3. **Krönikan säger "Kom ner till nivå 1."** också när man aldrig gick
   ner. Bättre att bara säga det från nivå 2.
4. **Gå ner i lobbyn syns inte på en laptop.** På 1280 × 720 och mindre
   står den under de tre klasskorten, och man måste rulla för att hitta
   den; rubriken I lobbyn rullar samtidigt ut överst. *Förslag:* Gå ner
   direkt under texten, före klasskorten, eller mindre klasskort.
5. **På 1024 × 700** trycks dockan ihop under Handlingar så att bara
   huvudet syns, och raden från nedstigningen sträcker sig över kolumnen.
   *Förslag:* nedstigningens rad mitt i spelfönstret, inte i hela fönstret.
6. **Hjälptexten säger "tryck"** ("eller tryck på en ruta", "eller tryck på
   den") fast spelet är för datorn. "Klicka" passar bättre.
7. **Magikern dog på den översta nivån** efter fyra minuter, för
   benväktaren, som `-strid` säger att Magikern bara vinner mot var tredje
   gång. Det är hennes svaghet, men en benväktare redan på nivå 1 kan vara
   för tidigt. Att mäta med fler provspel innan något ändras.
8. **Tjuvens säck blev nästan full** av guldet: 285 guld väger 2,85, och
   resten var föremål. Inget fel, men gränsen kommer fort för den som tar
   allt. Att hålla ögonen på.

Det som fungerade utan anmärkning: lobbyn, att gå ner, sikten, facklorna,
kistorna och kistans fönster, striden, att ta på föremål, dånet och
ljusschaktet, att gå upp, krönikan, tangenterna, zoomen, pergamentet med
nålar, fönstren, delaren och Ställ tillbaka.

## Förslag till rättelser

Det som är litet och tydligt, att bygga i ett steg: fynd 2, 3, 4, 5 och 6.
Fynd 1 är en ny regel och behöver ett beslut: ett luftdrag som visar åt
vilket håll en trappa ner finns, en trappa som alltid finns nära ingången,
eller båda. Fynd 7 och 8 väntar på fler provspel.

## Hur det blev

Fynd 2–6 är rättade 2026-12-03:

- **Texterna om två:** dånet säger "Någonstans faller ljus ner genom
  stenen", den som är uppe får "Du har gått upp." och journalen i slutet
  "Vandringen är slut." `varde_klinga`, `varde_klinga_en` och
  `rad_vander_ser_andra` är borta.
- **Krönikan** säger "Kom ner till nivå …" bara från nivå 2.
- **Gå ner** står i raden före klasskorten, med Berätta igen, och syns
  på 1280 × 720 utan att rulla.
- **Nedstigningens rad** står mitt i spelfönstret; mörkret täcker
  fortfarande allt. På en skärm lägre än 760 punkter börjar **dockan
  minimerad** i kolumnen, så att den inte trycks ihop under Handlingar.
  P eller + visar den, och Ställ tillbaka gör samma sak.
- **Klicka** i stället för tryck i hjälpen, i lobbyn ("Klicka på Gå ner
  när du är redo"), i introt och på minikartan. Hjälpen för en
  pekskärm (`styrning_tryck`) säger fortfarande tryck.

Provat med provet av gränssnittet på 1024 × 700, 1280 × 720 och
1920 × 1080.
