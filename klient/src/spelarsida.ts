// Spelarsidan: lobbyn med en prick och ett slumpat namn för var och en av
// de två och knappen Redo, och vandringen på den platta kartan (platt.ts), där
// tangenterna och tryck blir önskemål. Allt kommer från kvällen som
// tillstånd (lobby.go och vandring.go); sidan ritar bara.
import "./stil.css";
import "./installning";
import spelarsidan from "../../data/spelarsidan.json";
import kartan from "../../data/kartan.json";
import { atgard, oppnaKanal, tillSkalet, type Lage, type Meddelande } from "./grund/natet";
import { byttSprak, forval, laddade, laddaTexter, t } from "./grund/texter";
import { el, skriv, type PlatsVy, type Vy } from "./grund/vy";
import { platsfarg } from "./farger";
import { visaDatorvarning } from "./datorvarning";
import { sparaVandring, visaBasta } from "./basta";
import { glomDelad, lankFor, lasDelad } from "./delad";
import { PlattKarta, type Chunkvy, type Fallvy, type Hog, type Kartlage, type Kartvy, type Nal, type Nattvy, type Uppsattvy, type Vagnvy, type Vandrarvy, type Varelsevy, type Djurvy, type Framlingvy, type Brukvy } from "./platt";
import { Karta3d } from "./karta3d";
import { Minne, type Siktvy } from "./minne";
import { Minikartan } from "./minikartan";
import { Pergamentet } from "./pergamentet";
import { type Forsmak, Lobbyscen } from "./lobbyscen";
import { Ljuden, type Ljudvy } from "./ljuden";
import { Vandrarljud } from "./vandrarljud";
import { Badden } from "./badden";
import { Musiken } from "./musiken";
import ljudenData from "../../data/ljuden.json";
import { bild } from "./kortbilder";
import { Spelkort, type Kortvy } from "./spelkort";
import { Kronikan, type Kronika } from "./kronikan";
import { Ryggsacken, type Foremalvy } from "./ryggsacken";
import { Dockan } from "./dockan";
import { Samtalet, type Samtalvy } from "./samtalet";
import { ikon } from "./ikoner";
import { Fonstren } from "./grund/fonster";
import { Pausmenyn } from "./pausmenyn";
import { installningar, vidAndring } from "./installningar";

// Spelvy är Ormdjupets del av tillståndet (spelarvy i lobby.go).
type Spelvy = {
  sprak: string;
  spelledare?: boolean;
  redo: number[];
  minst: number;
  allaRedo?: boolean;
  logg: string[];
  loggN?: number[]; // radernas nummer i kvällen, för journalen
  loggKort?: number[]; // spelkortet som kom med raden, 0 för inget (docs/botten.md, steg 7)
  loggSek?: number[]; // sekunden i vandringen när de kom
  takterPerSteg?: number;
  intro?: string[]; // introts stycken, i lobbyn (docs/stamningen.md)
  forsmak?: Forsmak; // vad trappans topp får visa om vandringen som väntar (forsmak.go)
  introMsPerRad?: number;
  nedstigning?: string; // raden från djupet när vandringen börjar (docs/stamningen.md)
  nedstigningMs?: number;
  vandrare?: Vandrarvy[];
  chunkSida?: number;
  chunks?: Chunkvy[];
  fackla?: number;
  facklor?: number;
  facklorMax?: number;
  kanTa?: boolean;
  kanOppna?: boolean;
  paUppgang?: boolean; // den egna vandraren står på en väg upp
  paNer?: boolean; // den egna vandraren står på en trappa ner (nivaer.go)
  kanRasa?: boolean; // spaden kan få trappan ner att rasa (docs/hjartstenen.md)
  sovaren?: [number, number]; // det som sover, när man hör det efter att djupet har vaknat
  varde?: number; // vad guldet man bär är värt uppe (docs/hjartstenen.md)
  vidKlyfta?: boolean; // den egna vandraren står vid en klyfta (nivaer.go)
  // Gruvbanan (banan.go): det man kan göra där man står (ner, upp, upp_tom
  // eller slapp), vagnarna nära och hur långt vinschen har kommit, 0–1.
  paBana?: string;
  vagnar?: Vagnvy[];
  vevar?: number;
  niva?: number; // nivån den egna vandraren är på, 1 överst
  nivaBand?: number; // hur många chunkrader isär nivåerna ligger
  sedd?: number; // hur många procent av nivån man har sett (docs/storleken.md)
  natt?: Nattvy; // natten, utan gräns ingen (natten.go)
  hem?: [number, number]; // den närmaste väg upp man känner till
  ner?: [number, number]; // den närmaste trappan ner, med kompassen
  kanSatta?: boolean;
  ljud?: Ljudvy[];
  kort?: Kortvy[];
  kronika?: Kronika;
  kronikaChunkar?: Chunkvy[];
  uppsatta?: Uppsattvy[];
  oppnar?: number;
  ser?: Siktvy;
  borta?: [number, number][];
  radie?: number;
  varelser?: Varelsevy[];
  hogar?: Hog[];
  fallor?: Fallvy[];
  guld?: number;
  nalar?: Nal[];
  klasser?: { id: string; bild: string; namn: string; text: string; styrka: string; svaghet: string }[];
  klass?: Record<string, string>;
  ryggsack?: Foremalvy[];
  bredvid?: Foremalvy[];
  tyngd?: number;
  tyngdGrans?: number;
  pa?: Foremalvy[];
  slackt?: boolean;
  // Djupet lever (docs/djupet-lever.md): djuren och främlingarna man ser,
  // samtalet man har öppnat och namnet på främlingen bredvid.
  djur?: Djurvy[];
  framlingar?: Framlingvy[];
  samtal?: Samtalvy;
  bruk?: Brukvy[]; // det utlagda, elden och betena (bruket.go)
  kanTala?: string;
};

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

let vy: Vy | null = null;
let spel: Spelvy | null = null;
let besked = ""; // pagar, full, stangt eller annanflik
let lage: Lage = "ansluter";

// De svenska texterna gäller tills kvällens egna har kommit, så att sidan
// kan säga att den letar efter spelledaren.
forval({ sprak: "sv", texter: spelarsidan.spelarsidan });

// Kartan skapas innan kanalen, som kan rita direkt. Ett tryck på en ruta
// går dit.
// harWebGL är sant när webbläsaren kan rita kartan snett ovanifrån.
function harWebGL(): boolean {
  try {
    return !!document.createElement("canvas").getContext("webgl2");
  } catch {
    return false;
  }
}
// Ett tryck på en varelse anfaller den; annars går vandraren dit.
const tryck = (x: number, y: number) => {
  if (vy?.fas !== "omgang") return;
  const e = spel?.varelser?.find((v) => v.liv > 0 && v.x === x && v.y === y);
  onska(e ? `a:${e.id}` : `m:${x},${y}`);
};

