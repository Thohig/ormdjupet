# Plan: lobbyn som trappans topp

Användaren bad om lobbyn i 3D 2026-11-30, efter stämningen
([stamningen.md](stamningen.md)), där den stod som en idé till senare,
och sa ja till alla förslagen samma dag. Allt är byggt (Byggt, sist).
Scenen med två vandrare ersattes 2026-12-03 av trappans topp för en
vandrare, med lagren, glimtarna och försmaken
([introscenen.md](introscenen.md)).

I dag är lobbyn ett formulär: prickarna med namnen, klasskorten och Redo.
Den här planen ställer de två vandrarna **överst i trappan** ner i djupet,
i 3D, med sina facklor, så att lobbyn är det första ögonblicket av
vandringen och inte en sida före den. Formuläret finns kvar ovanpå, och
när WebGL saknas är lobbyn som i dag.

## 1. Scenen

En liten scen i three.js (`klient/src/lobbyscen.ts`), som använder
figurerna i `klient/src/modeller.ts` och stilen i
`klient/src/grund/stil.ts` men inget av kartan:

- **Trappans topp:** ett litet rum av murverk, med en trappa som går ner i
  mörkret framför vandrarna och en svag dager uppifrån bakom dem.
- **De två vandrarna** står vid trappans kant, var och en i sin färg och i
  klassen den har valt (eller i den vanliga huvan innan dess), med sitt
  namn under. AI-kamraten står där också, med sin personlighet.
- **Facklorna** säger läget, som korten på värdsidan: den som är redo har
  tänd fackla, den som väntar har en som osar, och den som är borta står i
  mörker.
- **Mörkret** nedanför trappan, med damm i luften och skenet från
  facklorna på stenen. Kameran står snett bakom och ovanför och rör sig
  sakta.

## 2. Sidan

- **På datorn** fyller scenen fönstret, och klasskorten, Redo och raden om
  läget står ovanpå i nedre delen, som kartan med knapparna under
  vandringen.
- **På telefonen** står scenen överst och korten under (fråga 1).
- **Att välja klass** byter figuren direkt, för båda, och den andra ser
  det.
- **Gå ner:** de två vänder sig mot trappan och går ner i mörkret, och
  sedan kommer nedstigningen som i dag (fråga 3).
- **Ljudet:** svag vind uppifrån och droppar nerifrån, när ljudet har
  startat (fråga 4).
- Scenen ritas bara medan lobbyn syns, och stannar när fliken är dold.

## 3. Det som behövs

- `lobbyscen.ts`: scenen, figurerna, facklorna och kameran.
- `spelarsida.ts`: scenen i lobbyn, med läget från vyn som redan finns
  (platserna, klasserna, vilka som är redo och personligheterna), och
  övergången till nedstigningen.
- `stil.css`: lobbyn ovanpå scenen, på datorn och på telefonen.
- `data/kartan.json` eller en ny del i den: scenens färger och ljus, så
  att de går att ändra utan att röra koden.
- Inga nya texter behövs; det som står i lobbyn i dag står kvar.

## Prova

- Webbläsarprovet: lobbyn med scenen på datorn och telefonen, att
  figurerna byter klass och att facklorna tänds när någon är redo, och
  bilder av det; och att lobbyn fungerar som förut utan WebGL.
- Hur lång tid en bildruta tar i lobbyn på telefonen.
- Robotarna, som inte ser scenen men lobbyn.

En commit för scenen och en för övergången till nedstigningen.

## Frågor

Besvarade av användaren 2026-11-30: ja till alla förslagen.

1. **Hur stor ska scenen vara?** *Förslag:* hela fönstret på datorn, med
   lobbyn ovanpå nedtill; på telefonen överst och korten under.
2. **Ska man se den andras val direkt?** *Förslag:* ja, figuren byter
   klass och facklan tänds när den andra väljer och trycker Redo.
3. **Övergången:** ska vandrarna gå ner för trappan innan nedstigningen
   börjar? *Förslag:* ja, ett par sekunder, och sedan nedstigningen som
   i dag.
4. **Ljudet i lobbyn:** *Förslag:* svag vind och droppar, efter
   ljudinställningen.
5. **Värdsidan:** ska den få samma scen? *Förslag:* nej, värdsidan har
   sin fackla och sina kort; scenen hör till spelarna.

## Byggt

Allt är byggt 2026-11-30 (`klient/src/lobbyscen.ts`), med de här
ändringarna:

- **Kameran** står nedanför i trappan och tittar upp mot vandrarna, som
  står på avsatsen överst med muren bakom sig och trappan framför. Den
  rör sig sakta.
- **Datorn:** på en bred skärm (från 1100 punkter) står lobbyn som en
  spalt till höger, och scenen skjuts åt vänster så att vandrarna står
  fria bredvid den. Mellan 800 och 1100 punkter står lobbyn i nedre
  halvan, ovanpå scenen. Lobbyn var för hög för att få plats nedtill
  utan att täcka vandrarna när man scrollar.
- **Telefonen:** scenen står överst, 42 % av höjden, och lobbyn under.
- **Facklan** är ett skaft med en låga i vänster hand och ett riktigt
  ljus. Den som osar har en liten glöd och rök som stiger.
- **Gå ner:** vandrarna går ner för trappan på 1,8 sekunder medan scenen
  ligger över allt och tonar bort, och sedan kommer nedstigningen.
- **Ljudet** är en droppe då och då och ett svagt drag uppifrån, efter
  ljudinställningen.
- **Färgerna och ljuset** står i `data/kartan.json` under `lobbyn`.
- **Webbläsarprovet** ser båda vandrarna i sin klass med tända facklor
  hos båda, tar bilden ”trappan”, och mäter en bildruta där (33 ms).
  Att lobbyn är som förut utan WebGL provas inte; då skapas ingen scen.
- **Mötesprovet** fick en rättelse på vägen: den andras ingång är nu den
  ruta bredvid den första som den når utan att gå förbi, eftersom två som
  möts i en gång byter plats och då inte står på sina ingångar.
