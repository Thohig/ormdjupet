// Webbläsarprovet (docs/ensam.md): bygger Ormdjupet som en sida och
// spelar en vandring i Chromium, som en spelare på en dator. Det letar
// efter det som Go-testerna inte ser: fel i skripten och konsolen, filer
// som inte går att hämta, trasiga texter och [nycklar] på sidan, en sida
// som är bredare än skärmen, och delar av spelarsidan som ligger på
// varandra under vandringen. Under vägen provar det att
//
// - sidan kommer till skalet, som visar spelarsidan direkt,
// - introt i mörkret första gången, som ett tryck går vidare från,
// - lobbyn: Gå ner, utan klass att välja (docs/en-vandrare.md),
// - trappans topp bakom lobbyn: lagren efter försmaken och en glimt
//   (docs/introscenen.md),
// - att kartan ritas i 3D och fyller fönstret, och att knapparna syns
//   (docs/granssnittet.md),
// - att gå med piltangenten och med ett klick på golvet,
// - att ta en fackla från väggen, med ett spelkort,
// - minikartan, pergamentet (K), ryggsäcken (I), dockan (P) och
//   journalen (J),
// - en trappa ner till nästa nivå (N), när det finns en nära ingången,
// - att skalet kan laddas om mitt i vandringen och att den fortsätter,
// - en kort natt med dånet, ljusschaktet och gryningen,
// - krönikan, Till lobbyn och de bästa vandringarna,
// - gruvbanan i en egen flik, med ett frö och en nivå där en vagn står nära
//   ingången: att åka ner, kortet och att börja veva (docs/vagnen.md),
// - varningen för den som kommer med en telefon,
// - och att dekorbilder.html ritar varje sorts dekor.
//
// Det tar en bild av varje fas.
//
//   node verktyg/webbprov.mjs [mapp] [sv] [adress]
//
// Mappen (förval webbprov/) får bilderna och rapport.txt. Med en adress,
// som https://thohig.github.io/ormdjupet/, provas sidan där i stället för
// att byggas och lämnas ut här. Provet slutar med 1 om något hittades.
// Kräver Node 22, Go och Playwright med Chromium (npm install i klient/,
// sedan npx playwright install chromium).
import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { kontrollera } from "./textkontroll.mjs";

const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const mapp = path.resolve(process.argv[2] || "webbprov");
// Spelet är bara på svenska (docs/bara-svenska.md); det tredje
// argumentet, sv, står kvar så att adressen är det fjärde.
const sprak = "sv";
const adress = (process.argv[4] || "").replace(/\/$/, "");
const sidmapp = path.join(mapp, "sida");

let playwright;
try {
  playwright = createRequire(path.join(rot, "klient", "x.js"))("playwright");
} catch {
  console.error("Hittar inte Playwright. Kör npm install i klient/ och npx playwright install chromium.");
  process.exit(2);
}
const { chromium } = playwright;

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

// Texterna, för att känna igen dem på sidan.
const lasTexter = (fil, falt) => JSON.parse(fs.readFileSync(path.join(rot, "data", fil), "utf8"))[falt];
const spelartext = lasTexter("spelarsidan.json", "spelarsidan");

// Sidan byggs och lämnas ut av en liten server här, som Pages gör, om
// ingen adress är angiven.
if (!adress) {
  logga("bygger sidan …");
  execFileSync(path.join(rot, "verktyg", "bygg-sida.sh"), [sidmapp], { cwd: rot, stdio: "inherit" });
}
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
if (!adress) await new Promise((r) => server.listen(0, "127.0.0.1", r));
const bas = adress || `http://127.0.0.1:${server.address().port}`;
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
    // three.js skriver shaderfel som fel, och varnar för det som är
    // borttaget eller används fel. Båda är fynd (docs/provspelet-3.md).
    if (m.type() === "warning" && m.text().startsWith("THREE.")) {
      fynna(namn, `konsolen: ${m.text()}`);
      return;
    }
    if (m.type() !== "error") return;
    // Sidorna har ingen ikon, och webbläsaren skriver 404 för den i
    // konsolen; samma hoppas över bland svaren nedan.
    if ((m.location().url ?? "").endsWith("favicon.ico")) return;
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

