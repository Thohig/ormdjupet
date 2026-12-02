// Spelarsidan: lobbyn med en prick och ett slumpat namn för var och en av
// de två och knappen Redo, och vandringen på den platta kartan (platt.ts), där
// tangenterna och tryck blir önskemål. Allt kommer från kvällen som
// tillstånd (lobby.go och vandring.go); sidan ritar bara.
import "./stil.css";
import "./installning";
import spelarsidan from "../../data/spelarsidan.json";
import { atgard, oppnaKanal, tillSkalet, type Lage, type Meddelande } from "./grund/natet";
import { byttSprak, forval, laddade, laddaTexter, t } from "./grund/texter";
import { el, skriv, type PlatsVy, type Vy } from "./grund/vy";
import { platsfarg } from "./farger";
import { PlattKarta, type Chunkvy, type Fallvy, type Hog, type Kartlage, type Kartvy, type Nal, type Nattvy, type Senast, type Sparvy, type Uppsattvy, type Teckenvy, type Teckentyp, type Vandrarvy, type Varelsevy } from "./platt";
import { Karta3d } from "./karta3d";
import { Minne, type Siktvy } from "./minne";
import { Minikartan } from "./minikartan";
import { Pergamentet } from "./pergamentet";
import { Lobbyscen } from "./lobbyscen";
import { Ljuden, type Ljudvy } from "./ljuden";
import { Spelkort, type Kortvy } from "./spelkort";
import { bild } from "./kortbilder";
import { Kronikan, type Kronika } from "./kronikan";
import { Ryggsacken, type Foremalvy } from "./ryggsacken";
import { Dockan } from "./dockan";
import { ikon } from "./ikoner";
import { Fonstren, type Fonsterlage } from "./grund/fonster";

