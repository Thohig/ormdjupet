# Ormdjupet

En oändlig dungeon crawler för två spelare, eller en spelare och en AI, i
webbläsaren. Två vandrare går ner samma natt, var och en genom sin egen
ingång, och vet bara att den andra finns där nere någonstans. Spelet går
i realtid på ett rutnät, och världen genereras från fröet.

Idén står i [docs/forslag.md](docs/forslag.md), och varje steg har en
egen plan i `docs/`. Det här är byggt:

- grunden ([grunden.md](docs/grunden.md)): skalet, länken över WebRTC,
  lobbyn med två platser, AI-kamraten, värdsidan och kvällen som finns kvar
  efter en omladdning,
- takten ([takten.md](docs/takten.md)): kvällen avgör världen tio
  gånger i sekunden, och var och en går i realtid, ner vid sin ingång och
  upp igen,
- och generatorn ([generatorn.md](docs/generatorn.md)): djupet i chunks
  från fröet, med rum, korridorer och grottor, och två ingångar långt isär
  ([oppet-djup.md](docs/oppet-djup.md)), i fem teman: de gamla salarna,
  kryptorna, gruvan, de våta grottorna och svampdjupet
  ([miljoerna.md](docs/miljoerna.md)),
- kartan ([kartan.md](docs/kartan.md)): djupet snett ovanifrån i
  three.js i hela fönstret, med murar, stengolv och facklor, och en kamera
  som följer vandraren nära,
- och sikten ([sikten.md](docs/sikten.md)): man ser bara det facklan och
  väggfacklorna lyser upp, minns det man har sett, och facklan brinner
  ner; ett provläge med två AI-vandrare som utforskar,
- och vandraren och varelserna ([varelserna.md](docs/varelserna.md)):
  tre klasser, varelser som jagar, striden, döden, guldet och kistorna,
  och fällorna,
- kartan ([pergamentet.md](docs/pergamentet.md)): minikartan och
  pergamentet med allt man har utforskat, pilen hem och nålar,
- och spåren av den andra ([sparen.md](docs/sparen.md)): fotspår,
  facklor på väggen, ristade tecken, lämnade facklor, ljud genom väggarna,
  mötet med kartorna som ritas av, och den dödas viskning,
- spelkorten ([spelkorten.md](docs/spelkorten.md)): ett kort när
  något ändrar dig, och klasskorten i lobbyn,
- och AI-kamraten med personligheter ([ai.md](docs/ai.md)): den
  försiktiga, den giriga och den nyfikna, som läser tecknen, följer med
  vid mötet och håller avståndet som Magiker,
- och krönikan ([slutet.md](docs/slutet.md), del A): när vandringen är
  slut berättar den båda vägarna bredvid varandra,
- vägarna upp och natten ([natten.md](docs/natten.md)): trappor, rep och
  rötter där man kan gå upp, och en natt med en längd, där djupet dånar
  mot slutet, ett ljusschakt öppnas mellan de två och den som är nere när
  det gryr blir kvar,
- och rumsrollerna, varianterna och händelserna
  ([rummen.md](docs/rummen.md)): rum med ett syfte och sin inredning,
  grottor av olika slag, och små saker djupet gör när man är nära,
- fler föremål och drycker ([fler-foremal.md](docs/fler-foremal.md)):
  föremål som vänder efter dånet, djupet eller tiden, förbannelser som
  den andra lyfter av, gåvor som ger mer, dyrkar, en klätterkrok och sju
  drycker,
- delade händelser ([delade.md](docs/delade.md)): en spak, en klocka, en
  sluss, en eldskål, en brunn och en spegel som hjälper den andra långt
  bort,
- och väckelsen ([vackelsen.md](docs/vackelsen.md)): den dödas låga bärs
  bort av en lågbärare, den döda är ett irrbloss så länge den brinner, och
  den som bär lågan tillbaka väcker henom.

Alla nio stegen i förslaget är byggda, och spelet ligger på GitHub
Pages. Idéerna för senare står i [docs/ideer.md](docs/ideer.md), och det
som är kvar att rätta i [docs/todo.md](docs/todo.md). Vad som är nytt står i
[docs/andringar.md](docs/andringar.md).

Spela på <https://thohig.github.io/ormdjupet/> (se Spela från en länk).

Ormdjupet är inspirerat av två tidigare projekt, Ormtornet och Balen.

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
webbläsare, får tillbaka sin plats. **Sällskap** på värdsidan säger vilka
som går ner: två människor, en med AI-kamraten, eller två AI-vandrare.

När båda är redo trycker spelledaren Gå ner, i lobbyn eller på värdsidan.
Var och en börjar i sitt ingångsrum, 3–7 chunks från den andra (närmare i
mötesläget Ofta, längre i Sällan). Nere går
man med piltangenterna eller WASD så länge de hålls, ett steg för ett
kort tryck, eller till en ruta med ett tryck, runt väggarna; ett tryck på
en mur går till golvet framför den, och Esc stannar. Hjälptexten nere
tonar bort efter tio steg, och knappen ? uppe till höger visar den igen.
Man går upp med Gå upp eller U på en väg upp: den egna ingången, den
andras, eller en gammal trappa, ett rep eller rötter som man hittar i
djupet. En väg upp syns i mörkret på ljuset ovanifrån, och loggen säger
det första gången. Pilen hem på minikartan pekar mot den närmaste man har
sett. När båda är uppe är vandringen slut. Tappar någon
anslutningen tar AI:n över efter så många sekunder som står under
Frånvarande vandrare och låter vandraren stå kvar; är ingen människa
ansluten står allt still. Möten på värdsidan (Sällan, Ibland, Ofta) säger
hur långt isär era ingångar ligger.

