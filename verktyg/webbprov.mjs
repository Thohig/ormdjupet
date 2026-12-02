// Webbläsarprovet: bygger Ormdjupet som en sida och provar hela kedjan i
// Chromium, med spelledaren på en dator och den andra på en telefon som
// kommer med länken över WebRTC. Det letar efter det som
// robotarna inte ser: fel i skripten och konsolen, filer som inte går att
// hämta, trasiga texter och [nycklar] på sidan, en sida som är bredare
// än skärmen, och delar av spelarsidan som ligger på varandra under
// vandringen (loggen, hjälptexten, knapparna, minikartan och de andra).
// Under vägen provar det att
//
// - spelledaren som öppnar sidan kommer till skalet och värdsidan,
// - den andra kommer in med länken och får en prick och ett namn,
// - introt i mörkret första gången, som ett tryck går vidare från, och
//   som inte kommer igen,
// - Gå in själv, Redo och "Båda är redo",
// - lobbyn som trappans topp: båda vandrarna i sin klass, med tända
//   facklor när de är redo, och hur lång tid en bildruta tar där,
// - Gå ner, att gå med piltangenten på datorn och med ett tryck på
//   telefonen, och att båda ser samma sak om varandra,
// - att det okända är svart och att man ser runt sig,
// - att ett tryck på en mur går till golvet framför den,
// - att ta en fackla från väggen,
// - att minikartan är rund, också med dubbla bildpunkter,
// - att fönstren går att dra ut, göra större, minimera och ställa tillbaka,
//   och att de står kvar efter en omladdning, och journalen på telefonen,
// - att öppna och stänga ryggsäcken och dockan på datorn och telefonen,
//   att säcken syns i kolumnen utan att den rullas, och att ett klick på
//   något i den inte bygger om den,
//   och att loggen inte ligger över dockan och pergamentet,
// - hur lång tid en bildruta tar på telefonen,
// - att skalet kan laddas om mitt i vandringen utan att kvällen stänger,
//   och att takten fortsätter med båda där de stod,
// - att båda kan gå till sin ingång och upp, och tillbaka till lobbyn,
// - att den andra får tillbaka sin plats när hen laddar om,
// - och Stäng kvällen, som spelaren får veta och som tömmer bilden.
//
// Det tar en bild av varje fas i båda webbläsarna.
//
//   node verktyg/webbprov.mjs [mapp] [sv|en] [adress]
//
// Mappen (förval webbprov/) får bilderna och rapport.txt. Med en adress,
// som https://thohig.github.io/ormdjupet/, provas sidan där i stället för
// att byggas och lämnas ut här. Provet slutar med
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
const adress = (process.argv[4] || "").replace(/\/$/, "");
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
// telefonen sin egen; minikartan blev en gång fel bara med 2 och 150
// punkter (docs/provspelet-2.md).
const dator = await webblasare("spelledaren", { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 2 });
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
          styrning: ["#styrning"], kartrad: ["#kartrad"], minikartan: ["#minikartan"], ikonerna: ["#ikonerna"],
        };
        const rutor = {};
        for (const [namn, sel] of Object.entries(delar)) {
          const el = document.querySelector(sel[0]);
          if (syns(el)) rutor[namn] = ruta([namn === "styrning" ? texten(el) : el.getBoundingClientRect()]);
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
  for (const w of [dator, telefon]) {
    await w.page.screenshot({ path: path.join(mapp, `${String(bildnr).padStart(2, "0")}-${fas}-${w.namn}.png`) }).catch(() => {});
  }
  // Minikartan och raden med knapparna får aldrig ligga på varandra
  // (docs/losa-tradar-2.md), i inget av lägena provet kommer till.
  for (const w of [dator, telefon]) {
    const fran = w === dator ? ramen(dator) : w.page.mainFrame();
    const krock = await fran.evaluate(() => {
      const a = document.getElementById("minikartan"), b = document.getElementById("kartrad");
      if (!a || !b || a.hidden || b.hidden || !a.offsetParent || !b.offsetParent) return "";
      const r = a.getBoundingClientRect(), q = b.getBoundingClientRect();
      const over = r.left < q.right && q.left < r.right && r.top < q.bottom && q.top < r.bottom;
      return over ? `minikartan ${Math.round(r.left)},${Math.round(r.top)} och knapparna ${Math.round(q.left)},${Math.round(q.top)}–${Math.round(q.right)},${Math.round(q.bottom)}` : "";
    }).catch(() => "");
    if (krock) fynna(w.namn, `${fas}: knapparna ligger på minikartan (${krock})`);
  }
  // Nere på datorn står kolumnen till höger om spelfönstret, utan att de
  // ligger på varandra, och ikonerna syns i den (docs/kolumnen.md).
  const kol = await ramen(dator).evaluate(() => {
    const k = document.getElementById("kolumnen"), sf = document.getElementById("spelfonstret");
    if (!k || !sf || !document.body.classList.contains("nere") || document.body.classList.contains("slut") || document.getElementById("vandringen").hidden) return "";
    const a = k.getBoundingClientRect(), b = sf.getBoundingClientRect();
    if (a.width < 200) return `kolumnen är ${Math.round(a.width)} punkter bred`;
    if (b.right > a.left + 1) return `spelfönstret slutar vid ${Math.round(b.right)} och kolumnen börjar vid ${Math.round(a.left)}`;
    const ik = document.getElementById("ikonerna");
    if (ik.hidden) return "";
    const r = ik.getBoundingClientRect();
    if (r.bottom > window.innerHeight + 1 || r.top < 0) return `ikonerna står utanför fönstret (${Math.round(r.top)}–${Math.round(r.bottom)})`;
    // Nedstigningens mörker ligger över allt en stund i början.
    if (!document.getElementById("nedstigning").hidden) return "";
    const mitt = document.elementFromPoint(r.left + r.width / 2, r.top + 4);
    if (!mitt || !ik.contains(mitt)) return `${mitt ? mitt.id || mitt.className || mitt.tagName : "inget"} ligger över ikonerna`;
    return "";
  }).catch(() => "");
  if (kol) fynna("spelledaren", `${fas}: ${kol}`);
}

