// Pergamentet (docs/pergamentet.md): allt man har utforskat under vandringen,
// ritat med bläck på gulnat papper över hela fönstret. Murarna är lite
// darriga streck, och det okända är tomt papper. Det visar ingången, var man
// står, de rasade och låsta portarna, vägarna upp, kistorna och fällorna man
// känner till. Man drar för att flytta det och nyper, rullar eller trycker
// + och − för att zooma. Spelet går vidare medan det är öppet, och det
// blir halvt genomskinligt när en varelse syns eller man blir träffad. Ett
// långt tryck eller högerklick sätter en nål, och ett tryck på en nål tar
// bort den. Var man senast såg den andra står med hur länge sedan.
import { ritaUtlagda } from "./utlagda";
import kartan from "../../data/kartan.json";
import { platsfarg } from "./farger";
import { t } from "./grund/texter";
import { el, skriv } from "./grund/vy";
import type { Chunkvy, Kartlage } from "./platt";

const P = kartan.kartan.pergamentet;
const NALAR = kartan.kartan.nalar.typer;
const F = P.farger;

// bildpunkter per ruta i chunkarnas bläckbilder.
const PPR = 8;

// golv är det öppna, där murarnas streck slutar: golvet, vattnet och
// klyftorna.
const golv = (t: string) => t === "." || t === "<" || t === ">" || t === "~" || t === "w" || t === "_";

// hash ger ett tal 0–1 från läget, så att samma mur darrar likadant varje
// gång.
function hash(x: number, y: number, s = 0): number {
  let h = (x * 374761393 + y * 668265263 + s * 2147483647) | 0;
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  h ^= h >>> 16;
  return (h >>> 0) / 4294967296;
}

type Bild = { canvas: HTMLCanvasElement; version: string };

export class Pergamentet {
  private ctx: CanvasRenderingContext2D;
  private lage: Kartlage | null = null;
  private bilder = new Map<string, Bild>(); // "cx,cy" → chunkens bläck
  private papper: HTMLCanvasElement | null = null;
  private mitt = { x: 0, y: 0 }; // rutan i mitten av fönstret
  private rutor = P.rutor; // så många rutor syns tvärs över den smalaste ledden
  private ritas = false;
  private pekare = new Map<number, { x: number; y: number }>();
  private nyp = 0; // avståndet mellan två fingrar när nypet började
  private nypRutor = 0;
  private livForut = -1;
  private traffadTid = 0;
  private tryckStart: { x: number; y: number; tid: number } | null = null; // ett tryck som kan bli en nål
  private langtTryck = 0;

  constructor(
    private rot: HTMLElement,
    private canvas: HTMLCanvasElement,
    stang: HTMLElement,
    private nalval: HTMLElement,
    private onska: (o: string) => void,
  ) {
    this.ctx = canvas.getContext("2d")!;
    stang.addEventListener("click", () => this.stang());
    canvas.addEventListener("contextmenu", (e) => {
      e.preventDefault();
      this.valjNal(e.clientX, e.clientY);
    });
    canvas.addEventListener("pointerdown", (e) => {
      canvas.setPointerCapture(e.pointerId);
      this.pekare.set(e.pointerId, { x: e.clientX, y: e.clientY });
      this.nalval.hidden = true;
      clearTimeout(this.langtTryck);
      this.tryckStart = null;
      if (this.pekare.size === 2) {
        this.nyp = this.avstand();
        this.nypRutor = this.rutor;
      } else if (e.button === 0) {
        const start = { x: e.clientX, y: e.clientY, tid: performance.now() };
        this.tryckStart = start;
        // Ett långt tryck utan att dra sätter en nål.
        this.langtTryck = window.setTimeout(() => {
          if (this.tryckStart === start) {
            this.tryckStart = null;
            this.valjNal(start.x, start.y);
          }
        }, 550);
      }
    });
    canvas.addEventListener("pointermove", (e) => {
      const forut = this.pekare.get(e.pointerId);
      if (!forut) return;
      const nu = { x: e.clientX, y: e.clientY };
      this.pekare.set(e.pointerId, nu);
      if (this.tryckStart && Math.hypot(nu.x - this.tryckStart.x, nu.y - this.tryckStart.y) > 6) {
        this.tryckStart = null;
        clearTimeout(this.langtTryck);
      }
      if (this.pekare.size === 2) {
        if (this.nyp > 0) this.zooma((this.nypRutor * this.nyp) / Math.max(1, this.avstand()));
        return;
      }
      const r = this.storlek();
      this.mitt.x -= (nu.x - forut.x) / r;
      this.mitt.y -= (nu.y - forut.y) / r;
      this.begar();
    });
    const slut = (e: PointerEvent) => {
      this.pekare.delete(e.pointerId);
      this.nyp = 0;
      clearTimeout(this.langtTryck);
      // Ett kort tryck på en nål tar bort den.
      if (this.tryckStart && e.type === "pointerup") {
        const [x, y] = this.ruta(e.clientX, e.clientY);
        const n = this.lage?.nalar?.find((h) => h.x === x && h.y === y);
        if (n) this.onska(`nal:${x},${y},-`);
      }
      this.tryckStart = null;
    };
    canvas.addEventListener("pointerup", slut);
    canvas.addEventListener("pointercancel", slut);
    canvas.addEventListener("wheel", (e) => {
      e.preventDefault();
      this.zooma(this.rutor * Math.exp(e.deltaY * 0.0015));
    }, { passive: false });
    window.addEventListener("resize", () => {
      this.papper = null;
      this.begar();
    });
  }

