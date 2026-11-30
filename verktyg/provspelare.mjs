// Provspelare: ansluter till kvällen som en människa över websocketen. Den
// trycker Redo i lobbyn, och den på den första platsen tar båda ner som
// spelledaren. Nere går den åt slumpade håll och till slumpade rutor, går
// en gång och kommer tillbaka med sin platsnyckel och ser att den får
// samma plats, och går till sin ingång och upp efter drygt halva tiden. Den
// räknar takterna och ser att pricken aldrig hoppar mer än en ruta, och
// att ett kort tryck (g: och sta direkt efter) ger högst ett steg.
// Alla rader den får skrivs till en fil (eller terminalen), och texter som
// ser trasiga ut märks med MISSTÄNKT och regeln (textkontroll.mjs). Ett fel i kvällen, som en annan plats
// efter återkomsten, står på en rad som börjar med FEL.
//
//   node verktyg/provspelare.mjs <port> <namn> [sekunder] [loggfil]
//
// Den slutar när vandringen är slut, eller efter så många sekunder som
// sägs (förval 60), och slutar med 1 om den hittade något. Kör två
// robotar mot samma kväll, eller en med AI-kamraten på. Kräver Node 22 eller senare (inbyggd WebSocket).
import fs from "node:fs";
import { kontrollera, texterI } from "./textkontroll.mjs";

const [port, namn, sekunderArg, loggfil] = process.argv.slice(2);
if (!port || !namn) {
  console.log("node verktyg/provspelare.mjs <port> <namn> [sekunder] [loggfil]");
  process.exit(2);
}
const sekunder = Number(sekunderArg || 60);
const ut = fs.createWriteStream(loggfil || "/dev/stdout", { flags: "a" });
const skriv = (s) => ut.write(`[${namn}] ${s}\n`);

let nyckel = "";
let nr = -1;
let sprak = "sv";
let fynd = 0;
let slutat = false;
let redoGanger = 0; // så många gånger roboten har sett sig själv redo
let gick = false; // har gått och kommit tillbaka en gång
let tryck = null; // rutan där roboten gjorde ett kort tryck, tills nästa önskemål
const tryckSteg = [0, 0]; // korta tryck som gav inget steg och ett steg
let varRedo = false;
let vantarRedo = false; // ett Redo är på väg
let valdeKlass = false;
let nerBett = false; // har bett spelledaren ta dem ner
let vandrade = false; // vandringen tog slut medan roboten var med
let varUppe = false; // roboten har gått upp
let nereSedan = 0; // när roboten kom ner
let nastaOnskan = 0;
let pavagHem = false;
let bettUpp = false;
let forra = null; // förra takten roboten såg: takten, rutan och tiden
let takter = 0; // takter och millisekunder medan roboten var ansluten
let tid = 0;
const chunks = new Map(); // "cx,cy" → rutorna, som kvällen har skickat
let ser = null; // det roboten ser: en ram och en bit per ruta
let sagAndra = false;

// serNu är sant när roboten ser rutan just nu.
function serNu(x, y) {
  if (!ser) return false;
  const dx = x - ser.x, dy = y - ser.y;
  if (dx < 0 || dy < 0 || dx >= ser.b || dy >= ser.h) return false;
  const i = dy * ser.b + dx;
  return ((ser.bitar[i >> 3] >> (i & 7)) & 1) === 1;
}

// rutaVid ger rutan på läget, eller undefined när roboten inte har chunken.
function rutaVid(x, y, n) {
  const cx = Math.floor(x / n);
  const cy = Math.floor(y / n);
  const c = chunks.get(cx + "," + cy);
  return c && c[(y - cy * n) * n + (x - cx * n)];
}
let ws = null;
let sistaFas = "";
const sett = new Set();

// misstankt kontrollerar texterna i ett meddelande och skriver varje
// trasig text en gång.
function misstankt(m) {
  for (const text of texterI(m)) {
    if (sett.has(text)) continue;
    sett.add(text);
    const fel = kontrollera(text, sprak);
    if (fel.length) {
      fynd++;
      skriv(`MISSTÄNKT [${fel.join(", ")}] (${m.t}) ${text}`);
    }
  }
}

function fel(text) {
  fynd++;
  skriv("FEL " + text);
}