// --- Spelledaren öppnar sidan ---------------------------------------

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

// AI-kamratens personlighet: slumpen och de tre, och valet sparas.
logga("spelledaren väljer AI-kamratens personlighet");
const personligheter = await ramen(dator).evaluate(() => [...document.querySelectorAll("#personlighet option")].map((o) => o.value));
if (personligheter.length < 4 || personligheter[0] !== "slump") fynna("spelledaren", `personligheterna att välja: ${personligheter.join(", ")}`);
await ramen(dator).selectOption("#personlighet", "nyfiken");
const valdes = await vantaPa("personligheten sparad", () => ramen(dator), () => document.getElementById("sparat").textContent !== "", null, 5);
if (valdes) logga("personligheten sparades");

// --- Den andra kommer med länken --------------------------------------

logga("telefonen öppnar länken");
await telefon.page.goto(lank);
const namn = await vantaPa("telefonens plats", () => telefon.page.mainFrame(), () => document.querySelector(".prick.du .namn")?.textContent, null, 60);
if (!namn) stang(1);
logga(`telefonen fick platsen ${namn}`);

// Introt kommer första gången spelarsidan öppnas, och ett tryck går
// vidare (docs/stamningen.md).
async function introt(vem, fran, sida) {
  const rader = await vantaPa(`introt hos ${vem}`, fran, () => !document.getElementById("intro").hidden && document.querySelectorAll("#introRader p").length, null, 10);
  if (!rader) return fynna(vem, "introt kom inte första gången");
  if (rader < 3) fynna(vem, `introt har ${rader} rader`);
  await new Promise((r) => setTimeout(r, 2500));
  await sida.screenshot({ path: path.join(mapp, `00-introt-${vem}.png`) }).catch(() => {});
  await fran().click("#intro");
  if (await vantaPa(`introt borta hos ${vem}`, fran, () => document.getElementById("intro").hidden, null, 5)) logga(`${vem} såg introt och gick vidare`);
}
await introt("telefonen", () => telefon.page.mainFrame(), telefon.page);
await bild("lobbyn");

logga("spelledaren går in själv");
await ramen(dator).click('a[data-t="ga_in"]');
await vantaPa("spelledarens plats", () => ramen(dator), () => !!document.querySelector(".prick.du"));
await introt("spelledaren", () => ramen(dator), dator.page);
await vantaPa("två prickar", () => telefon.page.mainFrame(), () => document.querySelectorAll("#prickar .prick").length === 2);
await granska(telefon, telefon.page.mainFrame(), "lobbyn");
await granska(dator, ramen(dator), "lobbyn");

logga("båda väljer klass och trycker Redo");
await telefon.page.click('.klasskort[data-klass="tjuv"]');
await ramen(dator).click('.klasskort[data-klass="magiker"]');
await vantaPa("telefonens klass", () => telefon.page.mainFrame(), () => !!document.querySelector(".klasskort.vald"));
await vantaPa("spelledarens klass", () => ramen(dator), () => !!document.querySelector(".klasskort.vald"));
await telefon.page.click("#redo");
await ramen(dator).click("#redo");
await vantaPa("Båda är redo", () => telefon.page.mainFrame(), (t) => document.getElementById("redoText").textContent === t, spelartext.alla_redo);

// Trappans topp (docs/lobbyn.md): båda vandrarna i sin klass och med tänd
// fackla, hos båda.
for (const [vem, fran] of [["telefonen", () => telefon.page.mainFrame()], ["spelledaren", () => ramen(dator)]]) {
  const scen = await vantaPa(`trappans topp hos ${vem}`, fran, () => {
    const l = window.djupet.lobbyscen?.();
    const f = l?.figurer ?? [];
    return f.length === 2 && f.every((x) => x.lage === "tand") && f.some((x) => x.klass === "tjuv") && f.some((x) => x.klass === "magiker") ? l : null;
  }, null, 10);
  if (scen) logga(`${vem} ser båda vid trappan, en bildruta tar ${scen.ms.toFixed(1)} ms`);
  else fynna(vem, `trappans topp: ${JSON.stringify(await fran().evaluate(() => window.djupet.lobbyscen?.()).catch(() => null))}`);
}
await bild("trappan");
await bild("redo");

// --- Vandringen -------------------------------------------------------

// jag ger den egna vandraren på en sida, och den andra.
const vandrarna = (fran) => fran.evaluate(() => {
  const d = window.djupet;
  const v = d.vy();
  const alla = d.spel()?.vandrare || [];
  return { takt: v.takt || 0, jag: alla.find((w) => w.nr === v.du), andra: alla.find((w) => w.nr !== v.du) };
});

logga("spelledaren tar båda ner");
await ramen(dator).click("#gaNer");
await vantaPa("vandringen på telefonen", () => telefon.page.mainFrame(), () => !document.getElementById("vandringen").hidden);
await vantaPa("vandringen hos spelledaren", () => ramen(dator), () => !document.getElementById("vandringen").hidden);
const startDator = (await vandrarna(ramen(dator))).jag;
const startTelefon = (await vandrarna(telefon.page.mainFrame())).jag;
await bild("nere");

// Kartan ritas snett ovanifrån och fyller spelfönstret: hela fönstret på
// telefonen, och allt utom kolumnen på datorn (docs/kolumnen.md).
const kartyta = () => document.querySelector(".karta3d") || document.getElementById("karta");
for (const [w, fran] of [[dator, () => ramen(dator)], [telefon, () => telefon.page.mainFrame()]]) {
  if (!(await fran().evaluate(() => window.djupet.karta3d()))) fynna(w.namn, "kartan ritas platt, utan WebGL");
  const m = await fran().evaluate((sel) => {
    const r = (document.querySelector(".karta3d") || document.getElementById("karta")).getBoundingClientRect();
    const f = document.getElementById("spelfonstret").getBoundingClientRect();
    return { w: r.width, h: r.height, fw: f.width, fh: f.height };
  }, null);
  if (Math.abs(m.w - m.fw) > 1 || Math.abs(m.h - m.fh) > 1) fynna(w.namn, `kartan är ${m.w} × ${m.h} i ett spelfönster på ${m.fw} × ${m.fh}`);
}

