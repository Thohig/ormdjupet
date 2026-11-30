// Mötesprovet: provar i Chromium det webbläsarprovet inte når, eftersom
// dess vandrare aldrig kommer nära varandra: det stora kortet vid mötet,
// och mötet, korsningen och närmast i krönikan. Det tittar på två
// AI-vandrare i provläget med den lokala servern (-ai 2), med frön som
// simuleringen har valt:
//
// - mötet: den kortaste vandringen där de möttes. Båda ska få det stora
//   kortet, och krönikan ska säga att de möttes.
// - närmast: den kortaste vandringen där de var nära utan att mötas.
//   Krönikan ska säga hur nära de var.
// - en gåva i krönikan, om AI:n gav något (en observation annars).
//
// Samma frö ger samma vandring, så det simuleringen såg ska hända här.
// Båda vandringarna går samtidigt, på var sin server, med den ena
// vandraren på en dator och den andra på en telefon. Det tar några minuter,
// lika länge som den längsta vandringen.
//
//   node verktyg/motesprov.mjs [mapp] [sv|en] [antal]
//
// Mappen (förval motesprov/) får bilderna och rapport.txt. Simuleringen
// söker bland så många frön (förval 30). Provet slutar med 1 om något
// hittades. Kräver Node 22, Go och Playwright med Chromium (README).
import { execFileSync, spawn } from "node:child_process";
import { createRequire } from "node:module";
import fs from "node:fs";
import net from "node:net";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { kontrollera } from "./textkontroll.mjs";

const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const mapp = path.resolve(process.argv[2] || "motesprov");
const sprak = process.argv[3] === "en" ? "en" : "sv";
const antal = Number(process.argv[4]) || 30;

let playwright;
try {
  playwright = createRequire(path.join(rot, "klient", "x.js"))("playwright");
} catch {
  console.error("Hittar inte Playwright. Kör npm install i klient/ och npx playwright install chromium.");
  process.exit(2);
}
const { chromium, devices } = playwright;

fs.mkdirSync(mapp, { recursive: true });
const rapport = [];
const fynd = [];
const logga = (s) => {
  rapport.push(s);
  console.log(s);
};
const fynna = (vem, s) => {
  const rad = `FYND ${vem}: ${s}`;
  if (fynd.includes(rad)) return;
  fynd.push(rad);
  logga(rad);
};
const vanta = (ms) => new Promise((r) => setTimeout(r, ms));

// Texterna på provets språk, för att känna igen dem på sidan.
const sv = JSON.parse(fs.readFileSync(path.join(rot, "data", "spelarsidan.json"), "utf8")).spelarsidan;
const en = sprak === "en" ? JSON.parse(fs.readFileSync(path.join(rot, "data", "en", "spelarsidan.json"), "utf8")).spelarsidan : {};
const text = { ...sv, ...en };
// borjan är texten fram till det första {namn}, för att känna igen en
// text med tal i.
const borjan = (nyckel) => text[nyckel].split("{")[0].trim();

// Klienten och programmet byggs här, som starta.sh gör.
logga("bygger klienten och programmet …");
execFileSync("npm", ["run", "--silent", "--prefix", "klient", "bygg"], { cwd: rot, stdio: "inherit" });
const program = path.join(mapp, "djupet");
execFileSync("go", ["build", "-o", program, "."], { cwd: rot, stdio: "inherit" });

// Simuleringen väljer fröna: den kortaste vandringen med ett möte och
// den kortaste där de var nära utan att mötas, i vilket mötesläge som helst.
// I det öppna djupet möts de oftast när de kommer nära, så finns ingen
// nära passage bland de första fröna simuleras några omgångar till.
const val = { mote: null, narmast: null };
const simuleringar = [];
for (let omgang = 0; omgang < 4 && (!val.mote || !val.narmast); omgang++) {
  const fran = 1 + omgang * antal;
  logga(`simulerar ${antal} vandringar per mötesläge från fröet ${fran} …`);
  const sim = execFileSync(program, ["-simulera", String(antal), "-ai", "2", "-fro", String(fran), "-sprak", sprak], { cwd: rot, encoding: "utf8" });
  simuleringar.push(sim);
  let lage = "";
  for (const rad of sim.split("\n")) {
    const l = rad.match(/^([a-z]+):$/);
    if (l) lage = l[1];
    const m = rad.match(/Kortast med möte: fröet (\d+), mötet efter (\d+) sekunder och slut efter (\d+)/);
    if (m && (!val.mote || +m[3] < val.mote.slut)) val.mote = { lage, fro: +m[1], motet: +m[2], slut: +m[3] };
    const n = rad.match(/Kortast nära utan möte: fröet (\d+), (\d+) rutor isär och slut efter (\d+)/);
    if (n && (!val.narmast || +n[3] < val.narmast.slut)) val.narmast = { lage, fro: +n[1], rutor: +n[2], slut: +n[3] };
  }
}
fs.writeFileSync(path.join(mapp, "simulering.txt"), simuleringar.join("\n"));
for (const [namn, v] of Object.entries(val)) {
  if (!v) fynna("simuleringen", `ingen vandring för ${namn} bland ${antal * simuleringar.length} frön`);
  else logga(`${namn}: fröet ${v.fro} i ${v.lage}, slut efter ${v.slut} sekunder i simuleringen`);
}

