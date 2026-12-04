# Ormdjupet

En dungeon crawler för en spelare i webbläsaren. Under jorden finns ett
djup som är nytt för varje frö, åtta nivåer som smalnar mot hjärtat
längst ner. Du går ner en natt, nivå för nivå, tar
det du hittar och försöker komma upp med det innan natten är slut. Spelet
går i realtid på ett rutnät, och världen genereras från fröet.

Spela på <https://thohig.github.io/ormdjupet/>, på en dator.

Spelet var först för två, som anade varandra i djupet. Det blev ett spel
för en 2026-12-02 ([docs/ensam.md](docs/ensam.md)). Förslaget står i
[docs/forslag.md](docs/forslag.md), och varje steg har en egen plan i
`docs/`. Idéerna för senare står i [docs/ideer.md](docs/ideer.md), det
som är kvar att rätta i [docs/todo.md](docs/todo.md), och vad som är nytt
i [docs/andringar.md](docs/andringar.md).

Ormdjupet är inspirerat av två tidigare projekt, Ormtornet och Balen.

## Vad som behövs

- Go 1.27 eller senare
- Node 22 eller senare, för klienten och webbläsarprovet

## Starta

```bash
./starta.sh
```

Skriptet bygger klienten när källkoden har ändrats, bygger Go-programmet
och öppnar spelet på <http://localhost:8080/>. Stäng med Ctrl+C. En
omladdning gör inget: man kommer tillbaka där man var.

## Spela

I lobbyn klickar du på **Gå ner**. Det finns en vandrare, utan klass att
välja: hen smyger, så att varelserna ser henom på närmare håll, hugger
hårt mot en varelse som inte jagar henom, och slår på avstånd med en
trollstav om hen hittar en. Under står dina bästa vandringar, sparade i
webbläsaren: de som kom upp först, ordnade efter vandringens tal, och
sedan de som dog eller blev kvar.

Nere går man med piltangenterna eller WASD så länge de hålls, eller till
en ruta med ett klick, runt väggarna och runt varelser som inte jagar
dig; mellanslag eller Esc stannar, och Esc pausar när inget fönster är
öppet. Man anfaller genom att gå mot en varelse med piltangenterna eller
klicka på den, och G anfaller den närmaste.

- **F** öppnar en kista, tar en fackla från väggen eller sätter upp en
  ur packningen på muren, talar med en främling, dyrkar upp ett galler
  och gräver igenom ett ras. Med fackelolja i säcken tänder F en släckt
  väggfackla, och med spegeln håller du upp den. **T** tänder en ny
  fackla, och **L** lägger en på golvet.
- **U** går upp på en väg upp: ingången, en gammal trappa, ett rep, rötter
  eller trappan man kom ner för. Pilen hem på minikartan pekar mot den
  närmaste man har sett.
- **N** går ner för en **trappa ner**, ett mörkt hål med en kall ring,
  till nästa nivå. Den står mitt i ett rum, som ingången, och varje nivå
  har minst två, en nära ingången på nivå 1. Nära en känner man ett
  **kallt drag**, och journalen säger från vilket håll det kommer, igen
  om man går en bit utan att komma närmare. I gruvan på nivå
  1–4 tar N en med **vagnen** två eller tre nivåer ner, och skramlet säger
  åt vilket håll en vagn står. Vid en **klyfta** tar N en ner, med kroken
  längs ett rep som blir en väg upp. Längre ner är varelserna
  farligare och skatterna rikare, och det är längre hem. Nivån står i
  toppen. Vid en trappa, i rummet runt den, finns inga varelser, och där
  vilar man tre gånger fortare.
- **Nivåerna** har en kant med berg runt om och blir smalare nedåt, från
  ungefär nio gånger sju chunks överst till tre gånger tre längst ner,
  där hjärtat ligger mitt i. Varje nivå har ett landmärke och en
  handelsresande. Pergamentet skrafferar berget där du har varit och
  säger hur mycket av nivån du har sett.
- **I** öppnar ryggsäcken, **P** dockan med det du har på dig, **J**
  journalen, **K** pergamentet med allt du har utforskat och **M**
  minikartan. Z, + och − byter hur nära kartan går, och **?** visar alla
  tangenterna.