// Spelledarens dator har en skärm med dubbla bildpunkter, som en Mac, och
// den andra en vanlig laptop; minikartan blev en gång fel bara med 2 och
// 150 punkter (docs/provspelet-2.md). Det finns ingen mobilversion
// (docs/bara-svenska.md).
// Natten är kort (prov_minuter i data/natten.json), så att dånet och
// gryningen hinner komma. Skalet läser inställningarna när det startar.
const provMinuter = JSON.parse(fs.readFileSync(path.join(rot, "data", "natten.json"), "utf8")).natten.prov_minuter;
const dator = await webblasare("spelaren", { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 2 });
await dator.page.addInitScript((m) => {
  try {
    if (!localStorage.getItem("djupet-provat")) {
      localStorage.setItem("djupet-installningar", JSON.stringify({ sprak: "sv", natt: m }));
      localStorage.setItem("djupet-provat", "1");
    }
  } catch {
    // utan lagring blir natten lång, och provet säger det
  }
}, provMinuter);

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
// text, en sida som är bredare än skärmen, och, under vandringen, delar av
// spelarsidan som ligger på varandra.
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
      // Delarna ovanpå kartan, med rutan runt det som syns i dem. Loggens
      // rader mäts efter texten, eftersom listan är bredare än raderna.
      const krockar = [];
      if (document.body.classList.contains("nere") && !document.body.classList.contains("slut")) {
        const syns = (el) => {
          if (!el || el.closest("[hidden]")) return false;
          const st = getComputedStyle(el);
          return st.display !== "none" && st.visibility !== "hidden" && Number(st.opacity) > 0.05;
        };
        const ruta = (rs) => {
          rs = rs.filter((r) => r.width > 0 && r.height > 0);
          if (!rs.length) return null;
          return {
            l: Math.min(...rs.map((r) => r.left)), t: Math.min(...rs.map((r) => r.top)),
            r: Math.max(...rs.map((r) => r.right)), b: Math.max(...rs.map((r) => r.bottom)),
          };
        };
        const texten = (el) => {
          const rg = document.createRange();
          rg.selectNodeContents(el);
          return rg.getBoundingClientRect();
        };
        const delar = {
          facklan: ["#facklan"], status: [".status"], header: ["main > header"], zoom: ["#zoomknappar"],
          kartrad: ["#kartrad"], minikartan: ["#minikartan"], knapparna: ["#knappraden"],
          nyaRader: ["#nyaRader"], handlingen: ["#handlingen"],
        };
        const rutor = {};
        for (const [namn, sel] of Object.entries(delar)) {
          const el = document.querySelector(sel[0]);
          if (syns(el)) rutor[namn] = ruta([el.getBoundingClientRect()]);
        }
        const rader = [...document.querySelectorAll("#loggen:not([hidden]) #logg li")].filter(syns);
        if (rader.length) rutor.loggen = ruta(rader.map(texten));
        const namn = Object.keys(rutor).filter((n) => rutor[n]);
        for (let i = 0; i < namn.length; i++) {
          for (let j = i + 1; j < namn.length; j++) {
            const a = rutor[namn[i]], b = rutor[namn[j]];
            if (a.l < b.r - 1 && b.l < a.r - 1 && a.t < b.b - 1 && b.t < a.b - 1) krockar.push(`${namn[i]} och ${namn[j]}`);
          }
        }
      }
      return { texter, krockar, bred: document.documentElement.scrollWidth, skarm: window.innerWidth };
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
  for (const k of g.krockar) fynna(w.namn, `${fas}: ${k} ligger på varandra`);
}

