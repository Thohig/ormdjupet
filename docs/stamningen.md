# Plan: stämningen

Användaren bad om förslag på ett intro och en mer stämningsfull värdsida
2026-11-30, och om en plan samma dag, och sa ja till alla förslagen. Det
byggs i tre steg med en paus efter varje: värdsidan, nedstigningen och
introt. Allt är byggt (Byggt, sist).

## Hemligheten

Djupet har en hemlighet längst ner ([ideer.md](ideer.md)). Den är **inte
ormen**: ormarna är bara några av dem som bor här. Hemligheten bestäms
senare, men det är något stort som lever längst ner, kanske ett monster
(användaren 2026-11-30).

Därför **antyder** stämningen bara: att något lever, andas och väntar
längre ner. Den säger aldrig vad, visar det aldrig och nämner aldrig
ormar. Antydningarna står i datan som stämning, inte som en gåta med ett
svar, eftersom repot är publikt. Vad hemligheten är skrivs inte in
förrän den byggs.

## 1. Värdsidan

**Tonen.** Spelledaren är den som håller i kvällen, inte en
administratör. Texterna i `data/vardsidan.json` och `data/en/` skrivs
om, till exempel:

| Nyckel | I dag | Förslag |
| --- | --- | --- |
| `rubrik` | DJUPET · VÄRD | Ormdjupet |
| (ny) `underrubrik` | | Du håller i facklan i kväll. |
| `bara_din_dator` | Den här sidan syns bara på din dator. Den andra spelaren ser den inte. | Det här ser bara du. Den andra ser det aldrig. |
| `vid_dorren` | Vid ingången | Vid trappan |
| `infor` | Inför nästa vandring | Innan ni går ner |

Spelarna ser fortfarande ordet ”spelledare”, aldrig ”värdsidan”.

**Utseendet.** Samma mörka färger och typsnitt som spelarsidan, med en
vinjett mot kanterna och en **fackla** som fladdrar i ett hörn (ritad på
en canvas, flamman i `flamma` ur `data/kartan.json`). Den lyser lite på
sidan närmast. Inget tungt: ingen three.js på värdsidan.

**Vid trappan.** De två platserna blir små kort i stället för rader:
klassens motiv ur `klient/src/kortbilder.ts`, namnet, och för AI:n
personligheten. En fackla bredvid visar läget: **tänd** när vandraren är
redo, **osande** när hen väntar och **släckt** när hen är frånvarande.

**Under vandringen** blir värdsidan en **loggbok** utan något som avslöjar
var någon är, eftersom spelledaren oftast spelar själv: hur länge de har
varit nere (klockan finns redan), vem som är ansluten, om de har mötts
och när, och vem som har gått upp. Var femte minut kommer en **rad från
djupet** (fråga 4), ur samma lista som nedstigningen.

**Ljudet** (fråga 3): svagt droppande och ett lågt, sällsynt mullrande,
gjort i Web Audio med `klient/src/grund/ljud.ts`, som följer
ljudinställningen och börjar först efter ett klick på sidan.

## 2. Nedstigningen

När vandringen börjar börjar kameran högt över den egna trappan, i
mörker, och sjunker ner till ingångsrummet på ungefär tre sekunder.
Facklan tänds sist, och samtidigt står en **rad** mitt på skärmen en
stund och bleknar bort:

> *Långt nere rör sig något, och stenen svarar.*

Raden lottas ur en lista i datan för varje vandring (fråga 2). Ett
mullrande hörs under nedstigningen. Ett tryck eller en tangent hoppar
över den. Vandringen går som vanligt under tiden; den egna vandraren
står vid trappan tills man gör något.

Nedstigningen visas inte efter en omladdning mitt i en vandring, och
åskådaren i provläget ser den också.

`klient/src/grund/kamera.ts` får en mjuk rörelse uppifrån (grunden vet
inget om spelet), och `klient/src/karta3d.ts` och
`klient/src/spelarsida.ts` sätter ihop den med facklan och raden.

## 3. Introt

Första gången spelarsidan öppnas i en webbläsare blir skärmen svart
innan lobbyn. Tre eller fyra rader skrivs fram en i taget, med ljudet av
droppar, och sedan tonar lobbyn fram. Ett tryck hoppar över. Webbläsaren
minns att introt har visats (`localStorage`), och i lobbyn finns en liten
länk **Berätta igen** (fråga 1). Introt lottas ur några stycken i
datan, så att det inte alltid är samma.

> *Gruvfolket slutade gräva här för länge sedan.*
> *De sa att gångarna inte låg kvar där de lämnat dem.*
> *Och att det som höll dem vakna inte var mörkret, utan det som
> väntade i det.*
> *I natt går två ner. Ta med facklor.*

## Datan

En ny fil, `data/stamningen.json`, med `data/en/stamningen.json`:

- `intro`: några stycken på tre–fyra rader var, och hur fort raderna
  skrivs fram.
- `djupet`: raderna från djupet, för nedstigningen och loggboken, sex
  till åtta stycken från början, som till exempel:
  - *Luften är varm, som om något andas här under.*
  - *Ett ljud, för djupt för att höras. Sedan tystnad.*
  - *Facklan fladdrar mot ett drag som inte borde finnas.*