// anfallNarmast anfaller den närmaste varelsen man ser (G).
function anfallNarmast() {
  const d = vy?.du ?? -1;
  const jag = spel?.vandrare?.find((v) => v.nr === d);
  if (!jag) return;
  const e = (spel?.varelser ?? [])
    .filter((v) => v.liv > 0)
    .sort((a, b) => Math.abs(a.x - jag.x) + Math.abs(a.y - jag.y) - (Math.abs(b.x - jag.x) + Math.abs(b.y - jag.y)))[0];
  if (e) onska(`a:${e.id}`);
}
// Kartan snett ovanifrån när det går, annars den platta. Den skapas innan
// kanalen, som kan rita direkt.
const minne = new Minne();
let karta3d: Karta3d | null = null;
let karta: Kartvy;
// Lobbyn som trappans topp (lobbyscen.ts), när det går att rita i 3D.
let lobbyscen: Lobbyscen | null = null;
if (harWebGL()) {
  try {
    lobbyscen = new Lobbyscen($<HTMLDivElement>("lobbyscen"));
  } catch {
    lobbyscen = null; // lobbyn blir som förut
  }
}
let nerfard = false; // vandraren går ner för trappan i lobbyns scen
let efterNerfard: (() => void) | null = null; // nedstigningen, som väntar på den
if (harWebGL()) {
  $("karta").hidden = true;
  karta3d = new Karta3d($("spelfonstret"), tryck, (namn) => visaNiva(namn));
  // Handlingen står under den egna vandrarens namn och följer figuren.
  karta3d.foljer = $("handlingen");
  karta = karta3d;
} else {
  karta = new PlattKarta($<HTMLCanvasElement>("karta"), tryck);
}

// Pergamentet över hela kartan, och minikartan nere till höger, som öppnar
// pergamentet när man trycker på den.
const pergamentet = new Pergamentet($("pergamentet"), $<HTMLCanvasElement>("pergamentCanvas"), $("stangPergamentet"), $("nalval"), (o) => onska(o));
const ljuden = new Ljuden();
const vandrarljud = new Vandrarljud(ljuden);
const badden = new Badden(ljuden);
const musiken = new Musiken(ljuden);
// Glimtarna i trappans topp hörs med samma ljud (lobbyglimtar.ts).
if (lobbyscen) lobbyscen.ljud = (sort, styrka) => ljuden.glimt(sort, styrka);
const spelkort = new Spelkort($("spelkort"), $("storkort"));
// Samtalet med en främling (samtalet.ts): F bredvid öppnar det, och Esc
// eller ett steg bort stänger det.
const samtalet = new Samtalet($("samtalet"), $("samtalMotiv"), $("samtalNamn"), $("samtalRad"), $("samtalVal"), (o) => onska(o));

// Pausmenyn (pausmenyn.ts, docs/ljudet.md): Esc eller kugghjulet under
// vandringen, där takten står still, och Inställningar i lobbyn.
const pausmenyn = new Pausmenyn({
  ljud: ljuden.ljud,
  prov: (g) => ljuden.prov(g),
  pausa: (ja) => {
    kanal.skicka({ t: "paus", paus: ja });
    ljuden.pausa(ja);
    musiken.pausa(ja);
  },
  kameran: () => (karta3d ? kartan.kartan.nivaer.map((n) => ({ namn: n.namn, vald: n.namn === karta3d!.nivaNamn() })) : []),
  valjKameran: (namn) => {
    if (!karta3d) return;
    const nv = kartan.kartan.nivaer.map((n) => n.namn);
    const d = nv.indexOf(namn) - nv.indexOf(karta3d.nivaNamn());
    if (d) karta3d.byt(d);
  },
  minikartan: () => minikartan.syns,
  vaxlaMinikartan: () => {
    minikartan.vaxla();
    minikartansSkala();
  },
  tangenter: () => tangentRader(),
  ljudet: () => ljuden.spela("fonster"),
  beratta: () => spel?.intro?.length && beratta(spel.intro, spel.introMsPerRad ?? 2400),
  lamna: () => onska("lamna"),
});
// oppnaPausen öppnar pausmenyn under vandringen.
function oppnaPausen() {
  if (vy?.fas !== "omgang" || $("vandringen").hidden) return;
  hallna = [];
  onska("sta");
  pausmenyn.oppna(true);
}
$("oppnaPausen").onclick = () => oppnaPausen();
$("installningarna").onclick = () => pausmenyn.oppna(false);
// Inställningarna som gäller sidan (installningar.ts).
function tillampa() {
  spelkort.visa = installningar.spelkort;
  document.body.classList.toggle("utan-skak", !installningar.skaka);
  if (!installningar.nyaRader) $("nyaRader").replaceChildren();
}
vidAndring(tillampa);
tillampa();

// Ryggsäcken (I) och kistans fönster (ryggsacken.ts). Ett tryck på ett
// föremål visar dess kort stort.
// Dockan (P), med det man har på sig (dockan.ts).
const dockan = new Dockan($("dockan"), $("dockPlatser"), harWebGL() ? $<HTMLCanvasElement>("dockFigur") : null, (o) => onska(o));
const ryggsacken = new Ryggsacken(
  $("ryggsacken"), $("sackYta"), $("sackInfo"), $("kistan"), $("kistYta"), $("kistRubrik"), (o) => onska(o), (k) => spelkort.visaStort(k),
  (x, y) => dockan.over(x, y),
  (x, y) => karta.rutaPa(x, y),
);
$("stangDockan").onclick = () => dockan.stang();
$("oppnaDockan").onclick = () => vaxlaFonster("dockan");
$("stangSacken").onclick = () => ryggsacken.stang();
$("oppnaSacken").onclick = () => vaxlaFonster("ryggsacken");
$("taAllt").onclick = () => onska("k:alla");
$("oppnaPergamentet").onclick = () => vaxlaPergamentet();

// Ikonerna (ikoner.ts, docs/kolumnen.md) ritas en gång. Bilden byts bara
// när den ändras, och namnet bara när det ändras, så att Safari inte
// släpper ett klick (CLAUDE.md).
for (const b of document.querySelectorAll<HTMLElement>("button.ikon")) ritaIkon(b, b.dataset.ikon ?? "");
function ritaIkon(b: HTMLElement, namn: string) {
  if (b.dataset.ritad === namn) return;
  b.dataset.ritad = namn;
  b.querySelector(".ikon-bild")!.innerHTML = ikon(namn);
}
// namnge sätter ikonens namn, som syns när man håller musen över den och
// som en skärmläsare läser, utan tangenten inom parentes.
function namnge(b: HTMLElement, namn: string) {
  const ren = namn.replace(/\s*\([^()]{1,3}\)$/, "");
  if (b.title !== namn) b.title = namn;
  if (b.getAttribute("aria-label") !== ren) b.setAttribute("aria-label", ren);
}
// Krönikan när vandringen är slut; den kommer en gång och sparas här.
const kronikan = new Kronikan($("kronikan"), (k) => spelkort.visaStort(k));
let kronika: { k: Kronika; chunkar: Chunkvy[] } | null = null;
const minikartan = new Minikartan($<HTMLCanvasElement>("minikartan"), () => {
  stangAndra("pergamentet");
  pergamentet.oppna();
});
// Minikartan står uppe till höger över kartan och växer med fönstrets
// höjd, så att den inte blir liten på en stor skärm (docs/granssnittet.md,
// steg 4).
function minikartansSkala() {
  minikartan.skala = Math.round(Math.max(0.9, Math.min(1.4, window.innerHeight / 900)) * 20) / 20;
  minikartan.rita();
  // Kamerans nivå står under minikartan, hur stor den än är.
  $("zoomNiva").style.top = (minikartan.syns ? 24 + kartan.kartan.minikartan.storlek * minikartan.skala : 12) + "px";
}
window.addEventListener("resize", minikartansSkala);
minikartansSkala();