  // ruta ger rutan under en punkt i fönstret.
  private ruta(px: number, py: number): [number, number] {
    const b = this.canvas.getBoundingClientRect();
    const r = this.storlek();
    return [
      Math.floor(this.mitt.x + (px - b.left - b.width / 2) / r),
      Math.floor(this.mitt.y + (py - b.top - b.height / 2) / r),
    ];
  }

  // valjNal visar nålarna att välja mellan vid punkten.
  private valjNal(px: number, py: number) {
    const [x, y] = this.ruta(px, py);
    const b = this.rot.getBoundingClientRect();
    const v = this.nalval;
    v.replaceChildren(
      el("div", "", t("nal_valj")),
      ...NALAR.map((n) => {
        const k = el("button", "", n.tecken + "  " + t("nal_" + n.id));
        k.onclick = () => {
          this.onska(`nal:${x},${y},${n.id}`);
          v.hidden = true;
        };
        return k;
      }),
    );
    v.hidden = false;
    v.style.left = Math.min(px - b.left, b.width - 150) + "px";
    v.style.top = Math.min(py - b.top, b.height - 190) + "px";
  }

  private avstand(): number {
    const [a, b] = [...this.pekare.values()];
    return Math.hypot(a.x - b.x, a.y - b.y);
  }

  get oppet(): boolean {
    return !this.rot.hidden;
  }

  // oppna visar pergamentet med den egna vandraren i mitten.
  oppna() {
    const l = this.lage;
    const jag = l?.vandrare.find((v) => v.nr === l.du);
    if (jag) this.mitt = { x: jag.x + 0.5, y: jag.y + 0.5 };
    this.rutor = P.rutor;
    this.rot.hidden = false;
    document.body.classList.add("pergamentet-oppen");
    this.begar();
  }

  stang() {
    this.rot.hidden = true;
    document.body.classList.remove("pergamentet-oppen");
    this.nalval.hidden = true;
    this.pekare.clear();
  }

  vaxla() {
    if (this.oppet) this.stang();
    else this.oppna();
  }

  // zooma ändrar hur många rutor som syns, inom gränserna (+ och −).
  zooma(rutor: number) {
    this.rutor = Math.max(P.rutor_min, Math.min(P.rutor_max, rutor));
    this.begar();
  }

  steg(riktning: number) {
    this.zooma(this.rutor * (riktning > 0 ? 1.4 : 1 / 1.4));
  }

  // glom glömmer bläcket, när en ny vandring börjar.
  glom() {
    this.bilder.clear();
    this.lage = null;
    this.livForut = -1;
    this.stang();
  }

