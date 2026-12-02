// Värdsidan: länken att skicka, vem som har anslutit, inställningarna,
// fröet, och att ta er ner, avsluta vandringen och gå till lobbyn. Sidan frågar efter läget varje sekund
// (/spelledare/status i vard.go) och gör det spelledaren väljer med
// atgard(). Den visar inget av vandringen, så att spelledaren kan spela med:
// loggboken säger bara det som har hänt, aldrig var någon är. Facklan i
// hörnet och ljudet är stämningen (stamning.ts, docs/stamningen.md).
import "./stil.css";
import "./installning";
import { atgard, fraga } from "./grund/natet";
import { byttSprak, laddade, laddaTexter, t, tillampa } from "./grund/texter";
import { el, type Fas, type PlatsVy } from "./grund/vy";
import { platsfarg } from "./farger";
import { visaDatorvarning } from "./datorvarning";
import { bild } from "./kortbilder";
import { Djupljud, type Facklelage, facklaIkon, fladdra } from "./stamning";

type Installningar = { sallskap: string; franvaro: number; sprak: string; mote: string; personlighet: string; natt: number };

type Vardvy = {
  fas: Fas;
  tid: number; // sekunder sedan vandringen började
  takterPS: number; // takter i sekunden som kvällen hinner
  pausad: boolean;
  allaRedo: boolean;
  minst: number;
  platser: (PlatsVy & { redo?: boolean; uppe?: boolean; personlighet?: string; klass?: string; dod?: boolean })[];
  personligheter?: { id: string; namn: string }[]; // AI-kamratens personligheter (ai.go)
  installningar: Installningar;
  fro: { nu: number; nasta: number; max: number };
  adresser: string[];
  stangd: boolean;
  sida: boolean; // kvällen körs i skalet, och spelarna kommer med länken
  provlage?: boolean; // båda platserna är AI-vandrare, och värdsidan kan titta
  motet?: number; // sekunder in i vandringen då de först möttes
  radNr?: number; // numret på den senaste raden från djupet
  raden?: string; // den raden
  // Natten (natten.go): längderna att välja mellan i minuter, raderna
  // under natten som har kommit, när djupet dånade och om det har grytt.
  nattval?: number[];
  nattrader?: { tid: number; text: string }[];
  danat?: number;
  grytt?: boolean;
};

// Loggboken: det som har hänt under vandringen, med tiden. En post är en
// text ur vardsidan.json med sina värden, eller en rad från djupet som
// den kom. Den sparas i fliken, så att en omladdning inte tömmer den.
type Post = { tid: number; nyckel?: string; varden?: Record<string, string>; rad?: string };
type Loggbok = {
  fro: number;
  poster: Post[];
  motet: boolean;
  radNr: number;
  uppe: number[];
  doda: number[];
  borta: number[];
  slut: boolean;
  natt?: number; // hur många rader under natten som står
  danat?: boolean;
  grytt?: boolean;
};
const LOGGBOK = "vardsida-loggbok";

function lasLoggbok(): Loggbok | null {
  try {
    return JSON.parse(sessionStorage.getItem(LOGGBOK) ?? "null");
  } catch {
    return null;
  }
}
let loggbok: Loggbok | null = lasLoggbok();

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

let vy: Vardvy | null = null;
let rorFro = false; // spelledaren skriver i fältet för nästa frö

// Valen under Inför nästa vandring: sällskapet (sallskapen i
// installningar.go), och sekunderna innan AI:n tar över en frånvarande
// vandrare (franvaroval).
function fyllVal() {
  const sallskap = $<HTMLSelectElement>("sallskap");
  const valt = sallskap.value;
  sallskap.replaceChildren(...["tva", "ai", "tvaai"].map((s) => new Option(t("sallskap_" + s), s)));
  sallskap.value = valt || "tva";
  const s = $<HTMLSelectElement>("franvaro");
  const vald = s.value;
  s.replaceChildren(
    ...[15, 30, 60, 0].map((n) => new Option(n === 0 ? t("franvaro_0") : t("franvaro_n", { n }), String(n))),
  );
  s.value = vald || "30";
}

function visaFel(text: string) {
  $("vardFel").hidden = !text;
  $("vardFel").textContent = text;
}

// gor skickar en åtgärd och ritar läget som kommer tillbaka.
async function gor(vag: string, kropp?: unknown): Promise<boolean> {
  try {
    const r = await atgard(vag, kropp);
    const svar = await r.json();
    if (!r.ok) {
      visaFel(svar.fel || "");
      return false;
    }
    visaFel("");
    ta(svar as Vardvy);
    return true;
  } catch {
    return false;
  }
}

