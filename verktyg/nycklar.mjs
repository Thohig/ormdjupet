// Kontrollerar att varje textnyckel som sidorna och Go-koden använder finns
// i datafilerna: data-t="…" i HTML:en, t("…") i TypeScript och Text("…"),
// Vardtext("…"), logga("…") och fel(w, "…") i Go. En nyckel som saknas
// skulle synas som [nyckel] på sidan. Nycklar som byggs ihop i koden går
// inte att se här; de provas av robotarna och i webbläsaren. Körs av verktyg/kontroll.sh:
//
//   node verktyg/nycklar.mjs
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const las = (f) => fs.readFileSync(path.join(rot, f), "utf8");
const texter = (f, falt) => new Set(Object.keys(JSON.parse(las(f))[falt]));
const spelarsidan = texter("data/spelarsidan.json", "spelarsidan");
const vardsidan = texter("data/vardsidan.json", "vardsidan");

// Varje källfil och vilka texter den använder.
const filer = [
  ["klient/index.html", spelarsidan],
  ["klient/src/spelarsida.ts", spelarsidan],
  ["klient/vardsida.html", vardsidan],
  ["klient/src/vardsida.ts", vardsidan],
  ["lobby.go", spelarsidan],
];
for (const f of fs.readdirSync(rot)) {
  if (f.endsWith(".go") && !f.endsWith("_test.go") && f !== "lobby.go") filer.push([f, null]);
}

const monster = [
  /data-t(?:-html|-title|-placeholder|-aria)?="([a-z0-9_]+)"/g,
  /\bt\("([a-z0-9_]+)"\s*[,)]/g, // inte t("nagot_" + del)
  /\.Text\("([a-z0-9_]+)"/g,
  /logga\("([a-z0-9_]+)"/g,
  /\.Vardtext\("([a-z0-9_]+)"/g,
  /fel\(w, "([a-z0-9_]+)"/g,
];

let saknas = 0;
for (const [fil, standard] of filer) {
  const kod = las(fil);
  for (const re of monster) {
    for (const m of kod.matchAll(re)) {
      const key = m[1];
      // I Go säger anropet vilken sidas texter det är.
      let mangd = standard;
      if (re.source.includes("Vardtext") || re.source.includes("fel\\(w")) mangd = vardsidan;
      else if (re.source.includes("Text") || re.source.includes("logga")) mangd = spelarsidan;
      if (!mangd || mangd.has(key)) continue;
      console.log(`${fil}: nyckeln ${key} finns inte i datafilerna`);
      saknas++;
    }
  }
}
// Spelkortens motiv: de som data/spelkort.json säger finns ska finnas i
// klient/src/kortbilder.ts, och tvärtom.
const ritade = new Set([...las("klient/src/kortbilder.ts").matchAll(/^B\.([a-z_]+) = /gm)].map((m) => m[1]));
const motiv = new Set(JSON.parse(las("data/spelkort.json")).spelkort.motiv);
for (const m of motiv) if (!ritade.has(m)) { console.log(`spelkort.json: motivet ${m} ritas inte i kortbilder.ts`); saknas++; }
for (const m of ritade) if (!motiv.has(m)) { console.log(`kortbilder.ts: motivet ${m} står inte i spelkort.json`); saknas++; }
if (saknas) process.exit(1);
console.log("Alla textnycklar finns i datafilerna.");
