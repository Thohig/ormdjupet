# Att göra

Lösa trådar i det som redan är byggt, sett under bygget och i proven. Det
som är nya idéer står i [ideer.md](ideer.md). Det viktigaste först.

Trådarna från 2026-11-29 och 2026-11-30 är rättade
([losa-tradar-2.md](losa-tradar-2.md)), och så är felen från det andra
provspelet ([provspelet-2.md](provspelet-2.md)), som också har förslag
till senare.

Simuleringen och en vandring i webbläsaren med samma frö är jämförda
takt för takt och ger samma vandring ([samma-fro.md](samma-fro.md),
2026-12-01).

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

2. **Webbläsarprovet vid ljusschaktet.** Ibland stannar
   `verktyg/webbprov.mjs` när spelledaren ska gå upp vid ljusschaktet:
   Gå upp syntes, men var dold igen när provet tryckte (2026-12-01,
   en gång av tre). Provet borde önska `upp` direkt, eller vänta på att
   knappen syns precis innan det trycker.