// Sidans egna texter kontrolleras en gång per språk.
async function kollaTexter() {
  try {
    const r = await fetch(`http://127.0.0.1:${port}/texter/spelarsidan.json`);
    const t = await r.json();
    for (const [k, v] of Object.entries(t.texter)) {
      const f = kontrollera(v.replace(/\{[^}]+\}/g, "X"), t.sprak);
      if (f.length) {
        fynd++;
        skriv(`MISSTÄNKT [${f.join(", ")}] (texter ${k}) ${v}`);
      }
    }
  } catch (e) {
    fel("texterna gick inte att hämta: " + e.message);
  }
}

function anslut(egen) {
  ws = new WebSocket(`ws://127.0.0.1:${port}/ws`);
  ws.onopen = () => ws.send(JSON.stringify({ t: "anslut", nyckel, egen }));
  ws.onmessage = (ev) => ta(JSON.parse(ev.data));
  ws.onclose = () => skriv("anslutningen stängd");
}

function ta(m) {
  misstankt(m);
  switch (m.t) {
    case "plats":
      if (nyckel && m.nyckel !== nyckel) fel(`fick en ny nyckel efter återkomsten`);
      if (nr >= 0 && m.nr !== nr) fel(`fick plats ${m.nr} efter återkomsten, hade ${nr}`);
      if (nr < 0) skriv(`fick plats ${m.nr}`);
      nyckel = m.nyckel;
      nr = m.nr;
      break;
    case "stangt":
      skriv("kvällen stänger");
      sluta();
      break;
    case "pagar":
    case "full":
    case "annanflik":
      skriv(m.t);
      break;
    case "tillstand":
      tillstand(m.grund, m.spel);
      break;
  }
}

function tillstand(g, s) {
  if (s.sprak !== sprak) {
    sprak = s.sprak;
    kollaTexter();
  }
  if (g.fas !== sistaFas) {
    skriv(`fasen är ${g.fas}`);
    if (g.fas === "slut" && sistaFas === "omgang") {
      vandrade = true;
      setTimeout(sluta, 500);
    }
    sistaFas = g.fas;
  }
  if (g.du < 0) return;
  if (g.fas === "lobby") lobbyn(g, s);
  if (g.fas === "omgang") vandringen(g, s);
  // Den som gick upp i sista takten ser det först i slutet.
  if (g.fas === "slut" && (s.vandrare || []).some((v) => v.nr === g.du && v.uppe)) varUppe = true;
}

function lobbyn(g, s) {
  // Först en klass, av slumpen.
  if (!s.klass?.[String(g.du)]) {
    if (!valdeKlass && s.klasser?.length) {
      valdeKlass = true;
      const k = s.klasser[Math.floor(Math.random() * s.klasser.length)].id;
      skriv(`väljer ${k}`);
      skicka({ t: "klass", klass: k });
    }
    return;
  }
  const redo = s.redo.includes(g.du);
  if (redo && !varRedo) {
    redoGanger++;
    skriv(`redo, ${s.allaRedo ? "båda är redo" : "väntar på den andra"}`);
  }
  varRedo = redo;
  if (!redo && !vantarRedo) {
    vantarRedo = true;
    setTimeout(() => {
      vantarRedo = false;
      skicka({ t: "redo" });
    }, 200 + Math.random() * 800);
  }
  // Den som har den första platsen med en människa tar båda ner, som
  // spelledaren.
  const forsta = g.platser.find((p) => !p.ai);
  if (s.allaRedo && forsta && forsta.nr === g.du && !nerBett) {
    nerBett = true;
    setTimeout(() => {
      fetch(`http://127.0.0.1:${port}/spelledare/ner`, { method: "POST", headers: { "X-Spelledare": "1" } })
        .then((r) => r.ok || fel(`Gå ner svarade ${r.status}`))
        .catch((e) => fel("Gå ner: " + e.message));
    }, 500);
  }
}

// vandringen går åt slumpade håll och till slumpade rutor, går en gång
// och kommer tillbaka, och går till sin ingång och upp när det är dags. Den
// räknar takterna och ser att den egna pricken aldrig hoppar.
// Nålarna roboten har satt på pergamentet. Den får bara sina egna. En nål
// den har bett om att ta bort står i borttagna tills kvällen har skickat en
// lista utan den, så att en nål som kvällen inte har hunnit ta bort inte
// blir ett fel.
const minaNalar = new Set();
const borttagna = new Set();
const settRutor = new Set(); // rutorna roboten har sett
let fickNal = false;