// Skuggningens krok ska gå att bygga också i ett enkelt material
// (docs/losa-tradar-2.md); ett shaderfel kommer i konsolen som ett fynd.
for (const [w, fran] of [[dator, () => ramen(dator)], [telefon, () => telefon.page.mainFrame()]]) {
  if (!(await fran().evaluate(() => window.djupet.provaSkugga()))) fynna(w.namn, "kunde inte prova skuggningen");
}

// Vandrarna börjar mitt i ingångsrummet, som har plats åt alla håll.
logga("spelledaren går uppåt med piltangenten");
// Ramen får tangenterna med ett klick på den egna pricken mitt på kartan,
// som inte flyttar någon.
const mitt = await ramen(dator).evaluate(() => (document.querySelector(".karta3d") || document.getElementById("karta")).getBoundingClientRect().toJSON());
await ramen(dator).locator(".karta3d, #karta").first().click({ position: { x: mitt.width / 2, y: mitt.height / 2 } });
// Tangenten hålls tills vandraren har gått tre steg, högst åtta sekunder,
// så att en långsam maskin som hinner färre takter inte ger ett fynd
// (docs/losa-tradar-2.md).
await dator.page.keyboard.down("ArrowUp");
await vantaPa("tre steg uppåt", () => ramen(dator), (y) => {
  const d = window.djupet;
  const jag = (d.spel()?.vandrare || []).find((w) => w.nr === d.vy().du);
  return jag && y - jag.y >= 3;
}, startDator.y, 8);
await dator.page.keyboard.up("ArrowUp");
await vanta(500);
const efterTangent = (await vandrarna(ramen(dator))).jag;
if (!(startDator.y - efterTangent.y >= 3)) fynna("spelledaren", `gick inte uppåt: från ${startDator.y} till ${efterTangent.y}`);
await vanta(600);
if ((await vandrarna(ramen(dator))).jag.y !== efterTangent.y) fynna("spelledaren", "stannade inte när tangenten släpptes");

logga("telefonen trycker på rutan två steg österut");
// Kameran måste ha hunnit fram till vandraren innan rutan räknas ut.
await vanta(800);
const tryck = await telefon.page.evaluate((p) => window.djupet.skarmpunkt(p.x + 2, p.y), startTelefon);
await telefon.page.touchscreen.tap(tryck.x, tryck.y);
await vanta(2000);
const efterTryck = (await vandrarna(telefon.page.mainFrame())).jag;
if (efterTryck.x !== startTelefon.x + 2 || efterTryck.y !== startTelefon.y) {
  fynna("telefonen", `gick till ${efterTryck.x},${efterTryck.y} och inte två rutor till höger om ${startTelefon.x},${startTelefon.y}`);
}

// Sikten: det okända är svart, och det man ser runt sig syns.
const sikt = await telefon.page.evaluate((p) => ({
  har: window.djupet.serNu(p.x, p.y),
  langtBort: window.djupet.harSett(p.x + 300, p.y + 300),
}), efterTryck);
if (!sikt.har) fynna("telefonen", "ser inte rutan den står på");
if (sikt.langtBort) fynna("telefonen", "har sett en ruta 600 rutor bort");

logga("telefonen trycker på en mur och går till golvet framför den");
// Kameran tittar från sydost, så golvet framför en mur ligger åt öster
// och söder om den. Ett tryck på muren ska gå dit, inte ingenstans.
const mur = await telefon.page.evaluate((p) => {
  const d = window.djupet;
  const golv = (x, y) => [".", "<", "~"].includes(d.ruta(x, y));
  for (let r = 2; r <= 6; r++) {
    for (let dy = -r; dy <= r; dy++) {
      for (let dx = -r; dx <= r; dx++) {
        const x = p.x + dx, y = p.y + dy;
        if (x + 1 === p.x && y + 1 === p.y) continue; // där står vandraren redan
        if (d.ruta(x, y) === "#" && d.harSett(x, y) && golv(x + 1, y + 1) && golv(x + 1, y) && golv(x, y + 1)) return { x, y };
      }
    }
  }
  return null;
}, efterTryck);
if (!mur) {
  observera("telefonen", "ingen mur att trycka på nära vandraren med det här fröet");
} else {
  await vanta(800);
  const pa = await telefon.page.evaluate((m) => window.djupet.skarmpunkt(m.x, m.y), mur);
  await telefon.page.touchscreen.tap(pa.x, pa.y);
  await vanta(3000);
  const efterMur = (await vandrarna(telefon.page.mainFrame())).jag;
  const avst = Math.max(Math.abs(efterMur.x - mur.x), Math.abs(efterMur.y - mur.y));
  if (efterMur.x === efterTryck.x && efterMur.y === efterTryck.y) fynna("telefonen", `ett tryck på muren vid ${mur.x},${mur.y} flyttade inte vandraren`);
  else if (avst > 2) fynna("telefonen", `ett tryck på muren vid ${mur.x},${mur.y} gick till ${efterMur.x},${efterMur.y}, ${avst} rutor från den`);
}

