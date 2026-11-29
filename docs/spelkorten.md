# Spelkorten

Status: godkänd 2026-11-29 med förslagen på frågorna. Allt är byggt.

Det här är steg **7** i [forslag.md](forslag.md). Målet är detsamma som i
Ormtornet (`docs/spelkort.md` där): spelet säger varje sak på två ställen.

- **Loggen berättar vad som hände:** varelsens och fällans texter, ljuden,
  tecknen och allt om den andra.
- **Spelkortet visar vad det gjorde med dig:** en bild, en rubrik och
  siffrorna (liv, guld, facklor, att du sitter fast eller går i mörker).

Korten, ramen och motiven kopieras från Ormtornets `web/kort.js`,
`spelkort.go` och `docs/spelkort.md` och skrivs om till en TypeScript-modul,
som förslaget säger. Det som skiljer är realtiden: Ormtornet vänder ett kort
per runda, Djupet ett kort när något ändrar dig.

## Det som syns när steget är klart

- **Ett kort när något ändrar dig.** Kortet vänds upp till höger på
  kartan, ovanför minikartan, med bild, rubrik, en kort text och siffrorna
  längst ner (”−1 liv. Du har 2 kvar.”, ”+13 guld. Du bär 40.”). Det står
  några sekunder och glider sedan undan, eller försvinner vid ett tryck.
- **Flera saker på en gång.** Kort som kommer inom två sekunder från
  varandra hamnar i samma rad: det viktigaste stort och de andra bredvid,
  lika stora på datorn och som minikort på telefonen. Ordningen står i
  `data/spelkort.json` (döden först, sedan striden, fällan, varelsen,
  guldet, facklan och spåren).
- **De stora korten** mitt på kartan: mötet (för båda), döden (bara för
  den som dör) och att komma upp med sitt guld (bara för den som går upp).
- **Klasskorten i lobbyn** får spelkortens pergament, ram och en bild för
  varje klass, med styrkan i grönt och svagheten i rött.
- **Klicka upp:** ett tryck på ett minikort visar det stort med sin text.
- **Telefonen:** kortet står längst ner, ovanför knapparna, mindre än på
  datorn.

## Korten

| Slag | När | Rubrik och siffror |
| --- | --- | --- |
| Varelsen | Första gången du ser den | Den korta beskrivningen (`kort`), aldrig namnet |
| Striden | Du blir träffad, eller fäller en varelse (överkorsad bild) | ”−1 liv. Du har 2 kvar.”, guldet den tappar |
| Fällan | Den slår till; en gömd du upptäcker som nedtonat kort | Den korta beskrivningen, och vad den gjorde |
| Guldet | En kista, guld på golvet, den dödas packning | ”+13 guld. Du bär 40.” |
| Facklan | Du tar en väggfackla, hittar en på golvet, får en, facklan slocknar och du går i mörker | Facklorna i packningen |
| Spåren | Den andras färska fotspår första gången, ett tecken, ett ljud genom väggen, en uppsatt fackla, viskningen | Ingen siffra; loggen har texten |
| Mötet | Första gången ni ser varandra | Stort, för båda |
| Döden | Du dör | Stort, bara för dig |
| Uppe | Du går upp | Stort, med guldet du bar upp |

Kortet säger aldrig mer än loggen: inget om var den andra är, bara det du
själv ser och hör.

## Motiven

Ramen och stilen är Ormtornets: några få former i jordfärger på
pergament, utan text, desamma på båda språken.

- **Från Ormtornet:** facklan, de åtta fällorna, de fem varelserna,
  guldet, kistan, packningen, döden, att komma ut, Legoknekten och Tjuven.
- **Nya:** Magikern, fotspår, en fackla på väggen, ett ristat tecken,
  ljud genom väggen, viskningen, mötet (två facklor som möts), mörkret
  (en slocknad fackla) och att få en fackla av den andra.
- **I `data/`:** varelserna, fällorna och klasserna får ett fält `bild`
  med motivet; utan det används id:t. Kontrollen av datafilerna säger
  till om ett motiv inte finns.
- **`klient/kortbilder.html`** visar alla motiv, som i Ormtornet, för att
  se dem utan att spela. Den byggs med resten men länkas inte.

## Hur det byggs

- **Servern** lägger ett kort på vandraren när något händer henom, med ett
  löpnummer. Tillståndet har de senaste korten, och sidan visar dem den
  inte har visat, som ljuden. AI-kamraten får inga kort; åskådaren i
  provläget ser korten för den vandrare den följer.