Djupet lever. Du hör varelserna genom väggarna, och journalen säger
varifrån. De som inte jagar dig sover, äter, vaktar eller släcker
väggfacklorna, och efter halva natten slocknar facklorna och fler vaknar.
Råttor, fladdermöss, kräftor och maskar flyr från facklan. Det finns också
**främlingar** som inte är varelser: den handelsresande, som köper och
säljer, de kvarblivna, kartritaren, fången och den som lyssnar. F bredvid
en av dem öppnar ett samtal. Varelser som är fiender slåss med varandra
när de möts, och du hör det. Längst ner, i det levande, ligger något och
sover vid hjärtat, och där finns iglar som suger ljuset ur facklan.

Kistan i hjärtat har **hjärtstenen**, som dubblar vandringens tal
([docs/hjartstenen.md](docs/hjartstenen.md)). Öppnar du den vaknar
djupet, och det som sov reser sig och kommer efter dig, några sekunder
senare. Spring. Journalen säger när det kommer upp efter dig och om det
är nära, och minikartan visar en röd fläck där du hör det. Med spaden på
dig kan du få trappan bakom dig att rasa (F), så att det måste ta en
annan väg. Hjärtstenen är tung och lyser, så att varelserna ser dig på
längre håll. Toppen visar vad guldet du bär är värt uppe, så att du kan
välja när du vänder.

Föremålen i säcken används på fler sätt än att ha dem på sig eller dricka
dem ([docs/fler-foremal-2.md](docs/fler-foremal-2.md)):

- **Kasta.** Dra kastkniven, betet, brandflaskan, lockpipan eller
  rökpulvret ur säcken till en ruta på kartan som du ser. Släpper du det
  utanför kartan faller det vid dina fötter.
- **Lägga ut.** Dubbelklicka på snubbeltråden, björnsaxen, bjällran,
  saltet eller kritan, så läggs den på rutan där du står. Fällorna är för
  varelserna, och du går inte i dina egna.
- **Fånga.** Med håven i höger hand fångar du ett djur bredvid dig. Det
  lever en stund i säcken, och du släpper det genom att dra ut det.
  Kanariefågeln i sin bur tystnar när något vaket är nära.
- **Blanda.** Dra ett föremål på ett annat i säcken. Recepten står
  ingenstans i spelet, och journalen säger till när en blandning blir
  något.

Liven kommer tillbaka ett i taget när man inte har stridit på en stund.
Allt man bär väger, och över gränsen går man långsammare; det man har på
sig väger hälften.

Kistorna är olika: guld, ett föremål, facklor, en nål i locket, ibland
tomma och ibland rika. Bara guldet du bär upp räknas. **Natten** är klockan: en båge runt
minikartan visar hur mycket som är kvar. En stund före slutet dånar
djupet, och ett ljusschakt, en sista väg upp, öppnas i närheten. När
natten är slut gryr det, och den som är nere blir kvar: det hen bär
räknas inte. Krönikan berättar sedan hur det gick.

Kartan fyller hela webbläsaren ([docs/granssnittet.md](docs/granssnittet.md)),
och det andra ligger ovanpå utan att dölja den: liven, facklan, guldet
och nivån uppe till vänster, minikartan uppe till höger, och en rad med
knappar nere till höger för ryggsäcken, dockan, journalen, pergamentet
och frågetecknet. En knapp fäller ut sitt fönster ovanför raden, och ett
klick till eller Esc fäller ihop det; säcken och dockan får stå öppna
tillsammans. Ett fönster dras i sitt huvud dit man vill ha det, och ett
dubbelklick där ställer tillbaka det. Håller man musen över frågetecknet
syns tangenterna och vad de gör. Det som går att göra just nu, som
**Öppna kistan (F)** eller **Gå ner (N)**, står som en knapp under
vandrarens namn, och de senaste raderna i journalen står nere till
vänster och tonar bort. Det finns ingen mobilversion: den som öppnar
spelet med en telefon får en varning och kan spela ändå.

### Flaggor