logga("telefonen tar en fackla från väggen");
const fackla = await telefon.page.evaluate((p) => window.djupet.narmasteFackla(p.x, p.y), efterTryck);
if (!fackla) {
  observera("telefonen", "ingen väggfackla i sikte med det här fröet");
} else {
  await telefon.page.evaluate((f) => window.djupet.onska(`m:${f[0]},${f[1]}`), fackla);
  // Vänta på kanTa, inte bara att F går: F går också vid en eldstad
  // (nara.go), och då lägger trycket facklan där i stället.
  const framme = await vantaPa("telefonen framför facklan", () => telefon.page.mainFrame(), () => !!window.djupet.spel()?.kanTa && !document.getElementById("taFacklan").disabled, null, 40);
  if (framme) {
    const fore = await telefon.page.evaluate(() => window.djupet.spel().borta?.length ?? 0);
    await telefon.page.click("#taFacklan");
    const tagen = await vantaPa("facklan tagen", () => telefon.page.mainFrame(), (n) => (window.djupet.spel().borta?.length ?? 0) > n && window.djupet.spel().fackla > 0.99, fore);
    if (tagen) logga("facklan är tagen och den egna är full");
    // Ett spelkort vänds upp, och ett tryck tar bort det.
    const kortet = await vantaPa("spelkortet för facklan", () => telefon.page.mainFrame(), () => !document.getElementById("spelkort").hidden && !!document.querySelector("#spelkort .okort.vand"), null, 5);
    if (kortet) logga("telefonen fick ett spelkort");
  }
  await bild("facklan");
  if (!(await telefon.page.evaluate(() => document.getElementById("spelkort").hidden))) {
    // Kortet glider undan av sig självt efter några sekunder. Hann det gå
    // innan trycket, som på en hårt belastad maskin, är det inget fynd
    // (docs/losa-tradar-2.md).
    await telefon.page.click("#spelkort .okort", { timeout: 8000 }).catch(async (e) => {
      const kvar = await telefon.page.evaluate(() => !document.getElementById("spelkort").hidden && !!document.querySelector("#spelkort .okort")).catch(() => false);
      if (kvar) fynna("telefonen", `spelkortet gick inte att trycka på: ${e.message.split("\n")[0]}`);
      else observera("telefonen", "spelkortet gled undan innan provet hann trycka på det");
    });
    const borta = await vantaPa("spelkortet borta efter ett tryck", () => telefon.page.mainFrame(), () => document.getElementById("spelkort").hidden, null, 3);
    if (borta) logga("ett tryck tog bort spelkortet");
  }
}

// Hjärtana och guldet syns, och en varelse i närheten anfalls med G.
const status = await telefon.page.evaluate(() => ({
  hjartan: document.querySelectorAll("#hjartan .hjarta").length,
  guld: document.getElementById("guldet").textContent,
}));
if (!status.hjartan || !status.guld) fynna("telefonen", `hjärtan eller guld syns inte: ${JSON.stringify(status)}`);
const varelse = await ramen(dator).evaluate(() => (window.djupet.spel().varelser || []).find((e) => e.liv > 0) ?? null);
if (varelse) {
  logga("spelledaren anfaller en varelse med G");
  await dator.page.keyboard.press("g");
  const anfall = await vantaPa("ett slag mot varelsen", () => ramen(dator), (id) => {
    const d = window.djupet;
    const jag = d.spel().vandrare.find((v) => v.nr === d.vy().du);
    return jag && jag.slag > 0;
  }, varelse.id, 20);
  if (anfall) logga("spelledaren slog mot varelsen");
} else {
  observera("spelledaren", "ingen varelse i sikte att anfalla med det här fröet");
}

logga("spelledaren byter nivå med Z och knappen");
const nivaFore = await ramen(dator).evaluate(() => window.djupet.niva());
await dator.page.keyboard.press("z");
await vanta(300);
const nivaZ = await ramen(dator).evaluate(() => window.djupet.niva());
if (nivaZ === nivaFore) fynna("spelledaren", `Z bytte inte nivå (${nivaFore})`);
await ramen(dator).click("#zoomIn");
await vanta(1300);
const nivaIn = await ramen(dator).evaluate(() => window.djupet.niva());
if (nivaIn === nivaZ) fynna("spelledaren", `knappen + bytte inte nivå (${nivaZ})`);
logga(`nivåerna: ${nivaFore}, ${nivaZ}, ${nivaIn}`);

// Minikartan syns, K och ett tryck på den öppnar pergamentet, ett
// högerklick sätter en nål, och K och krysset stänger det.
logga("spelledaren och telefonen öppnar pergamentet");
const mini = await ramen(dator).evaluate(() => window.djupet.minikartan() && !document.getElementById("minikartan").hidden);
if (!mini) fynna("spelledaren", "minikartan syns inte");
// Minikartan är rund: lika hög som bred, i canvasen och på skärmen.
for (const w of [dator, telefon]) {
  const f = w === dator ? ramen(dator) : telefon.page.mainFrame();
  const m = await f.evaluate(() => {
    const c = document.getElementById("minikartan"), r = c.getBoundingClientRect();
    return { b: c.width, h: c.height, rb: Math.round(r.width), rh: Math.round(r.height) };
  });
  if (m.b !== m.h || m.rb !== m.rh) fynna(w.namn, `minikartan är ${m.b} × ${m.h} i canvasen och ${m.rb} × ${m.rh} på skärmen`);
}
await dator.page.keyboard.press("k");
await vantaPa("pergamentet hos spelledaren", () => ramen(dator), () => window.djupet.pergamentet(), null, 5);
await telefon.page.click("#minikartan");
await vantaPa("pergamentet hos telefonen", () => telefon.page.mainFrame(), () => window.djupet.pergamentet(), null, 5);
await ramen(dator).click("#pergamentCanvas", { button: "right", position: { x: 760, y: 420 } });
await ramen(dator).click("#nalval button");
const nal = await vantaPa("nålen på pergamentet", () => ramen(dator), () => (window.djupet.spel().nalar || []).length > 0, null, 5);
if (nal) logga("spelledaren satte en nål");
// Loggen ligger inte över pergamentet (docs/provspelet-2.md).
for (const [w, f] of [[dator, ramen(dator)], [telefon, telefon.page.mainFrame()]]) {
  const syns = await f.evaluate(() => {
    const l = document.getElementById("loggen");
    return !l.hidden && getComputedStyle(l).display !== "none" && getComputedStyle(l).visibility !== "hidden";
  });
  if (syns) fynna(w.namn, "loggen syns ovanpå pergamentet");
}
await granska(dator, ramen(dator), "pergamentet");
await granska(telefon, telefon.page.mainFrame(), "pergamentet");
await bild("pergamentet");
await dator.page.keyboard.press("k");
await telefon.page.click("#stangPergamentet");
await vanta(300);
if (await ramen(dator).evaluate(() => window.djupet.pergamentet())) fynna("spelledaren", "K stängde inte pergamentet");
if (await telefon.page.evaluate(() => window.djupet.pergamentet())) fynna("telefonen", "krysset stängde inte pergamentet");