Natten på värdsidan (30, 60 eller 90 minuter) säger hur
lång vandringen är. Den står still medan ingen är ansluten. En tunn båge
runt minikartan visar hur mycket som är kvar, utan siffror, och rader från
djupet kommer i loggen. En stund före slutet dånar djupet: ett stort kort,
mullret, kartan som skakar och varelser som blir oroliga, och ett
ljusschakt öppnas mitt på vägen mellan er. Det syns på minikartan och
pergamentet, och pilen hem pekar dit. Går ni båda upp där inom en minut
från varandra gick ni upp tillsammans. När natten är slut gryr det, och
den som fortfarande är nere blir kvar i djupet: hen är inte död, men det
hen bär räknas inte.

På en bred skärm står kartan i spelfönstret till vänster och en kolumn
till höger med kartan, ryggsäcken, dockan och ikonerna för allt man gör,
och journalen med det som har hänt uppe till vänster
([docs/kolumnen.md](docs/kolumnen.md)). Varje sådant fönster dras i sitt
huvud dit man vill ha det, i kolumnen, i listen under spelfönstret eller
fritt, minimeras med − och blir större med ett dubbelklick. Ryggsäcken är
en säck utan text och knappar: man drar den i halsen, och ett dubbelklick
knyter ihop den till en liten säck som kan flyttas för sig, och ett till
öppnar den. Kanterna mellan spelfönstret, kolumnen och listen dras för
att ändra storlekarna; utan list har spelfönstrets nederkant ett grepp
att dra listen upp med. Allt sparas i webbläsaren, och ikonen Ställ
tillbaka ställer tillbaka det. På
telefonen står ikonerna i en rad i botten, och ryggsäcken, dockan och
journalen (J) glider upp som ark, större när man drar uppåt och stängda
när man drar neråt.

Kartan följer den egna vandraren. Knapparna + och − uppe till höger,
tangenterna Z, + och −, hjulet och två fingrar byter hur nära den går:
Rummet (bara på telefonen), Nära, Mellan och Långt. Valet sparas i
webbläsaren. Går kartan trögt slås konturerna och skuggorna av, och utan
WebGL ritas den platt.

Nere ser man bara det den egna facklan lyser upp och det väggfacklorna
lyser upp, så långt man har fri sikt. Det man har sett finns kvar som ett
mörkt minne, och det man aldrig har sett är svart. Den andra syns bara
där man ser; längre bort syns ibland skenet från hens fackla. Facklan
brinner i sex minuter och slocknar sakta. F tar en väggfackla man står
framför, och då blir väggen mörk för båda. Släckta facklor ligger på
golvet; man tar upp dem genom att gå på dem, bär högst tre, och nästa
tänds när den tända slocknar, eller med T. Den som har gått upp ser den
andra fortsätta.

I lobbyn väljer var och en en klass: Legoknekten håller fronten, Tjuven
hittar guld och fällor, smyger förbi varelserna, hugger hårt mot en
varelse som inte jagar hen och springer undan fortare när hen blir
träffad, och Magikern slår på avstånd. Varelserna syns i
facklans sken och jagar den de ser. Man anfaller genom att gå mot en,
med ett tryck på den eller med G för den närmaste; Magikern når en som
syns inom fem rutor. Liven står som hjärtan bredvid facklan, och den som
inte har stridit på en stund får tillbaka ett i taget. Utan tänd fackla
träffar varelserna lättare. Den som dör faller, och guldet och facklorna
blir liggande där den andra kan ta dem. F öppnar en kista man står vid,
och bara guldet man bär upp räknas. Fällor syns inom facklans radie,
gömda först bredvid (för Tjuven två rutor bort), och slår till en gång.

Minikartan nere till höger visar det man har sett runt vandraren, med
norr uppåt och en pil i kanten som pekar hem; M döljer och visar den. K,
eller ett tryck på minikartan, öppnar pergamentet: allt man har utforskat
under vandringen, med bläck på gulnat papper, kistorna, fällorna och var
man senast såg den andra. Man drar, nyper, rullar eller trycker + och −
för att zooma, och spelet går vidare medan det är öppet. Ett långt tryck
eller högerklick sätter en nål (Fråga, Fara, Skatt eller Mål), och ett
tryck tar bort den. Nålarna är bara ens egna.