- `-addr 0.0.0.0:8080` adress och port
- `-data data` mapp med datafilerna; de inbyggda används när en fil saknas
- `-klient klient/dist` mapp med den byggda klienten
- `-fro 0` frö för första vandringen (`0` är slumpat)
- `-natt 2` nattens längd i minuter, för att prova dånet och gryningen
  (`0` för ingen gräns)
- `-installningar fil` var inställningarna sparas (tom för att inte spara)
- `-kontrollera` kontrollerar datafilerna och avslutar
- `-oppna` öppnar spelet i webbläsaren
- `-karta karta.png` ritar djupet runt ingångarna för fröet (`-fro`) som
  en bild och avslutar; `-rader` säger hur många chunkrader åt varje håll
- `-simulera 500` bygger djupet för så många frön från `-fro` och skriver
  hur det blev, nivåerna, och vad varje hel nivå har innanför sin kant:
  trapporna ner, nedfarterna, kistorna, varelserna, främlingarna och
  landmärkena (se Simulera)
- `-strid 2000` låter vandraren möta varje varelse så många gånger, med
  och utan trollstaven och med och utan hugget i ryggen, och skriver hur
  ofta hen vinner och hur många liv det kostar
- `-niva 5` låter vandringen börja vid trappan upp på den nivån, för att
  pröva djupet; den sparas inte bland de bästa
- `-ge kastkniv,klatterkrok,dyrkar` ger vandraren föremålen i säcken när
  vandringen börjar, med id:n ur `data/foremal.json`, för att prova dem;
  en sådan vandring sparas inte heller bland de bästa
- `-provspel 20` låter provspelaren spela så många nätter från `-fro`,
  med `-natt` och `-niva`, och skriver hur det gick, med hur mycket av
  varje nivå den såg (se Simulera)
- `-hjartat` med `-provspel`: provspelaren börjar på den nedersta nivån
  och går direkt till kistan i hjärtat, för att mäta vägen hem
- `-vander 1000` med `-provspel`: provspelaren vänder hem när guldet den
  bär är värt så mycket uppe, eller på botten, och låter kistan i
  hjärtat vara (docs/hjartstenen.md)

## Sidan på GitHub Pages

Sidan byggs och läggs ut av GitHub Actions vid varje push till `main`
(`.github/workflows/sida.yml`), och `.github/workflows/kontroll.yml` kör
kontrollerna vid varje push. Spelet körs i fliken, i **skalet**, i
stället för på en server. Samma sak går att prova lokalt:

```bash
verktyg/bygg-sida.sh
```

```bash
verktyg/servera.sh
```

och öppna <http://localhost:8000/>. Skalet sparar kvällen i fliken, så en
omladdning startar den igen där den var. Stängs fliken är kvällen slut.

## Prova

### Simulera

För att se vad siffrorna i `data/djupet.json` ger, utan att spela:

```bash
go run . -karta karta.png -fro 4711
```

```bash
go run . -simulera 500 -fro 1
```

Kartbilden har tre bildpunkter per ruta: golvet har temats färg,
trapporna är gula, en rasad, låst och gömd port brun, blå och lila,
facklorna gula kors, vägarna upp vita rutor med en ram, och rummen med en
roll har en ram i rollens färg. Simuleringen skriver hur stor del av
chunkarna som är av varje tema, och hur många rum av varje roll och
chunks av varje variant det blir per frö, och för nivåerna hur långt
det är till en trappa ner och hur många varelser och hur mycket guld det
finns, nivå för nivå. Sist kommer en tabell över vad varje hel nivå har
innanför sin kant: chunkar, trappor ner, nedfarter, kistor, guld,
varelser, främlingar, landmärken och hjärtan. Utanför kanten är kartbilden
mörk, som berget.

```bash
go run . -strid 2000
```

ställer vandraren mot varje varelse, en mot en, med och utan trollstaven
och med samma regler som i spelet, och skriver hur ofta hen vinner och hur
många liv det kostar. Raderna med "jagad" är utan hugget i ryggen: en
varelse som jagar vandraren har sett henom först.

```bash
go run . -provspel 20
go run . -provspel 20 -niva 5 -natt 30
```