// Ryggsäcken: I öppnar den på datorn och knappen på telefonen, och I
// respektive krysset stänger den (docs/foremalen.md). På datorn har säcken
// inget kryss; ikonen stänger den.
logga("spelledaren och telefonen öppnar ryggsäcken");
// På datorn står ryggsäcken och dockan redan öppna i kolumnen.
if (!(await ramen(dator).evaluate(() => window.djupet.ryggsacken()))) fynna("spelledaren", "ryggsäcken stod inte öppen i kolumnen");
else {
  // Säcken ska synas utan att kolumnen rullas: mitt på säckens botten
  // ligger säcken själv, inte ikonerna eller något annat.
  const skymd = await ramen(dator).evaluate(() => {
    const sack = document.getElementById("ryggsacken");
    for (const id of ["sackYta"]) {
      const r = document.getElementById(id).getBoundingClientRect();
      const x = r.left + r.width / 2, y = r.top + r.height / 2;
      if (y > innerHeight) return id + " står under fönstrets kant";
      const har = document.elementFromPoint(x, y);
      if (!har || !sack.contains(har)) return id + " skyms av " + (har ? har.id || har.className || har.tagName : "inget");
    }
    return "";
  });
  if (skymd) fynna("spelledaren", "ryggsäcken syns inte i kolumnen: " + skymd);
  await ramen(dator).click("#oppnaSacken");
}
await vanta(300);
await dator.page.keyboard.press("i");
await vantaPa("ryggsäcken hos spelledaren", () => ramen(dator), () => window.djupet.ryggsacken() && !document.getElementById("ryggsacken").hidden, null, 5);
// Ett klick på något i säcken lämnar det kvar: säcken byggs bara om när
// något har dragits (docs/provspelet-3.md).
const iSacken = await ramen(dator).$("#sackYta .rs-sak, #sackYta .rs-fast");
if (!iSacken) observera("spelledaren", "inget i säcken att klicka på med det här fröet");
else {
  await iSacken.click();
  await vanta(500);
  if (!(await iSacken.evaluate((e) => e.isConnected))) fynna("spelledaren", "ett klick i säcken byggde om den");
  else logga("ett klick i säcken lämnar den som den är");
  await dator.page.keyboard.press("Escape");
}
await telefon.page.click("#oppnaSacken");
await vantaPa("ryggsäcken hos telefonen", () => telefon.page.mainFrame(), () => window.djupet.ryggsacken() && !document.getElementById("ryggsacken").hidden, null, 5);
await granska(dator, ramen(dator), "ryggsäcken");
await granska(telefon, telefon.page.mainFrame(), "ryggsäcken");
await bild("ryggsacken");
await dator.page.keyboard.press("i");
await telefon.page.click("#stangSacken");
await vanta(300);
if (await ramen(dator).evaluate(() => window.djupet.ryggsacken())) fynna("spelledaren", "I stängde inte ryggsäcken");
if (await telefon.page.evaluate(() => window.djupet.ryggsacken())) fynna("telefonen", "krysset stängde inte ryggsäcken");

// Dockan: P öppnar den på datorn och knappen på telefonen.
logga("spelledaren och telefonen öppnar dockan");
if (!(await ramen(dator).evaluate(() => window.djupet.dockan()))) fynna("spelledaren", "dockan stod inte öppen i kolumnen");
else await ramen(dator).click("#stangDockan");
await vanta(300);
await dator.page.keyboard.press("p");
await vantaPa("dockan hos spelledaren", () => ramen(dator), () => window.djupet.dockan() && !document.getElementById("dockan").hidden, null, 5);
await telefon.page.click("#oppnaDockan");
await vantaPa("dockan hos telefonen", () => telefon.page.mainFrame(), () => window.djupet.dockan() && !document.getElementById("dockan").hidden, null, 5);
// Loggen ligger inte över dockan (docs/provspelet-2.md): den döljs, eller
// står någon annanstans, som när dockan är i kolumnen.
for (const [w, f] of [[dator, ramen(dator)], [telefon, telefon.page.mainFrame()]]) {
  const over = await f.evaluate(() => {
    const l = document.getElementById("loggen"), d = document.getElementById("dockan");
    if (l.hidden || getComputedStyle(l).display === "none" || getComputedStyle(l).visibility === "hidden") return false;
    const a = d.getBoundingClientRect();
    return [...l.querySelectorAll("li")].filter((li) => li.offsetParent).some((li) => {
      const b = li.getBoundingClientRect();
      return b.width > 0 && a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
    });
  });
  if (over) fynna(w.namn, "loggen syns ovanpå dockan");
}
await granska(dator, ramen(dator), "dockan");
await granska(telefon, telefon.page.mainFrame(), "dockan");
await bild("dockan");
await dator.page.keyboard.press("p");
await telefon.page.click("#stangDockan");
await vanta(300);
if (await ramen(dator).evaluate(() => window.djupet.dockan())) fynna("spelledaren", "P stängde inte dockan");
if (await telefon.page.evaluate(() => window.djupet.dockan())) fynna("telefonen", "krysset stängde inte dockan");

