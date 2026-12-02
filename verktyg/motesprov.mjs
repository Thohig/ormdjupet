// Mötesprovet: provar i Chromium det webbläsarprovet inte når, eftersom
// dess vandrare aldrig möts: det stora kortet vid mötet, gåvorna, och
// mötet, gåvan och närmast i krönikan. Servern startas med -provmote
// (provmote.go), som ställer den andra vandraren när ni går ner, så att
// inget hänger på slumpen:
//
// - mote: den andra börjar bakom en mur och går fram till den första. Båda
//   ska få det stora kortet, den ena ger den andra ett föremål och guld,
//   och krönikan ska säga att de möttes och vad som gavs.
// - nara: de står nära men bakom en mur och ser aldrig varandra.
//   Krönikan ska säga hur nära de var, och ingen ska få kortet om mötet.
//
// Båda går samtidigt, på var sin server, med en dator och en telefon som
// spelar var sin vandrare. Det tar ungefär en minut.
//
//   node verktyg/motesprov.mjs [mapp] [sv|en]
//
// Mappen (förval motesprov/) får bilderna och rapport.txt. Provet slutar
// med 1 om något hittades. Kräver Node 22, Go och Playwright med Chromium
// (README).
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
// fast är den längsta biten av texten utan {namn}, för att känna igen en
// text med namn eller tal i.
const fast = (nyckel) => text[nyckel].split(/\{[a-z]+\}/).sort((a, b) => b.length - a.length)[0].trim();
const har = (rader, nyckel) => rader.some((t) => t.includes(fast(nyckel)));

// Klienten och programmet byggs här, som starta.sh gör.
logga("bygger klienten och programmet …");
execFileSync("npm", ["run", "--silent", "--prefix", "klient", "bygg"], { cwd: rot, stdio: "inherit" });
const program = path.join(mapp, "djupet");
execFileSync("go", ["build", "-o", program, "."], { cwd: rot, stdio: "inherit" });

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

// starta startar servern med provet av mötet, och väntar tills den
// lyssnar.
async function starta(sort) {
  const port = await ledigPort();
  const inst = path.join(mapp, `installningar-${sort}.json`);
  fs.writeFileSync(inst, JSON.stringify({ sallskap: "tva", franvaro: 0, sprak, mote: "ibland", personlighet: "slump" }));
  const s = spawn(program, ["-provmote", sort, "-sprak", sprak, "-addr", `127.0.0.1:${port}`, "-installningar", inst], { cwd: rot });
  servrar.push(s);
  const logg = fs.createWriteStream(path.join(mapp, `server-${sort}.txt`));
  s.stdout.pipe(logg);
  s.stderr.pipe(logg);
  await new Promise((klar, fel) => {
    s.stdout.on("data", (d) => String(d).includes("är öppet") && klar());
    s.on("exit", (kod) => fel(new Error(`servern för ${sort} stängde (${kod})`)));
  });
  return `http://127.0.0.1:${port}`;
}

// webblasare öppnar en sida, utan introt, och fångar det som går fel i den.
const kontexter = [];
async function webblasare(namn, opt) {
  const ctx = await browser.newContext(opt);
  kontexter.push(ctx);
  await ctx.addInitScript(() => localStorage.setItem("djupet-intro", "1"));
  const page = await ctx.newPage();
  page.on("pageerror", (e) => fynna(namn, `skriptfel: ${e.message}`));
  page.on("console", (m) => {
    // Webbläsaren skriver 404 för ikonen, som sidorna inte har, i konsolen.
    if ((m.location().url ?? "").endsWith("favicon.ico")) return;
    if (m.type() === "error" || (m.type() === "warning" && m.text().startsWith("THREE."))) fynna(namn, `konsolen: ${m.text()}`);
  });
  page.on("response", (r) => {
    if (r.status() >= 400 && !r.url().endsWith("favicon.ico")) fynna(namn, `${r.status()} ${r.url()}`);
  });
  return page;
}