let bildnr = 0;
async function bild(fas) {
  bildnr++;
  await dator.page.screenshot({ path: path.join(mapp, `${String(bildnr).padStart(2, "0")}-${fas}.png`) }).catch(() => {});
  // Nere fyller spelfönstret hela fönstret, och raden med knappar syns
  // nere till höger utan att något ligger över den (docs/granssnittet.md).
  const kol = await ramen(dator).evaluate(() => {
    const sf = document.getElementById("spelfonstret");
    if (!sf || !document.body.classList.contains("nere") || document.body.classList.contains("slut") || document.getElementById("vandringen").hidden) return "";
    const b = sf.getBoundingClientRect();
    if (b.width < window.innerWidth - 1 || b.height < window.innerHeight - 1) return `spelfönstret är ${Math.round(b.width)} × ${Math.round(b.height)} i ett fönster som är ${window.innerWidth} × ${window.innerHeight}`;
    const ik = document.getElementById("knappraden");
    if (ik.hidden) return "";
    const r = ik.getBoundingClientRect();
    if (r.bottom > window.innerHeight + 1 || r.top < 0 || r.right > window.innerWidth + 1) return `knapparna står utanför fönstret (${Math.round(r.top)}–${Math.round(r.bottom)})`;
    // Nedstigningens mörker ligger över allt en stund i början.
    if (!document.getElementById("nedstigning").hidden) return "";
    const mitt = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    if (!mitt || !ik.contains(mitt)) return `${mitt ? mitt.id || mitt.className || mitt.tagName : "inget"} ligger över knapparna`;
    return "";
  }).catch(() => "");
  if (kol) fynna("spelaren", `${fas}: ${kol}`);
}

const sida = () => ramen(dator);
const spel = (fn, arg) => sida().evaluate(fn, arg);
const jag = () => spel(() => {
  const d = window.djupet;
  const s = d.spel();
  const v = (s?.vandrare || []).find((w) => w.nr === d.vy()?.du);
  return v ? { x: v.x, y: v.y, liv: v.liv, takt: d.vy()?.takt ?? 0, niva: s?.niva ?? 0 } : null;
}).catch(() => null);

// Dekoren och inredningen (dekorbilder.html): varje sort i djupet.json
// ritas, och vägarna upp (docs/losa-tradar-2.md). Bara mot den egna
// servern, där sidan finns.
if (!adress) {
  const dekorsida = await browser.newPage({ viewport: { width: 1200, height: 900 } });
  await dekorsida.goto(bas + "/dekorbilder.html");
  await dekorsida.waitForSelector(".dekorbild", { timeout: 20000 }).catch(() => {});
  const typer = Object.keys(JSON.parse(fs.readFileSync(path.join(rot, "data", "djupet.json"), "utf8")).djupet.dekortyper);
  const ritade = await dekorsida.evaluate(() => [...document.querySelectorAll(".dekorbild")].map((e) => ({ typ: e.dataset.typ, saknas: e.classList.contains("saknas") })));
  for (const typ of typer) {
    const r = ritade.find((d) => d.typ === typ);
    if (!r) fynna("dekoren", `${typ} finns inte på dekorbilder.html`);
    else if (r.saknas) fynna("dekoren", `${typ} går inte att rita`);
  }
  await dekorsida.screenshot({ path: path.join(mapp, "dekoren.png"), fullPage: true });
  logga(`dekorbilder.html ritar ${ritade.length} sorter`);
  await dekorsida.close();
}

logga("spelaren öppnar sidan");
await dator.page.goto(bas + "/");
if (!(await vantaPa("skalet", () => dator.page.mainFrame(), () => location.pathname.endsWith("skal.html")))) stang(1);
if (!(await vantaPa("spelarsidan i skalet", sida, () => location.pathname.endsWith("/") || location.pathname.endsWith("index.html")))) stang(1);
if (await spel(() => !!document.getElementById("datorvarning")).catch(() => false)) fynna("spelaren", "varningen för telefoner syns på en dator");

