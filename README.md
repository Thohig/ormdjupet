# Djupet

En oändlig dungeon crawler för två spelare, eller en spelare och en AI, i
webbläsaren. Två vandrare går ner samma natt, var och en genom sin egen
ingång, och vet bara att den andra finns där nere någonstans. Spelet går
i realtid på ett rutnät, och världen genereras från fröet.

Djupet är ett arbetsnamn. Idén står i [docs/forslag.md](docs/forslag.md),
och varje steg har en egen plan i `docs/`. Det här är byggt:

- grunden ([grunden.md](docs/grunden.md)): skalet, länken över WebRTC,
  lobbyn med två platser, AI-kamraten, värdsidan och kvällen som finns kvar
  efter en omladdning.

Nästa steg är takten, där vandrarna går i realtid. Vad som är nytt står i
[docs/andringar.md](docs/andringar.md).

Djupet är inspirerat av två tidigare projekt, Ormtornet och Balen.

## Vad som behövs

- Go 1.27 eller senare
- Node 22 eller senare, för klienten och robotarna

## Starta

```bash
./starta.sh
```

Skriptet bygger klienten när källkoden har ändrats, bygger Go-programmet
och öppnar värdsidan på <http://localhost:8080/vardsida.html>. Den andra
spelaren på samma wifi öppnar en av adresserna som skrivs ut (och som står
under Bjud in på värdsidan). Spelledaren spelar med genom Gå in själv.
Stäng kvällen med Ctrl+C eller knappen på värdsidan.

Varje flik är en egen spelare, så två flikar räcker för att prova. Den som
laddar om, eller stänger fliken och öppnar adressen igen i samma
webbläsare, får tillbaka sin plats. Med `-ai 1` tar AI-kamraten den andra
platsen.

### Flaggor

- `-addr 0.0.0.0:8080` adress och port
- `-data data` mapp med datafilerna; de inbyggda används när en fil saknas
- `-klient klient/dist` mapp med den byggda klienten
- `-fro 0` frö för första vandringen (`0` är slumpat)
- `-min 2` så många som behövs för att båda ska vara redo, AI-kamraten
  inräknad (`-min 1` för att prova ensam)
- `-ai 0` AI-kamraten: `0` eller `1`
- `-sprak sv` språket: `sv` eller `en`
- `-installningar fil` var spelledarens inställningar sparas (standard
  `~/Library/Application Support/Djupet/installningar.json`, tom för att
  inte spara)
- `-kontrollera` kontrollerar datafilerna och översättningen och avslutar
- `-oppna` öppnar värdsidan i webbläsaren

AI-kamraten och språket gäller bara den här gången när de anges som
flaggor; annars gäller det som är sparat från värdsidan.

## Spela från en länk

Djupet ska spelas från en länk på GitHub Pages (kommer senare, se
[docs/grunden.md](docs/grunden.md)). Då körs kvällen i spelledarens
flik, **skalet**, i stället för på en server, och den andra ansluter med
WebRTC var hen än är. Samma sak går att prova lokalt:

```bash
verktyg/bygg-sida.sh
```

```bash
verktyg/servera.sh
```

Öppna <http://localhost:8000/> på den här datorn. Sidan märker att inget
skal är öppet och öppnar det, och skalet visar värdsidan. Länken under
Bjud in (`…/#rum=<kod>&nyckel=<nyckel>`) ansluter till skalet över WebRTC
från en annan webbläsare, en telefon eller ett annat nät, så länge
skalets flik är öppen och datorn har internet. Skalet och den andra hittar
varandra genom publika Nostr-reläer (`data/natet.json`), som bara ser
krypterade adressuppgifter i början. Gå in själv byter till spelarsidan i
samma flik.

- Skalets flik måste vara öppen hela kvällen. En omladdning gör inget:
  kvällen sparas i fliken och startar igen där den var, och den andra
  kommer tillbaka av sig själv. Stängs fliken är kvällen slut.
- Den som laddar om, eller öppnar länken igen i samma webbläsare, får
  tillbaka sin plats.
- Vissa nät stoppar anslutningen, oftast mobilnät och nät på jobb och
  skolor. Det finns ingen reläserver (TURN); prova då ett annat nät.
- Inställningarna sparas i spelledarens webbläsare.

## Prova

### Kontrollerna

```bash
verktyg/kontroll.sh
```

Kör formateringen, go vet, testerna med race-detektorn, att grunden inte
vet något om spelet, att Djupet är fristående, datafilerna, tsc och
Vite-bygget, textkontrollen och att alla textnycklar finns. Kör det innan
varje commit.

### Provspela med robotar