// vantaPa väntar tills fn är sant på sidan, högst så många sekunder.
async function vantaPa(page, fn, arg, sekunder = 30) {
  const slut = Date.now() + sekunder * 1000;
  for (;;) {
    const v = await page.evaluate(fn, arg).catch(() => null);
    if (v) return v;
    if (Date.now() > slut) return null;
    await vanta(250);
  }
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

// stortKort är rubriken på det stora kortet som står, i små bokstäver,
// eller "". Den körs på sidan, med page.evaluate(stortKort).
const stortKort = () => {
  const s = document.getElementById("storkort");
  return s && !s.hidden ? s.innerText.trim().split("\n")[0].toLowerCase() : "";
};
const kronikanFinns = () => !!document.querySelector("#kronikan .kronika-karta") && document.querySelectorAll("#kronikan .kronika-slut").length === 2;

// prova spelar provet sort med en dator och en telefon och ger det de
// såg: om de fick kortet om mötet och raderna mitt i krönikan.
async function prova(sort) {
  const bas = await starta(sort);
  const sidor = [
    { vem: `${sort} dator`, page: await webblasare(`${sort} dator`, { viewport: { width: 1440, height: 900 } }) },
    { vem: `${sort} telefon`, page: await webblasare(`${sort} telefon`, { ...devices["iPhone 13"], defaultBrowserType: undefined }) },
  ];
  // Datorn kommer först och får plats 0, den som har något att ge.
  for (const s of sidor) {
    await s.page.goto(bas + "/");
    if (!(await vantaPa(s.page, () => !!document.querySelector(".prick.du")))) {
      fynna(s.vem, "fick ingen plats");
      return null;
    }
  }
  for (const [i, s] of sidor.entries()) {
    await s.page.click(`.klasskort[data-klass="${i ? "tjuv" : "legoknekt"}"]`);
    await vantaPa(s.page, () => !!document.querySelector(".klasskort.vald"));
    await s.page.click("#redo");
  }
  await vantaPa(sidor[0].page, () => window.djupet.spel()?.allaRedo);
  const svar = await fetch(`${bas}/spelledare/ner`, { method: "POST", headers: { "X-Spelledare": "1" } });
  if (!svar.ok) {
    fynna(sort, `Gå ner svarade ${svar.status}`);
    return null;
  }
  for (const s of sidor) {
    if (!(await vantaPa(s.page, () => window.djupet.vy()?.fas === "omgang" && !!window.djupet.spel()?.vandrare))) fynna(s.vem, "kom inte ner");
  }

  // Viskningen: den andra dog när ni gick ner, och den första går dit och
  // får hens sista ord, i loggen och på ett kort (docs/losa-tradar-2.md).
  if (sort === "viskning") {
    const dod = await sidor[1].page.evaluate(() => {
      const s = window.djupet.spel();
      const jag = s.vandrare.find((v) => v.nr === window.djupet.vy().du);
      return jag.dod ? [jag.x, jag.y] : null;
    });
    if (!dod) {
      fynna(sort, "den andra dog inte när ni gick ner");
      return null;
    }
    await sidor[0].page.evaluate(([x, y]) => window.djupet.onska(`m:${x},${y}`), dod);
    const viskar = fast("viskning_tyst");
    const fick = await vantaPa(sidor[0].page, (t) => (window.djupet.spel()?.logg ?? []).some((r) => r.includes(t)), viskar, 30);
    if (!fick) fynna(sort, `datorn fick ingen viskning (${viskar})`);
    else logga(`${sort}: datorn fick viskningen`);
    await sidor[0].page.screenshot({ path: path.join(mapp, "viskning-dator.png") });
    await granska(sidor[0].vem, sidor[0].page, "viskningen");
    // Hem och upp, och krönikan kommer.
    await sidor[0].page.evaluate(() => {
      const s = window.djupet.spel();
      const jag = s.vandrare.find((v) => v.nr === window.djupet.vy().du);
      window.djupet.onska(`m:${jag.ingang[0]},${jag.ingang[1]}`);
    });
    await vantaPa(sidor[0].page, () => {
      const s = window.djupet.spel();
      const jag = s.vandrare.find((v) => v.nr === window.djupet.vy().du);
      return jag.x === jag.ingang[0] && jag.y === jag.ingang[1];
    }, null, 30);
    await sidor[0].page.evaluate(() => window.djupet.onska("upp"));
    for (const s of sidor) if (!(await vantaPa(s.page, kronikanFinns, null, 30))) fynna(s.vem, "ingen krönika efter viskningen");
    return { viskning: !!fick };
  }

  // Mötet: kortet hos båda, en bild, och gåvorna.
  const motes = text.kort_motet.toLowerCase();
  const motet = [false, false];
  if (sort === "mote") {
    // Telefonen går fram till rutan bredvid datorn, som är hens ingång.
    await vanta(3000);
    await sidor[1].page.evaluate(() => {
      const s = window.djupet.spel();
      const jag = s.vandrare.find((v) => v.nr === window.djupet.vy().du);
      window.djupet.onska(`m:${jag.ingang[0]},${jag.ingang[1]}`);
    });
    for (const [i, s] of sidor.entries()) {
      motet[i] = !!(await vantaPa(
        s.page,
        (m) => {
          const k = document.getElementById("storkort");
          return !!k && !k.hidden && k.innerText.toLowerCase().includes(m);
        },
        motes,
        20,
      ));
    }
    await vanta(1500); // kortet vänds upp
    for (const s of sidor) await s.page.screenshot({ path: path.join(mapp, `${s.vem.replace(" ", "-")}-motet.png`) });
    for (const s of sidor) await granska(s.vem, s.page, "mötet");
    const id = await sidor[0].page.evaluate(() => window.djupet.spel()?.ryggsack?.[0]?.id);
    if (!id) fynna(sort, "den första har inget föremål att ge");
    // Telefonen står bredvid när den har kommit fram till sin ingång.
    await vantaPa(sidor[1].page, () => {
      const s = window.djupet.spel();
      const jag = s.vandrare.find((v) => v.nr === window.djupet.vy().du);
      return jag.x === jag.ingang[0] && jag.y === jag.ingang[1];
    }, null, 30);
    await sidor[0].page.evaluate((id) => window.djupet.onska("ge:" + id), id);
    if (await vantaPa(sidor[1].page, (id) => (window.djupet.spel()?.ryggsack ?? []).some((f) => f.id === id), id, 10)) logga(`${sort}: telefonen fick föremålet`);
    else fynna(sort, "telefonen fick inte föremålet");
    await sidor[0].page.evaluate(() => window.djupet.onska("gg:10"));
    await vanta(1500);
    // En fackla med L till den bredvid (docs/losa-tradar-2.md).
    await sidor[0].page.evaluate(() => window.djupet.onska("l"));
    if (await vantaPa(sidor[1].page, () => (window.djupet.spel()?.facklor ?? 0) >= 1, null, 10)) logga(`${sort}: telefonen fick facklan`);
    else fynna(sort, "telefonen fick inte facklan");
  } else {
    await vanta(3000);
    for (const [i, s] of sidor.entries()) motet[i] = (await s.page.evaluate(stortKort)).includes(motes);
  }

  // Båda går upp, och krönikan kommer.
  for (const s of sidor) await s.page.evaluate(() => window.djupet.onska("upp"));
  for (const s of sidor) {
    if (!(await vantaPa(s.page, kronikanFinns, null, 30))) {
      fynna(s.vem, "ingen krönika efter att båda gick upp");
      return null;
    }
  }
  await vanta(1000);
  const mitt = [];
  for (const s of sidor) {
    await s.page.screenshot({ path: path.join(mapp, `${s.vem.replace(" ", "-")}-kronikan.png`), fullPage: true });
    await granska(s.vem, s.page, "krönikan");
    mitt.push(await s.page.evaluate(() => [...document.querySelectorAll("#kronikan .kronika-mitt")].map((e) => e.innerText.trim())));
  }
  logga(`${sort}: krönikan mitt emellan: ${mitt[0].join(" | ") || "inget"}`);
  if (JSON.stringify(mitt[0]) !== JSON.stringify(mitt[1])) fynna(sort, "datorn och telefonen har olika mitt i krönikan");
  return { motet, mitt: mitt[0] };
}

const [mote, nara] = await Promise.all([prova("mote"), prova("nara")]);
// Sidorna från mötet stängs, så att viskningens sidor får ladda.
for (const ctx of kontexter.splice(0)) await ctx.close().catch(() => {});
await prova("viskning");

if (mote) {
  for (const [i, m] of mote.motet.entries()) {
    if (!m) fynna("mote", `${i ? "telefonen" : "datorn"} fick inte det stora kortet ${text.kort_motet}`);
  }
  if (!har(mote.mitt, "kronika_mote")) fynna("mote", `krönikan säger inte ${text.kronika_mote}`);
  if (!har(mote.mitt, "kronika_gava")) fynna("mote", "krönikan säger inte vad som gavs");
  if (!har(mote.mitt, "kronika_gava_guld")) fynna("mote", "krönikan säger inte att guld gavs");
  if (har(mote.mitt, "kronika_narmast")) fynna("mote", "krönikan säger närmast fast de möttes");
}
if (nara) {
  if (nara.motet.some((m) => m)) fynna("nara", "de fick kortet om mötet fast en mur stod emellan");
  if (!har(nara.mitt, "kronika_narmast")) fynna("nara", `krönikan säger inte ${fast("kronika_narmast")}`);
  if (har(nara.mitt, "kronika_mote")) fynna("nara", "krönikan säger att de möttes");
}

logga(fynd.length ? `${fynd.length} fynd.` : "Inga fynd.");
stang(fynd.length ? 1 : 0);