// Introt första gången, och ett tryck går vidare.
if (await vantaPa("introt", sida, () => !document.getElementById("intro")?.hidden, null, 15)) {
  await bild("introt");
  for (let i = 0; i < 6 && (await spel(() => !document.getElementById("intro").hidden)); i++) {
    await sida().click("#intro").catch(() => {});
    await vanta(400);
  }
}

logga("spelaren går ner");
await vantaPa("lobbyn", sida, () => !document.getElementById("lobbyn").hidden);
if (await spel(() => document.querySelectorAll(".klasskort").length > 0)) fynna("spelaren", "lobbyn visar klasskort fast det bara finns en vandrare");
await vantaPa("Gå ner", sida, () => !document.getElementById("gaNer").disabled && !document.getElementById("gaNer").hidden);
await granska(dator, sida(), "lobbyn");
await bild("lobbyn");
// Trappans topp (docs/introscenen.md): en vandrare, lagren efter försmaken
// från spelet, och en glimt nere i trappan.
const trappan = await spel(() => ({ scen: window.djupet.lobbyscen(), forsmak: window.djupet.spel()?.forsmak }));
if (!trappan.scen) fynna("spelaren", "trappans topp syns inte bakom lobbyn");
else {
  if (!trappan.scen.vandraren) fynna("spelaren", "vandraren i trappans topp har inget namn");
  if (!trappan.forsmak) fynna("spelaren", "lobbyn får ingen försmak av vandringen");
  else if (trappan.scen.lager.join() !== trappan.forsmak.teman.join() || trappan.scen.fro !== trappan.forsmak.fro) fynna("spelaren", `trappans lager (${trappan.scen.lager}) följer inte försmaken (${trappan.forsmak.teman})`);
  await spel(() => document.getElementById("lobbyscen").scenen.besokLager(2, "gallgast"));
  await vanta(5200);
  const glimt = await spel(() => window.djupet.lobbyscen().glimt);
  if (!glimt?.pagar) fynna("spelaren", "glimten i trappans topp kommer inte");
  await bild("trappan-glimt");
  logga(`trappans topp: lagren ${trappan.scen.lager.join(", ")}, en bildruta på ${(await spel(() => window.djupet.lobbyscen().ms)).toFixed(0)} ms`);
}
await sida().click("#gaNer");
if (!(await vantaPa("vandringen", sida, () => window.djupet.vy()?.fas === "omgang" && !document.getElementById("vandringen").hidden))) stang(1);
await vantaPa("vandraren", sida, () => (window.djupet.spel()?.vandrare || []).length > 0);
// Journalens första rader står nere till vänster (docs/granssnittet.md).
if (await vantaPa("journalens nya rader", sida, () => document.querySelectorAll("#nyaRader li").length > 0, null, 5)) logga("de första raderna står nere till vänster");
await vanta(3500); // nedstigningen
const start = await jag();
await bild("nere");
if (!(await spel(() => window.djupet.karta3d()))) fynna("spelaren", "kartan ritas platt, utan WebGL");
const m = await spel(() => {
  const r = (document.querySelector(".karta3d") || document.getElementById("karta")).getBoundingClientRect();
  const f = document.getElementById("spelfonstret").getBoundingClientRect();
  return { w: r.width, h: r.height, fw: f.width, fh: f.height };
});
if (Math.abs(m.w - m.fw) > 1 || Math.abs(m.h - m.fh) > 1) fynna("spelaren", `kartan är ${m.w} × ${m.h} i ett spelfönster på ${m.fw} × ${m.fh}`);
if (!(await spel(() => window.djupet.provaSkugga()))) fynna("spelaren", "kunde inte prova skuggningen");
await granska(dator, sida(), "nere");
// Frågetecknet visar tangenterna, med ? och när musen står över det
// (docs/granssnittet.md, steg 3).
await dator.page.keyboard.press("?");
if (await vantaPa("tangenterna", sida, () => !document.getElementById("tangenterna").hidden && document.querySelectorAll("#tangenterna tr").length > 5, null, 3)) {
  await granska(dator, sida(), "tangenterna");
  await bild("tangenterna");
}
await dator.page.keyboard.press("Escape");
await sida().hover("#hjalpen");
await vantaPa("tangenterna när musen står över frågetecknet", sida, () => !document.getElementById("tangenterna").hidden, null, 3);
await dator.page.mouse.move(10, 300);