// Spelvy är Ormdjupets del av tillståndet (spelarvy i lobby.go).
type Spelvy = {
  sprak: string;
  spelledare?: boolean;
  redo: number[];
  minst: number;
  allaRedo?: boolean;
  logg: string[];
  loggN?: number[]; // radernas nummer i kvällen, för journalen
  loggSek?: number[]; // sekunden i vandringen när de kom
  takterPerSteg?: number;
  intro?: string[]; // introts stycken, i lobbyn (docs/stamningen.md)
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
  natt?: Nattvy; // natten, utan gräns ingen (natten.go)
  hem?: [number, number]; // den närmaste väg upp man känner till
  kanSatta?: boolean;
  tecken?: Teckenvy[];
  teckenlista?: Teckentyp[];
  ljud?: Ljudvy[];
  kort?: Kortvy[];
  kronika?: Kronika;
  kronikaChunkar?: Chunkvy[];
  avritat?: { cx: number; cy: number; bitar: string }[];
  uppsatta?: Uppsattvy[];
  oppnar?: number;
  ser?: Siktvy;
  borta?: [number, number][];
  sken?: [number, number][];
  radie?: number;
  tittar?: number;
  provlage?: boolean; // båda platserna är AI-vandrare (docs/sallskapet.md)
  varelser?: Varelsevy[];
  hogar?: Hog[];
  fallor?: Fallvy[];
  guld?: number;
  nalar?: Nal[];
  senast?: Senast;
  spar?: Sparvy[];
  klasser?: { id: string; bild: string; namn: string; text: string; styrka: string; svaghet: string }[];
  klass?: Record<string, string>;
  personligheter?: { id: string; namn: string }[]; // AI-platsernas personligheter, med platsen som id
  ryggsack?: Foremalvy[];
  bredvid?: Foremalvy[];
  tyngd?: number;
  tyngdGrans?: number;
  pa?: Foremalvy[];
  slackt?: boolean;
  kanGe?: string;
  bredvidDod?: string;
  // Nära varandra (nara.go, docs/motet.md).
  kanLaka?: boolean; // den andra står bredvid och kan läkas (H)
  laker?: number; // hur långt läkningen har kommit, 0–1
  kanElda?: boolean; // F lägger en fackla i eldstaden
  eldar?: [number, number][]; // eldstäderna som brinner
  varme?: number; // det som är kvar av mötets värme, 0–1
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
let nerfard = false; // vandrarna går ner för trappan i lobbyns scen
let efterNerfard: (() => void) | null = null; // nedstigningen, som väntar på den
if (harWebGL()) {
  $("karta").hidden = true;
  karta3d = new Karta3d($("spelfonstret"), tryck, (namn) => visaNiva(namn));
  zoomGranser();
  karta = karta3d;
} else {
  karta = new PlattKarta($<HTMLCanvasElement>("karta"), tryck);
  $("zoomknappar").hidden = true;
}

// Pergamentet över hela kartan, och minikartan nere till höger, som öppnar
// pergamentet när man trycker på den.
const pergamentet = new Pergamentet($("pergamentet"), $<HTMLCanvasElement>("pergamentCanvas"), $("stangPergamentet"), $("nalval"), (o) => onska(o));
const ljuden = new Ljuden();
const spelkort = new Spelkort($("spelkort"), $("storkort"), () => matchMedia("(max-width: 700px)").matches);
// Ryggsäcken (I) och kistans fönster (ryggsacken.ts). Ett tryck på ett
// föremål visar dess kort stort.
// Dockan (P), med det man har på sig (dockan.ts).
const dockan = new Dockan($("dockan"), $("dockPlatser"), harWebGL() ? $<HTMLCanvasElement>("dockFigur") : null, (o) => onska(o));
const ryggsacken = new Ryggsacken(
  $("ryggsacken"), $("sackYta"), $("sackInfo"), $("kistan"), $("kistYta"), $("kistRubrik"), $("geFalt"), (o) => onska(o), (k) => spelkort.visaStort(k),
  () => matchMedia("(max-width: 700px)").matches, (x, y) => dockan.over(x, y),
);
$("stangDockan").onclick = () => dockan.stang();
$("oppnaDockan").onclick = () => vaxlaFonster("dockan");
$("stangSacken").onclick = () => ryggsacken.stang();
$("oppnaSacken").onclick = () => vaxlaFonster("ryggsacken");
$("taAllt").onclick = () => onska("k:alla");
$("oppnaPergamentet").onclick = () => pergamentet.vaxla();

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
// Med en kolumn (docs/kolumnen.md) står dockan och ryggsäcken öppna i den
// när en vandring börjar.
const medKolumn = matchMedia("(min-width: 900px)");
let kolumnenOppnad = false;
// Krönikan när vandringen är slut; den kommer en gång och sparas här.
const kronikan = new Kronikan($("kronikan"), (k) => spelkort.visaStort(k));
let kronika: { k: Kronika; chunkar: Chunkvy[] } | null = null;
const minikartan = new Minikartan($<HTMLCanvasElement>("minikartan"), () => pergamentet.oppna());

// Fönstren (grund/fonster.ts, docs/kolumnen.md): kartan, ryggsäcken,
// dockan, journalen och ikonerna kan stå i kolumnen eller listen
// under spelfönstret, eller flyta, och minimeras och göras större. På en
// smal skärm är dockan, ryggsäcken och journalen ark från botten. Säcken
// står före dockan, så att det är dockan som hamnar under ikonerna när
// kolumnen inte räcker på en låg skärm.
const fonstren = new Fonstren(
  $("vandringen"), $("kolumnen"), $("listen"), document.body, "djupet-fonster", () => medKolumn.matches,
  () => ({ minimera: t("fonster_minimera"), visa: t("fonster_visa"), dra: t("fonster_dra"), delare: t("fonster_delare") }),
);
const borjan = (plats: Fonsterlage["plats"], ordning: number, x = 0, y = 0): Fonsterlage => ({ plats, ordning, x, y, min: false, stor: false });
const huvudI = (id: string) => $(id).querySelector<HTMLElement>(".rs-huvud")!;
fonstren.lagg({
  id: "kartan", el: $("kartfonster"), huvud: $("kartHuvud"), bredd: 190, start: borjan("kolumnen", 0),
  vidAndring: () => kartansSkala(),
});
// kartansSkala gör minikartan dubbelt så stor när fönstret är större, och
// lite mindre i kolumnen på en låg skärm, så att säcken får plats.
const lagSkarm = matchMedia("(max-height: 960px)");
function kartansSkala() {
  const l = fonstren.lage("kartan");
  minikartan.skala = l?.stor ? 2 : l?.plats === "kolumnen" && lagSkarm.matches ? 0.8 : 1;
  minikartan.rita();
}
lagSkarm.addEventListener("change", kartansSkala);
kartansSkala();
fonstren.lagg({ id: "dockan", el: $("dockan"), huvud: huvudI("dockan"), bredd: 300, start: borjan("kolumnen", 2), ark: true, stang: () => dockan.stang() });
fonstren.lagg({
  id: "ryggsacken", el: $("ryggsacken"), huvud: huvudI("ryggsacken"), bredd: 300, start: borjan("kolumnen", 1),
  // Ett dubbelklick på säcken knyter ihop den till en liten säck, och ett
  // på den lilla öppnar den igen (docs/kolumnen.md).
  dubbelklick: $("ryggsacken"), dubbelMinimerar: true, ark: true, stang: () => ryggsacken.stang(),
});
// Den lilla stängda säcken, som syns när säcken är minimerad på datorn.
{
  const knuten = document.createElement("span");
  knuten.className = "rs-knuten";
  knuten.innerHTML = ikon("sack");
  huvudI("ryggsacken").append(knuten);
}
fonstren.lagg({ id: "journalen", el: $("journalen"), huvud: $("journalHuvud"), bredd: 380, start: borjan("fri", 3, 14, 84), ark: true, stang: () => stangJournalen() });
fonstren.lagg({ id: "ikonerna", el: $("ikonfot"), huvud: $("ikonHuvud"), bredd: 300, start: borjan("kolumnen", 9) });
fonstren.delare($("delareKolumn"), "kolumn");
fonstren.delare($("delareListen"), "listen");
medKolumn.addEventListener("change", () => {
  fonstren.ordna();
  rita();
});
$("stallTillbaka").onclick = () => {
  fonstren.stallTillbaka();
  if (!ryggsacken.oppet) ryggsacken.oppna();
  if (!dockan.oppet) dockan.oppna();
  oppnaJournalen();
};

// vaxlaFonster öppnar ett fönster som är stängt och visar ett som är
// minimerat; annars stänger det. På en smal skärm är bara ett ark öppet.
function vaxlaFonster(id: "dockan" | "ryggsacken" | "journalen") {
  const oppet = id === "dockan" ? dockan.oppet : id === "ryggsacken" ? ryggsacken.oppet : !$("journalen").hidden;
  if (oppet && medKolumn.matches && fonstren.lage(id)?.min) {
    fonstren.minimera(id, false);
    return;
  }
  if (oppet) {
    if (id === "dockan") dockan.stang();
    else if (id === "ryggsacken") ryggsacken.stang();
    else stangJournalen();
    return;
  }
  if (!medKolumn.matches) {
    if (id !== "dockan") dockan.stang();
    if (id !== "ryggsacken") ryggsacken.stang();
    if (id !== "journalen") stangJournalen();
  }
  if (id === "dockan") dockan.oppna();
  else if (id === "ryggsacken") ryggsacken.oppna();
  else oppnaJournalen();
  fonstren.ordna();
}

// Journalen (docs/kolumnen.md): allt som har hänt under vandringen, med
// tiden. Kvällen skickar de senaste raderna med deras nummer, och sidan
// samlar dem, och sparar dem i fliken så att en omladdning har kvar dem.
type Journalrad = { n: number; sek: number; text: string };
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
  li.append(el("span", "journal-tid", t("journal_tid", { n: Math.floor(r.sek / 60) })), document.createTextNode(r.text));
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
  s.logg.forEach((text, i) => {
    if (n[i] > sista) nya.push({ n: n[i], sek: sek[i] ?? 0, text });
  });
  if (!nya.length) return;
  const rader = $("journalRader");
  const nere = rader.scrollHeight - rader.scrollTop - rader.clientHeight < 8;
  journal.push(...nya);
  rader.append(...nya.map(journalRad));
  if (journal.length > 400) {
    journal.splice(0, journal.length - 400);
    while (rader.children.length > 400) rader.firstElementChild!.remove();
  }
  if (nere) rader.scrollTop = rader.scrollHeight;
  const syns = !$("journalen").hidden && !(medKolumn.matches && fonstren.lage("journalen")?.min);
  if (!syns) olasta += nya.length;
  try {
    sessionStorage.setItem(JOURNAL, JSON.stringify(journal));
  } catch {
    // utan lagring har en omladdning bara de senaste raderna
  }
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

// Ikonerna man har använt mest står kvar när ikonernas fönster är
// minimerat (docs/kolumnen.md).
const IKONER = "djupet-ikoner";
const ikonRakning: Record<string, number> = (() => {
  try {
    return JSON.parse(localStorage.getItem(IKONER) ?? "{}") ?? {};
  } catch {
    return {};
  }
})();
const forvalOfta = ["taFacklan", "rista", "oppnaSacken", "gaUpp"];
function markeraOfta() {
  const knappar = [...document.querySelectorAll<HTMLElement>("#ikonerna button.ikon")];
  const topp = knappar
    .map((b, i) => ({ id: b.id, v: (ikonRakning[b.id] ?? 0) * 100 + (forvalOfta.includes(b.id) ? 50 - forvalOfta.indexOf(b.id) : 0) - i * 0.01 }))
    .sort((a, b) => b.v - a.v)
    .slice(0, 4)
    .map((a) => a.id);
  for (const b of knappar) b.classList.toggle("ofta", topp.includes(b.id));
}
for (const b of document.querySelectorAll<HTMLElement>("#ikonerna button.ikon")) {
  b.addEventListener("click", () => {
    ikonRakning[b.id] = (ikonRakning[b.id] ?? 0) + 1;
    try {
      localStorage.setItem(IKONER, JSON.stringify(ikonRakning));
    } catch {
      // räkningen gäller bara den här gången
    }
    markeraOfta();
  });
}
markeraOfta();

// visaNiva skriver kamerans nivå mellan knapparna, en stund efter bytet.
let nivaTimer = 0;
function visaNiva(namn: string) {
  const el = $("zoomNiva");
  el.textContent = namn ? t(namn) : "";
  el.classList.add("syns");
  clearTimeout(nivaTimer);
  nivaTimer = window.setTimeout(() => el.classList.remove("syns"), 1400);
  zoomGranser();
}
$("zoomIn").onclick = () => karta3d?.byt(-1);
$("zoomUt").onclick = () => karta3d?.byt(1);
// Knapparna är grå när det inte finns någon nivå åt det hållet.
function zoomGranser() {
  $<HTMLButtonElement>("zoomIn").disabled = !!karta3d && !karta3d.kan(-1);
  $<HTMLButtonElement>("zoomUt").disabled = !!karta3d && !karta3d.kan(1);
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

// Med ett finger finns inget tangentbord: hjälptexten säger tryck, och
// ikonerna visar inte tangenten (stil.css).
const fingret = matchMedia("(pointer: coarse)");

// Hjälptexten står tills vandraren har tagit hjalpSteg steg, och tonar
// sedan bort. ? visar den igen, eller döljer den.
const hjalpSteg = 10;
// Stegen sparas i fliken, så att hjälpen inte kommer tillbaka efter en
// omladdning mitt i vandringen.
const HJALPEN = "djupet-hjalpen";
let hjalpen = { steg: 0, ruta: "", visad: false };
try {
  hjalpen.steg = Number(sessionStorage.getItem(HJALPEN)) || 0;
} catch {
  // ingen lagring
}
function sparaHjalpen() {
  try {
    sessionStorage.setItem(HJALPEN, String(hjalpen.steg));
  } catch {
    // ingen lagring
  }
}
let hjalpLage: "syns" | "tonar" | "borta" = "syns";
let hjalpTimer = 0;
$("hjalpen").onclick = () => {
  const syns = hjalpen.visad || hjalpen.steg < hjalpSteg;
  hjalpen.visad = !syns;
  if (syns) hjalpen.steg = hjalpSteg;
  sparaHjalpen();
  rita();
};

// Spelledaren som öppnar sidan utan länk kommer till skalet.
tillSkalet("skal.html");

// En åskådare i provläget (?titta=0) tar ingen plats och följer en
// AI-vandrare (docs/sikten.md).
// Vandraren åskådaren följer sparas i fliken, så att en omladdning följer
// samma vandrare.
const TITTAR = "djupet-tittar";
const sparadTittar = (): number | null => {
  try {
    const v = sessionStorage.getItem(TITTAR);
    return v === null ? null : Number(v) || 0;
  } catch {
    return null;
  }
};
const sparaTittar = () => {
  try {
    sessionStorage.setItem(TITTAR, String(tittar));
  } catch {
    // utan sessionStorage börjar omladdningen med den första
  }
};
const tittaParam = new URLSearchParams(location.search).get("titta");
let tittar = tittaParam === null ? -1 : (sparadTittar() ?? (Number(tittaParam) || 0));
// sjalvTittar är sant när sidan tittar för att spelledaren har låtit två
// AI-vandrare gå ner, och slutar när sidan får en plats igen.
let sjalvTittar = false;
// foljd är vandraren som kvällen senast sa att åskådaren följer. Kartan
// glöms först när den byter, eftersom den nya vandrarens chunkar kommer
// i samma tillstånd. Säger kvällen en annan än tittar frågar sidan igen,
// högst en gång i sekunden, så att ett byte som försvann inte lämnar
// sidan och kvällen oense om vem man följer.
let foljd: number | undefined;
let fragadeTitta = 0;
const fragaTitta = () => {
  fragadeTitta = performance.now();
  kanal.skicka({ t: "titta", nr: tittar });
};

const kanal = oppnaKanal({
  titta: tittar >= 0,
  vidMeddelande: (m: Meddelande) => {
    switch (m.t) {
      case "tillstand": {
        const forut = vy?.fas;
        vy = m.grund as Vy;
        spel = m.spel as Spelvy;
        // Från lobbyn går vandrarna ner för trappan innan nedstigningen.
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
          spelkort.glom();
          kronikan.glom();
          kronika = null;
          kolumnenOppnad = false;
          glomJournalen();
          nedstigen = false;
          sistaDanat = 0;
        }
        // Åskådaren har bytt vandrare: det den förra såg glöms, och korten
        // den nya redan har fått vänds inte upp.
        const bytt = spel.tittar !== undefined && foljd !== undefined && spel.tittar !== foljd;
        if (bytt) {
          karta.glom();
          minne.glom();
          glomJournalen();
        }
        foljd = spel.tittar;
        if (tittar >= 0 && spel.tittar !== undefined && spel.tittar !== tittar && performance.now() - fragadeTitta > 1000) fragaTitta();
        if (spel.chunks) {
          for (const c of spel.chunks) minne.chunk(c, spel.chunkSida ?? 32);
          karta.nyaChunks(spel.chunks);
        }
        if (spel.ser) minne.nyttSer(spel.ser, spel.chunkSida ?? 32);
        if (spel.avritat) minne.nyttAvritat(spel.avritat, spel.chunkSida ?? 32);
        if (spel.kronika) kronika = { k: spel.kronika, chunkar: spel.kronikaChunkar ?? [] };
        if (vy.fas === "lobby" && tittar < 0 && spel.intro?.length && !introVisat()) beratta(spel.intro, spel.introMsPerRad ?? 2400);
        // Korten som kom i vandringens sista takt, som gryningen och den
        // sista som går upp, visas också när den just har slutat, men inte
        // efter en omladdning i slutet (docs/losa-tradar-2.md).
        if (vy.fas === "slut" && forut === "omgang") spelkort.nya(spel.kort ?? []);
        if (vy.fas === "omgang") {
          danar(spel.natt, vy.takt ?? 0);
          ljuden.nya(spel.ljud ?? []);
          if (!bytt) spelkort.nya(spel.kort ?? []);
          if (spel.nedstigning && !nedstigen) {
            nedstigen = true;
            const rad = spel.nedstigning, ms = spel.nedstigningMs ?? 3000;
            if (nerfard) efterNerfard = () => stigNer(rad, ms);
            else stigNer(rad, ms);
          }
        }
        if (spel.provlage && vy.du < 0 && tittar < 0) {
          tittar = sparadTittar() ?? 0;
          sjalvTittar = true;
          kanal.skicka({ t: "titta", nr: tittar });
        } else if (sjalvTittar && vy.du >= 0) {
          tittar = -1;
          sjalvTittar = false;
        }
        if (vy.du >= 0 || spel.tittar !== undefined) besked = "";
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
  introDroppar = window.setInterval(() => ljuden.droppe(), 2300);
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
// Ljudet i lobbyn: ett svagt drag uppifrån och droppar nerifrån.
setInterval(() => {
  if ($("lobbyn").hidden || document.hidden) return;
  if (Math.random() < 0.35) ljuden.droppe();
  if (Math.random() < 0.1) ljuden.vind();
}, 3000);
$("berattaIgen").onclick = () => spel?.intro?.length && beratta(spel.intro, spel.introMsPerRad ?? 2400);

// Nedstigningen (docs/stamningen.md): när vandringen börjar tonar mörkret
// bort medan kameran sjunker ner till trappan, en rad från djupet står en
// stund mitt på skärmen, och något mullrar långt nere. Ett tryck eller en
// tangent hoppar över.
let nedstigen = false;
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
  ljuden.mullra(ms / 1000 + 2);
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
  ljuden.mullra(ms / 1000 + 1);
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

// Önskemålen till kvällen. En åskådare har ingen vandrare att önska åt.
const askadare = () => !!vy && vy.du < 0;
const onska = (onskan: string) => {
  if (!askadare()) kanal.skicka({ t: "onskan", onskan });
};
$("gaUpp").onclick = () => onska("upp");
// Följ ber om den vandrare knappen visar namnet på, den andra än den
// kvällen säger att man följer, i stället för att växla sitt eget tal.
$("folj").onclick = () => {
  const nu = spel?.tittar ?? tittar;
  const andra = vy?.platser.find((p) => p.nr !== nu);
  if (!andra) return;
  tittar = andra.nr;
  sparaTittar();
  fragaTitta();
};
$("taFacklan").onclick = () => onska("ta");
$("rista").onclick = () => valjTecken();
$("laggFackla").onclick = () => onska("l");

// valjTecken visar tecknen att rista (R), eller döljer listan.
function valjTecken() {
  const v = $("teckenval");
  if (askadare()) return;
  if (!v.hidden) {
    v.hidden = true;
    return;
  }
  v.replaceChildren(
    el("div", "", t("rista_valj")),
    ...(spel?.teckenlista ?? []).map((typ) => {
      const k = el("button", "", typ.glyf + "  " + typ.namn);
      k.onclick = () => {
        onska("r:" + typ.id);
        v.hidden = true;
      };
      return k;
    }),
  );
  v.hidden = false;
}
$("tandNy").onclick = () => onska("tand");
$("laka").onclick = () => onska("lk");

// Tangenterna: piltangenterna och WASD går så länge de hålls. Hålls flera
// gäller den senaste, och släpps den gäller den som hölls innan.
const tangenter: Record<string, string> = {
  ArrowUp: "n", ArrowRight: "o", ArrowDown: "s", ArrowLeft: "v",
  w: "n", d: "o", s: "s", a: "v", W: "n", D: "o", S: "s", A: "v",
};
let hallna: string[] = [];
const iVandringen = () => vy?.fas === "omgang" && !$("vandringen").hidden;
window.addEventListener("keydown", (e) => {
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
  } else if (e.key === "h" || e.key === "H") {
    onska("lk");
  } else if (e.key === "r" || e.key === "R") {
    valjTecken();
  } else if (e.key === "l" || e.key === "L") {
    onska("l");
  } else if (e.key === "k" || e.key === "K") {
    pergamentet.vaxla();
  } else if (e.key === "i" || e.key === "I") {
    vaxlaFonster("ryggsacken");
  } else if (e.key === "p" || e.key === "P") {
    vaxlaFonster("dockan");
  } else if (e.key === "j" || e.key === "J") {
    vaxlaFonster("journalen");
  } else if (e.key === "m" || e.key === "M") {
    minikartan.vaxla();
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
function prickar(rot: HTMLElement, platser: PlatsVy[], du: number, fylld: (p: PlatsVy) => boolean, s?: Spelvy) {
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
      const klass = s?.klasser?.find((c) => c.id === s.klass?.[String(p.nr)]);
      if (klass) marken.push(klass.namn);
      const pers = s?.personligheter?.find((q) => q.id === String(p.nr));
      if (pers) marken.push(pers.namn);
      if (p.ai) marken.push(t("ai"));
      if (p.spelledare) marken.push(t("spelledare"));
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

  // Med två AI-vandrare väntar den utan plats på att få följa dem.
  const tvaAI = !!vy && !!spel?.provlage && vy.du < 0 && vy.fas === "lobby" && besked !== "stangt";
  const beskedText = tvaAI ? "" : besked ? t(besked === "stangt" ? "stangt" : besked) : "";
  $("besked").hidden = !beskedText;
  skriv($("beskedText"), beskedText);
  $("taTillbaka").hidden = besked !== "annanflik";

  const harPlats = !!vy && (vy.du >= 0 || spel?.tittar !== undefined || tvaAI) && besked !== "annanflik" && besked !== "stangt";
  $("tillVard").hidden = !spel?.spelledare;
  $("lobbyn").hidden = !harPlats || vy!.fas !== "lobby";
  // Trappans topp syns bakom lobbyn, och medan vandrarna går ner.
  const lobby3d = !!lobbyscen && !$("lobbyn").hidden;
  $("lobbyscen").hidden = !lobby3d && !nerfard;
  document.body.classList.toggle("lobby3d", lobby3d);
  lobbyscen?.visa(lobby3d || nerfard);
  if (lobby3d && vy && spel) {
    const redo = new Set(spel.redo);
    lobbyscen!.uppdatera(
      vy.platser.map((p) => ({
        nr: p.nr,
        namn: p.namn,
        klass: spel!.klass?.[String(p.nr)] ?? "",
        lage: !p.ai && !p.ansluten ? "slocknad" : redo.has(p.nr) ? "tand" : "osar",
      })),
    );
  }
  const iVandring = harPlats && vy!.fas !== "lobby" && !!spel?.chunkSida;
  $("vandringen").hidden = !iVandring;
  document.body.classList.toggle("nere", iVandring);
  if (!iVandring) {
    karta.stanna();
    pergamentet.stang();
    ryggsacken.stang();
    dockan.stang();
  }
  $("loggen").hidden = !spel || spel.logg.length === 0;
  const foljd = spel?.tittar !== undefined ? vy?.platser.find((p) => p.nr === spel!.tittar) : undefined;
  $("loggFor").hidden = !foljd;
  if (foljd) skriv($("loggFor"), t("logg_for", { namn: foljd.namn }));
  if (spel) $("logg").replaceChildren(...spel.logg.map((r) => el("li", "", r)));
  if (spel && vy) samlaJournalen(spel, iVandring && vy.fas !== "lobby");
  $("journalFor").hidden = !foljd;
  if (foljd) skriv($("journalFor"), t("logg_for", { namn: foljd.namn }));
  if (!vy || !spel || !harPlats) return;

  if (vy.fas === "lobby") {
    if (hjalpen.steg) {
      hjalpen = { steg: 0, ruta: "", visad: false }; // varje vandring börjar med hjälpen
      sparaHjalpen();
    }
    ritaLobbyn(vy, spel);
  }
  else if (iVandring) ritaVandringen(vy, spel);
}

function ritaVandringen(vv: Vy, s: Spelvy) {
  // Åskådaren ser det vandraren den följer ser, som om den vore sin egen.
  const v = vv.du >= 0 ? vv : { ...vv, du: s.tittar ?? -1 };
  const vandrare = s.vandrare ?? [];
  const lage: Kartlage = {
    chunkSida: s.chunkSida!, vandrare, du: v.du, takt: v.takt ?? 0, taktMs: v.taktMs,
    takterPerSteg: s.takterPerSteg ?? 1, pausad: !!v.pausad || v.fas !== "omgang",
    namn: new Map(v.platser.map((p) => [p.nr, p.namn])),
    minne, borta: new Set((s.borta ?? []).map(([x, y]) => x + "," + y)), sken: s.sken ?? [],
    fackla: s.fackla ?? 0, radie: s.radie ?? 1, varelser: s.varelser ?? [], hogar: s.hogar ?? [], fallor: s.fallor ?? [],
    nalar: s.nalar ?? [], senast: s.senast, spar: s.spar ?? [], uppsatta: s.uppsatta ?? [], tecken: s.tecken ?? [], teckenlista: s.teckenlista ?? [],
    andra: v.platser.find((p) => p.nr !== v.du)?.nr,
    hem: s.hem,
    natt: s.natt,
    eldar: s.eldar ?? [],
    varme: s.varme ?? 0,
  };
  karta.uppdatera(lage);
  minikartan.uppdatera(lage);
  pergamentet.uppdatera(lage);
  const jag = vandrare.find((w) => w.nr === v.du);
  const slut = v.fas === "slut";
  const paIngangen = !!jag && !jag.uppe && !!s.paUppgang;
  $("slutet").hidden = !slut;
  document.body.classList.toggle("slut", slut);
  if (slut && kronika) kronikan.visa(kronika.k, kronika.chunkar, s.chunkSida!, v.taktMs, s.teckenlista ?? []);
  $("tillLobbyn").hidden = !slut || !s.spelledare;
  // Åskådaren ser vandraren, men gör inget åt hen.
  const tittarBara = vv.du < 0;
  // Ikonerna står kvar, och en som inte går att använda just nu är grå.
  const nere = !slut && !!jag && !jag.uppe && !jag.dod && vv.du >= 0;
  $("ikonerna").hidden = slut || tittarBara || !jag || !!jag.uppe;
  const kanF = nere && !!(s.kanTa || s.kanOppna || s.kanElda || s.kanSatta) && !s.oppnar;
  const fNamn = s.kanOppna ? "oppna_kistan" : s.kanTa ? "ta_facklan" : s.kanElda ? "elda" : "satt_upp_facklan";
  ritaIkon($("taFacklan"), s.kanOppna ? "kista" : s.kanTa || !kanF ? "ta" : s.kanElda ? "elda" : "satt");
  namnge($("taFacklan"), t(fNamn));
  $<HTMLButtonElement>("taFacklan").disabled = !kanF;
  $<HTMLButtonElement>("gaUpp").disabled = !nere || !paIngangen;
  namnge($("gaUpp"), t("ga_upp"));
  namnge($("tandNy"), t("tand_ny"));
  namnge($("laka"), t("laka"));
  $<HTMLButtonElement>("laka").disabled = !nere || !s.kanLaka;
  namnge($("rista"), t("rista"));
  namnge($("laggFackla"), t("lagg_fackla"));
  namnge($("oppnaSacken"), t("ryggsacken_knapp"));
  namnge($("oppnaDockan"), t("dockan_knapp"));
  namnge($("oppnaPergamentet"), t("pergamentet_knapp"));
  namnge($("oppnaJournalen"), t("journalen_knapp"));
  namnge($("stallTillbaka"), t("stall_tillbaka"));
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
  skriv($("guldet"), t("guld", { guld: s.guld ?? 0 }));
  $<HTMLButtonElement>("tandNy").disabled = !nere || !(s.facklor ?? 0);
  $<HTMLButtonElement>("rista").disabled = !nere;
  $<HTMLButtonElement>("laggFackla").disabled = !nere || !(s.facklor ?? 0);
  $<HTMLButtonElement>("oppnaSacken").disabled = !nere;
  $<HTMLButtonElement>("oppnaDockan").disabled = !nere;
  if (nere && medKolumn.matches && !kolumnenOppnad) {
    kolumnenOppnad = true;
    if (!ryggsacken.oppet) ryggsacken.oppna();
    if (!dockan.oppet) dockan.oppna();
    oppnaJournalen();
  }
  if (jag) dockan.uppdatera({ pa: s.pa ?? [], klass: jag.klass, farg: platsfarg(jag.nr), nere });
  ryggsacken.uppdatera({
    ryggsack: s.ryggsack ?? [], bredvid: s.bredvid ?? [], tyngd: s.tyngd ?? 0, grans: s.tyngdGrans ?? 0,
    guld: s.guld ?? 0, facklor: s.facklor ?? 0, nere, sprak: s.sprak, kanGe: s.kanGe, bredvidDod: s.bredvidDod,
  });
  if (!nere) $("teckenval").hidden = true;
  const plats = v.platser.find((p) => p.nr === v.du);
  let text = "";
  if (slut) text = "";
  else if (v.pausad) text = t("pausad");
  else if (jag?.dod && jag.irr) text = t("du_ar_irrbloss");
  else if (jag?.dod) text = t("du_ar_dod");
  else if (s.oppnar) text = t("oppnar") + " " + Math.round(s.oppnar * 100) + " %";
  else if (s.laker) text = t("laker") + " " + Math.round(s.laker * 100) + " %";
  else if (jag?.uppe) text = t("du_ar_uppe");
  else if (plats?.overtagen) text = t("ai_gar_for_dig");
  else if (paIngangen) text = t("pa_ingangen");
  else if (s.slackt && fackla <= 0) text = t("facklan_slackt");
  else if (fackla <= 0) text = t("slocknad");
  // Åskådaren kan följa den andra.
  const andra = v.platser.find((p) => p.nr !== v.du);
  $("folj").hidden = vv.du >= 0 || !andra;
  if (andra) skriv($("folj"), t("folj", { namn: andra.namn }));
  if (vv.du < 0) {
    const jagNamn = v.platser.find((p) => p.nr === v.du)?.namn ?? "";
    text = t("tittar_pa", { namn: jagNamn }) + (text ? " " + text : "");
  }
  skriv($("vandringText"), text);
  $("kartrad").hidden = !text && $("folj").hidden;
  // Hjälptexten räknar stegen den här vandringen.
  if (jag && !jag.uppe) {
    const ruta = jag.x + "," + jag.y;
    if (hjalpen.ruta && ruta !== hjalpen.ruta && hjalpen.steg < hjalpSteg) {
      hjalpen.steg++;
      sparaHjalpen();
    }
    hjalpen.ruta = ruta;
  }
  const styrning = $("styrning");
  const visa = !slut && vv.du >= 0 && (hjalpen.visad || hjalpen.steg < hjalpSteg);
  styrning.textContent = visa || hjalpLage === "tonar" ? t(fingret.matches ? "styrning_tryck" : "styrning") : "";
  if (visa) {
    clearTimeout(hjalpTimer);
    hjalpLage = "syns";
    styrning.hidden = false;
    styrning.classList.remove("tonar");
  } else if (hjalpLage === "syns") {
    // Den tonar bort och tar sedan ingen plats, så att loggen flyttar ner.
    hjalpLage = "tonar";
    styrning.classList.add("tonar");
    hjalpTimer = window.setTimeout(() => {
      hjalpLage = "borta";
      styrning.hidden = true;
    }, 700);
  }
}

function ritaLobbyn(v: Vy, s: Spelvy) {
  const redo = new Set(s.redo);
  prickar($("prickar"), v.platser, v.du, (p) => redo.has(p.nr), s);
  // Klasserna att välja mellan.
  const min = s.klass?.[String(v.du)];
  // Korten byggs bara om när de ändras, så att ett klick på ett kort inte
  // släpps av Safari (skriv i grund/vy.ts).
  const nyckel = JSON.stringify([s.klasser, min, t("styrka")]);
  if ($("klasser").dataset.nyckel !== nyckel) {
    $("klasser").dataset.nyckel = nyckel;
    $("klasser").replaceChildren(
      ...(s.klasser ?? []).map((c) => {
        // Klassen som ett spelkort: namnet, bilden, texten, styrkan och
        // svagheten.
        const k = el("button", "klasskort okort" + (c.id === min ? " vald" : ""));
        k.dataset.klass = c.id;
        const fram = el("div", "ok-front");
        const b = el("div", "ok-bild");
        b.innerHTML = bild(c.bild);
        const rader = el("div", "ok-rader");
        rader.append(el("div", "styrka", t("styrka") + ": " + c.styrka), el("div", "svaghet", t("svaghet") + ": " + c.svaghet));
        fram.append(el("div", "ok-namn", c.namn), b, el("div", "ok-text", c.text), rader);
        k.append(fram);
        k.onclick = () => kanal.skicka({ t: "klass", klass: c.id });
        return k;
      }),
    );
  }
  $<HTMLButtonElement>("redo").disabled = !min;
  const jagRedo = redo.has(v.du);
  skriv($("redo"), t(jagRedo ? "inte_redo" : "redo"));
  $("redo").classList.toggle("andra", jagRedo);
  // Ensam med -min 1 (docs/sallskapet.md): en plats, och en redo räcker.
  const ensam = s.minst === 1 && v.platser.length === 1;
  skriv($("lobbyText"), t(ensam ? "lobby_text_ensam" : "lobby_text"));
  const har = v.platser.filter((p) => p.ansluten).length;
  const vantar = v.platser.filter((p) => p.ansluten && !redo.has(p.nr)).length;
  let text = "";
  if (!min) text = t("valj_forst");
  else if (s.allaRedo) text = t(ensam ? "alla_redo_ensam" : "alla_redo");
  else if (har < s.minst) text = t("for_fa", { antal: s.minst });
  else if (vantar === 1) text = t("vantar_pa_en");
  else text = t("vantar_pa", { antal: vantar });
  // Åskådaren med två AI-vandrare (docs/sallskapet.md) ser vandrarna vid
  // trappan men väljer inget.
  const askar = v.du < 0;
  $("valjKlass").hidden = askar;
  $("klasser").hidden = askar;
  $("redo").hidden = askar;
  if (askar) {
    skriv($("lobbyText"), t("tva_ai"));
    text = s.allaRedo && !s.spelledare ? t("alla_redo") : "";
  }
  skriv($("redoText"), text);
  $("gaNer").hidden = !s.spelledare;
  $<HTMLButtonElement>("gaNer").disabled = !s.allaRedo;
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
};

laddaTexter("spelarsidan").then(rita);