// Fönstren (docs/kolumnen.md): spelledaren drar ut ryggsäcken ur kolumnen,
// knyter ihop den till en liten säck med ett dubbelklick och öppnar den
// igen med ett till på den lilla säcken, minimerar journalen
// och laddar om, och ställer tillbaka allt. Telefonen öppnar journalen som
// ett ark.
logga("spelledaren flyttar fönstren och telefonen öppnar journalen");
{
  const f = ramen(dator);
  if (!(await f.evaluate(() => window.djupet.ryggsacken()))) await dator.page.keyboard.press("i");
  await vanta(300);
  // Säcken har ingen text; halsen överst är handtaget.
  const huvud = await f.$("#ryggsacken .fonster-huvud");
  const b = huvud ? await huvud.boundingBox() : null;
  if (!b) fynna("spelledaren", "ryggsäcken har inget huvud att dra i");
  else {
    await dator.page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
    await dator.page.mouse.down();
    for (let i = 1; i <= 10; i++) await dator.page.mouse.move(b.x + b.width / 2 - i * 60, b.y + b.height / 2 + i * 10);
    await dator.page.mouse.up();
    await vanta(300);
    const ute = await f.evaluate(() => {
      const r = document.getElementById("ryggsacken");
      return r.classList.contains("fonster-fri") && r.parentElement?.id === "vandringen";
    });
    if (!ute) fynna("spelledaren", "ryggsäcken gick inte att dra ut ur kolumnen");
    // Mitt på vänster sida: säcken är rund, och föremålen ligger mest i mitten.
    const yta = await f.evaluate(() => document.getElementById("sackYta").getBoundingClientRect().height);
    await f.dblclick("#sackYta", { position: { x: 24, y: Math.round(yta / 2) } });
    await vanta(300);
    const liten = await f.evaluate(() => {
      const r = document.getElementById("ryggsacken");
      return r.classList.contains("fonster-min") ? r.getBoundingClientRect().width : 0;
    });
    if (!liten || liten > 120) fynna("spelledaren", `ett dubbelklick knöt inte ihop ryggsäcken till en liten säck (${Math.round(liten)})`);
    await f.dblclick("#ryggsacken .fonster-huvud");
    await vanta(300);
    const oppen = await f.evaluate(() => !document.getElementById("ryggsacken").classList.contains("fonster-min"));
    if (!oppen) fynna("spelledaren", "ett dubbelklick på den lilla säcken öppnade den inte");
  }
  if (await f.evaluate(() => document.getElementById("journalen").hidden)) await dator.page.keyboard.press("j");
  await f.click("#journalen .fonster-min-knapp");
  await bild("fonstren");
  // Bara spelarsidan i skalets ram laddas om, så att kvällen går vidare.
  await ramen(dator).evaluate(() => location.reload()).catch(() => {});
  await vanta(1500);
  const tillbaka = await vantaPa("vandringen efter omladdningen", () => ramen(dator), () => !document.getElementById("vandringen").hidden, null, 30);
  if (tillbaka) {
    await vanta(1000);
    const lage = await ramen(dator).evaluate(() => ({
      min: document.getElementById("journalen").classList.contains("fonster-min"),
      fri: document.getElementById("ryggsacken").classList.contains("fonster-fri"),
    }));
    if (!lage.min) fynna("spelledaren", "journalen var inte minimerad efter omladdningen");
    if (!lage.fri) fynna("spelledaren", "ryggsäcken stod inte kvar där den drogs efter omladdningen");
    await ramen(dator).click("#stallTillbaka");
    await vanta(300);
    const ater = await ramen(dator).evaluate(() => document.getElementById("ryggsacken").parentElement?.id === "kolumnen" && !document.getElementById("journalen").classList.contains("fonster-min"));
    if (!ater) fynna("spelledaren", "Ställ tillbaka satte inte fönstren på sina platser");
  }
  await telefon.page.click("#oppnaJournalen");
  await vanta(400);
  const ark = await telefon.page.evaluate(() => {
    const j = document.getElementById("journalen");
    const r = j.getBoundingClientRect();
    return !j.hidden && r.height > 40 && r.bottom <= window.innerHeight + 1 && j.querySelectorAll("li").length > 0;
  });
  if (!ark) fynna("telefonen", "journalen öppnades inte som ett ark med raderna");
  await granska(telefon, telefon.page.mainFrame(), "journalen");
  await telefon.page.click("#stangJournalen");
}

// Spelledaren ristar ett tecken med R, och telefonen med knappen.
logga("spelledaren och telefonen ristar ett tecken");
await dator.page.keyboard.press("r");
await ramen(dator).click("#teckenval button");
const tecknet = await vantaPa("tecknet hos spelledaren", () => ramen(dator), () => (window.djupet.spel().tecken || []).length > 0, null, 5);
await telefon.page.click("#rista");
await telefon.page.click("#teckenval button");
const tecknetT = await vantaPa("tecknet hos telefonen", () => telefon.page.mainFrame(), () => (window.djupet.spel().tecken || []).length > 0, null, 5);
if (tecknet && tecknetT) logga("båda ristade ett tecken");
await granska(dator, ramen(dator), "tecknet");
await granska(telefon, telefon.page.mainFrame(), "tecknet");
await bild("tecknet");

// De står långt isär, så telefonen får inte spelledaren förrän hen syns.
const andra = await telefon.page.evaluate(() => {
  const d = window.djupet;
  const a = (d.spel()?.vandrare || []).find((w) => w.nr !== d.vy().du && !w.uppe);
  return a ? { x: a.x, y: a.y, syns: d.serNu(a.x, a.y) } : null;
});
if (andra && !andra.syns) fynna("telefonen", `får spelledaren på ${andra.x},${andra.y} utan att se hen`);
else logga(andra ? "telefonen ser spelledaren" : "telefonen ser inte spelledaren, som står långt bort");

