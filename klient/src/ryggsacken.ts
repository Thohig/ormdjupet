// Ryggsäcken (docs/foremalen.md): ett fönster ovanpå kartan, öppnat med I
// eller knappen, med det vandraren bär. På datorn ligger föremålen fritt
// där man släppte dem och flyttas genom att dras; drar man ut ett ur
// säcken släpps det på golvet. Ett tryck på ett föremål visar dess
// spelkort.
// Kistans fönster visar det som ligger i en öppen kista eller en hög
// bredvid, och tar det med ett tryck. Kvällen avgör allt (foremal.go);
// sidan skickar bara önskemål.
import { t } from "./grund/texter";
import { el } from "./grund/vy";
import { bild } from "./kortbilder";
import { myntbild, sackbild } from "./ikoner";
import type { Kortvy } from "./spelkort";

// Foremalvy är ett föremål som kvällen skickar (foremalvy i foremal.go).
export type Foremalvy = {
  id: number; typ: string; namn: string; kort: string; bild: string; tyngd: number; plats: string;
  rader?: { text: string; ton?: string }[]; x?: number; y?: number;
  dryck?: boolean; // dricks i stället för att tas på (drycker.go)
  ord?: string; // knappens text för det som används i stället för att drickas
  forbannad?: boolean;
  kast?: number; // hur många rutor bort det går att kasta (bruket.go)
  bruk?: boolean; // läggs ut eller släpps med ett dubbelklick (bruket.go)
};

// Sackvy är det ryggsäcken visar.
export type Sackvy = {
  ryggsack: Foremalvy[];
  bredvid: Foremalvy[];
  tyngd: number;
  grans: number;
  guld: number;
  facklor: number;
  nere: boolean; // vandraren är nere och kan ta och släppa
  sprak: string;
};

// En tyngd med högst en decimal, som kvällen skriver den: med komma på
// svenska.
let sprak = "sv";
const tal = (f: number) => {
  const s = String(Math.round(f * 10) / 10);
  return sprak === "sv" ? s.replace(".", ",") : s;
};

export class Ryggsacken {
  oppet = false;
  private senast = ""; // det som ritades senast, så att samma inte ritas om
  private drar: HTMLElement | null = null;
  private kortTimer = 0; // kortet väntar, så att ett dubbelklick hinner ta på i stället
  private vy: Sackvy | null = null;

  constructor(
    private rot: HTMLElement, // fönstret
    private yta: HTMLElement, // där föremålen ligger
    private info: HTMLElement, // tyngden och guldet
    private kistan: HTMLElement, // kistans fönster
    private kistYta: HTMLElement,
    private kistRubrik: HTMLElement,
    private onska: (o: string) => void,
    private visaKort: (k: Kortvy) => void,
    private overDockan: (x: number, y: number) => boolean, // släpps det på dockan tas det på
    private rutaPa: (x: number, y: number) => [number, number] | null = () => null, // rutan på kartan under en punkt
  ) {}

  vaxla() {
    if (this.oppet) this.stang();
    else this.oppna();
  }

  oppna() {
    this.oppet = true;
    this.rot.hidden = false;
    this.senast = "";
    if (this.vy) this.uppdatera(this.vy);
  }

  stang() {
    this.oppet = false;
    this.rot.hidden = true;
  }

  // kort ger föremålets spelkort.
  private kort(f: Foremalvy, nr: number): Kortvy {
    const v = this.vy;
    const rad = v ? t("rad_tyngd", { n: tal(f.tyngd), bar: tal(v.tyngd), grans: tal(v.grans) }) : "";
    return { nr, slag: "foremal", bild: f.bild, rubrik: f.namn, text: f.kort, rader: [...(f.rader ?? []), ...(rad ? [{ text: rad }] : [])] };
  }

