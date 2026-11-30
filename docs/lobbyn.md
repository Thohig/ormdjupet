# Plan: lobbyn som trappans topp

Användaren bad om lobbyn i 3D 2026-11-30, efter stämningen
([stamningen.md](stamningen.md)), där den stod som en idé till senare.
Inget är byggt än.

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