// Hur lång tid en bildruta tar på telefonen, medan kartan ritas.
const ms = await telefon.page.evaluate(() => new Promise((klar) => {
  let n = 0;
  const start = performance.now();
  const steg = () => (++n < 60 ? requestAnimationFrame(steg) : klar((performance.now() - start) / n));
  requestAnimationFrame(steg);
}));
logga(`en bildruta på telefonen tar ${ms.toFixed(1)} ms`);
// Chromium ritar WebGL i programvara här, långsammare än en riktig telefon,
// så en långsam bildruta är en observation och inget fynd.
if (ms > 40) observera("telefonen", `en bildruta tar ${ms.toFixed(1)} ms`);
await granska(telefon, telefon.page.mainFrame(), "vandringen");
await granska(dator, ramen(dator), "vandringen");
await bild("vandringen");

// --- Omladdningarna ---------------------------------------------------

logga("spelledaren laddar om skalet mitt i vandringen");
const fore = await vandrarna(telefon.page.mainFrame());
await dator.page.reload();
const tillbaka = await vantaPa("spelledaren tillbaka i vandringen", () => ramen(dator),
  () => !!window.djupet?.vy() && !document.getElementById("vandringen").hidden && window.djupet.vy().du >= 0, null, 60);
if (tillbaka) {
  const efter = await vandrarna(ramen(dator));
  if (efter.jag.x !== efterTangent.x || efter.jag.y !== efterTangent.y) {
    fynna("spelledaren", `står på ${efter.jag.x},${efter.jag.y} efter omladdningen, stod på ${efterTangent.x},${efterTangent.y}`);
  }
}
const gar = await vantaPa("takten går igen hos telefonen", () => telefon.page.mainFrame(),
  (t) => document.getElementById("lage").hidden && window.djupet.vy().du >= 0 && !window.djupet.vy().pausad && window.djupet.vy().takt > t + 10, fore.takt, 60);
if (gar) logga("vandringen fortsätter efter omladdningen");
if (nal && !(await ramen(dator).evaluate(() => (window.djupet.spel().nalar || []).length))) fynna("spelledaren", "nålen var borta efter omladdningen");
const efterOmladdning = (await vandrarna(telefon.page.mainFrame())).jag;
if (!efterOmladdning || !fore.jag) {
  fynna("telefonen", `har ingen egen vandrare: före ${JSON.stringify(fore)}, efter ${JSON.stringify(await telefon.page.evaluate(() => ({ vy: window.djupet.vy(), antal: window.djupet.spel()?.vandrare?.length })))}`);
} else if (efterOmladdning.x !== fore.jag.x || efterOmladdning.y !== fore.jag.y) {
  // Telefonen kan ha gått klart till rutan under tiden; den ska inte ha
  // flyttats till något annat.
  logga(`telefonen står på ${efterOmladdning.x},${efterOmladdning.y}, stod på ${fore.jag.x},${fore.jag.y}`);
}
await bild("efter-omladdningen");

// --- Upp ----------------------------------------------------------------

logga("båda går till sin ingång och upp");
for (const [w, fran] of [[dator, () => ramen(dator)], [telefon, () => telefon.page.mainFrame()]]) {
  await fran().evaluate(() => {
    const j = window.djupet.spel().vandrare.find((v) => v.nr === window.djupet.vy().du);
    window.djupet.onska(`m:${j.ingang[0]},${j.ingang[1]}`);
  });
  const framme = await vantaPa(`${w.namn} vid sin ingång`, fran, () => !document.getElementById("gaUpp").disabled, null, 40);
  if (framme) await fran().click("#gaUpp");
}
const slut = await vantaPa("slutet", () => telefon.page.mainFrame(), () => !document.getElementById("slutet").hidden, null, 20);
if (slut) logga("båda är uppe och vandringen är slut");
// Krönikan: kartan, en spalt per vandrare och hur det slutade, också
// efter en omladdning.
const kronikan = () => !!document.querySelector("#kronikan .kronika-karta") && document.querySelectorAll("#kronikan .kronika-slut").length === 2;
if (await vantaPa("krönikan hos telefonen", () => telefon.page.mainFrame(), kronikan, null, 10)) logga("telefonen ser krönikan");
if (await vantaPa("krönikan hos spelledaren", () => ramen(dator), kronikan, null, 10)) logga("spelledaren ser krönikan");
await granska(telefon, telefon.page.mainFrame(), "slutet");
await granska(dator, ramen(dator), "slutet");
await bild("slutet");
await telefon.page.reload();
if (await vantaPa("krönikan efter omladdningen", () => telefon.page.mainFrame(), kronikan, null, 60)) logga("krönikan finns kvar efter en omladdning");
await ramen(dator).click("#tillLobbyn");
await vantaPa("lobbyn igen", () => telefon.page.mainFrame(), () => !document.getElementById("lobbyn").hidden);
if (!(await telefon.page.evaluate(() => document.getElementById("intro").hidden))) fynna("telefonen", "introt kom igen i lobbyn");

logga("telefonen laddar om");
await telefon.page.reload();
const namnIgen = await vantaPa("telefonens plats igen", () => telefon.page.mainFrame(), () => document.querySelector(".prick.du .namn")?.textContent, null, 60);
if (namnIgen !== namn) fynna("telefonen", `har ${namnIgen} efter sin omladdning, hade ${namn}`);
await new Promise((r) => setTimeout(r, 1000));
if (!(await telefon.page.evaluate(() => document.getElementById("intro").hidden))) fynna("telefonen", "introt kom igen efter omladdningen");

// --- Natten -----------------------------------------------------------