  uppdatera(v: Sackvy) {
    this.vy = v;
    sprak = v.sprak;
    this.ritaKistan(v);
    if (!this.oppet || this.drar) return;
    const nyckel = JSON.stringify(v);
    if (nyckel === this.senast) return;
    this.senast = nyckel;

    // Säcken har ingen text (docs/kolumnen.md): tyngden står när man håller
    // musen över den, och journalen säger när den är för tung.
    const over = v.tyngd > v.grans;
    this.rot.classList.toggle("tung", over);
    this.yta.title = t("tyngd", { bar: tal(v.tyngd), grans: tal(v.grans) });
    this.info.replaceChildren();

    // Facklorna och guldet ligger också i säcken, som små facklor och en
    // hög guld (docs/kolumnen.md).
    const fasta = this.fasta(v);
    // En tom säck är bara tom, utan text.
    if (!v.ryggsack.length && !fasta.length) {
      this.yta.replaceChildren();
      return;
    }
    this.yta.replaceChildren(...fasta, ...v.ryggsack.map((f, i) => this.sak(f, i, v.nere)));
  }

  // fasta ger facklorna i packningen, en liten fackla för var och en, och
  // guldet som en hög som växer med beloppet. De dras som föremålen: inne
  // i säcken flyttas de (bara på den här sidan, sessionStorage), en fackla
  // som dras ut läggs på golvet (L) och en som dras till dockan tänds (T).
  private fasta(v: Sackvy): HTMLElement[] {
    const ut: HTMLElement[] = [];
    for (let i = 0; i < v.facklor; i++) {
      const b = el("span", "rs-fast rs-fackla");
      b.dataset.egen = "";
      b.innerHTML = sackbild("fackla");
      b.title = t("sack_facklor", { n: v.facklor });
      const lage = fastaLage["fackla" + i] ?? { x: 0.14 + i * 0.07, y: 0.8 - i * 0.03 };
      b.style.left = lage.x * 100 + "%";
      b.style.top = lage.y * 100 + "%";
      this.dra(b, {
        dit: (x, y) => sparaFast("fackla" + i, x, y),
        ut: () => this.onska("l"),
        dockan: () => this.onska("tand"),
      });
      ut.push(b);
    }
    // Guldet ligger i en eller flera högar av mynt. En hög flyttas genom
    // att dras; med skift delas den, och halva högen följer med. En hög som
    // släpps på en annan slås ihop med den, och en som dras till Ge till
    // ges bort. Hur mycket en hög är syns när man håller musen över den.
    const hogar = guldhogar(v.guld);
    hogar.forEach((h, i) => {
      const b = el("span", "rs-fast rs-guld");
      b.dataset.egen = "";
      b.innerHTML = myntbild(h.n);
      b.title = t("sack_guld", { n: h.n }) + (h.n > 1 ? "\n" + t("sack_dela") : "");
      b.style.left = h.x * 100 + "%";
      b.style.top = h.y * 100 + "%";
      this.dra(b, {
        dit: (x, y, skift) => {
          flyttaHog(i, x, y, skift, this.yta.getBoundingClientRect());
          this.ritaOm();
        },
      });
      ut.push(b);
    });
    return ut;
  }

  // ritaOm ritar säcken igen när något bara sidan vet om har ändrats, som
  // guldets högar.
  private ritaOm() {
    this.senast = "";
    if (this.vy) this.uppdatera(this.vy);
  }