  // uppdatera tar emot ett nytt tillstånd.
  uppdatera(lage: Kartlage) {
    this.lage = lage;
    const jag = lage.vandrare.find((v) => v.nr === lage.du);
    if (jag) {
      if (this.livForut >= 0 && jag.liv < this.livForut) this.traffadTid = performance.now();
      this.livForut = jag.liv;
    }
    if (this.oppet) this.begar();
  }

  private begar() {
    if (this.ritas || !this.oppet) return;
    this.ritas = true;
    requestAnimationFrame(() => {
      this.ritas = false;
      this.rita();
    });
  }

  private storlek(): number {
    return Math.min(this.canvas.clientWidth, this.canvas.clientHeight) / this.rutor;
  }

  // bild ger chunkens bläck, ritat om när chunken eller det man har sett i
  // den har ändrats.
  private bild(c: Chunkvy, n: number): HTMLCanvasElement {
    const l = this.lage!;
    const k = c.cx + "," + c.cy;
    // Murarna vid kanten beror på grannarna, så bilden ritas också om när
    // en granne kommer.
    const m0 = l.minne;
    // Berget utanför nivåns ram skrafferas efter det man har sett i
    // grannarna, så det ritas om när de ändras (docs/storleken.md).
    const berg = c.sort === "berg";
    const grannar = berg ? [[1, 0], [-1, 0], [0, 1], [0, -1], [1, 1], [1, -1], [-1, 1], [-1, -1]] : [[1, 0], [-1, 0], [0, 1], [0, -1]];
    const version = [m0.chunkVersion(c.cx, c.cy), ...grannar.map(([dx, dy]) => (berg ? (m0.settI(c.cx + dx, c.cy + dy) ? 1 : 0) + ":" + (m0.chunken(c.cx + dx, c.cy + dy)?.sort ?? "") : m0.chunken(c.cx + dx, c.cy + dy) ? 1 : 0))].join(",");
    const har = this.bilder.get(k);
    if (har && har.version === version) return har.canvas;
    const canvas = har?.canvas ?? document.createElement("canvas");
    ritaBlack(canvas, c, n, l.minne);
    this.bilder.set(k, { canvas, version });
    return canvas;
  }

