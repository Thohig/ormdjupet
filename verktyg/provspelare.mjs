// Provspelare: ansluter till kvällen som en människa över websocketen. Den
// trycker Redo i lobbyn, går en gång och kommer tillbaka med sin
// platsnyckel, och ser att den får samma plats och kan bli redo igen.
// Alla rader den får skrivs till en fil (eller terminalen), och texter som
// ser trasiga ut märks med MISSTÄNKT och regeln (textkontroll.mjs). Ett fel i kvällen, som en annan plats
// efter återkomsten, står på en rad som börjar med FEL.
//
//   node verktyg/provspelare.mjs <port> <namn> [sekunder] [loggfil]
//
// Den spelar så länge som sekunder säger (förval 60) och slutar med 1 om
// den hittade något. Kör två robotar mot samma kväll, eller en med
// AI-kamraten på. Kräver Node 22 eller senare (inbyggd WebSocket).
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
let redoGanger = 0; // så många gånger roboten har sett sig själv redo
let gick = false; // har gått och kommit tillbaka en gång
let varRedo = false;
let vantarRedo = false; // ett Redo är på väg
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
    sistaFas = g.fas;
  }
  if (g.du < 0) return;
  if (g.fas !== "lobby") return;
  const redo = s.redo.includes(g.du);
  if (redo && !varRedo) {
    redoGanger++;
    skriv(`redo, ${s.allaRedo ? "båda är redo" : "väntar på den andra"}`);
    // En gång, en stund efter att den blev redo, går roboten och kommer
    // tillbaka.
    if (!gick) {
      gick = true;
      setTimeout(() => {
        skriv("går");
        ws.close();
        setTimeout(() => {
          skriv("kommer tillbaka");
          anslut(true);
        }, 1000 + Math.random() * 2000);
      }, 1500 + Math.random() * 2000);
    }
  }
  varRedo = redo;
  if (!redo && !vantarRedo) {
    vantarRedo = true;
    setTimeout(() => {
      vantarRedo = false;
      skicka({ t: "redo" });
    }, 200 + Math.random() * 800);
  }
}

function skicka(m) {
  if (ws && ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(m));
}

function sluta() {
  if (!gick) fel("hann aldrig gå och komma tillbaka");
  skriv(`RESULTAT plats ${nr}, redo ${redoGanger} gånger, ${fynd} fynd`);
  ut.end(() => process.exit(fynd ? 1 : 0));
}

anslut(false);
setTimeout(sluta, sekunder * 1000);