  // dra gör att b går att dra i säcken. dit får läget när det släpps inne
  // i säcken, ut när det släpps utanför, dockan när det släpps på dockan och
  // ge på fältet Ge till; utan ut eller dockan glider det tillbaka. Ett
  // klick utan att dra är klick.
  private dra(
    b: HTMLElement,
    s: {
      dit: (x: number, y: number, skift: boolean) => void;
      ut?: (klientX: number, klientY: number) => void;
      dockan?: () => void;
      klick?: () => void;
      pa?: (annan: HTMLElement) => boolean; // släppt på en annan sak i säcken
    },
  ) {
    let start: { x: number; y: number; left: string; top: string; skift: boolean } | null = null;
    let flyttad = false;
    const slut = () => {
      start = null;
      this.drar = null;
      b.classList.remove("ut");
    };
    b.onpointerdown = (e) => {
      if (!this.vy?.nere) return;
      e.preventDefault(); // inte markera text på sidan
      start = { x: e.clientX, y: e.clientY, left: b.style.left, top: b.style.top, skift: e.shiftKey };
      flyttad = false;
      this.drar = b;
      b.setPointerCapture(e.pointerId);
    };
    b.onpointermove = (e) => {
      if (!start) return;
      if (Math.abs(e.clientX - start.x) + Math.abs(e.clientY - start.y) > 4) flyttad = true;
      if (!flyttad) return;
      const r = this.yta.getBoundingClientRect();
      b.style.left = ((e.clientX - r.left) / r.width) * 100 + "%";
      b.style.top = ((e.clientY - r.top) / r.height) * 100 + "%";
      b.classList.toggle("ut", !inom(this.rot.getBoundingClientRect(), e.clientX, e.clientY) && !this.overDockan(e.clientX, e.clientY));
    };
    b.onpointerup = (e) => {
      if (!start) return;
      const fore = start;
      const varFlyttad = flyttad;
      slut();
      // Ett klick lämnar säcken som den är: byts knappen mitt i ett
      // dubbelklick kan Safari släppa det (docs/provspelet-3.md). Efter ett
      // drag ritas den om, så att allt ligger där kvällen säger.
      if (!varFlyttad) {
        s.klick?.();
        return;
      }
      this.senast = "";
      const tillbaka = () => {
        b.style.left = fore.left;
        b.style.top = fore.top;
      };
      if (this.overDockan(e.clientX, e.clientY)) {
        if (s.dockan) s.dockan();
        else tillbaka();
        return;
      }
      if (!inom(this.rot.getBoundingClientRect(), e.clientX, e.clientY)) {
        if (s.ut) s.ut(e.clientX, e.clientY);
        else tillbaka();
        return;
      }
      // Släppt på en annan sak i säcken blandas de (bruket.go).
      const annan = document
        .elementsFromPoint(e.clientX, e.clientY)
        .map((x) => x.closest(".rs-sak"))
        .find((x) => x && x !== b);
      if (annan instanceof HTMLElement && s.pa?.(annan)) {
        tillbaka();
        return;
      }
      const r = this.yta.getBoundingClientRect();
      const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width));
      const y = Math.min(1, Math.max(0, (e.clientY - r.top) / r.height));
      b.style.left = x * 100 + "%";
      b.style.top = y * 100 + "%";
      s.dit(x, y, fore.skift);
    };
    b.onpointercancel = () => {
      if (start) {
        b.style.left = start.left;
        b.style.top = start.top;
      }
      const varFlyttad = flyttad;
      slut();
      if (varFlyttad) this.senast = "";
    };
  }

  // sak är ett föremål som ligger fritt i säcken och kan dras.
  private sak(f: Foremalvy, i: number, nere: boolean): HTMLElement {
    const b = el("button", "rs-sak");
    b.title = f.dryck || f.ord ? f.namn + " (" + t(f.ord || "drick") + ")" : f.kast ? f.namn + " (" + t("sack_kasta") + ")" : f.namn;
    b.dataset.id = String(f.id);
    b.setAttribute("aria-label", f.namn);
    b.innerHTML = bild(f.bild, { utanLjus: true });
    b.style.left = (f.x ?? 0.5) * 100 + "%";
    b.style.top = (f.y ?? 0.5) * 100 + "%";
    this.dra(b, {
      dit: (x, y) => this.onska(`p:${f.id},${x.toFixed(3)},${y.toFixed(3)}`),
      // Det som kastas och släpps på en ruta på kartan kastas dit;
      // allt annat faller vid fötterna.
      ut: (kx, ky) => {
        const r = f.kast ? this.rutaPa(kx, ky) : null;
        this.onska(r ? `kk:${f.id},${r[0]},${r[1]}` : "s:" + f.id);
      },
      dockan: () => this.onska("pa:" + f.id),
      pa: (annan) => {
        if (!annan.dataset.id) return false;
        this.onska(`b:${f.id},${annan.dataset.id}`);
        return true;
      },
      klick: () => {
        clearTimeout(this.kortTimer);
        this.kortTimer = window.setTimeout(() => this.visaKort(this.kort(f, -1 - i)), 250);
      },
    });
    // Utan pekare (tangentbordet) visar Enter kortet, och ett dubbelklick
    // tar på det.
    b.onclick = (e) => {
      if (e.detail === 0) this.visaKort(this.kort(f, -1 - i));
    };
    b.ondblclick = () => {
      clearTimeout(this.kortTimer);
      if (nere) this.onska("pa:" + f.id);
    };
    return b;
  }

  // ritaKistan visar det som ligger bredvid, om något gör det.
  private ritaKistan(v: Sackvy) {
    const syns = v.nere && v.bredvid.length > 0;
    this.kistan.hidden = !syns;
    if (!syns) return;
    this.kistRubrik.textContent = t("bredvid");
    const nyckel = JSON.stringify(v.bredvid);
    if (this.kistan.dataset.nyckel === nyckel) return;
    this.kistan.dataset.nyckel = nyckel;
    this.kistYta.replaceChildren(
      ...v.bredvid.map((f) => {
        const b = el("button", "rs-visa");
        const ikon = el("span", "rs-ikon");
        ikon.innerHTML = bild(f.bild);
        b.append(ikon, el("span", "", f.namn), el("span", "svag", tal(f.tyngd)));
        b.title = f.kort;
        b.onclick = () => this.onska("k:" + f.id);
        return b;
      }),
    );
  }
}