// En andra vandring med provlängden på natten (data/natten.json,
// docs/losa-tradar-2.md) och Möten Ofta, så att ljusschaktet ligger nära.
// Spelledaren går upp vid ljusschaktet efter dånet, och telefonen blir kvar
// när det gryr.
logga("spelledaren väljer en kort natt och går ner igen");
const provMinuter = JSON.parse(fs.readFileSync(path.join(rot, "data", "natten.json"), "utf8")).natten.prov_minuter;
await ramen(dator).goto(bas + "/vardsida.html").catch(() => {});
await vantaPa("värdsidan", () => ramen(dator), () => !!document.getElementById("natt")?.options.length);
await ramen(dator).selectOption("#mote", "ofta");
await vantaPa("Möten sparat", () => ramen(dator), () => document.getElementById("sparat").textContent !== "", null, 5);
// Provlängden finns inte bland valen; den läggs till som ett val här.
await ramen(dator).evaluate((n) => {
  const s = document.getElementById("natt");
  s.append(new Option(String(n), String(n)));
  s.value = String(n);
  s.dispatchEvent(new Event("change"));
}, provMinuter);
await vantaPa("natten sparad", () => ramen(dator), () => document.getElementById("sparat").textContent !== "", null, 5);
await ramen(dator).click('a[data-t="ga_in"]');
await vantaPa("spelledarens plats igen", () => ramen(dator), () => !!document.querySelector(".prick.du"));
await telefon.page.click("#redo");
await ramen(dator).click("#redo");
await vantaPa("Båda är redo igen", () => telefon.page.mainFrame(), (t) => document.getElementById("redoText").textContent === t, spelartext.alla_redo);
await ramen(dator).click("#gaNer");
await vantaPa("natten på telefonen", () => telefon.page.mainFrame(), () => !!window.djupet.spel()?.natt);
const nattFore = await telefon.page.evaluate(() => window.djupet.spel()?.natt?.kvar ?? 0);
await new Promise((r) => setTimeout(r, 3000));
const nattEfter = await telefon.page.evaluate(() => window.djupet.spel()?.natt?.kvar ?? 0);
if (!(nattEfter < nattFore && nattFore <= 1)) fynna("telefonen", `bågen krymper inte: ${nattFore} och sedan ${nattEfter}`);
else logga(`bågen krymper: ${nattFore.toFixed(3)} och sedan ${nattEfter.toFixed(3)}`);
// Dånet: det stora kortet, skakningen och ljusschaktet, hos båda.
const kortet = (t) => !!document.getElementById("storkort") && !document.getElementById("storkort").hidden && document.getElementById("storkort").innerText.toLowerCase().includes(t);
const danet = spelartext.kort_danet.toLowerCase();
// Spelledaren först, så att hen kan börja gå mot ljusschaktet direkt: det
// öppnas bara en tredjedel av den korta natten före gryningen.
for (const [w, fran] of [[dator, () => ramen(dator)], [telefon, () => telefon.page.mainFrame()]]) {
  const sag = await vantaPa(`dånet hos ${w.namn}`, fran, (t) => {
    const n = window.djupet.spel()?.natt;
    const storkort = document.getElementById("storkort");
    const kort = !!storkort && !storkort.hidden && storkort.innerText.toLowerCase().includes(t);
    return n?.danat && n.schakt && kort ? { skakar: document.getElementById("vandringen").classList.contains("skakar"), schakt: n.schakt } : null;
  }, danet, provMinuter * 60);
  if (!sag) fynna(w.namn, "djupet dånade inte, eller inget stort kort eller ljusschakt");
  else {
    if (w === dator) await ramen(dator).evaluate(([x, y]) => window.djupet.onska(`m:${x},${y}`), sag.schakt);
    logga(`${w.namn} ser dånet och ljusschaktet vid ${sag.schakt.join(",")}`);
    if (!sag.skakar) fynna(w.namn, "kartan skakade inte när djupet dånade");
  }
}
await bild("danet");
// Spelledaren går till ljusschaktet och upp där.
const schakt = await ramen(dator).evaluate(() => window.djupet.spel()?.natt?.schakt);
if (schakt) {
  await ramen(dator).evaluate(([x, y]) => window.djupet.onska(`m:${x},${y}`), schakt);
  const vid = await vantaPa("spelledaren vid ljusschaktet", () => ramen(dator), () => !document.getElementById("gaUpp").disabled && !!window.djupet.spel()?.paUppgang, null, provMinuter * 60);
  if (vid) {
    // Knappen kan hinna bli grå mellan kollen och klicket, om vandraren
    // flyttas en takt; då önskar provet upp direkt.
    try {
      await ramen(dator).click("#gaUpp", { timeout: 5000 });
    } catch {
      logga("OBS spelledaren: Gå upp hann bli grå, provet önskar upp direkt");
      await ramen(dator).evaluate(() => window.djupet.onska("upp"));
    }
    logga("spelledaren gick upp vid ljusschaktet");
  } else fynna("spelledaren", "kom inte fram till ljusschaktet före gryningen");
}
// Gryningen: telefonen blir kvar, med det stora kortet, och krönikan säger det.
const gryr = spelartext.kort_gryningen.toLowerCase();
if (await vantaPa("gryningen hos telefonen", () => telefon.page.mainFrame(), kortet, gryr, provMinuter * 60)) logga("det gryr, och telefonen blir kvar");
else fynna("telefonen", "fick inte kortet när det grydde");
if (await vantaPa("krönikan efter natten", () => telefon.page.mainFrame(), kronikan, null, 20)) {
  const slutet = await telefon.page.evaluate(() => [...document.querySelectorAll("#kronikan .kronika-slut")].map((e) => e.innerText).join(" | "));
  const kvarText = spelartext.kronika_kvar_djupet, schaktText = spelartext.kronika_upp_schaktet;
  if (!slutet.includes(kvarText)) fynna("telefonen", `krönikan säger inte ”${kvarText}”: ${slutet}`);
  if (schakt && !slutet.includes(schaktText)) fynna("telefonen", `krönikan säger inte ”${schaktText}”: ${slutet}`);
} else fynna("telefonen", "ingen krönika efter gryningen");
await granska(telefon, telefon.page.mainFrame(), "gryningen");
await bild("gryningen");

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
