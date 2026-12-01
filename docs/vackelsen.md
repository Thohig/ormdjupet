# Väckelsen

Idén ur [ideer.md](ideer.md): den levande kan väcka den döda. Användaren
bad om att få den byggd 2026-12-01 och sa åt mig att avgöra frågorna
själv; de står under Avgjort. Siffrorna ligger i `data/vackelsen.json`.

## Lågan

När en vandrare dör, och den andra är nere och lever, lämnar **lågan**
kroppen. En **lågbärare** (en varelse ur `data/varelser.json` som aldrig
läggs ut av generatorn) dyker upp åtta till fjorton steg bort, med lågan.
Den jagar inte själv, men slår tillbaka. Lågan brinner i fyra minuter
(`laga_sekunder`) från döden; sedan slocknar den, och den döda är död.

Fäller man lågbäraren tappar den lågan, ett föremål som man tar som de
andra. Bär man lågan till den döda, inom en ruta från där hen föll,
vaknar hen med ett liv och en tänd fackla. Packningen ligger kvar i
högen, och det man bar får man hämta.

Det går en gång per vandrare och natt, inte efter dånet, och inte i
Ensam, där ingen kan väcka en.

## Irrblosset

Medan lågan brinner är den döda ett **irrbloss**. Det går som en
vandrare men genom ingenting som lever, högst tolv rutor från den
levande (`irrbloss_radie`), och ser tre rutor runt sig. Den levande ser
alltid irrblosset, så det kan visa vägen till lågbäraren. Varelser som
ser irrblosset följer ibland efter det, så det kan locka bort dem.

Kroppen ligger kvar där hen föll, och viskningen kommer därifrån.

## Korten och krönikan

- **Lågan** för båda: den döda får veta att lågan bärs bort, och den
  levande att den kan fällas och bäras tillbaka.
- **Väckt** står stort för båda.
- Krönikan säger var: ”Hjalmar väckte Ingrid”.

## AI:n

Den levande AI:n anfaller en lågbärare den ser, om den har mer än ett
liv, och bär lågan till kroppen före allt annat. Den döda AI:n håller sig
nära den levande och går mot lågbäraren när den ser den.

## Avgjort

1. **En egen varelse** i stället för att en vanlig tar lågan. Då vet
   alla vilken som ska fällas, och den finns alltid.
2. **Tillbaka till kroppen**, inte till en eldskål. Det blir en väg dit
   och tillbaka.
3. **Provläget**: väckelsen fungerar också med två AI-vandrare.
4. **Ingen väckelse efter dånet**, så att natten inte blir längre.