Den andra lämnar spår. Hens fotspår syns i hens färg där man ser och
bleknar på tre minuter. F vid en mur utan fackla sätter upp en fackla ur
packningen, som lyser för båda tills den har brunnit ut, och en tagen
fackla lämnar ett tomt fäste. R ristar ett tecken ur en fast lista (Fara,
Skatt, en pil, Vänta, Hem, Facklor, Hälsning) i muren eller golvet, och L
lägger en fackla på golvet eller ger den till den andra bredvid. Strid,
skrik, fällor, klockan och den som dör hörs genom väggarna, med väderstreck
och avstånd men utan namn. När ni ser varandra står det stort på skärmen,
och ni ritar av varandras kartor till pergamentet. Två som står nära
varandra vilar dubbelt så fort, och den som når en död vandrare får en
sista viskning. Öppnade kistor och fallna varelser ligger kvar.

Rummen i salarna, kryptorna och gruvan har ofta en roll: en matsal med
långbord, ett bibliotek, ett kapell, ett vaktrum med vapen, en
gravkammare, ett benhus, en plundrad krypta, en ort med räls, ett förråd
eller ett läger. Det syns bara på inredningen, men ett vaktrum har oftare
en kista, en plundrad krypta har varken guld eller varelser, och i ett
kapell eller förråd ligger ofta en fackla. Grottorna och svampdjupet är av
olika slag, som en sjögrotta, en kristallgrotta eller en lysande lund, och
loggen säger det första gången.

Ibland gör djupet något när man är nära: damm rasar från taket, en vagn
rullar av sig själv, ljusstumparna är varma där den andra gick nyss,
kristallerna klingar åt det håll där den andra är, sporer gör att facklan
lyser kortare en stund, eller en bonad faller och visar en gömd dörr, som
blir öppen för båda. Det kommer en rad i loggen och ett ljud, högst en
gång i minuten.

Kistorna har ibland ett föremål utöver guldet, och varelserna tappar
ibland ett. Det ligger kvar i kistan eller på golvet, och ett fönster
visar det när man står bredvid; ett tryck tar det, eller Ta allt. I, eller
knappen Ryggsäck, öppnar ryggsäcken med det man bär. På datorn ligger
föremålen där man lade dem och flyttas genom att dras, och det man drar
ut ur säcken släpps på golvet, där den andra kan hitta det; på telefonen
är säcken en lista med Släpp. Ett tryck visar föremålets kort. Facklorna
ligger i säcken som små facklor: en som dras ut läggs på golvet, och en
som dras till dockan tänds. Guldet ligger i högar av mynt; håller man
musen över en hög står hur mycket den är, skift och dra delar den, en hög
som släpps på en annan slås ihop med den, och en som dras till Ge till
ges bort. Föremålen, facklorna och guldet väger. Tyngden står när man
håller musen över säcken, och den som bär mer än gränsen går långsammare;
journalen säger när det händer.

P, eller knappen Docka, visar det du har på dig: figuren och platserna
runt den. Dra ett föremål från ryggsäcken till dockan, eller dubbelklicka
på det, för att ta på det, och klicka på en plats för att ta av det; på
telefonen har listan Ta på. Det du har på dig syns på figuren, också för
den andra, och ger dig kraft, försvar, liv, längre ljus och annat som
kortet säger. Ringbrynjan tar Tjuvens smygande, och tung rustning gör att
Magikern når kortare. Facklan sitter i vänster hand: en sköld eller en
yxa släcker den, och T tänder den igen och tar av det som satt där.

När den andra står bredvid dig får ryggsäcken ett fält Ge till …: dra
ett föremål dit för att ge det, eller ge guld med fältet för hur mycket
och knappen Ge guld; på telefonen har listan en knapp Ge. Gåvan hamnar
direkt hos den andra, som kan släppa den om hen inte vill ha den.
AI-kamraten ger dig det du blir bättre av. Dör någon ligger hens
packning kvar, och fönstret säger vems den är. Krönikan berättar om
gåvorna och vad var och en bar upp. Ett föremål man har fått ger ett mer
på sitt största värde.

Några föremål har egna regler, som kortet säger. Vadarstövlarna går
fortare i vattnet, dyrkarna öppnar ett galler med F, och klätterkroken tar
dig över en smal klyfta och blir kvar som en bro. Kristallsplittret
klingar mot den andra. Månstenen, djupjärnet, den sovande ringen och
tvillinglyktan **vänder**: de blir annorlunda efter dånet, längre ner,
efter en stund på dig eller medan du ser den andra. Halva medaljongen
blir hel vid ett möte, och den andra får den andra halvan. Den viskande
kronan och blyhandsken är **förbannade**: de går inte att ta av själv,
men den andra lyfter av dem om ni står bredvid varandra en stund.

Drycker dricks som man tar på något: dubbelklicka, dra till dockan eller
tryck Drick på telefonen. Läkedrycken ger ett liv, fackeloljan låter
facklan brinna längre, ugglebrygden låter dig se i mörkret, tystnadens
dryck gör dig svårare att se och höra, roten skyddar mot sporerna och
svampbrygden gör något man inte vet förrän man har druckit. Vandrarnas
skål dricker ni två ur, bredvid varandra.

Här och där står en spak, en klocka, en sluss, en eldskål, en brunn
eller en spegel. F vid den hjälper den andra långt bort, utan att hen vet
vem: ett galler nära hen går upp, hen hör klockan och vet var du är,
vattnet runt hen sjunker, hens fackla flammar upp, det du tog senast kommer
upp i hens ryggsäck, eller ni ritar av varandras kartor. Det sker en gång
vid varje, och krönikan berättar det i slutet.