  private rita() {
    const l = this.lage;
    if (!l || !this.oppet) return;
    const dpr = window.devicePixelRatio || 1;
    const w = this.canvas.clientWidth, h = this.canvas.clientHeight;
    if (this.canvas.width !== Math.round(w * dpr) || this.canvas.height !== Math.round(h * dpr)) {
      this.canvas.width = Math.round(w * dpr);
      this.canvas.height = Math.round(h * dpr);
      this.papper = null;
    }
    const c = this.ctx;
    c.setTransform(1, 0, 0, 1, 0, 0);
    if (!this.papper) this.papper = ritaPapper(this.canvas.width, this.canvas.height);
    c.drawImage(this.papper, 0, 0);
    c.setTransform(dpr, 0, 0, dpr, 0, 0);
    const r = this.storlek();
    const skarm = (x: number, y: number): [number, number] => [w / 2 + (x - this.mitt.x) * r, h / 2 + (y - this.mitt.y) * r];
    const n = l.chunkSida;

    // Bläcket per chunk, för de chunkar som syns.
    const [vx, vy] = [this.mitt.x - w / 2 / r, this.mitt.y - h / 2 / r];
    const [hx, hy] = [this.mitt.x + w / 2 / r, this.mitt.y + h / 2 / r];
    c.globalAlpha = 0.92;
    for (const ch of l.minne.allaChunkar()) {
      if ((ch.cx + 1) * n < vx || ch.cx * n > hx || (ch.cy + 1) * n < vy || ch.cy * n > hy) continue;
      const [sx, sy] = skarm(ch.cx * n, ch.cy * n);
      c.drawImage(this.bild(ch, n), sx, sy, n * r, n * r);
    }
    c.globalAlpha = 1;

    // Kistorna man har sett: fyllda tills de har öppnats.
    for (const ch of l.minne.allaChunkar()) {
      for (const [kx, ky] of ch.kistor ?? []) {
        const x = ch.cx * n + kx, y = ch.cy * n + ky;
        if (!l.minne.harSett(x, y)) continue;
        const [sx, sy] = skarm(x + 0.5, y + 0.5);
        const b = Math.max(3, r * 0.6);
        c.strokeStyle = F.kista;
        c.lineWidth = 1.5;
        c.strokeRect(sx - b / 2, sy - b / 2, b, b * 0.75);
        if (!l.borta.has(x + "," + y)) {
          c.fillStyle = F.kista;
          c.fillRect(sx - b / 2, sy - b / 2, b, b * 0.75);
        }
      }
    }

    // Ljusschaktet efter dånet: en sol av bläckstreck (natten.go).
    const schakt = l.natt?.schakt;
    if (schakt) {
      const [sx, sy] = skarm(schakt[0] + 0.5, schakt[1] + 0.5);
      const b = Math.max(5, r * 0.7);
      c.strokeStyle = F.schakt;
      c.lineWidth = 1.8;
      c.beginPath();
      c.arc(sx, sy, b * 0.5, 0, Math.PI * 2);
      for (let i = 0; i < 8; i++) {
        const v = (i / 8) * Math.PI * 2;
        c.moveTo(sx + Math.cos(v) * b * 0.75, sy + Math.sin(v) * b * 0.75);
        c.lineTo(sx + Math.cos(v) * b * 1.2, sy + Math.sin(v) * b * 1.2);
      }
      c.stroke();
    }

    // Gruvbanans nedfarter och ändstationer man har sett: en ruta med två
    // streck som rälsen (docs/vagnen.md).
    c.strokeStyle = F.bana;
    c.lineWidth = 1.6;
    for (const ch of l.minne.allaChunkar()) {
      for (const [bx, by] of ch.banor ?? []) {
        const x = ch.cx * n + bx, y = ch.cy * n + by;
        if (!l.minne.harSett(x, y)) continue;
        const [sx, sy] = skarm(x + 0.5, y + 0.5);
        const b = Math.max(3, r * 0.55);
        c.strokeRect(sx - b, sy - b, b * 2, b * 2);
        c.beginPath();
        c.moveTo(sx - b * 0.4, sy - b * 1.5);
        c.lineTo(sx - b * 0.4, sy + b * 1.5);
        c.moveTo(sx + b * 0.4, sy - b * 1.5);
        c.lineTo(sx + b * 0.4, sy + b * 1.5);
        c.stroke();
      }
    }

    // Vägarna upp man har sett: tre trappsteg som smalnar uppåt.
    c.strokeStyle = F.uppgang;
    c.lineWidth = 1.6;
    for (const ch of l.minne.allaChunkar()) {
      const u = ch.uppgang;
      if (!u) continue;
      const x = ch.cx * n + u.x, y = ch.cy * n + u.y;
      if (!l.minne.harSett(x, y)) continue;
      const [sx, sy] = skarm(x + 0.5, y + 0.5);
      const b = Math.max(3, r * 0.5);
      c.beginPath();
      for (let i = 0; i < 3; i++) {
        const w = b * (1 - i * 0.3), h = sy + b * 0.7 - i * b * 0.7;
        c.moveTo(sx - w, h);
        c.lineTo(sx + w, h);
      }
      c.stroke();
    }

    // Fällorna man känner till.
    c.strokeStyle = F.falla;
    c.lineWidth = 1.6;
    for (const f of l.fallor) {
      const [sx, sy] = skarm(f.x + 0.5, f.y + 0.5);
      const b = Math.max(2.5, r * 0.32);
      c.globalAlpha = f.utlost ? 0.5 : 1;
      c.beginPath();
      c.moveTo(sx - b, sy - b);
      c.lineTo(sx + b, sy + b);
      c.moveTo(sx + b, sy - b);
      c.lineTo(sx - b, sy + b);
      c.stroke();
    }
    c.globalAlpha = 1;
    // Det man har lagt ut, med kritans pilar i bläck (utlagda.ts).
    ritaUtlagda(c, l.bruk, (x, y) => skarm(x + 0.5, y + 0.5), Math.max(2.5, r * 0.3), F.black);

    // Den egna ingången och var man står.
    const jag = l.vandrare.find((v) => v.nr === l.du);
    if (jag) {
      const [ix, iy] = skarm(jag.ingang[0] + 0.5, jag.ingang[1] + 0.5);
      c.strokeStyle = platsfarg(jag.nr);
      c.lineWidth = 2;
      c.beginPath();
      c.arc(ix, iy, Math.max(6, r * 0.9), 0, Math.PI * 2);
      c.stroke();
      if (!jag.uppe) {
        const [sx, sy] = skarm(jag.x + 0.5, jag.y + 0.5);
        c.beginPath();
        c.arc(sx, sy, Math.max(4, r * 0.4), 0, Math.PI * 2);
        c.fillStyle = platsfarg(jag.nr);
        c.fill();
        c.strokeStyle = F.black;
        c.lineWidth = 1.5;
        c.stroke();
      }
    }
    // Den andra, när hen syns.
    for (const v of l.vandrare) {
      if (v.nr === l.du || v.uppe || v.dod) continue;
      const [sx, sy] = skarm(v.x + 0.5, v.y + 0.5);
      c.beginPath();
      c.arc(sx, sy, Math.max(4, r * 0.4), 0, Math.PI * 2);
      c.fillStyle = platsfarg(v.nr);
      c.fill();
    }


    // Nålarna.
    for (const n of l.nalar ?? []) {
      const [sx, sy] = skarm(n.x + 0.5, n.y + 0.5);
      ritaNal(c, sx, sy, n.typ);
    }

    // Nivån och hur mycket av den man har sett (docs/storleken.md).
    const rubrik = this.rot.querySelector<HTMLElement>(".pergament-rubrik");
    if (rubrik) skriv(rubrik, l.sedd && l.niva ? t("pergamentet_sedd", { niva: l.niva, n: l.sedd }) : "");

    // Halvt genomskinligt när en varelse syns eller man nyss blev träffad.
    const fara = l.varelser.some((e) => e.liv > 0) || performance.now() - this.traffadTid < P.fara_ms;
    this.rot.classList.toggle("fara", fara);
  }
}