// Var facklorna och guldet ligger i säcken. Kvällen vet inget om det, så
// det sparas i fliken.
const FASTA = "djupet-sacken";
type Hog = { x: number; y: number; n: number };
let fastaLage: Record<string, { x: number; y: number }> & { hogar?: Hog[] } = {};
try {
  fastaLage = JSON.parse(sessionStorage.getItem(FASTA) ?? "{}");
} catch {
  fastaLage = {};
}
function sparaFasta() {
  try {
    sessionStorage.setItem(FASTA, JSON.stringify(fastaLage));
  } catch {
    // läget gäller bara tills sidan laddas om
  }
}
function sparaFast(namn: string, x: number, y: number) {
  fastaLage[namn] = { x, y };
  sparaFasta();
}

// guldhogar ger högarna så att de tillsammans är allt guld: det som har
// kommit till läggs i den största högen, och det som har gått åt tas från
// de sista högarna först.
function guldhogar(guld: number): Hog[] {
  let hogar = (fastaLage.hogar ?? []).filter((h) => h.n > 0);
  let summa = hogar.reduce((a, h) => a + h.n, 0);
  if (guld > summa) {
    if (!hogar.length) hogar.push({ x: 0.8, y: 0.78, n: 0 });
    const storst = hogar.reduce((a, h) => (h.n > a.n ? h : a), hogar[0]);
    storst.n += guld - summa;
  }
  for (let i = hogar.length - 1; guld < summa && i >= 0; i--) {
    const ta = Math.min(hogar[i].n, summa - guld);
    hogar[i].n -= ta;
    summa -= ta;
  }
  hogar = hogar.filter((h) => h.n > 0);
  fastaLage.hogar = hogar;
  sparaFasta();
  return hogar;
}

// flyttaHog flyttar hög i till x, y, eller delar den med skift. Hamnar den
// på en annan hög slås de ihop.
function flyttaHog(i: number, x: number, y: number, skift: boolean, yta: DOMRect) {
  const hogar = fastaLage.hogar ?? [];
  const h = hogar[i];
  if (!h) return;
  let flytt: Hog = h;
  if (skift && h.n > 1) {
    flytt = { x, y, n: Math.floor(h.n / 2) };
    h.n -= flytt.n;
    hogar.push(flytt);
  }
  flytt.x = x;
  flytt.y = y;
  // Närmare än 34 punkter från en annan hög: ihop med den.
  const nara = hogar.find((a) => a !== flytt && Math.hypot((a.x - x) * yta.width, (a.y - y) * yta.height) < 34);
  if (nara) {
    nara.n += flytt.n;
    flytt.n = 0;
  }
  fastaLage.hogar = hogar.filter((a) => a.n > 0);
  sparaFasta();
}

function inom(r: DOMRect, x: number, y: number): boolean {
  return x >= r.left && x <= r.right && y >= r.top && y <= r.bottom;
}
