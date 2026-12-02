# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven. Det
som är nya idéer står i [ideer.md](ideer.md). Det viktigaste först.

Trådarna från 2026-11-29 och 2026-11-30 är rättade
([losa-tradar-2.md](losa-tradar-2.md)), och så är felen från det andra
provspelet ([provspelet-2.md](provspelet-2.md)), som också har förslag
till senare. Felen från det tredje provspelet är också rättade
([provspelet-3.md](provspelet-3.md), 2026-12-02); det som blev kvar står
nedan.

Simuleringen och en vandring i webbläsaren med samma frö är jämförda
takt för takt och ger samma vandring ([samma-fro.md](samma-fro.md),
2026-12-01).

1. **Den andra efter omladdningen av skalet** (2026-12-02): steg 2 och
   steg 0 såg att telefonen, nu den andra datorn, inte kom tillbaka i webbläsarprovet, men
   medan tre sessioner provade samtidigt. Utan last gick webbläsarprovet
   igenom tre gånger efter ihopslagningen; kom det tillbaka, jämför med
   `main`.
1. **Den egna omladdningen i journalen.** När man laddar om sidan står
   ”… har gått” och ”… är tillbaka” om en själv i journalen, och efter
   några omladdningar är det bara det som syns. Raderna behövs för den
   andra, men kanske inte för en själv (provspelet 2026-12-02).
1. **AI-kamraten som dör tidigt.** I ett provspel ensam dog Magikern, den
   nyfikna, redan efter fyra minuter. Det kan vara fröet, men det är värt
   att mäta med `-simulera` hur tidigt AI:n dör med varje klass.
1. **Dånet och gryningen i provet av samma frö.** Vandringarna i
   `verktyg/froprov.mjs` var korta, eftersom AI-vandrarna gick upp
   innan natten tog slut, så dånet, ljusschaktet och gryningen är inte
   jämförda takt för takt. Provet behöver frön där någon är kvar när det
   gryr, som simuleringen kan leta upp.

2. **Webbläsarprovet hinner inte till ljusschaktet.** Schaktet öppnas
   mitt på vägen mellan de två, och spelledaren har bara den sista
   tredjedelen av den korta natten, 40 sekunder, att gå dit. I tre
   körningar av sex 2026-12-02 dog hen på vägen eller hann inte fram, och
   provet hittade fem fynd efter det ([provspelet-3.md](provspelet-3.md)).
   Spelledaren kunde gå mot telefonen redan från början, så att hen står
   nära mitten när det dånar.
2. **Tjuven dör oftast.** `-simulera 60 -ai 2` från fröet 1000 2026-12-02:
   i Sällan dog Tjuven 11 av 45, Magikern 6 av 42 och Legoknekten 2 av 33;
   i Ibland 6 av 45, 5 av 42 och 0 av 33. Åtta av 120 AI-vandrare bar för
   mycket i slutet, och skålen dracks aldrig. Det hör ihop med
   AI-kamraten som dör tidigt ovan.
2. **Reläet `wss://nos.lol/`** svarade inte i de flesta körningarna av
   webbläsarprovet 2026-12-02, och en gång kom takten inte igång på
   telefonen efter att spelledaren laddade om. Det bör bytas i
   `data/natet.json`.
2. **Webbläsarprovet vid ljusschaktet.** Ibland stannar
   `verktyg/webbprov.mjs` när spelledaren ska gå upp vid ljusschaktet:
   Gå upp syntes, men var dold igen när provet tryckte (2026-12-01,
   en gång av tre). Provet borde önska `upp` direkt, eller vänta på att
   knappen syns precis innan det trycker.
