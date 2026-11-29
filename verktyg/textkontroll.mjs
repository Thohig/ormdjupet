// Textkontroll: regler som letar efter texter som ser trasiga ut, till
// exempel en {platshållare} kvar, "1 rundor", "1 rounds" eller svenska ord
// i en engelsk kväll. Provspelarna (provspelare.mjs)
// använder den, och textkontroll.prov.mjs provar reglerna.
//
//   import { kontrollera, texterI } from "./textkontroll.mjs";
//   kontrollera("AI:n tar över efter 1 rundor.", "sv")  // ["1 med plural"]
//
// Reglerna ska hellre missa ett fel än märka för mycket: en rad som märks
// läses av en människa, och för många märkta rader gör att ingen läser dem.

// Tecken och ord som inte ska stå kvar i en färdig text, på alla språk.
const allmanna = [
  [/[{}]/, "platshållare kvar"],
  [/undefined|<nil>|%!|\bNaN\b|\bnull\b|\[object/, "värde saknas"],
  [/\S {2,}\S/, "dubbla mellanslag"],
  [/(^|[^.])\.\.(?!\.)/, "två punkter"],
  [/\s[.,:;!?](?!\d)/, "mellanslag före skiljetecken"],
  [/(^|[^.])[.!?] [a-zåäö]/u, "liten bokstav efter punkt"],
  // Två tal i rad före ett ord, som "In round 4 24 gold". Översta raden på
  // sidan ("runda 1 8 s") har talen i var sitt fält och slutar på en bokstav.
  [/(^|[^\d.,])\d+ \d+ \p{L}{2,}/u, "två tal i rad"],
];

// Samma ord två gånger i rad, som "det det". Korta ord som kan stå två
// gånger med rätta ("att att" gör det inte, men "så så" kan) är undantagna.
const dubbelOrd = /(^|[^\p{L}])(\p{L}{3,}) \2(?![\p{L}])/iu;

// Svenska: en etta, eller ordet en/ett, följd av ett ord i plural. Talet
// kan ha ett tecken före (+1, −1). "1 av 6" och "1 mynt" (samma form) går
// igenom; reglerna gäller ord som bara finns i plural i spelets texter.
const svPlural = new RegExp(
  "(^|[^\\d,.])[+−-]?1 (\\p{L}+ )?(" +
    [
      "rundor", "gånger", "ggr", "mynt", "steg", "kort", "föremål",
      "varelser", "fällor", "rum", "dörrar", "rutor", "platser", "facklor",
      "sekunder", "minuter", "spelare", "människor", "vandringar",
    ].join("|") + ")(?![\\p{L}])",
  "gu",
);
// Ord i svPlural som har samma form i singular. Där blir regeln fel om de
// inte har ett pluraladjektiv framför, så de kontrolleras bara med ett.
const svSammaForm = new Set([
  "mynt", "steg", "kort", "föremål", "rum", "fönster", "spelare",
]);

// Engelska: 1 följt av ett ord som slutar på s, med högst ett ord emellan
// ("1 locked doors"). Undantagen är ord som slutar på s i singular.
const enPlural = /(^|[^\d,.])[+−-]?1 (?:(\p{L}+) )?(\p{L}+s)\b/u;
const enSingularS = new Set([
  "is", "was", "has", "does", "goes", "this", "plus", "across", "less",
  "glass", "moss", "boss", "bonus", "status", "its", "his", "chess",
  "always", "us", "yes", "gas", "pass", "class", "grass", "access",
  "darkness", "witness", "fortress", "chorus", "mess", "dress", "press",
  "princess", "abyss", "brass", "cross", "loss", "kiss", "process",
]);
const enAre = /\b(are|were) (\w+ ){0,2}1(?!\d)\b/i;

// Svenska ord som inte ska stå i en engelsk text (en text som inte är
// översatt visas på svenska).
const svenskaOrd = /(^|[^\p{L}])(och|det|du|är|inte|som|på|för|med|till|har|han|hon|hen|kvällen|vandringen|vandraren|väntar|spelledaren|redo)(?![\p{L}])/iu;

export function kontrollera(text, sprak = "sv") {
  if (typeof text !== "string") return [];
  const fel = [];
  for (const [re, namn] of allmanna) if (re.test(text)) fel.push(namn);
  if (dubbelOrd.test(text)) fel.push("samma ord två gånger");
  if (sprak === "en") {
    const m = text.match(enPlural);
    if (m && !enSingularS.has(m[3].toLowerCase())) fel.push("1 med plural");
    if (enAre.test(text)) fel.push("1 med are");
    if (/[åäöÅÄÖ]/.test(text)) fel.push("svenska bokstäver");
    else if (svenskaOrd.test(text)) fel.push("svenskt ord");
  } else {
    // Alla träffar prövas, så att "1 spelare" inte döljer "1 platser".
    for (const m of text.matchAll(svPlural)) {
      if (!svSammaForm.has(m[3]) || (m[2] && /a $/.test(m[2]))) {
        fel.push("1 med plural");
        break;
      }
    }
  }
  return fel;
}

// Nycklar i tillståndet som inte är texter för spelarna: id, färger,
// faser, drag och spelarnas namn (som kan vara vad som helst).
const inteText = new Set([
  "t", "id", "farg", "namn", "sprak", "fas", "drag", "nyckel", "nr", "du",
]);

// texterI går igenom ett meddelande från kvällen och ger alla texter för
// spelarna i det, utan id:n och namn: bara strängar med ett mellanslag.
export function texterI(msg, ut = []) {
  if (typeof msg === "string") {
    if (msg.includes(" ")) ut.push(msg);
  } else if (Array.isArray(msg)) {
    for (const v of msg) texterI(v, ut);
  } else if (msg && typeof msg === "object") {
    for (const [k, v] of Object.entries(msg)) {
      if (!inteText.has(k)) texterI(v, ut);
    }
  }
  return ut;
}