function vandringen(g, s) {
  for (const c of s.chunks || []) chunks.set(c.cx + "," + c.cy, c.rutor);
  const fick = new Set((s.nalar || []).map((n) => n.x + "," + n.y));
  for (const k of [...borttagna]) if (!fick.has(k)) borttagna.delete(k);
  for (const n of s.nalar || []) {
    const k = n.x + "," + n.y;
    if (!minaNalar.has(k) && !borttagna.has(k)) fel(`fick en nål på ${n.x},${n.y} som roboten inte har satt`);
    else if (!fickNal) {
      fickNal = true;
      skriv(`fick tillbaka sin nål på ${n.x},${n.y}`);
    }
  }
  if (s.ser) ser = { ...s.ser, bitar: Buffer.from(s.ser.bitar, "base64") };
  // Den andra får bara synas där roboten ser, så länge roboten är nere;
  // den som har gått upp ser den andra fortsätta.
  const jagNere = (s.vandrare || []).some((v) => v.nr === g.du && !v.uppe);
  // Den andras fotspår likaså, och tecknen bara där roboten har sett.
  if (s.ser) for (let i = 0; i < ser.b * ser.h; i++) if ((ser.bitar[i >> 3] >> (i & 7)) & 1) settRutor.add((ser.x + (i % ser.b)) + "," + (ser.y + Math.floor(i / ser.b)));
  for (const f of s.spar || []) {
    if (jagNere && !serNu(f.x, f.y)) fel(`fick ett fotspår på ${f.x},${f.y}, som roboten inte ser`);
    if (f.nr === g.du) fel("fick sina egna fotspår");
  }
  for (const t of s.tecken || []) {
    if (t.nr !== g.du && !settRutor.has(t.x + "," + t.y)) fel(`fick ett tecken på ${t.x},${t.y} som roboten inte har sett`);
  }
  // Varelserna likaså.
  for (const e of s.varelser || []) {
    if (jagNere && e.liv > 0 && !serNu(e.x, e.y)) fel(`fick en varelse på ${e.x},${e.y}, som roboten inte ser`);
  }
  for (const v of s.vandrare || []) {
    if (!jagNere || v.nr === g.du || v.uppe) continue;
    if (!serNu(v.x, v.y)) fel(`fick den andra på ${v.x},${v.y}, som roboten inte ser`);
    else if (!sagAndra) {
      sagAndra = true;
      skriv(`ser den andra i takt ${g.takt}`);
    }
  }
  const jag = (s.vandrare || []).find((v) => v.nr === g.du);
  if (!jag || !s.chunkSida) return;
  // Ett ljud genom väggarna kommer bara från där roboten inte ser.
  for (const l of s.ljud || []) {
    if (l.takt === g.takt && !jag.uppe && serNu(jag.x + l.dx, jag.y + l.dy)) fel(`hörde ${l.sort} från en ruta den ser`);
  }
  const ruta = rutaVid(jag.x, jag.y, s.chunkSida);
  if (ruta === undefined) fel(`har inte djupet där den står, ${jag.x},${jag.y}`);
  else if (ruta !== "." && ruta !== "<") fel(`står på en vägg (${ruta}) på ${jag.x},${jag.y}`);
  const nu = performance.now();
  if (!nereSedan) {
    nereSedan = nu;
    skriv(`nere vid ${jag.x},${jag.y}`);
  }
  if (forra && !g.pausad && !forra.pausad) {
    const dt = g.takt - forra.takt;
    if (dt === 1 && Math.abs(jag.x - forra.x) + Math.abs(jag.y - forra.y) > 1) {
      fel(`pricken hoppade från ${forra.x},${forra.y} till ${jag.x},${jag.y} på en takt`);
    }
    if (dt > 0) {
      takter += dt;
      tid += nu - forra.nu;
    }
  }
  forra = { takt: g.takt, x: jag.x, y: jag.y, nu, pausad: g.pausad };
  if (jag.uppe) {
    if (!varUppe) skriv(`uppe i takt ${g.takt}`);
    varUppe = true;
    return;
  }

  const nere = (nu - nereSedan) / 1000;
  // En gång, efter några sekunder, går roboten och kommer tillbaka.
  if (!gick && nere > 3 + Math.random() * 3) {
    gick = true;
    tryck = null;
    skriv(`går i takt ${g.takt}`);
    forra = null;
    chunks.clear(); // den som kommer tillbaka får djupet på nytt
    ser = null;
    ws.close();
    setTimeout(() => {
      skriv("kommer tillbaka");
      anslut(true);
    }, 1000 + Math.random() * 2000);
    return;
  }
  if (nere > sekunder * 0.6) {
    tryck = null;
    // Hem och upp.
    if (jag.x === jag.ingang[0] && jag.y === jag.ingang[1]) {
      if (!bettUpp) skriv("går upp");
      bettUpp = true;
      skicka({ t: "onskan", onskan: "upp" });
    } else if (!pavagHem) {
      pavagHem = true;
      skicka({ t: "onskan", onskan: `m:${jag.ingang[0]},${jag.ingang[1]}` });
    }
    return;
  }
  if (nu > nastaOnskan) {
    // Ett kort tryck ger högst ett steg, och vandraren stannar efter det.
    if (tryck) {
      const d = Math.abs(jag.x - tryck.x) + Math.abs(jag.y - tryck.y);
      if (d > 1) fel(`gick ${d} rutor efter ett kort tryck från ${tryck.x},${tryck.y}`);
      else tryckSteg[d]++;
      tryck = null;
    }
    nastaOnskan = nu + 600 + Math.random() * 1400;
    const r = Math.random();
    if (r >= 0.9 && r < 0.96) {
      // Ett kort tryck: g: och sta innan nästa takt.
      tryck = { x: jag.x, y: jag.y };
      nastaOnskan = nu + 1500;
      skicka({ t: "onskan", onskan: "g:" + "nosv"[Math.floor(Math.random() * 4)] });
      skicka({ t: "onskan", onskan: "sta" });
      return;
    }
    let o = "sta";
    if (r < 0.45) o = "g:" + "nosv"[Math.floor(Math.random() * 4)];
    else if (r < 0.7 && r >= 0.65) o = "r:" + ["fara", "pil", "halsning"][Math.floor(Math.random() * 3)];
    else if (r < 0.65) {
      // En nål där roboten står, eller bort med en den har satt.
      const k = jag.x + "," + jag.y;
      if (minaNalar.has(k) || minaNalar.size >= 5) {
        const bort = minaNalar.has(k) ? k : [...minaNalar][0];
        minaNalar.delete(bort);
        borttagna.add(bort);
        o = `nal:${bort},-`;
      } else {
        minaNalar.add(k);
        borttagna.delete(k);
        skriv(`sätter en nål på ${k}`);
        o = `nal:${k},${["fraga", "fara", "skatt", "mal"][Math.floor(Math.random() * 4)]}`;
      }
    } else if (r < 0.9) o = `m:${jag.x + Math.floor(Math.random() * 41) - 20},${jag.y + Math.floor(Math.random() * 41) - 20}`;
    skicka({ t: "onskan", onskan: o });
  }
}

function skicka(m) {
  if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(m));
}

function sluta() {
  if (slutat) return;
  slutat = true;
  if (!gick) fel("hann aldrig gå och komma tillbaka");
  if (!varUppe) fel("gick aldrig upp");
  const perSek = tid > 0 ? (takter * 1000) / tid : 0;
  if (tid > 2000 && perSek < 8) fel(`bara ${perSek.toFixed(1)} takter i sekunden`);
  const slutet = vandrade ? "vandringen tog slut" : "vandringen pågår";
  skriv(`korta tryck: ${tryckSteg[1]} gav ett steg, ${tryckSteg[0]} inget (mot en mur eller annat)`);
  skriv(`RESULTAT plats ${nr}, redo ${redoGanger} gånger, ${perSek.toFixed(1)} takter/s, ${slutet}, ${fynd} fynd`);
  ut.end(() => process.exit(fynd ? 1 : 0));
}

anslut(false);
setTimeout(sluta, sekunder * 1000);