När någon dör och den andra är nere lämnar lågan kroppen, och en
lågbärare bär bort den en bit. Så länge lågan brinner, fyra minuter, är
den döda ett irrbloss som går nära den levande, syns för henom och kan
visa vägen eller locka bort varelser. Den som fäller lågbäraren och bär
lågan tillbaka till kroppen väcker den döda med ett liv och en tänd
fackla; packningen ligger kvar där hen föll. Det går en gång per vandrare
och natt, och inte efter dånet.

AI-kamraten har en personlighet: den försiktiga vänder tidigt, den giriga
går långt efter guld, och den nyfikna letar efter dig och följer dina
spår. Spelledaren väljer den under AI-kamratens sätt på värdsidan, eller
låter slumpen välja, och den står bredvid AI:ns namn och klass i lobbyn.
AI:n läser dina tecken (Fara, Vänta, pilen och Hem), följer med en stund
när ni möts, och stannar ibland och lyssnar. Den dricker när den behöver,
trycker på spakarna och de andra delade sakerna den ser, och jagar
lågbäraren och bär lågan hem till dig om du dör. Två AI-vandrare som möts
går efter varandra, den ena först, och följer inte varandras spår medan
de nyss har setts.

När vandringen är slut står krönikan över spelarsidan: en karta med det
ni har utforskat och var sin väg i sin färg, med där ni möttes, där vägarna
korsades och där ni var närmast varandra; under den era höjdpunkter i
tidsordning, i var sin spalt med sina minikort; och sist hur det slutade.
Den finns kvar efter en omladdning, tills nästa vandring börjar.

Loggen berättar vad som hände, och ett spelkort visar vad det gjorde med
dig: det vänds upp till höger ovanför minikartan med en bild, en rubrik och
siffrorna, och glider undan efter några sekunder eller vid ett tryck. Kort
som kommer nära varandra hamnar i samma rad, det viktigaste först; på
telefonen står de andra som minikort, som visar sig stora vid ett tryck.
Mötet, döden, att komma upp, dånet, att gå upp tillsammans och gryningen
står stort mitt på kartan. Alla motiv syns på `kortbilder.html`, och all
dekor och inredning i 3D på `dekorbilder.html` (bredvid spelarsidan, inte
länkade).

### Två AI-vandrare

Välj **Två AI-vandrare** under Sällskap på värdsidan, eller starta med

```bash
./starta.sh -ai 2
```

Båda platserna är AI-vandrare, som utforskar djupet, tar facklor och
vänder hem i tid. Tryck Gå ner på värdsidan och sedan Titta vid en av
dem: spelarsidan öppnas som åskådare, med den vandrarens sikt, och kan
följa den andra. Den som öppnar spelarsidan medan de går följer dem av
sig själv, och den som stod i lobbyn tittar i stället. Väljer
spelledaren människor igen får de en plats. Det går både med den lokala
servern och med länken ([docs/sallskapet.md](docs/sallskapet.md)).

### Flaggor

- `-addr 0.0.0.0:8080` adress och port
- `-data data` mapp med datafilerna; de inbyggda används när en fil saknas
- `-klient klient/dist` mapp med den byggda klienten
- `-fro 0` frö för första vandringen (`0` är slumpat)
- `-min 2` så många som behövs för att båda ska vara redo, AI-kamraten
  inräknad; `-min 1` låter en människa gå ner ensam
- `-ai 0` så många AI-vandrare den här gången: `0`, `1` eller `2`, som
  Två människor, Med AI-kamraten och Två AI-vandrare under Sällskap
- `-sprak sv` språket: `sv` eller `en`
- `-installningar fil` var spelledarens inställningar sparas (standard
  `~/Library/Application Support/Ormdjupet/installningar.json`, tom för att
  inte spara)
- `-kontrollera` kontrollerar datafilerna och översättningen och avslutar
- `-oppna` öppnar värdsidan i webbläsaren
- `-karta karta.png` ritar djupet runt ingångarna för fröet (`-fro`) som
  en bild och avslutar; `-mote` väljer mötesläget (`sallan`, `ibland`,
  `ofta`) och `-rader` hur många chunkrader åt varje håll
- `-simulera 500` bygger djupet för så många frön från `-fro` och skriver
  hur långt det är mellan ingångarna, hur
  mycket som är golv och hur lång tid en chunk tar (se Simulera); med
  `-ai 2` spelar den i stället hela vandringar med två AI-vandrare
- `-avtryck fil` med `-simulera 1 -ai 2`: spelar bara mötesläget `-mote`
  och skriver ett avtryck av varje takt, för provet av samma frö
- `-provmote mote` eller `nara` ställer den andra vandraren nära den
  första när ni går ner, för mötesprovet (`provmote.go`)
- `-natt 2` nattens längd i minuter, för att prova dånet, ljusschaktet
  och gryningen (`0` för ingen gräns, som bara finns här och inte på
  värdsidan); med `-simulera` och `-ai 2` går
  vandringarna med en natt (`docs/natten.md`)