async function hamta() {
  try {
    const r = await fraga("/spelledare/status");
    if (!r.ok) throw new Error();
    ta((await r.json()) as Vardvy);
    $("lage").hidden = true;
  } catch {
    if (vy?.stangd) return;
    $("lage").hidden = false;
    $("lage").textContent = t("tappade");
  }
}

function ta(ny: Vardvy) {
  const forut = vy;
  vy = ny;
  byttSprak("vardsidan", ny.installningar.sprak).then((bytt) => {
    if (bytt) {
      tillampa();
      fyllVal();
      // ”Sparat” skrevs innan de nya texterna hade kommit.
      if ($("sparat").textContent) $("sparat").textContent = t("sparat");
      rita();
    }
  });
  if (!forut || forut.installningar.sprak !== ny.installningar.sprak) fyllVal();
  rita();
}

function inbjudan(): string {
  return t("inbjudan", { adress: vy?.adresser[0] ?? "" });
}

async function kopiera(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    $("kopierat").textContent = t("kopierat");
    setTimeout(() => ($("kopierat").textContent = ""), 2000);
  } catch {
    $("kopierat").textContent = t("inte_kopierat");
    $("adresser").hidden = false;
  }
}

$("kopieraInbjudan").onclick = () => kopiera(inbjudan());
$("kopieraAdressen").onclick = () => kopiera(vy?.adresser[0] ?? "");
$("visaAdressen").onclick = () => {
  $("adresser").hidden = !$("adresser").hidden;
  rita();
};

async function sparaInstallningar() {
  const ny: Installningar = {
    sallskap: $<HTMLSelectElement>("sallskap").value,
    franvaro: Number($<HTMLSelectElement>("franvaro").value),
    sprak: "sv", // spelet är bara på svenska (docs/bara-svenska.md)
    mote: $<HTMLSelectElement>("mote").value,
    personlighet: $<HTMLSelectElement>("personlighet").value,
    natt: Number($<HTMLSelectElement>("natt").value),
  };
  if (await gor("/spelledare/installningar", ny)) {
    $("sparat").textContent = t("sparat");
    setTimeout(() => ($("sparat").textContent = ""), 2000);
  }
}
for (const id of ["sallskap", "franvaro", "mote", "personlighet", "natt"]) $(id).onchange = sparaInstallningar;

const froFalt = $<HTMLInputElement>("frotNasta");
froFalt.onfocus = () => (rorFro = true);
froFalt.onblur = () => (rorFro = false);
const anvandFro = () => gor("/spelledare/fro", { fro: Number(froFalt.value) || -1 }).then(() => froFalt.blur());
$("anvandFro").onclick = anvandFro;
froFalt.onkeydown = (e) => e.key === "Enter" && anvandFro();
$("slumpaFro").onclick = () => gor("/spelledare/fro", { fro: 0 });

$("gaNer").onclick = () => gor("/spelledare/ner");
$("avsluta").onclick = () => confirm(t("avsluta_fraga")) && gor("/spelledare/avsluta");
$("tillLobbyn").onclick = () => gor("/spelledare/lobby");

// fyllLoggbok lägger till det som har hänt sedan förra frågan.
function fyllLoggbok(v: Vardvy) {
  if (v.fas === "lobby") return;
  if (!loggbok || loggbok.fro !== v.fro.nu) {
    loggbok = { fro: v.fro.nu, poster: [{ tid: 0, nyckel: "loggbok_ner" }], motet: false, radNr: 0, uppe: [], doda: [], borta: [], slut: false };
  }
  const b = loggbok;
  const lagg = (p: Post) => b.poster.push(p);
  if (v.motet && !b.motet) {
    b.motet = true;
    lagg({ tid: v.motet, nyckel: "loggbok_motet", varden: { tid: klocka(v.motet) } });
  }
  for (const p of v.platser) {
    if (p.uppe && !b.uppe.includes(p.nr)) {
      b.uppe.push(p.nr);
      lagg({ tid: v.tid, nyckel: "loggbok_uppe", varden: { namn: p.namn, tid: klocka(v.tid) } });
    }
    if (p.dod && !b.doda.includes(p.nr)) {
      b.doda.push(p.nr);
      lagg({ tid: v.tid, nyckel: "loggbok_dod", varden: { namn: p.namn } });
    }
    if (v.fas === "omgang" && !p.ai && !p.uppe && !p.dod) {
      const borta = !p.ansluten;
      if (borta && !b.borta.includes(p.nr)) {
        b.borta.push(p.nr);
        lagg({ tid: v.tid, nyckel: "loggbok_borta", varden: { namn: p.namn } });
      } else if (!borta && b.borta.includes(p.nr)) {
        b.borta = b.borta.filter((n) => n !== p.nr);
        lagg({ tid: v.tid, nyckel: "loggbok_tillbaka", varden: { namn: p.namn } });
      }
    }
  }
  // Natten: raderna, dånet och gryningen (natten.go).
  b.natt ??= 0;
  for (const r of (v.nattrader ?? []).slice(b.natt)) {
    b.natt++;
    lagg({ tid: r.tid, rad: r.text });
  }
  if (v.danat && !b.danat) {
    b.danat = true;
    lagg({ tid: v.danat, nyckel: "loggbok_danet", varden: { tid: klocka(v.danat) } });
  }
  if (v.grytt && !b.grytt) {
    b.grytt = true;
    lagg({ tid: v.tid, nyckel: "loggbok_gryningen" });
  }
  if (v.radNr && v.raden && v.radNr > b.radNr) {
    b.radNr = v.radNr;
    lagg({ tid: v.tid, rad: v.raden });
  }
  if (v.fas === "slut" && !b.slut) {
    b.slut = true;
    lagg({ tid: v.tid, nyckel: "loggbok_slut", varden: { tid: klocka(v.tid) } });
  }
  sessionStorage.setItem(LOGGBOK, JSON.stringify(b));
}