// Fönstren (grund/fonster.ts, docs/granssnittet.md): kartan fyller hela
// fönstret, och dockan, ryggsäcken och journalen fälls ut
// från raden med knappar nere till höger, ett i taget. Dockan och säcken
// får stå öppna tillsammans, så att man kan dra ett föremål mellan dem.
const fonstren = new Fonstren($("vandringen"), "djupet-fonster-2", () => ({ dra: t("fonster_dra") }));
const huvudI = (id: string) => $(id).querySelector<HTMLElement>(".rs-huvud")!;
fonstren.lagg({ id: "dockan", el: $("dockan"), huvud: huvudI("dockan"), bredd: 300 });
fonstren.lagg({ id: "ryggsacken", el: $("ryggsacken"), huvud: huvudI("ryggsacken"), bredd: 300 });
fonstren.lagg({ id: "journalen", el: $("journalen"), huvud: $("journalHuvud"), bredd: 380 });

type Fonsternamn = "dockan" | "ryggsacken" | "journalen";
const oppen = (id: Fonsternamn) =>
  id === "dockan" ? dockan.oppet : id === "ryggsacken" ? ryggsacken.oppet : !$(id).hidden;
function stang(id: Fonsternamn) {
  if (id === "dockan") dockan.stang();
  else if (id === "ryggsacken") ryggsacken.stang();
  else stangJournalen();
}
// stangAndra stänger de andra fönstren och pergamentet när ett öppnas.
function stangAndra(id: Fonsternamn | "pergamentet") {
  const par: Fonsternamn[] = id === "dockan" ? ["ryggsacken"] : id === "ryggsacken" ? ["dockan"] : [];
  for (const f of ["dockan", "ryggsacken", "journalen"] as Fonsternamn[]) {
    if (f !== id && !par.includes(f) && oppen(f)) stang(f);
  }
  if (id !== "pergamentet" && pergamentet.oppet) pergamentet.stang();
}
// vaxlaFonster öppnar ett fönster som är stängt, och stänger de andra;
// annars stänger det.
function vaxlaFonster(id: Fonsternamn) {
  ljuden.spela("fonster");
  if (oppen(id)) {
    stang(id);
    return;
  }
  stangAndra(id);
  if (id === "dockan") dockan.oppna();
  else if (id === "ryggsacken") ryggsacken.oppna();
  else oppnaJournalen();
  fonstren.overst(id);
  fonstren.ordna();
}
// vaxlaPergamentet öppnar pergamentet och stänger fönstren, eller stänger det.
function vaxlaPergamentet() {
  ljuden.spela("pergament");
  if (!pergamentet.oppet) stangAndra("pergamentet");
  pergamentet.vaxla();
}

// Journalen (docs/kolumnen.md): allt som har hänt under vandringen, med
// tiden. Kvällen skickar de senaste raderna med deras nummer, och sidan
// samlar dem, och sparar dem i fliken så att en omladdning har kvar dem.
// En rad som kom med ett spelkort har kortet med sig, och visar det som
// ett minikort som trycks upp (docs/botten.md, steg 7).
type Journalrad = { n: number; sek: number; text: string; kort?: Kortvy };
const JOURNAL = "djupet-journal";
let journal: Journalrad[] = (() => {
  try {
    const j = JSON.parse(sessionStorage.getItem(JOURNAL) ?? "[]");
    return Array.isArray(j) ? j : [];
  } catch {
    return [];
  }
})();
let lobbyN = 0; // det högsta numret som kom i lobbyn, före vandringen
let olasta = 0;
function journalRad(r: Journalrad): HTMLElement {
  const li = el("li");
  li.append(el("span", "journal-tid", t("journal_tid", { n: Math.floor(r.sek / 60) })));
  const k = r.kort;
  if (k) {
    const m = el("button", "minikort journal-kort");
    m.innerHTML = bild(k.bild);
    m.title = k.rubrik;
    m.onclick = () => spelkort.visaStort(k);
    li.append(m);
  }
  li.append(document.createTextNode(r.text));
  return li;
}
$("journalRader").replaceChildren(...journal.map(journalRad));
function glomJournalen() {
  journal = [];
  olasta = 0;
  $("journalRader").replaceChildren();
  try {
    sessionStorage.removeItem(JOURNAL);
  } catch {
    // utan lagring glöms den ändå när fliken stängs
  }
}
// samlaJournalen lägger till de rader som är nya. Raderna läggs till, och
// de som redan står där byggs inte om.
function samlaJournalen(s: Spelvy, iVandring: boolean) {
  const n = s.loggN ?? [], sek = s.loggSek ?? [];
  if (n.length !== s.logg.length) return;
  if (!iVandring) {
    lobbyN = Math.max(lobbyN, ...n, 0);
    return;
  }
  const sista = Math.max(lobbyN, journal.length ? journal[journal.length - 1].n : 0);
  const nya: Journalrad[] = [];
  const kortNr = s.loggKort ?? [];
  s.logg.forEach((text, i) => {
    if (n[i] <= sista) return;
    const kort = kortNr[i] ? s.kort?.find((k) => k.nr === kortNr[i]) : undefined;
    nya.push({ n: n[i], sek: sek[i] ?? 0, text, ...(kort ? { kort } : {}) });
  });
  if (!nya.length) return;
  const rader = $("journalRader");
  const nere = rader.scrollHeight - rader.scrollTop - rader.clientHeight < 8;
  journal.push(...nya);
  rader.append(...nya.map(journalRad));
  visaNyaRader(nya);
  if (journal.length > 400) {
    journal.splice(0, journal.length - 400);
    while (rader.children.length > 400) rader.firstElementChild!.remove();
  }
  if (nere) rader.scrollTop = rader.scrollHeight;
  const syns = !$("journalen").hidden;
  if (!syns) olasta += nya.length;
  try {
    sessionStorage.setItem(JOURNAL, JSON.stringify(journal));
  } catch {
    // utan lagring har en omladdning bara de senaste raderna
  }
}
// visaNyaRader lägger de nya raderna nere till vänster på kartan, högst
// tre, och var och en tonar bort efter en stund (stil.css).
const NYA_MAX = 3;
const NYA_MS = 9000;
function visaNyaRader(nya: Journalrad[]) {
  const ol = $("nyaRader");
  for (const r of nya) {
    const li = journalRad(r);
    ol.append(li);
    setTimeout(() => li.remove(), NYA_MS);
  }
  while (ol.children.length > NYA_MAX) ol.firstElementChild!.remove();
}
function oppnaJournalen() {
  $("journalen").hidden = false;
  olasta = 0;
  fonstren.ordna();
  const rader = $("journalRader");
  rader.scrollTop = rader.scrollHeight;
}
function stangJournalen() {
  $("journalen").hidden = true;
}
$("stangJournalen").onclick = () => stangJournalen();
$("oppnaJournalen").onclick = () => vaxlaFonster("journalen");

// visaNiva skriver kamerans nivå under minikartan, en stund efter bytet.
let nivaTimer = 0;
function visaNiva(namn: string) {
  const el = $("zoomNiva");
  el.textContent = namn ? t(namn) : "";
  el.classList.add("syns");
  clearTimeout(nivaTimer);
  nivaTimer = window.setTimeout(() => el.classList.remove("syns"), 1400);
}