Sällskapet (`-ai`) och språket gäller bara den här gången när de anges som
flaggor; annars gäller det som är sparat från värdsidan.

## Spela från en länk

Ormdjupet spelas från <https://thohig.github.io/ormdjupet/>. Spelledaren
öppnar adressen på en dator, kopierar inbjudan under Bjud in och skickar
den till den andra, som öppnar länken på en dator, telefon eller platta.
Kvällen körs i spelledarens flik, **skalet**, i stället för på en server,
och den andra ansluter med WebRTC var hen än är. Med AI-kamraten under
Sällskap räcker det att spelledaren går in själv, och med
Två AI-vandrare tittar alla på.

Sidan byggs och läggs ut av GitHub Actions vid varje push till `main`
(`.github/workflows/sida.yml`), och `.github/workflows/kontroll.yml` kör
kontrollerna vid varje push och pull request. Inget byggt checkas in.

Samma sak går att prova lokalt:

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

### Simulera

För att se vad siffrorna i `data/djupet.json` ger, utan att spela:

```bash
go run . -karta karta.png -fro 4711
```

```bash
go run . -simulera 500 -fro 1 -mote ibland
```

Kartbilden har tre bildpunkter per ruta: golvet har temats färg,
trapporna är gula, en rasad, låst och gömd port brun, blå och lila,
facklorna gula kors, vägarna upp vita rutor med en ram, och rummen med en
roll har en ram i rollens färg. Simuleringen skriver också hur stor del
av chunkarna som är av varje tema, och hur många rum av varje roll och
chunks av varje variant det blir per frö.
Simuleringen bygger djupet för fröna i följd, så samma kommando ger samma
resultat.

För att se hur ofta två AI-vandrare möts, i varje mötesläge:

```bash
go run . -simulera 200 -ai 2 -fro 1
```

Den skriver hur många vandringar där de möttes och efter hur lång tid,
hur långt från ingången de kom, hur många väggfacklor de tog, hur många
som gick i mörker, hur länge vandringen varade, hur många som dog per
klass, hur mycket guld som kom upp, hur många tecken och facklor AI:n
lämnade och hur ofta den följde spår, och hur ofta de möts när AI:n inte
följer spår, och dödsfallen, guldet och hur långt de kom per
personlighet, hur nära två AI-vandrare kom varandra när de inte
möttes, varför AI:n vände hem (flykt, facklorna eller längst bort), och
hur många som kom halvvägs till den andras ingång, och de kortaste
vandringarna där de möttes och där de var nära utan att mötas, var de
gick upp och hur långt det var till den närmaste vägen upp när AI:n
vände, och hur många händelser som skedde och portar som öppnades. Med
`-natt 8` går vandringarna med en natt på åtta minuter, och den skriver
hur många som blev kvar, gick upp vid ljusschaktet och gick upp
tillsammans. Den skriver också hur många lågor som lämnade en död, hur
många som väcktes, och hur många delade händelser, skålar och hela
medaljonger det blev. `-personlighet forsiktig,girig` väljer personligheterna för
de två. Ändra siffrorna i `data/ai.json`, `data/djupet.json`,
`data/varelser.json`, `data/strid.json` och de andra, och kör igen.

### Kontrollerna

```bash
verktyg/kontroll.sh
```

Kör formateringen, go vet, testerna med race-detektorn, att grunden inte
vet något om spelet, att Ormdjupet är fristående, datafilerna, tsc och
Vite-bygget, textkontrollen och att alla textnycklar finns. Textkontrollen
prövar också varje text med `{n}` med n = 1 på båda språken, så att det
aldrig står ”1 rutor”. Kör det innan varje commit.

### Provspela med robotar

En robot ansluter som en människa över websocketen och trycker Redo, och
den på den första platsen tar båda ner. Nere går den åt slumpade håll och
till slumpade rutor, går en gång och kommer tillbaka med sin platsnyckel,
och går till sin ingång och upp efter drygt halva tiden. Den räknar
takterna och ser att pricken aldrig hoppar, att ett kort tryck ger högst
ett steg, och att den andra och
varelserna bara kommer när de syns. Den sätter och tar bort nålar och ser
att den bara får sina egna, ristar tecken, och ser att den andras
fotspår och tecken bara kommer där den ser eller har sett, och att ett
ljud genom väggen aldrig kommer från en ruta den ser. Den skriver allt den får till
en fil, och trasiga texter märks med `MISSTÄNKT`, fel som en ny plats
efter återkomsten, för få takter i sekunden eller en prick som hoppar med
`FEL`.

```bash
go run . -addr 127.0.0.1:8096 -installningar ""
```

och i en annan terminal:

```bash
node verktyg/provspelare.mjs 8096 Alva 25 provlogg.txt & node verktyg/provspelare.mjs 8096 Bertil 25 provlogg.txt & wait
```

`grep -E 'MISSTÄNKT|FEL|RESULTAT' provlogg.txt` visar vad de hittade.
Med `-sprak en` provar de de engelska texterna, och med `-ai 1` räcker en
robot; då går AI-kamraten upp när den själv vill.

### Webbläsarprovet

Robotarna ser bara det kvällen skickar. Det som går fel på sidorna, och
hela vägen genom skalet och länken, hittar webbläsarprovet:

```bash
node verktyg/webbprov.mjs webbprov sv
```

Det bygger sidan, lämnar ut den och spelar i Chromium med spelledaren på
en dator (1440 × 900, med dubbla bildpunkter) och den andra på en telefon (iPhone 13) som kommer
med länken över WebRTC. Under vägen provar det att spelledaren kommer
till skalet och värdsidan, att telefonen får en plats, Gå in själv, Redo
och "Båda är redo", Gå ner, att kartan ritas snett ovanifrån i hela
spelfönstret, att kolumnen står bredvid och att ikonerna syns, att gå med piltangenten på datorn och med ett tryck på
telefonen, att ett tryck på en mur går till golvet framför den, att det
okända är svart och att telefonen inte får
spelledaren förrän hen syns, att ta en fackla från väggen, att
hjärtana och guldet syns och ett slag med G mot en varelse som syns (en
observation när ingen gör det, som oftast vid ingången), minikartan,
att öppna pergamentet med K och ett tryck på minikartan, sätta en nål med
ett högerklick och stänga det med K och krysset, att öppna ryggsäcken med I
och dockan med P och knapparna och stänga dem, att säcken syns i
kolumnen utan att den rullas och att ett klick på något i den inte
bygger om den, att dra ut ryggsäcken ur kolumnen, knyta
ihop den till en liten säck med ett dubbelklick och öppna den igen, minimera
journalen, att det står kvar efter en omladdning och att Ställ tillbaka
ställer tillbaka det, journalen som ett ark på telefonen, att rista ett tecken med
R och med knappen, att ett spelkort vänds upp när telefonen tar en fackla
och försvinner vid ett tryck, krönikan i slutet på datorn och
telefonen och efter en omladdning, att byta
nivå med Z och knappen, hur lång tid en bildruta tar på telefonen (en
observation, eftersom Chromium ritar WebGL i programvara), att skalet kan laddas om mitt i
vandringen så att båda är kvar och takten fortsätter, att båda kan gå
till sin ingång och upp och tillbaka till lobbyn, att telefonen får
tillbaka sin plats när den laddar om, en andra vandring med en kort natt
(`prov_minuter` i `data/natten.json`) där bågen krymper, djupet dånar med
kortet, skakningen och ljusschaktet, spelledaren går upp vid schaktet och
telefonen blir kvar när det gryr, att `dekorbilder.html` ritar varje
sorts dekor, och Stäng kvällen. Det letar efter

- fel i skripten och i konsolen, alla varningar från three.js, och
  filer som inte går att hämta (utom ikonen, som sidorna inte har),
- trasiga texter på sidan (samma regler som robotarna) och `[nycklar]`
  som saknar text,
- delar av spelarsidan som ligger på varandra under vandringen (loggen,
  hjälptexten, knapparna, minikartan och de andra), och knapparna och
  minikartan i varje bild provet tar,
- och en sida som är bredare än skärmen.

Ett Nostr-relä som inte svarar står på en rad som börjar med `OBS`; det
räknas inte som ett fynd, men reläet bör bytas ut i `data/natet.json`.
Provet tar en bild av varje fas i båda webbläsarna och skriver allt till
`rapport.txt` i mappen (`webbprov/` om ingen anges; den checkas inte in).
Med `en` spelas det på engelska. Med en adress efter språket provas sidan
där i stället, till exempel på Pages:

```bash
node verktyg/webbprov.mjs webbprov sv https://thohig.github.io/ormdjupet/
```

Det slutar med 1 om något hittades och
tar runt en minut. Det kräver internet för reläerna, och Playwright
med Chromium:

```bash
cd klient && npm install && npx playwright install chromium
```

Kör det, och robotarna, efter en ändring i texterna, på sidorna eller i
grunden.

### Mötesprovet

Webbläsarprovets vandrare kommer aldrig nära varandra. Mötesprovet
startar i stället servern med `-provmote`, som ställer den andra
vandraren nära den första, bakom en mur, när de går ner. En dator och en
telefon spelar var sin vandrare, och inget hänger på slumpen:

- **mote:** den andra går fram till den första, och den första ger ett
  föremål och guld,
- **nara:** de går upp utan att någonsin se varandra,
- **viskning:** den andra dör när de går ner, och den första går dit och
  får hens viskning.

```bash
node verktyg/motesprov.mjs motesprov sv
```

Det provar att båda får det stora kortet vid mötet, att föremålet, guldet
och en fackla kommer fram, att viskningen kommer, och att krönikan säger att de möttes, vad som gavs och, när de
inte möttes, hur nära de var, på en dator och en telefon. Det letar
också efter fel i konsolen och trasiga texter, som webbläsarprovet.
Bilderna och `rapport.txt` hamnar i mappen, och med `en` provas de
engelska texterna. Det tar ungefär en minut.

### Provet av samma frö

Samma frö ska ge samma vandring i simuleringen, med den lokala servern och
i skalet. Provet spelar några frön med två AI-vandrare i simuleringen och
sedan i Chromium, med servern och i skalet med WebAssembly, och jämför ett
avtryck av varje takt (`avtryck.go`, `docs/samma-fro.md`):