// ritaNal ritar en nål: ett rött huvud med nålens tecken, och en kort
// skugga, så att den syns på både papper och minikartan.
export function ritaNal(c: CanvasRenderingContext2D, x: number, y: number, typ: string, liten = false) {
  const tecken = NALAR.find((n) => n.id === typ)?.tecken ?? "?";
  const r = liten ? 4.5 : 8;
  c.beginPath();
  c.arc(x, y - (liten ? 0 : 6), r, 0, Math.PI * 2);
  c.fillStyle = "#b8321f";
  c.fill();
  c.strokeStyle = "#3a1a10";
  c.lineWidth = 1;
  c.stroke();
  if (!liten) {
    c.beginPath();
    c.moveTo(x, y - 6 + r);
    c.lineTo(x, y + 3);
    c.stroke();
  }
  c.fillStyle = "#fbefd2";
  c.font = `bold ${liten ? 7 : 11}px system-ui, sans-serif`;
  c.textAlign = "center";
  c.textBaseline = "middle";
  c.fillText(tecken, x, y - (liten ? 0 : 6) + 0.5);
}

// ritaPapper ritar papperet en gång för fönstrets storlek: färgen,
// fläckarna och de mörka kanterna.
export function ritaPapper(w: number, h: number): HTMLCanvasElement {
  const c = document.createElement("canvas");
  c.width = w;
  c.height = h;
  const g = c.getContext("2d")!;
  g.fillStyle = F.papper;
  g.fillRect(0, 0, w, h);
  for (let i = 0; i < 70; i++) {
    const x = hash(i, 1) * w, y = hash(i, 2) * h, r = 20 + hash(i, 3) * Math.min(w, h) * 0.18;
    const f = g.createRadialGradient(x, y, 0, x, y, r);
    f.addColorStop(0, F.flack + "38");
    f.addColorStop(1, F.flack + "00");
    g.fillStyle = f;
    g.fillRect(x - r, y - r, r * 2, r * 2);
  }
  const kant = g.createRadialGradient(w / 2, h / 2, Math.min(w, h) * 0.35, w / 2, h / 2, Math.hypot(w, h) * 0.55);
  kant.addColorStop(0, F.kant + "00");
  kant.addColorStop(1, F.kant + "d0");
  g.fillStyle = kant;
  g.fillRect(0, 0, w, h);
  return c;
}


