// Spelkorten (docs/spelkorten.md): ett kort när något ändrar vandraren,
// med bild, rubrik, text och siffrorna. Det vänds upp till höger på kartan,
// ovanför minikartan, och glider undan efter en stund eller vid ett tryck.
// Kort som kommer nära varandra hamnar i samma rad, det viktigaste först:
// på datorn lika stora bredvid varandra, på telefonen som minikort. De
// stora korten (mötet, döden, att gå upp) står mitt på kartan. Ett tryck på
// ett minikort visar det stort.
import spelkortData from "../../data/spelkort.json";
import { bild } from "./kortbilder";
import { el } from "./grund/vy";

const D = spelkortData.spelkort;

// Kortvy är ett spelkort från kvällen (spelkort i spelkort.go).
export type Kortvy = {
  nr: number;
  slag: string;
  bild: string;
  rubrik: string;
  text?: string;
  rader?: { text: string; ton?: string }[];
  svag?: boolean;
  fallen?: boolean;
  stor?: boolean;
};

// vikt är kortets plats i ordningen; det viktigaste har den lägsta.
const vikt = (k: Kortvy) => {
  const i = D.ordning.indexOf(k.slag);
  return i < 0 ? D.ordning.length : i;
};

// byggKort bygger ett kort med baksidan upp, som vänds när det visas.
export function byggKort(k: Kortvy): HTMLElement {
  const kort = el("div", "okort");
  const inner = el("div", "ok-inner");
  const fram = el("div", "ok-front");
  fram.append(el("div", "ok-namn", k.rubrik));
  const b = el("div", "ok-bild");
  b.innerHTML = bild(k.bild, k);
  fram.append(b);
  if (k.text) fram.append(el("div", "ok-text", k.text));
  if (k.rader?.length) {
    const r = el("div", "ok-rader");
    for (const rad of k.rader) r.append(el("div", rad.ton ?? "", rad.text));
    fram.append(r);
  }
  inner.append(el("div", "ok-back"), fram);
  kort.append(inner);
  // Kortet vänds strax efter att det har lagts ut, så att vändningen syns.
  window.setTimeout(() => kort.classList.add("vand"), 40);
  return kort;
}

// minikort är ett litet kort som visar sig stort vid ett tryck.
function minikort(k: Kortvy, visa: (k: Kortvy) => void): HTMLElement {
  const m = el("button", "minikort");
  m.innerHTML = bild(k.bild, k);
  m.title = k.rubrik;
  m.setAttribute("aria-label", k.rubrik);
  m.onclick = (e) => {
    e.stopPropagation();
    visa(k);
  };
  return m;
}

export class Spelkort {
  private senast = -1; // numret på det senaste kortet som har visats
  private rad: Kortvy[] = [];
  private lagd = 0; // när det senaste kortet lades i raden, i ms
  private timer = 0;
  private storTimer = 0;

  constructor(
    private rot: HTMLElement, // raden till höger
    private stor: HTMLElement, // det stora kortet mitt på kartan
    private smal: () => boolean, // telefonen
  ) {
    rot.addEventListener("click", () => this.dolj());
    stor.addEventListener("click", () => this.doljStort());
  }

  // glom glömmer korten, när en ny vandring börjar.
  glom() {
    this.senast = -1;
    this.dolj();
    this.doljStort();
  }

  // nya visar korten som har kommit sedan förra gången. De som redan fanns
  // när sidan kom in visas inte.
  nya(kort: Kortvy[]) {
    if (this.senast < 0) {
      this.senast = Math.max(0, ...kort.map((k) => k.nr));
      return;
    }
    const nya = kort.filter((k) => k.nr > this.senast);
    if (!nya.length) return;
    this.senast = Math.max(...nya.map((k) => k.nr));
    for (const k of nya) {
      if (k.stor) this.visaStort(k);
      else this.lagg(k);
    }
  }

  // lagg lägger kortet i raden, eller börjar en ny rad om den förra är
  // äldre än samla_sekunder.
  private lagg(k: Kortvy) {
    const nu = performance.now();
    if (!this.rad.length || nu - this.lagd > D.samla_sekunder * 1000) this.rad = [];
    this.rad.push(k);
    this.rad.sort((a, b) => vikt(a) - vikt(b));
    this.lagd = nu;
    this.ritaRaden();
    clearTimeout(this.timer);
    this.timer = window.setTimeout(() => this.dolj(), (D.visa_sekunder + D.extra_sekunder * (this.rad.length - 1)) * 1000);
  }

  // ritaRaden ritar raden: det viktigaste kortet och de andra bredvid, på
  // telefonen som minikort under det.
  private ritaRaden() {
    const [forst, ...resten] = this.rad;
    const stora = this.smal() ? [forst] : this.rad.slice(0, 3);
    const mini = this.smal() ? resten : this.rad.slice(3);
    this.rot.classList.remove("leaving");
    this.rot.replaceChildren(
      ...stora.map((k, i) => {
        const kort = byggKort(k);
        kort.style.setProperty("--plats", String(i));
        return kort;
      }),
    );
    if (mini.length) {
      const m = el("div", "ok-fler");
      m.append(...mini.map((k) => minikort(k, (v) => this.visaStort(v))));
      this.rot.firstElementChild?.querySelector(".ok-front")?.append(m);
    }
    this.rot.hidden = false;
  }

  dolj() {
    clearTimeout(this.timer);
    this.rad = [];
    if (this.rot.hidden) return;
    this.rot.classList.add("leaving");
    window.setTimeout(() => {
      if (!this.rad.length) this.rot.hidden = true;
    }, 400);
  }

  // visaStort visar ett kort stort mitt på kartan.
  visaStort(k: Kortvy) {
    this.stor.replaceChildren(byggKort(k));
    this.stor.hidden = false;
    clearTimeout(this.storTimer);
    this.storTimer = window.setTimeout(() => this.doljStort(), D.visa_sekunder * 1600);
  }

  private doljStort() {
    clearTimeout(this.storTimer);
    this.stor.hidden = true;
  }
}