// Toppens, bottens, knappradens och loggens höjd blir --toppen, --botten,
// --kartrad och --loggen, som loggen, minikartan, spelkorten och kistans
// fönster ställer sig efter (stil.css), så att inget hamnar på något annat.
const matHojd = new ResizeObserver(() => {
  const rot = document.documentElement.style;
  rot.setProperty("--toppen", $("toppen").offsetHeight + "px");
  rot.setProperty("--botten", $("botten").offsetHeight + "px");
  rot.setProperty("--kartrad", $("kartrad").hidden ? "0px" : $("kartrad").offsetHeight + "px");
  rot.setProperty("--loggen", $("loggen").hidden ? "0px" : $("loggen").offsetHeight + "px");
});
for (const id of ["toppen", "botten", "kartrad", "loggen"]) matHojd.observe($(id));

// Tangenterna (docs/granssnittet.md, steg 3): en ruta med tangenterna
// och vad de gör, när man håller musen över frågetecknet. Ett klick på
// det, eller ?, låter den stå kvar tills man trycker igen eller Esc.
// Raderna står i spelarsidan.json som tangent_<id> och tangent_<id>_gor.
const TANGENTER = ["ga", "anfall", "stanna", "paus", "f", "facklor", "upp_ner", "fonster", "sacken", "kameran", "nalar", "fragan"];
let tangenterFasta = false;
let tangenterByggda = false;
const tangentRader = (): [string, string][] => TANGENTER.map((id) => [t("tangent_" + id), t("tangent_" + id + "_gor")]);
function visaTangenterna(ja: boolean) {
  if (ja && !tangenterByggda) {
    tangenterByggda = true;
    $("tangentTabell").replaceChildren(
      ...tangentRader().map(([tangent, gor]) => {
        const tr = el("tr");
        tr.append(el("th", "", tangent), el("td", "", gor));
        return tr;
      }),
    );
  }
  $("tangenterna").hidden = !ja;
  $("hjalpen").classList.toggle("oppen", ja);
}
$("hjalpen").onmouseenter = () => visaTangenterna(true);
$("hjalpen").onmouseleave = () => visaTangenterna(tangenterFasta);
// Knapparna på kartan tar inte fokus från musen: då ser de inte ut att stå
// öppna efter ett klick, och Enter trycker inte på dem igen.
for (const id of ["knappraden", "handlingen"]) {
  $(id).addEventListener("mousedown", (e) => {
    if ((e.target as HTMLElement).closest("button")) e.preventDefault();
  });
}
$("hjalpen").onclick = () => {
  tangenterFasta = !tangenterFasta;
  visaTangenterna(tangenterFasta);
};
function vaxlaTangenterna() {
  tangenterFasta = !tangenterFasta;
  visaTangenterna(tangenterFasta);
}

// Spelledaren som öppnar sidan utan länk kommer till skalet.
tillSkalet("skal.html");

// Spelet är för en (docs/ensam.md): ingen åskådare och ingen följer.
const tittar = -1;
const sjalvTittar = false;

const kanal = oppnaKanal({
  vidMeddelande: (m: Meddelande) => {
    switch (m.t) {
      case "tillstand": {
        const forut = vy?.fas;
        vy = m.grund as Vy;
        spel = m.spel as Spelvy;
        // Från lobbyn går vandraren ner för trappan innan nedstigningen.
        if (forut === "lobby" && vy.fas === "omgang" && lobbyscen && !$("lobbyscen").hidden && (tittar < 0 || sjalvTittar)) {
          nerfard = true;
          $("lobbyscen").classList.add("nerfard");
          lobbyscen.gaNer(1800).then(() => {
            nerfard = false;
            $("lobbyscen").classList.remove("nerfard");
            efterNerfard?.();
            efterNerfard = null;
            rita();
          });
        }
        // En ny vandring har ett nytt djup.
        if (vy.fas === "omgang" && forut !== "omgang" && forut !== undefined) {
          karta.glom();
          minne.glom();
          minikartan.glom();
          pergamentet.glom();
          ljuden.glom();
          vandrarljud.glom();
          musiken.glom();
          spelkort.glom();
          kronikan.glom();
          kronika = null;
          $("nyaRader").replaceChildren();
          glomJournalen();
          nedstigen = false;
          sistaDanat = 0;
        }
        if (spel.chunks) {
          for (const c of spel.chunks) minne.chunk(c, spel.chunkSida ?? 32);
          karta.nyaChunks(spel.chunks);
        }
        if (spel.ser) minne.nyttSer(spel.ser, spel.chunkSida ?? 32);
        if (spel.kronika) {
          kronika = { k: spel.kronika, chunkar: spel.kronikaChunkar ?? [] };
          // Vandringen sparas bland de bästa, en gång (basta.ts). Bara
          // guldet man bar upp räknas.
          const jag = spel.kronika.vandrare.find((w) => w.nr === vy?.du);
          // En vandring som började längre ner med -niva, eller med
          // föremål från -ge, är ett prov och sparas inte
          // (docs/djupet-och-tyngden.md, steg 3).
          if (jag && !jag.borjan && !jag.gavs) {
            sparaVandring({
              id: [spel.kronika.takter, jag.namn, jag.ingang.join(",")].join(":"), niva: jag.djupast ?? 1,
              guld: jag.uppe ? jag.guld : 0, hur: jag.uppe ? "uppe" : jag.dod ? "dod" : "kvar", tid: Date.now(),
              tal: jag.tal, hjarta: jag.hjarta, vackte: jag.vackte,
            });
          }
        }
        if (vy.fas === "lobby" && tittar < 0 && spel.intro?.length && !introVisat()) beratta(spel.intro, spel.introMsPerRad ?? 2400);
        // Korten som kom i vandringens sista takt, som gryningen och den
        // sista som går upp, visas också när den just har slutat, men inte
        // efter en omladdning i slutet (docs/losa-tradar-2.md).
        if (vy.fas === "slut" && forut === "omgang") kortljud(spelkort.nya(spel.kort ?? []));
        if (vy.fas === "omgang") {
          danar(spel.natt, vy.takt ?? 0);
          akte(spel);
          ljuden.nya(spel.ljud ?? []);
          kortljud(spelkort.nya(spel.kort ?? []));
          if (spel.nedstigning && !nedstigen) {
            nedstigen = true;
            const rad = spel.nedstigning, ms = spel.nedstigningMs ?? 3000;
            if (nerfard) efterNerfard = () => stigNer(rad, ms);
            else stigNer(rad, ms);
          }
        }
        if (vy.du >= 0) besked = "";
        byttSprak("spelarsidan", spel.sprak).then((bytt) => bytt && rita());
        rita();
        break;
      }
      case "pagar":
      case "full":
      case "stangt":
      case "annanflik":
        besked = m.t;
        rita();
        break;
    }
  },
  vidLage: (l) => {
    if (l === "ansluten" && tittar >= 0) setTimeout(() => kanal.skicka({ t: "titta", nr: tittar }), 0);
    // En paus gäller sidan, så den som ansluter igen ber om den på nytt.
    if (l === "ansluten" && lage !== "ansluten" && pausmenyn.pausar) setTimeout(() => kanal.skicka({ t: "paus", paus: true }), 0);
    // Den som ansluter igen får djupet på nytt.
    if (l === "ansluten" && lage !== "ansluten") {
      karta.glom();
      minne.glom();
    }
    lage = l;
    if (l === "ansluten" && besked !== "stangt") besked = "";
    rita();
  },
});

