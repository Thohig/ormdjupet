// Provar textkontroll.mjs mot fel som ska märkas och mot rader som är
// rätt. Körs av verktyg/kontroll.sh:
//
//   node verktyg/textkontroll.prov.mjs
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { kontrollera, texterI } from "./textkontroll.mjs";

const fel = [
  ["sv", "AI:n tar över efter 1 rundor."],
  ["sv", "Väntar på {antal} till."],
  ["sv", "Du hittar undefined."],
  ["sv", "Det är mörkt  här."],
  ["sv", "Du går in i salen ."],
  ["sv", "Det det luktar vax."],
  ["sv", "Klart.. Nu går du."],
  ["sv", "Det behövs 1 spelare till och 1 platser."],
  ["en", "AI takes over after 1 rounds"],
  ["en", "there are at least 1 of you"],
  ["en", "The evening is over och closed."],
  ["en", "Agnes Askhand väntar vid ingången."],
  ["en", "It is full. the host waits."],
  ["en", "In round 4 24 guests danced."],
];

const ratt = [
  ["sv", "AI:n tar över efter 1 runda."],
  ["sv", "Runda 1 av 8"],
  ["sv", "Väntar på att en till ska bli redo."],
  ["sv", "Du hittar 1 mynt."],
  ["sv", "Vänta... något rör sig."],
  ["sv", "Klockan är 21.10 och det är 1,5 meter."],
  ["sv", "1 människa och 0 AI här"],
  ["en", "AI takes over after 1 round"],
  ["en", "1 human and 1 AI here"],
  ["en", "Round 3: Agnes Askhand waved."],
  ["en", "there is at least 1 of you"],
  ["en", "In round 4, 24 guests danced."],
  ["sv", "runda 1 8 s"],
];

let misslyckade = 0;
for (const [sprak, text] of fel) {
  if (kontrollera(text, sprak).length === 0) {
    console.log(`missade (${sprak}): ${text}`);
    misslyckade++;
  }
}
for (const [sprak, text] of ratt) {
  const f = kontrollera(text, sprak);
  if (f.length) {
    console.log(`märkte fel (${sprak}): ${text}  [${f.join(", ")}]`);
    misslyckade++;
  }
}

// texterI tar texterna men inte namn, drag och nycklar.
const ut = texterI({ t: "tillstand", grund: { platser: [{ namn: "Agnes Askhand" }] }, spel: { drag: "ga", logg: ["Agnes Askhand kom in."] } });
if (ut.length !== 1 || ut[0] !== "Agnes Askhand kom in.") {
  console.log("texterI tog fel texter:", ut);
  misslyckade++;
}

// Varje text med {n} prövas med n = 1 på båda språken. En text som då får
// plural behöver en egen text med _en efter nyckeln, som sidorna och Go
// tar när {n} är 1 (docs/losa-tradar-2.md).
const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
for (const [sprak, fil, falt] of [
  ["sv", "data/spelarsidan.json", "spelarsidan"],
  ["en", "data/en/spelarsidan.json", "spelarsidan"],
  ["sv", "data/vardsidan.json", "vardsidan"],
  ["en", "data/en/vardsidan.json", "vardsidan"],
]) {
  const texter = JSON.parse(fs.readFileSync(path.join(rot, fil), "utf8"))[falt];
  for (const [key, text] of Object.entries(texter)) {
    if (!text.includes("{n}") || texter[key + "_en"] !== undefined) continue;
    const ett = text.replaceAll("{n}", "1").replace(/\{[^}]+\}/g, "X");
    if (kontrollera(ett, sprak).includes("1 med plural")) {
      console.log(`${fil}: ${key} blir ”${ett}” när n är 1; lägg till ${key}_en`);
      misslyckade++;
    }
  }
}

if (misslyckade) {
  console.log(`${misslyckade} fel i textkontrollen.`);
  process.exit(1);
}
console.log(`Textkontrollen: ${fel.length} fel märks och ${ratt.length} rätta rader går igenom.`);
