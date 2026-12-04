# Trapporna ner

Användaren bad 2026-12-03 om punkt 1–3 i [todo.md](todo.md), "lös problem
själv": siffrorna som bara är mätta, trappan som syns dåligt under
figuren och trapporna som är svåra att hitta ([provspelet-4.md](provspelet-4.md),
fynd 1). Planen skrevs och byggdes i samma steg.

## A. En trappa i varje kvarter

Nu lottar varje chunk för sig om den har en trappa ner (`ner_chans`), så
att den närmaste kan ligga långt bort. I stället delas varje nivå i
**kvarter** av `kvarter` × `kvarter` chunks (`data/djupet.json`), och i
varje kvarter står **en** trappa ner, i en chunk som fröet lottar. Så är
en trappa aldrig mer än ett kvarter bort.

- En trappa ner står bara i en chunk där chunkens x plus nivån är jämnt.
  Trappan upp står rakt under en trappa ner på nivån ovanför, alltså där x
  plus nivån är udda, så de två hamnar aldrig i samma chunk. Det gör
  också att ingen trappa behöver fråga nivån ovanför, vilket annars blev
  en lång kedja av frågor nivå för nivå.
- Som förut: ingen trappa ner på den nedersta nivån, nära ingången överst
  (`Avstand` under 2) eller i en ingång. Ett kvarter där ingen chunk går
  får ingen trappa.
- `ner_chans` tas bort.

## B. Det kalla draget

När vandraren kommer inom `drag` chunks från en trappa ner hen inte har
sett, säger journalen det en gång för den trappan: "Ett kallt drag kommer
underifrån, från öster." Bara ett drag i taget, från den närmaste:
nästa känns först när man har sett den trappan eller gått ifrån den.
Riktningen är ett av åtta väderstreck från
vandraren till trappan, med texterna i `data/spelarsidan.json`. Dragen hen
har känt sparas i vandraren (`Drag`) och i bilden.

## C. Trappan under figuren

Runt hålet ritas en svag, kall ring på golvet som syns utanför figuren.
Det man står på syns då också när figuren täcker själva hålet. (Ett
mörker som steg ur hålet provades, men det gjorde figuren mörk.)

## D. Provspelet ner

Provspelaren (ett skript i sessionen) följer draget och går ner så snart
den har varit en stund på nivån. Med en längre natt ska den komma flera
nivåer ner med varje klass. Det som visar sig fel justeras i `data/`:
nivåernas avstånd, varelserna och natten.

## Hur det blev

A, B och C är byggda 2026-12-03, med testerna `TestKvarteren`,
`TestDraget` och `TestVaderstreck`. Med `kvarter` 4 och `drag` 3 ligger
den närmaste trappan ner 1,5–2,2 chunks från där man kommer in
(`-simulera`, 20 frön).

Det första provspelet med Legoknekten kände tre drag åt olika håll i
samma ögonblick, så nu känns bara ett i taget. Provspelen avbröts sedan
av användaren, när spelet skulle få en enda vandrare
([en-vandrare.md](en-vandrare.md)). D gjordes med vandraren: med frö 11
kom provspelaren ner till nivå 2 efter fyra minuter, och den närmaste
trappan ligger 30–40 sekunders gång från ingången i åtta frön.

## Senare

Med nivåernas storlek ([storleken.md](storleken.md), 2026-12-04) har
varje nivå en ram. Kvarteren gäller som förut, men bara de som ramen rör
vid får en trappa, en trappa ner står bara där chunken under ligger
innanför nivån under, och varje nivå har minst två (`minst_ner`).