// kortljud låter ett kort som vänds upp höras, som det syns
// (docs/ljudet.md): de stora med en djupare ton.
function kortljud(nya: Kortvy[]) {
  // De stora korten har en fras i musiken.
  musiken.kort(nya);
  if (!nya.length || installningar.spelkort === "inga") return;
  if (nya.some((k) => k.stor)) ljuden.spela("kort_stort");
  else if (installningar.spelkort === "alla") ljuden.spela("kort");
}

// Introt (docs/stamningen.md): första gången sidan öppnas i webbläsaren
// blir skärmen svart, och ett lottat stycke skrivs fram rad för rad med
// droppar i mörkret, innan lobbyn tonar fram. Ett tryck eller en tangent
// går vidare, och Berätta igen i lobbyn visar det på nytt.
const INTRO = "djupet-intro";
let introSlut = 0;
let introDroppar = 0;
function introVisat(): boolean {
  try {
    return localStorage.getItem(INTRO) === "1";
  } catch {
    return true;
  }
}
function beratta(stycken: string[], msPerRad: number) {
  try {
    localStorage.setItem(INTRO, "1");
  } catch {
    // inget att minnas i
  }
  const rader = stycken[Math.floor(Math.random() * stycken.length)].split("\n");
  $("introRader").replaceChildren(
    ...rader.map((r, i) => {
      const p = el("p", "", r);
      p.style.animationDelay = i * msPerRad + 600 + "ms";
      return p;
    }),
  );
  const ruta = $("intro");
  ruta.classList.remove("slut");
  ruta.hidden = false;
  clearTimeout(introSlut);
  clearInterval(introDroppar);
  introDroppar = window.setInterval(() => ljuden.spela("dropp"), 2300);
  introSlut = window.setTimeout(slutaBeratta, rader.length * msPerRad + 3500);
}
function slutaBeratta() {
  const ruta = $("intro");
  if (ruta.hidden) return;
  clearTimeout(introSlut);
  clearInterval(introDroppar);
  ruta.classList.add("slut");
  introSlut = window.setTimeout(() => (ruta.hidden = true), 900);
}
$("intro").addEventListener("pointerdown", slutaBeratta);
window.addEventListener("keydown", () => !$("intro").hidden && slutaBeratta(), true);
// Ljudet i lobbyn: ett svagt drag uppifrån och droppar nerifrån, då och
// då (lobbyn i data/ljuden.json).
const LOBBYLJUD = ljudenData.ljuden.lobbyn;
const nastaLobbyljud = LOBBYLJUD.map(() => 0);
setInterval(() => {
  if ($("lobbyn").hidden || document.hidden) return;
  const nu = performance.now();
  LOBBYLJUD.forEach((l, i) => {
    if (nastaLobbyljud[i] && nu >= nastaLobbyljud[i]) ljuden.spela(l.ljud);
    if (!nastaLobbyljud[i] || nu >= nastaLobbyljud[i]) nastaLobbyljud[i] = nu + (l.sek[0] + Math.random() * (l.sek[1] - l.sek[0])) * 1000;
  });
}, 1000);
$("berattaIgen").onclick = () => spel?.intro?.length && beratta(spel.intro, spel.introMsPerRad ?? 2400);

// Nedstigningen (docs/stamningen.md): när vandringen börjar tonar mörkret
// bort medan kameran sjunker ner till trappan, en rad från djupet står en
// stund mitt på skärmen, och något mullrar långt nere. Ett tryck eller en
// tangent hoppar över.
let nedstigen = false;
// akte låter kartan komma fram ur mörkret efter en åktur med gruvbanan
// (docs/vagnen.md), när ett nytt kort med vagnen har kommit: vagnen rusar
// genom berget i mörker, och man ser först var man är när den stannar.
// Korten som redan fanns när sidan kom in visas inte igen.
let sistaVagnKort = -1;
function akte(s: Spelvy) {
  const nr = Math.max(0, ...(s.kort ?? []).filter((k) => k.bild === "vagn").map((k) => k.nr));
  const forsta = sistaVagnKort < 0;
  if (nr <= sistaVagnKort) return;
  sistaVagnKort = nr;
  if (forsta) return;
  const ruta = $("vandringen");
  ruta.classList.remove("akte");
  void ruta.offsetWidth; // så att animationen börjar om
  ruta.classList.add("akte");
  ljuden.spela("mullra", { skala: 2 });
}

// danar låter kameran skaka och djupet mullra när djupet dånar
// (docs/natten.md), men inte när sidan kommer in långt efteråt.
let sistaDanat = 0;
function danar(n: Nattvy | undefined, takt: number) {
  if (!n?.danat || n.danat === sistaDanat) return;
  const forsta = sistaDanat === 0;
  sistaDanat = n.danat;
  if (forsta && takt - n.danat > 50) return;
  const ms = n.skakaMs ?? 3000;
  const ruta = $("vandringen");
  ruta.style.setProperty("--skaka-ms", ms + "ms");
  ruta.classList.remove("skakar");
  void ruta.offsetWidth; // så att animationen börjar om
  ruta.classList.add("skakar");
  ljuden.spela("mullra", { skala: ms / 1000 + 2 });
}

let nedstigningSlut = 0;
function stigNer(rad: string, ms: number) {
  const ruta = $("nedstigning");
  skriv($("nedstigningRad"), rad);
  ruta.style.setProperty("--ms", ms + "ms");
  ruta.classList.remove("igang");
  void ruta.offsetWidth; // så att animationen börjar om
  ruta.classList.add("igang");
  ruta.hidden = false;
  karta3d?.nedstigning(ms);
  ljuden.spela("mullra", { skala: ms / 1000 + 1 });
  clearTimeout(nedstigningSlut);
  nedstigningSlut = window.setTimeout(() => (ruta.hidden = true), ms + 2600);
}
function hoppaOver() {
  const ruta = $("nedstigning");
  if (ruta.hidden) return;
  ruta.hidden = true;
  clearTimeout(nedstigningSlut);
  karta3d?.hoppaOver();
}
$("nedstigning").addEventListener("pointerdown", hoppaOver);
window.addEventListener("keydown", hoppaOver, true);

$("redo").onclick = () => kanal.skicka({ t: "redo" });
$("gaNer").onclick = () => atgard("/spelledare/ner").catch(() => {});
$("tillLobbyn").onclick = () => atgard("/spelledare/lobby").catch(() => {});
// Länken med fröet och vandringen (delad.ts, docs/botten.md, steg 6).
$("delaVandring").onclick = () => {
  const k = kronika?.k;
  const jag = k?.vandrare.find((w) => w.nr === vy?.du);
  if (!k?.fro || !jag) return;
  const lank = lankFor({
    fro: k.fro, niva: jag.djupast ?? 1, guld: jag.uppe ? jag.guld : 0, hur: jag.uppe ? "uppe" : jag.dod ? "dod" : "kvar",
    tal: jag.tal ?? 0, hjarta: !!jag.hjarta,
  });
  navigator.clipboard.writeText(lank).then(
    () => skriv($("delaText"), t("dela_kopierad")),
    () => skriv($("delaText"), lank),
  );
};
// En länk som öppnas i samma flik ändrar bara adressen efter #.
addEventListener("hashchange", () => rita());
// Gå ner i samma djup som den delade vandringen: fröet först.
$("deladNer").onclick = () => {
  const d = lasDelad();
  if (!d) return;
  atgard("/spelledare/fro", { fro: d.fro })
    .then(() => atgard("/spelledare/ner"))
    .then(() => glomDelad())
    .catch(() => {});
};