// facklelage är facklan vid platsen: tänd för den som är redo eller nere,
// osande för den som väntar, och släckt för den som är borta eller dog.
function facklelage(v: Vardvy, p: Vardvy["platser"][number]): Facklelage {
  if (p.dod || (!p.ai && !p.ansluten && !p.overtagen)) return "slocknad";
  if (v.fas === "lobby" && !p.redo) return "osar";
  return "tand";
}

// klocka skriver sekunder som m:ss.
function klocka(s: number): string {
  const m = Math.floor(s / 60);
  return `${m}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
}

$("stang").onclick = async () => {
  if (!confirm(t("stang_fraga"))) return;
  try {
    await atgard("/spelledare/stang");
  } catch {
    // servern stänger
  }
  if (vy) vy.stangd = true;
  document.body.replaceChildren(el("main", "", t("stangd")));
};

function rita() {
  if (!laddade()) return;
  if (!vy) return;
  const v = vy;
  document.title = t("sidtitel");

  // Raden: fasen, vem som är här och knappen som behövs just nu.
  let fas = t("rad_lobby");
  if (v.fas === "omgang") {
    fas = t("rad_vandringen", { tid: klocka(v.tid) });
    if (v.takterPS > 0) fas += " · " + t("rad_takter", { n: v.takterPS.toFixed(1) });
  } else if (v.fas === "slut") fas = t("rad_slut");
  if (v.pausad) fas = t("rad_pausad", { fas });
  const manniskor = v.platser.filter((p) => !p.ai && p.ansluten).length;
  const ai = v.platser.filter((p) => p.ai).length;
  const delar = [fas, t(manniskor === 1 ? "rad_har_manniska" : "rad_har_manniskor", { antal: manniskor, ai })];
  if (v.fas === "lobby" && v.allaRedo) delar.push(t("rad_alla_redo"));
  const borta = v.platser.filter((p) => !p.ai && !p.ansluten).map((p) => p.namn);
  if (borta.length) delar.push(t("rad_borta", { namn: borta.join(", ") }));
  $("radText").textContent = delar.join(" · ");
  $("gaNer").hidden = v.fas !== "lobby";
  $<HTMLButtonElement>("gaNer").disabled = !v.allaRedo;
  $("gaNer").textContent = t(v.allaRedo ? "ga_ner" : "ga_ner_vanta");
  $("avsluta").hidden = v.fas !== "omgang";
  $("tillLobbyn").hidden = v.fas !== "slut";

  // Med länken säger sidan att fliken ska hållas öppen, och råden gäller
  // länken i stället för wifi.
  $("sidaFlik").hidden = !v.sida;
  $("bjudInText").textContent = t(v.sida ? "bjud_in_lanken" : "bjud_in_lokalt");
  $("kommerInteInText").innerHTML = t(v.sida ? "kommer_inte_in_lanken" : "kommer_inte_in_lokalt");

  // Bjud in.
  $("adresser").replaceChildren(...v.adresser.map((a) => el("div", "", a)));
  $("visaAdressen").textContent = t($("adresser").hidden ? "visa_adressen" : "dolj_adressen");

  // Vid trappan: ett kort för var och en, med klassens motiv och facklan.
  $("ingen").hidden = v.platser.length > 0;
  // Listan byggs bara om när den ändras, så att Titta och Ta över inte
  // byts ut mitt i ett klick (Safari släpper det då).
  const nyckel = JSON.stringify([v.platser, v.fas, v.provlage, v.platser.map((p) => facklelage(v, p)), t("titta")]);
  if ($("platser").dataset.nyckel !== nyckel) {
    $("platser").dataset.nyckel = nyckel;
    $("platser").replaceChildren(
      ...v.platser.map((p) => {
        const li = el("li");
        li.style.setProperty("--farg", platsfarg(p.nr));
        const motiv = el("span", "motiv");
        motiv.innerHTML = bild(p.klass || "fackla", { svag: !p.klass, fallen: !!p.dod });
        const lage = facklelage(v, p);
        const fackla = el("span", "fackla " + lage);
        fackla.innerHTML = facklaIkon(lage);
        fackla.title = t(lage === "tand" ? "fackla_tand" : lage === "osar" ? "fackla_osar" : "fackla_slocknad");
        li.append(motiv, el("span", "punkt"), el("span", "namn", p.namn), fackla);
        let status: string;
        if (p.ai) status = t("status_ai") + (p.personlighet ? ", " + p.personlighet : "");
        else if (v.fas !== "lobby" && p.uppe) status = t("status_uppe");
        else if (p.overtagen) status = t("status_overtagen");
        else if (!p.ansluten) status = t("status_borta");
        else if (v.fas === "lobby") status = t(p.redo ? "status_redo" : "status_vantar");
        else status = t("status_nere");
        if (p.spelledare) status = (status ? status + " · " : "") + t("status_spelledare");
        li.append(el("span", "vardstatus", status));
        if (v.provlage && v.fas === "omgang") {
          const lank = el("a", "knapp andra liten", t("titta"));
          lank.href = "./?titta=" + p.nr;
          lank.target = "_blank";
          li.append(lank);
        }
        if (v.fas === "omgang" && !p.ai && !p.ansluten && !p.overtagen && !p.uppe) {
          const knapp = el("button", "andra liten", t("ta_over"));
          knapp.onclick = () => gor("/spelledare/taover", { nr: p.nr });
          li.append(knapp);
        }
        return li;
      }),
    );
  }

  // Loggboken, under och efter vandringen.
  fyllLoggbok(v);
  $("loggboken").hidden = v.fas === "lobby" || !loggbok;
  if (loggbok) {
    $("loggbok").replaceChildren(
      ...loggbok.poster.map((p) => {
        const li = el("li", p.rad ? "djupet" : "");
        li.append(el("span", "tid", klocka(p.tid)), el("span", "", p.rad ?? t(p.nyckel ?? "", p.varden)));
        return li;
      }),
    );
  }

  // Inför nästa vandring.
  const inst = v.installningar;
  if (document.activeElement?.tagName !== "SELECT") {
    $<HTMLSelectElement>("sallskap").value = inst.sallskap;
    $<HTMLSelectElement>("franvaro").value = String(inst.franvaro);
    $<HTMLSelectElement>("mote").value = inst.mote;
    // Nattens längder (data/natten.json).
    const natt = $<HTMLSelectElement>("natt");
    const nattval = v.nattval ?? [];
    if (natt.options.length !== nattval.length || [...natt.options].some((o, i) => o.value !== String(nattval[i]))) {
      natt.replaceChildren(...nattval.map((n) => new Option(t("natt_n", { n }), String(n))));
    }
    natt.value = String(inst.natt);
    // AI-kamratens personlighet, eller slumpen.
    const val = [{ id: "slump", namn: t("personlighet_slump") }, ...(v.personligheter ?? [])];
    const sel = $<HTMLSelectElement>("personlighet");
    if (sel.options.length !== val.length || [...sel.options].some((o, i) => o.textContent !== val[i].namn)) {
      sel.replaceChildren(...val.map((p) => {
        const o = el("option", "", p.namn);
        o.value = p.id;
        return o;
      }));
    }
    sel.value = inst.personlighet;
  }

  // Fröet.
  $("frotNu").hidden = !v.fro.nu || v.fas === "lobby";
  $("frotNu").textContent = t("frot_nu") + ": " + v.fro.nu;
  if (!rorFro) froFalt.value = String(v.fro.nasta);
}

fladdra($<HTMLCanvasElement>("facklan"));
new Djupljud();

laddaTexter("vardsidan").then(() => {
  visaDatorvarning(t("datorvarning"), t("datorvarning_stang"));
  fyllVal();
  hamta();
  setInterval(hamta, 1000);
});

// Provet av samma frö hämtar avtrycken härifrån, så att det går genom
// skalet när kvällen körs där (verktyg/froprov.mjs, avtryck.go).
(window as unknown as { djupetVard: unknown }).djupetVard = {
  status: async () => (await fraga("/spelledare/status")).json(),
  avtryck: async () => (await fraga("/spelledare/avtryck")).json(),
};
