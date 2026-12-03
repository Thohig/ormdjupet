# Förslag: färre prov

Användaren bad 2026-12-02 om en analys av hur mycket tid det sparar att
ta bort engelskan och mobilversionen, och om förslag på hur proven kan
bli färre under utvecklingen. Inget här är bestämt.

## Tiden för proven

Uppmätt på spelledarens dator samma dag, utan något annat som körde:

| Prov | Tid | När det körs enligt CLAUDE.md |
| --- | --- | --- |
| `verktyg/kontroll.sh` | några sekunder, en halv minut utan cache | före varje commit |
| Robotarna | 21 sekunder | efter texter, sidorna, grunden |
| Webbläsarprovet | 4–4,5 minuter | efter texter, sidorna, grunden |
| Mötesprovet | 50 sekunder | efter mötet, gåvorna, krönikan |
| Provet av samma frö | 8,4 minuter | efter AI:n, varelserna, striden, slumpen |

## Det engelskan och mobilversionen sparar

**Per omgång av proven:**

- **Webbläsarprovet** kördes två gånger, på svenska och engelska. Nu en
  gång: drygt **4 minuter** sparade varje gång sidorna eller texterna
  ändras.
- **Robotarna** och **mötesprovet** på engelska: **20 sekunder** och
  **50 sekunder** till.
- Det blir ungefär **5–6 minuter** per ändring som rör sidorna, av
  ungefär 10–11. Ett steg som rör både sidorna och AI:n gick från
  ungefär 20 minuter till ungefär 14.

**Utanför proven**, och troligen mer än tiden ovan:

- Varje ny eller ändrad text skrevs två gånger, och testet stoppade en
  commit tills den var översatt.
- Telefonen gav egna fel som datorn aldrig fick: Safari som släpper ett
  klick, minikartan och arken, skärmen som inte räckte. Flera av
  provspelen handlade mest om telefonen.
- Ett fynd på det ena språket men inte det andra fick utredas, som
  facklan på engelska som var provet självt.

Det som inte blir kortare: provet av samma frö är lika långt (8,4
minuter), och webbläsarprovet är nästan lika långt med två datorer,
eftersom det mesta av tiden är att vandra och vänta på takten.

## Förslag

Förslagen står med det viktigaste först. Varje förslag går att ta för sig.

1. **De långa proven före en push, inte efter varje steg.** En push är
   det som syns utåt (Pages), och CI kör redan `kontroll.sh` vid varje
   push. Under ett steg räcker `kontroll.sh` och det prov som hör till det
   man ändrade; webbläsarprovet och provet av samma frö körs en gång när
   stegen ska ut. Sparar oftast mest.

2. **Ett skript som säger vilka prov som behövs.** `verktyg/vilka-prov.sh`
   läser `git diff` och säger till exempel "webbläsarprovet: klient/
   ändrad" eller "provet av samma frö: ai.go ändrad". Då körs inget i
   onödan, och inget glöms. Det är reglerna i CLAUDE.md, gjorda till
   kod.

3. **Provet av samma frö med ett frö under arbetet, tre före en push.**
   Ett frö tar ungefär tre minuter och hittar nästan alltid samma sak som
   tre. Sparar drygt 5 minuter varje gång AI:n eller striden ändras.

4. **Robotarna ur de vanliga proven.** Webbläsarprovet går hela vägen
   genom skalet och länken och ser det robotarna ser, och mer. Robotarna
   får stå kvar för det de är bäst på: många vandringar efter varandra
   och takterna i sekunden. Sparar 20 sekunder och ett steg att komma
   ihåg.

5. **Inga prov samtidigt.** Tre sessioner som provade på en gång gav fynd
   som inte var fel, och det tog längre tid att utreda dem än att köra
   proven efter varandra. Bygg gärna parallellt, men prova ett i taget.

6. **De tunga proven i CI på natten** (som i ideer.md, En server).
   Webbläsarprovet och provet av samma frö kör i GitHub Actions en gång
   per natt på `main`, och ett fynd blir ett ärende. Då behöver de inte
   köras lokalt alls för små ändringar.

7. **Mindre i webbläsarprovet.** Det provar mycket som sällan ändras:
   `dekorbilder.html`, att dra fönstren, nätterna med dånet och
   gryningen. Det kan delas i ett **kort** prov (vägen genom skalet,
   länken, att gå ner och upp, 1–2 minuter) och ett **långt** som körs
   före en push eller på natten.

## Min rekommendation

1, 2 och 5 direkt: de kostar nästan inget och sparar mest. 3 och 4 när
de första har provats. 6 och 7 är större och får en egen plan om de
behövs.

## Avgjort

Användaren valde 1, 2 och 5 samma dag. CLAUDE.md säger nu att de långa
proven körs före en push och ett i taget, och `verktyg/vilka-prov.sh`
säger vilka det som inte är pushat behöver: robotarna och
webbläsarprovet för klienten, grunden, sidornas texter och sidornas Go,
mötesprovet för mötet, gåvorna, krönikan, spåren, nära varandra och det
som kräver två, och provet av samma frö för filerna som drar ur
taktslumpen, takten och fröet. 3, 4, 6 och 7 står kvar som förslag.

## Efter spelet för en

Med spelet för en ([ensam.md](ensam.md), 2026-12-03) är mötesprovet,
provet av samma frö och robotarna borta, och webbläsarprovet är omskrivet
för en spelare och tar ungefär tre minuter. `vilka-prov.sh` säger bara om
webbläsarprovet behövs. Förslagen som inte valdes (proven i CI varje
natt, ett kort och ett långt webbläsarprov och provet av samma frö) är
strukna ur [ideer.md](ideer.md) (användaren 2026-12-03).
