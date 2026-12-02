// Ryggsäcken (docs/foremalen.md): ett fönster ovanpå kartan, öppnat med I
// eller knappen, med det vandraren bär. På datorn ligger föremålen fritt
// där man släppte dem och flyttas genom att dras; drar man ut ett ur
// säcken släpps det på golvet. På telefonen är säcken ett blad över nedre
// halvan, med en lista. Ett tryck på ett föremål visar dess spelkort.
// Kistans fönster visar det som ligger i en öppen kista eller en hög
// bredvid, och tar det med ett tryck. Kvällen avgör allt (foremal.go);
// sidan skickar bara önskemål.
import { t } from "./grund/texter";
import { el } from "./grund/vy";
import { bild } from "./kortbilder";
import { sackbild } from "./ikoner";
import type { Kortvy } from "./spelkort";

// Foremalvy är ett föremål som kvällen skickar (foremalvy i foremal.go).
export type Foremalvy = {
  id: number; typ: string; namn: string; kort: string; bild: string; tyngd: number; plats: string;
  rader?: { text: string; ton?: string }[]; x?: number; y?: number;
  dryck?: boolean; // dricks i stället för att tas på (drycker.go)
  forbannad?: boolean;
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
  kanGe?: string; // den andras namn när hen står bredvid (gavor.go)
  bredvidDod?: string; // den dödas namn när packningen ligger bredvid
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
    private geFalt: HTMLElement, // där man drar det man ger
    private onska: (o: string) => void,
    private visaKort: (k: Kortvy) => void,
    private smal: () => boolean, // telefonen
    private overDockan: (x: number, y: number) => boolean, // släpps det på dockan tas det på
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
    const smal = this.smal();
    const nyckel = JSON.stringify([v, smal]);
    if (nyckel === this.senast) return;
    this.senast = nyckel;
    this.rot.classList.toggle("smal", smal);

    // Tyngden som en rem som spänns (docs/kolumnen.md), guldet och facklorna.
    const over = v.tyngd > v.grans;
    const rem = el("span", "rs-rem");
    rem.innerHTML = remmen(v.tyngd / Math.max(1, v.grans));
    const rad = el("div", "rs-rad");
    rad.append(el("span", "", t("tyngd", { bar: tal(v.tyngd), grans: tal(v.grans) })), rem);
    const stackar = el("div", "rs-rad svag");
    stackar.append(el("span", "", t("sack_guld", { n: v.guld })), el("span", "", t("sack_facklor", { n: v.facklor })));
    this.info.replaceChildren(rad, stackar);
    if (over) this.info.append(el("div", "rs-varn", t("tyngd_tung")));
    // Ge guld till den andra bredvid.
    if (v.kanGe && v.guld > 0) {
      const ge = el("div", "rs-rad");
      const tal = document.createElement("input");
      tal.type = "number";
      tal.min = "1";
      tal.max = String(v.guld);
      tal.value = String(Math.min(10, v.guld));
      tal.className = "rs-tal";
      tal.setAttribute("aria-label", t("ge_guld"));
      const knapp = el("button", "liten", t("ge_guld"));
      knapp.onclick = () => {
        const n = Math.floor(Number(tal.value));
        if (n > 0) this.onska("gg:" + Math.min(n, v.guld));
      };
      ge.append(tal, knapp);
      this.info.append(ge);
    }
    this.geFalt.hidden = !v.kanGe || smal;
    if (v.kanGe) this.geFalt.textContent = t("ge_till", { namn: v.kanGe }) + ". " + t("ge_hjalp");

    // Facklorna och guldet ligger också i säcken, som små facklor och en
    // hög guld (docs/kolumnen.md). De flyttas inte; det gör föremålen.
    const fasta = smal ? [] : this.fasta(v);
    // En tom säck är bara tom, utan text; i telefonens lista står det
    // att den är tom.
    if (!v.ryggsack.length && !fasta.length) {
      this.yta.replaceChildren(...(smal ? [el("p", "svag rs-tom", t("ryggsacken_tom"))] : []));
      return;
    }
    this.yta.replaceChildren(...fasta, ...v.ryggsack.map((f, i) => (smal ? this.listrad(f, i, v.nere) : this.sak(f, i, v.nere))));
  }

  // fasta ger facklorna i packningen, en liten fackla för var och en, och
  // guldet som en hög som växer med beloppet.
  private fasta(v: Sackvy): HTMLElement[] {
    const ut: HTMLElement[] = [];
    for (let i = 0; i < v.facklor; i++) {
      const b = el("span", "rs-fast rs-fackla");
      b.innerHTML = sackbild("fackla");
      b.title = t("sack_facklor", { n: v.facklor });
      b.style.left = 14 + i * 7 + "%";
      b.style.top = 80 - i * 3 + "%";
      ut.push(b);
    }
    if (v.guld > 0) {
      const b = el("span", "rs-fast rs-guld");
      b.innerHTML = sackbild(v.guld >= 100 ? "guld_stor" : v.guld >= 25 ? "guld" : "guld_lite");
      b.title = t("sack_guld", { n: v.guld });
      b.style.left = "82%";
      b.style.top = "80%";
      ut.push(b);
    }
    return ut;
  }

  // sak är ett föremål som ligger fritt i säcken och kan dras.
  private sak(f: Foremalvy, i: number, nere: boolean): HTMLElement {
    const b = el("button", "rs-sak");
    b.title = f.dryck ? f.namn + " (" + t("drick") + ")" : f.namn;
    b.setAttribute("aria-label", f.namn);
    b.innerHTML = bild(f.bild, { utanLjus: true });
    b.style.left = (f.x ?? 0.5) * 100 + "%";
    b.style.top = (f.y ?? 0.5) * 100 + "%";
    let start: { x: number; y: number } | null = null;
    let flyttad = false;
    b.onpointerdown = (e) => {
      if (!nere) return;
      start = { x: e.clientX, y: e.clientY };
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
      this.geFalt.classList.toggle("over", inom(this.geFalt.getBoundingClientRect(), e.clientX, e.clientY));
    };
    const slapp = (e: PointerEvent) => {
      if (!start) return;
      this.geFalt.classList.remove("over");
      start = null;
      this.drar = null;
      this.senast = "";
      if (!flyttad) {
        clearTimeout(this.kortTimer);
        this.kortTimer = window.setTimeout(() => this.visaKort(this.kort(f, -1 - i)), 250);
        return;
      }
      if (this.vy?.kanGe && !this.geFalt.hidden && inom(this.geFalt.getBoundingClientRect(), e.clientX, e.clientY)) {
        this.onska("ge:" + f.id);
        return;
      }
      if (this.overDockan(e.clientX, e.clientY)) {
        b.classList.remove("ut");
        this.onska("pa:" + f.id);
        return;
      }
      if (!inom(this.rot.getBoundingClientRect(), e.clientX, e.clientY)) {
        this.onska("s:" + f.id);
        return;
      }
      const r = this.yta.getBoundingClientRect();
      const x = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width));
      const y = Math.min(1, Math.max(0, (e.clientY - r.top) / r.height));
      this.onska(`p:${f.id},${x.toFixed(3)},${y.toFixed(3)}`);
    };
    b.onpointerup = slapp;
    b.onpointercancel = () => {
      start = null;
      this.drar = null;
      this.senast = "";
    };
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

  // listrad är ett föremål i telefonens lista: bilden och namnet visar
  // kortet, och knappen släpper det.
  private listrad(f: Foremalvy, i: number, nere: boolean): HTMLElement {
    const rad = el("div", "rs-listrad");
    const visa = el("button", "rs-visa");
    const ikon = el("span", "rs-ikon");
    ikon.innerHTML = bild(f.bild);
    visa.append(ikon, el("span", "", f.namn), el("span", "svag", tal(f.tyngd)));
    visa.onclick = () => this.visaKort(this.kort(f, -1 - i));
    rad.append(visa);
    if (nere) {
      const pa = el("button", "andra liten", t(f.dryck ? "drick" : "ta_pa"));
      pa.onclick = () => this.onska("pa:" + f.id);
      const slapp = el("button", "andra liten", t("slapp"));
      slapp.onclick = () => this.onska("s:" + f.id);
      rad.append(pa, slapp);
      if (this.vy?.kanGe) {
        const ge = el("button", "andra liten", t("ge"));
        ge.title = t("ge_till", { namn: this.vy.kanGe });
        ge.onclick = () => this.onska("ge:" + f.id);
        rad.append(ge);
      }
    }
    return rad;
  }

  // ritaKistan visar det som ligger bredvid, om något gör det.
  private ritaKistan(v: Sackvy) {
    const syns = v.nere && v.bredvid.length > 0;
    this.kistan.hidden = !syns;
    if (!syns) return;
    this.kistRubrik.textContent = v.bredvidDod ? t("packningen_av", { namn: v.bredvidDod }) : t("bredvid");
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

function inom(r: DOMRect, x: number, y: number): boolean {
  return x >= r.left && x <= r.right && y >= r.top && y <= r.bottom;
}

// remmen ritar ryggsäckens rem för tyngden: slak och hängande när säcken
// är lätt, rak och spänd när den är nära gränsen, och röd med sömmar som
// släpper när den är för tung.
function remmen(andel: number): string {
  const a = Math.max(0, Math.min(1.3, andel));
  const over = a > 1;
  const hang = Math.max(0, (1 - a) * 13); // hur mycket remmen hänger
  const y = 9;
  const mitt = y + hang;
  const lader = over ? "#7a2c18" : "#5a3820";
  const kant = over ? "#3a0c04" : "#24160c";
  const som = over ? "rgba(255, 190, 150, .55)" : "rgba(240, 213, 142, .45)";
  const vag = `M8 ${y}Q120 ${mitt * 2 - y} 232 ${y}`;
  // Spänn på remmen, där den är på väg upp mot höger.
  const tt = 0.72;
  const sx = (1 - tt) * (1 - tt) * 8 + 2 * (1 - tt) * tt * 120 + tt * tt * 232;
  const sy = (1 - tt) * (1 - tt) * y + 2 * (1 - tt) * tt * (mitt * 2 - y) + tt * tt * y;
  // Drag i ändarna när den är spänd.
  const drag = a > 0.8 ? `<path d="M2 ${y - 6}l6 6 -6 6M238 ${y - 6}l-6 6 6 6" stroke="${som}" stroke-width="1.5" fill="none"/>` : "";
  return `<svg viewBox="0 0 240 ${y + 20}" aria-hidden="true">` +
    `<path d="${vag}" stroke="${kant}" stroke-width="10" fill="none" stroke-linecap="round"/>` +
    `<path d="${vag}" stroke="${lader}" stroke-width="7" fill="none" stroke-linecap="round"/>` +
    `<path d="${vag}" stroke="${som}" stroke-width="1" fill="none" stroke-dasharray="${over ? "2 7" : "4 4"}"/>` +
    `<rect x="${sx - 7}" y="${sy - 7}" width="14" height="14" rx="2" fill="none" stroke="#c9a24a" stroke-width="2.5"/>` +
    `<path d="M${sx} ${sy - 6}v12" stroke="#c9a24a" stroke-width="2"/>` +
    `<circle cx="8" cy="${y}" r="4" fill="#8a7a5a"/><circle cx="232" cy="${y}" r="4" fill="#8a7a5a"/>` +
    drag + `</svg>`;
}