// Önskemålen till kvällen. En åskådare har ingen vandrare att önska åt.
const askadare = () => !!vy && vy.du < 0;
const onska = (onskan: string) => {
  if (!askadare()) kanal.skicka({ t: "onskan", onskan });
};
// Handlingen vid vandraren (docs/granssnittet.md, steg 2): det som går
// att göra just nu, med sin tangent. Den byggs om bara när handlingen
// byts, så att Safari inte släpper ett klick.
type Handling = { onskan: string; ikon: string; text: string; vars?: Record<string, string> };
let handling: Handling | null = null;
let handlingNyckel = "";
$("handlingen").onclick = () => {
  if (handling) onska(handling.onskan);
};
function valjHandling(s: Spelvy, nere: boolean): Handling | null {
  if (!nere || s.oppnar || s.vevar) return null;
  // Gruvbanan går först, eftersom nedfarten är en ruta man står på
  // (docs/vagnen.md).
  if (s.paBana === "ner") return { onskan: "ner", ikon: "vagn", text: "ak_ner" };
  if (s.paBana === "upp") return { onskan: "ta", ikon: "vinsch", text: "veva_upp" };
  if (s.paBana === "upp_tom") return { onskan: "ta", ikon: "vinsch", text: "veva_upp_tom" };
  if (s.paBana === "slapp") return { onskan: "ta", ikon: "vagn", text: "slapp_vagnen" };
  if (s.kanTala && !s.samtal) return { onskan: "ta", ikon: "tala", text: "tala_med", vars: { namn: s.kanTala } };
  if (s.kanOppna) return { onskan: "ta", ikon: "kista", text: "oppna_kistan" };
  if (s.kanTa) return { onskan: "ta", ikon: "ta", text: "ta_facklan" };
  if (s.kanRasa) return { onskan: "ta", ikon: "ner", text: "rasa_trappan" };
  if (s.paNer) return { onskan: "ner", ikon: "ner", text: "ga_ner_trappa" };
  if (s.vidKlyfta) return { onskan: "ner", ikon: "ner", text: "ga_ner_klyfta" };
  if (s.paUppgang) return { onskan: "upp", ikon: "upp", text: "ga_upp" };
  if ((s.fackla ?? 0) <= 0 && (s.facklor ?? 0) > 0) return { onskan: "tand", ikon: "tand", text: "tand_ny" };
  return null;
}
function visaHandling(h: Handling | null) {
  handling = h;
  const nyckel = h ? h.onskan + "|" + h.ikon + "|" + h.text + "|" + JSON.stringify(h.vars ?? {}) : "";
  const b = $("handlingen");
  b.hidden = !h;
  if (nyckel === handlingNyckel || !h) return;
  handlingNyckel = nyckel;
  b.querySelector(".ikon-bild")!.innerHTML = ikon(h.ikon);
  skriv($("handlingText"), t(h.text, h.vars));
}

// Tangenterna: piltangenterna och WASD går så länge de hålls. Hålls flera
// gäller den senaste, och släpps den gäller den som hölls innan.
const tangenter: Record<string, string> = {
  ArrowUp: "n", ArrowRight: "o", ArrowDown: "s", ArrowLeft: "v",
  w: "n", d: "o", s: "s", a: "v", W: "n", D: "o", S: "s", A: "v",
};
let hallna: string[] = [];
const iVandringen = () => vy?.fas === "omgang" && !$("vandringen").hidden;
window.addEventListener("keydown", (e) => {
  // Med pausmenyn öppen går tangenterna till den, och Esc stänger den.
  if (pausmenyn.oppen) {
    if (e.key === "Escape") {
      e.preventDefault();
      pausmenyn.stang();
    }
    return;
  }
  if (!iVandringen() || e.metaKey || e.ctrlKey || e.altKey) return;
  const hall = tangenter[e.key];
  // Med pergamentet öppet zoomar + och − det, och Esc och K stänger det.
  // Att gå stänger det också.
  if (pergamentet.oppet) {
    if (e.key === "+" || e.key === "-" || e.key === "−") {
      pergamentet.steg(e.key === "+" ? -1 : 1);
      return;
    }
    if (e.key === "Escape" || e.key === "k" || e.key === "K") {
      pergamentet.stang();
      return;
    }
    if (hall) pergamentet.stang();
  }
  if (hall) {
    e.preventDefault();
    if (e.repeat) return;
    hallna = hallna.filter((h) => h !== hall).concat(hall);
    onska("g:" + hall);
  } else if (e.key === "Escape" || e.key === " ") {
    e.preventDefault();
    hallna = [];
    onska("sta");
    // Esc fäller också ihop fönstren och tangenterna (docs/granssnittet.md),
    // och när inget är öppet öppnar den pausmenyn (docs/ljudet.md).
    if (e.key === "Escape") {
      const nagot = !!spel?.samtal || tangenterFasta || (["dockan", "ryggsacken", "journalen"] as const).some((f) => oppen(f));
      samtalet.stang();
      for (const f of ["dockan", "ryggsacken", "journalen"] as const) if (oppen(f)) stang(f);
      tangenterFasta = false;
      visaTangenterna(false);
      if (!nagot) oppnaPausen();
    }
  } else if (e.key === "n" || e.key === "N") {
    onska("ner");
  } else if (e.key === "u" || e.key === "U") {
    onska("upp");
    const jag = spel?.vandrare?.find((w) => w.nr === vy?.du);
    if (jag && !jag.uppe && !spel?.paUppgang) minikartan.blinka();
  } else if (e.key === "g" || e.key === "G") {
    anfallNarmast();
  } else if (e.key === "f" || e.key === "F") {
    onska("ta");
  } else if (e.key === "t" || e.key === "T") {
    onska("tand");
  } else if (e.key === "l" || e.key === "L") {
    onska("l");
  } else if (e.key === "?") {
    vaxlaTangenterna();
  } else if (e.key === "k" || e.key === "K") {
    vaxlaPergamentet();
  } else if (e.key === "i" || e.key === "I") {
    vaxlaFonster("ryggsacken");
  } else if (e.key === "p" || e.key === "P") {
    vaxlaFonster("dockan");
  } else if (e.key === "j" || e.key === "J") {
    vaxlaFonster("journalen");
  } else if (e.key === "m" || e.key === "M") {
    minikartan.vaxla();
    minikartansSkala();
  } else if (e.key === "z" || e.key === "Z") {
    karta3d?.byt(0);
  } else if (e.key === "+") {
    karta3d?.byt(-1);
  } else if (e.key === "-" || e.key === "−") {
    karta3d?.byt(1);
  }
});
window.addEventListener("keyup", (e) => {
  const hall = tangenter[e.key];
  if (!hall || !hallna.includes(hall)) return;
  const forut = hallna[hallna.length - 1];
  hallna = hallna.filter((h) => h !== hall);
  if (!iVandringen() || forut !== hall) return;
  onska(hallna.length ? "g:" + hallna[hallna.length - 1] : "sta");
});
window.addEventListener("blur", () => {
  if (hallna.length && iVandringen()) onska("sta");
  hallna = [];
});
$("taTillbaka").onclick = () => {
  besked = "";
  kanal.taTillbaka();
};