const browser = await chromium.launch();
const servrar = [];

function stang(kod) {
  fs.writeFileSync(path.join(mapp, "rapport.txt"), rapport.join("\n") + "\n");
  for (const s of servrar) s.kill();
  browser.close().catch(() => {});
  process.exit(kod);
}

// ledigPort ger en port som ingen lyssnar på.
const ledigPort = () =>
  new Promise((r) => {
    const s = net.createServer();
    s.listen(0, "127.0.0.1", () => {
      const p = s.address().port;
      s.close(() => r(p));
    });
  });

// starta startar servern i provläget med fröet och mötesläget, och
// väntar tills den lyssnar.
async function starta(namn, v) {
  const port = await ledigPort();
  const inst = path.join(mapp, `installningar-${namn}.json`);
  fs.writeFileSync(inst, JSON.stringify({ ai: 0, franvaro: 30, sprak, mote: v.lage, personlighet: "slump" }));
  const s = spawn(program, ["-ai", "2", "-fro", String(v.fro), "-sprak", sprak, "-addr", `127.0.0.1:${port}`, "-installningar", inst], { cwd: rot });
  servrar.push(s);
  const logg = fs.createWriteStream(path.join(mapp, `server-${namn}.txt`));
  s.stdout.pipe(logg);
  s.stderr.pipe(logg);
  await new Promise((klar, fel) => {
    s.stdout.on("data", (d) => String(d).includes("är öppet") && klar());
    s.on("exit", (kod) => fel(new Error(`servern för ${namn} stängde (${kod})`)));
  });
  return `http://127.0.0.1:${port}`;
}

// webblasare öppnar en sida och fångar det som går fel i den.
async function webblasare(namn, opt) {
  const ctx = await browser.newContext(opt);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => fynna(namn, `skriptfel: ${e.message}`));
  page.on("console", (m) => {
    if (m.type() === "error" || (m.type() === "warning" && m.text().startsWith("THREE.WebGLProgram"))) fynna(namn, `konsolen: ${m.text()}`);
  });
  page.on("response", (r) => {
    if (r.status() >= 400 && !r.url().endsWith("favicon.ico")) fynna(namn, `${r.status()} ${r.url()}`);
  });
  return page;
}

// granska letar efter trasiga texter och [nycklar] som saknar text.
async function granska(namn, page, fas) {
  const texter = await page
    .evaluate(() => {
      const ut = [];
      const gang = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
      for (let n = gang.nextNode(); n; n = gang.nextNode()) {
        const el = n.parentElement;
        if (!el || el.closest("[hidden]") || el.closest("script,style")) continue;
        const r = el.getBoundingClientRect();
        const t = n.textContent.trim();
        if (t && r.width > 0 && r.height > 0) ut.push(t);
      }
      return ut;
    })
    .catch(() => []);
  for (const t of texter) {
    if (/\[[a-z0-9_]+\]/.test(t)) fynna(namn, `${fas}: en text saknas: ${t}`);
    const fel = kontrollera(t, sprak);
    if (fel.length) fynna(namn, `${fas}: [${fel.join(", ")}] ${t}`);
  }
}

