// Webbläsarprovet: bygger Djupet som en sida och provar hela kedjan i
// Chromium, med spelledaren på en dator och den andra på en telefon som
// kommer med länken över WebRTC. Det letar efter det som
// robotarna inte ser: fel i skripten och konsolen, filer som inte går att
// hämta, trasiga texter och [nycklar] på sidan, och en sida som är bredare
// än skärmen. Under vägen provar det att
//
// - spelledaren som öppnar sidan kommer till skalet och värdsidan,
// - den andra kommer in med länken och får en prick och ett namn,
// - Gå in själv, Redo och "Båda är redo",
// - att skalet kan laddas om utan att kvällen stänger, med samma platser
//   och Redo kvar,
// - att den andra får tillbaka sin plats när hen laddar om,
// - och Stäng kvällen, som spelaren får veta och som tömmer bilden.
//
// Det tar en bild av varje fas i båda webbläsarna.
//
//   node verktyg/webbprov.mjs [mapp] [sv|en]
//
// Mappen (förval webbprov/) får bilderna och rapport.txt. Provet slutar med
// 1 om något hittades. Kräver Node 22, Go, internet (för Nostr-reläerna) och
// Playwright med Chromium (npm install i klient/, sedan
// npx playwright install chromium).
import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { kontrollera } from "./textkontroll.mjs";

const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const mapp = path.resolve(process.argv[2] || "webbprov");
const sprak = process.argv[3] === "en" ? "en" : "sv";
const sidmapp = path.join(mapp, "sida");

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
const obs = new Set();
const observera = (vem, s) => {
  const rad = `OBS ${vem}: ${s}`;
  if (obs.has(rad)) return;
  obs.add(rad);
  logga(rad);
};
const vanta = (ms) => new Promise((r) => setTimeout(r, ms));

// Texterna på provets språk, för att känna igen dem på sidan.
const lasTexter = (fil, falt) => {
  const sv = JSON.parse(fs.readFileSync(path.join(rot, "data", fil), "utf8"))[falt];
  if (sprak === "sv") return sv;
  const en = JSON.parse(fs.readFileSync(path.join(rot, "data", "en", fil), "utf8"))[falt];
  return { ...sv, ...en };
};
const spelartext = lasTexter("spelarsidan.json", "spelarsidan");

// Sidan byggs och lämnas ut av en liten server här, som Pages gör.
logga("bygger sidan …");
execFileSync(path.join(rot, "verktyg", "bygg-sida.sh"), [sidmapp], { cwd: rot, stdio: "inherit" });
const typer = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".wasm": "application/wasm", ".json": "application/json" };
const server = http.createServer((req, res) => {
  const vag = decodeURIComponent(new URL(req.url, "http://x").pathname);
  let fil = path.join(sidmapp, vag.endsWith("/") ? vag + "index.html" : vag);
  if (!fil.startsWith(sidmapp) || !fs.existsSync(fil) || fs.statSync(fil).isDirectory()) {
    res.writeHead(404).end();
    return;
  }
  res.writeHead(200, { "Content-Type": typer[path.extname(fil)] || "application/octet-stream", "Cache-Control": "no-store" });
  fs.createReadStream(fil).pipe(res);
});
await new Promise((r) => server.listen(0, "127.0.0.1", r));
const bas = `http://127.0.0.1:${server.address().port}`;
logga(`sidan finns på ${bas}`);

const browser = await chromium.launch();

function stang(kod) {
  fs.writeFileSync(path.join(mapp, "rapport.txt"), rapport.join("\n") + "\n");
  browser.close().catch(() => {});
  server.close();
  process.exit(kod);
}