// prickar ritar en prick för var och en. fylld säger när pricken är fylld:
// redo i lobbyn.
function prickar(rot: HTMLElement, platser: PlatsVy[], du: number, fylld: (p: PlatsVy) => boolean) {
  rot.replaceChildren(
    ...platser.map((p) => {
      const kort = el("div", "prick");
      kort.style.setProperty("--farg", platsfarg(p.nr));
      kort.classList.toggle("du", p.nr === du);
      kort.classList.toggle("borta", !p.ansluten);
      kort.classList.toggle("fylld", fylld(p));
      const text = el("div");
      text.style.minWidth = "0";
      text.append(el("div", "namn", p.namn));
      const marken: string[] = [];
      if (p.nr === du) marken.push(t("du"));
      if (p.ai) marken.push(t("ai"));
      if (!p.ansluten) marken.push(t("borta"));
      if (fylld(p) && vy?.fas === "lobby") marken.push(t("ar_redo"));
      if (marken.length) text.append(el("div", "marken", marken.join(" · ")));
      kort.append(el("span", "punkt"), text);
      return kort;
    }),
  );
}

function rita() {
  if (!laddade()) return;
  document.title = t("sidans_titel");
  // Lägesraden längst ned.
  const lageText =
    lage === "tappad" ? t("tappade")
    : lage === "letar" ? t("natet_letar")
    : lage === "hittar_inte" ? t("natet_hittar_inte")
    : lage === "ansluter" && vy ? t("ansluter")
    : "";
  $("lage").hidden = !lageText;
  skriv($("lage"), lageText);

  const beskedText = besked ? t(besked === "stangt" ? "stangt" : besked) : "";
  $("besked").hidden = !beskedText;
  skriv($("beskedText"), beskedText);
  $("taTillbaka").hidden = besked !== "annanflik";

  const harPlats = !!vy && vy.du >= 0 && besked !== "annanflik" && besked !== "stangt";
  $("lobbyn").hidden = !harPlats || vy!.fas !== "lobby";
  // Trappans topp syns bakom lobbyn, och medan vandraren går ner.
  const lobby3d = !!lobbyscen && !$("lobbyn").hidden;
  $("lobbyscen").hidden = !lobby3d && !nerfard;
  document.body.classList.toggle("lobby3d", lobby3d);
  lobbyscen?.visa(lobby3d || nerfard);
  musiken.iLobbyn(harPlats && vy!.fas === "lobby" && !nerfard);
  if (lobby3d && vy) {
    const jag = vy.platser.find((p) => p.nr === vy!.du) ?? vy.platser[0];
    lobbyscen!.uppdatera({ namn: jag?.namn ?? "" });
    if (spel?.forsmak) lobbyscen!.sattForsmak(spel.forsmak);
  }
  const iVandring = harPlats && vy!.fas !== "lobby" && !!spel?.chunkSida;
  $("vandringen").hidden = !iVandring;
  document.body.classList.toggle("nere", iVandring);
  if (!iVandring) {
    badden.tyst();
    musiken.uppdatera(null);
    karta.stanna();
    pergamentet.stang();
    ryggsacken.stang();
    dockan.stang();
  }
  $("loggen").hidden = !spel || spel.logg.length === 0;
  if (spel) $("logg").replaceChildren(...spel.logg.map((r) => el("li", "", r)));
  if (spel && vy) samlaJournalen(spel, iVandring && vy.fas !== "lobby");
  if (!vy || !spel || !harPlats) return;

  if (vy.fas === "lobby") {
    ritaLobbyn(vy, spel);
  }
  else if (iVandring) ritaVandringen(vy, spel);
}

// placeraKorten flyttar kortens rad uppåt när ett öppet fönster står
// under den nere till höger, så att korten aldrig hamnar bakom det
// (docs/punkterna.md, T3).
let kortensBotten = "";
function placeraKorten() {
  const rad = $("spelkort");
  const vanster = window.innerWidth - 14 - rad.offsetWidth;
  let botten = 0;
  for (const f of document.querySelectorAll<HTMLElement>(".fonster")) {
    if (f.hidden || f.offsetParent === null) continue;
    const r = f.getBoundingClientRect();
    if (r.right > vanster && r.bottom > window.innerHeight - 184 - 40) botten = Math.max(botten, window.innerHeight - r.top + 10);
  }
  const ny = botten > 184 ? botten + "px" : "";
  if (ny !== kortensBotten) {
    kortensBotten = ny;
    rad.style.bottom = ny;
  }
}