logga("spelaren går uppåt med piltangenten");
const mitt = await spel(() => (document.querySelector(".karta3d") || document.getElementById("karta")).getBoundingClientRect().toJSON());
await sida().locator(".karta3d, #karta").first().click({ position: { x: mitt.width / 2, y: mitt.height / 2 } });
await dator.page.keyboard.down("ArrowUp");
await vantaPa("tre steg uppåt", sida, (y) => {
  const d = window.djupet;
  const v = (d.spel()?.vandrare || []).find((w) => w.nr === d.vy().du);
  return v && y - v.y >= 3;
}, start.y, 8);
await dator.page.keyboard.up("ArrowUp");
await vanta(500);

logga("spelaren klickar på golvet två steg österut");
const fore = await jag();
const pa = await spel((p) => window.djupet.skarmpunkt(p.x + 2, p.y), fore);
const ram = await dator.page.$("iframe");
const rb = ram ? await ram.boundingBox() : { x: 0, y: 0 };
if (pa) await dator.page.mouse.click(rb.x + pa.x, rb.y + pa.y);
await vanta(2500);
const efterKlick = await jag();
if (efterKlick.x !== fore.x + 2 || efterKlick.y !== fore.y) observera("spelaren", `klicket gick till ${efterKlick.x},${efterKlick.y} och inte två rutor öster om ${fore.x},${fore.y} (en mur kan stå i vägen)`);

logga("spelaren tar en fackla från väggen");
const fackla = await spel((p) => window.djupet.narmasteFackla(p.x, p.y), efterKlick);
if (!fackla) {
  observera("spelaren", "ingen väggfackla i sikte med det här fröet");
} else {
  await spel((f) => window.djupet.onska(`m:${f[0]},${f[1]}`), fackla);
  // F går också vid annat, så provet väntar på att vandraren står vid
  // facklan (kanTa).
  // Handlingen står som en knapp vid vandraren (docs/granssnittet.md).
  if (await vantaPa("vid facklan", sida, () => !!window.djupet.spel()?.kanTa && !document.getElementById("handlingen").hidden, null, 40)) {
    const borta = await spel(() => window.djupet.spel().borta?.length ?? 0);
    await sida().click("#handlingen");
    if (await vantaPa("facklan tagen", sida, (n) => (window.djupet.spel().borta?.length ?? 0) > n && window.djupet.spel().fackla > 0.99, borta)) logga("facklan är tagen och den egna är full");
    if (await vantaPa("spelkortet för facklan", sida, () => !document.getElementById("spelkort").hidden && !!document.querySelector("#spelkort .okort"), null, 5)) logga("ett spelkort vändes upp");
  }
  await bild("facklan");
}

