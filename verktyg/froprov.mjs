// Provet av samma frö (docs/samma-fro.md): ger simuleringen samma
// vandring som provläget i webbläsaren? För varje frö spelar
// simuleringen en vandring med två AI-vandrare och skriver ett avtryck per
// takt (-avtryck, avtryck.go). Sedan går samma frö i Chromium, först med
// den lokala servern och sedan i skalet med WebAssembly, med en åskådare
// som tittar. Provet hämtar avtrycken från värdsidan och jämför dem takt
// för takt. Vid den första takt som skiljer skriver det läget i båda.
//
//   node verktyg/froprov.mjs [mapp] [frö …]
//
// Förval är mappen froprov/ och fröna 7, 23 och 101. Natten är provlängden
// (prov_minuter i data/natten.json) och mötesläget Ofta, så att det tar
// några minuter per frö. Provet slutar med 1 om något skilde. Kräver Node
// 22, Go och Playwright med Chromium (README).
import { execFileSync, spawn } from "node:child_process";
import { createRequire } from "node:module";
import fs from "node:fs";
import http from "node:http";
import net from "node:net";
import path from "node:path";
import { fileURLToPath } from "node:url";

const rot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const mapp = path.resolve(process.argv[2] || "froprov");
const froen = process.argv.slice(3).map(Number).filter((f) => f > 0);
if (!froen.length) froen.push(7, 23, 101);
const mote = "ofta";
const natt = JSON.parse(fs.readFileSync(path.join(rot, "data", "natten.json"), "utf8")).natten.prov_minuter;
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
const fynna = (s) => {
  fynd.push(s);
  logga(`FYND ${s}`);
};
const vanta = (ms) => new Promise((r) => setTimeout(r, ms));

logga("bygger klienten, programmet och sidan …");
execFileSync("npm", ["run", "--silent", "--prefix", "klient", "bygg"], { cwd: rot, stdio: "inherit" });
const program = path.join(mapp, "djupet");
execFileSync("go", ["build", "-o", program, "."], { cwd: rot, stdio: "inherit" });
execFileSync(path.join(rot, "verktyg", "bygg-sida.sh"), [sidmapp], { cwd: rot, stdio: "inherit" });

// Sidan lämnas ut här, som Pages gör.
const typer = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".wasm": "application/wasm", ".json": "application/json" };
const sidserver = http.createServer((req, res) => {
  const vag = decodeURIComponent(new URL(req.url, "http://x").pathname);
  const fil = path.join(sidmapp, vag.endsWith("/") ? vag + "index.html" : vag);
  if (!fil.startsWith(sidmapp) || !fs.existsSync(fil) || fs.statSync(fil).isDirectory()) {
    res.writeHead(404).end();
    return;
  }
  res.writeHead(200, { "Content-Type": typer[path.extname(fil)] || "application/octet-stream", "Cache-Control": "no-store" });
  fs.createReadStream(fil).pipe(res);
});
await new Promise((r) => sidserver.listen(0, "127.0.0.1", r));
const sidbas = `http://127.0.0.1:${sidserver.address().port}`;

const browser = await chromium.launch();
const servrar = [];

function stang(kod) {
  fs.writeFileSync(path.join(mapp, "rapport.txt"), rapport.join("\n") + "\n");
  for (const s of servrar) s.kill();
  sidserver.close();
  browser.close().catch(() => {});
  process.exit(kod);
}

const ledigPort = () =>
  new Promise((r) => {
    const s = net.createServer();
    s.listen(0, "127.0.0.1", () => {
      const p = s.address().port;
      s.close(() => r(p));
    });
  });

// simulera spelar fröet i simuleringen och ger avtrycken som värdsidan
// ger dem: {forsta, avtryck, lage}.
function simulera(fro) {
  const fil = path.join(mapp, `simulering-${fro}.txt`);
  execFileSync(program, ["-simulera", "1", "-ai", "2", "-fro", String(fro), "-mote", mote, "-natt", String(natt), "-avtryck", fil], { cwd: rot, stdio: "ignore" });
  const rader = fs.readFileSync(fil, "utf8").trim().split("\n");
  const a = { fro, forsta: 0, avtryck: [], lage: {} };
  for (const rad of rader.slice(1)) {
    const [takt, h, ...lage] = rad.split(" ");
    if (!a.avtryck.length) a.forsta = Number(takt);
    a.avtryck.push(parseInt(h, 16));
    if (lage.length) a.lage[takt] = lage.join(" ");
  }
  return a;
}

// startaServer startar den lokala servern med fröet, och väntar tills
// den lyssnar.
async function startaServer(fro) {
  const port = await ledigPort();
  const inst = path.join(mapp, `installningar-${fro}.json`);
  fs.writeFileSync(inst, JSON.stringify({ sallskap: "tvaai", franvaro: 0, sprak: "sv", mote, personlighet: "slump" }));
  const s = spawn(program, ["-fro", String(fro), "-natt", String(natt), "-addr", `127.0.0.1:${port}`, "-installningar", inst], { cwd: rot });
  servrar.push(s);
  const logg = fs.createWriteStream(path.join(mapp, `server-${fro}.txt`));
  s.stdout.pipe(logg);
  s.stderr.pipe(logg);
  await new Promise((klar, fel) => {
    s.stdout.on("data", (d) => String(d).includes("är öppet") && klar());
    s.on("exit", (kod) => fel(new Error(`servern för ${fro} stängde (${kod})`)));
  });
  return `http://127.0.0.1:${port}`;
}