let samtalOppet = false;
function ritaVandringen(v: Vy, s: Spelvy) {
  const vandrare = s.vandrare ?? [];
  const lage: Kartlage = {
    chunkSida: s.chunkSida!, vandrare, du: v.du, takt: v.takt ?? 0, taktMs: v.taktMs,
    takterPerSteg: s.takterPerSteg ?? 1, pausad: !!v.pausad || v.fas !== "omgang",
    namn: new Map(v.platser.map((p) => [p.nr, p.namn])),
    minne, borta: new Set((s.borta ?? []).map(([x, y]) => x + "," + y)),
    fackla: s.fackla ?? 0, radie: s.radie ?? 1, varelser: s.varelser ?? [], hogar: s.hogar ?? [], fallor: s.fallor ?? [],
    nalar: s.nalar ?? [], uppsatta: s.uppsatta ?? [],
    hem: s.hem,
    ner: s.ner,
    sovaren: s.sovaren,
    natt: s.natt,
    nivaBand: s.nivaBand,
    niva: s.niva,
    sedd: s.sedd,
    vagnar: s.vagnar,
    djur: s.djur,
    framlingar: s.framlingar,
    bruk: s.bruk,
  };
  karta.uppdatera(lage);
  minikartan.uppdatera(lage);
  pergamentet.uppdatera(lage);
  const jag = vandrare.find((w) => w.nr === v.du);
  const slut = v.fas === "slut";
  const paIngangen = !!jag && !jag.uppe && !!s.paUppgang;
  $("slutet").hidden = !slut;
  document.body.classList.toggle("slut", slut);
  if (slut && kronika) kronikan.visa(kronika.k, kronika.chunkar, s.chunkSida!, v.taktMs);
  $("tillLobbyn").hidden = !slut || !s.spelledare;
  $("delaVandring").hidden = !slut || !kronika?.k.fro;
  // Ikonerna står kvar, och en som inte går att använda just nu är grå.
  const nere = !slut && !!jag && !jag.uppe && !jag.dod;
  $("knappraden").hidden = slut || !jag || !!jag.uppe;
  visaHandling(valjHandling(s, nere));
  if (nere && s.samtal && !samtalOppet) ljuden.spela("samtal");
  samtalOppet = nere && !!s.samtal;
  samtalet.visa(nere ? s.samtal : undefined);
  vandrarljud.uppdatera({
    jag, nere, fackla: s.fackla ?? 0, natt: s.natt,
    ruta: (x, y) => minne.ruta(x, y), tema: (x, y) => minne.tema(x, y),
  });
  if (jag && nere) {
    badden.uppdatera({
      nere, niva: s.niva ?? 1, fackla: s.fackla ?? 0, danat: !!s.natt?.danat, vaknat: !!s.natt?.vaknat,
      tema: minne.plats(jag.x, jag.y) === "hjartat" ? "hjartat" : minne.tema(jag.x, jag.y),
    });
  } else badden.tyst();
  musiken.uppdatera(jag && nere ? {
    nere, niva: s.niva ?? 1, x: jag.x, y: jag.y, varelser: s.varelser ?? [], framlingar: s.framlingar ?? [],
    vaknat: !!s.natt?.vaknat,
  } : null);
  placeraKorten();
  namnge($("oppnaSacken"), t("ryggsacken_knapp"));
  namnge($("oppnaDockan"), t("dockan_knapp"));
  namnge($("oppnaPergamentet"), t("pergamentet_knapp"));
  namnge($("oppnaJournalen"), t("journalen_knapp"));
  $("oppnaJournalen").classList.toggle("oppen", !$("journalen").hidden);
  // Nya rader i journalen när den är stängd eller minimerad.
  $("oppnaJournalen").classList.toggle("nytt", olasta > 0);
  $("journalNya").hidden = olasta === 0;
  if (olasta) skriv($("journalNya"), t("journal_nya", { n: olasta }));
  $("oppnaSacken").classList.toggle("oppen", ryggsacken.oppet);
  // Säcken är hopsnörd när ryggsäcken är stängd, och öppen när den är öppen.
  ritaIkon($("oppnaSacken"), ryggsacken.oppet ? "sack_oppen" : "sack");
  $("oppnaDockan").classList.toggle("oppen", dockan.oppet);
  $("oppnaPergamentet").classList.toggle("oppen", pergamentet.oppet);

  // Facklan.
  const fackla = s.fackla ?? 0;
  $("facklan").hidden = slut || !jag || !!jag.uppe || !!jag.dod;
  $("facklanKvar").style.width = Math.round(fackla * 100) + "%";
  $("facklanKvar").parentElement!.classList.toggle("lag", fackla < 0.25);
  skriv($("facklorKvar"), t("i_packningen", { n: s.facklor ?? 0 }));
  // Liven som hjärtan, och guldet.
  const liv = jag?.liv ?? 0;
  $("hjartan").replaceChildren(
    ...Array.from({ length: jag?.maxLiv ?? 0 }, (_, i) => el("span", i < liv ? "hjarta" : "hjarta tomt", "♥")),
  );
  // Vad guldet är värt uppe, när det är mer än guldet (docs/hjartstenen.md).
  const varde = nere && s.varde && s.varde > (s.guld ?? 0) ? t("guld_varde", { varde: s.varde }) : "";
  skriv($("guldet"), t("guld", { guld: s.guld ?? 0 }) + varde + (s.niva ? " · " + t("niva", { niva: s.niva }) : ""));
  $<HTMLButtonElement>("oppnaSacken").disabled = !nere;
  $<HTMLButtonElement>("oppnaDockan").disabled = !nere;
  // De nya raderna syns inte när hela journalen är öppen.
  $("nyaRader").hidden = !nere || oppen("journalen") || !installningar.nyaRader;
  if (jag) dockan.uppdatera({ pa: s.pa ?? [], klass: jag.klass, farg: platsfarg(jag.nr), nere });
  ryggsacken.uppdatera({
    ryggsack: s.ryggsack ?? [], bredvid: s.bredvid ?? [], tyngd: s.tyngd ?? 0, grans: s.tyngdGrans ?? 0,
    guld: s.guld ?? 0, facklor: s.facklor ?? 0, nere, sprak: s.sprak,
  });
  const plats = v.platser.find((p) => p.nr === v.du);
  let text = "";
  if (slut) text = "";
  else if (v.pausad && !pausmenyn.pausar) text = t("pausad");
  else if (jag?.dod) text = t("du_ar_dod");
  else if (s.oppnar) text = t("oppnar") + " " + Math.round(s.oppnar * 100) + " %";
  else if (s.vevar) text = t("vevar") + " " + Math.round(s.vevar * 100) + " %";
  else if (jag?.uppe) text = t("du_ar_uppe");
  else if (plats?.overtagen) text = t("ai_gar_for_dig");
  else if (paIngangen) text = t("pa_ingangen");
  else if (s.slackt && fackla <= 0) text = t("facklan_slackt");
  else if (fackla <= 0) text = t("slocknad");
  skriv($("vandringText"), text);
  $("kartrad").hidden = !text;
}

function ritaLobbyn(v: Vy, s: Spelvy) {
  const redo = new Set(s.redo);
  prickar($("prickar"), v.platser, v.du, (p) => redo.has(p.nr));
  // Spelet är för en, med en enda vandrare (docs/ensam.md,
  // docs/en-vandrare.md): inget att välja, och Gå ner tar en ner.
  $("redo").hidden = true;
  skriv($("lobbyText"), t("lobby_text_ensam"));
  visaBasta($("basta"), $("bastaLista"), t);
  skriv($("redoText"), s.allaRedo ? t("alla_redo_ensam") : "");
  $("gaNer").hidden = !s.spelledare;
  $<HTMLButtonElement>("gaNer").disabled = !s.allaRedo;
  // En vandring någon har delat med en länk (delad.ts).
  const d = s.spelledare ? lasDelad() : null;
  $("delad").hidden = !d;
  if (d) {
    let text = t("basta_rad", { niva: d.niva, guld: d.guld, hur: t("basta_" + d.hur) });
    if (d.hjarta) text += t("basta_hjarta");
    if (d.tal) text += t("basta_tal", { tal: d.tal });
    skriv($("deladText"), text);
    $<HTMLButtonElement>("deladNer").disabled = !s.allaRedo;
  }
}

// Webbläsarprovet läser tillståndet härifrån (verktyg/webbprov.mjs).
// Det kan också önska, för att gå till ingången utan att räkna rutor.
(window as unknown as { djupet: unknown }).djupet = {
  vy: () => vy,
  spel: () => spel,
  onska,
  serNu: (x: number, y: number) => minne.serNu(x, y),
  harSett: (x: number, y: number) => minne.harSett(x, y),
  ruta: (x: number, y: number) => minne.ruta(x, y),
  karta3d: () => !!karta3d,
  kartan: () => karta3d, // för att felsöka i konsolen
  niva: () => karta3d?.nivaNamn() ?? "",
  minikartan: () => minikartan.syns,
  pergamentet: () => pergamentet.oppet,
  ryggsacken: () => ryggsacken.oppet,
  dockan: () => dockan.oppet,
  lobbyscen: () => lobbyscen?.lage() ?? null,
  skarmpunkt: (x: number, y: number) => karta3d?.skarmpunkt(x, y),
  narmasteFackla: (x: number, y: number) => karta3d?.narmasteFackla(x, y) ?? null,
  provaSkugga: () => karta3d?.provaSkugga() ?? false,
  ljuden: () => ljuden.spelat.slice(),
  badden: () => badden.spelar,
  musiken: () => ({ spelar: musiken.spelar, jakt: musiken.jaktStyrka }),
};

laddaTexter("spelarsidan").then(() => {
  visaDatorvarning(t("datorvarning"), t("datorvarning_stang"));
  rita();
});