- **Klienten** får två moduler: `klient/src/kortbilder.ts` med motiven och
  `klient/src/spelkort.ts` med ramen, raden, de stora korten och att
  klicka upp.
- **Siffrorna lämnar loggen** där kortet har dem: ”Du öppnade en kista: 13
  guld” blir ”Du öppnade en kista”, och guldet står på kortet. Loggen är
  det som finns kvar när kortet har glidit undan, och det en skärmläsare
  läser.
- **Ordningen och tiderna** står i `data/spelkort.json`: hur länge ett
  kort står (`visa_sekunder`, och mer för varje kort i raden), hur nära
  korten ska komma för att hamna i samma rad (`samla_sekunder`), och
  ordningen.

## Data

| Fil | Innehåll |
| --- | --- |
| `data/spelkort.json` | Ordningen, tiderna och rubrikerna och texterna för korten som inte kommer från varelserna, fällorna eller klasserna |
| `data/varelser.json`, `data/fallor.json`, `data/klasser.json` | Fältet `bild` |
| `data/spelarsidan.json` | Siffrorna på korten och de stora korten |
| `data/en/` | Samma texter på engelska |

## Verktygen

- **Go-testerna** provar att varje händelse ger rätt kort till rätt
  vandrare och ingen annan, att ordningen följer data, att AI:n inte får
  kort, och att siffrorna har lämnat loggen.
- **Kontrollen** jämför motiven i `kortbilder.ts` med dem `data/` använder.
- **Robotarna** kontrollerar korten som texterna, och att de inte får kort
  för något de inte ser.
- **Webbläsarprovet** ser kortet när spelledaren tar en fackla och
  telefonen öppnar pergamentet, klickar upp ett minikort och tar bilder av
  korten och av `kortbilder.html`.

## Stegen

Varje delsteg blir en commit, och jag stannar när allt är byggt.

1. **Ramen:** data, korten på servern, modulerna, kortet till höger,
   raden, att glida undan och facklans kort.
2. **Varelserna, striden, fällorna och döden,** med motiven och det stora
   kortet för döden.
3. **Guldet, kistorna, facklorna och att gå upp,** och siffrorna som
   lämnar loggen.
4. **Spåren och mötet,** med de nya motiven och mötets stora kort.
5. **Klasskorten, klicka upp och `kortbilder.html`.**
6. **Robotarna, webbläsarprovet och dokumentationen.**

## Så blev det

- **AI-vandrarna får också kort,** eftersom åskådaren i provläget ska se
  korten för den den följer. Det är bara en kort lista per vandrare.
- **Rubrikerna och texterna** för korten som inte kommer från en varelse,
  fälla eller klass står i `data/spelarsidan.json` som `kort_<id>` och
  `kort_<id>_text`, så att de översätts som de andra texterna;
  `data/spelkort.json` har sorten, motivet och om kortet är stort.
- **Mötets kort** ersätter rubriken ”Ni har mötts” från steg 6.
- **Fotspåren** ger ett kort högst varannan minut, när spåren är färskare
  än halva sin tid.
- **Ett ljud genom väggen** ger ett kort med samma text som loggen, högst
  var tionde sekund från samma håll, som ljuden.
- **Korten vänds med en timer** i stället för bildrutor, så att de vänds
  också när fliken inte ritar.
- **Siffrorna** lämnade loggen för kistorna och guldet. Raden om att gå
  upp behåller guldet, eftersom den också säger det till den andra.

## Frågor och förslag

1. **Hur länge står ett kort?** *Förslag:* fem sekunder, och två till för
   varje kort i raden. Ett tryck tar bort det direkt. I realtid går man
   hela tiden, så att gå tar inte bort det, som det gör i Ormtornet.
2. **Ska varje fackla man plockar upp ge ett kort?** *Förslag:* ja, men
   flera inom två sekunder hamnar i samma rad, så det blir inte mer än ett
   kort i taget.
3. **Siffrorna i loggen.** *Förslag:* de lämnar loggen där kortet har dem,
   som i Ormtornet.
4. **Kort för den andra?** *Förslag:* nej, utom mötet. Det som händer den
   andra hör du genom väggarna och står i loggen.
5. **Minikort framför loggens rader?** *Förslag:* inte nu. Det passar
   bättre med krönikan i steg 9, som visar båda vandringarna med
   minikort.
6. **Ljud när ett kort vänds?** *Förslag:* nej, som i Ormtornet. Ljuden
   genom väggarna räcker.