// vantaPa väntar tills fn är sant, högst så många sekunder.
async function vantaPa(vad, fran, fn, arg, sekunder = 30) {
  const slut = Date.now() + sekunder * 1000;
  for (;;) {
    const v = await fran()
      .evaluate(fn, arg)
      .catch(() => null);
    if (v) return v;
    if (Date.now() > slut) throw new Error(`väntade förgäves på ${vad}`);
    await vanta(250);
  }
}

// iWebblasaren spelar fröet i Chromium och ger avtrycken. Med skalet är
// värdsidan ramen i skalet; annars sidan själv.
async function iWebblasaren(fro, skalet) {
  const bas = skalet ? sidbas : await startaServer(fro);
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 } });
  await ctx.addInitScript(() => localStorage.setItem("djupet-intro", "1"));
  const page = await ctx.newPage();
  page.on("pageerror", (e) => fynna(`${fro}: skriptfel: ${e.message}`));
  page.on("dialog", (d) => d.accept());
  const ramen = () => (skalet ? page.frames().find((f) => f !== page.mainFrame()) || page.mainFrame() : page.mainFrame());
  try {
    await page.goto(bas + (skalet ? "/" : "/vardsida.html"));
    await vantaPa("värdsidan", ramen, () => !!window.djupetVard && !!document.getElementById("natt")?.options.length, null, 60);
    // Sällskapet, mötesläget och natten. Provlängden finns inte bland
    // valen och läggs till som ett val, som i webbläsarprovet.
    const valj = async (id, varde) => {
      await ramen().evaluate(
        ([id, v]) => {
          const s = document.getElementById(id);
          if (![...s.options].some((o) => o.value === v)) s.append(new Option(v, v));
          s.value = v;
          s.dispatchEvent(new Event("change"));
        },
        [id, varde],
      );
      await vantaPa(`${id} sparat`, ramen, ([id, v]) => window.djupetVard.status().then((s) => String(s.installningar[id]) === v), [id, varde], 10);
    };
    await valj("sallskap", "tvaai");
    await valj("mote", mote);
    await valj("natt", String(natt));
    await ramen().fill("#frotNasta", String(fro));
    await ramen().click("#anvandFro");
    await vantaPa("fröet", ramen, (f) => window.djupetVard.status().then((s) => s.fro.nasta === f), fro, 10);
    await ramen().evaluate(() => document.getElementById("gaNer").click());
    await vantaPa("vandringen", ramen, () => window.djupetVard.status().then((s) => s.fas === "omgang"), null, 10);
    // En åskådare tittar på den första, som från Titta på värdsidan.
    await ramen().goto(bas + "/?titta=0");
    await vantaPa("åskådaren", ramen, () => !!window.djupet?.vy()?.fas, null, 30);
    await vantaPa("slutet", ramen, () => window.djupet.vy()?.fas === "slut", null, natt * 60 + 120);
    await ramen().goto(bas + "/vardsida.html");
    await vantaPa("värdsidan igen", ramen, () => !!window.djupetVard, null, 30);
    return await ramen().evaluate(() => window.djupetVard.avtryck());
  } finally {
    await ctx.close();
  }
}

// jamfor jämför avtrycken med simuleringens och säger var de skiljer.
function jamfor(namn, sim, a) {
  if (a.fro !== sim.fro) {
    fynna(`${sim.fro}: ${namn} gick med fröet ${a.fro}`);
    return;
  }
  const n = Math.max(sim.avtryck.length, a.avtryck.length);
  for (let i = 0; i < n; i++) {
    const ts = sim.forsta + i;
    const ta = a.forsta + i;
    if (ts !== ta || sim.avtryck[i] !== a.avtryck[i]) {
      const tio = Math.ceil(Math.max(ts, ta) / 10) * 10;
      const fore = tio - 10;
      fynna(`${sim.fro}: ${namn} skiljer sig från simuleringen i takt ${ts} (${sim.avtryck.length} och ${a.avtryck.length} takter)`);
      for (const t of [fore, tio]) {
        logga(`  takt ${t} simuleringen: ${sim.lage[t] ?? "–"}`);
        logga(`  takt ${t} ${namn}: ${a.lage?.[t] ?? "–"}`);
      }
      return;
    }
  }
  logga(`${sim.fro}: ${namn} är som simuleringen, ${n} takter`);
}

try {
  for (const fro of froen) {
    logga(`fröet ${fro}: simuleringen …`);
    const sim = simulera(fro);
    for (const [namn, skalet] of [["servern", false], ["skalet", true]]) {
      logga(`fröet ${fro}: ${namn} …`);
      const a = await iWebblasaren(fro, skalet);
      fs.writeFileSync(path.join(mapp, `${namn}-${fro}.json`), JSON.stringify(a));
      jamfor(namn, sim, a);
    }
  }
} catch (e) {
  fynna(`provet: ${e.message}`);
}
logga(fynd.length ? `${fynd.length} fynd.` : "Samma frö gav samma vandring överallt.");
stang(fynd.length ? 1 : 0);