// Bläckminne är det ritaBlack behöver av ett minne: det man har sett och
// rutorna.
export type Blackminne = {
  harSett(x: number, y: number): boolean;
  ruta(x: number, y: number): string;
  // Chunkarna och om man har sett något i en, för berget utanför nivåns
  // ram (docs/storleken.md); krönikan har inget berg.
  chunken?(cx: number, cy: number): Chunkvy | undefined;
  settI?(cx: number, cy: number): boolean;
};

// ritaBerg skrafferar berget utanför nivåns ram (docs/storleken.md) med
// täta snedstreck längs kanten mot en granne där man har sett något,
// tätast vid kanten och borta efter berg_rutor rutor, så att nivåns kant
// syns där man har varit.
function ritaBerg(g: CanvasRenderingContext2D, c: Chunkvy, n: number, m: Blackminne) {
  if (!m.chunken || !m.settI) return;
  const d = P.berg_rutor;
  // Hur långt in i berget varje ruta ligger från en sedd granne, eller
  // mer än d.
  const djup = new Array<number>(n * n).fill(d + 1);
  for (let dy = -1; dy <= 1; dy++) {
    for (let dx = -1; dx <= 1; dx++) {
      if (dx === 0 && dy === 0) continue;
      const nb = m.chunken(c.cx + dx, c.cy + dy);
      if (!nb || nb.sort === "berg" || !m.settI(c.cx + dx, c.cy + dy)) continue;
      for (let y = 0; y < n; y++) {
        for (let x = 0; x < n; x++) {
          const ax = dx > 0 ? n - x : dx < 0 ? x + 1 : 0;
          const ay = dy > 0 ? n - y : dy < 0 ? y + 1 : 0;
          const a = Math.max(ax, ay);
          if (a < djup[y * n + x]) djup[y * n + x] = a;
        }
      }
    }
  }
  g.strokeStyle = F.berg;
  g.lineWidth = 1;
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      const a = djup[y * n + x];
      if (a > d) continue;
      g.globalAlpha = 0.85 * (1 - (a - 1) / d);
      const px = x * PPR, py = y * PPR;
      g.beginPath();
      for (let i = 0; i <= PPR; i += 3) {
        g.moveTo(px + i, py);
        g.lineTo(px, py + i);
        g.moveTo(px + PPR, py + i);
        g.lineTo(px + i, py + PPR);
      }
      g.stroke();
    }
  }
  g.globalAlpha = 1;
}