låter provspelaren (`provspel.go`) spela så många nätter, utan
webbläsare, och skriver för varje natt hur djupt den kom och hur det
slutade, och sedan hur många minuter den var på varje nivå, hur många
gånger den dog där per tio minuter och hur mycket av nivån den hade sett. Den går runt en minut på varje nivå,
tar ur kistorna, slåss med det som jagar den och går sedan ner, och när
djupet dånar går den till ljusschaktet. 20 nätter på en timme tar ungefär
20 sekunder. Med `-niva` börjar den längre ner, och med `-hjartat` går
den direkt till kistan i hjärtat och skriver hur lång tid vägen hem tog.
Det som sover vid kistan låter den vara, och när det har vaknat flyr den,
med spaden rasar den trappan bakom sig. Den skriver också talet i snitt
och hur många som kom upp från botten efter kistan. Med `-vander` vänder
den tidigare och låter kistan i hjärtat vara, så att talen går att
jämföra.

För att spela själv längre ner:

```bash
go run . -niva 5 -natt 30 -oppna
```

För att se kanten och berget på botten, med frö 5 (`kanten` i
`.claude/launch.json`):

```bash
go run . -fro 5 -niva 8 -natt 30 -oppna
```

För att prova slutet, med frö 1 på botten och spaden i säcken (`hjartat`
i `.claude/launch.json`); kistan i hjärtat ligger rakt söder om trappan:

```bash
go run . -fro 1 -niva 8 -natt 30 -ge spade -oppna
```

och för att prova föremålen utan att leta efter dem:

```bash
go run . -fro 3 -natt 30 -ge kastkniv,bete,haven,kanarie,spegel,klatterkrok -oppna
```

### Kontrollerna

```bash
verktyg/kontroll.sh
```

Kör formateringen, go vet, testerna med race-detektorn, att grunden inte
vet något om spelet, att Ormdjupet är fristående, datafilerna, tsc och
Vite-bygget, textkontrollen och att alla textnycklar finns. Kör det innan
varje commit.

### Webbläsarprovet

```bash
node verktyg/webbprov.mjs webbprov sv
```

Det bygger sidan, lämnar ut den och spelar en vandring i Chromium på en
dator (1440 × 900, med dubbla bildpunkter), med en kort natt
(`prov_minuter` i `data/natten.json`): introt, lobbyn, att gå med
piltangenten och ett klick, att ta en fackla, minikartan, pergamentet,
ryggsäcken, dockan och journalen, en trappa ner när det finns en nära
ingången, en omladdning av skalet, dånet och gryningen, krönikan, Till
lobbyn och de bästa vandringarna, gruvbanan i en egen flik (att åka ner
och börja veva), och varningen på en telefon. Det letar
efter fel i konsolen, trasiga texter och delar som ligger på varandra,
tar en bild av varje fas och skriver allt till `rapport.txt` i mappen.
Med en adress efter `sv` provas sidan där i stället, till exempel på
Pages. Det tar ungefär tre minuter.

Det körs före en push, inte efter varje steg. Om det behövs säger

```bash
verktyg/vilka-prov.sh
```

som läser vad som har ändrats sedan `origin/main` ([docs/proven.md](docs/proven.md)).

## Ändra innehåll

Allt innehåll ligger i `data/`, på svenska. Programmet vägrar starta om en
fil har ett felstavat fält eller ett värde utanför det tillåtna. En text
med `{n}` som blir fel när talet är 1 får en egen text med `_en` efter
nyckeln, som `kronika_langst_en`.

- `spelarsidan.json` spelarsidans texter, och `vardsidan.json` skalets
  och kvällens besked
- `namn.json` förnamnen och tillnamnen
- `takt.json` takterna i sekunden och hur många takter ett steg tar
- `djupet.json` djupet: chunkarna, portarna, salarna och grottorna,
  ingångarna, temana, dekoren, varianterna, vägarna upp och **nivåerna**
  (hur långt isär, hur ofta en trappa ner, hur mycket farligare och hur
  många)
- `kartan.json` kartan, minikartan och pergamentet
- `sikten.json` facklan och sikten
- `kronikan.json` krönikan
- `klasser.json` vandraren
- `varelser.json`, `strid.json`, `skatter.json` och `fallor.json`
  varelserna, striden, kistorna och fällorna
- `foremal.json` föremålen, dryckerna och recepten
- `djuren.json` och `framlingarna.json` djuren och främlingarna, med
  samtalen