logga("spelaren öppnar pergamentet, ryggsäcken, dockan och journalen");
const minikartan = await spel(() => {
  const c = document.getElementById("minikartan"), r = c.getBoundingClientRect();
  return { b: c.width, h: c.height, rb: Math.round(r.width), rh: Math.round(r.height) };
});
if (minikartan.b !== minikartan.h || minikartan.rb !== minikartan.rh) fynna("spelaren", `minikartan är ${minikartan.b} × ${minikartan.h} i canvasen och ${minikartan.rb} × ${minikartan.rh} på skärmen`);
await dator.page.keyboard.press("k");
if (await vantaPa("pergamentet", sida, () => window.djupet.pergamentet(), null, 5)) {
  await granska(dator, sida(), "pergamentet");
  await bild("pergamentet");
  await dator.page.keyboard.press("k");
}
for (const [tangent, namn, fn] of [["i", "ryggsäcken", () => window.djupet.ryggsacken()], ["p", "dockan", () => window.djupet.dockan()]]) {
  // Fönstren är stängda tills de fälls ut från sin knapp.
  if (await spel(fn)) fynna("spelaren", `${namn} stod öppen innan den fälldes ut`);
  await dator.page.keyboard.press(tangent);
  await vanta(300);
  if (!(await spel(fn))) fynna("spelaren", `${tangent.toUpperCase()} öppnade inte ${namn}`);
}
// Säcken och dockan får stå öppna tillsammans, men journalen stänger dem.
if (!(await spel(() => window.djupet.ryggsacken() && window.djupet.dockan()))) fynna("spelaren", "säcken och dockan står inte öppna tillsammans");
await granska(dator, sida(), "säcken och dockan");
await bild("sacken-och-dockan");
if (await spel(() => document.getElementById("journalen").hidden)) await dator.page.keyboard.press("j");
await vantaPa("journalen med raderna", sida, () => !document.getElementById("journalen").hidden && document.querySelectorAll("#journalen li").length > 0, null, 5);
if (await spel(() => window.djupet.ryggsacken() || window.djupet.dockan())) fynna("spelaren", "journalen fällde inte ihop säcken och dockan");
await granska(dator, sida(), "fönstren");
await bild("fonstren");
// Ett klick på knappen fäller ihop journalen, och knappen tar inte fokus,
// så att den inte ser öppen ut efteråt (docs/granssnittet.md, steg 4).
await sida().click("#oppnaJournalen");
await vanta(300);
if (!(await spel(() => document.getElementById("journalen").hidden))) fynna("spelaren", "knappen fällde inte ihop journalen");
if (await spel(() => !!document.activeElement?.closest?.("#knappraden"))) fynna("spelaren", "knappen för journalen har fokus efter ett klick");

// En trappa ner nära ingången (`>` mitt i ett ingångsrum, nivaer.go).
logga("spelaren letar efter en trappa ner");
const trappa = await spel((s) => {
  const d = window.djupet;
  let bast = null;
  for (let y = s.y - 64; y <= s.y + 64; y++) {
    for (let x = s.x - 64; x <= s.x + 64; x++) {
      if (((x % 32) + 32) % 32 !== 16 || ((y % 32) + 32) % 32 !== 16) continue;
      if (x === s.x && y === s.y) continue;
      if (d.ruta(x, y) === ">" && (!bast || Math.abs(x - s.x) + Math.abs(y - s.y) < Math.abs(bast[0] - s.x) + Math.abs(bast[1] - s.y))) bast = [x, y];
    }
  }
  return bast;
}, start);
if (!trappa) {
  observera("spelaren", "ingen trappa ner nära ingången med det här fröet");
} else {
  await spel((t) => window.djupet.onska(`m:${t[0]},${t[1]}`), trappa);
  if (await vantaPa("vid trappan ner", sida, () => !!window.djupet.spel()?.paNer && !document.getElementById("handlingen").hidden, null, 60)) {
    await bild("trappan-ner");
    await dator.page.keyboard.press("n");
    if (await vantaPa("nivå 2", sida, () => window.djupet.spel()?.niva === 2, null, 10)) {
      logga("spelaren gick ner till nivå 2");
      if (!(await spel(() => document.getElementById("guldet").textContent.includes("2")))) fynna("spelaren", "nivån står inte i toppen");
      await vanta(1500);
      await granska(dator, sida(), "nivå 2");
      await bild("niva2");
    }
  }
}