```bash
node verktyg/froprov.mjs froprov 7 23 101
```

Vid den första takt som skiljer skriver det läget i båda. Natten är kort
och mötesläget Ofta, så det tar några minuter per frö. Kör det efter en
ändring i AI:n, varelserna, striden eller slumpen. `-avtryck fil` med
`-simulera 1 -ai 2` skriver simuleringens avtryck.

## Ändra innehåll

Allt innehåll ligger i `data/`, och översättningen i `data/en/` med samma
filnamn och bara texterna. Det som inte är översatt visas på svenska.
Programmet vägrar starta om en fil har ett felstavat fält, ett värde
utanför det tillåtna eller en översättning med en platshållare som den
svenska texten saknar.

En text med `{n}` som blir fel när talet är 1 får en egen text med `_en`
efter nyckeln, som `kronika_langst_en` (”Kom en ruta från ingången …”).
Sidorna och Go tar den när `{n}` är 1, och textkontrollen säger till när
en sådan saknas.

- `spelarsidan.json` och `vardsidan.json` sidornas texter
- `namn.json` förnamnen och tillnamnen som vandrarna får
- `takt.json` takterna i sekunden och hur många takter ett steg tar
- `djupet.json` djupet: chunkarnas storlek, portarna mellan dem, salarna
  och grottorna, ingångarnas avstånd och mötesläget, och temana: hur ofta
  de kommer efter avståndet från ingångarna, rummens former, dekoren,
  varelserna och temanas varianter, och vägarna upp
- `kartan.json` kartan snett ovanifrån: kamerans nivåer och tider,
  murarnas höjd, färgerna och mönstren för varje tema, dekorens färger,
  ljuset och gränsen för när den går lättare,
  och minikartan, pergamentet och nålarna
- `sikten.json` facklans tid och radier, hur långt väggfacklorna lyser,
  hur långt man högst ser och hur många facklor man bär
- `kronikan.json` krönikan: hur många höjdpunkter, vilka sorter som
  alltid och aldrig är med, och hur nära ”nästan möttes” är
- `ai.json` AI-kamraten: personligheterna med sina siffror och klasser,
  hur länge den står still och när den tar en väggfackla
- `klasser.json` de tre klasserna: liv, kraft, försvar, slagets tid och
  förmågorna
- `varelser.json` varelserna: hur många per chunk, värdena, fart, syn,
  hur de jagar och vandrar, och var de finns
- `strid.json` träffchansen, mörkrets övertag, vilan och liven
- `skatter.json` kistorna: hur ofta, hur mycket guld och hur länge de tar
  att öppna
- `fallor.json` fällorna: hur många, vad de gör och hur gömda de är
- `foremal.json` föremålen: tyngdgränsen, hur ofta en kista har ett,
  hur länge den andra ska stå bredvid för att lyfta en förbannelse, och
  för vart och ett platsen på kroppen, tyngden, var det hittas, temana
  där det är vanligare och värdena, och det som vänder, är förbannat
  eller är en dryck; varelsernas chans att tappa ett står i
  `varelser.json`
- `platser.json` landmärkena: hur ofta de kommer, och för var och en
  namnet, temana, avståndet och ritningen
- `rummen.json` rumsrollerna: hur ofta de kommer i varje tema, hur stort
  rummet ska vara, inredningen och reglerna
- `handelser.json` händelserna: hur ofta, sorten, temana, radien, ljudet
  och texten för var och en, och för de delade verkan, saken som står i
  djupet, motivet och raden den andra får
- `vackelsen.json` väckelsen: hur länge lågan brinner, hur långt bort
  lågbäraren dyker upp, hur långt irrblosset får gå och ser, och hur ofta
  det lockar en varelse
- `natten.json` natten: längderna att välja mellan, dånet, ljusschaktet
  och hur nära i tid man går upp tillsammans
- `stamningen.json` stämningen: introts stycken, raderna från djupet och
  hur ofta de kommer i spelledarens loggbok
- `spelkort.json` spelkorten: ordningen, hur länge de står, motiven som
  finns och korten som inte kommer från en varelse, fälla eller klass
  (rubrikerna står i `spelarsidan.json` som `kort_<id>`)
- `sparen.json` spåren: fotspårens tid, hur länge en uppsatt fackla
  brinner, tecknen, ljudens räckvidd och vila tillsammans
- `natet.json` Nostr-reläerna; byt ut ett som slutar svara

## Struktur

- `grund/` grunden i Go, som inte vet något om spelet: kvällen med
  platserna och platsnyckeln, takten med önskemålen (`takt.go`), AI som
  tar över, pausen, åskådare, fröet med en slump per del av världen,
  simuleringen, datafilerna med språk,
  inställningarna, ögonblicksbilden och den lokala servern med
  websocketen
- `main.go` den lokala servern och flaggorna
- `lobby.go` lobbyn, Ormdjupet ovanpå grunden
- `kartan.go` kontrollen av `data/kartan.json`
- `djupet.go` generatorn: chunkarna, portarna, salarna, grottorna, facklorna,
  ingångarna och de stängda portarna, med `kartbild.go` (`-karta`) och
  `djupsimulering.go` (`-simulera`)