// En webbläsare med en sida och det som har gått fel i den.
async function webblasare(namn, opt) {
  const ctx = await browser.newContext(opt);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => fynna(namn, `skriptfel: ${e.message}`));
  page.on("console", (m) => {
    if (m.type() !== "error") return;
    // Ett Nostr-relä som inte svarar är andras och inget fel i spelet,
    // men det ska synas så att det kan bytas ut i data/natet.json.
    const rela = m.text().match(/WebSocket connection to '(wss:\/\/[^']+)' failed/);
    if (rela) observera(namn, `reläet ${rela[1]} svarar inte`);
    else fynna(namn, `konsolen: ${m.text()}`);
  });
  page.on("response", (r) => {
    if (r.status() >= 400 && !r.url().endsWith("favicon.ico")) fynna(namn, `${r.status()} ${r.url()}`);
  });
  page.on("dialog", (d) => d.accept()); // Stäng kvällen frågar först, och skalet varnar innan det laddas om
  return { namn, page, mobil: !!opt.isMobile };
}

const dator = await webblasare("spelledaren", { viewport: { width: 1440, height: 900 } });
const telefon = await webblasare("telefonen", { ...devices["iPhone 13"], defaultBrowserType: undefined });

// ramen är sidan i skalets ram.
const ramen = (w) => w.page.frames().find((f) => f !== w.page.mainFrame()) || w.page.mainFrame();

// vantaPa väntar tills fn är sant i ramen eller sidan, eller tiden är slut.
async function vantaPa(vad, fran, fn, arg, sekunder = 30) {
  const slut = Date.now() + sekunder * 1000;
  for (;;) {
    try {
      const v = await fran().evaluate(fn, arg);
      if (v) return v;
    } catch {
      // sidan laddas om
    }
    if (Date.now() > slut) {
      fynna("provet", `väntade förgäves på ${vad}`);
      return null;
    }
    await vanta(250);
  }
}

// granska letar i det som syns efter trasiga texter, [nycklar] som saknar
// text och en sida som är bredare än skärmen.
async function granska(w, fran, fas) {
  let g;
  try {
    g = await fran.evaluate(() => {
      const texter = [];
      const gang = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
      for (let n = gang.nextNode(); n; n = gang.nextNode()) {
        const el = n.parentElement;
        if (!el || el.closest("[hidden]") || el.closest("script,style")) continue;
        const r = el.getBoundingClientRect();
        const t = n.textContent.trim();
        if (t && r.width > 0 && r.height > 0) texter.push(t);
      }
      return { texter, bred: document.documentElement.scrollWidth, skarm: window.innerWidth };
    });
  } catch (e) {
    fynna(w.namn, `${fas}: sidan gick inte att granska (${e.message})`);
    return;
  }
  for (const t of g.texter) {
    if (/\[[a-z0-9_]+\]/.test(t)) fynna(w.namn, `${fas}: en text saknas: ${t}`);
    const fel = kontrollera(t, sprak);
    if (fel.length) fynna(w.namn, `${fas}: [${fel.join(", ")}] ${t}`);
  }
  if (g.bred > g.skarm + 1) fynna(w.namn, `${fas}: sidan är ${g.bred} punkter bred på en skärm som är ${g.skarm}`);
}

let bildnr = 0;
async function bild(fas) {
  bildnr++;
  for (const w of [dator, telefon]) {
    await w.page.screenshot({ path: path.join(mapp, `${String(bildnr).padStart(2, "0")}-${fas}-${w.namn}.png`) }).catch(() => {});
  }
}

// --- Spelledaren öppnar sidan ---------------------------------------