- `lobbyn.json` trappans topp i lobbyn, med lagren och glimtarna
- `platser.json`, `rummen.json` och `handelser.json` landmärkena,
  rumsrollerna och händelserna
- `natten.json` natten, dånet och ljusschaktet
- `stamningen.json` introt och raderna från djupet
- `spelkort.json` spelkorten
- `sparen.json` hur länge en uppsatt fackla brinner
- `natet.json` Nostr-reläerna, som grunden kan men spelet inte använder

## Struktur

- `grund/` grunden i Go, som inte vet något om spelet: kvällen med
  platserna, takten, pausen, fröet, datafilerna, inställningarna,
  ögonblicksbilden och den lokala servern. Den kan också flera platser,
  nätet och AI-spelare, som spelet inte använder.
- `main.go` den lokala servern och flaggorna, `wasm.go` spelet i skalet
- `lobby.go` lobbyn och vandringens takt, `vard.go` det spelarsidan gör
  med kvällen
- `djupet.go` generatorn, med `kartbild.go` (`-karta`) och
  `djupsimulering.go` (`-simulera`); `nivaer.go` nivåerna, deras kant och trapporna;
  `teman.go`, `terrang.go`, `rummen.go`, `platser.go`, `handelser.go` och
  `uppgangar.go` temana, terrängen, rummen, landmärkena, händelserna och
  vägarna upp; `banan.go` gruvbanan
- `vandring.go` vandringen: önskemålen, stegen, vägen runt väggarna,
  facklan och `taktslump`, slumpen per takt
- `sikt.go` sikten, `natten.go` natten, `sparen.go` facklorna man sätter
  upp och lägger
- `klasser.go`, `varelser.go`, `strid.go`, `skatter.go`, `fallor.go`,
  `foremal.go`, `dockan.go`, `drycker.go` och `verkan.go` vandraren,
  varelserna, striden, kistorna, fällorna, föremålen, dockan, dryckerna och
  föremålens egna regler; `bruket.go` att kasta, lägga ut, fånga, blanda
  och använda föremålen på djupet
- `lever.go`, `djuren.go` och `framlingar.go` djupet som lever: det man
  hör, sysslorna, djuren och främlingarna med samtalet
- `forsmak.go` försmaken i lobbyn, `provspel.go` provspelaren och
  `stridsimulering.go` (`-strid`)
- `spelkort.go`, `kronika.go`, `stamningen.go` och `pergamentet.go`
  spelkorten, krönikan, stämningen och det kartorna behöver
- `data.go`, `namn.go`, `installningar.go` datafilerna, namnen och
  inställningarna
- `klient/` klienten i TypeScript, byggd med Vite (checkas inte in)
  - `klient/src/grund/` grunden i TypeScript
  - `index.html` och `src/spelarsida.ts` spelarsidan, `src/karta3d.ts`
    kartan, `src/minikartan.ts` och `src/pergamentet.ts`,
    `src/ryggsacken.ts`, `src/dockan.ts`, `src/kronikan.ts`,
    `src/basta.ts` de bästa vandringarna, `src/lobbyscen.ts` och
    `src/lobbyglimtar.ts`, `src/spelkort.ts` och `src/kortbilder.ts`,
    `src/samtalet.ts`, `src/ikoner.ts`, `src/modeller.ts` och
    `src/dekor.ts`, `src/platt.ts` den platta kartan, `src/delad.ts`
    länken, `src/stamning.ts` och `src/datorvarning.ts`
  - `skal.html` och `src/skal.ts` skalet, `kortbilder.html` och
    `dekorbilder.html` alla motiv och all dekor, och `ljudbilder.html`
    alla ljud
- `.github/workflows/` kontrollerna och sidan på GitHub Pages
- `verktyg/` kontrollerna, textkontrollen, webbläsarprovet,
  `vilka-prov.sh`, `bygg-sida.sh` och `servera.sh`
- `docs/` förslaget, planerna och ändringarna
- `LICENSE` och `LICENSES/` licenserna

## Licens

MIT, se [LICENSE](LICENSE). Licenserna för det som byggs in står i
[LICENSES/](LICENSES/README.md).