- `teman.go` temana: trakterna, rumsformerna, dekoren, varianterna och
  raden i loggen när man kommer in i ett nytt tema eller en ny variant
- `rummen.go` rumsrollerna: lottningen, inredningen och reglerna
- `handelser.go` händelserna: punkterna, när de sker och vad de gör
- `uppgangar.go` vägarna upp: lottningen, att gå upp och pilen hem
- `natten.go` natten: raderna, dånet, ljusschaktet, gryningen och AI:n på
  natten
- `platser.go` landmärkena: lottningen, ritningarna som läggs in i
  chunken, raden i loggen och AI:n som väntar vid dem
- `terrang.go` terrängen: tjärnarna med grunt och djupt vatten, och
  klyftorna, sprickorna med broar och schakten
- `vandring.go` vandringen i djupet: önskemålen, stegen, vägen runt
  väggarna, facklan, att gå upp och AI:n som utforskar, och `taktslump`,
  slumpen som AI:n, varelserna, striden och natten drar ur: en egen per
  takt och per plats eller varelse, så att samma frö ger samma vandring
- `sikt.go` sikten: skuggkastningen, väggfacklornas ljus, det man ser och
  det man har sett
- `sparen.go` spåren av den andra: fotspåren, de uppsatta facklorna,
  tecknen, de lämnade facklorna, ljuden, mötet, avritningen, viskningen
  och AI:ns spår
- `spelkort.go` spelkorten: vad som ger ett kort, och kontrollen av
  motiven
- `kronika.go` krönikan: vägarna, höjdpunkterna, mötet, korsningen och
  närmast, och det båda har utforskat
- `stamningen.go` stämningen: raderna från djupet i spelledarens loggbok
- `ai.go` AI-kamratens personligheter, tecknen den läser, mötet och det
  som gör den till en person
- `pergamentet.go` det kartorna behöver av kvällen: nålarna, var man
  senast såg den andra och de utforskade chunkarna efter en omladdning
- `klasser.go`, `varelser.go`, `strid.go`, `skatter.go`, `fallor.go` och `foremal.go`
  klasserna, varelserna, striden och döden, kistorna och guldet,
  fällorna, och föremålen, ryggsäcken och tyngden, `dockan.go` det man
  har på sig och `gavor.go` gåvorna
- `drycker.go` dryckerna och det de verkar, och `verkan.go` föremålens
  egna regler: det som vänder, förbannelserna, splittret, kroken och
  dyrkarna
- `delade.go` de delade händelserna, och `vackelsen.go` lågan,
  lågbäraren, irrblosset och väckelsen
- `vandringssimulering.go` simuleringen av vandringar (`-simulera -ai 2`),
  och `avtryck.go` avtrycken av varje takt (`-avtryck`,
  `/spelledare/avtryck`) för provet av samma frö
- `vard.go` värdsidans adresser
- `data.go`, `namn.go`, `installningar.go` datafilerna, namnen och
  spelledarens inställningar
- `klient/` klienten i TypeScript, byggd med Vite till `klient/dist/`
  (checkas inte in)
  - `klient/src/grund/` grunden i TypeScript: texterna, vägen till
    kvällen, skalet, workern, WebRTC, ljudet, och kameran och stilen för
    kartan som kommer
  - `index.html` och `src/spelarsida.ts` spelarsidan, `src/karta3d.ts`
    kartan snett ovanifrån med `src/modeller.ts` (figurerna) och
    `src/dekor.ts` (dekoren),
    `src/minne.ts` det man ser och har sett, `src/minikartan.ts` och
    `src/pergamentet.ts` minikartan och pergamentet, `src/ljuden.ts` ljuden
    genom väggarna, `src/kronikan.ts` krönikan, `src/ryggsacken.ts`
    ryggsäcken och kistans fönster, `src/dockan.ts` dockan, `src/lobbyscen.ts` lobbyn som trappans topp, `src/spelkort.ts` och `src/kortbilder.ts`
    spelkorten
    och deras motiv (alla syns på `kortbilder.html`), `dekorbilder.html`
    och `src/dekorbildsida.ts` all dekor och inredning i 3D, och
    `src/platt.ts` den platta kartan utan WebGL
  - `vardsida.html` och `src/vardsida.ts` värdsidan, med facklan i
    hörnet, facklorna vid platserna och ljudet i `src/stamning.ts`
- `wasm.go` Ormdjupet i skalet, byggt till WebAssembly
  - `grund/wasm/` bryggan mellan workern och kvällen
  - `klient/skal.html` och `src/skal.ts` skalet
- `.github/workflows/` kontrollerna och sidan på GitHub Pages
- `verktyg/` kontrollerna, robotarna, textkontrollen, webbläsarprovet
  (`webbprov.mjs`), mötesprovet (`motesprov.mjs`), provet av samma frö (`froprov.mjs`),
  `bygg-sida.sh` och
  `servera.sh`
- `docs/` förslaget, planerna och ändringarna
- `LICENSE` och `LICENSES/` licenserna

## Licens

MIT, se [LICENSE](LICENSE). Licenserna för det som byggs in står i
[LICENSES/](LICENSES/README.md).
