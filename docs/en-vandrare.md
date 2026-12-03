# En vandrare

Användaren valde 2026-12-03 förslag B: spelet får **en vandrare utan
klass**, med det bästa från de tre klasserna. Det ersätter "tre
genomtänkta klasser hellre än många oklara" (2026-11-29) i `CLAUDE.md`.
De tre klasserna och [tjuven.md](tjuven.md) står kvar i `docs/` som
historia.

## Vandraren

Vandraren har ingen klass och inget val i lobbyn. Hen är:

- **lika stark som Legoknekten**, så att striden mot varelserna håller som
  den är vägd: liv 1 extra, kraft 3, försvar 2 och ett slag på 0,9
  sekunder, men utan Legoknektens straff på guldet,
- **lika tyst som Tjuven**: hen **smyger** (varelserna ser henom på
  närmare håll, `syn_mot`) och gör ett **hugg i ryggen** (`ryggstot`) mot
  en varelse som inte jagar henom. Det är det som ger spelet sin ton: att
  gå tyst förbi i mörkret eller slå först. Smygandet blir lite svagare än
  Tjuvens, eftersom vandraren också står emot bättre. Tjuvens
  **undanflykt**, att ser gömda fällor och snabbare kistor tas bort; det
  var Tjuvens sätt att klara sig med lite kraft.
- **Magikerns slag på avstånd** blir ett föremål: **trollstaven**. Den
  sitter i höger hand, så att facklan står kvar, och den som har den på
  sig slår en varelse som syns inom några rutor. Utan stav slår man i
  närstrid. Staven hittas i kistorna och hos varelserna, oftare längre
  ner.

Siffrorna är ett första förslag. `-strid` mäter vandraren mot varje
varelse, med och utan staven, och de justeras i `data/` tills vandraren
vinner ungefär som Legoknekten gjorde.

## Stegen

1. **Datan och reglerna.** `data/klasser.json` får en enda klass,
   `vandraren`, med värdena ovan; mekaniken i `klasser.go` står kvar, så
   att vandrarens värden ligger i `data/` som förut. Striden på avstånd
   gäller den som har räckvidd från något hen har på sig, inte bara den
   med en klass som har det (`strid.go`). Trollstaven flyttas till höger
   hand och får räckvidd 4. Föremålens **straff** för klasser tas bort
   (`foremal.json`, `foremal.go`, `dockan.go`), liksom `narstrid`,
   `undanflykt`, `ser_fallor` och `kisttid` om inget annat använder dem.
   Den som har en bild från förut med en klass som inte finns längre får
   vandraren.
2. **Lobbyn och figuren.** Klasskorten, Välj klass och texten om att välja
   först försvinner; lobbyn är texten, **Gå ner**, Berätta igen och de
   bästa vandringarna. Vandraren har en figur i 3D (`modeller.ts`,
   `lobbyscen.ts`): Tjuvens kappa och huva, eftersom smygandet är kärnan,
   med Legoknektens sköld på ryggen. Klassernas motiv i
   `data/spelkort.json` och `kortbilder.ts` tas bort, och vandraren får
   ett eget.
3. **Texterna.** Hjälpen, dockan, krönikan och de bästa vandringarna
   nämner ingen klass. Texterna om klasserna i `data/spelarsidan.json`
   tas bort.
4. **Mätningen.** `-strid` mäter vandraren, med och utan staven, och
   `-simulera` nivåerna. Siffrorna justeras, och ett provspel med
   provspelaren går ner genom nivåerna.
5. **Dokumenten.** `CLAUDE.md` (Arbetssätt och Ord), README och
   `todo.md`. Webbläsarprovet väljer ingen klass.

Stegen byggs i den ordningen, med en commit för varje, och provas med
kontrollen. Webbläsarprovet körs före en push.

## Frågor

1. **Figuren:** Tjuvens kappa och huva med en sköld på ryggen, eller en
   egen figur?
2. **Smygandet:** lite svagare än Tjuvens (`syn_mot` −2 i stället för
   −3), eller lika starkt?
3. **Namnet:** vandraren har ett namn som slumpas (som "Jorun Lättfot");
   ska det stå kvar, eller heter hen bara vandraren?