- `nedstigning_ms` och `loggbok_minuter`.

Inga rader nämner ormar eller säger vad som finns längst ner. Raderna går
att skriva om i datan utan att röra koden.

## Prova

- Go: kontrollen av `stamningen.json` och att allt är översatt.
- Webbläsarprovet: introt kommer första gången och går att hoppa över,
  inte andra gången; nedstigningen kommer när vandringen börjar och inte
  efter en omladdning; värdsidan visar korten, facklorna och loggboken på
  båda språken. Bilder på värdsidan, introt och nedstigningen.
- Robotarna och mötesprovet, eftersom spelarsidan ändras.

En commit för varje del (värdsidan, nedstigningen, introt), och
CLAUDE.md får orden under Ord.

## Senare

**Lobbyn som trappans topp** i 3D, med de två vandrarna och deras facklor
i stället för formuläret, står i [ideer.md](ideer.md).

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Introt:** bara första gången i webbläsaren, med Berätta igen i
   lobbyn, eller varje kväll? *Förslag:* första gången, och Berätta igen.
2. **Nedstigningen:** varje vandring eller bara den första på kvällen?
   *Förslag:* varje vandring, med en ny rad varje gång.
3. **Ljudet på värdsidan:** på eller av från början? *Förslag:* på och
   svagt, efter ljudinställningen.
4. **Rader från djupet i loggboken:** ja, och hur ofta? *Förslag:* ja,
   var femte minut.
5. **Raderna:** ska jag skriva dem, så att du sedan ändrar i datan, eller
   vill du skriva dem själv? *Förslag:* jag skriver ett första utkast.
6. **Ordningen:** *Förslag:* värdsidan först, sedan nedstigningen och
   sist introt, med en commit och en paus efter varje.

## Byggt

**Värdsidan** är byggd 2026-11-30 (`klient/src/stamning.ts`,
`klient/src/vardsida.ts`, `stamningen.go`), med svaren på frågorna och de
här ändringarna:

- **Texterna:** rubriken är ”Ormdjupet” med raden ”Du håller i facklan i
  kväll.” under, ”Vid trappan”, ”Innan ni går ner” och ”Det här ser bara
  du. Den andra ser det aldrig.”, på båda språken.
- **Facklan** i hörnet fladdrar på en canvas och lyser på sidan med en
  vinjett mot kanterna. Den står still för den som har bett om mindre
  rörelse.
- **Korten vid trappan** har klassens motiv (facklan, svag, innan klassen
  är vald, och överkorsat för den som dog) och en liten fackla som är
  tänd, osar eller har slocknat.
- **Loggboken** byggs på sidan av det värdsidan redan får, och sparas i
  fliken: att de gick ner, mötet, vem som gick upp eller aldrig kom upp,
  vem som försvann och kom tillbaka, slutet, och raderna från djupet.
  Servern säger när de möttes och vilken rad från djupet som gäller
  (`Vardvy`), lottad från fröet så att två rader i följd aldrig är samma.
- **Ljudet:** droppar med några sekunders mellanrum och ett lågt
  mullrande ungefär var annan minut, efter ljudinställningen och först
  efter ett klick. Det tystnar när fliken inte syns.
- **`data/stamningen.json`** har redan introts stycken och tiderna för
  nedstigningen, som kommer i nästa steg.

**Nedstigningen** är byggd 2026-11-30 (`klient/src/spelarsida.ts`,
`klient/src/karta3d.ts`, `klient/src/ljuden.ts`), med de här ändringarna:

- **Raden** kommer från servern (`Nedstigning` i spelarvyn) de första
  sekunderna av vandringen, lottad från fröet. Det är rad 0 ur samma
  lista som loggboken, så den första raden i loggboken är alltid en annan.
- **Kameran** sjunker med den zoom som redan fanns
  (`Kamera.zoomaTill`); grunden behövde ingen ny rörelse.
- **Mörkret** ligger över kartan men under loggen och knappen till
  spelledaren, så att raden ”Ni går ner …” syns hela tiden.
- **Den som har bett om mindre rörelse** får mörkret och raden men ingen
  rörelse med kameran.

**Introt** är byggt 2026-11-30 (`klient/src/spelarsida.ts`,
`klient/index.html`), med de här ändringarna:

- **Styckena** kommer från servern i lobbyn (`Intro` i spelarvyn), på
  kvällens språk, och sidan lottar ett av dem. Raderna tonar fram en i
  taget med `intro_ms_per_rad` emellan, och efter den sista tonar allt
  bort till lobbyn.
- **Första gången** minns webbläsaren (`localStorage`), och en åskådare
  i provläget ser det aldrig. **Berätta igen** står bredvid Redo i
  lobbyn.
- **Ljudet** är droppar i mörkret, när ljudet redan har startat (efter
  ett tryck på sidan tidigare); första gången är det oftast tyst,
  eftersom webbläsaren inte tillåter ljud innan man har tryckt.
- **Webbläsarprovet** ser introt på telefonen och hos spelledaren, tar en
  bild av det och går vidare med ett tryck, och ser att det inte kommer
  igen i lobbyn eller efter en omladdning.