// ritaBlack ritar chunkens bläck i canvasen: golvet som en svag lavering,
// murarna som darriga streck, de stängda portarna och trapporna.
// Pergamentet och krönikan ritar med den.
export function ritaBlack(canvas: HTMLCanvasElement, c: Chunkvy, n: number, m: Blackminne) {
  canvas.width = canvas.height = n * PPR;
  const g = canvas.getContext("2d")!;
  g.clearRect(0, 0, canvas.width, canvas.height);
  const ox = c.cx * n, oy = c.cy * n;
  if (c.sort === "berg") {
    ritaBerg(g, c, n, m);
    return;
  }
  // Golvet som en svag lavering.
  g.fillStyle = F.golv;
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      if (!m.harSett(ox + x, oy + y)) continue;
      if (golv(c.rutor[y * n + x])) g.fillRect(x * PPR, y * PPR, PPR, PPR);
    }
  }
  // Vattnet som en blå lavering ovanpå, tätare där det är djupt.
  g.fillStyle = F.vatten;
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      const t = c.rutor[y * n + x];
      if (t !== "~" && t !== "w") continue;
      if (!m.harSett(ox + x, oy + y)) continue;
      g.globalAlpha = t === "w" ? 0.9 : 0.55;
      g.fillRect(x * PPR, y * PPR, PPR, PPR);
    }
  }
  g.globalAlpha = 1;
  // Klyftorna som tät svart skraffering.
  g.strokeStyle = F.klyfta;
  g.lineWidth = 1;
  g.beginPath();
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      if (c.rutor[y * n + x] !== "_" || !m.harSett(ox + x, oy + y)) continue;
      const px = x * PPR, py = y * PPR;
      for (let i = 0; i <= PPR; i += 2) {
        g.moveTo(px + i, py);
        g.lineTo(px, py + i);
        g.moveTo(px + PPR, py + i);
        g.lineTo(px + i, py + PPR);
      }
    }
  }
  g.stroke();
  // Murarna som darriga streck där golv möter något annat.
  g.lineWidth = 1.3;
  g.lineCap = "round";
  {
    g.strokeStyle = F.black;
    g.beginPath();
    const streck = (x0: number, y0: number, x1: number, y1: number) => {
      const d = P.darr * PPR;
      const mx = (x0 + x1) / 2 + (hash(ox * PPR + x0 + x1, oy * PPR + y0 + y1, 1) - 0.5) * 2 * d;
      const my = (y0 + y1) / 2 + (hash(ox * PPR + x0 + x1, oy * PPR + y0 + y1, 2) - 0.5) * 2 * d;
      g.moveTo(x0, y0);
      g.quadraticCurveTo(mx, my, x1, y1);
    };
    for (let y = 0; y < n; y++) {
      for (let x = 0; x < n; x++) {
        const gx = ox + x, gy = oy + y;
        if (!m.harSett(gx, gy) || !golv(c.rutor[y * n + x])) continue;
        const px = x * PPR, py = y * PPR;
        if (!golv(m.ruta(gx, gy - 1))) streck(px, py, px + PPR, py);
        if (!golv(m.ruta(gx, gy + 1))) streck(px, py + PPR, px + PPR, py + PPR);
        if (!golv(m.ruta(gx - 1, gy))) streck(px, py, px, py + PPR);
        if (!golv(m.ruta(gx + 1, gy))) streck(px + PPR, py, px + PPR, py + PPR);
      }
    }
    g.stroke();
  }
  // De rasade och låsta portarna, och trapporna.
  for (let y = 0; y < n; y++) {
    for (let x = 0; x < n; x++) {
      if (!m.harSett(ox + x, oy + y)) continue;
      const t = c.rutor[y * n + x];
      const px = x * PPR, py = y * PPR;
      if (t === "%") {
        g.strokeStyle = F.ras;
        g.lineWidth = 1;
        g.beginPath();
        for (let i = 0; i < 3; i++) {
          g.moveTo(px + i * 3, py + PPR);
          g.lineTo(px + i * 3 + 3, py);
        }
        g.stroke();
      } else if (t === "=") {
        g.strokeStyle = F.galler;
        g.lineWidth = 1.2;
        g.beginPath();
        for (let i = 1; i < 4; i++) {
          g.moveTo(px + i * 2, py + 1);
          g.lineTo(px + i * 2, py + PPR - 1);
        }
        g.stroke();
      } else if (t === ">") {
        // En trappa ner (nivaer.go): en fylld ruta med en pil nedåt.
        g.fillStyle = F.black;
        g.fillRect(px + 1, py + 1, PPR - 2, PPR - 2);
      } else if (t === "<") {
        g.strokeStyle = F.black;
        g.lineWidth = 1;
        g.beginPath();
        for (let i = 1; i < 4; i++) {
          g.moveTo(px + 1, py + i * 2);
          g.lineTo(px + PPR - 1, py + i * 2);
        }
        g.stroke();
      }
    }
  }
  // Platsens namn i bläck, när man har sett någon del av den
  // (docs/miljoerna-c.md).
  const p = c.plats;
  if (p) {
    let sedd = false;
    for (let y = p.y; y < p.y + p.h && !sedd; y++) {
      for (let x = p.x; x < p.x + p.w && !sedd; x++) {
        sedd = m.harSett(ox + x, oy + y);
      }
    }
    if (sedd) {
      g.font = `italic ${Math.round(PPR * 1.6)}px Georgia, "Times New Roman", serif`;
      g.textAlign = "center";
      g.textBaseline = "middle";
      const tx = (p.x + p.w / 2) * PPR, ty = (p.y + p.h / 2) * PPR;
      g.strokeStyle = F.papper;
      g.lineWidth = 4;
      g.lineJoin = "round";
      g.strokeText(p.namn, tx, ty, n * PPR - 8);
      g.fillStyle = F.black;
      g.fillText(p.namn, tx, ty, n * PPR - 8);
    }
  }
}