// titta låter en dator och en telefon titta på var sin vandrare tills
// krönikan står där, och ger det de såg.
async function titta(namn, v) {
  const bas = await starta(namn, v);
  const svar = await fetch(`${bas}/spelledare/ner`, { method: "POST", headers: { "X-Spelledare": "1" } });
  if (!svar.ok) {
    fynna(namn, `Gå ner svarade ${svar.status}`);
    return null;
  }
  const sidor = [
    { vem: `${namn} dator`, page: await webblasare(`${namn} dator`, { viewport: { width: 1440, height: 900 } }), nr: 0 },
    { vem: `${namn} telefon`, page: await webblasare(`${namn} telefon`, { ...devices["iPhone 13"], defaultBrowserType: undefined }), nr: 1 },
  ];
  for (const s of sidor) await s.page.goto(`${bas}/?titta=${s.nr}`);
  logga(`${namn}: tittar på fröet ${v.fro} (${v.lage})`);

  const stora = sidor.map(() => new Set());
  const slut = Date.now() + (v.slut + 120) * 1000;
  let bildTagen = false;
  for (;;) {
    const lagen = await Promise.all(
      sidor.map((s) =>
        s.page
          .evaluate(() => {
            const stor = document.getElementById("storkort");
            return {
              stort: stor && !stor.hidden ? stor.innerText.trim() : "",
              kronika: !!document.querySelector("#kronikan .kronika-karta") && document.querySelectorAll("#kronikan .kronika-slut").length === 2,
            };
          })
          .catch(() => ({ stort: "", kronika: false })),
      ),
    );
    for (const [i, l] of lagen.entries()) {
      if (!l.stort) continue;
      const forsta = l.stort.split("\n")[0];
      if (!stora[i].has(forsta)) logga(`${sidor[i].vem}: ett stort kort, ${forsta}`);
      stora[i].add(forsta);
      // Rubriken står med versaler (CSS), så den jämförs utan.
      const motet = l.stort.toLowerCase().includes(text.kort_motet.toLowerCase());
      if (motet) stora[i].add(text.kort_motet);
      if (!bildTagen && motet) {
        bildTagen = true;
        await vanta(1200); // kortet vänds upp
        for (const s of sidor) await s.page.screenshot({ path: path.join(mapp, `${s.vem.replace(" ", "-")}-motet.png`) });
        for (const s of sidor) await granska(s.vem, s.page, "mötet");
      }
    }
    if (lagen.every((l) => l.kronika)) break;
    if (Date.now() > slut) {
      fynna(namn, `ingen krönika ${v.slut + 120} sekunder efter Gå ner`);
      return null;
    }
    await vanta(250);
  }
  await vanta(1000);
  const mitt = [];
  for (const s of sidor) {
    await s.page.screenshot({ path: path.join(mapp, `${s.vem.replace(" ", "-")}-kronikan.png`), fullPage: true });
    await granska(s.vem, s.page, "krönikan");
    mitt.push(await s.page.evaluate(() => [...document.querySelectorAll("#kronikan .kronika-mitt")].map((e) => e.innerText.trim())));
  }
  logga(`${namn}: krönikan mitt emellan: ${mitt[0].join(" | ") || "inget"}`);
  if (JSON.stringify(mitt[0]) !== JSON.stringify(mitt[1])) fynna(namn, "datorn och telefonen har olika mitt i krönikan");
  return { stora, mitt: mitt[0] };
}

// fast är den längsta biten av texten utan {namn}, för en text som börjar
// med ett namn.
const fast = (nyckel) => text[nyckel].split(/\{[a-z]+\}/).sort((a, b) => b.length - a.length)[0].trim();
const har = (mitt, nyckel) => mitt.some((t) => t.includes(borjan(nyckel) || fast(nyckel)));
const [mote, narmast] = await Promise.all([
  val.mote ? titta("mötet", val.mote) : null,
  val.narmast ? titta("närmast", val.narmast) : null,
]);

if (mote) {
  for (const [i, s] of mote.stora.entries()) {
    if (!s.has(text.kort_motet)) fynna("mötet", `${i ? "telefonen" : "datorn"} fick inte det stora kortet ${text.kort_motet}`);
  }
  if (!har(mote.mitt, "kronika_mote")) fynna("mötet", `krönikan säger inte ${text.kronika_mote}`);
  if (har(mote.mitt, "kronika_narmast")) fynna("mötet", "krönikan säger närmast fast de möttes");
  if (har(mote.mitt, "kronika_korsning")) logga("mötet: krönikan har korsningen");
  else logga("OBS mötet: vägarna korsades inte, så korsningen provades inte");
  // AI:n ger när det passar (docs/gavorna.md), men inte alltid.
  if (har(mote.mitt, "kronika_gava") || har(mote.mitt, "kronika_gava_guld")) logga("mötet: krönikan har en gåva");
  else logga("OBS mötet: AI:n gav inget, så gåvan i krönikan provades inte");
}
if (narmast) {
  if (!har(narmast.mitt, "kronika_narmast")) fynna("närmast", `krönikan säger inte ${borjan("kronika_narmast")} …`);
  if (har(narmast.mitt, "kronika_mote")) fynna("närmast", "krönikan säger att de möttes, som de inte gjorde i simuleringen");
  if (narmast.stora.some((s) => s.has(text.kort_motet))) fynna("närmast", "de möttes, som de inte gjorde i simuleringen");
}

logga(fynd.length ? `${fynd.length} fynd.` : "Inga fynd.");
stang(fynd.length ? 1 : 0);