En robot ansluter som en människa över websocketen, trycker Redo, går en
gång och kommer tillbaka med sin platsnyckel, och ser att den får samma
plats. Den skriver allt den får till en fil, och trasiga texter märks med
`MISSTÄNKT`, fel som en ny plats efter återkomsten med `FEL`.

```bash
go run . -addr 127.0.0.1:8096 -installningar ""
```

och i en annan terminal:

```bash
node verktyg/provspelare.mjs 8096 Alva 15 provlogg.txt & node verktyg/provspelare.mjs 8096 Bertil 15 provlogg.txt & wait
```

`grep -E 'MISSTÄNKT|FEL|RESULTAT' provlogg.txt` visar vad de hittade.
Med `-sprak en` provar de de engelska texterna, och med `-ai 1` räcker en
robot.

### Webbläsarprovet

Robotarna ser bara det kvällen skickar. Det som går fel på sidorna, och
hela vägen genom skalet och länken, hittar webbläsarprovet:

```bash
node verktyg/webbprov.mjs webbprov sv
```

Det bygger sidan, lämnar ut den och spelar i Chromium med spelledaren på
en dator (1440 × 900) och den andra på en telefon (iPhone 13) som kommer
med länken över WebRTC. Under vägen provar det att spelledaren kommer
till skalet och värdsidan, att telefonen får en plats, Gå in själv, Redo
och "Båda är redo", att skalet kan laddas om så att båda är kvar på samma
plats och fortfarande redo, att telefonen får tillbaka sin plats när den
laddar om, och Stäng kvällen. Det letar efter

- fel i skripten och i konsolen, och filer som inte går att hämta,
- trasiga texter på sidan (samma regler som robotarna) och `[nycklar]`
  som saknar text,
- och en sida som är bredare än skärmen.

Ett Nostr-relä som inte svarar står på en rad som börjar med `OBS`; det
räknas inte som ett fynd, men reläet bör bytas ut i `data/natet.json`.
Provet tar en bild av varje fas i båda webbläsarna och skriver allt till
`rapport.txt` i mappen (`webbprov/` om ingen anges; den checkas inte in).
Med `en` spelas det på engelska. Det slutar med 1 om något hittades och
tar runt en halv minut. Det kräver internet för reläerna, och Playwright
med Chromium:

```bash
cd klient && npm install && npx playwright install chromium
```

Kör det, och robotarna, efter en ändring i texterna, på sidorna eller i
grunden.

## Ändra innehåll

Allt innehåll ligger i `data/`, och översättningen i `data/en/` med samma
filnamn och bara texterna. Det som inte är översatt visas på svenska.
Programmet vägrar starta om en fil har ett felstavat fält, ett värde
utanför det tillåtna eller en översättning med en platshållare som den
svenska texten saknar.

- `spelarsidan.json` och `vardsidan.json` sidornas texter
- `namn.json` förnamnen och tillnamnen som vandrarna får
- `natet.json` Nostr-reläerna; byt ut ett som slutar svara

## Struktur

- `grund/` grunden i Go, som inte vet något om spelet: kvällen med
  platserna och platsnyckeln, rundorna (som takten ersätter i nästa
  steg), AI som tar över, pausen, fröet, simuleringen, datafilerna med
  språk, inställningarna, ögonblicksbilden och den lokala servern med
  websocketen
- `main.go` den lokala servern och flaggorna
- `lobby.go` lobbyn, Djupet ovanpå grunden
- `vard.go` värdsidans adresser
- `data.go`, `namn.go`, `installningar.go` datafilerna, namnen och
  spelledarens inställningar
- `klient/` klienten i TypeScript, byggd med Vite till `klient/dist/`
  (checkas inte in)
  - `klient/src/grund/` grunden i TypeScript: texterna, vägen till
    kvällen, skalet, workern, WebRTC, ljudet, och kameran och stilen för
    kartan som kommer
  - `index.html` och `src/spelarsida.ts` spelarsidan
  - `vardsida.html` och `src/vardsida.ts` värdsidan
- `wasm.go` Djupet i skalet, byggt till WebAssembly
  - `grund/wasm/` bryggan mellan workern och kvällen
  - `klient/skal.html` och `src/skal.ts` skalet
- `verktyg/` kontrollerna, robotarna, textkontrollen, webbläsarprovet
  (`webbprov.mjs`), `bygg-sida.sh` och `servera.sh`
- `docs/` förslaget, planerna och ändringarna
- `LICENSE` och `LICENSES/` licenserna

## Licens

MIT, se [LICENSE](LICENSE). Licenserna för det som byggs in står i
[LICENSES/](LICENSES/README.md).