logga("skalet laddas om mitt i vandringen");
const fore2 = await jag();
await dator.page.reload();
if (await vantaPa("vandringen efter omladdningen", sida, () => window.djupet?.vy()?.fas === "omgang" && (window.djupet.spel()?.vandrare || []).length > 0, null, 40)) {
  const efter = await jag();
  if (!efter || efter.x !== fore2.x || efter.y !== fore2.y) fynna("spelaren", `vandraren stod på ${efter?.x},${efter?.y} efter omladdningen, inte ${fore2.x},${fore2.y}`);
  if (!(await vantaPa("takten efter omladdningen", sida, (t) => (window.djupet.vy()?.takt ?? 0) > t + 10, efter?.takt ?? 0, 15))) fynna("spelaren", "takten kom inte igång efter omladdningen");
  await bild("omladdningen");
}

logga("natten går mot sitt slut");
const danat = await vantaPa("dånet", sida, () => !!window.djupet.spel()?.natt?.danat, null, provMinuter * 60 + 30);
if (danat) {
  if (!(await spel(() => !!window.djupet.spel()?.natt?.schakt))) fynna("spelaren", "inget ljusschakt efter dånet");
  await bild("danet");
}
if (await vantaPa("gryningen och krönikan", sida, () => window.djupet.vy()?.fas === "slut" && !document.getElementById("kronikan").hidden, null, provMinuter * 60 + 30)) {
  await vanta(1500);
  const text = await spel(() => document.getElementById("kronikan").innerText);
  // Krönikan säger hur djupt vandraren kom bara från nivå 2
  // (docs/provspelet-4.md), och bara då.
  const djupast = await spel(() => window.djupet.spel()?.niva ?? 1);
  if (djupast > 1 && !text.includes("nivå")) fynna("spelaren", "krönikan säger inte hur djupt vandraren kom");
  if (djupast <= 1 && text.includes("Kom ner till nivå")) fynna("spelaren", "krönikan säger nivå 1 fast vandraren aldrig gick ner");
  await granska(dator, sida(), "krönikan");
  await bild("kronikan");
  await sida().click("#tillLobbyn");
  if (await vantaPa("lobbyn igen", sida, () => window.djupet.vy()?.fas === "lobby" && !document.getElementById("lobbyn").hidden, null, 15)) {
    if (!(await vantaPa("de bästa vandringarna", sida, () => !document.getElementById("basta").hidden && document.querySelectorAll("#bastaLista li").length > 0, null, 5))) fynna("spelaren", "lobbyn visar inte vandringen bland de bästa");
    await granska(dator, sida(), "lobbyn efter");
    await bild("lobbyn-efter");
  }
}