logga("spelledaren öppnar sidan");
await dator.page.goto(bas + "/");
const tillSkalet = await vantaPa("skalet", () => dator.page.mainFrame(), () => location.pathname.endsWith("skal.html"));
if (!tillSkalet) stang(1);
await vantaPa("värdsidan i skalet", () => ramen(dator), () => !!document.getElementById("adresser")?.textContent.includes("#rum="));
if (sprak === "en") {
  await ramen(dator).selectOption("#sprak", "en");
  await vantaPa("värdsidan på engelska", () => ramen(dator), () => document.documentElement.lang === "en");
}
const lank = await ramen(dator).evaluate(() => document.getElementById("adresser").textContent.trim());
if (!/#rum=[a-z0-9]{20}&nyckel=[a-z0-9]{20}$/.test(lank)) fynna("spelledaren", `länken ser fel ut: ${lank}`);
await granska(dator, ramen(dator), "värdsidan");

// --- Den andra kommer med länken --------------------------------------

logga("telefonen öppnar länken");
await telefon.page.goto(lank);
const namn = await vantaPa("telefonens plats", () => telefon.page.mainFrame(), () => document.querySelector(".prick.du .namn")?.textContent, null, 60);
if (!namn) stang(1);
logga(`telefonen fick platsen ${namn}`);
await bild("lobbyn");

logga("spelledaren går in själv");
await ramen(dator).click('a[data-t="ga_in"]');
await vantaPa("spelledarens plats", () => ramen(dator), () => !!document.querySelector(".prick.du"));
await vantaPa("två prickar", () => telefon.page.mainFrame(), () => document.querySelectorAll("#prickar .prick").length === 2);
await granska(telefon, telefon.page.mainFrame(), "lobbyn");
await granska(dator, ramen(dator), "lobbyn");

logga("båda trycker Redo");
await telefon.page.click("#redo");
await ramen(dator).click("#redo");
await vantaPa("Båda är redo", () => telefon.page.mainFrame(), (t) => document.getElementById("redoText").textContent === t, spelartext.alla_redo);
await bild("redo");

// --- Omladdningarna ---------------------------------------------------

logga("spelledaren laddar om skalet");
const spelledarnamn = await ramen(dator).evaluate(() => document.querySelector(".prick.du .namn")?.textContent);
await dator.page.reload();
// Spelledaren spelade, så ramen ska visa spelarsidan igen med samma plats.
const spelledarnamnEfter = await vantaPa("spelledarens plats efter omladdningen", () => ramen(dator), () => document.querySelector(".prick.du .namn")?.textContent);
if (spelledarnamnEfter && spelledarnamnEfter !== spelledarnamn) fynna("spelledaren", `har ${spelledarnamnEfter} efter omladdningen, hade ${spelledarnamn}`);
const tillbaka = await vantaPa("telefonen tillbaka och båda redo", () => telefon.page.mainFrame(),
  (t) => document.getElementById("lage").hidden && document.getElementById("redoText").textContent === t, spelartext.alla_redo, 60);
if (tillbaka) logga("lobbyn står kvar med båda redo");
const namnEfter = await telefon.page.evaluate(() => document.querySelector(".prick.du .namn")?.textContent);
if (namnEfter !== namn) fynna("telefonen", `har ${namnEfter} efter skalets omladdning, hade ${namn}`);
await granska(dator, ramen(dator), "efter omladdningen");
await bild("efter-omladdningen");

logga("telefonen laddar om");
await telefon.page.reload();
const namnIgen = await vantaPa("telefonens plats igen", () => telefon.page.mainFrame(), () => document.querySelector(".prick.du .namn")?.textContent, null, 60);
if (namnIgen !== namn) fynna("telefonen", `har ${namnIgen} efter sin omladdning, hade ${namn}`);

// --- Stäng kvällen -------------------------------------------------

logga("spelledaren stänger kvällen");
await ramen(dator).goto(bas + "/vardsida.html").catch(() => {});
await vantaPa("värdsidan", () => ramen(dator), () => !!document.getElementById("radText")?.textContent);
await ramen(dator).click("#stang");
await vantaPa("beskedet att kvällen stängt", () => telefon.page.mainFrame(), (t) => document.getElementById("beskedText").textContent === t, spelartext.stangt);
await vantaPa("skalet stängt", () => dator.page.mainFrame(), () => !document.getElementById("skal").hidden);
await granska(dator, dator.page.mainFrame(), "skalet stängt");
const kvar = await dator.page.evaluate(() => Object.keys(sessionStorage).filter((k) => /-(bild|rum)$/.test(k)));
if (kvar.length) fynna("spelledaren", `bilden står kvar efter Stäng kvällen: ${kvar.join(", ")}`);
await bild("stangd");

logga(fynd.length ? `${fynd.length} fynd.` : "Inga fynd.");
stang(fynd.length ? 1 : 0);