// Gruvbanan (docs/vagnen.md) i en egen flik: länken med fröet går ner i
// samma djup, och inställningen niva, som bara proven sätter, låter
// vandringen börja på nivå 2, där fröet har en nedfart nära ingången.
// Ändras djupet så att ingen vagn står nära blir det bara en anmärkning.
const vagnFro = 5;
logga(`gruvbanan med frö ${vagnFro} från nivå 2`);
const vagnen = await webblasare("gruvbanan", { viewport: { width: 1440, height: 900 } });
await vagnen.page.addInitScript((m) => {
  try {
    localStorage.setItem("djupet-installningar", JSON.stringify({ sprak: "sv", natt: m, niva: 2 }));
  } catch {
    // utan lagring börjar vandringen överst, och provet säger det
  }
}, provMinuter);
await vagnen.page.goto(`${bas}/#fro=${vagnFro}`);
const vsida = () => ramen(vagnen);
const vspel = (fn, arg) => vsida().evaluate(fn, arg);
await vantaPa("skalet i gruvbanans flik", () => vagnen.page.mainFrame(), () => location.pathname.endsWith("skal.html"));
await vantaPa("spelarsidan i gruvbanans flik", vsida, () => !!document.getElementById("intro") && !!window.djupet);
if (await vantaPa("introt i gruvbanans flik", vsida, () => !document.getElementById("intro")?.hidden, null, 15)) {
  for (let i = 0; i < 6 && (await vspel(() => !document.getElementById("intro")?.hidden)); i++) {
    await vsida().click("#intro").catch(() => {});
    await vanta(400);
  }
}
await vantaPa("Gå ner i samma djup", vsida, () => !document.getElementById("delad").hidden, null, 15);
await vsida().click("#deladNer");
if (await vantaPa("vandringen på nivå 2", vsida, () => window.djupet.vy()?.fas === "omgang" && window.djupet.spel()?.niva === 2, null, 30)) {
  await vanta(3500); // nedstigningen
  const vagn = await vspel(() => {
    const s = window.djupet.spel();
    const v = (s?.vandrare || []).find((w) => w.nr === window.djupet.vy().du);
    let bast = null;
    for (const g of s?.vagnar || []) {
      if (g.nere || !v) continue;
      if (!bast || Math.abs(g.x - v.x) + Math.abs(g.y - v.y) < Math.abs(bast.x - v.x) + Math.abs(bast.y - v.y)) bast = g;
    }
    return bast;
  });
  if (!vagn) {
    observera("gruvbanan", `ingen vagn nära ingången med frö ${vagnFro}`);
  } else {
    await vspel((g) => window.djupet.onska(`m:${g.x},${g.y}`), vagn);
    if (await vantaPa("vid vagnen", vsida, () => window.djupet.spel()?.paBana === "ner" && !document.getElementById("handlingen").hidden, null, 90)) {
      await vagnen.page.screenshot({ path: path.join(mapp, "vagnen.png") }).catch(() => {});
      if (!(await vspel(() => document.getElementById("handlingen").textContent.includes("N")))) fynna("gruvbanan", "handlingen vid vagnen säger inte Åk ner (N)");
      await vagnen.page.keyboard.press("n");
      if (await vantaPa("ändstationen", vsida, () => (window.djupet.spel()?.niva ?? 0) >= 4 && window.djupet.spel()?.paBana === "upp", null, 10)) {
        logga(`vandraren åkte ner till nivå ${await vspel(() => window.djupet.spel().niva)}`);
        if (!(await vspel(() => document.getElementById("vandringen").classList.contains("akte")))) fynna("gruvbanan", "kartan tonade inte in efter åkturen");
        await vanta(1800);
        await granska(vagnen, vsida(), "ändstationen");
        await vagnen.page.keyboard.press("f");
        if (await vantaPa("vinschen", vsida, () => (window.djupet.spel()?.vevar ?? 0) > 0.05, null, 10)) {
          if (!(await vspel(() => document.getElementById("vandringText").textContent.includes("%")))) fynna("gruvbanan", "mätaren för vinschen syns inte");
          logga("vandraren vevar vid vinschen");
        }
        await vagnen.page.screenshot({ path: path.join(mapp, "vinschen.png") }).catch(() => {});
      }
    }
  }
}
await vagnen.page.context().close().catch(() => {});

// Varningen för den som kommer med en telefon (datorvarning.ts).
logga("en telefon öppnar sidan");
const telefon = await webblasare("telefonen", { viewport: { width: 390, height: 800 } });
await telefon.page.goto(bas + "/");
const varning = await vantaPa("varningen på telefonen", () => ramen(telefon), () => document.getElementById("datorvarning")?.textContent || "", null, 20);
if (varning) {
  await telefon.page.screenshot({ path: path.join(mapp, "telefonen.png") }).catch(() => {});
  await ramen(telefon).click("#datorvarning button");
  await vanta(300);
  if (await ramen(telefon).evaluate(() => !!document.getElementById("datorvarning"))) fynna("telefonen", "Spela ändå tog inte bort varningen");
}

logga(fynd.length ? `${fynd.length} fynd.` : "Inga fynd.");
stang(fynd.length ? 1 : 0);
